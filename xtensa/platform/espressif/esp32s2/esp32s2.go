//go:build esp32s2

package esp32s2

import (
	"pkg.si-go.dev/chip/xtensa/lx"
)

// timer0Interrupt is CCOMPARE0's core line, level 1, which reaches lx
// through the user exception vector: the scheduler tick. deviceInterrupt
// (interrupts.go) carries every peripheral source.
const timer0Interrupt = 6

// ticksPerMillis is CCOUNT's rate in cycles per millisecond, set once the
// globals are valid.
var ticksPerMillis uint32

// nextTick holds the next CCOMPARE0 deadline.
var nextTick uint32

//sigo:export _preinit
func preinit() {
	disableWatchdogs()
	startSystimer()
}

//sigo:export _postinit
func postinit() {
	raiseCPUClock()
	ticksPerMillis = cpuFrequency() / 1000
	initPSRAM()
}

// init sets up standard output. It runs as package initialization, after
// the heap is ready: the exit hook may allocate.
func init() {
	lx.Controller = intmatrix{}
	initConsole()
}

//sigo:export _lx_start_timer
func startTimer() {
	nextTick = lx.CycleCount() + ticksPerMillis
	lx.SetCompare0(nextTick)
	lx.EnableCoreInterrupts(1 << timer0Interrupt)
	startDeviceInterrupts()
}

//sigo:export _lx_interrupt
func interrupt() {
	pending := lx.PendingInterrupts()
	if pending&(1<<deviceInterrupt) != 0 {
		dispatchDeviceInterrupts()
		pending &^= 1 << deviceInterrupt
	}
	if pending&(1<<timer0Interrupt) != 0 {
		nextTick += ticksPerMillis
		if now := lx.CycleCount(); int32(nextTick-now) <= 0 {
			// Skip ticks missed while interrupts were masked.
			nextTick = now + ticksPerMillis
		}
		// Writing CCOMPARE0 also clears the interrupt.
		lx.SetCompare0(nextTick)
		lx.Tick()
		pending &^= 1 << timer0Interrupt
	}
	if pending != 0 {
		lx.DisableCoreInterrupts(pending)
	}
}
