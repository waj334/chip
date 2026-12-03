//go:build stm32h7x7 && cortexm7

package usb

import (
	"asm"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	stm32h7x7 "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/crs"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/otg_hs_device"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/otg_hs_global"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/otg_hs_pwrclk"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/pwr"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/rcc"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepin "pkg.si-go.dev/chip/core/hal/pin"
	halusb "pkg.si-go.dev/chip/core/hal/usb"
)

const numEndpoints = 4

// PHYMode selects the transceiver interface for an STM32H7x7 USB OTG controller.
type PHYMode uint8

const (
	// PHYInternalFS uses the on-chip Full-Speed (12 Mbps) USB transceiver.
	// Supported on both USB1 (OTG1_HS, default PB14/PB15 AF12) and USB2 (OTG2_FS, default PA11/PA12 AF10).
	PHYInternalFS PHYMode = iota

	// PHYExternalULPI uses an external High-Speed (480 Mbps) ULPI transceiver on USB1 (OTG1_HS).
	PHYExternalULPI
)

// ULPIPins specifies the 12 ULPI transceiver pins used when PHY == PHYExternalULPI on USB1.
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

	// Optional Full-Speed D-/D+ pin overrides (defaults to PB14/PB15 on USB1, PA11/PA12 on USB2).
	DM pin.Pin
	DP pin.Pin

	// Optional external ULPI pin overrides when PHY == PHYExternalULPI on USB1.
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

// Controller drives one of the STM32H7x7 Synopsys DWC2 USB OTG peripherals in Device mode.
type Controller struct {
	index      uint8
	baseAddr   uintptr
	irq        cortexm.Interrupt
	configured bool
	started    bool
	cfg        Config
	callbacks  halusb.DeviceCallbacks

	maxPkt   [numEndpoints]uint16
	setupBuf [8]byte
	rxBuf    [numEndpoints][512]byte
	rxLen    [numEndpoints]int
	txBuf    [numEndpoints][256]byte
	txPos    [numEndpoints]int
	txLen    [numEndpoints]int
	needZLP  [numEndpoints]bool
}

var (
	usbControllers = [2]Controller{
		{index: 0, baseAddr: 0x40040000, irq: stm32h7x7.IrqOtgHs},
		{index: 1, baseAddr: 0x40080000, irq: stm32h7x7.IrqOtgFs},
	}

	// USB1 is the STM32H7x7 OTG1_HS controller at 0x40040000 (supports Internal FS or External ULPI HS).
	USB1 = &usbControllers[0]

	// USB2 is the STM32H7x7 OTG2_FS controller at 0x40080000 (Internal FS on PA11/PA12; USB-C port on Arduino GIGA R1).
	USB2 = &usbControllers[1]

	// OTG_HS and OTG_FS are aliases matching STM32 reference manual nomenclature.
	OTG_HS = USB1
	OTG_FS = USB2
)

// Configure stores controller hardware options prior to Start.
// Calling Configure is optional; Start applies default Internal FS settings automatically if omitted.
func (c *Controller) Configure(cfg Config) error {
	if c.index == 1 && cfg.PHY == PHYExternalULPI {
		return corehal.ErrInvalidConfig
	}
	c.cfg = cfg
	c.configured = true
	return nil
}

func (c *Controller) SetCallbacks(cb halusb.DeviceCallbacks) {
	c.callbacks = cb
}

func configureAltPin(p pin.Pin, af corepin.Mode) {
	if p == pin.NoPin {
		return
	}
	rcc.Rcc.Ahb4enr.StoreBits(1 << uint(p.Group()))
	_ = rcc.Rcc.Ahb4enr.Load()
	p.SetOutputMode(pin.PushPull)
	p.SetPullMode(pin.NoPull)
	p.SetSpeedMode(pin.VeryHighSpeed)
	p.SetMode(pin.AltFunction | af)
}

func (c *Controller) configurePinsAndClocks() {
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
			// SYNCSRC: 2 = USB1 SOF, 3 = USB2 SOF; RELOAD = 48MHz/1kHz - 1 = 47999; FELIM = 34.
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
	}
}

