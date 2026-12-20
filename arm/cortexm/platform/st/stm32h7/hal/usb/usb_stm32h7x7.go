//go:build stm32h7

package usb

import (
	"asm"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/crs"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/otg_hs_global"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/pwr"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/rcc"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepin "pkg.si-go.dev/chip/core/hal/pin"
	halusb "pkg.si-go.dev/chip/core/hal/usb"
	"pkg.si-go.dev/chip/core/usb/dwc2"
)

var _ halusb.DeviceController = (*OTG)(nil)

// PHYMode selects the transceiver interface for an STM32H7x7 USB OTG controller.
type PHYMode uint8

const (
	// PHYInternalFS uses the on-chip Full-Speed (12 Mbps) USB transceiver.
	// Supported on both OTG1_HS (default PB14/PB15 AF12) and OTG2_FS (default PA11/PA12 AF10).
	PHYInternalFS PHYMode = iota

	// PHYExternalULPI uses an external High-Speed (480 Mbps) ULPI transceiver on OTG1_HS.
	PHYExternalULPI
)

// ULPIPins specifies the 12 ULPI transceiver pins used when PHY == PHYExternalULPI on OTG1_HS.
// Zero-valued fields fall back to the standard STM32H7x7 ULPI pinout.
type ULPIPins struct {
	CLK pin.Pin
	D0  pin.Pin
	D1  pin.Pin
	D2  pin.Pin
	D3  pin.Pin
	D4  pin.Pin
	D5  pin.Pin
	D6  pin.Pin
	D7  pin.Pin
	STP pin.Pin
	DIR pin.Pin
	NXT pin.Pin
}

// Config configures an STM32H7x7 USB OTG Device controller.
type Config struct {
	PHY PHYMode

	// Optional Full-Speed D-/D+ pin overrides (defaults to PB14/PB15 on OTG1_HS, PA11/PA12 on OTG2_FS).
	DM pin.Pin
	DP pin.Pin

	// Optional external ULPI pin overrides when PHY == PHYExternalULPI on OTG1_HS.
	ULPI ULPIPins

	// VbusSensing enables hardware VBUS voltage detection (GCCFG.VBDEN).
	// Leave false when PA9/PB13 is not wired to 5V VBUS (e.g. Arduino GIGA R1 / Portenta H7);
	// the controller will force B-peripheral session valid internally via GOTGCTL.
	VbusSensing bool

	// EnableInternalRegulator enables the internal VDD50USB -> VDD33USB LDO regulator (PWR.CR3.USBREGEN)
	// in addition to the VDD33USB supply detector (PWR.CR3.USB33DEN).
	EnableInternalRegulator bool

	// DisableCRS skips enabling the Clock Recovery System (CRS) when HSI48 (RC48) is used.
	DisableCRS bool
}

// OTG drives one of the STM32H7x7 Synopsys DWC2 USB OTG peripherals in
// device mode. The device-mode logic is the shared dwc2.Core; OTG adds the
// STM32H7x7 clocks, pins, PHY and VBUS detection.
type OTG struct {
	dwc2.Core

	index      uint8
	baseAddr   uintptr
	irq        cortexm.Interrupt
	configured bool
	started    bool
	cfg        Config
}

var (
	usbControllers = [2]OTG{
		{index: 0, baseAddr: 0x40040000, irq: stm32h7.IrqOtgHs},
		{index: 1, baseAddr: 0x40080000, irq: stm32h7.IrqOtgFs},
	}

	// OTG1_HS is the STM32H7x7 USB1 OTG_HS controller at 0x40040000 (supports Internal FS or External ULPI HS).
	OTG1_HS = &usbControllers[0]

	// OTG2_FS is the STM32H7x7 USB2 OTG_FS controller at 0x40080000 (Internal FS on PA11/PA12; USB-C port on Arduino GIGA R1).
	OTG2_FS = &usbControllers[1]

	// OTG_HS and OTG_FS are aliases matching STM32 reference manual nomenclature.
	OTG_HS = OTG1_HS
	OTG_FS = OTG2_FS
)

// fifoLayout partitions the 4 KB (1024-word) FIFO RAM of either controller:
// a 1 KB receive FIFO, 256 bytes for EP0 and each notification endpoint, and
// 512 bytes (one high-speed packet) for each bulk endpoint.
var fifoLayout = dwc2.FIFOLayout{
	RxWords: 256,
	TxWords: [dwc2.MaxEndpoints]uint16{64, 64, 128, 64, 128, 64},
}

