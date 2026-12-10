//go:build esp32s3

// Package rmt drives the ESP32-S3 remote control peripheral: four transmit
// channels (TX0-TX3) and four receive channels (RX4-RX7) that send or
// capture sequences of timed levels. Each channel owns one 48-word block of
// RMT RAM; each word (Item) holds two (level, duration) pairs.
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
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/hal/pin"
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
	rmtBase = 0x6001_6000
	ramBase = 0x6001_6800

	blockWords = 48
	halfBlock  = blockWords / 2

	regTxConf0  = 0x20 // + 4*ch
	regRxConf0  = 0x30 // + 8*(ch-4)
	regRxConf1  = 0x34 // + 8*(ch-4)
	regTxStatus = 0x50 // + 4*ch
	regRxStatus = 0x60 // + 4*(ch-4)
	regIntRaw   = 0x70
	regIntClr   = 0x7C
	regCarrier  = 0x80 // + 4*ch
	regTxLim    = 0xA0 // + 4*ch
	regRxLim    = 0xB0 // + 4*(ch-4)
	regSysConf  = 0xC0

	txStart      = 1 << 0
	txMemRdRst   = 1 << 1
	txAPBMemRst  = 1 << 2
	txWrapEn     = 1 << 4
	txIdleLv     = 1 << 5
	txIdleEn     = 1 << 6
	txStop       = 1 << 7
	txDivShift   = 8
	txMemSize1   = 1 << 16
	txCarrierEff = 1 << 20
	txCarrierEn  = 1 << 21
	txCarrierLv  = 1 << 22
	txAFIFORst   = 1 << 23
	txConfUpdate = 1 << 24

	rxIdleShift   = 8
	rxMemSize1    = 1 << 24
	rxEn          = 1 << 0
	rxMemWrRst    = 1 << 1
	rxAPBMemRst   = 1 << 2
	rxMemOwner    = 1 << 3
	rxFilterEn    = 1 << 4
	rxFilterShift = 5
	rxAFIFORst    = 1 << 14
	rxConfUpdate  = 1 << 15

	sysAPBFIFOMask = 1 << 0 // access RAM directly, not through the FIFO
	sysMemClkOn    = 1 << 1
	sysSclkSelAPB  = 1 << 24
	sysSclkActive  = 1 << 26
	sysClkEn       = 1 << 31

	// SourceFrequency is the RMT source clock (APB with the PLL running).
	SourceFrequency = esp32s3.APBFrequency
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(rmtBase + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

func ram(block uint8) *[blockWords]uint32 {
	return (*[blockWords]uint32)(unsafe.Pointer(uintptr(ramBase) + uintptr(block)*blockWords*4))
}

var initialized bool

func initPeripheral() {
	if initialized {
		return
	}
	esp32s3.PeriphRMT.Enable()
	store(regSysConf, sysClkEn|sysSclkActive|sysSclkSelAPB|sysMemClkOn|sysAPBFIFOMask)
	initialized = true
}

func tickHz(div uint8) uint32 {
	d := uint32(div)
	if d == 0 {
		d = 256
	}
	return SourceFrequency / d
}

// TxChannel is a transmit channel.
type TxChannel struct {
	ch      uint8
	div     uint8
	idle    bool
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

func (c *TxChannel) conf0Base() uint32 {
	v := uint32(c.div)<<txDivShift | txMemSize1 | txIdleEn
	if c.idle {
		v |= txIdleLv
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

	conf0 := c.conf0Base()
	carrier := uint32(0)
	if cfg.CarrierFrequency != 0 {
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
		conf0 |= txCarrierEn | txCarrierLv | txCarrierEff
	}
	off := uintptr(c.ch) * 4
	store(regCarrier+off, carrier)
	store(regTxConf0+off, conf0|txAFIFORst|txConfUpdate)

	if c.idle {
		cfg.Pin.High()
	} else {
		cfg.Pin.Low()
	}
	cfg.Pin.ConnectOutput(pin.SigRMT0+pin.Signal(c.ch), false)
	c.enabled = true
	return nil
}

// TickDuration is the length of one tick.
func (c *TxChannel) TickDuration() time.Duration {
	return time.Second / time.Duration(tickHz(c.div))
}

// Transmit sends items and waits until the last one has gone out. A zero
// duration in items ends the sequence early. Sequences longer than 47
// items are streamed with interrupts masked, so keep them short enough
// for the system tick (about 1 ms) to tolerate.
func (c *TxChannel) Transmit(items []Item) error {
	if !c.enabled {
		return corehal.ErrNotReady
	}
	if len(items) == 0 {
		return nil
	}
	off := uintptr(c.ch) * 4
	mem := ram(c.ch)
	endBit := uint32(1) << c.ch
	errBit := uint32(1) << (4 + c.ch)
	thrBit := uint32(1) << (8 + c.ch)

	store(regIntClr, endBit|errBit|thrBit)
	conf0 := c.conf0Base() | (load(regTxConf0+off) & (txCarrierEn | txCarrierLv | txCarrierEff))

	if len(items) < blockWords {
		for i, it := range items {
			volatile.StoreUint32(&mem[i], uint32(it))
		}
		volatile.StoreUint32(&mem[len(items)], 0)
		store(regTxConf0+off, conf0|txMemRdRst|txAPBMemRst|txConfUpdate)
		store(regTxConf0+off, conf0|txStart|txConfUpdate)
		return c.wait(endBit, errBit)
	}

	// Stream: fill the whole block, then refill the half the hardware
	// has just finished every time it crosses the threshold.
	for i := 0; i < blockWords; i++ {
		volatile.StoreUint32(&mem[i], uint32(items[i]))
	}
	next := blockWords
	store(regTxLim+off, halfBlock)
	state := lx.DisableInterrupts()
	store(regTxConf0+off, conf0|txWrapEn|txMemRdRst|txAPBMemRst|txConfUpdate)
	store(regTxConf0+off, conf0|txWrapEn|txStart|txConfUpdate)
	half := 0
	done := false
	for !done {
		for load(regIntRaw)&(thrBit|endBit|errBit) == 0 {
		}
		raw := load(regIntRaw)
		if raw&(endBit|errBit) != 0 {
			break
		}
		store(regIntClr, thrBit)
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
	err := c.wait(endBit, errBit)
	store(regTxConf0+off, conf0|txConfUpdate)
	return err
}

func (c *TxChannel) wait(endBit, errBit uint32) error {
	start := esp32s3.Micros()
	for {
		raw := load(regIntRaw)
		if raw&errBit != 0 {
			store(regIntClr, errBit|endBit)
			return corehal.ErrInvalidState
		}
		if raw&endBit != 0 {
			store(regIntClr, endBit)
			return nil
		}
		if esp32s3.Micros()-start > 1_000_000 {
			off := uintptr(c.ch) * 4
			store(regTxConf0+off, load(regTxConf0+off)|txStop|txConfUpdate)
			return corehal.ErrTimeout
		}
	}
}

// RxChannel is a receive channel.
type RxChannel struct {
	ch      uint8
	div     uint8
	enabled bool
}

var (
	rxChannels = [4]RxChannel{{ch: 4}, {ch: 5}, {ch: 6}, {ch: 7}}
	RX4        = &rxChannels[0]
	RX5        = &rxChannels[1]
	RX6        = &rxChannels[2]
	RX7        = &rxChannels[3]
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
	c.div = cfg.ClockDivider
	off := uintptr(c.ch-4) * 8
	store(regRxConf0+off, uint32(c.div)|uint32(cfg.IdleThreshold)<<rxIdleShift|rxMemSize1)
	conf1 := uint32(rxMemOwner)
	if cfg.FilterTicks != 0 {
		conf1 |= rxFilterEn | uint32(cfg.FilterTicks)<<rxFilterShift
	}
	store(regRxConf1+off, conf1|rxAFIFORst|rxConfUpdate)
	cfg.Pin.ConnectInput(pin.SigRMT0+pin.Signal(c.ch-4), cfg.Invert)
	c.enabled = true
	return nil
}

// TickDuration is the length of one tick.
func (c *RxChannel) TickDuration() time.Duration {
	return time.Second / time.Duration(tickHz(c.div))
}

// Receive captures one sequence (ended by the idle threshold) into buf and
// returns the number of items. It waits up to timeout for the sequence to
// end. Sequences longer than 48 items are truncated.
func (c *RxChannel) Receive(buf []Item, timeout time.Duration) (int, error) {
	if !c.enabled {
		return 0, corehal.ErrNotReady
	}
	off := uintptr(c.ch-4) * 8
	endBit := uint32(1) << (16 + c.ch - 4)
	errBit := uint32(1) << (20 + c.ch - 4)
	conf1 := load(regRxConf1+off) &^ (rxEn | rxMemWrRst | rxAPBMemRst | rxAFIFORst | rxConfUpdate)
	store(regIntClr, endBit|errBit)
	store(regRxConf1+off, conf1|rxMemOwner|rxMemWrRst|rxAPBMemRst|rxConfUpdate)
	store(regRxConf1+off, conf1|rxMemOwner|rxEn|rxConfUpdate)

	start := esp32s3.Micros()
	limit := uint64(timeout / time.Microsecond)
	for load(regIntRaw)&(endBit|errBit) == 0 {
		if timeout > 0 && esp32s3.Micros()-start > limit {
			store(regRxConf1+off, conf1|rxConfUpdate)
			return 0, corehal.ErrTimeout
		}
	}
	raw := load(regIntRaw)
	store(regIntClr, endBit|errBit)
	store(regRxConf1+off, conf1&^rxMemOwner|rxConfUpdate) // hand RAM to the CPU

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
	if raw&errBit != 0 {
		return n, corehal.ErrInvalidState
	}
	return n, nil
}