func delayCycles(cycles int) {
	for i := 0; i < cycles; i++ {
		asm.Inline(`nop`)
	}
}

func (c *Controller) flushTxFIFO(num uint8) {
	glb := otg_hs_global.Instances[c.index]
	glb.Otghsgrstctl.Store((uint32(num&0x1F) << otg_hs_global.RegisterOtghsgrstctlFieldTxfnumShift) |
		otg_hs_global.RegisterOtghsgrstctlFieldTxfflshMask)
	for i := 0; i < 200_000 && glb.Otghsgrstctl.GetTxfflsh(); i++ {
		asm.Inline(`nop`)
	}
	delayCycles(200)
}

func (c *Controller) flushRxFIFO() {
	glb := otg_hs_global.Instances[c.index]
	glb.Otghsgrstctl.Store(otg_hs_global.RegisterOtghsgrstctlFieldRxfflshMask)
	for i := 0; i < 200_000 && glb.Otghsgrstctl.GetRxfflsh(); i++ {
		asm.Inline(`nop`)
	}
	delayCycles(200)
}

func (c *Controller) Start() error {
	if c.started {
		return nil
	}
	c.started = true

	c.configurePinsAndClocks()

	glb := otg_hs_global.Instances[c.index]
	dev := otg_hs_device.Instances[c.index]
	pwrclk := otg_hs_pwrclk.Instances[c.index]

	// 1. Mask global AHB interrupt during core initialization.
	glb.Otghsgahbcfg.SetGint(false)

	// 2. Select PHY interface before soft-resetting the DWC2 core.
	if c.cfg.PHY == PHYExternalULPI {
		glb.Otghsgccfg.SetPwrdwn(false)
		gusb := glb.Otghsgusbcfg.Load()
		gusb &^= otg_hs_global.RegisterOtghsgusbcfgFieldPhyselMask |
			otg_hs_global.RegisterOtghsgusbcfgFieldUlpievbusdMask |
			otg_hs_global.RegisterOtghsgusbcfgFieldUlpievbusiMask
		glb.Otghsgusbcfg.Store(gusb)
	} else {
		glb.Otghsgusbcfg.StoreBits(otg_hs_global.RegisterOtghsgusbcfgFieldPhyselMask)
	}

	// 3. Wait for AHB master idle and issue core soft reset (CSRST).
	for i := 0; i < 500_000 && !glb.Otghsgrstctl.GetAhbidl(); i++ {
		asm.Inline(`nop`)
	}
	glb.Otghsgrstctl.SetCsrst(true)
	for i := 0; i < 500_000 && glb.Otghsgrstctl.GetCsrst(); i++ {
		asm.Inline(`nop`)
	}
	delayCycles(50_000)

	// 4. Configure internal transceiver power-up and VBUS / B-session override.
	if c.cfg.PHY == PHYInternalFS {
		glb.Otghsgccfg.SetPwrdwn(true)
	}
	if c.cfg.VbusSensing {
		glb.Otghsgccfg.SetVbden(true)
		glb.Otghsgotgctl.SetBvaloen(false)
	} else {
		glb.Otghsgccfg.SetVbden(false)
		glb.Otghsgotgctl.SetBvaloval(true)
		glb.Otghsgotgctl.SetBvaloen(true)
	}

	// 5. Force Device mode and configure USB turnaround time (TRDT = 9).
	glb.Otghsgusbcfg.SetFhmod(false)
	glb.Otghsgusbcfg.SetFdmod(true)
	glb.Otghsgusbcfg.SetTrdt(9)
	for i := 0; i < 2_000_000 && glb.Otghsgintsts.GetCmod(); i++ {
		asm.Inline(`nop`)
	}

	// 6. Ungate PHY clock and keep D+ soft-disconnected while configuring FIFOs/endpoints.
	pwrclk.Otghspcgcr.Store(0)
	dev.Otghsdctl.SetSdis(true)

	// 7. Set Device speed (0 = High Speed 480 Mbps on ULPI, 3 = Full Speed 12 Mbps on internal PHY).
	dev.Otghsdcfg.SetDad(0)
	if c.cfg.PHY == PHYExternalULPI {
		dev.Otghsdcfg.SetDspd(0)
	} else {
		dev.Otghsdcfg.SetDspd(3)
	}

	// 8. Partition the 4 KB (1024-word) dedicated FIFO RAM:
	//    RxFIFO  = 256 words (1024 B) @ 0
	//    TxFIFO0 =  64 words ( 256 B) @ 256
	//    TxFIFO1 =  64 words ( 256 B) @ 320
	//    TxFIFO2 = 128 words ( 512 B) @ 384
	//    TxFIFO3 = 128 words ( 512 B) @ 512
	glb.Otghsgrxfsiz.Store(256)
	glb.Otghsdieptxf0device().Store((64 << 16) | 256)
	glb.Otghsdieptxf1.Store((64 << 16) | 320)
	glb.Otghsdieptxf2.Store((128 << 16) | 384)
	glb.Otghsdieptxf3.Store((128 << 16) | 512)

	c.flushTxFIFO(0x10)
	c.flushRxFIFO()

	// 9. Clear all pending endpoint and core interrupts.
	dev.Otghsdiepmsk.Store(0)
	dev.Otghsdoepmsk.Store(0)
	dev.Otghsdaintmsk.Store(0)
	dev.Otghsdiepempmsk.Store(0)
	for ep := 0; ep < 9; ep++ {
		dev.Inendpoint[ep].Diepint.Store(0xFB7F)
		dev.Outendpoint[ep].Doepint.Store(0xFB7F)
	}
	glb.Otghsgotgint.Store(0xFFFFFFFF)
	glb.Otghsgintsts.Store(0xBFFFFFFF)

	// 10. Unmask Device-mode endpoint and core interrupts.
	dev.Otghsdiepmsk.Store(otg_hs_device.RegisterOtghsdiepmskFieldXfrcmMask)
	dev.Otghsdoepmsk.Store(otg_hs_device.RegisterOtghsdoepmskFieldXfrcmMask |
		otg_hs_device.RegisterOtghsdoepmskFieldStupmMask)

	glb.Otghsgintmsk.Store(
		otg_hs_global.RegisterOtghsgintmskFieldUsbrstMask |
			otg_hs_global.RegisterOtghsgintmskFieldEnumdnemMask |
			otg_hs_global.RegisterOtghsgintmskFieldRxflvlmMask |
			otg_hs_global.RegisterOtghsgintmskFieldIepintMask |
			otg_hs_global.RegisterOtghsgintmskFieldOepintMask |
			otg_hs_global.RegisterOtghsgintmskFieldUsbsuspmMask |
			otg_hs_global.RegisterOtghsgintmskFieldWuimMask,
	)

	c.irq.SetPriority(0x80)
	c.irq.Enable()

	// 11. Enable global AHB interrupt and attach D+ pull-up (clear Soft Disconnect).
	glb.Otghsgahbcfg.SetGint(true)
	dev.Otghsdctl.SetSdis(false)
	return nil
}

