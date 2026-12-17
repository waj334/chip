//go:build rp2040

package usb

import (
	"asm"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040"
	"pkg.si-go.dev/chip/core/hal/usb"
)

var _ usb.DeviceController = (*UsbCtrl)(nil)

const (
	usbDPRAMBase uintptr = 0x50100000
	usbDPRAMSize uintptr = 4096
	usbRegsBase  uintptr = 0x50110000

	// USBCTRL_REGS offsets (RP2040 Datasheet §4.1.4)
	regAddrEndp   uintptr = 0x00
	regMainCtrl   uintptr = 0x40
	regSofWr      uintptr = 0x44
	regSofRd      uintptr = 0x48
	regSieCtrl    uintptr = 0x4C
	regSieStatus  uintptr = 0x50
	regIntEpCtrl  uintptr = 0x54
	regBuffStatus uintptr = 0x58
	regEpStallArm uintptr = 0x68
	regUsbMuxing  uintptr = 0x74
	regUsbPwr     uintptr = 0x78
	regInte       uintptr = 0x90
	regInts       uintptr = 0x98

	// SIE_CTRL bits
	sieCtrlPullupEn   uint32 = 1 << 16
	sieCtrlEp0Int1Buf uint32 = 1 << 29

	// SIE_STATUS bits (write-1-to-clear via CLR alias or direct write)
	sieStatusSetupRec uint32 = 1 << 17
	sieStatusBusReset uint32 = 1 << 19

	// INTE / INTS bits
	intBuffStatus uint32 = 1 << 4
	intBusReset   uint32 = 1 << 12
	intSetupReq   uint32 = 1 << 16
	intDevSof     uint32 = 1 << 17

	// DPRAM Endpoint Control bits (EP1..EP15)
	epCtrlEnable     uint32 = 1 << 31
	epCtrlIntPerBuff uint32 = 1 << 29
	epCtrlTypeShift         = 26

	// DPRAM Buffer Control bits (EP0..EP15)
	bufCtrlFull      uint32 = 1 << 15
	bufCtrlLast      uint32 = 1 << 14
	bufCtrlData1Pid  uint32 = 1 << 13
	bufCtrlStall     uint32 = 1 << 11
	bufCtrlAvailable uint32 = 1 << 10
	bufCtrlLenMask   uint32 = 0x03FF

	maxEndpoints = 8
	epMaxPkt     = 64
)

type epTransferState struct {
	inMaxPacket  uint16
	outMaxPacket uint16
	pidIn        uint8
	pidOut       uint8

	txStaging [512]byte
	txTotal   uint16
	txOffset  uint16
	txActive  bool
	txNeedZLP bool

	ep0DeferredArmOut bool
	rxScratch         [epMaxPkt]byte
}

// UsbCtrl implements usb.DeviceController for the RP2040 Full-Speed USB peripheral.
type UsbCtrl struct {
	cb             usb.DeviceCallbacks
	pendingAddr    uint8
	hasPendingAddr bool
	eps            [maxEndpoints]epTransferState
}

// USBCTRL is the singleton RP2040 Full-Speed USB device controller.
var USBCTRL UsbCtrl

func usbReg(off uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(usbRegsBase + off))
}

func usbRegSet(off uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(usbRegsBase + rp2040.RegAliasSET + off))
}

func usbRegClr(off uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(usbRegsBase + rp2040.RegAliasCLR + off))
}

func epCtrlReg(ep uint8, dirIn bool) *uint32 {
	off := uintptr(0x08) + uintptr(ep-1)*8
	if !dirIn {
		off += 4
	}
	return (*uint32)(unsafe.Pointer(usbDPRAMBase + off))
}

func epBufCtrlReg(ep uint8, dirIn bool) *uint32 {
	off := uintptr(0x80) + uintptr(ep)*8
	if !dirIn {
		off += 4
	}
	return (*uint32)(unsafe.Pointer(usbDPRAMBase + off))
}

func epDPRAMOffset(ep uint8, dirIn bool) uint16 {
	if ep == 0 {
		return 0x0100
	}
	idx := (uint16(ep-1) * 2)
	if !dirIn {
		idx++
	}
	return 0x0180 + idx*epMaxPkt
}

func writeBufCtrlAvailable(reg *uint32, valWithoutAvail uint32) {
	// Per RP2040 datasheet §4.1.2.5.1, write control fields first, wait at
	// least 12ns (a few CPU cycles at 125 MHz), and then assert AVAILABLE.
	volatile.StoreUint32(reg, valWithoutAvail)
	asm.Inline(`nop`)
	asm.Inline(`nop`)
	asm.Inline(`nop`)
	volatile.StoreUint32(reg, valWithoutAvail|bufCtrlAvailable)
}

