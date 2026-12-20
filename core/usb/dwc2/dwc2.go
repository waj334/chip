// Package dwc2 drives the device mode of the Synopsys DesignWare USB 2.0
// OTG controller (DWC2), the USB block of the STM32 OTG_FS/OTG_HS
// peripherals and of the ESP32-S2 and ESP32-S3.
//
// Core holds everything the controller does the same way on every chip:
// core reset, FIFO partitioning, endpoints, the SETUP/OUT/IN state machine
// and the interrupt handler. A platform USB package embeds Core in its
// controller type, so the type implements most of usb.DeviceController,
// and adds what differs per chip: clocks, pins, the PHY and VBUS
// detection (the STM32 GCCFG register, the ESP32 USB_WRAP block), the
// interrupt line and SerialNumber. Its Start calls, in order:
//
//	c.SelectPHY(ulpi)    // with the global interrupt masked
//	c.SoftReset()
//	                     // platform PHY and VBUS setup
//	c.InitDevice()
//	                     // enable the interrupt line
//	c.Connect()
//
// and its interrupt handler calls HandleIRQ.
package dwc2

import (
	"unsafe"
	"volatile"

	halusb "pkg.si-go.dev/chip/core/hal/usb"
)

// MaxEndpoints is the number of endpoints (EP0 included) Core drives, in
// each direction. Six covers two CDC ACM ports (endpoints 1 to 4) plus one.
const MaxEndpoints = 6

// bufSize is the per-endpoint transfer buffer: one high-speed bulk packet,
// and room for a configuration descriptor sent over EP0.
const bufSize = 512

// ep0Packet is the EP0 packet size. EP0 IN transfers longer than one packet
// are split into one hardware transfer per packet, because DIEPTSIZ0 holds
// at most 127 bytes and three packets.
const ep0Packet = 64

// Register offsets from the controller base.
const (
	rGOTGCTL   = 0x000
	rGAHBCFG   = 0x008
	rGUSBCFG   = 0x00C
	rGRSTCTL   = 0x010
	rGINTSTS   = 0x014
	rGINTMSK   = 0x018
	rGRXSTSP   = 0x020
	rGRXFSIZ   = 0x024
	rDIEPTXF0  = 0x028
	rGOTGINT   = 0x004
	rDIEPTXF1  = 0x104 // DIEPTXFn at 0x104 + 4*(n-1)
	rDCFG      = 0x800
	rDCTL      = 0x804
	rDSTS      = 0x808
	rDIEPMSK   = 0x810
	rDOEPMSK   = 0x814
	rDAINT     = 0x818
	rDAINTMSK  = 0x81C
	rDIEPEMPMS = 0x834
	rDIEPCTL0  = 0x900 // IN endpoint n registers at 0x900 + 0x20*n
	rDOEPCTL0  = 0xB00 // OUT endpoint n registers at 0xB00 + 0x20*n
	rPCGCCTL   = 0xE00
	rFIFO0     = 0x1000 // endpoint n FIFO at 0x1000 * (n+1)

	epStride = 0x20
	oCTL     = 0x00
	oINT     = 0x08
	oTSIZ    = 0x10
	oTXFSTS  = 0x18
)

