//go:build esp32s2

// Package usb drives the ESP32-S2's USB 1.1 OTG controller (a Synopsys
// DWC2) in device mode, through its internal full-speed PHY on GPIO19
// (D-) and GPIO20 (D+). The device logic is the shared dwc2.Core; this
// package adds the clock, the PHY in the USB_WRAP block and the OTG input
// signals, which reach the controller through the GPIO matrix.
package usb

import (
	"unsafe"
	"volatile"

	halusb "pkg.si-go.dev/chip/core/hal/usb"
	"pkg.si-go.dev/chip/core/usb/dwc2"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2/hal/pin"
)

var _ halusb.DeviceController = (*OTG)(nil)

const (
	otgBase = 0x6008_0000

	rtcUSBConf                = 0x3F40_810C
	rtcUSBPadPullOverride     = 1 << 5
	rtcUSBPadEnableOverride   = 1 << 11
	rtcUSBTxEnOverride        = 1 << 16
	rtcUSBResetDisable        = 1 << 17
	rtcUSBIOMuxResetDisable   = 1 << 18
	rtcUSBOverridePersistMask = rtcUSBPadPullOverride | rtcUSBPadEnableOverride |
		rtcUSBTxEnOverride | rtcUSBResetDisable | rtcUSBIOMuxResetDisable

	usbWrapOTGConf         = 0x3F43_9000
	usbWrapPHYSel          = 1 << 2  // 0: internal PHY
	usbWrapExchgOverride   = 1 << 5  // software D+/D- swap override
	usbWrapVrefOverride    = 1 << 11 // software input threshold override
	usbWrapPadPullOverride = 1 << 12 // software D+/D- pull override
	usbWrapDpPullUp        = 1 << 13
	usbWrapDpPullDown      = 1 << 14
	usbWrapDmPullUp        = 1 << 15
	usbWrapDmPullDown      = 1 << 16
	usbWrapPullMask        = usbWrapDpPullUp | usbWrapDpPullDown | usbWrapDmPullUp | usbWrapDmPullDown
	usbWrapPadEn           = 1 << 18 // USB function on GPIO19/20
	usbWrapAHBClkForceOn   = 1 << 19
	usbWrapPHYClkForceOn   = 1 << 20
	usbWrapClkEn           = 1 << 31

	efuseMAC0 = 0x3F41_A044 // RD_MAC_SPI_SYS_0: MAC bytes 2..5
	efuseMAC1 = 0x3F41_A048 // RD_MAC_SPI_SYS_1: MAC bytes 0..1 in bits 0..15
)

// OTG input signals of the GPIO matrix (ESP-IDF gpio_sig_map.h).
const (
	sigOTGIDDig     pin.Signal = 64
	sigOTGAValid    pin.Signal = 65
	sigSRPBValid    pin.Signal = 66
	sigOTGVBusValid pin.Signal = 67
	sigSRPSessEnd   pin.Signal = 68
)

// fifoLayout partitions the 1 KB (256-word) FIFO RAM: a 512-byte receive
// FIFO and one 64-byte (full-speed packet) transmit FIFO for each of the
// IN endpoints 0..4. The controller has at most five IN endpoints in use.
var fifoLayout = dwc2.FIFOLayout{
	RxWords: 128,
	TxWords: [dwc2.MaxEndpoints]uint16{16, 16, 16, 16, 16, 0},
}

// OTG is the ESP32-S2's USB OTG controller in device mode.
type OTG struct {
	dwc2.Core

	started bool
}

// USB0 is the chip's only USB controller.
var USB0 = &OTG{}

func reg(addr uintptr) *uint32 { return (*uint32)(unsafe.Pointer(addr)) }

// Start implements usb.DeviceController: it clocks the controller, routes
// it to the internal PHY, initializes the core in device mode and attaches
// to the bus.
func (c *OTG) Start() error {
	if c.started {
		return nil
	}
	c.started = true

	// Clear any RTC USB pad overrides or reset-disable ("USB persist") flags
	// left behind by the ROM USB-OTG loader.
	volatile.StoreUint32(reg(rtcUSBConf), volatile.LoadUint32(reg(rtcUSBConf))&^rtcUSBOverridePersistMask)

	esp32s2.PeriphUSB.Reset()

	// Full-speed USB pads use maximum pad drive strength (40 mA).
	pin.GPIO19.SetDriveStrength(pin.Drive40mA)
	pin.GPIO20.SetDriveStrength(pin.Drive40mA)

	// Force the USB wrapper clocks on, route the internal PHY to GPIO19/20,
	// and briefly hold both D+ and D- unpulled so the host hub cleanly sees
	// any prior ROM USB-OTG session detach before we re-enumerate.
	conf := volatile.LoadUint32(reg(usbWrapOTGConf))
	conf &^= usbWrapPHYSel | usbWrapExchgOverride | usbWrapVrefOverride | usbWrapPullMask
	conf |= usbWrapPadEn | usbWrapAHBClkForceOn | usbWrapPHYClkForceOn | usbWrapClkEn
	volatile.StoreUint32(reg(usbWrapOTGConf), conf|usbWrapPadPullOverride)
	esp32s2.DelayMicros(15_000)
	volatile.StoreUint32(reg(usbWrapOTGConf), conf&^usbWrapPadPullOverride)

	// Device mode on a B connector with VBUS present: the OTG inputs come
	// from constants, as ESP-IDF sets them (the board does not route VBUS
	// to the chip).
	pin.ConnectInputConstant(sigOTGIDDig, true)
	pin.ConnectInputConstant(sigSRPBValid, true)
	pin.ConnectInputConstant(sigOTGVBusValid, true)
	pin.ConnectInputConstant(sigOTGAValid, false)
	pin.ConnectInputConstant(sigSRPSessEnd, false)

	c.SetConfig(dwc2.Config{
		Base:        otgBase,
		FIFO:        fifoLayout,
		ForceBValid: true,
	})
	c.SelectPHY(false)
	c.SoftReset()
	c.InitDevice()

	esp32s2.IrqUsb.Enable()
	c.Connect()
	return nil
}

// Stop implements usb.DeviceController.
func (c *OTG) Stop() {
	if !c.started {
		return
	}
	esp32s2.IrqUsb.Disable()
	c.Disconnect()
	// Give the host ~4 ms to see the pull-up go.
	esp32s2.DelayMicros(4000)
	c.started = false
}

// SerialNumber writes the chip's factory MAC address, as 12 hex digits.
func (c *OTG) SerialNumber(dst []byte) int {
	const hexDigits = "0123456789ABCDEF"
	lo := volatile.LoadUint32(reg(efuseMAC0))
	hi := volatile.LoadUint32(reg(efuseMAC1)) & 0xFFFF
	mac := uint64(hi)<<32 | uint64(lo)
	n := 0
	for shift := 44; shift >= 0 && n < len(dst); shift -= 4 {
		dst[n] = hexDigits[(mac>>uint(shift))&0xF]
		n++
	}
	return n
}

//sigo:interrupt usbHandler UsbHandler
func usbHandler() {
	USB0.HandleIRQ()
}
