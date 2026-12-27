//go:build stm32h7

// Package dma drives the STM32H7 DMA1 and DMA2 controllers (16 streams total)
// and DMAMUX1 request multiplexer.
//
// Each Stream implements core/hal/dma.Channel. NoStream (0) is the zero-value
// sentinel so omitted TxDMA/RxDMA fields in peripheral configs default safely
// to CPU mode.
//
// Cache coherency on Cortex-M7 is the caller's responsibility: DMA1/DMA2 are
// D2-domain AHB masters that do not snoop the L1 D-cache and cannot reach
// Cortex-M7 ITCM or DTCM (use CanAccess to check buffer reachability).
package dma

import (
	"runtime"
	"sync/atomic"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal"
	regdma "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/dma"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/dmamux"
	corehal "pkg.si-go.dev/chip/core/hal"
	coredma "pkg.si-go.dev/chip/core/hal/dma"
)

var _ coredma.Channel = DMA1Stream0

// Stream identifies one DMA1 or DMA2 stream (1..16). The zero value NoStream
// indicates no DMA stream is assigned.
type Stream uint8

const (
	NoStream Stream = 0

	DMA1Stream0 Stream = 1
	DMA1Stream1 Stream = 2
	DMA1Stream2 Stream = 3
	DMA1Stream3 Stream = 4
	DMA1Stream4 Stream = 5
	DMA1Stream5 Stream = 6
	DMA1Stream6 Stream = 7
	DMA1Stream7 Stream = 8

	DMA2Stream0 Stream = 9
	DMA2Stream1 Stream = 10
	DMA2Stream2 Stream = 11
	DMA2Stream3 Stream = 12
	DMA2Stream4 Stream = 13
	DMA2Stream5 Stream = 14
	DMA2Stream6 Stream = 15
	DMA2Stream7 Stream = 16

	// NumStreams is the total number of DMA1 + DMA2 streams.
	NumStreams = 16

	// DMA1Mask and DMA2Mask select all streams of DMA1 or DMA2 for ReserveMask.
	DMA1Mask uint16 = 0x00FF
	DMA2Mask uint16 = 0xFF00
)

// Size is the transfer element width.
type Size uint8

const (
	Size8  Size = 0
	Size16 Size = 1
	Size32 Size = 2
)

// Direction selects the transfer direction.
type Direction uint8

const (
	PeripheralToMemory Direction = 0
	MemoryToPeripheral Direction = 1
	MemoryToMemory     Direction = 2
)

// Priority sets the hardware arbitration priority of a stream.
type Priority uint8

const (
	PriorityLow      Priority = 0
	PriorityMedium   Priority = 1
	PriorityHigh     Priority = 2
	PriorityVeryHigh Priority = 3
)

// Flags is the normalized 6-bit per-stream status/interrupt mask (matching
// LISR/HISR stream-0 bit positions).
type Flags uint8

const (
	FlagFIFOError        Flags = 1 << 0
	FlagDirectModeError  Flags = 1 << 2
	FlagTransferError    Flags = 1 << 3
	FlagHalfTransfer     Flags = 1 << 4
	FlagTransferComplete Flags = 1 << 5

	FlagErrors Flags = FlagFIFOError | FlagDirectModeError | FlagTransferError
	flagAll    Flags = FlagFIFOError | FlagDirectModeError | FlagTransferError | FlagHalfTransfer | FlagTransferComplete
)

// Request is a DMAMUX1 input request line ID (RM0399 Table 118).
type Request uint8

const (
	RequestNone Request = 0

	RequestADC1     Request = 9
	RequestADC2     Request = 10
	RequestI2C1Rx   Request = 33
	RequestI2C1Tx   Request = 34
	RequestI2C2Rx   Request = 35
	RequestI2C2Tx   Request = 36
	RequestSPI1Rx   Request = 37
	RequestSPI1Tx   Request = 38
	RequestSPI2Rx   Request = 39
	RequestSPI2Tx   Request = 40
	RequestUSART1Rx Request = 41
	RequestUSART1Tx Request = 42
	RequestUSART2Rx Request = 43
	RequestUSART2Tx Request = 44
	RequestUSART3Rx Request = 45
	RequestUSART3Tx Request = 46
	RequestSPI3Rx   Request = 61
	RequestSPI3Tx   Request = 62
	RequestUART4Rx  Request = 63
	RequestUART4Tx  Request = 64
	RequestUART5Rx  Request = 65
	RequestUART5Tx  Request = 66
	RequestDAC1Ch1  Request = 67
	RequestDAC1Ch2  Request = 68
	RequestI2C3Rx   Request = 73
	RequestI2C3Tx   Request = 74
	RequestUART7Rx  Request = 79
	RequestUART7Tx  Request = 80
	RequestUART8Rx  Request = 81
	RequestUART8Tx  Request = 82
	RequestSPI4Rx   Request = 83
	RequestSPI4Tx   Request = 84
	RequestSPI5Rx   Request = 85
	RequestSPI5Tx   Request = 86
	RequestSAI1A    Request = 87
	RequestSAI1B    Request = 88
	RequestSAI2A    Request = 89
	RequestSAI2B    Request = 90
	RequestSAI3A    Request = 113
	RequestSAI3B    Request = 114
	RequestUSART6Rx Request = 71
	RequestUSART6Tx Request = 72
)

