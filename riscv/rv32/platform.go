package rv32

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
	for {
		WFI()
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
		WFI()
	}
}

//sigo:export currentStack runtime.currentStack
func currentStack() (ptr unsafe.Pointer) {
	asm.Inline(`mv {{ptr}}, sp`, asm.Out(&ptr))
	return
}

//sigo:extern exec runtime.exec
func exec(args unsafe.Pointer, fn unsafe.Pointer)

// DisableInterrupts masks interrupts and returns the previous state: 0 when
// they were enabled, nonzero when they were already masked (the Cortex-M
// PRIMASK convention the runtime relies on).
//
//sigo:export DisableInterrupts runtime.DisableInterrupts
//sigo:section .iram1
func DisableInterrupts() uint32 {
	var mstatus uint32
	asm.Inline(`csrrci {{mstatus}}, mstatus, 8`, asm.Out(&mstatus))
	return (mstatus & mstatusMIE) ^ mstatusMIE
}

// EnableInterrupts restores a state returned by DisableInterrupts; 0 unmasks
// interrupts. Unmasking from thread mode takes a context switch that gosched
// requested while they were masked.
//
//sigo:export EnableInterrupts runtime.EnableInterrupts
//sigo:section .iram1
func EnableInterrupts(state uint32) {
	if state != 0 {
		asm.Inline(`csrci mstatus, 8`)
		return
	}
	c := coreSlotIndex()
	needSwitch := switchPending[c] != 0 && inTrap[c] == 0
	asm.Inline(`csrsi mstatus, 8`)
	if needSwitch {
		ecall()
	}
}

// InterruptStatus returns nonzero while a trap is being handled.
//
//sigo:export InterruptStatus runtime.InterruptStatus
func InterruptStatus() uint32 {
	if csrMstatus()&mstatusMIE != 0 {
		return 0
	}
	return inTrap[coreSlotIndex()]
}

//sigo:export InInterrupt runtime.InInterrupt
func InInterrupt() bool {
	return InterruptStatus() != 0
}

// InterruptState returns 0 when interrupts are enabled, nonzero when masked.
//
//sigo:export InterruptState runtime.InterruptState
func InterruptState() uint32 {
	return (csrMstatus() & mstatusMIE) ^ mstatusMIE
}

func csrMstatus() (v uint32) {
	asm.Inline(`csrr {{v}}, mstatus`, asm.Out(&v))
	return
}

func csrMtval() (v uint32) {
	asm.Inline(`csrr {{v}}, mtval`, asm.Out(&v))
	return
}

func csrMhartid() (v uint32) {
	asm.Inline(`csrr {{v}}, mhartid`, asm.Out(&v))
	return
}

// SetMIE sets bits in the mie CSR (machine interrupt enable per source).
func SetMIE(bits uint32) {
	asm.Inline(`csrs mie, {{bits}}`, asm.In(bits))
}

// ClearMIE clears bits in the mie CSR.
func ClearMIE(bits uint32) {
	asm.Inline(`csrc mie, {{bits}}`, asm.In(bits))
}

// Machine interrupt enable bits (mie) and their mcause codes.
const (
	MIESoftware = 1 << 3  // MSIE, mcause code 3
	MIETimer    = 1 << 7  // MTIE, mcause code 7
	MIEExternal = 1 << 11 // MEIE, mcause code 11
)

func WFI() {
	asm.Inline(`wfi`)
}

// Fence orders memory accesses.
func Fence() {
	asm.Inline(`fence`)
}
