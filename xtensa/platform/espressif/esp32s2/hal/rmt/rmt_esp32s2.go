//go:build esp32s2

// Package rmt drives the ESP32-S2 remote control peripheral: four channels
// that each either send or capture sequences of timed levels. Each channel
// owns one 64-word block of RMT RAM; each word (Item) holds two (level,
// duration) pairs.
//
// TXn and RXn are the transmit and receive views of the same channel n:
// configure each channel one way only.
//
// Transmit sequences longer than a block are streamed: the block wraps and
// the driver refills each half as the hardware drains it. WS2812-style LED
// strips, IR remotes and other pulse protocols are built on it.
package rmt

import (
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/xtensa/lx"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2/hal/pin"
)

// Item is one RMT RAM word: level0 for duration0 ticks, then level1 for
// duration1 ticks. Durations are 15 bits; a zero duration ends the
// sequence.
type Item uint32

// MaxDuration is the longest duration of one half of an Item, in ticks.
const MaxDuration = 0x7FFF

// NewItem packs two (level, duration) pairs.
func NewItem(level0 bool, duration0 uint16, level1 bool, duration1 uint16) Item {
	it := Item(duration0&MaxDuration) | Item(duration1&MaxDuration)<<16
	if level0 {
		it |= 1 << 15
	}
	if level1 {
		it |= 1 << 31
	}
	return it
}

func (it Item) Level0() bool      { return it&(1<<15) != 0 }
func (it Item) Duration0() uint16 { return uint16(it & MaxDuration) }
func (it Item) Level1() bool      { return it&(1<<31) != 0 }
func (it Item) Duration1() uint16 { return uint16(it>>16) & MaxDuration }

