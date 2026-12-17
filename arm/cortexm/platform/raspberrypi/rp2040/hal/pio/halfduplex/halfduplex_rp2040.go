//go:build rp2040

// Package halfduplex runs a half-duplex (3-wire) SPI bus on an RP2040 PIO
// state machine: one GPIO carries data in both directions, beside a clock
// and an active-low chip select. Each transaction writes a 32-bit header
// word and, for a write, a body; for a read, the bus releases the data line
// after the header and clocks the body in.
//
// This is the link to the CYW43439 radio of the Raspberry Pi Pico W, the
// Pico 2 W and boards built on the Raspberry Pi Radio Module 2 (RM2); Bus
// satisfies the gSPI host interface of pkg.si-go.dev/drivers/cypress/cyw4343w/wifi.
//
// Bits go out and come in most significant first, as 32-bit words. Bodies
// are packed into words little-endian: byte 0 of a body is the low byte of
// its first word.
package halfduplex

import (
	"encoding/binary"
	"runtime"
	"time"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/dma"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pio"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// DefaultClockDivider runs the state machine at clk_sys/3: two state
// machine cycles per bit give a 20.8 MHz (clk_sys 125 MHz) bus clock.
const DefaultClockDivider = 3 << 8

// Config describes the wiring and speed of the bus.
type Config struct {
	// PIO is the block whose state machine runs the bus.
	PIO pio.PIO

	// Data is the shared data line, CS the chip select and Clock the clock.
	Data, CS, Clock pin.Pin

	// ClockDivider is clk_sys / state machine clock in 16.8 fixed point.
	// The bus clock is half the state machine clock. Zero selects
	// DefaultClockDivider. A CYW43439 on an RP2350 at clk_sys 150 MHz runs
	// at 3 (25 MHz); its register reads still pass at 2.5 and fail at 2,
	// where the chip's output delay exceeds the clock's high phase.
	ClockDivider uint32

	// DMA moves transaction data between memory and the state machine's
	// FIFOs with two DMA channels instead of the CPU. New falls back to the
	// CPU if two channels cannot be claimed. Bodies of at least four words
	// in 32-bit aligned buffers go by DMA; short or unaligned ones still use
	// the CPU.
	DMA bool
}

// Bus is a half-duplex SPI bus on one PIO state machine.
type Bus struct {
	sm      pio.StateMachine
	cfg     pio.Config
	offset  uint8
	irqMask uint8
	data    pin.Pin
	cs      pin.Pin
	// attached reports whether the data line is routed to the PIO; New and
	// HoldDataLow leave it on SIO, driven low, until the next transaction.
	attached bool

	dma    bool
	txDMA  dma.Channel
	rxDMA  dma.Channel
	txDREQ dma.DREQ
	rxDREQ dma.DREQ
}

// dmaMinWords is the shortest body moved by DMA: below it, programming the
// channel costs more than the CPU copy.
const dmaMinWords = 4

// Instruction encodings for the program below (side-set 1 pin, no delay).
const (
	sideClk = 1 << 12

	opOutPins1    = 0x6001 // out pins, 1
	opInPins1     = 0x4001 // in pins, 1
	opSetPindirs0 = 0xE080 // set pindirs, 0
	opSetPindirs1 = 0xE081 // set pindirs, 1
	opOutX32      = 0x6020 // out x, 32
	opOutY32      = 0x6040 // out y, 32
	opIrqSet      = 0xC000 // irq set <index>
	opSetX31      = 0xE03F // set x, 31
	opPushBlock   = 0x8020 // push block
	opJmp         = 0x0000
	condXDec      = 2 << 5
	condYZero     = 3 << 5
	condYDec      = 4 << 5

	progWord = 5
	progBit  = 6
	progDone = 10
	progLen  = 11
)

// program clocks out X+1 bits from the TX FIFO, releases the data line,
// clocks in Y 32-bit words to the RX FIFO when Y is not zero, then raises IRQ
// flag <index> and stalls on the empty TX FIFO.
//
// The host changes data while the clock is low and the device samples it on
// the rising edge. A device that changes its output shortly after a rising
// edge (a CYW43439 in high-speed mode, its timing out of reset, takes some
// 15-20 ns) is read by sampling each input bit just before the next rising
// edge, with the data pin's input synchronizer bypassed (see New).
//
// Words are pushed explicitly, with the clock low, rather than by autopush:
// an autopush stalls the IN instruction on a full RX FIFO with the clock
// high, and the device moves its output on to the next bit before the
// delayed sample is taken. Autopull stalls are safe: they hold the clock low.
//
//	 0 lp1:  out pins, 1      side 0
//	 1       jmp x-- lp1      side 1   ; device samples the bit
//	 2       set pindirs, 0   side 0   ; release the data line
//	 3       jmp !y done      side 0
//	 4       jmp y-- wrd      side 0   ; always taken: Y counts words
//	 5 wrd:  set x, 31        side 0
//	 6 bit:  in pins, 1       side 1   ; sample, device drives the next bit
//	 7       jmp x-- bit      side 0
//	 8       push block       side 0
//	 9       jmp y-- wrd      side 0
//	10 done: irq set <index>  side 0
func program(irqIndex uint8) [progLen]uint16 {
	return [progLen]uint16{
		opOutPins1,
		opJmp | sideClk | condXDec | 0,
		opSetPindirs0,
		opJmp | condYZero | progDone,
		opJmp | condYDec | progWord,
		opSetX31,
		opInPins1 | sideClk,
		opJmp | condXDec | progBit,
		opPushBlock,
		opJmp | condYDec | progWord,
		opIrqSet | uint16(irqIndex),
	}
}

// transferTimeout bounds one transaction.
const transferTimeout = 100 * time.Millisecond

// New claims a state machine on cfg.PIO, loads the bus program and sets up
// the pins. The data line is driven low until the first transaction (see
// HoldDataLow).
func New(cfg Config) (*Bus, error) {
	if cfg.ClockDivider == 0 {
		cfg.ClockDivider = DefaultClockDivider
	}
	sm, ok := cfg.PIO.ClaimStateMachine()
	if !ok {
		return nil, corehal.ErrBusy
	}
	prog := program(sm.Index())
	offset, err := cfg.PIO.AddProgram(prog[:], -1)
	if err != nil {
		sm.Release()
		return nil, err
	}

	b := &Bus{
		sm:      sm,
		offset:  offset,
		irqMask: 1 << sm.Index(),
		data:    cfg.Data,
		cs:      cfg.CS,
	}

	// Chip select idles high; the data line is held low.
	b.cs.SetMode(pin.Output)
	b.cs.High()
	b.HoldDataLow()

	for _, p := range [...]pin.Pin{cfg.Clock, cfg.Data} {
		p.SetDriveStrength(pin.Drive12mA)
		p.SetSpeedMode(pin.HighSpeed)
	}
	cfg.Data.SetPullMode(pin.PullNone)
	cfg.Data.SetSchmitt(true)
	cfg.PIO.SetInputSyncBypass(cfg.Data, true)

	b.cfg = pio.Config{
		ClockDivider:  cfg.ClockDivider,
		WrapTarget:    0,
		Wrap:          progDone,
		OutBase:       uint8(cfg.Data),
		OutCount:      1,
		SetBase:       uint8(cfg.Data),
		SetCount:      1,
		InBase:        uint8(cfg.Data),
		SidesetBase:   uint8(cfg.Clock),
		SidesetCount:  1,
		OutShift:      pio.ShiftLeft,
		AutoPull:      true,
		PullThreshold: 32,
		InShift:       pio.ShiftLeft,
	}
	if err = sm.Init(offset, b.cfg); err != nil {
		cfg.PIO.RemoveProgram(offset, progLen)
		sm.Release()
		return nil, err
	}

	sm.SetPins(uint8(cfg.Clock), 1, 0)
	sm.SetPinDirs(uint8(cfg.Clock), 1, true)
	cfg.PIO.InitPin(cfg.Clock)

	if cfg.DMA {
		b.claimDMA()
	}
	return b, nil
}

// SetClockDivider changes the state machine clock divider (see
// Config.ClockDivider) between transactions.
func (b *Bus) SetClockDivider(div uint32) error {
	if div == 0 {
		div = DefaultClockDivider
	}
	b.cfg.ClockDivider = div
	return b.sm.Init(b.offset, b.cfg)
}

// claimDMA claims and configures the TX and RX channels, leaving the bus on
// the CPU path if either is unavailable.
func (b *Bus) claimDMA() {
	tx, ok := dma.Claim()
	if !ok {
		return
	}
	rx, ok := dma.Claim()
	if !ok {
		tx.Release()
		return
	}
	b.txDREQ = dma.DREQ(b.sm.TxDREQ())
	b.rxDREQ = dma.DREQ(b.sm.RxDREQ())
	if tx.Configure(dma.Config{Size: dma.Size32, IncrRead: true, DREQ: b.txDREQ}) != nil ||
		rx.Configure(dma.Config{Size: dma.Size32, IncrWrite: true, DREQ: b.rxDREQ}) != nil {
		tx.Release()
		rx.Release()
		return
	}
	b.txDMA, b.rxDMA, b.dma = tx, rx, true
}

// UsesDMA reports whether transfers use DMA.
func (b *Bus) UsesDMA() bool { return b.dma }

// Close stops the bus and releases its state machine, program and DMA
// channels.
func (b *Bus) Close() {
	b.end()
	if b.dma {
		b.txDMA.Abort()
		b.rxDMA.Abort()
		b.txDMA.Release()
		b.rxDMA.Release()
		b.dma = false
	}
	p := b.sm.PIO()
	b.sm.Release()
	p.RemoveProgram(b.offset, progLen)
}

// dmaWords returns how many leading whole words of data go by DMA: none
// unless DMA is enabled, the buffer is word aligned and the body is long
// enough to be worth it.
func (b *Bus) dmaWords(data []byte) int {
	n := len(data) / 4
	if !b.dma || n < dmaMinWords || uintptr(unsafe.Pointer(&data[0]))&3 != 0 {
		return 0
	}
	return n
}

// waitDMA waits for ch to finish, yielding to other goroutines.
func waitDMA(ch dma.Channel) bool {
	deadline := time.Now().Add(transferTimeout)
	for ch.Busy() {
		if time.Now().After(deadline) {
			ch.Abort()
			return false
		}
		runtime.Gosched()
	}
	return !ch.Err()
}

// HoldDataLow drives the data line low from the CPU until the next
// transaction hands it back to the state machine. A CYW43439 samples the
// line as a strap when WL_REG_ON rises and comes up in gSPI mode only if it
// is low: call HoldDataLow before powering the chip up again.
func (b *Bus) HoldDataLow() {
	b.data.SetMode(pin.Output)
	b.data.Low()
	b.attached = false
}

// attach routes the data line to the state machine, as an input.
func (b *Bus) attach() {
	b.sm.SetPins(uint8(b.data), 1, 0)
	b.sm.SetPinDirs(uint8(b.data), 1, false)
	b.sm.PIO().InitPin(b.data)
	b.attached = true
}

// start prepares a transaction of writeBits bits out and readWords words in
// and starts the state machine.
func (b *Bus) start(writeBits, readWords uint32) {
	sm := b.sm
	sm.SetEnabled(false)
	if !b.attached {
		b.attach()
	}
	sm.ClearFIFOs()
	sm.Restart()
	sm.PIO().ClearIRQFlags(b.irqMask)
	sm.Put(writeBits - 1)
	sm.Exec(opOutX32)
	sm.Put(readWords)
	sm.Exec(opOutY32)
	sm.Exec(opSetPindirs1)
	sm.Exec(opJmp | uint16(b.offset))
	b.cs.Low()
	sm.SetEnabled(true)
}

// finish waits for the program to raise its IRQ flag and ends the
// transaction.
func (b *Bus) finish() error {
	deadline := time.Now().Add(transferTimeout)
	for spins := 0; b.sm.PIO().IRQFlags()&b.irqMask == 0; spins++ {
		if spins&0xFF == 0xFF && time.Now().After(deadline) {
			b.end()
			return corehal.ErrTimeout
		}
	}
	b.end()
	return nil
}

func (b *Bus) end() {
	b.sm.SetEnabled(false)
	b.cs.High()
	b.sm.PIO().ClearIRQFlags(b.irqMask)
}

// word loads byte i..i+3 of data as a little-endian word, zero-padded.
func word(data []byte, i int) uint32 {
	if i+4 <= len(data) {
		return binary.LittleEndian.Uint32(data[i:])
	}
	var w [4]byte
	copy(w[:], data[i:])
	return binary.LittleEndian.Uint32(w[:])
}

// putWord spins until the TX FIFO takes v.
func (b *Bus) putWord(v uint32) bool {
	deadline := time.Now().Add(transferTimeout)
	for spins := 0; !b.sm.TryPut(v); spins++ {
		if spins&0xFF == 0xFF && time.Now().After(deadline) {
			return false
		}
	}
	return true
}

// Write sends header, then data.
func (b *Bus) Write(header uint32, data []byte) error {
	words := (len(data) + 3) / 4
	bulk := b.dmaWords(data)
	b.start(uint32(1+words)*32, 0)
	ok := b.putWord(header)
	i := 0
	if ok && bulk > 0 {
		// The DMA queues the body behind the header word.
		b.txDMA.Start(unsafe.Pointer(b.sm.TxFIFO()), unsafe.Pointer(&data[0]), uint32(bulk))
		ok = waitDMA(b.txDMA)
		i = bulk * 4
	}
	for ; ok && i < len(data); i += 4 {
		ok = b.putWord(word(data, i))
	}
	if !ok {
		b.end()
		return corehal.ErrTimeout
	}
	return b.finish()
}

// Read sends header, releases the data line and clocks in len(data) bytes.
func (b *Bus) Read(header uint32, data []byte) error {
	words := (len(data) + 3) / 4
	bulk := b.dmaWords(data)
	b.start(32, uint32(words))
	if bulk > 0 {
		// Armed before the header goes out; paced by the RX FIFO.
		b.rxDMA.Start(unsafe.Pointer(&data[0]), unsafe.Pointer(b.sm.RxFIFO()), uint32(bulk))
	}
	if !b.putWord(header) {
		if bulk > 0 {
			b.rxDMA.Abort()
		}
		b.end()
		return corehal.ErrTimeout
	}
	i := 0
	if bulk > 0 {
		if !waitDMA(b.rxDMA) {
			b.end()
			return corehal.ErrTimeout
		}
		i = bulk * 4
	}
	deadline := time.Now().Add(transferTimeout)
	for ; i < len(data); i += 4 {
		var v uint32
		for spins := 0; ; spins++ {
			var ok bool
			if v, ok = b.sm.TryGet(); ok {
				break
			}
			if spins&0xFF == 0xFF && time.Now().After(deadline) {
				b.end()
				return corehal.ErrTimeout
			}
		}
		if i+4 <= len(data) {
			binary.LittleEndian.PutUint32(data[i:], v)
		} else {
			var w [4]byte
			binary.LittleEndian.PutUint32(w[:], v)
			copy(data[i:], w[:])
		}
	}
	return b.finish()
}
