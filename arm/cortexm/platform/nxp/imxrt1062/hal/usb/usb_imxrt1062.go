//go:build imxrt1062

// Package usb implements core/hal/usb.DeviceController for the NXP i.MX RT1062
// ChipIdea High-Speed (480 Mbit/s) USB 2.0 OTG controllers (USB1 and USB2) and
// their integrated UTMI PHYs (USBPHY1 and USBPHY2).
//
// Endpoint Queue Heads (dQH), Transfer Descriptors (dTD), and per-endpoint DMA
// bounce buffers reside in the 2048-byte-aligned .usb_qh section at the base of
// uncached DTCM (0x20000000), eliminating cache-line sharing hazards while
// allowing callers to pass slices located in XIP flash, cached OCRAM2, or PSRAM.
package usb

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm_analog"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/pmu"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/usb1"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/usbphy1"
	"pkg.si-go.dev/chip/arm/cortexm/reg/nvic"
	coreusb "pkg.si-go.dev/chip/core/hal/usb"
)

const (
	numEndpoints = 8
	numQH        = numEndpoints * 2
	maxEPBufSize = 1024

	// USBCMD bits
	usbcmdRS    uint32 = 1 << 0
	usbcmdRST   uint32 = 1 << 1
	usbcmdATDTW uint32 = 1 << 12
	usbcmdSUTW  uint32 = 1 << 13

	// USBSTS / USBINTR bits
	usbstsUI  uint32 = 1 << 0
	usbstsUEI uint32 = 1 << 1
	usbstsPCI uint32 = 1 << 2
	usbstsURI uint32 = 1 << 6
	usbstsSRI uint32 = 1 << 7
	usbstsSLI uint32 = 1 << 8

	// USBMODE bits
	usbmodeCMDevice uint32 = 2
	usbmodeSLOM     uint32 = 1 << 3

	// PORTSC1 bits
	portsc1HSP  uint32 = 1 << 9
	portsc1PFSC uint32 = 1 << 24

	// ENDPTCTRL bits
	endptctrlRXS uint32 = 1 << 0
	endptctrlRXR uint32 = 1 << 6
	endptctrlRXE uint32 = 1 << 7
	endptctrlTXS uint32 = 1 << 16
	endptctrlTXR uint32 = 1 << 22
	endptctrlTXE uint32 = 1 << 23

	// dQH config bits
	dqhIOS    uint32 = 1 << 15
	dqhZLTOff uint32 = 1 << 29

	// dTD status & next bits
	dtdTerminate uint32 = 1 << 0
	dtdActive    uint32 = 1 << 7
	dtdIOC       uint32 = 1 << 15

	// USBPHY CTRL bits
	phyCtrlClkGate uint32 = 1 << 30
	phyCtrlSftRst  uint32 = 1 << 31
)

// dQH is a 64-byte ChipIdea Device Endpoint Queue Head (RT1060 RM Table 55-58).
type dQH struct {
	config   uint32
	current  uint32
	next     uint32
	status   uint32
	pointer0 uint32
	pointer1 uint32
	pointer2 uint32
	pointer3 uint32
	pointer4 uint32
	reserved uint32
	setup0   uint32
	setup1   uint32
	pad      [4]uint32
}

// dTD is a 32-byte ChipIdea Device Transfer Descriptor (RT1060 RM Table 55-60).
type dTD struct {
	next     uint32
	status   uint32
	pointer0 uint32
	pointer1 uint32
	pointer2 uint32
	pointer3 uint32
	pointer4 uint32
	reserved uint32
}

// controllerDMA holds 2048-byte-aligned queue heads, 32-byte-aligned transfer
// descriptors, and DMA buffers in uncached DTCM.
type controllerDMA struct {
	qh    [numQH]dQH        // 16 * 64 = 1024 B (2048-B aligned)
	rxTD  [numEndpoints]dTD // 8 * 32  = 256 B  (32-B aligned)
	txTD  [numEndpoints]dTD // 8 * 32  = 256 B
	zlpTD [numEndpoints]dTD // 8 * 32  = 256 B  (chained ZLP descriptors)
	pad   [256]byte         // pads total struct size to a multiple of 2048 B
	rxBuf [numEndpoints][maxEPBufSize]byte
	txBuf [numEndpoints][maxEPBufSize]byte
}

