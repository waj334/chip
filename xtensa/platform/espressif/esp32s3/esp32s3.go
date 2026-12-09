//go:build esp32s3

package esp32s3

import (
	"pkg.si-go.dev/chip/xtensa/lx"
)

// Core interrupt lines the runtime uses. Both are level 1, which reaches
// lx through the user exception vector.
const (
	// timer0Interrupt is CCOMPARE0's line: each core's scheduler tick.
	timer0Interrupt = 6
	// ipiInterrupt is the external line the interrupt matrix routes each
	// core's FROM_CPU_INTR source to (smp.go).
	ipiInterrupt = 2
)

// ticksPerMillis is CCOUNT's rate in cycles per millisecond, set once core
// 0's globals are valid.
var ticksPerMillis uint32

// nextTick holds each core's next CCOMPARE0 deadline: every core has its
// own CCOUNT and timer.
var nextTick [2]uint32

//sigo:export _preinit
func preinit() {
	disableWatchdogs()
	mapPSRAM()
}

//sigo:export _postinit
func postinit() {
	ticksPerMillis = cpuFrequency() / 1000
}

// init sets up standard output. It runs as package initialization, after
// the heap is ready: the exit hook may allocate.
func init() {
	initConsole()
}

// startCoreTimer arms the calling core's 1 ms tick.
func startCoreTimer() {
	c := lx.CoreID()
	nextTick[c] = lx.CycleCount() + ticksPerMillis
	lx.SetCompare0(nextTick[c])
	lx.EnableCoreInterrupts(1 << timer0Interrupt)
}

//sigo:export _lx_start_timer
func startTimer() {
	startCoreTimer()
	startIPI()
}

//sigo:export _lx_interrupt
func interrupt() {
	c := lx.CoreID()
	pending := lx.PendingInterrupts()
	if pending&(1<<ipiInterrupt) != 0 {
		handleIPI(c)
		pending &^= 1 << ipiInterrupt
	}
	if pending&(1<<timer0Interrupt) != 0 {
		nextTick[c] += ticksPerMillis
		if now := lx.CycleCount(); int32(nextTick[c]-now) <= 0 {
			// Skip ticks missed while interrupts were masked.
			nextTick[c] = now + ticksPerMillis
		}
		// Writing CCOMPARE0 also clears the interrupt.
		lx.SetCompare0(nextTick[c])
		if c == 0 {
			// Core 0 keeps time.
			lx.Tick()
		} else {
			lx.Preempt()
		}
		pending &^= 1 << timer0Interrupt
	}
	if pending != 0 {
		lx.DisableCoreInterrupts(pending)
	}
}