// Config describes a DMA stream's transfer parameters.
type Config struct {
	Size        Size
	Direction   Direction
	IncrRead    bool
	IncrWrite   bool
	Request     Request
	Circular    bool
	Priority    Priority
	Interrupts  Flags
	IRQPriority uint8
}

// Handler is invoked from the stream's ISR after active flags have been cleared.
type Handler func(s Stream, flags Flags)

// SxCR bit positions (RM0399 §15.5.5).
const (
	crEN         uint32 = 1 << 0
	crDMEIE      uint32 = 1 << 1
	crTEIE       uint32 = 1 << 2
	crHTIE       uint32 = 1 << 3
	crTCIE       uint32 = 1 << 4
	crDirShift          = 6
	crCIRC       uint32 = 1 << 8
	crPINC       uint32 = 1 << 9
	crMINC       uint32 = 1 << 10
	crPSizeShift        = 11
	crMSizeShift        = 13
	crPrioShift         = 16

	fcrFEIE uint32 = 1 << 7

	ahb1DMA1EN uint32 = 1 << 0
	ahb1DMA2EN uint32 = 1 << 1

	streamBaseOff uintptr = 0x10
	streamStride  uintptr = 0x18
	offCR         uintptr = 0x00
	offNDTR       uintptr = 0x04
	offPAR        uintptr = 0x08
	offM0AR       uintptr = 0x0C
	offFCR        uintptr = 0x14

	// Cortex-M7 private TCM ranges unreachable by D2-domain DMA1/DMA2 (RM0399 §2.1.7).
	itcmStart uintptr = 0x0000_0000
	itcmEnd   uintptr = 0x0001_0000
	dtcmStart uintptr = 0x2000_0000
	dtcmEnd   uintptr = 0x2002_0000
)

var (
	claimed    uint32
	reserved   uint32
	streamCR   [NumStreams]uint32
	streamFCR  [NumStreams]uint32
	streamDir  [NumStreams]Direction
	streamIRQ  [NumStreams]uint8
	streamErr  [NumStreams]uint32
	handlers   [NumStreams]Handler
	flagShifts = [4]uint{0, 6, 16, 22}
	streamIRQs = [NumStreams]cortexm.Interrupt{
		stm32h7.IrqDmaStr0,
		stm32h7.IrqDmaStr1,
		stm32h7.IrqDmaStr2,
		stm32h7.IrqDmaStr3,
		stm32h7.IrqDmaStr4,
		stm32h7.IrqDmaStr5,
		stm32h7.IrqDmaStr6,
		stm32h7.IrqDma1Str7,
		stm32h7.IrqDma2Str0,
		stm32h7.IrqDma2Str1,
		stm32h7.IrqDma2Str2,
		stm32h7.IrqDma2Str3,
		stm32h7.IrqDma2Str4,
		stm32h7.IrqDma2Str5,
		stm32h7.IrqDma2Str6,
		stm32h7.IrqDma2Str7,
	}
)

func (s Stream) valid() bool { return s >= DMA1Stream0 && s <= DMA2Stream7 }
func (s Stream) idx() uint8  { return uint8(s - 1) }

func (s Stream) controller() (base uintptr, local uint8) {
	i := s.idx()
	if i < 8 {
		return uintptr(unsafe.Pointer(regdma.Dma1)), i
	}
	return uintptr(unsafe.Pointer(regdma.Dma2)), i - 8
}

func (s Stream) reg(off uintptr) *uint32 {
	base, local := s.controller()
	return (*uint32)(unsafe.Pointer(base + streamBaseOff + uintptr(local)*streamStride + off))
}

func (s Stream) enableClock() {
	if s.idx() < 8 {
		hal.EnableAHB1Clock(ahb1DMA1EN)
	} else {
		hal.EnableAHB1Clock(ahb1DMA2EN)
	}
}