//sigo:section .usb_qh
var usb1DMA controllerDMA

//sigo:section .usb_qh
var usb2DMA controllerDMA

// Config configures optional controller behavior (such as forcing Full Speed).
type Config struct {
	ForceFullSpeed bool
}

// Controller drives one i.MX RT1062 ChipIdea USB OTG controller in device mode.
type Controller struct {
	index          uint8
	irq            cortexm.Interrupt
	dma            *controllerDMA
	cb             coreusb.DeviceCallbacks
	forceFullSpeed bool
	inMPS          [numEndpoints]uint16
	outMPS         [numEndpoints]uint16
	rxArmedLen     [numEndpoints]uint16
}

var (
	// USB1 is the primary High-Speed USB OTG1 controller (micro-USB on Teensy 4.1).
	USB1 = &Controller{
		index: 0,
		irq:   imxrt1062.IrqUsbOtg1,
		dma:   &usb1DMA,
	}

	// USB2 is the secondary High-Speed USB OTG2 controller (host pads on Teensy 4.1).
	USB2 = &Controller{
		index: 1,
		irq:   imxrt1062.IrqUsbOtg2,
		dma:   &usb2DMA,
	}
)

var _ coreusb.DeviceController = (*Controller)(nil)

// Configure applies optional controller settings prior to Start.
func (c *Controller) Configure(cfg Config) error {
	c.forceFullSpeed = cfg.ForceFullSpeed
	return nil
}

// SetCallbacks registers interrupt-level protocol handlers.
func (c *Controller) SetCallbacks(cb coreusb.DeviceCallbacks) {
	c.cb = cb
}

// Start powers up the 3.0 V USB LDO, 480 MHz USB PLL, UTMI PHY, and ChipIdea
// device controller, then attaches to the USB bus.
func (c *Controller) Start() error {
	u := usb1.Instances[c.index]
	phy := usbphy1.Instances[c.index]

	// 1. Enable the 3.0 V internal USB regulator (OUTPUT_TRG=0x0F, BO_OFFSET=6, ENABLE_LINREG=1).
	pmu.Pmu.Reg3p0.Store((0x0F << 8) | (6 << 4) | 1)

	// 2. Ensure the controller's 480 MHz USB PLL is locked and clocks are active.
	if c.index == 0 {
		imxrt1062.StartUSB1PLL()
	} else {
		startUSB2PLL()
	}

	// 3. Ungate USBOH3 clock in CCM CCGR6 (CG0).
	ccm.Ccm.Ccgr6.StoreBits(3 << 0)

	// 4. Detach cleanly if the ROM or HalfKay left the controller attached so
	// USB hubs always detect a fresh connect event.
	if u.Usbcmd.Load()&usbcmdRS != 0 || (u.Usbmode.Load()&0x3) != 0 {
		u.Usbcmd.ClearBits(usbcmdRS)
		imxrt1062.DelayMicros(20_000)
	}

	// 5. Soft-reset PHY and ChipIdea controller.
	phy.Ctrlset.Store(phyCtrlSftRst)
	u.Usbcmd.StoreBits(usbcmdRST)
	for u.Usbcmd.Load()&usbcmdRST != 0 {
	}
	nvic.Nvic.Icpr[c.irq>>5].Store(1 << (c.irq & 0x1F))

	phy.Ctrlclr.Store(phyCtrlSftRst)
	phy.Ctrlclr.Store(phyCtrlClkGate)
	phy.Pwd.Store(0) // power up all UTMI transceiver blocks
	imxrt1062.DelayMicros(1_000)

	u.Burstsize.Store(0x0404)

	// 6. Enter Device Mode with Setup Lockout disabled (SLOM=1).
	u.Usbmode.Store(usbmodeCMDevice | usbmodeSLOM)
	if c.forceFullSpeed {
		u.Portsc1.StoreBits(portsc1PFSC)
	}

	// 7. Initialize 2048-byte-aligned Endpoint Queue Heads in uncached DTCM.
	for i := range c.dma.qh {
		c.dma.qh[i] = dQH{next: dtdTerminate}
	}
	c.inMPS = [numEndpoints]uint16{64}
	c.outMPS = [numEndpoints]uint16{64}
	c.rxArmedLen = [numEndpoints]uint16{}

	c.dma.qh[0].config = (64 << 16) | dqhZLTOff | dqhIOS
	c.dma.qh[1].config = (64 << 16) | dqhZLTOff

	u.Endptlistaddr().Store(uint32(uintptr(unsafe.Pointer(&c.dma.qh[0]))))
	u.Deviceaddr.Store(0)

	// Clear any stale latched status bits.
	u.Endptsetupstat.Store(u.Endptsetupstat.Load())
	u.Endptcomplete.Store(u.Endptcomplete.Load())
	u.Usbsts.Store(u.Usbsts.Load())

	// 8. Enable USB transfer, error, port-change, bus-reset, and suspend interrupts.
	u.Usbintr.Store(usbstsUI | usbstsUEI | usbstsPCI | usbstsURI | usbstsSLI)
	c.irq.SetPriority(0x80)
	c.irq.Enable()

	// 9. Attach to bus with Interrupt Threshold Control = 0 (immediate IRQ).
	cortexm.DSB()
	u.Usbcmd.Store(usbcmdRS)
	return nil
}