func (c *Controller) Stop() {
	if !c.started {
		return
	}
	c.irq.Disable()
	glb := otg_hs_global.Instances[c.index]
	dev := otg_hs_device.Instances[c.index]
	glb.Otghsgahbcfg.SetGint(false)
	dev.Otghsdctl.SetSdis(true)
	// Allow ~4 ms at 480 MHz for the USB host hub to detect D+ pull-up removal.
	delayCycles(600_000)
	c.started = false
}

func (c *Controller) SetAddress(addr uint8) {
	// Synopsys DWC2 latches DCFG.DAD for the transaction following the current
	// control Status stage, so program DAD immediately on SET_ADDRESS SETUP.
	otg_hs_device.Instances[c.index].Otghsdcfg.SetDad(addr & 0x7F)
}

func (c *Controller) EnableSOF(enabled bool) {
	otg_hs_global.Instances[c.index].Otghsgintmsk.SetSofm(enabled)
}

func mapDWC2EndpointType(t halusb.EndpointType) uint32 {
	switch t {
	case halusb.EndpointControl:
		return 0
	case halusb.EndpointIsochronous:
		return 1
	case halusb.EndpointBulk:
		return 2
	case halusb.EndpointInterrupt:
		return 3
	default:
		return 0
	}
}

func (c *Controller) armEP0Setup() {
	dev := otg_hs_device.Instances[c.index]
	// STUPCNT = 3, PKTCNT = 1, XFRSIZ = 64 bytes.
	dev.Outendpoint[0].Doeptsiz.Store((3 << 29) | (1 << 19) | 64)
	ctl := dev.Outendpoint[0].Doepctl.Load() &^ otg_hs_device.RegisterDoepctlFieldStallMask
	dev.Outendpoint[0].Doepctl.Store(
		ctl |
			otg_hs_device.RegisterDoepctlFieldUsbaepMask |
			otg_hs_device.RegisterDoepctlFieldCnakMask |
			otg_hs_device.RegisterDoepctlFieldEpenaMask,
	)
}

