package pwm

import (
	"sync/atomic"
	"time"

	"pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/core/hal/timer"
)

// MaxSoftwareChannels is the maximum number of GPIO channels driven by a single
// SoftwareGroup instance without heap allocation.
const MaxSoftwareChannels = 8

const (
	softStateEnabledBit   = uint32(1 << 31)
	softStateActiveLowBit = uint32(1 << 30)
	softStateTicksMask    = uint32(0x3FFF_FFFF)
)

// OutputPin is the minimal GPIO pin contract required by SoftwareGroup.
// Any core/hal/pin implementation satisfies OutputPin.
type OutputPin interface {
	Set(on bool)
}

// SoftwareConfig configures a timer-scheduled multi-pin software PWM group.
type SoftwareConfig[T timer.OneShot] struct {
	// Timer is the underlying one-shot hardware timer (for example TIM5 on
	// STM32H7x7). Required.
	Timer T

	// Frequency sets the PWM carrier frequency in Hz (for example 250..1000 Hz
	// for flicker-free LED dimming). Ignored if Period > 0. Defaults to 500 Hz
	// when both Frequency and Period are zero.
	Frequency uint32

	// Period sets the PWM carrier period directly. Takes precedence over
	// Frequency when > 0.
	Period time.Duration
}

// SoftwareChannelConfig configures one GPIO pin on a SoftwareGroup.
type SoftwareChannelConfig[P OutputPin] struct {
	Pin      P
	Polarity Polarity
}

// SoftwareGroup drives up to MaxSoftwareChannels arbitrary GPIO pins with
// edge-scheduled PWM using a single timer.OneShot.
//
// Only distinct channel transition edges schedule timer interrupts (at most
// N+1 interrupts per PWM period for N active channels), and when all channels
// are disabled or at 0% / 100% static duty, timer interrupts stop completely.
type SoftwareGroup[P OutputPin, T timer.OneShot] struct {
	timer       T
	hasTimer    bool
	tickRes     time.Duration
	periodTicks uint32 // atomic; fits in softStateTicksMask
	periodNs    int64  // atomic
	freqHz      uint32 // atomic

	periodStart uint64
	running     uint32 // atomic: 1 while timer one-shot chain is active
	count       uint32 // atomic: number of registered channels

	stepFn   timer.AlarmFunc
	channels [MaxSoftwareChannels]SoftwareChannel[P, T]
}

// SoftwareChannel is a single GPIO PWM channel belonging to a SoftwareGroup.
// It implements Channel without heap allocation.
type SoftwareChannel[P OutputPin, T timer.OneShot] struct {
	group *SoftwareGroup[P, T]
	pin   P
	state uint32 // atomic: bit31=enabled, bit30=activeLow, bits[29:0]=compareTicks
}

// Configure initializes the software PWM group. It binds the timer callback
// once during Configure so subsequent Set/SetDuty/ISR steps perform zero heap
// allocations.
func (g *SoftwareGroup[P, T]) Configure(cfg SoftwareConfig[T]) error {
	res := cfg.Timer.Resolution()
	if res <= 0 {
		return hal.ErrInvalidConfig
	}

	g.Stop()
	g.timer = cfg.Timer
	g.hasTimer = true
	g.tickRes = res
	if g.stepFn == nil {
		g.stepFn = g.step
	}

	if cfg.Period > 0 {
		return g.SetPeriod(cfg.Period)
	}
	freq := cfg.Frequency
	if freq == 0 {
		freq = 500
	}
	return g.SetFrequency(freq)
}

// Stop halts the one-shot timer chain and drives all registered channels to
// their inactive output level.
func (g *SoftwareGroup[P, T]) Stop() {
	atomic.StoreUint32(&g.running, 0)
	if g.hasTimer {
		g.timer.CancelOneShot()
	}
	n := int(atomic.LoadUint32(&g.count))
	for i := 0; i < n; i++ {
		ch := &g.channels[i]
		s := atomic.LoadUint32(&ch.state)
		activeLow := s&softStateActiveLowBit != 0
		ch.pin.Set(activeLow)
	}
}

// AddChannel registers a GPIO pin on the group and returns its Channel handle.
// The channel starts enabled at 0% duty (inactive level).
func (g *SoftwareGroup[P, T]) AddChannel(cfg SoftwareChannelConfig[P]) (*SoftwareChannel[P, T], error) {
	if !g.hasTimer {
		return nil, hal.ErrInvalidState
	}
	idx := int(atomic.LoadUint32(&g.count))
	if idx >= MaxSoftwareChannels {
		return nil, hal.ErrInvalidConfig
	}

	activeLow := cfg.Polarity == ActiveLow
	cfg.Pin.Set(activeLow) // 0% duty = inactive state

	state := softStateEnabledBit
	if activeLow {
		state |= softStateActiveLowBit
	}

	ch := &g.channels[idx]
	ch.group = g
	ch.pin = cfg.Pin
	atomic.StoreUint32(&ch.state, state)
	atomic.StoreUint32(&g.count, uint32(idx+1))
	return ch, nil
}