// Stop detaches from the USB bus and disables controller interrupts.
func (c *Controller) Stop() {
	c.irq.Disable()
	if (ccm.Ccm.Ccgr6.Load() & 0x3) == 0 {
		return
	}
	u := usb1.Instances[c.index]
	u.Usbintr.Store(0)
	u.Usbcmd.ClearBits(usbcmdRS)
	u.Endptflush.Store(0xFFFF_FFFF)
	for u.Endptflush.Load() != 0 {
	}
	u.Usbsts.Store(u.Usbsts.Load())
}

// SetAddress programs the 7-bit USB address using ChipIdea's USBADRA advance bit
// so hardware defers switching addresses until the EP0 Status IN ZLP completes.
func (c *Controller) SetAddress(addr uint8) {
	u := usb1.Instances[c.index]
	if addr == 0 {
		u.Deviceaddr.Store(0)
		return
	}
	u.Deviceaddr.Store((uint32(addr&0x7F) << 25) | (1 << 24))
}

// EnableSOF enables or disables Start-of-Frame interrupts.
func (c *Controller) EnableSOF(enabled bool) {
	u := usb1.Instances[c.index]
	state := cortexm.DisableInterrupts()
	if enabled {
		u.Usbsts.Store(usbstsSRI)
		u.Usbintr.StoreBits(usbstsSRI)
	} else {
		u.Usbintr.ClearBits(usbstsSRI)
	}
	cortexm.EnableInterrupts(state)
}

// Speed returns the negotiated bus speed (HighSpeed 480 Mbit/s or FullSpeed 12 Mbit/s).
func (c *Controller) Speed() coreusb.Speed {
	if (ccm.Ccm.Ccgr6.Load() & 0x3) == 0 {
		return coreusb.FullSpeed
	}
	u := usb1.Instances[c.index]
	if u.Portsc1.Load()&portsc1HSP != 0 {
		return coreusb.HighSpeed
	}
	return coreusb.FullSpeed
}