// Register bits.
const (
	gahbcfgGINT = 1 << 0

	gotgctlBVALOEN  = 1 << 6
	gotgctlBVALOVAL = 1 << 7

	gusbcfgPHYSEL     = 1 << 6
	gusbcfgTRDTShift  = 10
	gusbcfgTRDTMask   = 0xF << gusbcfgTRDTShift
	gusbcfgULPIEVBUSD = 1 << 20
	gusbcfgULPIEVBUSI = 1 << 21
	gusbcfgFHMOD      = 1 << 29
	gusbcfgFDMOD      = 1 << 30

	grstctlCSRST      = 1 << 0
	grstctlRXFFLSH    = 1 << 4
	grstctlTXFFLSH    = 1 << 5
	grstctlTXFNUMShft = 6
	grstctlAHBIDL     = 1 << 31

	gintCMOD    = 1 << 0
	gintSOF     = 1 << 3
	gintRXFLVL  = 1 << 4
	gintUSBSUSP = 1 << 11
	gintUSBRST  = 1 << 12
	gintENUMDNE = 1 << 13
	gintIEPINT  = 1 << 18
	gintOEPINT  = 1 << 19
	gintWKUINT  = 1 << 31

	dcfgDSPDMask = 0x3
	dcfgDADShift = 4
	dcfgDADMask  = 0x7F << dcfgDADShift

	dctlRWUSIG = 1 << 0
	dctlSDIS   = 1 << 1

	dstsENUMSPDShift = 1
	dstsENUMSPDMask  = 0x3 << dstsENUMSPDShift

	epctlUSBAEP     = 1 << 15
	epctlEPTYPShift = 18
	epctlSTALL      = 1 << 21
	epctlTXFNUMShft = 22
	epctlCNAK       = 1 << 26
	epctlSNAK       = 1 << 27
	epctlSD0PID     = 1 << 28
	epctlEPENA      = 1 << 31

	epintXFRC = 1 << 0
	epintSTUP = 1 << 3
	epintTXFE = 1 << 7

	epintClearAll = 0xFB7F

	tsizPKTCNTShift = 19
	tsizSTUPCNTShft = 29
)

// FIFOLayout partitions the controller's FIFO RAM, in 32-bit words. The
// receive FIFO comes first, then one transmit FIFO per IN endpoint. Zero
// entries in TxWords leave that endpoint without a FIFO.
type FIFOLayout struct {
	RxWords uint16
	TxWords [MaxEndpoints]uint16
}

// Config configures the controller-independent part of a DWC2 device.
type Config struct {
	// Base is the controller's register base address.
	Base uintptr

	// FIFO partitions the FIFO RAM.
	FIFO FIFOLayout

	// HighSpeed selects high speed (DCFG.DSPD = 0, a ULPI or UTMI PHY);
	// otherwise the core runs at full speed on its internal PHY (DSPD = 3).
	HighSpeed bool

	// TurnaroundTime is GUSBCFG.TRDT. Zero means 9, the value for an AHB
	// clock above 32 MHz with a 16-bit UTMI or the internal full-speed PHY.
	TurnaroundTime uint8

	// ForceBValid overrides the B-session valid signal, for boards that
	// do not route VBUS to the controller (GOTGCTL.BVALOEN/BVALOVAL).
	ForceBValid bool
}

// Core is the shared device-mode state of one DWC2 controller.
type Core struct {
	cfg       Config
	callbacks halusb.DeviceCallbacks

	maxPkt   [MaxEndpoints]uint16
	setupBuf [8]byte
	rxBuf    [MaxEndpoints][bufSize]byte
	rxLen    [MaxEndpoints]int

	// IN transfer state: txBuf[:txLen] is the whole transfer, txPos the
	// bytes written to the FIFO, xferEnd the end of the hardware transfer
	// in progress (EP0 sends one packet per hardware transfer).
	txBuf   [MaxEndpoints][bufSize]byte
	txPos   [MaxEndpoints]int
	txLen   [MaxEndpoints]int
	xferEnd [MaxEndpoints]int
	needZLP [MaxEndpoints]bool
}

// SetConfig stores the controller-independent configuration. Platforms
// call it before Start.
func (c *Core) SetConfig(cfg Config) {
	if cfg.TurnaroundTime == 0 {
		cfg.TurnaroundTime = 9
	}
	c.cfg = cfg
}

// Config returns the stored configuration.
func (c *Core) Config() Config {
	return c.cfg
}

func (c *Core) reg(off uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(c.cfg.Base + off))
}

