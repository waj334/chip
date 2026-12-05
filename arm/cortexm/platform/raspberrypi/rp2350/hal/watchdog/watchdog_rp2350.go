//go:build rp2350

// Package watchdog drives the RP2350 watchdog timer.
//
// The watchdog counts down in 1 µs ticks (the tick generator is set up at
// startup); when it reaches zero the chip resets everything except the
// oscillators. Scratch registers 0..3 survive that reset; 4..7 are reserved
// for the bootrom's reboot handling.
package watchdog

import (
	"time"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/psm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/watchdog"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// MaxTimeout is the longest supported timeout (a 24-bit count of 1 µs ticks).
const MaxTimeout = time.Duration(watchdog.RegisterCtrlFieldTimeMask) * time.Microsecond

// NumScratch is the number of scratch registers available to applications.
const NumScratch = 4

// Reason is why the chip last reset.
type Reason uint8

const (
	ReasonOther   Reason = iota // power-on, RUN pin, debugger or bootrom reboot
	ReasonTimeout               // the watchdog expired
	ReasonForced                // Reboot (watchdog trigger)
)

const (
	ctrlEnable    = watchdog.RegisterCtrlFieldEnableMask
	ctrlTrigger   = watchdog.RegisterCtrlFieldTriggerMask
	ctrlPauseDbg0 = watchdog.RegisterCtrlFieldPausedbg0Mask
	ctrlPauseDbg1 = watchdog.RegisterCtrlFieldPausedbg1Mask
	ctrlPauseJTAG = watchdog.RegisterCtrlFieldPausejtagMask

	keepOscillators = psm.RegisterWdselFieldRoscMask | psm.RegisterWdselFieldXoscMask
	allBlocks       = 0x01FFFFFF
)

var load uint32

// Configure sets the timeout without starting the watchdog. With
// pauseOnDebug the countdown stops while a debugger halts either core.
func Configure(timeout time.Duration, pauseOnDebug bool) error {
	if timeout <= 0 || timeout > MaxTimeout {
		return corehal.ErrInvalidParameter
	}
	w := watchdog.Watchdog
	ctrl := w.Ctrl.Load() &^ (ctrlEnable | ctrlPauseDbg0 | ctrlPauseDbg1 | ctrlPauseJTAG)
	if pauseOnDebug {
		ctrl |= ctrlPauseDbg0 | ctrlPauseDbg1 | ctrlPauseJTAG
	}
	w.Ctrl.Store(ctrl)
	// Reset every block except the oscillators when the watchdog fires.
	psm.Psm.Wdsel.Store(allBlocks &^ keepOscillators)
	load = uint32(timeout / time.Microsecond)
	w.Load.Store(load)
	return nil
}

// Start reloads and enables the watchdog.
func Start() {
	w := watchdog.Watchdog
	w.Load.Store(load)
	w.Ctrl.Store(w.Ctrl.Load() | ctrlEnable)
}

// Stop disables the watchdog.
func Stop() {
	w := watchdog.Watchdog
	w.Ctrl.Store(w.Ctrl.Load() &^ ctrlEnable)
}

// Feed reloads the countdown.
func Feed() {
	watchdog.Watchdog.Load.Store(load)
}

// Remaining returns the time left before the watchdog fires.
func Remaining() time.Duration {
	return time.Duration(watchdog.Watchdog.Ctrl.Load()&watchdog.RegisterCtrlFieldTimeMask) * time.Microsecond
}

// Reboot resets the chip through the watchdog immediately.
func Reboot() {
	psm.Psm.Wdsel.Store(allBlocks &^ keepOscillators)
	w := watchdog.Watchdog
	w.Ctrl.Store(w.Ctrl.Load() | ctrlTrigger)
	for {
	}
}

// LastReason reports whether the last reset came from the watchdog.
func LastReason() Reason {
	r := watchdog.Watchdog.Reason.Load()
	switch {
	case r&watchdog.RegisterReasonFieldForceMask != 0:
		return ReasonForced
	case r&watchdog.RegisterReasonFieldTimerMask != 0:
		return ReasonTimeout
	}
	return ReasonOther
}

func scratch(i int) *watchdog.RegisterScratch0Type {
	w := watchdog.Watchdog
	switch i {
	case 1:
		return (*watchdog.RegisterScratch0Type)(&w.Scratch1)
	case 2:
		return (*watchdog.RegisterScratch0Type)(&w.Scratch2)
	case 3:
		return (*watchdog.RegisterScratch0Type)(&w.Scratch3)
	}
	return &w.Scratch0
}

// ReadScratch returns scratch register i (0..3).
func ReadScratch(i int) (uint32, error) {
	if i < 0 || i >= NumScratch {
		return 0, corehal.ErrInvalidParameter
	}
	return scratch(i).Load(), nil
}

// WriteScratch sets scratch register i (0..3), which survives a watchdog reset.
func WriteScratch(i int, v uint32) error {
	if i < 0 || i >= NumScratch {
		return corehal.ErrInvalidParameter
	}
	scratch(i).Store(v)
	return nil
}