// ConfigureEndpoint initializes endpoint ep (0..7) for IN and/or OUT transfers.
func (c *Controller) ConfigureEndpoint(ep uint8, epType coreusb.EndpointType, inEnabled, outEnabled bool, maxPacketSize uint16) {
	if ep >= numEndpoints {
		return
	}
	u := usb1.Instances[c.index]
	if maxPacketSize > maxEPBufSize {
		maxPacketSize = maxEPBufSize
	}

	if ep == 0 {
		if maxPacketSize == 0 {
			maxPacketSize = 64
		}
		c.inMPS[0] = maxPacketSize
		c.outMPS[0] = maxPacketSize
		volatile.StoreUint32(&c.dma.qh[0].config, (uint32(maxPacketSize)<<16)|dqhZLTOff|dqhIOS)
		volatile.StoreUint32(&c.dma.qh[0].next, dtdTerminate)
		volatile.StoreUint32(&c.dma.qh[0].status, 0)
		volatile.StoreUint32(&c.dma.qh[1].config, (uint32(maxPacketSize)<<16)|dqhZLTOff)
		volatile.StoreUint32(&c.dma.qh[1].next, dtdTerminate)
		volatile.StoreUint32(&c.dma.qh[1].status, 0)
		return
	}

	// Flush any active transfer on this endpoint first.
	var flushMask uint32
	if outEnabled {
		flushMask |= uint32(1) << ep
	}
	if inEnabled {
		flushMask |= uint32(1) << (ep + 16)
	}
	if flushMask != 0 {
		u.Endptflush.Store(flushMask)
		for u.Endptflush.Load()&flushMask != 0 {
		}
		u.Endptcomplete.Store(flushMask)
	}

	var hwType uint32 = 2 // Bulk
	switch epType {
	case coreusb.EndpointIsochronous:
		hwType = 1
	case coreusb.EndpointBulk:
		hwType = 2
	case coreusb.EndpointInterrupt:
		hwType = 3
	}

	// Preserve any already-enabled opposite direction when ConfigureEndpoint is
	// called separately for IN and OUT, while never leaving RXT/TXT as 00
	// (Control), which is invalid on ENDPTCTRL1..7 in ChipIdea hardware.
	ctrlReg := c.endptctrlPtr(ep)
	cur := volatile.LoadUint32(ctrlReg)

	rxPart := cur & 0xFFFF
	txPart := cur & 0xFFFF_0000

	if epType == coreusb.EndpointDisabled {
		if outEnabled {
			rxPart = 2 << 2
		}
		if inEnabled {
			txPart = 2 << 18
		}
	} else {
		if outEnabled {
			c.outMPS[ep] = maxPacketSize
			c.rxArmedLen[ep] = 0
			qhOut := &c.dma.qh[int(ep)*2]
			volatile.StoreUint32(&qhOut.config, (uint32(maxPacketSize)<<16)|dqhZLTOff)
			volatile.StoreUint32(&qhOut.next, dtdTerminate)
			volatile.StoreUint32(&qhOut.status, 0)
			rxPart = (hwType << 2) | endptctrlRXR | endptctrlRXE
		} else if (rxPart & (0x3 << 2)) == 0 {
			rxPart |= 2 << 2 // non-control placeholder on unused direction
		}

		if inEnabled {
			c.inMPS[ep] = maxPacketSize
			qhIn := &c.dma.qh[int(ep)*2+1]
			volatile.StoreUint32(&qhIn.config, (uint32(maxPacketSize)<<16)|dqhZLTOff)
			volatile.StoreUint32(&qhIn.next, dtdTerminate)
			volatile.StoreUint32(&qhIn.status, 0)
			txPart = (hwType << 18) | endptctrlTXR | endptctrlTXE
		} else if (txPart & (0x3 << 18)) == 0 {
			txPart |= 2 << 18 // non-control placeholder on unused direction
		}
	}

	volatile.StoreUint32(ctrlReg, txPart|rxPart)
}