func (c *Core) load(off uintptr) uint32     { return volatile.LoadUint32(c.reg(off)) }
func (c *Core) store(off uintptr, v uint32) { volatile.StoreUint32(c.reg(off), v) }
func (c *Core) set(off uintptr, bits uint32) {
	c.store(off, c.load(off)|bits)
}
func (c *Core) clear(off uintptr, bits uint32) {
	c.store(off, c.load(off)&^bits)
}

func inEP(ep uint8, off uintptr) uintptr  { return rDIEPCTL0 + uintptr(ep)*epStride + off }
func outEP(ep uint8, off uintptr) uintptr { return rDOEPCTL0 + uintptr(ep)*epStride + off }

// waitBits polls register off until (value & mask != 0) equals set, for at
// most n reads. Each poll is a register read, so the bound holds at any CPU
// clock. It takes no closures, so it is safe in interrupt context.
func (c *Core) waitBits(off uintptr, mask uint32, set bool, n int) {
	for i := 0; i < n && (c.load(off)&mask != 0) != set; i++ {
	}
}

// settle reads GRSTCTL n times, a few AHB cycles each, to let the core
// finish an operation the datasheet asks software to wait for.
func (c *Core) settle(n int) {
	for i := 0; i < n; i++ {
		_ = c.load(rGRSTCTL)
	}
}

// SetCallbacks implements usb.DeviceController.
func (c *Core) SetCallbacks(cb halusb.DeviceCallbacks) {
	c.callbacks = cb
}

// SelectPHY masks the global interrupt and selects the PHY interface: the
// internal full-speed transceiver, or ULPI when ulpi is set. The core must
// be soft-reset (SoftReset) afterwards.
func (c *Core) SelectPHY(ulpi bool) {
	c.clear(rGAHBCFG, gahbcfgGINT)
	if ulpi {
		c.clear(rGUSBCFG, gusbcfgPHYSEL|gusbcfgULPIEVBUSD|gusbcfgULPIEVBUSI)
	} else {
		c.set(rGUSBCFG, gusbcfgPHYSEL)
	}
}

// SoftReset waits for the AHB master to go idle and resets the core.
func (c *Core) SoftReset() {
	c.waitBits(rGRSTCTL, grstctlAHBIDL, true, 500_000)
	// The reset completes in the PHY clock domain: give the PHY selected
	// just before (SelectPHY) time to start its clock, or CSRST can stay
	// set for good. The STM32H7's internal FS PHY needed this.
	c.settle(10_000)
	c.set(rGRSTCTL, grstctlCSRST)
	c.waitBits(rGRSTCTL, grstctlCSRST, false, 500_000)
	c.settle(10_000)
}

