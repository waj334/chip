//go:build rp2350

// Package dma drives the RP2350 DMA controller: 16 channels that move 8-,
// 16- or 32-bit words between memory and peripherals, paced by peripheral
// data requests (DREQs).
package dma

import (
	"runtime"
	"sync/atomic"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/dma"
	corehal "pkg.si-go.dev/chip/core/hal"
	coredma "pkg.si-go.dev/chip/core/hal/dma"
)

var _ coredma.Channel = Channel(0)

// Channel is one DMA channel (0..15).
type Channel uint8

// NumChannels is the number of DMA channels.
const NumChannels = 16

// Size is the transfer word size.
type Size uint8

const (
	Size8  Size = 0
	Size16 Size = 1
	Size32 Size = 2
)

// DREQ selects the data request pacing a channel.
type DREQ uint8

// Data request sources (RP2350 datasheet, DMA DREQ table).
const (
	DREQPIO0TX0   DREQ = 0 // PIO0 TX FIFOs 0..3: DREQPIO0TX0 + sm
	DREQPIO0RX0   DREQ = 4
	DREQPIO1TX0   DREQ = 8
	DREQPIO1RX0   DREQ = 12
	DREQPIO2TX0   DREQ = 16
	DREQPIO2RX0   DREQ = 20
	DREQSPI0TX    DREQ = 24
	DREQSPI0RX    DREQ = 25
	DREQSPI1TX    DREQ = 26
	DREQSPI1RX    DREQ = 27
	DREQUART0TX   DREQ = 28
	DREQUART0RX   DREQ = 29
	DREQUART1TX   DREQ = 30
	DREQUART1RX   DREQ = 31
	DREQPWMWrap0  DREQ = 32 // PWM slices 0..11: DREQPWMWrap0 + slice
	DREQI2C0TX    DREQ = 44
	DREQI2C0RX    DREQ = 45
	DREQI2C1TX    DREQ = 46
	DREQI2C1RX    DREQ = 47
	DREQADC       DREQ = 48
	DREQXIPStream DREQ = 49
	DREQHSTX      DREQ = 52
	DREQSHA256    DREQ = 54
	DREQTimer0    DREQ = 0x3b // DMA pacing timers 0..3
	DREQTimer1    DREQ = 0x3c
	DREQTimer2    DREQ = 0x3d
	DREQTimer3    DREQ = 0x3e
	// DREQUnpaced runs the channel as fast as possible (memory to memory).
	DREQUnpaced DREQ = 0x3f
)

// Config describes a channel's transfers.
type Config struct {
	Size         Size
	IncrRead     bool
	IncrWrite    bool
	DREQ         DREQ
	HighPriority bool
	// ByteSwap reverses the bytes within each 16- or 32-bit word.
	ByteSwap bool
	// RingBits wraps the read (or, with RingWrite, write) address on a
	// 1<<RingBits byte boundary; 0 disables wrapping.
	RingBits  uint8
	RingWrite bool
	// ChainTo starts another channel when this one completes. Set
	// ChainEnabled to use it.
	ChainTo      Channel
	ChainEnabled bool
}

// Handler is called from DMA_IRQ_0 when a channel's transfer completes.
type Handler func(Channel)

const (
	chStride      = 0x40
	offReadAddr   = 0x00
	offWriteAddr  = 0x04
	offTransCount = 0x08
	offCtrlTrig   = 0x0c
	offAl1Ctrl    = 0x10
	offINTE0      = 0x404
	offINTS0      = 0x40c
	offMultiTrig  = 0x450
	offChanAbort  = 0x464

	ctrlEN         = 1 << 0
	ctrlHighPrio   = 1 << 1
	ctrlSizeShift  = 2
	ctrlIncrRead   = 1 << 4
	ctrlIncrWrite  = 1 << 6
	ctrlRingShift  = 8
	ctrlRingSel    = 1 << 12
	ctrlChainShift = 13
	ctrlTreqShift  = 17
	ctrlBswap      = 1 << 24
	ctrlBusy       = 1 << 26
	ctrlErrors     = 7 << 29
)

var (
	claimed  uint32
	inited   uint32
	ctrls    [NumChannels]uint32
	handlers [NumChannels]Handler
	irqLock  rp2350.IRQLock
)

func reg(off uintptr) *uint32 {
	return (*uint32)(unsafe.Add(unsafe.Pointer(dma.Dma), off))
}

func (c Channel) reg(off uintptr) *uint32 {
	return reg(uintptr(c)*chStride + off)
}

func ensureInit() {
	if atomic.CompareAndSwapUint32(&inited, 0, 1) {
		rp2350.UnresetPeripheral(rp2350.ResetBitDMA)
	}
}

// Claim reserves a free channel.
func Claim() (Channel, bool) {
	ensureInit()
	for {
		old := atomic.LoadUint32(&claimed)
		for c := Channel(0); c < NumChannels; c++ {
			if old&(1<<c) != 0 {
				continue
			}
			if atomic.CompareAndSwapUint32(&claimed, old, old|1<<c) {
				return c, true
			}
			break // lost a race: reload the bitmap
		}
		if atomic.LoadUint32(&claimed) == old {
			return 0, false
		}
	}
}

// Release aborts any transfer on c and returns it to the free pool.
func (c Channel) Release() {
	if c >= NumChannels {
		return
	}
	c.Abort()
	c.SetHandler(nil)
	for {
		old := atomic.LoadUint32(&claimed)
		if atomic.CompareAndSwapUint32(&claimed, old, old&^(1<<c)) {
			return
		}
	}
}