// Max returns the full-scale compare tick count (100% duty).
func (g *SoftwareGroup[P, T]) Max() uint32 {
	return atomic.LoadUint32(&g.periodTicks)
}

// Frequency returns the carrier frequency in Hz.
func (g *SoftwareGroup[P, T]) Frequency() uint32 {
	return atomic.LoadUint32(&g.freqHz)
}

// Period returns the carrier period.
func (g *SoftwareGroup[P, T]) Period() time.Duration {
	return time.Duration(atomic.LoadInt64(&g.periodNs))
}

// SetFrequency updates the carrier frequency in Hz while preserving each
// channel's relative duty ratio.
func (g *SoftwareGroup[P, T]) SetFrequency(hz uint32) error {
	if hz == 0 {
		return hal.ErrInvalidParameter
	}
	period := time.Second / time.Duration(hz)
	if period <= 0 {
		return hal.ErrInvalidParameter
	}
	return g.SetPeriod(period)
}

// SetPeriod updates the carrier period while preserving each channel's
// relative duty ratio.
func (g *SoftwareGroup[P, T]) SetPeriod(period time.Duration) error {
	if !g.hasTimer {
		return hal.ErrInvalidState
	}
	if period <= 0 || period < 2*g.tickRes {
		return hal.ErrInvalidParameter
	}
	ticks64 := uint64(period / g.tickRes)
	if ticks64 < 2 || ticks64 > uint64(softStateTicksMask) {
		return hal.ErrInvalidParameter
	}
	newMax := uint32(ticks64)
	oldMax := atomic.SwapUint32(&g.periodTicks, newMax)
	actualPeriod := time.Duration(newMax) * g.tickRes
	atomic.StoreInt64(&g.periodNs, int64(actualPeriod))
	if actualPeriod > 0 {
		atomic.StoreUint32(&g.freqHz, uint32((int64(time.Second)+int64(actualPeriod)/2)/int64(actualPeriod)))
	}

	if oldMax > 0 && oldMax != newMax {
		n := int(atomic.LoadUint32(&g.count))
		for i := 0; i < n; i++ {
			ch := &g.channels[i]
			for {
				s := atomic.LoadUint32(&ch.state)
				flags := s & (softStateEnabledBit | softStateActiveLowBit)
				oldTicks := s & softStateTicksMask
				newTicks := RescaleTicks(oldTicks, oldMax, newMax)
				if atomic.CompareAndSwapUint32(&ch.state, s, flags|newTicks) {
					break
				}
			}
		}
	}
	return nil
}

func (g *SoftwareGroup[P, T]) wakeIfNeeded() {
	if atomic.CompareAndSwapUint32(&g.running, 0, 1) {
		g.periodStart = 0
		g.timer.SetOneShot(g.timer.Tick(), g.stepFn)
	}
}

func (g *SoftwareGroup[P, T]) step(now uint64) {
	if !g.hasTimer {
		return
	}

	for {
		periodTicks := uint64(atomic.LoadUint32(&g.periodTicks))
		n := int(atomic.LoadUint32(&g.count))
		if periodTicks == 0 || n == 0 {
			atomic.StoreUint32(&g.running, 0)
			return
		}

		// Snapshot channel states and check whether any channel requires dynamic
		// edge modulation (0 < duty < periodTicks).
		var snap [MaxSoftwareChannels]uint32
		hasDynamic := false
		for i := 0; i < n; i++ {
			s := atomic.LoadUint32(&g.channels[i].state)
			snap[i] = s
			if s&softStateEnabledBit != 0 {
				d := uint64(s & softStateTicksMask)
				if d > 0 && d < periodTicks {
					hasDynamic = true
				}
			}
		}

		if !hasDynamic {
			// Drive static output states and park the timer interrupt chain.
			for i := 0; i < n; i++ {
				s := snap[i]
				en := s&softStateEnabledBit != 0
				activeLow := s&softStateActiveLowBit != 0
				d := uint64(s & softStateTicksMask)
				active := en && d >= periodTicks
				g.channels[i].pin.Set(active != activeLow)
			}
			atomic.StoreUint32(&g.running, 0)

			// Re-verify no channel switched to an intermediate duty concurrently
			// before running became 0.
			recheckDynamic := false
			n2 := int(atomic.LoadUint32(&g.count))
			p2 := uint64(atomic.LoadUint32(&g.periodTicks))
			for i := 0; i < n2; i++ {
				s := atomic.LoadUint32(&g.channels[i].state)
				if s&softStateEnabledBit != 0 {
					d := uint64(s & softStateTicksMask)
					if d > 0 && d < p2 {
						recheckDynamic = true
						break
					}
				}
			}
			if !recheckDynamic || !atomic.CompareAndSwapUint32(&g.running, 0, 1) {
				return
			}
			g.periodStart = 0
			continue
		}

		if g.periodStart == 0 || now >= g.periodStart+periodTicks {
			g.periodStart = now
		}
		elapsed := now - g.periodStart

		nextRel := periodTicks
		for i := 0; i < n; i++ {
			s := snap[i]
			en := s&softStateEnabledBit != 0
			activeLow := s&softStateActiveLowBit != 0
			if !en {
				g.channels[i].pin.Set(activeLow)
				continue
			}
			d := uint64(s & softStateTicksMask)
			active := false
			if d >= periodTicks {
				active = true
			} else if d > 0 {
				active = elapsed < d
				if d > elapsed && d < nextRel {
					nextRel = d
				}
			}
			g.channels[i].pin.Set(active != activeLow)
		}

		g.timer.SetOneShot(g.periodStart+nextRel, g.stepFn)
		return
	}
}