// InitDevice puts the core in device mode with D+ disconnected, partitions
// the FIFOs and unmasks the device interrupts. Connect attaches to the bus.
func (c *Core) InitDevice() {
	if c.cfg.ForceBValid {
		c.set(rGOTGCTL, gotgctlBVALOVAL|gotgctlBVALOEN)
	} else {
		c.clear(rGOTGCTL, gotgctlBVALOEN)
	}

	// Force device mode and set the turnaround time.
	usbcfg := c.load(rGUSBCFG) &^ (gusbcfgFHMOD | gusbcfgTRDTMask)
	usbcfg |= gusbcfgFDMOD | uint32(c.cfg.TurnaroundTime&0xF)<<gusbcfgTRDTShift
	c.store(rGUSBCFG, usbcfg)
	c.waitBits(rGINTSTS, gintCMOD, false, 2_000_000)

	// Ungate the PHY clock; keep D+ soft-disconnected while configuring.
	c.store(rPCGCCTL, 0)
	c.set(rDCTL, dctlSDIS)

	dcfg := c.load(rDCFG) &^ (dcfgDADMask | dcfgDSPDMask)
	if !c.cfg.HighSpeed {
		dcfg |= 3 // full speed on the internal PHY
	}
	c.store(rDCFG, dcfg)

	// Partition the FIFO RAM: receive FIFO, then one transmit FIFO per IN
	// endpoint.
	f := &c.cfg.FIFO
	c.store(rGRXFSIZ, uint32(f.RxWords))
	start := uint32(f.RxWords)
	for ep := 0; ep < MaxEndpoints; ep++ {
		words := uint32(f.TxWords[ep])
		v := words<<16 | start
		if ep == 0 {
			c.store(rDIEPTXF0, v)
		} else if words != 0 {
			c.store(rDIEPTXF1+uintptr(ep-1)*4, v)
		}
		start += words
	}
	c.flushTxFIFO(0x10)
	c.flushRxFIFO()

	// Clear pending endpoint and core interrupts.
	c.store(rDIEPMSK, 0)
	c.store(rDOEPMSK, 0)
	c.store(rDAINTMSK, 0)
	c.store(rDIEPEMPMS, 0)
	for ep := uint8(0); ep < MaxEndpoints; ep++ {
		c.store(inEP(ep, oINT), epintClearAll)
		c.store(outEP(ep, oINT), epintClearAll)
	}
	c.store(rGOTGINT, 0xFFFFFFFF)
	c.store(rGINTSTS, 0xBFFFFFFF)

	// Unmask device-mode endpoint and core interrupts.
	c.store(rDIEPMSK, epintXFRC)
	c.store(rDOEPMSK, epintXFRC|epintSTUP)
	c.store(rGINTMSK, gintUSBRST|gintENUMDNE|gintRXFLVL|gintIEPINT|gintOEPINT|gintUSBSUSP|gintWKUINT)
}

// Connect enables the global interrupt and attaches D+ to the bus.
func (c *Core) Connect() {
	c.set(rGAHBCFG, gahbcfgGINT)
	c.clear(rDCTL, dctlSDIS)
}

// Disconnect masks the global interrupt and detaches D+ from the bus. The
// platform should wait a few milliseconds before powering the PHY down, so
// the host notices.
func (c *Core) Disconnect() {
	c.clear(rGAHBCFG, gahbcfgGINT)
	c.set(rDCTL, dctlSDIS)
}

func (c *Core) flushTxFIFO(num uint8) {
	c.store(rGRSTCTL, uint32(num&0x1F)<<grstctlTXFNUMShft|grstctlTXFFLSH)
	c.waitBits(rGRSTCTL, grstctlTXFFLSH, false, 200_000)
	c.settle(50)
}

func (c *Core) flushRxFIFO() {
	c.store(rGRSTCTL, grstctlRXFFLSH)
	c.waitBits(rGRSTCTL, grstctlRXFFLSH, false, 200_000)
	c.settle(50)
}

// SetAddress implements usb.DeviceController. DWC2 latches DCFG.DAD for
// the transaction after the current control status stage, so the address
// is programmed as soon as SET_ADDRESS arrives.
func (c *Core) SetAddress(addr uint8) {
	dcfg := c.load(rDCFG) &^ dcfgDADMask
	c.store(rDCFG, dcfg|uint32(addr&0x7F)<<dcfgDADShift)
}

// EnableSOF implements usb.DeviceController.
func (c *Core) EnableSOF(enabled bool) {
	if enabled {
		c.set(rGINTMSK, gintSOF)
	} else {
		c.clear(rGINTMSK, gintSOF)
	}
}

// Speed implements usb.DeviceController: DSTS.ENUMSPD 0 is high speed,
// anything else full speed.
func (c *Core) Speed() halusb.Speed {
	if c.load(rDSTS)&dstsENUMSPDMask == 0 {
		return halusb.HighSpeed
	}
	return halusb.FullSpeed
}

