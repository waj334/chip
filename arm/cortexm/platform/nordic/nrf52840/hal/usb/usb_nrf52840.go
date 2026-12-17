//go:build nrf52840

// Package usb drives the nRF52840 Full-Speed USB 2.0 Device controller (USBD)
// implementing core/hal/usb.DeviceController, including Nordic Errata 171, 187,
// and 199 workarounds.
package usb

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/power"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/usbd"
	coreusb "pkg.si-go.dev/chip/core/hal/usb"
)

const (
	numEndpoints = 8
	maxPacket    = 64

	// USBD INTENSET / INTENCLR bit positions.
	intenUsbReset    uint32 = 1 << 0
	intenEp0DataDone uint32 = 1 << 10
	intenSof         uint32 = 1 << 21
	intenUsbEvent    uint32 = 1 << 22
	intenEp0Setup    uint32 = 1 << 23
	intenEpData      uint32 = 1 << 24

	// EVENTCAUSE bits.
	eventCauseReady uint32 = 1 << 11
)

// Usbd is the nRF52840 USBD Full-Speed USB device peripheral. It implements
// core/hal/usb.DeviceController.
type Usbd struct {
	cb         coreusb.DeviceCallbacks
	started    bool
	sofEnabled bool

	// Control EP0 transfer state.
	ep0InBuf      [256]byte
	ep0InTotal    int
	ep0InOffset   int
	ep0InActive   bool
	ep0InNeedZLP  bool
	ep0HasOutData bool
	ep0WaitingOut bool
	ep0OutBuf     [maxPacket]byte

	// Bulk/Interrupt endpoint DMA staging buffers (must live in Data RAM).
	epInBuf      [numEndpoints][maxPacket]byte
	epOutBuf     [numEndpoints][maxPacket]byte
	epMaxPkt     [numEndpoints]uint16
	epInNeedZLP   [numEndpoints]bool
	epOutEnabled  uint8
	epInEnabled   uint8
	epOutArmed    uint8
	epOutPending  uint8
	epOutHwPrimed uint8
}

var (
	usbdInstance Usbd
	USBD         = &usbdInstance
)

var _ coreusb.DeviceController = (*Usbd)(nil)

func errataBegin() {
	regEC00 := (*uint32)(unsafe.Pointer(uintptr(0x4006EC00)))
	regEC14 := (*uint32)(unsafe.Pointer(uintptr(0x4006EC14)))
	regED14 := (*uint32)(unsafe.Pointer(uintptr(0x4006ED14)))

	state := cortexm.DisableInterrupts()
	volatile.StoreUint32(regEC00, 0x00009375)
	volatile.StoreUint32(regED14, 0x00000003) // Errata 187
	volatile.StoreUint32(regEC14, 0x000000C0) // Errata 171
	volatile.StoreUint32(regEC00, 0x00009375)
	cortexm.EnableInterrupts(state)
}

func errataEnd() {
	regEC00 := (*uint32)(unsafe.Pointer(uintptr(0x4006EC00)))
	regEC14 := (*uint32)(unsafe.Pointer(uintptr(0x4006EC14)))
	regED14 := (*uint32)(unsafe.Pointer(uintptr(0x4006ED14)))

	state := cortexm.DisableInterrupts()
	volatile.StoreUint32(regEC00, 0x00009375)
	volatile.StoreUint32(regED14, 0x00000000)
	volatile.StoreUint32(regEC14, 0x00000000)
	volatile.StoreUint32(regEC00, 0x00009375)
	cortexm.EnableInterrupts(state)
}

// Errata 199 workaround: prevent System ON idle during active EasyDMA copy.
func errata199DMAStart() {
	volatile.StoreUint32((*uint32)(unsafe.Pointer(uintptr(0x40027C1C))), 0x00000082)
}

func errata199DMAEnd() {
	volatile.StoreUint32((*uint32)(unsafe.Pointer(uintptr(0x40027C1C))), 0x00000000)
}