func (c *UsbCtrl) SetCallbacks(cb usb.DeviceCallbacks) {
	c.cb = cb
}

func (c *UsbCtrl) Start() error {
	rp2040.ResetPeripheral(rp2040.ResetBitUSBCTRL)

	// Zero DPRAM.
	for off := uintptr(0); off < usbDPRAMSize; off += 4 {
		volatile.StoreUint32((*uint32)(unsafe.Pointer(usbDPRAMBase+off)), 0)
	}

	c.pendingAddr = 0
	c.hasPendingAddr = false
	for i := range c.eps {
		c.eps[i] = epTransferState{inMaxPacket: epMaxPkt, outMaxPacket: epMaxPkt}
	}

	// Route USB controller to internal PHY with softconnect and VBUS detect override.
	volatile.StoreUint32(usbReg(regUsbMuxing), (1<<0)|(1<<3))
	volatile.StoreUint32(usbReg(regUsbPwr), (1<<2)|(1<<3))

	// Enable device mode controller + EP0 single-buffer interrupts.
	volatile.StoreUint32(usbReg(regMainCtrl), 1)
	volatile.StoreUint32(usbReg(regSieCtrl), sieCtrlEp0Int1Buf)
	volatile.StoreUint32(usbReg(regInte), intBuffStatus|intBusReset|intSetupReq)

	rp2040.IrqUsbctrlIrq.SetPriority(0x80)
	rp2040.IrqUsbctrlIrq.Enable()

	// Present Full-Speed D+ pullup to host.
	volatile.StoreUint32(usbRegSet(regSieCtrl), sieCtrlPullupEn)
	return nil
}

func (c *UsbCtrl) Stop() {
	rp2040.IrqUsbctrlIrq.Disable()
	volatile.StoreUint32(usbRegClr(regSieCtrl), sieCtrlPullupEn)
	volatile.StoreUint32(usbReg(regInte), 0)
	volatile.StoreUint32(usbReg(regMainCtrl), 0)
}

func (c *UsbCtrl) SetAddress(addr uint8) {
	// Defer applying ADDR_ENDP until the SET_ADDRESS Status IN ZLP completes.
	c.pendingAddr = addr & 0x7F
	c.hasPendingAddr = true
}

func (c *UsbCtrl) ConfigureEndpoint(ep uint8, epType usb.EndpointType, inEnabled, outEnabled bool, maxPacketSize uint16) {
	if ep >= maxEndpoints {
		return
	}
	if maxPacketSize == 0 || maxPacketSize > epMaxPkt {
		maxPacketSize = epMaxPkt
	}
	st := &c.eps[ep]

	if ep == 0 {
		st.inMaxPacket = maxPacketSize
		st.outMaxPacket = maxPacketSize
		st.pidIn = 0
		st.pidOut = 0
		st.txActive = false
		st.txNeedZLP = false
		st.ep0DeferredArmOut = false
		volatile.StoreUint32(epBufCtrlReg(0, true), 0)
		volatile.StoreUint32(epBufCtrlReg(0, false), 0)
		return
	}

	if epType == usb.EndpointDisabled {
		if inEnabled || (!inEnabled && !outEnabled) {
			st.txActive = false
			st.txNeedZLP = false
			volatile.StoreUint32(epBufCtrlReg(ep, true), 0)
			volatile.StoreUint32(epCtrlReg(ep, true), 0)
		}
		if outEnabled || (!inEnabled && !outEnabled) {
			volatile.StoreUint32(epBufCtrlReg(ep, false), 0)
			volatile.StoreUint32(epCtrlReg(ep, false), 0)
		}
		return
	}

	// Preserve any already-configured opposite direction when independent
	// composite functions allocate IN and OUT on the same endpoint number.
	hwType := uint32(epType-1) & 0x3
	if inEnabled {
		st.inMaxPacket = maxPacketSize
		st.pidIn = 0
		st.txActive = false
		st.txNeedZLP = false
		volatile.StoreUint32(epBufCtrlReg(ep, true), 0)
		inOff := uint32(epDPRAMOffset(ep, true))
		volatile.StoreUint32(epCtrlReg(ep, true), epCtrlEnable|epCtrlIntPerBuff|(hwType<<epCtrlTypeShift)|inOff)
	}
	if outEnabled {
		st.outMaxPacket = maxPacketSize
		st.pidOut = 0
		volatile.StoreUint32(epBufCtrlReg(ep, false), 0)
		outOff := uint32(epDPRAMOffset(ep, false))
		volatile.StoreUint32(epCtrlReg(ep, false), epCtrlEnable|epCtrlIntPerBuff|(hwType<<epCtrlTypeShift)|outOff)
	}
}