func endpointType(t halusb.EndpointType) uint32 {
	switch t {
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

func (c *Core) armEP0Setup() {
	// STUPCNT = 3, PKTCNT = 1, XFRSIZ = 64 bytes.
	c.store(outEP(0, oTSIZ), 3<<tsizSTUPCNTShft|1<<tsizPKTCNTShift|ep0Packet)
	ctl := c.load(outEP(0, oCTL)) &^ epctlSTALL
	c.store(outEP(0, oCTL), ctl|epctlUSBAEP|epctlCNAK|epctlEPENA)
}

// ConfigureEndpoint implements usb.DeviceController.
func (c *Core) ConfigureEndpoint(ep uint8, epType halusb.EndpointType, inEnabled, outEnabled bool, maxPacketSize uint16) {
	if ep >= MaxEndpoints {
		return
	}
	if ep == 0 {
		c.maxPkt[0] = ep0Packet
		// On EP0, MPSIZ = 0 encodes 64 bytes.
		c.store(inEP(0, oCTL), epctlUSBAEP|epctlSNAK)
		c.set(rDAINTMSK, 1|1<<16)
		c.armEP0Setup()
		return
	}

	if epType == halusb.EndpointDisabled {
		c.clear(inEP(ep, oCTL), epctlUSBAEP)
		c.clear(outEP(ep, oCTL), epctlUSBAEP)
		c.clear(rDAINTMSK, 1<<ep|1<<(16+ep))
		return
	}
	if maxPacketSize == 0 {
		maxPacketSize = 64
	}
	c.maxPkt[ep] = maxPacketSize
	typ := endpointType(epType) << epctlEPTYPShift
	if inEnabled {
		c.store(inEP(ep, oCTL), uint32(maxPacketSize&0x7FF)|epctlUSBAEP|typ|
			uint32(ep)<<epctlTXFNUMShft|epctlSD0PID|epctlSNAK)
		c.set(rDAINTMSK, 1<<ep)
	}
	if outEnabled {
		c.store(outEP(ep, oCTL), uint32(maxPacketSize&0x7FF)|epctlUSBAEP|typ|epctlSD0PID|epctlSNAK)
		c.set(rDAINTMSK, 1<<(16+ep))
	}
}

func (c *Core) packetSize(ep uint8) int {
	if p := int(c.maxPkt[ep]); p != 0 {
		return p
	}
	return 64
}

// ArmOut implements usb.DeviceController.
func (c *Core) ArmOut(ep uint8) {
	if ep >= MaxEndpoints {
		return
	}
	c.rxLen[ep] = 0
	if ep == 0 {
		c.armEP0Setup()
		return
	}
	c.store(outEP(ep, oTSIZ), 1<<tsizPKTCNTShift|uint32(c.packetSize(ep)))
	ctl := c.load(outEP(ep, oCTL)) &^ epctlSTALL
	c.store(outEP(ep, oCTL), ctl|epctlCNAK|epctlEPENA)
}

func (c *Core) fifo(ep uint8) *uint32 {
	return c.reg(rFIFO0 + uintptr(ep)*0x1000)
}

// writeTxFIFO copies the current hardware transfer of ep into its FIFO,
// one packet at a time while there is room, and asks for a TXFE interrupt
// to continue when there is not.
func (c *Core) writeTxFIFO(ep uint8) {
	fifo := c.fifo(ep)
	buf := &c.txBuf[ep]
	pkt := c.packetSize(ep)
	for c.txPos[ep] < c.xferEnd[ep] {
		chunk := c.xferEnd[ep] - c.txPos[ep]
		if chunk > pkt {
			chunk = pkt
		}
		words := (chunk + 3) / 4
		if int(c.load(inEP(ep, oTXFSTS))&0xFFFF) < words {
			c.set(rDIEPEMPMS, 1<<ep)
			return
		}
		pos := c.txPos[ep]
		end := pos + chunk
		for w := 0; w < words; w++ {
			var word uint32
			for b := 0; b < 4; b++ {
				if i := pos + w*4 + b; i < end {
					word |= uint32(buf[i]) << (8 * b)
				}
			}
			volatile.StoreUint32(fifo, word)
		}
		c.txPos[ep] = end
	}
	c.clear(rDIEPEMPMS, 1<<ep)
}

// startIn starts the next hardware transfer of ep's pending IN data: the
// rest of it, or one packet on EP0.
func (c *Core) startIn(ep uint8) {
	n := c.txLen[ep] - c.txPos[ep]
	if ep == 0 && n > ep0Packet {
		n = ep0Packet
	}
	c.xferEnd[ep] = c.txPos[ep] + n
	pkt := c.packetSize(ep)
	pktCnt := (n + pkt - 1) / pkt
	if pktCnt == 0 {
		pktCnt = 1 // zero-length packet
	}
	c.store(inEP(ep, oTSIZ), uint32(pktCnt)<<tsizPKTCNTShift|uint32(n))
	ctl := c.load(inEP(ep, oCTL)) &^ epctlSTALL
	c.store(inEP(ep, oCTL), ctl|epctlCNAK|epctlEPENA)
	if n > 0 {
		c.writeTxFIFO(ep)
	}
}

// Send implements usb.DeviceController. Data beyond the endpoint buffer
// (512 bytes) is dropped.
func (c *Core) Send(ep uint8, data []byte, zlpIfExactMultiple bool) {
	if ep >= MaxEndpoints {
		return
	}
	if len(data) == 0 {
		c.needZLP[ep] = false
		c.SendZLP(ep)
		return
	}
	n := copy(c.txBuf[ep][:], data)
	c.txPos[ep] = 0
	c.txLen[ep] = n
	c.needZLP[ep] = zlpIfExactMultiple && n%c.packetSize(ep) == 0
	c.startIn(ep)
}

// SendZLP implements usb.DeviceController.
func (c *Core) SendZLP(ep uint8) {
	if ep >= MaxEndpoints {
		return
	}
	c.txPos[ep] = 0
	c.txLen[ep] = 0
	c.startIn(ep)
}

// Stall implements usb.DeviceController.
func (c *Core) Stall(ep uint8) {
	if ep >= MaxEndpoints {
		return
	}
	c.set(inEP(ep, oCTL), epctlSTALL)
	c.set(outEP(ep, oCTL), epctlSTALL)
	if ep == 0 {
		c.armEP0Setup()
	}
}

func (c *Core) drainRxFIFO() {
	fifo := c.fifo(0)
	for c.load(rGINTSTS)&gintRXFLVL != 0 {
		sts := c.load(rGRXSTSP)
		ep := uint8(sts & 0xF)
		bcnt := int((sts >> 4) & 0x7FF)
		pktsts := (sts >> 17) & 0xF
		words := (bcnt + 3) / 4

		switch {
		case pktsts == 6: // SETUP packet received
			for w := 0; w < words; w++ {
				word := volatile.LoadUint32(fifo)
				if w < 2 {
					c.setupBuf[w*4] = byte(word)
					c.setupBuf[w*4+1] = byte(word >> 8)
					c.setupBuf[w*4+2] = byte(word >> 16)
					c.setupBuf[w*4+3] = byte(word >> 24)
				}
			}
		case pktsts == 2 && ep < MaxEndpoints: // OUT data packet received
			pos := c.rxLen[ep]
			buf := &c.rxBuf[ep]
			for w := 0; w < words; w++ {
				word := volatile.LoadUint32(fifo)
				for b := 0; b < 4 && w*4+b < bcnt; b++ {
					if pos < len(buf) {
						buf[pos] = byte(word >> (8 * b))
						pos++
					}
				}
			}
			c.rxLen[ep] = pos
		default:
			for w := 0; w < words; w++ {
				_ = volatile.LoadUint32(fifo)
			}
		}
	}
}

// HandleIRQ services the controller's interrupt. Platforms call it from
// their USB interrupt handler.
func (c *Core) HandleIRQ() {
	gint := c.load(rGINTSTS) & c.load(rGINTMSK)
	if gint == 0 {
		return
	}

	if gint&gintUSBRST != 0 {
		c.store(rGINTSTS, gintUSBRST)
		c.clear(rDCTL, dctlRWUSIG)
		c.flushTxFIFO(0x10)
		for ep := uint8(0); ep < MaxEndpoints; ep++ {
			c.store(inEP(ep, oINT), epintClearAll)
			c.store(outEP(ep, oINT), epintClearAll)
			c.rxLen[ep] = 0
			c.txPos[ep] = 0
			c.txLen[ep] = 0
			c.xferEnd[ep] = 0
			c.needZLP[ep] = false
		}
		c.store(rDIEPEMPMS, 0)
		c.clear(rDCFG, dcfgDADMask)
		if c.callbacks.OnBusReset != nil {
			c.callbacks.OnBusReset(c.callbacks.Context)
		}
	}

	if gint&gintENUMDNE != 0 {
		c.store(rGINTSTS, gintENUMDNE)
	}

	if gint&gintRXFLVL != 0 {
		c.drainRxFIFO()
	}

	if gint&gintOEPINT != 0 {
		bits := (c.load(rDAINT) & c.load(rDAINTMSK)) >> 16
		for ep := uint8(0); ep < MaxEndpoints; ep++ {
			if bits&(1<<ep) == 0 {
				continue
			}
			oepint := c.load(outEP(ep, oINT))
			c.store(outEP(ep, oINT), oepint)

			if ep == 0 && oepint&epintSTUP != 0 {
				c.rxLen[0] = 0
				if c.callbacks.OnSetup != nil {
					c.callbacks.OnSetup(c.callbacks.Context, halusb.ParseSetupPacket(c.setupBuf))
				}
				// Keep EP0 OUT armed for the next SETUP, even after a
				// request with no data stage.
				if c.load(outEP(0, oCTL))&epctlEPENA == 0 {
					c.armEP0Setup()
				}
			} else if oepint&epintXFRC != 0 {
				n := c.rxLen[ep]
				c.rxLen[ep] = 0
				if c.callbacks.OnTransferComplete != nil {
					c.callbacks.OnTransferComplete(c.callbacks.Context, ep, false, c.rxBuf[ep][:n])
				}
				if ep == 0 && c.load(outEP(0, oCTL))&epctlEPENA == 0 {
					c.armEP0Setup()
				}
			}
		}
	}

	if gint&gintIEPINT != 0 {
		bits := c.load(rDAINT) & c.load(rDAINTMSK) & 0xFFFF
		empMsk := c.load(rDIEPEMPMS)
		for ep := uint8(0); ep < MaxEndpoints; ep++ {
			if bits&(1<<ep) == 0 {
				continue
			}
			iepint := c.load(inEP(ep, oINT))
			c.store(inEP(ep, oINT), iepint&^epintTXFE)

			if iepint&epintTXFE != 0 && empMsk&(1<<ep) != 0 {
				c.writeTxFIFO(ep)
			}
			if iepint&epintXFRC != 0 {
				c.clear(rDIEPEMPMS, 1<<ep)
				switch {
				case c.xferEnd[ep] < c.txLen[ep]:
					c.startIn(ep) // next EP0 packet
				case c.needZLP[ep]:
					c.needZLP[ep] = false
					c.SendZLP(ep)
				case c.callbacks.OnTransferComplete != nil:
					c.callbacks.OnTransferComplete(c.callbacks.Context, ep, true, nil)
				}
			}
		}
	}

	if gint&gintSOF != 0 {
		c.store(rGINTSTS, gintSOF)
		if c.callbacks.OnSOF != nil {
			c.callbacks.OnSOF(c.callbacks.Context)
		}
	}
	if gint&gintUSBSUSP != 0 {
		c.store(rGINTSTS, gintUSBSUSP)
	}
	if gint&gintWKUINT != 0 {
		c.store(rGINTSTS, gintWKUINT)
	}
}