func (u *Usbd) SetCallbacks(cb coreusb.DeviceCallbacks) {
	u.cb = cb
}

func (u *Usbd) Start() error {
	nrf52840.EnsureHFXO()
	nrf52840.IrqUsbd.Disable()

	hw := usbd.Usbd
	if u.started {
		hw.Usbpullup.Store(0)
		hw.Enable.Store(0)
		nrf52840.DelayMicros(500)
	}

	// If VBUS is present, wait up to 20 ms for the 3.3 V USB regulator to stabilize.
	if power.Power.Usbregstatus.Load()&0x01 != 0 {
		waitStart := nrf52840.Micros()
		for power.Power.Usbregstatus.Load()&0x02 == 0 && nrf52840.Micros()-waitStart < 20_000 {
		}
	}

	hw.Intenclr.Store(0xFFFFFFFF)
	hw.Eventsusbevent.Store(0)
	hw.Eventcause.Store(hw.Eventcause.Load())

	errataBegin()
	hw.Enable.Store(1)

	waitStart := nrf52840.Micros()
	for (hw.Eventcause.Load()&eventCauseReady) == 0 && nrf52840.Micros()-waitStart < 50_000 {
	}
	hw.Eventcause.Store(eventCauseReady)
	hw.Eventsusbevent.Store(0)
	errataEnd()

	u.epInEnabled = 0x01
	u.epOutEnabled = 0x01
	u.epOutArmed = 0
	u.epOutPending = 0
	u.epOutHwPrimed = 0
	u.epMaxPkt[0] = 64
	u.ep0InActive = false
	u.ep0WaitingOut = false

	hw.Epinen.Store(uint32(u.epInEnabled))
	hw.Epouten.Store(uint32(u.epOutEnabled))

	hw.Eventsusbreset.Store(0)
	hw.Eventsep0setup.Store(0)
	hw.Eventsep0datadone.Store(0)
	hw.Eventsepdata.Store(0)
	hw.Eventssof.Store(0)

	mask := intenUsbReset | intenEp0DataDone | intenUsbEvent | intenEp0Setup | intenEpData
	if u.sofEnabled {
		mask |= intenSof
	}
	hw.Intenset.Store(mask)

	u.started = true
	nrf52840.IrqUsbd.SetPriority(0x40)
	nrf52840.IrqUsbd.Enable()

	// Connect 1.5 kOhm D+ pull-up to attach to the Full-Speed USB bus.
	hw.Usbpullup.Store(1)
	return nil
}

func (u *Usbd) Stop() {
	nrf52840.IrqUsbd.Disable()
	hw := usbd.Usbd
	hw.Intenclr.Store(0xFFFFFFFF)
	hw.Usbpullup.Store(0)
	nrf52840.DelayMicros(200)
	hw.Enable.Store(0)
	u.started = false
}

// SetAddress is a no-op on nRF52840 because NRF_USBD handles SET_ADDRESS in hardware.
func (u *Usbd) SetAddress(_ uint8) {}

func (u *Usbd) ConfigureEndpoint(ep uint8, epType coreusb.EndpointType, inEnabled, outEnabled bool, maxPacketSize uint16) {
	if ep >= numEndpoints {
		return
	}
	if maxPacketSize == 0 || maxPacketSize > maxPacket {
		maxPacketSize = maxPacket
	}
	u.epMaxPkt[ep] = maxPacketSize
	hw := usbd.Usbd

	bit := uint8(1) << ep
	if epType == coreusb.EndpointDisabled {
		u.epInEnabled &^= bit
		u.epOutEnabled &^= bit
		u.epOutArmed &^= bit
		u.epOutPending &^= bit
		u.epOutHwPrimed &^= bit
	} else {
		if inEnabled {
			u.epInEnabled |= bit
			if ep > 0 {
				// Reset data toggle to DATA0 (VALUE=1 -> Clear to DATA0, IO=1 -> IN).
				hw.Dtoggle.Store(uint32(ep) | (1 << 7) | (1 << 8))
				hw.Epstall.Store(uint32(ep) | (1 << 7)) // Unstall IN
			}
		} else if ep > 0 {
			u.epInEnabled &^= bit
		}
		if outEnabled {
			u.epOutEnabled |= bit
			if ep > 0 {
				u.epOutArmed &^= bit
				u.epOutPending &^= bit
				u.epOutHwPrimed &^= bit
				hw.Dtoggle.Store(uint32(ep) | (1 << 8)) // Clear OUT to DATA0
				hw.Epstall.Store(uint32(ep))            // Unstall OUT
			}
		} else if ep > 0 {
			u.epOutEnabled &^= bit
			u.epOutArmed &^= bit
			u.epOutPending &^= bit
			u.epOutHwPrimed &^= bit
		}
	}
	hw.Epinen.Store(uint32(u.epInEnabled))
	hw.Epouten.Store(uint32(u.epOutEnabled))
}

