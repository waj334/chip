//go:build rp2350

// Package pwm drives the RP2350 PWM block: 12 slices, each with a 16-bit
// counter and two outputs (A and B) that share the slice's frequency.
//
// GPIO n (n < 32) is slice (n>>1)&7; GPIO n (32..47, RP2350B) is slice
// 8+((n>>1)&3). Even GPIOs are output A, odd GPIOs output B.
package pwm

import (
	"sync/atomic"
	"time"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/pwm"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepwm "pkg.si-go.dev/chip/core/hal/pwm"
)

// Slice is one PWM slice (0..11).
type Slice uint8

// NumSlices is the number of PWM slices.
const NumSlices = 12

// Output selects a slice output.
type Output uint8

const (
	A Output = 0
	B Output = 1
)

// Config configures a slice. Exactly one of Frequency or Period should be
// set; a zero Config selects 1 kHz edge-aligned.
type Config struct {
	Frequency uint32
	Period    time.Duration
	Alignment corepwm.Alignment
}

// PinConfig configures a GPIO's PWM output. If the slice is not yet
// configured, it is configured from Frequency/Period/Alignment.
type PinConfig struct {
	Frequency uint32
	Period    time.Duration
	Alignment corepwm.Alignment
	Polarity  corepwm.Polarity
}

// Channel is one slice output. Obtain it from Slice.Channel or ConfigurePin.
type Channel struct {
	slice   Slice
	out     Output
	enabled bool
	duty    uint32
}

type sliceState struct {
	configured bool
	center     bool
	div16      uint32 // clock divider in 1/16ths (16..4095)
	top        uint32
}

var (
	_ corepwm.Group   = Slice(0)
	_ corepwm.Channel = (*Channel)(nil)

	lock     rp2350.IRQLock
	slices   [NumSlices]sliceState
	channels [NumSlices][2]Channel
)

const (
	sliceStride = 0x14
	offCSR      = 0x0
	offDIV      = 0x4
	offCTR      = 0x8
	offCC       = 0xc
	offTOP      = 0x10

	csrEN        = pwm.RegisterCh0csrFieldEnMask
	csrPhCorrect = pwm.RegisterCh0csrFieldPhcorrectMask
	csrAInv      = pwm.RegisterCh0csrFieldAinvMask
	csrBInv      = pwm.RegisterCh0csrFieldBinvMask

	minDiv16 = 16         // divide by 1.0
	maxDiv16 = 256*16 - 1 // divide by 255 + 15/16
)

func init() {
	for s := range channels {
		channels[s][A] = Channel{slice: Slice(s), out: A}
		channels[s][B] = Channel{slice: Slice(s), out: B}
	}
}

var pwmInited uint32

// reg returns a slice register, taking the PWM block out of reset on first
// use: accessing a block held in reset stalls the bus.
func (s Slice) reg(off uintptr) *uint32 {
	if atomic.LoadUint32(&pwmInited) == 0 {
		rp2350.UnresetPeripheral(rp2350.ResetBitPWM)
		atomic.StoreUint32(&pwmInited, 1)
	}
	base := unsafe.Pointer(&pwm.Pwm.Ch0csr)
	return (*uint32)(unsafe.Add(base, uintptr(s)*sliceStride+off))
}

// SliceOf returns the slice and output driven by GPIO p.
func SliceOf(p pin.Pin) (Slice, Output, bool) {
	switch {
	case p < 32:
		return Slice((p >> 1) & 7), Output(p & 1), true
	case p < pin.NumPins:
		return Slice(8 + (p>>1)&3), Output(p & 1), true
	}
	return 0, 0, false
}

// Channel returns output out of slice s.
func (s Slice) Channel(out Output) *Channel {
	return &channels[s%NumSlices][out&1]
}