// CanAccess reports whether [addr, addr+size) lies in memory reachable by
// DMA1/DMA2 (rejects nil, zero-length, and Cortex-M7 ITCM/DTCM addresses).
func CanAccess(addr unsafe.Pointer, size uintptr) bool {
	if addr == nil || size == 0 {
		return false
	}
	start := uintptr(addr)
	end := start + size
	if end < start {
		return false
	}
	if start < itcmEnd {
		return false
	}
	if start < dtcmEnd && end > dtcmStart {
		return false
	}
	return true
}

// ReserveMask excludes streams in mask (bit 0 = DMA1Stream0 .. bit 15 =
// DMA2Stream7) from Claim and ClaimStream on this core. Dual-core applications
// use this at startup to partition DMA1 and DMA2 between CM7 and CM4.
func ReserveMask(mask uint16) {
	m := uint32(mask)
	for {
		old := atomic.LoadUint32(&reserved)
		if atomic.CompareAndSwapUint32(&reserved, old, old|m) {
			return
		}
	}
}

// Claim reserves any free, unreserved stream on this core.
func Claim() (Stream, bool) {
	for i := uint8(0); i < NumStreams; i++ {
		s := Stream(i + 1)
		if ClaimStream(s) {
			return s, true
		}
	}
	return NoStream, false
}

// ClaimStream reserves a specific stream on this core, returning false if it
// is invalid, reserved, or already claimed.
func ClaimStream(s Stream) bool {
	if !s.valid() {
		return false
	}
	bit := uint32(1) << s.idx()
	for {
		if atomic.LoadUint32(&reserved)&bit != 0 {
			return false
		}
		old := atomic.LoadUint32(&claimed)
		if old&bit != 0 {
			return false
		}
		if atomic.CompareAndSwapUint32(&claimed, old, old|bit) {
			return true
		}
	}
}

// Release aborts any active transfer on s, clears its handler, and returns it
// to the free pool.
func (s Stream) Release() {
	if !s.valid() {
		return
	}
	s.Abort()
	s.SetHandler(nil)
	bit := uint32(1) << s.idx()
	for {
		old := atomic.LoadUint32(&claimed)
		if atomic.CompareAndSwapUint32(&claimed, old, old&^bit) {
			return
		}
	}
}

func (s Stream) markClaimed() {
	bit := uint32(1) << s.idx()
	for {
		old := atomic.LoadUint32(&claimed)
		if old&bit != 0 || atomic.CompareAndSwapUint32(&claimed, old, old|bit) {
			return
		}
	}
}

// SetRequest routes a DMAMUX1 request line to s. Safe to call after Configure
// while the stream is stopped (for example, from a peripheral HAL wiring its
// own request ID onto a caller-configured stream).
func (s Stream) SetRequest(req Request) {
	if !s.valid() {
		return
	}
	s.enableClock()
	muxReg := (*uint32)(unsafe.Add(unsafe.Pointer(dmamux.Dmamux1), uintptr(s.idx())*4))
	volatile.StoreUint32(muxReg, uint32(req))
}

// Configure sets s's transfer parameters without starting it. It also marks s
// claimed so subsequent Claim calls will not reuse it.
func (s Stream) Configure(cfg Config) error {
	if !s.valid() || cfg.Size > Size32 || cfg.Direction > MemoryToMemory || cfg.Priority > PriorityVeryHigh {
		return corehal.ErrInvalidParameter
	}
	s.markClaimed()
	s.enableClock()
	s.Abort()

	i := s.idx()
	if cfg.Request != RequestNone {
		s.SetRequest(cfg.Request)
	}

	var cr uint32
	cr |= uint32(cfg.Direction) << crDirShift
	cr |= uint32(cfg.Size) << crPSizeShift
	cr |= uint32(cfg.Size) << crMSizeShift
	cr |= uint32(cfg.Priority) << crPrioShift
	if cfg.Circular {
		cr |= crCIRC
	}
	switch cfg.Direction {
	case MemoryToPeripheral:
		if cfg.IncrRead {
			cr |= crMINC
		}
		if cfg.IncrWrite {
			cr |= crPINC
		}
	default: // PeripheralToMemory or MemoryToMemory (PAR = src, M0AR = dst)
		if cfg.IncrRead {
			cr |= crPINC
		}
		if cfg.IncrWrite {
			cr |= crMINC
		}
	}
	if cfg.Interrupts&FlagDirectModeError != 0 {
		cr |= crDMEIE
	}
	if cfg.Interrupts&FlagTransferError != 0 {
		cr |= crTEIE
	}
	if cfg.Interrupts&FlagHalfTransfer != 0 {
		cr |= crHTIE
	}
	if cfg.Interrupts&FlagTransferComplete != 0 {
		cr |= crTCIE
	}

	var fcr uint32
	if cfg.Interrupts&FlagFIFOError != 0 {
		fcr |= fcrFEIE
	}

	streamCR[i] = cr
	streamFCR[i] = fcr
	streamDir[i] = cfg.Direction
	streamIRQ[i] = cfg.IRQPriority
	atomic.StoreUint32(&streamErr[i], 0)

	volatile.StoreUint32(s.reg(offFCR), fcr)
	volatile.StoreUint32(s.reg(offCR), cr)
	return nil
}

