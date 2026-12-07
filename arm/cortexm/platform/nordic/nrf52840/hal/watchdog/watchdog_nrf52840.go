//go:build nrf52840

// Package watchdog drives the nRF52840 32.768 kHz hardware watchdog timer (WDT).
package watchdog

import (
	"time"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/power"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/wdt"
	corehal "pkg.si-go.dev/chip/core/hal"
)

const (
	// ReloadMagic is the value written to RR[n] to feed the nRF52840 WDT.
	ReloadMagic uint32 = 0x6E524635

	// MaxTimeout is 2^32 / 32768 Hz (~36.4 hours).
	MaxTimeout = (time.Duration(0xFFFF_FFFF) * time.Second) / nrf52840.LFCLKFrequencyHz
)

// Reason reports why the nRF52840 last reset.
type Reason uint8

const (
	ReasonOther   Reason = iota // power-on, brown-out, or external reset pin
	ReasonTimeout               // hardware watchdog expired (POWER.RESETREAS.DOG)
	ReasonSoft                  // Cortex-M SYSRESETREQ (POWER.RESETREAS.SREQ)
)

// Configure sets the watchdog timeout (using reload register RR0) before Start.
// Note that on nRF52840, once Start is called, WDT cannot be stopped or
// reconfigured without a chip reset.
func Configure(timeout time.Duration, pauseOnDebug bool) error {
	if timeout <= time.Millisecond || timeout > MaxTimeout {
		return corehal.ErrInvalidParameter
	}
	if Running() {
		return corehal.ErrBusy
	}
	ticks := (uint64(timeout) * nrf52840.LFCLKFrequencyHz) / uint64(time.Second)
	if ticks < 15 {
		ticks = 15
	}
	if ticks > 0xFFFF_FFFF {
		ticks = 0xFFFF_FFFF
	}

	// CONFIG: bit 0 = SLEEP (1 = run while CPU sleeps), bit 3 = HALT (0 = pause on debug halt).
	cfg := uint32(1)
	if !pauseOnDebug {
		cfg |= 1 << 3
	}
	wdt.Wdt.Config.Store(cfg)
	wdt.Wdt.Crv.Store(uint32(ticks))
	wdt.Wdt.Rren.Store(1 << 0) // Enable RR0
	return nil
}

// Start activates the hardware watchdog timer.
func Start() {
	wdt.Wdt.Tasksstart.Store(1)
	Feed()
}

// Feed reloads the watchdog countdown via RR0.
func Feed() {
	wdt.Wdt.Rr[0].Store(ReloadMagic)
}

// Running reports whether the watchdog timer has been started.
func Running() bool {
	return wdt.Wdt.Runstatus.Load()&1 != 0
}

// LastReason reads and clears POWER.RESETREAS to report the last reset cause.
func LastReason() Reason {
	reas := power.Power.Resetreas.Load()
	if reas != 0 {
		power.Power.Resetreas.Store(reas) // write 1s to clear
	}
	switch {
	case reas&(1<<1) != 0: // DOG
		return ReasonTimeout
	case reas&(1<<2) != 0: // SREQ
		return ReasonSoft
	default:
		return ReasonOther
	}
}