// Configure sets the slice's frequency and alignment and starts its counter
// with both outputs at 0% duty. The PWM block is taken out of reset on first
// use.
func (s Slice) Configure(cfg Config) error {
	if s >= NumSlices {
		return corehal.ErrInvalidParameter
	}
	if cfg.Frequency == 0 && cfg.Period == 0 {
		cfg.Frequency = 1000
	}
	state := lock.Lock()
	st := &slices[s]
	st.center = cfg.Alignment == corepwm.CenterAligned
	var ok bool
	if cfg.Period != 0 {
		ok = s.setPeriodLocked(cfg.Period)
	} else {
		ok = s.setFrequencyLocked(cfg.Frequency)
	}
	if !ok {
		lock.Unlock(state)
		return corehal.ErrInvalidConfig
	}
	channels[s][A].duty, channels[s][B].duty = 0, 0
	volatile.StoreUint32(s.reg(offCC), 0)
	volatile.StoreUint32(s.reg(offCTR), 0)
	csr := volatile.LoadUint32(s.reg(offCSR)) &^ csrPhCorrect
	if st.center {
		csr |= csrPhCorrect
	}
	volatile.StoreUint32(s.reg(offCSR), csr|csrEN)
	st.configured = true
	lock.Unlock(state)
	return nil
}

// applyCycles16Locked programs DIV/TOP for a period of cycles16/16 clk_sys
// cycles (per count direction), rescaling both outputs' duty.
func (s Slice) applyCycles16Locked(cycles16 uint64) bool {
	st := &slices[s]
	if st.center {
		cycles16 /= 2
	}
	div16 := (cycles16 + 65535) / 65536
	if div16 < minDiv16 {
		div16 = minDiv16
	}
	if div16 > maxDiv16 {
		return false
	}
	topPlus1 := cycles16 / div16
	if topPlus1 < 2 || topPlus1 > 65536 {
		return false
	}
	oldMax := st.top + 1
	st.div16 = uint32(div16)
	st.top = uint32(topPlus1 - 1)
	volatile.StoreUint32(s.reg(offDIV), st.div16)
	volatile.StoreUint32(s.reg(offTOP), st.top)
	if st.configured {
		for out := range channels[s] {
			ch := &channels[s][out]
			ch.duty = corepwm.RescaleTicks(ch.duty, oldMax, st.top+1)
			ch.writeCCLocked()
		}
	}
	return true
}

func (s Slice) setFrequencyLocked(hz uint32) bool {
	if hz == 0 {
		return false
	}
	return s.applyCycles16Locked(uint64(rp2350.SysFrequencyHz) * 16 / uint64(hz))
}

func (s Slice) setPeriodLocked(period time.Duration) bool {
	if period <= 0 {
		return false
	}
	return s.applyCycles16Locked(uint64(period) * uint64(rp2350.SysFrequencyHz) * 16 / uint64(time.Second))
}

// SetFrequency changes the slice frequency, keeping each output's duty ratio.
func (s Slice) SetFrequency(hz uint32) error {
	if s >= NumSlices {
		return corehal.ErrInvalidParameter
	}
	state := lock.Lock()
	ok := s.setFrequencyLocked(hz)
	lock.Unlock(state)
	if !ok {
		return corehal.ErrInvalidConfig
	}
	return nil
}

// SetPeriod changes the slice period, keeping each output's duty ratio.
func (s Slice) SetPeriod(period time.Duration) error {
	if s >= NumSlices {
		return corehal.ErrInvalidParameter
	}
	state := lock.Lock()
	ok := s.setPeriodLocked(period)
	lock.Unlock(state)
	if !ok {
		return corehal.ErrInvalidConfig
	}
	return nil
}

// periodCycles16 is one full PWM period in 1/16 clk_sys cycles.
func (s Slice) periodCycles16() uint64 {
	st := &slices[s%NumSlices]
	c := uint64(st.top+1) * uint64(st.div16)
	if st.center {
		c *= 2
	}
	return c
}

// Frequency returns the slice's actual frequency in Hz.
func (s Slice) Frequency() uint32 {
	c := s.periodCycles16()
	if c == 0 {
		return 0
	}
	return uint32((uint64(rp2350.SysFrequencyHz)*16 + c/2) / c)
}

// Period returns the slice's actual period.
func (s Slice) Period() time.Duration {
	return time.Duration(s.periodCycles16() * uint64(time.Second) / (uint64(rp2350.SysFrequencyHz) * 16))
}

