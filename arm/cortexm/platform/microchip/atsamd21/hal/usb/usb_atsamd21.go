//go:build atsamd21 && !atsamd21e15l && !atsamd21e16l && !atsamd21e17l && !atsamd21g15l && !atsamd21g16l && !atsamd21g17l

package usb

import (
	"asm"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/gclk"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/pm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/port"
	usbreg "pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/usb"
	halusb "pkg.si-go.dev/chip/core/hal/usb"
)

var _ halusb.DeviceController = (*Usb)(nil)

const (
	numEndpoints = 4

	pckSize64Bytes uint32 = 3 << 28
	pckSizeAutoZLP uint32 = 1 << 31
)

// descBank matches the 16-byte ATSAMD21 SRAM endpoint bank descriptor.
type descBank struct {
	Addr     uint32
	PckSize  uint32
	ExtReg   uint16
	StatusBk uint8
	_        [5]byte
}

// endpointDesc matches the 32-byte dual-bank ATSAMD21 endpoint descriptor.
type endpointDesc struct {
	Bank [2]descBank
}

// Usb drives the ATSAMD21 Full-Speed USB 2.0 device peripheral.
type Usb struct {
	callbacks      halusb.DeviceCallbacks
	started        bool
	pendingAddr    uint8
	hasPendingAddr bool
}

var (
	// USB is the ATSAMD21 Full-Speed USB 2.0 device controller instance.
	USB = &usb0

	usb0 Usb

	// SRAM endpoint descriptor table and 4-byte aligned DMA buffers.
	epTable    [numEndpoints]endpointDesc
	epOutWords [numEndpoints][16]uint32 // 64 bytes per OUT bank
	epInWords  [numEndpoints][32]uint32 // 128 bytes per IN bank (multi-packet DMA capable)
)

func epOutBuf(ep uint8) *[64]byte {
	return (*[64]byte)(unsafe.Pointer(&epOutWords[ep][0]))
}

func epInBuf(ep uint8) *[128]byte {
	return (*[128]byte)(unsafe.Pointer(&epInWords[ep][0]))
}

func mapEndpointType(t halusb.EndpointType) uint8 {
	switch t {
	case halusb.EndpointControl:
		return 1
	case halusb.EndpointIsochronous:
		return 2
	case halusb.EndpointBulk:
		return 3
	case halusb.EndpointInterrupt:
		return 4
	default:
		return 0
	}
}

func (c *Usb) SetCallbacks(cb halusb.DeviceCallbacks) {
	c.callbacks = cb
}

func (c *Usb) Start() error {
	if c.started {
		return nil
	}
	c.started = true

	// 1. Enable USB AHB and APBB bus clocks.
	pm.Pm.Ahbmask.SetUsb(true)
	pm.Pm.Apbbmask.SetUsb(true)

	// 2. Mux PA24 (USB/DM) and PA25 (USB/DP) onto peripheral function G (6).
	port.Port.Group[0].Pmux[12].SetPmuxe(port.RegisterPmuxFieldPmuxeEnumG)
	port.Port.Group[0].Pmux[12].SetPmuxo(port.RegisterPmuxFieldPmuxoEnumG)
	port.Port.Group[0].Pincfg[24].SetPmuxen(true)
	port.Port.Group[0].Pincfg[25].SetPmuxen(true)

	// 3. Route 48 MHz GCLK0 to GCLK_USB.
	var clkctrl gclk.RegisterClkctrlType
	clkctrl.SetId(gclk.RegisterClkctrlFieldIdEnumUsb)
	clkctrl.SetGen(gclk.RegisterClkctrlFieldGenEnumGclk0)
	clkctrl.SetClken(true)
	gclk.Gclk.Clkctrl = clkctrl
	for gclk.Gclk.Status.GetSyncbusy() {
	}

	// 4. Software-reset the USB peripheral.
	usbreg.Usb.Ctrla.SetSwrst()
	for usbreg.Usb.Syncbusy.GetSwrst() || usbreg.Usb.Ctrla.GetSwrst() {
	}

	// 5. Load factory USB pad calibration values from NVM OTP4 (0x00806024).
	otp4 := *(*uint32)(unsafe.Pointer(uintptr(0x00806024)))
	transn := uint8((otp4 >> 13) & 0x1F)
	if transn == 0x1F {
		transn = 5
	}
	transp := uint8((otp4 >> 18) & 0x1F)
	if transp == 0x1F {
		transp = 29
	}
	trim := uint8((otp4 >> 23) & 0x07)
	if trim == 0x07 {
		trim = 3
	}
	var padcal usbreg.RegisterPadcalType
	padcal.SetTransn(transn)
	padcal.SetTransp(transp)
	padcal.SetTrim(trim)
	usbreg.Usb.Padcal = padcal

	// 6. Configure Device mode, SRAM descriptor table address, and Full-Speed operation.
	usbreg.Usb.Descadd.Store(uint32(uintptr(unsafe.Pointer(&epTable[0]))))

	var ctrla usbreg.RegisterCtrlaType
	ctrla.SetMode(usbreg.RegisterCtrlaFieldModeEnumDevice)
	ctrla.SetRunstdby(true)
	usbreg.Usb.Ctrla = ctrla

	var ctrlb usbreg.RegisterCtrlbType
	ctrlb.SetSpdconf(usbreg.RegisterCtrlbFieldSpdconfEnumFs)
	ctrlb.SetDetach(true)
	usbreg.Usb.Ctrlb = ctrlb

	usbreg.Usb.Intflag.Store(0xFFFF)
	usbreg.Usb.Intenset.Store(usbreg.RegisterIntensetFieldEorstMask)

	atsamd21.IrqUsb.SetPriority(0x80)
	atsamd21.IrqUsb.Enable()

	usbreg.Usb.Ctrla.SetEnable(true)
	for usbreg.Usb.Syncbusy.GetEnable() {
	}
	usbreg.Usb.Ctrlb.SetDetach(false)
	return nil
}