func (u *Usbd) EnableSOF(enabled bool) {
	u.sofEnabled = enabled
	if !u.started {
		return
	}
	if enabled {
		usbd.Usbd.Eventssof.Store(0)
		usbd.Usbd.Intenset.Store(intenSof)
	} else {
		usbd.Usbd.Intenclr.Store(intenSof)
	}
}

func (u *Usbd) ArmOut(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	hw := usbd.Usbd
	if ep == 0 {
		if u.ep0HasOutData {
			u.ep0HasOutData = false
			u.ep0WaitingOut = true
			hw.Tasksep0rcvout.Store(1)
		}
		return
	}
	bit := uint8(1) << ep
	state := cortexm.DisableInterrupts()
	if (u.epOutPending & bit) != 0 {
		u.epOutPending &^= bit
		u.epOutArmed &^= bit
		data := u.readEPOutDMA(ep)
		cortexm.EnableInterrupts(state)
		if u.cb.OnTransferComplete != nil {
			u.cb.OnTransferComplete(u.cb.Context, ep, false, data)
		}
		return
	}
	u.epOutArmed |= bit
	if (u.epOutHwPrimed & bit) == 0 {
		u.epOutHwPrimed |= bit
		// Writing any value to SIZE.EPOUT[ep] primes USBD to accept the first OUT packet;
		// subsequent packets are auto-primed on TASKS_STARTEPOUT completion.
		hw.Size.Epout[ep].Store(0)
	}
	cortexm.EnableInterrupts(state)
}

func (u *Usbd) startEPInDMA(ep uint8, src []byte) {
	hw := usbd.Usbd
	n := len(src)
	if n > maxPacket {
		n = maxPacket
	}
	if n > 0 {
		copy(u.epInBuf[ep][:n], src[:n])
	}
	state := cortexm.DisableInterrupts()
	errata199DMAStart()
	hw.Eventsendepin[ep].Store(0)
	hw.Epin[ep].Ptr.Store(uint32(uintptr(unsafe.Pointer(&u.epInBuf[ep][0]))))
	hw.Epin[ep].Maxcnt.Store(uint32(n))
	cortexm.DSB()
	hw.Tasksstartepin[ep].Store(1)
	start := nrf52840.Micros()
	for hw.Eventsendepin[ep].Load() == 0 && nrf52840.Micros()-start < 2_000 {
	}
	hw.Eventsendepin[ep].Store(0)
	errata199DMAEnd()
	cortexm.EnableInterrupts(state)
}

func (u *Usbd) readEPOutDMA(ep uint8) []byte {
	hw := usbd.Usbd
	n := int(hw.Size.Epout[ep].Load())
	if n > maxPacket {
		n = maxPacket
	}
	state := cortexm.DisableInterrupts()
	errata199DMAStart()
	hw.Eventsendepout[ep].Store(0)
	hw.Epout[ep].Ptr.Store(uint32(uintptr(unsafe.Pointer(&u.epOutBuf[ep][0]))))
	hw.Epout[ep].Maxcnt.Store(uint32(n))
	cortexm.DSB()
	hw.Tasksstartepout[ep].Store(1)
	start := nrf52840.Micros()
	for hw.Eventsendepout[ep].Load() == 0 && nrf52840.Micros()-start < 2_000 {
	}
	hw.Eventsendepout[ep].Store(0)
	errata199DMAEnd()
	cortexm.EnableInterrupts(state)
	return u.epOutBuf[ep][:n]
}