// Configure stores controller hardware options prior to Start.
// Calling Configure is optional; Start applies default Internal FS settings automatically if omitted.
func (c *OTG) Configure(cfg Config) error {
	if c.index == 1 && cfg.PHY == PHYExternalULPI {
		return corehal.ErrInvalidConfig
	}
	c.cfg = cfg
	c.configured = true
	return nil
}

func configureAltPin(p pin.Pin, af corepin.Mode) {
	if p == pin.NoPin {
		return
	}
	rcc.Rcc.Ahb4enr.StoreBits(1 << uint(p.Group()))
	_ = rcc.Rcc.Ahb4enr.Load()
	p.SetOutputMode(pin.PushPull)
	p.SetPullMode(pin.PullNone)
	p.SetSpeedMode(pin.VeryHighSpeed)
	p.SetMode(pin.AltFunction | af)
}

func (c *OTG) configurePinsAndClocks() {
	// 1. Enable VDD33USB supply level detector (and optional internal USB 3.3V regulator).
	if c.cfg.EnableInternalRegulator {
		pwr.Pwr.Cr3.SetUsbregen(true)
	}
	pwr.Pwr.Cr3.SetUsb33den(true)
	for i := 0; i < 200_000 && !pwr.Pwr.Cr3.GetUsb33rdy(); i++ {
		asm.Inline(`nop`)
	}

	// 2. Ensure a 48 MHz USB kernel clock is active when using the internal FS PHY.
	if c.cfg.PHY == PHYInternalFS {
		if rcc.Rcc.D2ccip2r.GetUsbsrc() == 0 {
			rcc.Rcc.Cr.SetRc48on(true)
			for !rcc.Rcc.Cr.GetRc48rdy() {
			}
			rcc.Rcc.D2ccip2r.SetUsbsrc(3) // hsi48_ck (RC48)
		}
		if rcc.Rcc.D2ccip2r.GetUsbsrc() == 3 && !c.cfg.DisableCRS {
			rcc.Rcc.Apb1henr.SetCrsen(true)
			_ = rcc.Rcc.Apb1henr.Load()
			crs.Crs.Cr.SetCen(false)
			// SYNCSRC: 2 = OTG1_HS SOF, 3 = OTG2_FS SOF; RELOAD = 48MHz/1kHz - 1 = 47999; FELIM = 34.
			syncSrc := uint8(2 + c.index)
			crs.Crs.Cfgr.SetReload(47999)
			crs.Crs.Cfgr.SetFelim(34)
			crs.Crs.Cfgr.SetSyncdiv(0)
			crs.Crs.Cfgr.SetSyncpol(false)
			crs.Crs.Cfgr.SetSyncsrc(syncSrc)
			crs.Crs.Cr.SetAutotrimen(true)
			crs.Crs.Cr.SetCen(true)
		}
	}

	// 3. Configure GPIO pins and AHB1 OTG clocks.
	if c.index == 0 {
		if c.cfg.PHY == PHYExternalULPI {
			u := c.cfg.ULPI
			if u.CLK == pin.NoPin {
				u.CLK = pin.PA5
			}
			if u.D0 == pin.NoPin {
				u.D0 = pin.PA3
			}
			if u.D1 == pin.NoPin {
				u.D1 = pin.PB0
			}
			if u.D2 == pin.NoPin {
				u.D2 = pin.PB1
			}
			if u.D3 == pin.NoPin {
				u.D3 = pin.PB10
			}
			if u.D4 == pin.NoPin {
				u.D4 = pin.PB11
			}
			if u.D5 == pin.NoPin {
				u.D5 = pin.PB12
			}
			if u.D6 == pin.NoPin {
				u.D6 = pin.PB13
			}
			if u.D7 == pin.NoPin {
				u.D7 = pin.PB5
			}
			if u.STP == pin.NoPin {
				u.STP = pin.PC0
			}
			if u.DIR == pin.NoPin {
				u.DIR = pin.PI11
			}
			if u.NXT == pin.NoPin {
				u.NXT = pin.PH4
			}
			for _, p := range []pin.Pin{u.CLK, u.D0, u.D1, u.D2, u.D3, u.D4, u.D5, u.D6, u.D7, u.STP, u.DIR, u.NXT} {
				configureAltPin(p, pin.Alt10)
			}
			rcc.Rcc.Ahb1enr.SetUsb1ulpien(true)
			rcc.Rcc.Ahb1lpenr.SetUsb1ulpilpen(true)
		} else {
			dm, dp := c.cfg.DM, c.cfg.DP
			if dm == pin.NoPin {
				dm = pin.PB14
			}
			if dp == pin.NoPin {
				dp = pin.PB15
			}
			configureAltPin(dm, pin.Alt12)
			configureAltPin(dp, pin.Alt12)
			// Disable ULPI clock in CSleep so WFI never stalls OTG1_HS in internal FS mode.
			rcc.Rcc.Ahb1enr.SetUsb1ulpien(false)
			rcc.Rcc.Ahb1lpenr.SetUsb1ulpilpen(false)
		}
		rcc.Rcc.Ahb1enr.SetUsb1otgen(true)
		_ = rcc.Rcc.Ahb1enr.Load()
		// Start from the controller's reset state: a bootloader that ran
		// USB before this program (the GIGA's DFU bootloader, say) leaves
		// the core configured.
		rcc.Rcc.Ahb1rstr.SetUsb1otgrst(true)
		_ = rcc.Rcc.Ahb1rstr.Load()
		rcc.Rcc.Ahb1rstr.SetUsb1otgrst(false)
		_ = rcc.Rcc.Ahb1rstr.Load()
	} else {
		dm, dp := c.cfg.DM, c.cfg.DP
		if dm == pin.NoPin {
			dm = pin.PA11
		}
		if dp == pin.NoPin {
			dp = pin.PA12
		}
		configureAltPin(dm, pin.Alt10)
		configureAltPin(dp, pin.Alt10)
		rcc.Rcc.Ahb1lpenr.SetUsb2ulpilpen(false)
		rcc.Rcc.Ahb1enr.SetUsb2otgen(true)
		_ = rcc.Rcc.Ahb1enr.Load()
		// See above: start from the controller's reset state.
		rcc.Rcc.Ahb1rstr.SetUsb2otgrst(true)
		_ = rcc.Rcc.Ahb1rstr.Load()
		rcc.Rcc.Ahb1rstr.SetUsb2otgrst(false)
		_ = rcc.Rcc.Ahb1rstr.Load()
	}
}

