// Package pwm defines the pulse-width modulation contract shared by hardware
// timer drivers and timer-scheduled software PWM implementations.
package pwm

import "time"

// Polarity selects the active logic level of a PWM output during the active
// portion of each cycle (counter < compare).
type Polarity uint8

const (
	// ActiveHigh drives the pin high during the active portion of the cycle
	// and low for the remainder (the zero-value default).
	ActiveHigh Polarity = iota

	// ActiveLow drives the pin low during the active portion of the cycle
	// and high for the remainder (for example, common-anode LEDs).
	ActiveLow
)

// Alignment selects how the PWM counter sweeps across each period.
type Alignment uint8

const (
	// EdgeAligned counts monotonically from 0 to top and wraps (standard PWM;
	// the zero-value default).
	EdgeAligned Alignment = iota

	// CenterAligned counts up from 0 to top and back down to 0, producing
	// symmetric pulses suited to motor drives and H-bridges.
	CenterAligned
)

// Channel controls a single PWM output channel.
//
// Duty cycle is expressed in integer ticks in [0, Max()], where 0 produces a
// 0% active output and Max() produces a 100% static active output. Hot-path
// methods (Set, SetDuty, SetPulseWidth, Enable) do not allocate.
type Channel interface {
	// Enable turns the channel output on or off.
	Enable(enabled bool)

	// Enabled reports whether the channel output is currently enabled.
	Enabled() bool

	// Max returns the full-scale compare count corresponding to 100% duty
	// cycle at the current frequency/period.
	Max() uint32

	// Set sets the raw compare value in [0, Max()]. Values above Max() are
	// clamped to Max().
	Set(ticks uint32)

	// Duty returns the current compare value in [0, Max()].
	Duty() uint32

	// SetDuty sets the duty cycle as the rounded rational fraction num/denom
	// of Max(). If num >= denom (and denom > 0), duty is clamped to 100%.
	// Returns hal.ErrInvalidParameter if denom == 0.
	SetDuty(num, denom uint32) error

	// SetPulseWidth sets the active pulse duration within Period(). Durations
	// <= 0 produce 0% duty; durations >= Period() clamp to 100% duty.
	SetPulseWidth(width time.Duration) error

	// Frequency returns the configured carrier frequency in Hz.
	Frequency() uint32

	// Period returns the configured carrier period.
	Period() time.Duration
}

// Group represents a PWM timebase (such as a hardware timer or software PWM
// scheduler) shared by one or more channels.
type Group interface {
	// SetFrequency updates the carrier frequency in Hz while preserving each
	// channel's relative duty ratio.
	SetFrequency(hz uint32) error

	// SetPeriod updates the carrier period while preserving each channel's
	// relative duty ratio.
	SetPeriod(period time.Duration) error

	// Frequency returns the active carrier frequency in Hz.
	Frequency() uint32

	// Period returns the active carrier period.
	Period() time.Duration

	// Max returns the current full-scale compare count (100% duty).
	Max() uint32
}

// ScaleDuty converts a rational fraction num/denom into a rounded compare count
// in [0, max]. Returns (0, false) if denom == 0.
func ScaleDuty(num, denom, max uint32) (uint32, bool) {
	if denom == 0 {
		return 0, false
	}
	if num == 0 || max == 0 {
		return 0, true
	}
	if num >= denom {
		return max, true
	}
	ticks := (uint64(num)*uint64(max) + uint64(denom)/2) / uint64(denom)
	if ticks > uint64(max) {
		return max, true
	}
	return uint32(ticks), true
}

// PulseWidthToTicks converts a pulse width into a rounded compare count in
// [0, max] for a given carrier period.
func PulseWidthToTicks(width, period time.Duration, max uint32) (uint32, bool) {
	if period <= 0 {
		return 0, false
	}
	if width <= 0 || max == 0 {
		return 0, true
	}
	if width >= period {
		return max, true
	}
	p := uint64(period)
	w := uint64(width)
	ticks := (w*uint64(max) + p/2) / p
	if ticks > uint64(max) {
		return max, true
	}
	return uint32(ticks), true
}

// RescaleTicks rescales a compare count from oldMax to newMax while preserving
// its rounded duty ratio.
func RescaleTicks(ticks, oldMax, newMax uint32) uint32 {
	if oldMax == 0 || ticks == 0 || newMax == 0 {
		return 0
	}
	if ticks >= oldMax {
		return newMax
	}
	scaled := (uint64(ticks)*uint64(newMax) + uint64(oldMax)/2) / uint64(oldMax)
	if scaled > uint64(newMax) {
		return newMax
	}
	return uint32(scaled)
}

// Gamma16 maps an 8-bit perceptual brightness level (0..255) to a 16-bit
// linear PWM duty value (0..65535) using a CIE-like cubic/quadratic curve
// that preserves 0 -> 0 and 255 -> 65535 without floating-point math.
//
// Human vision perceives brightness nonlinearly; passing LED channel values
// through Gamma16 produces visually uniform dimming and smooth color fades
// without low-end stepping.
func Gamma16(level uint8) uint16 {
	if level == 0 {
		return 0
	}
	if level == 255 {
		return 65535
	}
	// Approximate gamma ~2.2 in integer arithmetic:
	// blend 75% cubic (x^3 / 255) + 25% quadratic (x^2), scaled to 0..65535,
	// with a 1-LSB floor for non-zero inputs so level=1 remains faintly lit.
	x := uint32(level)
	x2 := x * x                         // 0..65025
	x3 := (x2*x + 127) / 255            // 0..65025
	blend := (3*x3 + x2 + 2) / 4        // 0..65025
	out := (blend*65535 + 32512) / 65025 // 0..65535
	if out == 0 {
		return 1
	}
	return uint16(out)
}