func (c *UsbCtrl) EnableSOF(enabled bool) {
	if enabled {
		volatile.StoreUint32(usbRegSet(regInte), intDevSof)
	} else {
		volatile.StoreUint32(usbRegClr(regInte), intDevSof)
	}
}

func (c *UsbCtrl) armOutNow(ep uint8) {
	if ep >= maxEndpoints {
		return
	}
	reg := epBufCtrlReg(ep, false)
	if ep != 0 && (volatile.LoadUint32(reg)&bufCtrlAvailable) != 0 {
		return
	}
	st := &c.eps[ep]
	val := uint32(st.outMaxPacket) & bufCtrlLenMask
	if st.pidOut != 0 {
		val |= bufCtrlData1Pid
	}
	st.pidOut ^= 1
	writeBufCtrlAvailable(reg, val)
}

func (c *UsbCtrl) ArmOut(ep uint8) {
	if ep >= maxEndpoints {
		return
	}
	if ep == 0 && c.eps[0].txActive {
		// EP0 IN and OUT share ep0_buf_a (0x100); arm OUT as soon as the final IN packet is queued.
		c.eps[0].ep0DeferredArmOut = true
		return
	}
	c.armOutNow(ep)
}

func (c *UsbCtrl) sendNextChunk(ep uint8) {
	st := &c.eps[ep]
	rem := st.txTotal - st.txOffset
	pktLen := rem
	if pktLen > st.inMaxPacket {
		pktLen = st.inMaxPacket
	}

	bufOff := uintptr(epDPRAMOffset(ep, true))
	dst := unsafe.Slice((*byte)(unsafe.Pointer(usbDPRAMBase+bufOff)), epMaxPkt)
	if pktLen > 0 {
		copy(dst[:pktLen], st.txStaging[st.txOffset:st.txOffset+pktLen])
	}
	st.txOffset += pktLen
	if pktLen < st.inMaxPacket {
		st.txNeedZLP = false
	}

	val := bufCtrlFull | (uint32(pktLen) & bufCtrlLenMask)
	if st.pidIn != 0 {
		val |= bufCtrlData1Pid
	}
	st.pidIn ^= 1
	writeBufCtrlAvailable(epBufCtrlReg(ep, true), val)

	// If this was the final IN packet on EP0 and Status OUT was requested, arm EP0 OUT once IN finishes.
}

func (c *UsbCtrl) Send(ep uint8, data []byte, zlpIfExactMultiple bool) {
	if ep >= maxEndpoints {
		return
	}
	st := &c.eps[ep]
	n := len(data)
	if n > len(st.txStaging) {
		n = len(st.txStaging)
	}
	if n > 0 {
		copy(st.txStaging[:n], data[:n])
	}
	st.txTotal = uint16(n)
	st.txOffset = 0
	st.txActive = true
	st.txNeedZLP = zlpIfExactMultiple && n > 0 && (uint16(n)%st.inMaxPacket == 0)
	c.sendNextChunk(ep)
}

func (c *UsbCtrl) SendZLP(ep uint8) {
	if ep >= maxEndpoints {
		return
	}
	st := &c.eps[ep]
	st.txTotal = 0
	st.txOffset = 0
	st.txActive = true
	st.txNeedZLP = false

	val := bufCtrlFull
	if st.pidIn != 0 {
		val |= bufCtrlData1Pid
	}
	st.pidIn ^= 1
	writeBufCtrlAvailable(epBufCtrlReg(ep, true), val)
}

func (c *UsbCtrl) Stall(ep uint8) {
	if ep >= maxEndpoints {
		return
	}
	if ep == 0 {
		volatile.StoreUint32(usbRegSet(regEpStallArm), 0x3)
	}
	volatile.StoreUint32(epBufCtrlReg(ep, true), bufCtrlStall)
	volatile.StoreUint32(epBufCtrlReg(ep, false), bufCtrlStall)
}

// Speed implements usb.DeviceController: the controller only supports
// full speed.
func (c *UsbCtrl) Speed() usb.Speed { return usb.FullSpeed }

func (c *UsbCtrl) SerialNumber(dst []byte) int {
	const idStr = "RP2040-SIGO"
	n := copy(dst, idStr)
	return n
}