func (c *Usb) Stop() {
	if !pm.Pm.Apbbmask.GetUsb() || !usbreg.Usb.Ctrla.GetEnable() {
		c.started = false
		return
	}
	atsamd21.IrqUsb.Disable()
	usbreg.Usb.Ctrlb.SetDetach(true)
	// Allow ~4 ms at 48 MHz for the host hub to register D+ pull-up removal.
	for i := 0; i < 60_000; i++ {
		asm.Inline(`nop`)
	}
	usbreg.Usb.Ctrla.SetEnable(false)
	for usbreg.Usb.Syncbusy.GetEnable() {
	}
	c.started = false
}

func (c *Usb) SetAddress(addr uint8) {
	// ATSAMD21 latches USB.DADD immediately, so defer applying it until EP0's
	// Status IN ZLP completes (TRCPT1).
	c.pendingAddr = addr & 0x7F
	c.hasPendingAddr = true
}

func (c *Usb) EnableSOF(enabled bool) {
	if enabled {
		usbreg.Usb.Intenset.Store(usbreg.RegisterIntensetFieldSofMask)
	} else {
		usbreg.Usb.Intenclr.Store(usbreg.RegisterIntenclrFieldSofMask)
	}
}

func (c *Usb) ConfigureEndpoint(ep uint8, epType halusb.EndpointType, inEnabled, outEnabled bool, _ uint16) {
	if ep >= numEndpoints {
		return
	}
	hwType := mapEndpointType(epType)
	var cfg uint8
	if outEnabled {
		cfg |= hwType << usbreg.RegisterEpcfgFieldEptype0Shift
		out := epOutBuf(ep)
		epTable[ep].Bank[0].Addr = uint32(uintptr(unsafe.Pointer(&out[0])))
		epTable[ep].Bank[0].PckSize = pckSize64Bytes
	}
	if inEnabled {
		cfg |= hwType << usbreg.RegisterEpcfgFieldEptype1Shift
		in := epInBuf(ep)
		epTable[ep].Bank[1].Addr = uint32(uintptr(unsafe.Pointer(&in[0])))
		epTable[ep].Bank[1].PckSize = pckSize64Bytes
	}

	epReg := &usbreg.Usb.Deviceendpoint[ep]
	epReg.Epcfg.Store(cfg)
	epReg.Epstatusclr.Store(
		usbreg.RegisterEpstatusclrFieldBk0rdyMask |
			usbreg.RegisterEpstatusclrFieldBk1rdyMask |
			usbreg.RegisterEpstatusclrFieldStallrq0Mask |
			usbreg.RegisterEpstatusclrFieldStallrq1Mask |
			usbreg.RegisterEpstatusclrFieldDtgloutMask |
			usbreg.RegisterEpstatusclrFieldDtglinMask,
	)
	epReg.Epintflag.Store(0x7F)

	var inten uint8
	if epType == halusb.EndpointControl {
		inten |= usbreg.RegisterEpintensetFieldRxstpMask
	}
	if outEnabled {
		inten |= usbreg.RegisterEpintensetFieldTrcpt0Mask
	}
	if inEnabled {
		inten |= usbreg.RegisterEpintensetFieldTrcpt1Mask
	}
	if inten != 0 {
		epReg.Epintenset.Store(inten)
	}
}

func (c *Usb) ArmOut(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	out := epOutBuf(ep)
	epTable[ep].Bank[0].Addr = uint32(uintptr(unsafe.Pointer(&out[0])))
	epTable[ep].Bank[0].PckSize = pckSize64Bytes
	usbreg.Usb.Deviceendpoint[ep].Epstatusclr.Store(usbreg.RegisterEpstatusclrFieldBk0rdyMask)
}