// ArmOut primes endpoint ep OUT to receive up to outMPS[ep] bytes into uncached DTCM.
func (c *Controller) ArmOut(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	u := usb1.Instances[c.index]
	mask := uint32(1) << ep

	// If already primed in hardware, nothing to do.
	if u.Endptprime.Load()&mask != 0 || u.Endptstat.Load()&mask != 0 {
		return
	}

	mps := c.outMPS[ep]
	if mps == 0 {
		mps = 64
	}
	if mps > maxEPBufSize {
		mps = maxEPBufSize
	}
	c.rxArmedLen[ep] = mps

	bufAddr := uint32(uintptr(unsafe.Pointer(&c.dma.rxBuf[ep][0])))
	td := &c.dma.rxTD[ep]
	fillDTD(td, dtdTerminate, (uint32(mps)<<16)|dtdIOC|dtdActive, bufAddr)

	qh := &c.dma.qh[int(ep)*2]
	volatile.StoreUint32(&qh.next, uint32(uintptr(unsafe.Pointer(td))))
	volatile.StoreUint32(&qh.status, 0)
	cortexm.DSB()
	u.Endptprime.Store(mask)
}

// Send copies data into uncached DTCM and primes endpoint ep IN. When
// zlpIfExactMultiple is true and len(data) is a non-zero multiple of the
// endpoint's max packet size, a second 0-byte dTD is chained so hardware sends
// the terminating ZLP before raising completion.
func (c *Controller) Send(ep uint8, data []byte, zlpIfExactMultiple bool) {
	if ep >= numEndpoints {
		return
	}
	if len(data) == 0 {
		c.SendZLP(ep)
		return
	}
	n := len(data)
	if n > maxEPBufSize {
		n = maxEPBufSize
	}
	copy(c.dma.txBuf[ep][:n], data[:n])

	mps := c.inMPS[ep]
	if mps == 0 {
		mps = 64
	}
	needZLP := zlpIfExactMultiple && uint16(n)%mps == 0

	bufAddr := uint32(uintptr(unsafe.Pointer(&c.dma.txBuf[ep][0])))
	td := &c.dma.txTD[ep]
	if needZLP {
		zlp := &c.dma.zlpTD[ep]
		fillDTD(zlp, dtdTerminate, dtdIOC|dtdActive, 0)
		fillDTD(td, uint32(uintptr(unsafe.Pointer(zlp))), (uint32(n)<<16)|dtdActive, bufAddr)
	} else {
		fillDTD(td, dtdTerminate, (uint32(n)<<16)|dtdIOC|dtdActive, bufAddr)
	}

	c.primeIn(ep, td)
}

// SendZLP transmits a zero-length packet on endpoint ep IN.
func (c *Controller) SendZLP(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	td := &c.dma.txTD[ep]
	fillDTD(td, dtdTerminate, dtdIOC|dtdActive, 0)
	c.primeIn(ep, td)
}

func (c *Controller) primeIn(ep uint8, td *dTD) {
	u := usb1.Instances[c.index]
	mask := uint32(1) << (ep + 16)
	if u.Endptprime.Load()&mask != 0 || u.Endptstat.Load()&mask != 0 {
		u.Endptflush.Store(mask)
		for u.Endptflush.Load()&mask != 0 {
		}
	}
	qh := &c.dma.qh[int(ep)*2+1]
	volatile.StoreUint32(&qh.next, uint32(uintptr(unsafe.Pointer(td))))
	volatile.StoreUint32(&qh.status, 0)
	cortexm.DSB()
	u.Endptprime.Store(mask)
}

// Stall stalls endpoint ep.
func (c *Controller) Stall(ep uint8) {
	if ep >= numEndpoints {
		return
	}
	u := usb1.Instances[c.index]
	if ep == 0 {
		u.Endptctrl0.StoreBits(endptctrlTXS | endptctrlRXS)
		return
	}
	ctrlReg := c.endptctrlPtr(ep)
	cur := volatile.LoadUint32(ctrlReg)
	if cur&endptctrlTXE != 0 {
		cur |= endptctrlTXS
	}
	if cur&endptctrlRXE != 0 {
		cur |= endptctrlRXS
	}
	volatile.StoreUint32(ctrlReg, cur)
}