func (c *UsbCtrl) handleBuffStatus() {
	for {
		bits := volatile.LoadUint32(usbReg(regBuffStatus))
		if bits == 0 {
			return
		}
		for bitIdx := uint8(0); bitIdx < maxEndpoints*2 && bits != 0; bitIdx++ {
			mask := uint32(1) << bitIdx
			if (bits & mask) == 0 {
				continue
			}
			bits &^= mask
			volatile.StoreUint32(usbRegClr(regBuffStatus), mask)

			ep := bitIdx >> 1
			dirIn := (bitIdx & 1) == 0
			st := &c.eps[ep]

			if dirIn {
				if st.txOffset < st.txTotal {
					c.sendNextChunk(ep)
					continue
				}
				if st.txNeedZLP {
					st.txNeedZLP = false
					c.SendZLP(ep)
					continue
				}
				st.txActive = false

				if ep == 0 {
					if c.hasPendingAddr {
						volatile.StoreUint32(usbReg(regAddrEndp), uint32(c.pendingAddr))
						c.hasPendingAddr = false
					}
					if st.ep0DeferredArmOut {
						st.ep0DeferredArmOut = false
						c.armOutNow(0)
					}
				}

				if c.cb.OnTransferComplete != nil {
					c.cb.OnTransferComplete(c.cb.Context, ep, true, nil)
				}
			} else {
				ctrl := volatile.LoadUint32(epBufCtrlReg(ep, false))
				rxLen := int(ctrl & bufCtrlLenMask)
				if rxLen > epMaxPkt {
					rxLen = epMaxPkt
				}
				bufOff := uintptr(epDPRAMOffset(ep, false))
				src := unsafe.Slice((*byte)(unsafe.Pointer(usbDPRAMBase+bufOff)), rxLen)
				copy(st.rxScratch[:rxLen], src)

				if c.cb.OnTransferComplete != nil {
					c.cb.OnTransferComplete(c.cb.Context, ep, false, st.rxScratch[:rxLen])
				}
			}
		}
	}
}

//sigo:interrupt usbctrlIrqHandler UsbctrlIrqHandler
func usbctrlIrqHandler() {
	c := &USBCTRL
	ints := volatile.LoadUint32(usbReg(regInts))

	if (ints & intBusReset) != 0 {
		volatile.StoreUint32(usbRegClr(regSieStatus), sieStatusBusReset)
		volatile.StoreUint32(usbReg(regAddrEndp), 0)
		c.pendingAddr = 0
		c.hasPendingAddr = false
		for ep := uint8(1); ep < maxEndpoints; ep++ {
			volatile.StoreUint32(epBufCtrlReg(ep, true), 0)
			volatile.StoreUint32(epBufCtrlReg(ep, false), 0)
			volatile.StoreUint32(epCtrlReg(ep, true), 0)
			volatile.StoreUint32(epCtrlReg(ep, false), 0)
			c.eps[ep].txActive = false
			c.eps[ep].txNeedZLP = false
		}
		if c.cb.OnBusReset != nil {
			c.cb.OnBusReset(c.cb.Context)
		}
	}

	if (ints & intBuffStatus) != 0 {
		c.handleBuffStatus()
	}

	if (ints & intSetupReq) != 0 {
		w0 := volatile.LoadUint32((*uint32)(unsafe.Pointer(usbDPRAMBase)))
		w1 := volatile.LoadUint32((*uint32)(unsafe.Pointer(usbDPRAMBase + 4)))
		raw := [8]byte{
			byte(w0), byte(w0 >> 8), byte(w0 >> 16), byte(w0 >> 24),
			byte(w1), byte(w1 >> 8), byte(w1 >> 16), byte(w1 >> 24),
		}
		volatile.StoreUint32(usbRegClr(regSieStatus), sieStatusSetupRec)

		// Cancel any stale EP0 buffers and reset both EP0 directions to DATA1.
		volatile.StoreUint32(epBufCtrlReg(0, true), 0)
		volatile.StoreUint32(epBufCtrlReg(0, false), 0)
		cortexm.DSB()
		c.eps[0].pidIn = 1
		c.eps[0].pidOut = 1
		c.eps[0].txActive = false
		c.eps[0].txNeedZLP = false
		c.eps[0].ep0DeferredArmOut = false

		if c.cb.OnSetup != nil {
			c.cb.OnSetup(c.cb.Context, usb.ParseSetupPacket(raw))
		}
	}

	if (ints & intDevSof) != 0 {
		_ = volatile.LoadUint32(usbReg(regSofRd))
		if c.cb.OnSOF != nil {
			c.cb.OnSOF(c.cb.Context)
		}
	}
}