// Start begins transferring count elements (1..65535) from src to dst using
// the last Configure.
func (s Stream) Start(dst, src unsafe.Pointer, count uint32) {
	if !s.valid() || count == 0 || count > 0xFFFF {
		return
	}
	i := s.idx()
	s.ClearFlags(flagAll)
	atomic.StoreUint32(&streamErr[i], 0)

	volatile.StoreUint32(s.reg(offNDTR), count)
	if streamDir[i] == MemoryToPeripheral {
		volatile.StoreUint32(s.reg(offPAR), uint32(uintptr(dst)))
		volatile.StoreUint32(s.reg(offM0AR), uint32(uintptr(src)))
	} else {
		volatile.StoreUint32(s.reg(offPAR), uint32(uintptr(src)))
		volatile.StoreUint32(s.reg(offM0AR), uint32(uintptr(dst)))
	}

	cr := streamCR[i]
	fcr := streamFCR[i]
	if (cr&(crDMEIE|crTEIE|crHTIE|crTCIE)) != 0 || (fcr&fcrFEIE) != 0 {
		irq := streamIRQs[i]
		prio := streamIRQ[i]
		if prio == 0 {
			prio = 0x80
		}
		irq.SetPriority(prio)
		irq.Enable()
	}

	cortexm.DSB()
	volatile.StoreUint32(s.reg(offCR), cr|crEN)
}

// Busy reports whether s is still transferring.
func (s Stream) Busy() bool {
	if !s.valid() {
		return false
	}
	return volatile.LoadUint32(s.reg(offCR))&crEN != 0
}

// Remaining returns the number of elements left to transfer (SxNDTR).
func (s Stream) Remaining() uint32 {
	if !s.valid() {
		return 0
	}
	return volatile.LoadUint32(s.reg(offNDTR)) & 0xFFFF
}

// Err reports whether a FIFO, direct-mode, or transfer error occurred on s.
func (s Stream) Err() bool {
	if !s.valid() {
		return false
	}
	return atomic.LoadUint32(&streamErr[s.idx()]) != 0 || s.Status()&FlagErrors != 0
}

// Wait yields until s completes.
func (s Stream) Wait() {
	for s.Busy() {
		runtime.Gosched()
	}
	cortexm.DMB()
}

// Abort stops s, waits for hardware disable, and clears pending stream flags
// without raising a spurious interrupt.
func (s Stream) Abort() {
	if !s.valid() {
		return
	}
	i := s.idx()
	irq := streamIRQs[i]
	irq.Disable()
	volatile.StoreUint32(s.reg(offCR), 0)
	for volatile.LoadUint32(s.reg(offCR))&crEN != 0 {
	}
	s.ClearFlags(flagAll)
}

// Status returns the active hardware flags for s, normalized to bits 0..5.
func (s Stream) Status() Flags {
	if !s.valid() {
		return 0
	}
	base, local := s.controller()
	off := uintptr(0x00) // LISR
	if local >= 4 {
		off = 0x04 // HISR
	}
	shift := flagShifts[local&3]
	v := volatile.LoadUint32((*uint32)(unsafe.Pointer(base + off)))
	return Flags((v >> shift) & uint32(flagAll))
}

// ClearFlags clears the selected hardware flags for s using an atomic
// write-1-to-clear store to LIFCR/HIFCR (safe across cores sharing a DMA
// controller on disjoint streams).
func (s Stream) ClearFlags(flags Flags) {
	if !s.valid() {
		return
	}
	mask := uint32(flags & flagAll)
	if mask == 0 {
		return
	}
	base, local := s.controller()
	off := uintptr(0x08) // LIFCR
	if local >= 4 {
		off = 0x0C // HIFCR
	}
	shift := flagShifts[local&3]
	volatile.StoreUint32((*uint32)(unsafe.Pointer(base+off)), mask<<shift)
}

