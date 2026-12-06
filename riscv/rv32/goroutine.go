package rv32

import (
	"asm"
	"fmt"
	"nonstandard"
	"unsafe"
)

const stackCanary = 0xA55AA55A
const stackGuardWords = 16

// stackAlignment is the RISC-V psABI stack alignment.
const stackAlignment = uintptr(16)

// mstatus bits.
const (
	mstatusMIE  = 1 << 3
	mstatusMPIE = 1 << 7
	mstatusMPPM = 3 << 11 // MPP = machine mode
)

// mcause values.
const (
	mcauseInterrupt   = 1 << 31
	mcauseECallM      = 11
	mcauseBreakpoint  = 3
	mcauseCodeMask    = 0x7FFF_FFFF
	ecallInstructionN = 4 // ecall is never compressed
)

// trapFrame is the context trap.S saves on the interrupted stack. Keep the
// layout in sync with trap.S (FRAME_SIZE, FRAME_MEPC, FRAME_MSTATUS).
type trapFrame struct {
	RA                                 uintptr
	T0, T1, T2                         uintptr
	S0, S1                             uintptr
	A0, A1, A2, A3, A4, A5, A6, A7     uintptr
	S2, S3, S4, S5, S6, S7, S8, S9     uintptr
	S10, S11                           uintptr
	T3, T4, T5, T6                     uintptr
	MEPC, MSTATUS                      uintptr
	_                                  [2]uintptr // pad to 16-byte alignment
}

const trapFrameSize = unsafe.Sizeof(trapFrame{})

func (f *trapFrame) Dump() {
	fmt.Printf("mepc=%#x mstatus=%#x ra=%#x\n", f.MEPC, f.MSTATUS, f.RA)
	fmt.Printf("a0=%#x a1=%#x a2=%#x a3=%#x\n", f.A0, f.A1, f.A2, f.A3)
	fmt.Printf("a4=%#x a5=%#x a6=%#x a7=%#x\n", f.A4, f.A5, f.A6, f.A7)
	fmt.Printf("t0=%#x t1=%#x t2=%#x s0=%#x s1=%#x\n", f.T0, f.T1, f.T2, f.S0, f.S1)
}

//go:extern removeGoroutine runtime.removeGoroutine
func removeGoroutine(unsafe.Pointer)

// _goroutine mirrors the head of runtime.goroutine.
type _goroutine struct {
	stackTop unsafe.Pointer
	fn       struct {
		ptr       unsafe.Pointer
		args      unsafe.Pointer
		stackSize uintptr
	}
	stack unsafe.Pointer
}

const maxTrapCores = 4

// rv32_inTrap[c] is 1 while core c is handling a trap (set and cleared by
// trap.S).
//
//sigo:export rv32_inTrap
var inTrap [maxTrapCores]uint32

// rv32_switchPending[c] asks trap.S on core c to run the scheduler before
// returning.
//
//sigo:export rv32_switchPending
var switchPending [maxTrapCores]uint32

// rv32_trapFrameSP[c] records the interrupted goroutine's saved trapFrame SP
// on core c so GC stop-the-world IPIs can scan all spilled registers.
//
//sigo:export rv32_trapFrameSP
var trapFrameSP [maxTrapCores]uintptr

// initGoroutine builds a new goroutine's first trap frame at the top of its
// stack, so the first switch into it "returns" to startGoroutine(g) in
// machine mode with interrupts enabled.
//
//go:export initGoroutine runtime.initGoroutine
func initGoroutine(gptr unsafe.Pointer) {
	g := (*_goroutine)(gptr)

	guard := unsafe.Slice((*uintptr)(g.stack), stackGuardWords)
	for i := range guard {
		guard[i] = uintptr(stackCanary)
	}

	stackBase := uintptr(g.stackTop)
	stackEnd := (stackBase + g.fn.stackSize) &^ (stackAlignment - 1)
	if stackEnd < stackBase+trapFrameSize+stackGuardWords*4 {
		panic("goroutine stack too small")
	}

	frame := (*trapFrame)(unsafe.Pointer(stackEnd - trapFrameSize))
	*frame = trapFrame{}
	frame.A0 = uintptr(gptr)
	frame.MEPC = uintptr(nonstandard.PointerOf(startGoroutine))
	frame.MSTATUS = mstatusMPPM | mstatusMPIE
	g.stackTop = unsafe.Pointer(frame)
}

//go:export align runtime.alignStack
func align(n uintptr) uintptr {
	return (n + stackAlignment - 1) &^ (stackAlignment - 1)
}

//sigo:export startGoroutine
//sigo:attribute startGoroutine noreturn
func startGoroutine(g *_goroutine) {
	exec(g.fn.args, g.fn.ptr)
	removeGoroutine(unsafe.Pointer(g))
	for {
		gosched()
	}
}

// gosched requests a context switch. Like PendSV on Cortex-M, it is taken
// once interrupts are enabled: immediately through ecall from thread mode
// with interrupts enabled, at the end of the current trap from a handler,
// or when EnableInterrupts unmasks them.
//
//go:export gosched runtime.gosched
func gosched() {
	state := DisableInterrupts()
	c := coreSlotIndex()
	switchPending[c] = 1
	canYieldNow := state == 0 && inTrap[c] == 0
	if state == 0 {
		asm.Inline(`csrsi mstatus, 8`)
	}
	if canYieldNow {
		ecall()
	}
}

func ecall() {
	asm.Inline(`ecall`)
}

// trap handles every trap after trap.S saved the interrupted context.
//
//sigo:export rv32_trap
//sigo:section .iram1
func trap(cause uint32, frame *trapFrame) {
	if cause&mcauseInterrupt != 0 {
		platformInterrupt(cause & mcauseCodeMask)
		return
	}
	switch cause {
	case mcauseECallM:
		// gosched; switchPending is already set.
		frame.MEPC += ecallInstructionN
	default:
		fault(cause, frame)
	}
}

// platformInterrupt handles the interrupt with this mcause code (7 for the
// machine timer, 11 for the external interrupt line, or a platform's local
// interrupt number). Platforms override it.
//
//sigo:export _rv32_interrupt
//sigo:linkage weak
func platformInterrupt(code uint32) {
	fmt.Printf("unhandled interrupt %d\n", code)
	abort()
}

func fault(cause uint32, frame *trapFrame) {
	allowAllocFromInterrupt = false
	fmt.Printf("fault: mcause=%d mepc=%#x mtval=%#x\n", cause, frame.MEPC, csrMtval())
	frame.Dump()
	abort()
}

//go:extern runtime.allowAllocFromInterrupt
var allowAllocFromInterrupt = false