func (c *Controller) ConfigureEndpoint(ep uint8, epType halusb.EndpointType, inEnabled, outEnabled bool, maxPacketSize uint16) {
	if ep >= numEndpoints {
		return
	}
	dev := otg_hs_device.Instances[c.index]

	if ep == 0 {
		c.maxPkt[0] = 64
		// On EP0, MPSIZ[1:0] = 00 encodes 64 bytes.
		dev.Inendpoint[0].Diepctl.Store(
			otg_hs_device.RegisterDiepctlFieldUsbaepMask |
				otg_hs_device.RegisterDiepctlFieldSnakMask,
		)
		dev.Otghsdaintmsk.StoreBits((1 << 0) | (1 << 16))
		c.armEP0Setup()
		return
	}

	if maxPacketSize == 0 {
		maxPacketSize = 64
	}
	c.maxPkt[ep] = maxPacketSize
	dwType := mapDWC2EndpointType(epType)

	if epType == halusb.EndpointDisabled {
		dev.Inendpoint[ep].Diepctl.ClearBits(otg_hs_device.RegisterDiepctlFieldUsbaepMask)
		dev.Outendpoint[ep].Doepctl.ClearBits(otg_hs_device.RegisterDoepctlFieldUsbaepMask)
		dev.Otghsdaintmsk.ClearBits((1 << ep) | (1 << (16 + ep)))
		return
	}

	if inEnabled {
		dev.Inendpoint[ep].Diepctl.Store(
			uint32(maxPacketSize&0x7FF) |
				otg_hs_device.RegisterDiepctlFieldUsbaepMask |
				(dwType << otg_hs_device.RegisterDiepctlFieldEptypShift) |
				(uint32(ep) << otg_hs_device.RegisterDiepctlFieldTxfnumShift) |
				otg_hs_device.RegisterDiepctlFieldSd0pidsevnfrmMask |
				otg_hs_device.RegisterDiepctlFieldSnakMask,
		)
		dev.Otghsdaintmsk.StoreBits(1 << ep)
	}
	if outEnabled {
		dev.Outendpoint[ep].Doepctl.Store(
			uint32(maxPacketSize&0x7FF) |
				otg_hs_device.RegisterDoepctlFieldUsbaepMask |
				(dwType << otg_hs_device.RegisterDoepctlFieldEptypShift) |
				otg_hs_device.RegisterDoepctlFieldSd0pidsevnfrmMask |
				otg_hs_device.RegisterDoepctlFieldSnakMask,
		)
		dev.Otghsdaintmsk.StoreBits(1 << (16 + ep))
	}
}