// SetHandler installs fn to run from s's stream interrupt. Passing nil
// disables the stream's NVIC interrupt and clears the callback. If no
// interrupt flags were selected in Configure, non-nil fn enables
// FlagTransferComplete by default.
func (s Stream) SetHandler(fn Handler) {
	if !s.valid() {
		return
	}
	i := s.idx()
	state := cortexm.DisableInterrupts()
	handlers[i] = fn
	if fn == nil {
		streamIRQs[i].Disable()
	} else if (streamCR[i]&(crDMEIE|crTEIE|crHTIE|crTCIE)) == 0 && (streamFCR[i]&fcrFEIE) == 0 {
		streamCR[i] |= crTCIE
	}
	cortexm.EnableInterrupts(state)
}

// Copy copies len(src) bytes into dst (up to len(dst)) on s and waits for
// completion. Both slices must reside in DMA-reachable memory (CanAccess).
func Copy(s Stream, dst, src []byte) error {
	n := len(src)
	if len(dst) < n {
		n = len(dst)
	}
	if n == 0 {
		return nil
	}
	if n > 0xFFFF ||
		!CanAccess(unsafe.Pointer(&dst[0]), uintptr(n)) ||
		!CanAccess(unsafe.Pointer(&src[0]), uintptr(n)) {
		return corehal.ErrInvalidBuffer
	}
	if err := s.Configure(Config{
		Size:      Size8,
		Direction: MemoryToMemory,
		IncrRead:  true,
		IncrWrite: true,
	}); err != nil {
		return err
	}
	var dc cortexm.DCache
	dc.Clean(unsafe.Pointer(&src[0]), uintptr(n))
	s.Start(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), uint32(n))
	s.Wait()
	dc.Invalidate(unsafe.Pointer(&dst[0]), uintptr(n))
	if s.Err() {
		return corehal.ErrInvalidBuffer
	}
	return nil
}

func handleStreamIRQ(s Stream) {
	flags := s.Status()
	s.ClearFlags(flags)
	i := s.idx()
	if flags&FlagErrors != 0 {
		atomic.StoreUint32(&streamErr[i], uint32(flags&FlagErrors))
	}
	if fn := handlers[i]; fn != nil {
		fn(s, flags)
	}
}

//sigo:interrupt dmaStr0Handler DmaStr0Handler
func dmaStr0Handler() { handleStreamIRQ(DMA1Stream0) }

//sigo:interrupt dmaStr1Handler DmaStr1Handler
func dmaStr1Handler() { handleStreamIRQ(DMA1Stream1) }

//sigo:interrupt dmaStr2Handler DmaStr2Handler
func dmaStr2Handler() { handleStreamIRQ(DMA1Stream2) }

//sigo:interrupt dmaStr3Handler DmaStr3Handler
func dmaStr3Handler() { handleStreamIRQ(DMA1Stream3) }

//sigo:interrupt dmaStr4Handler DmaStr4Handler
func dmaStr4Handler() { handleStreamIRQ(DMA1Stream4) }

//sigo:interrupt dmaStr5Handler DmaStr5Handler
func dmaStr5Handler() { handleStreamIRQ(DMA1Stream5) }

//sigo:interrupt dmaStr6Handler DmaStr6Handler
func dmaStr6Handler() { handleStreamIRQ(DMA1Stream6) }

//sigo:interrupt dma1Str7Handler Dma1Str7Handler
func dma1Str7Handler() { handleStreamIRQ(DMA1Stream7) }

//sigo:interrupt dma2Str0Handler Dma2Str0Handler
func dma2Str0Handler() { handleStreamIRQ(DMA2Stream0) }

//sigo:interrupt dma2Str1Handler Dma2Str1Handler
func dma2Str1Handler() { handleStreamIRQ(DMA2Stream1) }

//sigo:interrupt dma2Str2Handler Dma2Str2Handler
func dma2Str2Handler() { handleStreamIRQ(DMA2Stream2) }

//sigo:interrupt dma2Str3Handler Dma2Str3Handler
func dma2Str3Handler() { handleStreamIRQ(DMA2Stream3) }

//sigo:interrupt dma2Str4Handler Dma2Str4Handler
func dma2Str4Handler() { handleStreamIRQ(DMA2Stream4) }

//sigo:interrupt dma2Str5Handler Dma2Str5Handler
func dma2Str5Handler() { handleStreamIRQ(DMA2Stream5) }

//sigo:interrupt dma2Str6Handler Dma2Str6Handler
func dma2Str6Handler() { handleStreamIRQ(DMA2Stream6) }

//sigo:interrupt dma2Str7Handler Dma2Str7Handler
func dma2Str7Handler() { handleStreamIRQ(DMA2Stream7) }
