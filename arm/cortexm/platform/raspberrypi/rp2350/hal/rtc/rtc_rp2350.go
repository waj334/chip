//go:build rp2350

// Package rtc keeps wall-clock time on the RP2350 always-on (AON) timer in
// POWMAN: a 64-bit millisecond counter that survives core resets and, when
// clocked from the low-power oscillator, low-power states.
//
// The RP2350 has no calendar RTC; the counter holds milliseconds since the
// Unix epoch once Set has been called.
package rtc

import (
	"time"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/powman"
	corehal "pkg.si-go.dev/chip/core/hal"
	corertc "pkg.si-go.dev/chip/core/hal/rtc"
)

// ClockSource selects the 1 kHz tick feeding the AON timer.
type ClockSource uint8

const (
	// XOSC derives the tick from the crystal: accurate, but stops when the
	// crystal is powered down.
	XOSC ClockSource = iota
	// LPOSC uses the ~32 kHz low-power oscillator: keeps running in low-power
	// states, but is only accurate to a few percent.
	LPOSC
)

// Config configures the AON timer clock.
type Config struct {
	Source ClockSource
}

// Rtc is the AON-timer clock.
type Rtc struct{}

// RTC is the single RP2350 AON-timer clock.
var (
	rtcInstance Rtc
	RTC         = &rtcInstance
)

var _ corertc.RTC = (*Rtc)(nil)

const (
	password = 0x5AFE << 16

	timerRun       = powman.RegisterTimerFieldRunMask
	timerUseXOSC   = powman.RegisterTimerFieldUsexoscMask
	timerUseLPOSC  = powman.RegisterTimerFieldUselposcMask
	timerUsingXOSC = powman.RegisterTimerFieldUsingxoscMask
	timerUsingLP   = powman.RegisterTimerFieldUsinglposcMask

	switchTimeoutUs = 10_000
)

// write stores v to a POWMAN register with the write password.
func write(reg unsafe.Pointer, v uint32) {
	volatile.StoreUint32((*uint32)(reg), password|v&0xFFFF)
}

func timerAlias(alias uintptr) *uint32 {
	return (*uint32)(unsafe.Add(unsafe.Pointer(&powman.Powman.Timer), alias))
}

func setTimerBits(bits uint32) {
	volatile.StoreUint32(timerAlias(rp2350.RegAliasSET), password|bits)
}

func clearTimerBits(bits uint32) {
	volatile.StoreUint32(timerAlias(rp2350.RegAliasCLR), password|bits)
}

func running() bool {
	return powman.Powman.Timer.Load()&timerRun != 0
}

// Configure selects the tick source. The count is preserved, and a running
// timer keeps running.
func (r *Rtc) Configure(cfg Config) error {
	p := powman.Powman
	wasRunning := running()
	clearTimerBits(timerRun)
	var using uint32
	switch cfg.Source {
	case XOSC:
		const khz = rp2350.XOSCFrequencyHz / 1000
		write(unsafe.Pointer(&p.Xoscfreqkhzint), khz)
		write(unsafe.Pointer(&p.Xoscfreqkhzfrac), 0)
		clearTimerBits(timerUseLPOSC)
		setTimerBits(timerUseXOSC)
		using = timerUsingXOSC
	case LPOSC:
		clearTimerBits(timerUseXOSC)
		setTimerBits(timerUseLPOSC)
		using = timerUsingLP
	default:
		return corehal.ErrInvalidParameter
	}
	if wasRunning {
		setTimerBits(timerRun)
		start := rp2350.Micros()
		for p.Timer.Load()&using == 0 {
			if rp2350.Micros()-start > switchTimeoutUs {
				return corehal.ErrTimeout
			}
		}
	}
	return nil
}

// Ready reports whether the timer is running, i.e. Set has been called since
// the AON domain last powered up.
func (r *Rtc) Ready() bool {
	return running()
}

// Millis returns the raw 64-bit millisecond count.
func (r *Rtc) Millis() uint64 {
	p := powman.Powman
	hi := p.Readtimeupper.Load()
	for {
		lo := p.Readtimelower.Load()
		next := p.Readtimeupper.Load()
		if next == hi {
			return uint64(hi)<<32 | uint64(lo)
		}
		hi = next
	}
}

// Now returns the current UTC time, or hal.ErrNotReady before Set.
func (r *Rtc) Now() (time.Time, error) {
	if !running() {
		return time.Time{}, corehal.ErrNotReady
	}
	ms := int64(r.Millis())
	return time.Unix(ms/1000, (ms%1000)*int64(time.Millisecond)).UTC(), nil
}

// Set loads t (truncated to milliseconds) and starts the timer, selecting
// the XOSC tick if Configure has not chosen a source. Times before the Unix
// epoch are rejected.
func (r *Rtc) Set(t time.Time) error {
	ms := t.UnixMilli()
	if ms < 0 {
		return corehal.ErrInvalidParameter
	}
	p := powman.Powman
	if p.Timer.Load()&(timerUseXOSC|timerUseLPOSC) == 0 {
		if err := r.Configure(Config{Source: XOSC}); err != nil {
			return err
		}
	}
	clearTimerBits(timerRun)
	write(unsafe.Pointer(&p.Settime15to0), uint32(ms))
	write(unsafe.Pointer(&p.Settime31to16), uint32(ms>>16))
	write(unsafe.Pointer(&p.Settime47to32), uint32(ms>>32))
	write(unsafe.Pointer(&p.Settime63to48), uint32(ms>>48))
	setTimerBits(timerRun)
	return nil
}