func (c *Controller) ArmOut(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	c.rxLen[ep] = 0
	if ep == 0 {
		c.armEP0Setup()
		return
	}
	dev := otg_hs_device.Instances[c.index]
	mps := uint32(c.maxPkt[ep])
	if mps == 0 {
		mps = 64
	}
	dev.Outendpoint[ep].Doeptsiz.Store((1 << 19) | mps)
	ctl := dev.Outendpoint[ep].Doepctl.Load() &^ otg_hs_device.RegisterDoepctlFieldStallMask
	dev.Outendpoint[ep].Doepctl.Store(
		ctl |
			otg_hs_device.RegisterDoepctlFieldCnakMask |
			otg_hs_device.RegisterDoepctlFieldEpenaMask,
	)
}

func (c *Controller) dfifo(ep uint8) *uint32 {
	return (*uint32)(unsafe.Pointer(c.baseAddr + 0x1000 + uintptr(ep)*0x1000))
}

func (c *Controller) writeTxFIFO(ep uint8) {
	dev := otg_hs_device.Instances[c.index]
	fifo := c.dfifo(ep)

	for c.txPos[ep] < c.txLen[ep] {
		rem := c.txLen[ep] - c.txPos[ep]
		pktSize := int(c.maxPkt[ep])
		if pktSize == 0 {
			pktSize = 64
		}
		chunk := rem
		if chunk > pktSize {
			chunk = pktSize
		}
		words := (chunk + 3) / 4
		avail := int(dev.Inendpoint[ep].Dtxfsts.GetIneptfsav())
		if avail < words {
			dev.Otghsdiepempmsk.StoreBits(1 << ep)
			return
		}
		pos := c.txPos[ep]
		for w := 0; w < words; w++ {
			base := pos + w*4
			var word uint32
			if base < c.txLen[ep] {
				word |= uint32(c.txBuf[ep][base])
			}
			if base+1 < c.txLen[ep] {
				word |= uint32(c.txBuf[ep][base+1]) << 8
			}
			if base+2 < c.txLen[ep] {
				word |= uint32(c.txBuf[ep][base+2]) << 16
			}
			if base+3 < c.txLen[ep] {
				word |= uint32(c.txBuf[ep][base+3]) << 24
			}
			volatile.StoreUint32(fifo, word)
		}
		c.txPos[ep] += chunk
	}
	dev.Otghsdiepempmsk.ClearBits(1 << ep)
}

func (c *Controller) Send(ep uint8, data []byte, zlpIfExactMultiple bool) {
	if ep >= numEndpoints {
		return
	}
	if len(data) == 0 {
		c.needZLP[ep] = false
		c.SendZLP(ep)
		return
	}

	n := len(data)
	if n > len(c.txBuf[ep]) {
		n = len(c.txBuf[ep])
	}
	// On EP0, DIEPTSIZ0.XFRSIZ is 7 bits (max 127 bytes).
	if ep == 0 && n > 127 {
		n = 127
	}
	for i := 0; i < n; i++ {
		c.txBuf[ep][i] = data[i]
	}
	c.txPos[ep] = 0
	c.txLen[ep] = n

	pktSize := int(c.maxPkt[ep])
	if pktSize == 0 {
		pktSize = 64
	}
	c.needZLP[ep] = zlpIfExactMultiple && (n%pktSize) == 0

	pktCnt := (n + pktSize - 1) / pktSize
	dev := otg_hs_device.Instances[c.index]
	dev.Inendpoint[ep].Dieptsiz.Store((uint32(pktCnt) << 19) | uint32(n))
	ctl := dev.Inendpoint[ep].Diepctl.Load() &^ otg_hs_device.RegisterDiepctlFieldStallMask
	dev.Inendpoint[ep].Diepctl.Store(
		ctl |
			otg_hs_device.RegisterDiepctlFieldCnakMask |
			otg_hs_device.RegisterDiepctlFieldEpenaMask,
	)

	c.writeTxFIFO(ep)
}