const (
	rmtBase = 0x3F41_6000
	ramBase = 0x3F41_6400

	blockWords = 64
	halfBlock  = blockWords / 2

	regConf0   = 0x10 // + 8*ch
	regConf1   = 0x14 // + 8*ch
	regIntRaw  = 0x50
	regIntClr  = 0x5C
	regCarrier = 0x60 // + 4*ch
	regTxLim   = 0x70 // + 4*ch
	regAPBConf = 0x80

	conf0IdleShift = 8
	conf0MemSize1  = 1 << 24
	conf0CarrEff   = 1 << 27
	conf0CarrEn    = 1 << 28
	conf0CarrLv    = 1 << 29
	conf0Carrier   = conf0CarrEff | conf0CarrEn | conf0CarrLv

	conf1TxStart     = 1 << 0
	conf1RxEn        = 1 << 1
	conf1MemWrRst    = 1 << 2
	conf1MemRdRst    = 1 << 3
	conf1APBMemRst   = 1 << 4
	conf1MemOwner    = 1 << 5 // receiver owns the block
	conf1FilterEn    = 1 << 7
	conf1FilterShift = 8
	conf1RefAlwaysOn = 1 << 17 // APB clock, not REF_TICK
	conf1IdleLv      = 1 << 18
	conf1IdleEn      = 1 << 19
	conf1TxStop      = 1 << 20

	apbFIFOMask = 1 << 0 // access RAM directly, not through the FIFO
	apbTxWrapEn = 1 << 1
	apbMemClkOn = 1 << 2
	apbClkEn    = 1 << 31

	// SourceFrequency is the RMT source clock (APB with the PLL running).
	SourceFrequency = esp32s2.APBFrequency
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(rmtBase + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

func ram(block uint8) *[blockWords]uint32 {
	return (*[blockWords]uint32)(unsafe.Pointer(uintptr(ramBase) + uintptr(block)*blockWords*4))
}

// Interrupt bits of channel ch.
func txEndBit(ch uint8) uint32 { return 1 << (3 * ch) }
func rxEndBit(ch uint8) uint32 { return 1 << (3*ch + 1) }
func errBit(ch uint8) uint32   { return 1 << (3*ch + 2) }
func thrBit(ch uint8) uint32   { return 1 << (12 + ch) }

var initialized bool

func initPeripheral() {
	if initialized {
		return
	}
	esp32s2.PeriphRMT.Enable()
	store(regAPBConf, apbClkEn|apbMemClkOn|apbFIFOMask)
	initialized = true
}

// setWrap sets the transmit wrap mode, which the S2 shares between all
// channels.
func setWrap(on bool) {
	v := load(regAPBConf) &^ apbTxWrapEn
	if on {
		v |= apbTxWrapEn
	}
	store(regAPBConf, v)
}

func tickHz(div uint8) uint32 {
	d := uint32(div)
	if d == 0 {
		d = 256
	}
	return SourceFrequency / d
}

// TxChannel is a channel used to transmit.
type TxChannel struct {
	ch      uint8
	div     uint8
	idle    bool
	carrier bool
	enabled bool
}

var (
	txChannels = [4]TxChannel{{ch: 0}, {ch: 1}, {ch: 2}, {ch: 3}}
	TX0        = &txChannels[0]
	TX1        = &txChannels[1]
	TX2        = &txChannels[2]
	TX3        = &txChannels[3]
)

// TxConfig configures a transmit channel.
type TxConfig struct {
	Pin pin.Pin

	// ClockDivider divides the 80 MHz source clock into ticks (1..255;
	// 0 means 256). 8 gives 100 ns ticks.
	ClockDivider uint8

	// IdleLevel is driven between transmissions.
	IdleLevel bool

	// CarrierFrequency, when nonzero, modulates high levels with a carrier
	// (IR remotes); CarrierDutyPercent defaults to 50.
	CarrierFrequency   uint32
	CarrierDutyPercent uint8
}

func (c *TxChannel) conf0() uint32 {
	v := uint32(c.div) | conf0MemSize1
	if c.carrier {
		v |= conf0Carrier
	}
	return v
}

func (c *TxChannel) conf1() uint32 {
	v := uint32(conf1RefAlwaysOn | conf1IdleEn)
	if c.idle {
		v |= conf1IdleLv
	}
	return v
}

// Configure sets up the channel and connects its output pin.
func (c *TxChannel) Configure(cfg TxConfig) error {
	if cfg.Pin == pin.NoPin {
		return corehal.ErrInvalidPinout
	}
	initPeripheral()
	c.div = cfg.ClockDivider
	c.idle = cfg.IdleLevel
	c.carrier = cfg.CarrierFrequency != 0

	carrier := uint32(0)
	if c.carrier {
		duty := uint32(cfg.CarrierDutyPercent)
		if duty == 0 || duty >= 100 {
			duty = 50
		}
		period := SourceFrequency / cfg.CarrierFrequency
		high := period * duty / 100
		if high == 0 || period-high == 0 || period > 0xFFFF*2 {
			return corehal.ErrInvalidConfig
		}
		carrier = high<<16 | (period - high)
	}
	rxChannels[c.ch].enabled = false
	store(regCarrier+uintptr(c.ch)*4, carrier)
	off := uintptr(c.ch) * 8
	store(regConf0+off, c.conf0())
	store(regConf1+off, c.conf1())

	if c.idle {
		cfg.Pin.High()
	} else {
		cfg.Pin.Low()
	}
	cfg.Pin.ConnectOutput(pin.SigRMTOut0+pin.Signal(c.ch), false)
	c.enabled = true
	return nil
}

// TickDuration is the length of one tick.
func (c *TxChannel) TickDuration() time.Duration {
	return time.Second / time.Duration(tickHz(c.div))
}

// Transmit sends items and waits until the last one has gone out. A zero
// duration in items ends the sequence early. Sequences longer than 63
// items are streamed with interrupts masked, so keep them short enough
// for the system tick (about 1 ms) to tolerate.
func (c *TxChannel) Transmit(items []Item) error {
	if !c.enabled {
		return corehal.ErrNotReady
	}
	if len(items) == 0 {
		return nil
	}
	off := uintptr(c.ch) * 8
	mem := ram(c.ch)
	end, fail, thr := txEndBit(c.ch), errBit(c.ch), thrBit(c.ch)
	conf1 := c.conf1()

	store(regIntClr, end|fail|thr)
	if len(items) < blockWords {
		for i, it := range items {
			volatile.StoreUint32(&mem[i], uint32(it))
		}
		volatile.StoreUint32(&mem[len(items)], 0)
		setWrap(false)
		store(regConf1+off, conf1|conf1MemRdRst|conf1APBMemRst)
		store(regConf1+off, conf1|conf1TxStart)
		return c.wait(end, fail)
	}

	// Stream: fill the whole block, then refill the half the hardware
	// has just finished every time it crosses the threshold.
	for i := 0; i < blockWords; i++ {
		volatile.StoreUint32(&mem[i], uint32(items[i]))
	}
	next := blockWords
	store(regTxLim+uintptr(c.ch)*4, halfBlock)
	state := lx.DisableInterrupts()
	setWrap(true)
	store(regConf1+off, conf1|conf1MemRdRst|conf1APBMemRst)
	store(regConf1+off, conf1|conf1TxStart)
	half := 0
	done := false
	for !done {
		for load(regIntRaw)&(thr|end|fail) == 0 {
		}
		if load(regIntRaw)&(end|fail) != 0 {
			break
		}
		store(regIntClr, thr)
		base := half * halfBlock
		for i := 0; i < halfBlock; i++ {
			w := uint32(0)
			if next < len(items) {
				w = uint32(items[next])
				next++
			} else {
				done = true
			}
			volatile.StoreUint32(&mem[base+i], w)
		}
		half ^= 1
	}
	lx.EnableInterrupts(state)
	err := c.wait(end, fail)
	setWrap(false)
	return err
}

func (c *TxChannel) wait(end, fail uint32) error {
	start := esp32s2.Micros()
	for {
		raw := load(regIntRaw)
		if raw&fail != 0 {
			store(regIntClr, fail|end)
			return corehal.ErrInvalidState
		}
		if raw&end != 0 {
			store(regIntClr, end)
			return nil
		}
		if esp32s2.Micros()-start > 1_000_000 {
			off := uintptr(c.ch) * 8
			store(regConf1+off, c.conf1()|conf1TxStop)
			return corehal.ErrTimeout
		}
	}
}

// RxChannel is a channel used to receive.
type RxChannel struct {
	ch      uint8
	div     uint8
	enabled bool
}

var (
	rxChannels = [4]RxChannel{{ch: 0}, {ch: 1}, {ch: 2}, {ch: 3}}
	RX0        = &rxChannels[0]
	RX1        = &rxChannels[1]
	RX2        = &rxChannels[2]
	RX3        = &rxChannels[3]
)

// RxConfig configures a receive channel.
type RxConfig struct {
	Pin pin.Pin

	// ClockDivider divides the 80 MHz source clock into ticks (0 = 256).
	ClockDivider uint8

	// IdleThreshold ends a reception after this many ticks without an
	// edge (up to 32767).
	IdleThreshold uint16

	// FilterTicks ignores pulses shorter than this many source-clock
	// cycles (0 disables the filter).
	FilterTicks uint8

	// Invert inverts the input.
	Invert bool
}

// Configure sets up the channel and connects its input pin.
func (c *RxChannel) Configure(cfg RxConfig) error {
	if cfg.Pin == pin.NoPin || cfg.IdleThreshold == 0 || cfg.IdleThreshold > MaxDuration {
		return corehal.ErrInvalidConfig
	}
	initPeripheral()
	txChannels[c.ch].enabled = false
	c.div = cfg.ClockDivider
	off := uintptr(c.ch) * 8
	store(regConf0+off, uint32(c.div)|uint32(cfg.IdleThreshold)<<conf0IdleShift|conf0MemSize1)
	conf1 := uint32(conf1RefAlwaysOn | conf1MemOwner)
	if cfg.FilterTicks != 0 {
		conf1 |= conf1FilterEn | uint32(cfg.FilterTicks)<<conf1FilterShift
	}
	store(regConf1+off, conf1)
	cfg.Pin.ConnectInput(pin.SigRMTIn0+pin.Signal(c.ch), cfg.Invert)
	c.enabled = true
	return nil
}

// TickDuration is the length of one tick.
func (c *RxChannel) TickDuration() time.Duration {
	return time.Second / time.Duration(tickHz(c.div))
}

// Receive captures one sequence (ended by the idle threshold) into buf and
// returns the number of items. It waits up to timeout for the sequence to
// end. Sequences longer than 64 items are truncated.
func (c *RxChannel) Receive(buf []Item, timeout time.Duration) (int, error) {
	if !c.enabled {
		return 0, corehal.ErrNotReady
	}
	off := uintptr(c.ch) * 8
	end, fail := rxEndBit(c.ch), errBit(c.ch)
	conf1 := load(regConf1+off) &^ (conf1RxEn | conf1MemWrRst | conf1APBMemRst)
	store(regIntClr, end|fail)
	store(regConf1+off, conf1|conf1MemOwner|conf1MemWrRst|conf1APBMemRst)
	store(regConf1+off, conf1|conf1MemOwner|conf1RxEn)

	start := esp32s2.Micros()
	limit := uint64(timeout / time.Microsecond)
	for load(regIntRaw)&(end|fail) == 0 {
		if timeout > 0 && esp32s2.Micros()-start > limit {
			store(regConf1+off, conf1|conf1MemOwner)
			return 0, corehal.ErrTimeout
		}
	}
	raw := load(regIntRaw)
	store(regIntClr, end|fail)
	store(regConf1+off, conf1&^conf1MemOwner) // hand RAM to the CPU

	mem := ram(c.ch)
	n := 0
	for n < len(buf) && n < blockWords {
		w := Item(volatile.LoadUint32(&mem[n]))
		buf[n] = w
		n++
		if w.Duration0() == 0 || w.Duration1() == 0 {
			break
		}
	}
	if raw&fail != 0 {
		return n, corehal.ErrInvalidState
	}
	return n, nil
}