// SerialNumber writes a deterministic uppercase hex serial string derived from
// the factory OCOTP MAC/UID fuses into dst and returns its byte length.
func (c *Controller) SerialNumber(dst []byte) int {
	const hex = "0123456789ABCDEF"
	uid := imxrt1062.UniqueID()
	n := 16
	if len(dst) < n {
		n = len(dst)
	}
	for i := 0; i < n; i++ {
		dst[i] = hex[(uid>>uint((15-i)*4))&0xF]
	}
	return n
}

func fillDTD(td *dTD, next, status, addr uint32) {
	volatile.StoreUint32(&td.next, next)
	volatile.StoreUint32(&td.status, status)
	volatile.StoreUint32(&td.pointer0, addr)
	page := addr & 0xFFFF_F000
	volatile.StoreUint32(&td.pointer1, page+0x1000)
	volatile.StoreUint32(&td.pointer2, page+0x2000)
	volatile.StoreUint32(&td.pointer3, page+0x3000)
	volatile.StoreUint32(&td.pointer4, page+0x4000)
	volatile.StoreUint32(&td.reserved, 0)
}

func (c *Controller) endptctrlPtr(ep uint8) *uint32 {
	base := uintptr(unsafe.Pointer(&usb1.Instances[c.index].Endptctrl0))
	return (*uint32)(unsafe.Pointer(base + uintptr(ep)*4))
}

func (c *Controller) handleIRQ() {
	u := usb1.Instances[c.index]
	status := u.Usbsts.Load()
	if status == 0 {
		return
	}
	u.Usbsts.Store(status)

	// 1. Bus Reset (RT1060 RM 55.5.4.2.1).
	if status&usbstsURI != 0 {
		u.Endptsetupstat.Store(u.Endptsetupstat.Load())
		u.Endptcomplete.Store(u.Endptcomplete.Load())
		for u.Endptprime.Load() != 0 {
		}
		u.Endptflush.Store(0xFFFF_FFFF)
		for u.Endptflush.Load() != 0 {
		}
		u.Deviceaddr.Store(0)
		for ep := uint8(1); ep < numEndpoints; ep++ {
			volatile.StoreUint32(c.endptctrlPtr(ep), (2<<18)|(2<<2))
			c.rxArmedLen[ep] = 0
		}
		c.rxArmedLen[0] = 0
		if c.cb.OnBusReset != nil {
			c.cb.OnBusReset(c.cb.Context)
		}
	}

	// 2. SETUP packets and endpoint completions.
	if status&(usbstsUI|usbstsUEI) != 0 {
		// Service any newly arrived EP0 SETUP tokens first via SUTW tripwire.
		setupStat := u.Endptsetupstat.Load()
		for setupStat&1 != 0 {
			u.Endptsetupstat.Store(1)
			var w0, w1 uint32
			for {
				u.Usbcmd.StoreBits(usbcmdSUTW)
				w0 = volatile.LoadUint32(&c.dma.qh[0].setup0)
				w1 = volatile.LoadUint32(&c.dma.qh[0].setup1)
				if u.Usbcmd.Load()&usbcmdSUTW != 0 {
					break
				}
			}
			u.Usbcmd.ClearBits(usbcmdSUTW)

			// Flush any prior EP0 IN/OUT dTDs before running the new SETUP transaction.
			const ep0Flush = (1 << 16) | (1 << 0)
			u.Endptflush.Store(ep0Flush)
			for u.Endptflush.Load()&ep0Flush != 0 {
			}
			u.Endptcomplete.Store(ep0Flush)
			c.rxArmedLen[0] = 0

			if c.cb.OnSetup != nil {
				c.cb.OnSetup(c.cb.Context, coreusb.SetupPacket{
					RequestType: uint8(w0),
					Request:     uint8(w0 >> 8),
					Value:       uint16(w0 >> 16),
					Index:       uint16(w1),
					Length:      uint16(w1 >> 16),
				})
			}
			setupStat = u.Endptsetupstat.Load()
		}

		// Service completed IN and OUT dTDs.
		comp := u.Endptcomplete.Load()
		if comp != 0 {
			u.Endptcomplete.Store(comp)

			// IN completions (bits 16..23).
			txComp := (comp >> 16) & 0xFF
			for ep := uint8(0); txComp != 0 && ep < numEndpoints; ep++ {
				bit := uint32(1) << ep
				if txComp&bit == 0 {
					continue
				}
				txComp &^= bit
				// Ignore if hardware has not yet retired the final chained dTD.
				if volatile.LoadUint32(&c.dma.txTD[ep].status)&dtdActive != 0 ||
					volatile.LoadUint32(&c.dma.zlpTD[ep].status)&dtdActive != 0 {
					continue
				}
				if c.cb.OnTransferComplete != nil {
					c.cb.OnTransferComplete(c.cb.Context, ep, true, nil)
				}
			}

			// OUT completions (bits 0..7).
			rxComp := comp & 0xFF
			for ep := uint8(0); rxComp != 0 && ep < numEndpoints; ep++ {
				bit := uint32(1) << ep
				if rxComp&bit == 0 {
					continue
				}
				rxComp &^= bit
				tdStatus := volatile.LoadUint32(&c.dma.rxTD[ep].status)
				if tdStatus&dtdActive != 0 {
					continue
				}
				rem := uint16((tdStatus >> 16) & 0x7FFF)
				armed := c.rxArmedLen[ep]
				c.rxArmedLen[ep] = 0
				var n uint16
				if armed >= rem {
					n = armed - rem
				}
				if c.cb.OnTransferComplete != nil {
					c.cb.OnTransferComplete(c.cb.Context, ep, false, c.dma.rxBuf[ep][:n])
				}
			}
		}
	}

	// 3. Start-of-Frame.
	if status&usbstsSRI != 0 && (u.Usbintr.Load()&usbstsSRI) != 0 {
		if c.cb.OnSOF != nil {
			c.cb.OnSOF(c.cb.Context)
		}
	}
}