// Max is the duty value for 100%: TOP+1.
func (s Slice) Max() uint32 {
	return slices[s%NumSlices].top + 1
}

// ConfigurePin routes GPIO p to its PWM output and returns that channel,
// configuring the slice first if needed. The channel starts enabled at 0%.
func ConfigurePin(p pin.Pin, cfg PinConfig) (*Channel, error) {
	s, out, ok := SliceOf(p)
	if !ok {
		return nil, corehal.ErrInvalidPinout
	}
	if !slices[s].configured {
		if err := s.Configure(Config{Frequency: cfg.Frequency, Period: cfg.Period, Alignment: cfg.Alignment}); err != nil {
			return nil, err
		}
	}
	ch := &channels[s][out]
	ch.SetPolarity(cfg.Polarity)
	ch.Enable(true)
	p.SetFunction(pin.FuncPWM)
	return ch, nil
}

// SetPolarity selects whether the duty is the high (ActiveHigh) or low
// (ActiveLow) part of the period.
func (c *Channel) SetPolarity(pol corepwm.Polarity) {
	inv := uint32(csrAInv)
	if c.out == B {
		inv = csrBInv
	}
	state := lock.Lock()
	reg := c.slice.reg(offCSR)
	csr := volatile.LoadUint32(reg) &^ inv
	if pol == corepwm.ActiveLow {
		csr |= inv
	}
	volatile.StoreUint32(reg, csr)
	lock.Unlock(state)
}

// writeCCLocked writes the output's compare value: the duty when enabled,
// otherwise 0 (output held at its inactive level).
func (c *Channel) writeCCLocked() {
	v := uint32(0)
	if c.enabled {
		v = c.duty
	}
	if v > 0xFFFF {
		v = 0xFFFF // 16-bit compare: 100% at TOP = 65535 is 65535/65536
	}
	reg := c.slice.reg(offCC)
	cc := volatile.LoadUint32(reg)
	if c.out == A {
		cc = cc&0xFFFF0000 | v&0xFFFF
	} else {
		cc = cc&0x0000FFFF | v<<16
	}
	volatile.StoreUint32(reg, cc)
}

// Enable starts or stops the output. A disabled output stays at its
// inactive level; the slice counter keeps running.
func (c *Channel) Enable(enabled bool) {
	state := lock.Lock()
	c.enabled = enabled
	c.writeCCLocked()
	lock.Unlock(state)
}

// Enabled reports whether the output is enabled.
func (c *Channel) Enabled() bool { return c.enabled }

// Max is the duty value for 100%.
func (c *Channel) Max() uint32 { return c.slice.Max() }

// Set sets the duty in counter ticks, clamped to Max. Max+1 ticks of a
// 16-bit counter is 65536, which the 16-bit compare cannot hold, so a
// 100% duty at TOP = 65535 is 65535/65536.
func (c *Channel) Set(ticks uint32) {
	if m := c.Max(); ticks > m {
		ticks = m
	}
	if ticks > 0xFFFF {
		ticks = 0xFFFF
	}
	state := lock.Lock()
	c.duty = ticks
	c.writeCCLocked()
	lock.Unlock(state)
}

// Duty returns the duty in counter ticks.
func (c *Channel) Duty() uint32 { return c.duty }

// SetDuty sets the duty to num/denom of the period.
func (c *Channel) SetDuty(num, denom uint32) error {
	ticks, ok := corepwm.ScaleDuty(num, denom, c.Max())
	if !ok {
		return corehal.ErrInvalidParameter
	}
	c.Set(ticks)
	return nil
}

// SetPulseWidth sets the active time per period.
func (c *Channel) SetPulseWidth(width time.Duration) error {
	ticks, ok := corepwm.PulseWidthToTicks(width, c.Period(), c.Max())
	if !ok {
		return corehal.ErrInvalidState
	}
	c.Set(ticks)
	return nil
}

// Frequency returns the slice frequency.
func (c *Channel) Frequency() uint32 { return c.slice.Frequency() }

// Period returns the slice period.
func (c *Channel) Period() time.Duration { return c.slice.Period() }
