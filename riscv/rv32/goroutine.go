package rv32

import (
	"asm"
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

func printHex(v uintptr) {
	const hex = "0123456789abcdef"
	print("0x")
	for shift := 28; shift >= 0; shift -= 4 {
		c := (v >> uint(shift)) & 0xf
		print(hex[c : c+1])
	}
}

func (f *trapFrame) Dump() {
	print("mepc=")
	printHex(f.MEPC)
	print(" mstatus=")
	printHex(f.MSTATUS)
	print(" ra=")
	printHex(f.RA)
	print("\na0=")
	printHex(f.A0)
	print(" a1=")
	printHex(f.A1)
	print(" a2=")
	printHex(f.A2)
	print(" a3=")
	printHex(f.A3)
	print("\ns0=")
	printHex(f.S0)
	print(" s1=")
	printHex(f.S1)
	print(" t0=")
	printHex(f.T0)
	print(" t1=")
	printHex(f.T1)
	print("\n")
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
	print("unhandled interrupt ", code, "\n")
	abort()
}

func fault(cause uint32, frame *trapFrame) {
	allowAllocFromInterrupt = false
	print("fault: mcause=", cause, " mtval=")
	printHex(uintptr(csrMtval()))
	print("\n")
	frame.Dump()
	abort()
}

//go:extern runtime.allowAllocFromInterrupt
var allowAllocFromInterrupt = false
