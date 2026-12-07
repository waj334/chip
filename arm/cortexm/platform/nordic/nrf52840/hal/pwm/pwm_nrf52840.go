//go:build nrf52840

// Package pwm drives the four nRF52840 hardware PWM blocks (PWM0..PWM3), each
// providing four independent duty-cycle channels driven via EasyDMA.
package pwm

import (
	"time"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/pwm0"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepwm "pkg.si-go.dev/chip/core/hal/pwm"
)

// Unit identifies one of the four hardware PWM controllers (PWM0..PWM3).
type Unit uint8

const (
	PWM0 Unit = 0
	PWM1 Unit = 1
	PWM2 Unit = 2
	PWM3 Unit = 3

	NumUnits    = 4
	NumChannels = 4
)

// Config configures a PWM unit's carrier frequency/period and alignment.
type Config struct {
	Frequency uint32
	Period    time.Duration
	Alignment corepwm.Alignment
}

// ChannelConfig configures one channel output on a PWM unit.
type ChannelConfig struct {
	Pin      pin.Pin
	Polarity corepwm.Polarity
}

// Channel represents one of the four outputs (0..3) of a PWM unit.
type Channel struct {
	unit     Unit
	index    uint8
	pin      pin.Pin
	polarity corepwm.Polarity
	enabled  bool
	duty     uint32
}

type unitState struct {
	configured bool
	running    bool
	center     bool
	prescaler  uint8  // 0..7 -> 16 MHz / 2^prescaler
	top        uint32 // 3..32767
	seq        [NumChannels]uint16
}

var (
	_ corepwm.Group   = PWM0
	_ corepwm.Channel = (*Channel)(nil)

	lock     nrf52840.IRQLock
	units    [NumUnits]unitState
	channels [NumUnits][NumChannels]Channel
)

func init() {
	for u := 0; u < NumUnits; u++ {
		for c := 0; c < NumChannels; c++ {
			channels[u][c] = Channel{unit: Unit(u), index: uint8(c), pin: pin.NoPin}
		}
	}
}

func computeTiming(freqHz uint32, center bool) (prescaler uint8, top uint32, ok bool) {
	if freqHz == 0 {
		return 0, 0, false
	}
	for p := uint8(0); p <= 7; p++ {
		clk := uint32(16_000_000) >> p
		var t uint32
		if center {
			t = (clk + freqHz) / (2 * freqHz)
		} else {
			t = (clk + freqHz/2) / freqHz
		}
		if t >= 3 && t <= 32767 {
			return p, t, true
		}
	}
	return 7, 32767, true
}

func (u Unit) Configure(cfg Config) error {
	if u >= NumUnits {
		return corehal.ErrInvalidParameter
	}
	center := cfg.Alignment == corepwm.CenterAligned
	var hz uint32
	switch {
	case cfg.Period > 0:
		hz = uint32((time.Second + cfg.Period/2) / cfg.Period)
		if hz == 0 {
			hz = 1
		}
	case cfg.Frequency > 0:
		hz = cfg.Frequency
	default:
		hz = 1000
	}

	presc, top, ok := computeTiming(hz, center)
	if !ok {
		return corehal.ErrInvalidConfig
	}

	state := lock.Lock()
	defer lock.Unlock(state)

	us := &units[u]
	oldTop := us.top
	us.center = center
	us.prescaler = presc
	us.top = top
	us.configured = true

	r := pwm0.Instances[u]
	if us.running {
		r.Eventsstopped.Store(0)
		r.Tasksstop.Store(1)
		start := nrf52840.Micros()
		for r.Eventsstopped.Load() == 0 && nrf52840.Micros()-start < 5_000 {
		}
		r.Eventsstopped.Store(0)
	}

	if center {
		r.Mode.Store(1) // UpAndDown
	} else {
		r.Mode.Store(0) // Up
	}
	r.Prescaler.Store(uint32(presc))
	r.Countertop.Store(top)
	r.Decoder.Store(2) // LOAD = Individual (4 channels in SEQ[0])
	r.Loop.Store(0)
	r.Shorts.Store(0)

	for i := 0; i < NumChannels; i++ {
		ch := &channels[u][i]
		if oldTop > 0 && ch.duty > 0 {
			ch.duty = uint32((uint64(ch.duty)*uint64(top) + uint64(oldTop)/2) / uint64(oldTop))
			if ch.duty > top {
				ch.duty = top
			}
		}
		us.updateSeqWordLocked(i, ch)
	}

	r.Seq[0].Ptr.Store(uint32(uintptr(unsafe.Pointer(&us.seq[0]))))
	r.Seq[0].Cnt.Store(NumChannels)
	r.Seq[0].Refresh.Store(0)
	r.Seq[0].Enddelay.Store(0)

	if u.anyEnabledLocked() {
		r.Enable.Store(1)
		cortexm.DSB()
		r.Tasksseqstart[0].Store(1)
		us.running = true
	}
	return nil
}

func (us *unitState) updateSeqWordLocked(idx int, ch *Channel) {
	duty := ch.duty
	if !ch.enabled {
		duty = 0
	}
	if duty > us.top {
		duty = us.top
	}
	word := uint16(duty & 0x7FFF)
	// In nRF52840 PWM, bit 15 = 1 drives HIGH from counter=0 until compare (ActiveHigh);
	// bit 15 = 0 drives LOW from counter=0 until compare (ActiveLow).
	if ch.polarity == corepwm.ActiveHigh {
		word |= 0x8000
	}
	us.seq[idx] = word
}