func startUSB2PLL() {
	const (
		pllBypass     = 1 << 16
		pllPower      = 1 << 12
		pllEnable     = 1 << 13
		pllDivSelect  = 1 << 1
		pllEnUSBClks  = 1 << 6
		pllLock       = 1 << 31
		pllBypassMask = 0x3 << 14
	)
	for {
		n := ccm_analog.CcmAnalog.Pllusb2.Load()
		if n&pllDivSelect != 0 {
			ccm_analog.CcmAnalog.Pllusb2clr.Store(pllBypassMask)
			ccm_analog.CcmAnalog.Pllusb2set.Store(pllBypass)
			ccm_analog.CcmAnalog.Pllusb2clr.Store(pllPower | pllDivSelect | pllEnable | pllEnUSBClks)
			continue
		}
		if n&pllEnable == 0 {
			ccm_analog.CcmAnalog.Pllusb2set.Store(pllEnable)
			continue
		}
		if n&pllPower == 0 {
			ccm_analog.CcmAnalog.Pllusb2set.Store(pllPower)
			continue
		}
		if n&pllLock == 0 {
			continue
		}
		if n&pllBypass != 0 {
			ccm_analog.CcmAnalog.Pllusb2clr.Store(pllBypass)
			continue
		}
		if n&pllEnUSBClks == 0 {
			ccm_analog.CcmAnalog.Pllusb2set.Store(pllEnUSBClks)
			continue
		}
		return
	}
}

//sigo:interrupt usbOtg1Handler UsbOtg1Handler
func usbOtg1Handler() {
	USB1.handleIRQ()
}

//sigo:interrupt usbOtg2Handler UsbOtg2Handler
func usbOtg2Handler() {
	USB2.handleIRQ()
}
