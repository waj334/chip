package cortexm

import (
	"asm"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
)

//sigo:extern __stack_top
var __stack_top byte

// StackTop returns the top-of-SRAM stack boundary address defined by the linker script.
func StackTop() uintptr {
	return uintptr(unsafe.Pointer(&__stack_top))
}

// SystemReset triggers a Cortex-M system reset via SCB.AIRCR.SYSRESETREQ.
func SystemReset() {
	DisableInterrupts()
	DSB()
	scb.Scb.Aircr.Store(0x05FA0004)
	DSB()
	for {
		asm.Inline(`nop`)
	}
}

// ExitHook, when set by a platform, is called with the program's exit status:
// 0 when main returns, the status passed to os.Exit, and 1 when the runtime
// aborts (e.g. an unrecovered panic). Platforms that run under a debugger or
// emulator use it to report the status to the host (see Semihosting.Exit). It
// must not return.
var ExitHook func(code int)

// platformExit implements os.Exit: it reports code through ExitHook, if a
// platform set one, and otherwise halts.
//
//sigo:export platformExit runtime.platformExit
func platformExit(code int) {
	DisableInterrupts()
	if ExitHook != nil {
		ExitHook(code)
	}
	for {
		asm.Inline(`wfi`)
	}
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
	for {
		asm.Inline(`wfi`)
	}
}

//sigo:export currentStack runtime.currentStack
func currentStack() (ptr unsafe.Pointer) {
	asm.Inline(`mrs {{ptr}}, psp`, asm.Out(&ptr))
	return
}

func setCurrentStack(ptr unsafe.Pointer) {
	asm.Inline(`msr psp, {{ptr}}`, asm.In(ptr))
}

//sigo:extern exec runtime.exec
func exec(args unsafe.Pointer, fn unsafe.Pointer)

//sigo:export EnableInterrupts runtime.EnableInterrupts
func EnableInterrupts(state uint32) {
	asm.Inline(`
		msr PRIMASK, {{state}}
	`, asm.In(state))
}

//sigo:export DisableInterrupts runtime.DisableInterrupts
func DisableInterrupts() (state uint32) {
	asm.Inline(`
		mrs {{state}}, PRIMASK
		cpsid i
	`, asm.Out(&state))
	return
}

//sigo:export InterruptStatus runtime.InterruptStatus
func InterruptStatus() (state uint32) {
	asm.Inline(`
		mrs {{state}}, IPSR
	`, asm.Out(&state))
	return
}

//sigo:export InInterrupt runtime.InInterrupt
func InInterrupt() bool {
	return InterruptStatus() != 0
}

//sigo:export InterruptState runtime.InterruptState
func InterruptState() (state uint32) {
	asm.Inline(`
		mrs {{state}}, PRIMASK
	`, asm.Out(&state))
	return
}

func ISB() {
	asm.Inline(`isb 0xF`)
}

func DSB() {
	asm.Inline(`dsb 0xF`)
}

func DMB() {
	asm.Inline(`dmb 0xF`)
}

func WFE() {
	asm.Inline(`wfe`)
}

func SEV() {
	asm.Inline(`sev`)
}

func WFI() {
	asm.Inline(`wfi`)
}
