package lx

import (
	"asm"
	"unsafe"
)

//sigo:extern __stack_top
var __stack_top byte

// StackTop returns the top of the boot stack defined by the linker script.
func StackTop() uintptr {
	return uintptr(unsafe.Pointer(&__stack_top))
}

// ExitHook, when set by a platform, is called with the program's exit status:
// 0 when main returns, the status passed to os.Exit, and 1 when the runtime
// aborts (e.g. an unrecovered panic). Platforms that run under a debugger or
// emulator use it to report the status to the host (see Semihosting.Exit). It
// must not return.
var ExitHook func(code int)

// platformExit implements os.Exit.
//
//sigo:export platformExit runtime.platformExit
func platformExit(code int) {
	DisableInterrupts()
	if ExitHook != nil {
		ExitHook(code)
	}
	halt()
}

// aborting is set by the first abort: an abort from the exit hook, or from
// anything it calls, stops the core instead of calling the hook again.
var aborting bool

//sigo:export abort runtime.abort
func abort() {
	DisableInterrupts()
	if ExitHook != nil && !aborting {
		aborting = true
		ExitHook(1)
	}
	halt()
}

// halt stops the core: waiti 15 masks every maskable interrupt.
func halt() {
	for {
		asm.Inline(`waiti 15`)
	}
}

//sigo:extern exec runtime.exec
func exec(args unsafe.Pointer, fn unsafe.Pointer)

// DisableInterrupts masks interrupts up to level 3 and returns the previous
// interrupt level: 0 when interrupts were enabled, nonzero when they were
// already masked (the Cortex-M PRIMASK convention the runtime relies on).
//
//sigo:export DisableInterrupts runtime.DisableInterrupts
func DisableInterrupts() uint32 {
	var ps uint32
	asm.Inline(`rsil {{ps}}, 3`, asm.Out(&ps))
	return ps & psIntLevelMask
}

// EnableInterrupts restores a state returned by DisableInterrupts; 0 unmasks
// interrupts. Unmasking outside a trap takes a context switch that gosched
// requested while they were masked.
//
//sigo:export EnableInterrupts runtime.EnableInterrupts
func EnableInterrupts(state uint32) {
	if state != 0 {
		setIntLevel(state)
		return
	}
	c := coreIndex()
	needSwitch := switchPending[c] != 0 && inTrap[c] == 0
	setIntLevel(0)
	if needSwitch {
		syscall()
	}
}

// setIntLevel sets PS.INTLEVEL, leaving the rest of PS alone.
func setIntLevel(level uint32) {
	ps := readPS()
	ps = ps&^psIntLevelMask | level&psIntLevelMask
	asm.Inline(`
		wsr {{ps}}, ps
		rsync
	`, asm.In(ps))
}

func readPS() (ps uint32) {
	asm.Inline(`rsr {{ps}}, ps`, asm.Out(&ps))
	return
}

// InterruptStatus returns nonzero while a trap is being handled.
//
//sigo:export InterruptStatus runtime.InterruptStatus
func InterruptStatus() uint32 {
	if readPS()&psIntLevelMask == 0 {
		return 0
	}
	return inTrap[coreIndex()]
}

//sigo:export InInterrupt runtime.InInterrupt
func InInterrupt() bool {
	return InterruptStatus() != 0
}

// InterruptState returns 0 when interrupts are enabled, nonzero when masked.
//
//sigo:export InterruptState runtime.InterruptState
func InterruptState() uint32 {
	return readPS() & psIntLevelMask
}

// PendingInterrupts returns the core interrupts that are pending and
// enabled.
func PendingInterrupts() uint32 {
	var pending, enabled uint32
	asm.Inline(`rsr {{pending}}, interrupt`, asm.Out(&pending))
	asm.Inline(`rsr {{enabled}}, intenable`, asm.Out(&enabled))
	return pending & enabled
}

// EnableCoreInterrupts sets bits in INTENABLE, the core's per-line
// interrupt enables.
func EnableCoreInterrupts(bits uint32) {
	state := DisableInterrupts()
	var v uint32
	asm.Inline(`rsr {{v}}, intenable`, asm.Out(&v))
	v |= bits
	asm.Inline(`
		wsr {{v}}, intenable
		rsync
	`, asm.In(v))
	setIntLevel(state)
}

// DisableCoreInterrupts clears bits in INTENABLE.
func DisableCoreInterrupts(bits uint32) {
	state := DisableInterrupts()
	var v uint32
	asm.Inline(`rsr {{v}}, intenable`, asm.Out(&v))
	v &^= bits
	asm.Inline(`
		wsr {{v}}, intenable
		rsync
	`, asm.In(v))
	setIntLevel(state)
}

// ClearCoreInterrupts acknowledges edge-triggered and software interrupts.
func ClearCoreInterrupts(bits uint32) {
	asm.Inline(`
		wsr {{bits}}, intclear
		rsync
	`, asm.In(bits))
}

// CycleCount returns CCOUNT, which counts core clock cycles.
func CycleCount() (v uint32) {
	asm.Inline(`rsr {{v}}, ccount`, asm.Out(&v))
	return
}

// SetCompare0 sets CCOMPARE0. Writing it also clears the timer 0 interrupt.
func SetCompare0(v uint32) {
	asm.Inline(`
		wsr {{v}}, ccompare0
		rsync
	`, asm.In(v))
}

// ArmCompare0 sets CCOMPARE0 to deadline and returns the deadline it set: a
// timer tick's next deadline. A deadline CCOUNT has passed, because ticks
// were missed with interrupts masked, moves to one period from now. So does
// one CCOUNT passes before the write takes effect, which under an emulator
// happens when the host deschedules the core in between: the comparator
// interrupts only as CCOUNT reaches it, and would otherwise stay silent
// until CCOUNT wraps (107 s at 40 MHz).
func ArmCompare0(deadline, period uint32) uint32 {
	for {
		if now := CycleCount(); int32(deadline-now) <= 0 {
			deadline = now + period
		}
		SetCompare0(deadline)
		if int32(deadline-CycleCount()) > 0 {
			return deadline
		}
	}
}

// WaitForInterrupt sleeps until an interrupt arrives, with interrupts
// enabled while it waits.
func WaitForInterrupt() {
	asm.Inline(`waiti 0`)
}

// MemoryBarrier orders memory accesses.
func MemoryBarrier() {
	asm.Inline(`memw`)
}