func (u *Usbd) Send(ep uint8, data []byte, zlpIfExactMultiple bool) {
	if ep >= numEndpoints || !u.started {
		return
	}
	mps := int(u.epMaxPkt[ep])
	if mps == 0 {
		mps = maxPacket
	}

	if ep == 0 {
		total := len(data)
		if total > len(u.ep0InBuf) {
			total = len(u.ep0InBuf)
		}
		copy(u.ep0InBuf[:total], data[:total])
		u.ep0InTotal = total
		u.ep0InNeedZLP = zlpIfExactMultiple && total > 0 && (total%mps == 0)
		u.ep0InActive = true

		chunk := total
		if chunk > mps {
			chunk = mps
		}
		u.ep0InOffset = chunk
		u.startEPInDMA(0, u.ep0InBuf[:chunk])
		return
	}

	// Non-control IN endpoint (1..7).
	chunk := len(data)
	if chunk > mps {
		chunk = mps
	}
	u.epInNeedZLP[ep] = zlpIfExactMultiple && chunk > 0 && (chunk == mps)
	u.startEPInDMA(ep, data[:chunk])
}

func (u *Usbd) SendZLP(ep uint8) {
	if ep >= numEndpoints || !u.started {
		return
	}
	if ep == 0 {
		// Complete the control transfer Status Stage in hardware.
		u.ep0InActive = false
		u.ep0WaitingOut = false
		usbd.Usbd.Tasksep0status.Store(1)
		if u.cb.OnTransferComplete != nil {
			u.cb.OnTransferComplete(u.cb.Context, 0, true, nil)
		}
		return
	}
	u.epInNeedZLP[ep] = false
	u.startEPInDMA(ep, nil)
}

func (u *Usbd) Stall(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	if ep == 0 {
		u.ep0InActive = false
		u.ep0WaitingOut = false
		usbd.Usbd.Tasksep0stall.Store(1)
		return
	}
	usbd.Usbd.Epstall.Store(uint32(ep) | (1 << 7) | (1 << 8)) // Stall IN
	usbd.Usbd.Epstall.Store(uint32(ep) | (1 << 8))            // Stall OUT
}

// Speed implements usb.DeviceController: the controller only supports
// full speed.
func (u *Usbd) Speed() coreusb.Speed { return coreusb.FullSpeed }

func (u *Usbd) SerialNumber(dst []byte) int {
	const hexDigits = "0123456789ABCDEF"
	id := nrf52840.DeviceID()
	n := 16
	if len(dst) < n {
		n = len(dst)
	}
	for i := 0; i < n; i++ {
		nib := (id >> uint((15-i)*4)) & 0xF
		dst[i] = hexDigits[nib]
	}
	return n
}