// Configure sets c's transfer parameters without starting it.
func (c Channel) Configure(cfg Config) error {
	if c >= NumChannels || cfg.Size > Size32 || cfg.DREQ > DREQUnpaced || cfg.RingBits > 15 ||
		cfg.ChainTo >= NumChannels {
		return corehal.ErrInvalidParameter
	}
	ensureInit()
	chain := c // chaining to itself disables chaining
	if cfg.ChainEnabled {
		chain = cfg.ChainTo
	}
	ctrl := uint32(ctrlEN) | uint32(cfg.Size)<<ctrlSizeShift | uint32(cfg.RingBits)<<ctrlRingShift |
		uint32(chain)<<ctrlChainShift | uint32(cfg.DREQ)<<ctrlTreqShift
	if cfg.HighPriority {
		ctrl |= ctrlHighPrio
	}
	if cfg.IncrRead {
		ctrl |= ctrlIncrRead
	}
	if cfg.IncrWrite {
		ctrl |= ctrlIncrWrite
	}
	if cfg.RingWrite {
		ctrl |= ctrlRingSel
	}
	if cfg.ByteSwap {
		ctrl |= ctrlBswap
	}
	ctrls[c] = ctrl
	volatile.StoreUint32(c.reg(offAl1Ctrl), ctrl) // non-triggering alias
	return nil
}

// Start transfers count words from src to dst using the last Configure.
// For peripheral FIFOs pass the register address with the matching Incr flag
// off. The caller must keep both buffers alive until Busy reports false.
func (c Channel) Start(dst, src unsafe.Pointer, count uint32) {
	if c >= NumChannels {
		return
	}
	volatile.StoreUint32(c.reg(offReadAddr), uint32(uintptr(src)))
	volatile.StoreUint32(c.reg(offWriteAddr), uint32(uintptr(dst)))
	volatile.StoreUint32(c.reg(offTransCount), count&0x0FFFFFFF)
	rp2350.DMB()
	volatile.StoreUint32(c.reg(offCtrlTrig), ctrls[c]) // triggers
}

// Busy reports whether c is still transferring.
func (c Channel) Busy() bool {
	return volatile.LoadUint32(c.reg(offCtrlTrig))&ctrlBusy != 0
}

// Remaining returns the words c has left to transfer.
func (c Channel) Remaining() uint32 {
	return volatile.LoadUint32(c.reg(offTransCount)) & 0x0FFFFFFF
}

// Err reports a bus error on c's last transfer.
func (c Channel) Err() bool {
	return volatile.LoadUint32(c.reg(offCtrlTrig))&ctrlErrors != 0
}

// Wait yields until c's transfer completes.
func (c Channel) Wait() {
	for c.Busy() {
		runtime.Gosched()
	}
	rp2350.DMB()
}

// Abort stops c and waits for in-flight writes to finish.
func (c Channel) Abort() {
	if c >= NumChannels {
		return
	}
	// Keep a completing abort from raising a spurious interrupt.
	irqState := irqLock.Lock()
	inte := reg(offINTE0)
	en := volatile.LoadUint32(inte)
	volatile.StoreUint32(inte, en&^(1<<c))
	volatile.StoreUint32(reg(offChanAbort), 1<<c)
	for volatile.LoadUint32(reg(offChanAbort))&(1<<c) != 0 {
	}
	volatile.StoreUint32(reg(offINTS0), 1<<c)
	volatile.StoreUint32(inte, en)
	irqLock.Unlock(irqState)
}

// SetHandler installs fn to run from DMA_IRQ_0 each time c completes a
// transfer, enabling that interrupt on the calling core. nil disables it.
func (c Channel) SetHandler(fn Handler) {
	if c >= NumChannels {
		return
	}
	state := irqLock.Lock()
	handlers[c] = fn
	inte := reg(offINTE0)
	if fn != nil {
		volatile.StoreUint32(reg(offINTS0), 1<<c)
		volatile.StoreUint32(inte, volatile.LoadUint32(inte)|1<<c)
		rp2350.IrqDmaIrq0.SetPriority(0x80)
		rp2350.IrqDmaIrq0.Enable()
	} else {
		volatile.StoreUint32(inte, volatile.LoadUint32(inte)&^(1<<c))
	}
	irqLock.Unlock(state)
}

// Copy copies len(src) bytes into dst (up to len(dst)) on a claimed channel
// and waits for completion.
func Copy(c Channel, dst, src []byte) error {
	n := len(src)
	if len(dst) < n {
		n = len(dst)
	}
	if n == 0 {
		return nil
	}
	if err := c.Configure(Config{Size: Size8, IncrRead: true, IncrWrite: true, DREQ: DREQUnpaced}); err != nil {
		return err
	}
	c.Start(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), uint32(n))
	c.Wait()
	if c.Err() {
		return corehal.ErrInvalidBuffer
	}
	return nil
}

//sigo:interrupt dmaIrq0Handler DmaIrq0Handler
func dmaIrq0Handler() {
	ints := reg(offINTS0)
	pending := volatile.LoadUint32(ints)
	volatile.StoreUint32(ints, pending)
	for c := Channel(0); c < NumChannels; c++ {
		if pending&(1<<c) == 0 {
			continue
		}
		if fn := handlers[c]; fn != nil {
			fn(c)
		}
	}
}