func delayCycles(cycles int) {
	for i := 0; i < cycles; i++ {
		asm.Inline(`nop`)
	}
}

// Start implements usb.DeviceController: it enables clocks, pins and the
// PHY, initializes the core in device mode and attaches to the bus.
func (c *OTG) Start() error {
	if c.started {
		return nil
	}
	c.started = true

	c.configurePinsAndClocks()
	ulpi := c.cfg.PHY == PHYExternalULPI
	c.SetConfig(dwc2.Config{
		Base:        c.baseAddr,
		FIFO:        fifoLayout,
		HighSpeed:   ulpi,
		ForceBValid: !c.cfg.VbusSensing,
	})

	glb := otg_hs_global.Instances[c.index]
	if ulpi {
		glb.Otghsgccfg.SetPwrdwn(false)
	}
	c.SelectPHY(ulpi)
	c.SoftReset()

	// Power up the internal transceiver and set up VBUS detection.
	if !ulpi {
		glb.Otghsgccfg.SetPwrdwn(true)
	}
	glb.Otghsgccfg.SetVbden(c.cfg.VbusSensing)

	c.InitDevice()

	c.irq.SetPriority(0x80)
	c.irq.Enable()
	c.Connect()
	return nil
}

// Stop implements usb.DeviceController.
func (c *OTG) Stop() {
	if !c.started {
		return
	}
	c.irq.Disable()
	c.Disconnect()
	// Allow ~4 ms at 480 MHz for the USB host hub to detect D+ pull-up removal.
	delayCycles(600_000)
	c.started = false
}

func (c *OTG) SerialNumber(dst []byte) int {
	const hexDigits = "0123456789ABCDEF"
	// STM32H7x7 96-bit factory unique device ID at 0x1FF1E800.
	uid := (*[3]uint32)(unsafe.Pointer(uintptr(0x1FF1E800)))
	pos := 0
	for i := 0; i < 3; i++ {
		w := uid[i]
		for shift := 28; shift >= 0; shift -= 4 {
			if pos >= len(dst) {
				return pos
			}
			dst[pos] = hexDigits[(w>>uint(shift))&0xF]
			pos++
		}
	}
	return pos
}

//sigo:interrupt otgHsHandler OtgHsHandler
func otgHsHandler() {
	usbControllers[0].HandleIRQ()
}

//sigo:interrupt otgFsHandler OtgFsHandler
func otgFsHandler() {
	usbControllers[1].HandleIRQ()
}