func (c *Usb) Send(ep uint8, data []byte, zlpIfExactMultiple bool) {
	if ep >= numEndpoints {
		return
	}
	in := epInBuf(ep)
	n := len(data)
	if n > len(in) {
		n = len(in)
	}
	for i := 0; i < n; i++ {
		in[i] = data[i]
	}
	pckSize := pckSize64Bytes | uint32(n)
	if zlpIfExactMultiple && n > 0 && (n%64) == 0 {
		pckSize |= pckSizeAutoZLP
	}
	epTable[ep].Bank[1].Addr = uint32(uintptr(unsafe.Pointer(&in[0])))
	epTable[ep].Bank[1].PckSize = pckSize

	epReg := &usbreg.Usb.Deviceendpoint[ep]
	epReg.Epintflag.Store(usbreg.RegisterEpintflagFieldTrcpt1Mask)
	epReg.Epstatusset.Store(usbreg.RegisterEpstatussetFieldBk1rdyMask)
}

func (c *Usb) SendZLP(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	in := epInBuf(ep)
	epTable[ep].Bank[1].Addr = uint32(uintptr(unsafe.Pointer(&in[0])))
	epTable[ep].Bank[1].PckSize = pckSize64Bytes

	epReg := &usbreg.Usb.Deviceendpoint[ep]
	epReg.Epintflag.Store(usbreg.RegisterEpintflagFieldTrcpt1Mask)
	epReg.Epstatusset.Store(usbreg.RegisterEpstatussetFieldBk1rdyMask)
}

func (c *Usb) Stall(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	usbreg.Usb.Deviceendpoint[ep].Epstatusset.Store(
		usbreg.RegisterEpstatussetFieldStallrq0Mask | usbreg.RegisterEpstatussetFieldStallrq1Mask,
	)
}

// Speed implements usb.DeviceController: the controller only supports
// full speed.
func (c *Usb) Speed() halusb.Speed { return halusb.FullSpeed }

func (c *Usb) SerialNumber(dst []byte) int {
	const hexDigits = "0123456789ABCDEF"
	words := [4]uint32{
		*(*uint32)(unsafe.Pointer(uintptr(0x0080A00C))),
		*(*uint32)(unsafe.Pointer(uintptr(0x0080A040))),
		*(*uint32)(unsafe.Pointer(uintptr(0x0080A044))),
		*(*uint32)(unsafe.Pointer(uintptr(0x0080A048))),
	}
	pos := 0
	for _, w := range words {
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

//sigo:interrupt usbHandler UsbHandler
func usbHandler() {
	gflags := usbreg.Usb.Intflag.Load()
	if (gflags & usbreg.RegisterIntflagFieldEorstMask) != 0 {
		usbreg.Usb.Intflag.Store(usbreg.RegisterIntflagFieldEorstMask)
		usb0.pendingAddr = 0
		usb0.hasPendingAddr = false
		usbreg.Usb.Dadd.Store(usbreg.RegisterDaddFieldAddenMask)
		if usb0.callbacks.OnBusReset != nil {
			usb0.callbacks.OnBusReset(usb0.callbacks.Context)
		}
	}
	if (gflags & usbreg.RegisterIntflagFieldSofMask) != 0 {
		usbreg.Usb.Intflag.Store(usbreg.RegisterIntflagFieldSofMask)
		if usb0.callbacks.OnSOF != nil {
			usb0.callbacks.OnSOF(usb0.callbacks.Context)
		}
	}

	for ep := uint8(0); ep < numEndpoints; ep++ {
		epReg := &usbreg.Usb.Deviceendpoint[ep]
		if epReg.Epcfg.Load() == 0 {
			continue
		}
		flags := epReg.Epintflag.Load()
		if ep == 0 && (flags&usbreg.RegisterEpintflagFieldRxstpMask) != 0 {
			rawBuf := epOutBuf(0)
			var raw [8]byte
			for i := 0; i < 8; i++ {
				raw[i] = rawBuf[i]
			}
			epReg.Epintflag.Store(usbreg.RegisterEpintflagFieldRxstpMask)
			epReg.Epstatusclr.Store(usbreg.RegisterEpstatusclrFieldBk0rdyMask)
			if usb0.callbacks.OnSetup != nil {
				usb0.callbacks.OnSetup(usb0.callbacks.Context, halusb.ParseSetupPacket(raw))
			}
			continue
		}
		if (flags & usbreg.RegisterEpintflagFieldTrcpt0Mask) != 0 {
			count := int(epTable[ep].Bank[0].PckSize & 0x3FFF)
			out := epOutBuf(ep)
			if count > len(out) {
				count = len(out)
			}
			epReg.Epintflag.Store(usbreg.RegisterEpintflagFieldTrcpt0Mask)
			if usb0.callbacks.OnTransferComplete != nil {
				usb0.callbacks.OnTransferComplete(usb0.callbacks.Context, ep, false, out[:count])
			}
		}
		if (flags & usbreg.RegisterEpintflagFieldTrcpt1Mask) != 0 {
			epReg.Epintflag.Store(usbreg.RegisterEpintflagFieldTrcpt1Mask)
			if ep == 0 && usb0.hasPendingAddr {
				usb0.hasPendingAddr = false
				usbreg.Usb.Dadd.Store(usbreg.RegisterDaddFieldAddenMask | usb0.pendingAddr)
			}
			if usb0.callbacks.OnTransferComplete != nil {
				usb0.callbacks.OnTransferComplete(usb0.callbacks.Context, ep, true, nil)
			}
		}
	}
}