// Enable turns the software PWM channel on or off.
func (c *SoftwareChannel[P, T]) Enable(enabled bool) {
	if c == nil || c.group == nil {
		return
	}
	var s uint32
	for {
		old := atomic.LoadUint32(&c.state)
		if enabled {
			s = old | softStateEnabledBit
		} else {
			s = old &^ softStateEnabledBit
		}
		if atomic.CompareAndSwapUint32(&c.state, old, s) {
			break
		}
	}

	activeLow := s&softStateActiveLowBit != 0
	if !enabled {
		if atomic.LoadUint32(&c.group.running) == 0 {
			c.pin.Set(activeLow)
		}
		return
	}

	d := s & softStateTicksMask
	max := c.group.Max()
	if d > 0 && d < max {
		c.group.wakeIfNeeded()
	} else if atomic.LoadUint32(&c.group.running) == 0 {
		c.pin.Set((d >= max && max > 0) != activeLow)
	}
}

// Enabled reports whether the channel is enabled.
func (c *SoftwareChannel[P, T]) Enabled() bool {
	if c == nil {
		return false
	}
	return atomic.LoadUint32(&c.state)&softStateEnabledBit != 0
}

// Max returns the full-scale compare value (100% duty).
func (c *SoftwareChannel[P, T]) Max() uint32 {
	if c == nil || c.group == nil {
		return 0
	}
	return c.group.Max()
}

// Duty returns the current compare value in [0, Max()].
func (c *SoftwareChannel[P, T]) Duty() uint32 {
	if c == nil {
		return 0
	}
	d := atomic.LoadUint32(&c.state) & softStateTicksMask
	max := c.Max()
	if d > max {
		return max
	}
	return d
}

// Set updates the channel compare value in [0, Max()].
func (c *SoftwareChannel[P, T]) Set(ticks uint32) {
	if c == nil || c.group == nil {
		return
	}
	max := c.group.Max()
	if ticks > max {
		ticks = max
	}
	ticks &= softStateTicksMask

	var s uint32
	for {
		old := atomic.LoadUint32(&c.state)
		s = (old & (softStateEnabledBit | softStateActiveLowBit)) | ticks
		if atomic.CompareAndSwapUint32(&c.state, old, s) {
			break
		}
	}

	en := s&softStateEnabledBit != 0
	activeLow := s&softStateActiveLowBit != 0
	if en && ticks > 0 && ticks < max {
		c.group.wakeIfNeeded()
	} else if atomic.LoadUint32(&c.group.running) == 0 {
		c.pin.Set((en && ticks >= max && max > 0) != activeLow)
	}
}

// SetDuty sets the channel duty cycle as the rounded fraction num/denom.
func (c *SoftwareChannel[P, T]) SetDuty(num, denom uint32) error {
	if c == nil || c.group == nil {
		return hal.ErrInvalidState
	}
	ticks, ok := ScaleDuty(num, denom, c.group.Max())
	if !ok {
		return hal.ErrInvalidParameter
	}
	c.Set(ticks)
	return nil
}

// SetPulseWidth sets the active pulse duration within Period().
func (c *SoftwareChannel[P, T]) SetPulseWidth(width time.Duration) error {
	if c == nil || c.group == nil {
		return hal.ErrInvalidState
	}
	ticks, ok := PulseWidthToTicks(width, c.group.Period(), c.group.Max())
	if !ok {
		return hal.ErrInvalidState
	}
	c.Set(ticks)
	return nil
}

// Frequency returns the carrier frequency in Hz.
func (c *SoftwareChannel[P, T]) Frequency() uint32 {
	if c == nil || c.group == nil {
		return 0
	}
	return c.group.Frequency()
}

// Period returns the carrier period.
func (c *SoftwareChannel[P, T]) Period() time.Duration {
	if c == nil || c.group == nil {
		return 0
	}
	return c.group.Period()
}