func (u Unit) anyEnabledLocked() bool {
	for i := 0; i < NumChannels; i++ {
		if channels[u][i].enabled {
			return true
		}
	}
	return false
}

func (u Unit) refreshHardwareLocked() {
	us := &units[u]
	r := pwm0.Instances[u]
	if !u.anyEnabledLocked() {
		if us.running {
			r.Tasksstop.Store(1)
			r.Enable.Store(0)
			us.running = false
		}
		return
	}
	r.Enable.Store(1)
	r.Seq[0].Ptr.Store(uint32(uintptr(unsafe.Pointer(&us.seq[0]))))
	r.Seq[0].Cnt.Store(NumChannels)
	cortexm.DSB()
	r.Tasksseqstart[0].Store(1)
	us.running = true
}

// ConfigureChannel binds channel idx (0..3) of PWM unit u to cfg.Pin.
func (u Unit) ConfigureChannel(idx int, cfg ChannelConfig) (*Channel, error) {
	if u >= NumUnits || idx < 0 || idx >= NumChannels {
		return nil, corehal.ErrInvalidParameter
	}
	if !cfg.Pin.Valid() {
		return nil, corehal.ErrInvalidPinout
	}
	if !units[u].configured {
		if err := u.Configure(Config{}); err != nil {
			return nil, err
		}
	}

	state := lock.Lock()
	defer lock.Unlock(state)

	ch := &channels[u][idx]
	ch.pin = cfg.Pin
	ch.polarity = cfg.Polarity
	if cfg.Polarity == corepwm.ActiveLow {
		cfg.Pin.High()
	} else {
		cfg.Pin.Low()
	}
	cfg.Pin.SetMode(pin.Output)

	r := pwm0.Instances[u]
	if ch.enabled {
		r.Psel.Out[idx].Store(cfg.Pin.PSEL())
	} else {
		r.Psel.Out[idx].Store(pin.NoPin.PSEL())
	}
	units[u].updateSeqWordLocked(idx, ch)
	if units[u].running {
		u.refreshHardwareLocked()
	}
	return ch, nil
}

func (u Unit) Channel(idx int) *Channel {
	if u >= NumUnits || idx < 0 || idx >= NumChannels {
		return nil
	}
	return &channels[u][idx]
}

func (u Unit) SetFrequency(hz uint32) error {
	if hz == 0 {
		return corehal.ErrInvalidParameter
	}
	align := corepwm.EdgeAligned
	if u < NumUnits && units[u].center {
		align = corepwm.CenterAligned
	}
	return u.Configure(Config{Frequency: hz, Alignment: align})
}

func (u Unit) SetPeriod(period time.Duration) error {
	if period <= 0 {
		return corehal.ErrInvalidParameter
	}
	align := corepwm.EdgeAligned
	if u < NumUnits && units[u].center {
		align = corepwm.CenterAligned
	}
	return u.Configure(Config{Period: period, Alignment: align})
}

func (u Unit) Frequency() uint32 {
	if u >= NumUnits || !units[u].configured || units[u].top == 0 {
		return 0
	}
	clk := uint32(16_000_000) >> units[u].prescaler
	if units[u].center {
		return clk / (2 * units[u].top)
	}
	return clk / units[u].top
}

func (u Unit) Period() time.Duration {
	f := u.Frequency()
	if f == 0 {
		return 0
	}
	return time.Second / time.Duration(f)
}

func (u Unit) Max() uint32 {
	if u >= NumUnits {
		return 0
	}
	return units[u].top
}

func (c *Channel) Enable(enabled bool) {
	state := lock.Lock()
	defer lock.Unlock(state)

	c.enabled = enabled
	r := pwm0.Instances[c.unit]
	if enabled && c.pin.Valid() {
		r.Psel.Out[c.index].Store(c.pin.PSEL())
	} else {
		r.Psel.Out[c.index].Store(pin.NoPin.PSEL())
		if c.pin.Valid() {
			if c.polarity == corepwm.ActiveLow {
				c.pin.High()
			} else {
				c.pin.Low()
			}
		}
	}
	units[c.unit].updateSeqWordLocked(int(c.index), c)
	c.unit.refreshHardwareLocked()
}

func (c *Channel) Enabled() bool { return c.enabled }
func (c *Channel) Max() uint32   { return c.unit.Max() }
func (c *Channel) Duty() uint32  { return c.duty }

func (c *Channel) Set(ticks uint32) {
	state := lock.Lock()
	defer lock.Unlock(state)

	top := units[c.unit].top
	if ticks > top {
		ticks = top
	}
	c.duty = ticks
	units[c.unit].updateSeqWordLocked(int(c.index), c)
	if c.enabled {
		c.unit.refreshHardwareLocked()
	}
}

func (c *Channel) SetDuty(num, denom uint32) error {
	ticks, ok := corepwm.ScaleDuty(num, denom, c.Max())
	if !ok {
		return corehal.ErrInvalidParameter
	}
	c.Set(ticks)
	return nil
}

func (c *Channel) SetPulseWidth(width time.Duration) error {
	ticks, ok := corepwm.PulseWidthToTicks(width, c.Period(), c.Max())
	if !ok {
		return corehal.ErrInvalidParameter
	}
	c.Set(ticks)
	return nil
}

func (c *Channel) Frequency() uint32     { return c.unit.Frequency() }
func (c *Channel) Period() time.Duration { return c.unit.Period() }