func (c *Controller) SendZLP(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	c.txPos[ep] = 0
	c.txLen[ep] = 0
	dev := otg_hs_device.Instances[c.index]
	dev.Inendpoint[ep].Dieptsiz.Store(1 << 19)
	ctl := dev.Inendpoint[ep].Diepctl.Load() &^ otg_hs_device.RegisterDiepctlFieldStallMask
	dev.Inendpoint[ep].Diepctl.Store(
		ctl |
			otg_hs_device.RegisterDiepctlFieldCnakMask |
			otg_hs_device.RegisterDiepctlFieldEpenaMask,
	)
}

func (c *Controller) Stall(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	dev := otg_hs_device.Instances[c.index]
	dev.Inendpoint[ep].Diepctl.StoreBits(otg_hs_device.RegisterDiepctlFieldStallMask)
	dev.Outendpoint[ep].Doepctl.StoreBits(otg_hs_device.RegisterDoepctlFieldStallMask)
	if ep == 0 {
		c.armEP0Setup()
	}
}

func (c *Controller) SerialNumber(dst []byte) int {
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

func (c *Controller) drainRxFIFO() {
	glb := otg_hs_global.Instances[c.index]
	fifo := c.dfifo(0)

	for glb.Otghsgintsts.GetRxflvl() {
		stsp := glb.Otghsgrxstspdevice().Load()
		ep := uint8(stsp & 0xF)
		bcnt := int((stsp >> 4) & 0x7FF)
		pktsts := (stsp >> 17) & 0xF
		words := (bcnt + 3) / 4

		switch pktsts {
		case 6: // SETUP packet received
			for w := 0; w < words; w++ {
				word := volatile.LoadUint32(fifo)
				if w < 2 {
					c.setupBuf[w*4] = byte(word)
					c.setupBuf[w*4+1] = byte(word >> 8)
					c.setupBuf[w*4+2] = byte(word >> 16)
					c.setupBuf[w*4+3] = byte(word >> 24)
				}
			}

		case 2: // OUT data packet received
			if ep < numEndpoints {
				pos := c.rxLen[ep]
				for w := 0; w < words; w++ {
					word := volatile.LoadUint32(fifo)
					for b := 0; b < 4 && (w*4+b) < bcnt; b++ {
						if pos < len(c.rxBuf[ep]) {
							c.rxBuf[ep][pos] = byte(word >> uint(b*8))
							pos++
						}
					}
				}
				c.rxLen[ep] = pos
			} else {
				for w := 0; w < words; w++ {
					_ = volatile.LoadUint32(fifo)
				}
			}

		default:
			for w := 0; w < words; w++ {
				_ = volatile.LoadUint32(fifo)
			}
		}
	}
}

func (c *Controller) handleIRQ() {
	glb := otg_hs_global.Instances[c.index]
	dev := otg_hs_device.Instances[c.index]

	gint := glb.Otghsgintsts.Load() & glb.Otghsgintmsk.Load()
	if gint == 0 {
		return
	}

	if (gint & otg_hs_global.RegisterOtghsgintstsFieldUsbrstMask) != 0 {
		glb.Otghsgintsts.Store(otg_hs_global.RegisterOtghsgintstsFieldUsbrstMask)
		dev.Otghsdctl.ClearBits(otg_hs_device.RegisterOtghsdctlFieldRwusigMask)
		c.flushTxFIFO(0x10)
		for ep := 0; ep < numEndpoints; ep++ {
			dev.Inendpoint[ep].Diepint.Store(0xFB7F)
			dev.Outendpoint[ep].Doepint.Store(0xFB7F)
			c.rxLen[ep] = 0
			c.txPos[ep] = 0
			c.txLen[ep] = 0
			c.needZLP[ep] = false
		}
		dev.Otghsdiepempmsk.Store(0)
		dev.Otghsdcfg.SetDad(0)
		if c.callbacks.OnBusReset != nil {
			c.callbacks.OnBusReset(c.callbacks.Context)
		}
	}

	if (gint & otg_hs_global.RegisterOtghsgintstsFieldEnumdneMask) != 0 {
		glb.Otghsgintsts.Store(otg_hs_global.RegisterOtghsgintstsFieldEnumdneMask)
		glb.Otghsgusbcfg.SetTrdt(9)
	}

	if (gint & otg_hs_global.RegisterOtghsgintstsFieldRxflvlMask) != 0 {
		c.drainRxFIFO()
	}

	if (gint & otg_hs_global.RegisterOtghsgintstsFieldOepintMask) != 0 {
		oepBits := (dev.Otghsdaint.Load() & dev.Otghsdaintmsk.Load()) >> 16
		for ep := uint8(0); ep < numEndpoints; ep++ {
			if (oepBits & (1 << ep)) == 0 {
				continue
			}
			oepint := dev.Outendpoint[ep].Doepint.Load()
			dev.Outendpoint[ep].Doepint.Store(oepint)

			if ep == 0 && (oepint&otg_hs_device.RegisterDoepintFieldStupMask) != 0 {
				c.rxLen[0] = 0
				if c.callbacks.OnSetup != nil {
					c.callbacks.OnSetup(c.callbacks.Context, halusb.ParseSetupPacket(c.setupBuf))
				}
				// Ensure EP0 OUT stays armed for the next SETUP even after no-data control requests.
				if !dev.Outendpoint[0].Doepctl.GetEpena() {
					c.armEP0Setup()
				}
			} else if (oepint & otg_hs_device.RegisterDoepintFieldXfrcMask) != 0 {
				n := c.rxLen[ep]
				c.rxLen[ep] = 0
				if c.callbacks.OnTransferComplete != nil {
					c.callbacks.OnTransferComplete(c.callbacks.Context, ep, false, c.rxBuf[ep][:n])
				}
				if ep == 0 && !dev.Outendpoint[0].Doepctl.GetEpena() {
					c.armEP0Setup()
				}
			}
		}
	}

	if (gint & otg_hs_global.RegisterOtghsgintstsFieldIepintMask) != 0 {
		iepBits := (dev.Otghsdaint.Load() & dev.Otghsdaintmsk.Load()) & 0xFFFF
		empMsk := dev.Otghsdiepempmsk.Load()
		for ep := uint8(0); ep < numEndpoints; ep++ {
			if (iepBits & (1 << ep)) == 0 {
				continue
			}
			iepint := dev.Inendpoint[ep].Diepint.Load()
			dev.Inendpoint[ep].Diepint.Store(iepint &^ otg_hs_device.RegisterDiepintFieldTxfeMask)

			if (iepint&otg_hs_device.RegisterDiepintFieldTxfeMask) != 0 && (empMsk&(1<<ep)) != 0 {
				c.writeTxFIFO(ep)
			}
			if (iepint & otg_hs_device.RegisterDiepintFieldXfrcMask) != 0 {
				dev.Otghsdiepempmsk.ClearBits(1 << ep)
				if c.needZLP[ep] {
					c.needZLP[ep] = false
					c.SendZLP(ep)
				} else if c.callbacks.OnTransferComplete != nil {
					c.callbacks.OnTransferComplete(c.callbacks.Context, ep, true, nil)
				}
			}
		}
	}

	if (gint & otg_hs_global.RegisterOtghsgintstsFieldSofMask) != 0 {
		glb.Otghsgintsts.Store(otg_hs_global.RegisterOtghsgintstsFieldSofMask)
		if c.callbacks.OnSOF != nil {
			c.callbacks.OnSOF(c.callbacks.Context)
		}
	}

	if (gint & otg_hs_global.RegisterOtghsgintstsFieldUsbsuspMask) != 0 {
		glb.Otghsgintsts.Store(otg_hs_global.RegisterOtghsgintstsFieldUsbsuspMask)
	}
	if (gint & otg_hs_global.RegisterOtghsgintstsFieldWkuintMask) != 0 {
		glb.Otghsgintsts.Store(otg_hs_global.RegisterOtghsgintstsFieldWkuintMask)
	}
}

//sigo:interrupt otgHsHandler OtgHsHandler
func otgHsHandler() {
	usbControllers[0].handleIRQ()
}

//sigo:interrupt otgFsHandler OtgFsHandler
func otgFsHandler() {
	usbControllers[1].handleIRQ()
}
