// Package cycles defines the CPU cycle counter contract shared by
// architecture implementations: the Cortex-M DWT CYCCNT
// (cortexm.DWT) and the Xtensa CCOUNT (lx.CCOUNT).
package cycles

// Counter is a free-running count of core clock cycles, for timing code. It
// counts at the core clock, which the implementation does not know: callers
// supply the frequency to convert cycles to time.
type Counter interface {
	// Start starts the counter, or starts it again if something stopped it
	// (on Cortex-M, a debug probe disconnecting can clear DEMCR.TRCENA). It
	// does not reset the count, so calling it before every measurement is
	// cheap and safe. It returns hal.ErrNotSupported if the core has no
	// cycle counter.
	Start() error

	// Cycles returns the cycle count. It wraps at 2^32: measure intervals by
	// unsigned subtraction, which is exact for intervals shorter than 2^32
	// cycles (about 8.9 s at 480 MHz).
	Cycles() uint32
}
