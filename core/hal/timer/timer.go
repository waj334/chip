// Package timer defines the hardware counter and alarm contracts shared by
// platform timer implementations.
package timer

import "time"

// AlarmFunc is invoked with the timer tick at which an alarm is serviced.
type AlarmFunc = func(tick uint64)

// Counter is a free-running, monotonically increasing hardware tick counter.
type Counter interface {
	// Tick returns the current counter value. It never decreases.
	Tick() uint64

	// Resolution returns the duration of one tick.
	Resolution() time.Duration
}

// OneShot is a Counter that can arm a single replaceable callback at a target
// tick deadline without allocating. Arming replaces any pending alarm; a
// deadline already in the past fires as soon as possible.
type OneShot interface {
	Counter

	// SetOneShot arms fn to run in interrupt context once Tick() >= deadline.
	SetOneShot(deadline uint64, fn AlarmFunc)

	// CancelOneShot disarms the pending alarm, if any.
	CancelOneShot()
}

// Periodic is a hardware timer that invokes a callback at a fixed interval.
type Periodic interface {
	// StartPeriodic arms the timer to invoke fn in interrupt context every period.
	StartPeriodic(period time.Duration, fn func()) error

	// Stop halts the periodic timer and disarms its callback.
	Stop()
}