func (u *Usbd) handleIRQ() {
	hw := usbd.Usbd

	if hw.Eventsusbevent.Load() != 0 {
		hw.Eventsusbevent.Store(0)
		cause := hw.Eventcause.Load()
		if cause != 0 {
			hw.Eventcause.Store(cause)
		}
	}

	if hw.Eventsusbreset.Load() != 0 {
		hw.Eventsusbreset.Store(0)
		u.ep0InActive = false
		u.ep0WaitingOut = false
		u.ep0HasOutData = false
		u.epInEnabled = 0x01
		u.epOutEnabled = 0x01
		u.epOutArmed = 0
		u.epOutPending = 0
		u.epOutHwPrimed = 0
		hw.Epinen.Store(1)
		hw.Epouten.Store(1)
		if u.cb.OnBusReset != nil {
			u.cb.OnBusReset(u.cb.Context)
		}
	}

	if hw.Eventssof.Load() != 0 {
		hw.Eventssof.Store(0)
		if u.sofEnabled && u.cb.OnSOF != nil {
			u.cb.OnSOF(u.cb.Context)
		}
	}

	if hw.Eventsep0datadone.Load() != 0 {
		hw.Eventsep0datadone.Store(0)
		if u.ep0InActive {
			mps := int(u.epMaxPkt[0])
			if mps == 0 {
				mps = maxPacket
			}
			if u.ep0InOffset < u.ep0InTotal {
				rem := u.ep0InTotal - u.ep0InOffset
				if rem > mps {
					rem = mps
				}
				off := u.ep0InOffset
				u.ep0InOffset += rem
				u.startEPInDMA(0, u.ep0InBuf[off:off+rem])
			} else if u.ep0InNeedZLP {
				u.ep0InNeedZLP = false
				u.startEPInDMA(0, nil)
			} else {
				u.ep0InActive = false
				hw.Tasksep0status.Store(1)
				if u.cb.OnTransferComplete != nil {
					u.cb.OnTransferComplete(u.cb.Context, 0, true, nil)
				}
			}
		} else if u.ep0WaitingOut {
			u.ep0WaitingOut = false
			data := u.readEPOutDMA(0)
			if u.cb.OnTransferComplete != nil {
				u.cb.OnTransferComplete(u.cb.Context, 0, false, data)
			}
		}
	}

	if hw.Eventsepdata.Load() != 0 {
		hw.Eventsepdata.Store(0)
		status := hw.Epdatastatus.Load()
		hw.Epdatastatus.Store(status)

		// Endpoints 1..7 IN data ACKed on bus (bits 1..7).
		for ep := uint8(1); ep < numEndpoints; ep++ {
			if status&(uint32(1)<<ep) != 0 {
				if u.epInNeedZLP[ep] {
					u.epInNeedZLP[ep] = false
					u.startEPInDMA(ep, nil)
				} else if u.cb.OnTransferComplete != nil {
					u.cb.OnTransferComplete(u.cb.Context, ep, true, nil)
				}
			}
		}

		// Endpoints 1..7 OUT data received from host (bits 17..23).
		for ep := uint8(1); ep < numEndpoints; ep++ {
			bit := uint8(1) << ep
			if status&(uint32(1)<<(16+ep)) != 0 {
				if (u.epOutArmed & bit) != 0 {
					u.epOutArmed &^= bit
					data := u.readEPOutDMA(ep)
					if u.cb.OnTransferComplete != nil {
						u.cb.OnTransferComplete(u.cb.Context, ep, false, data)
					}
				} else {
					// Hold the packet in USBD's internal buffer so hardware NAKs
					// further OUT packets until ArmOut(ep) is explicitly called.
					u.epOutPending |= bit
				}
			}
		}
	}

	if hw.Eventsep0setup.Load() != 0 {
		hw.Eventsep0setup.Store(0)
		u.ep0InActive = false
		u.ep0WaitingOut = false
		var raw [8]byte
		raw[0] = uint8(hw.Bmrequesttype.Load())
		raw[1] = uint8(hw.Brequest.Load())
		raw[2] = uint8(hw.Wvaluel.Load())
		raw[3] = uint8(hw.Wvalueh.Load())
		raw[4] = uint8(hw.Windexl.Load())
		raw[5] = uint8(hw.Windexh.Load())
		raw[6] = uint8(hw.Wlengthl.Load())
		raw[7] = uint8(hw.Wlengthh.Load())
		setup := coreusb.ParseSetupPacket(raw)
		u.ep0HasOutData = (setup.RequestType&0x80 == 0) && setup.Length > 0
		if u.cb.OnSetup != nil {
			u.cb.OnSetup(u.cb.Context, setup)
		}
	}
}

//sigo:interrupt usbdHandler UsbdHandler
func usbdHandler() {
	USBD.handleIRQ()
}
