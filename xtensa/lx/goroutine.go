package lx

import (
	"asm"
	"nonstandard"
	"unsafe"
)

const stackCanary = 0xA55AA55A
const stackGuardWords = 16

// stackAlignment is the Xtensa windowed ABI's stack alignment.
const stackAlignment = uintptr(16)

// PS (processor state) fields.
const (
	psIntLevelMask = 0xF
	psEXCM         = 1 << 4
	psUM           = 1 << 5
	psCallInc4     = 1 << 16 // PS.CALLINC = 1: as if reached by call4
	psWOE          = 1 << 18
)

// handlerIntLevel is the interrupt level DisableInterrupts and the trap
// handler run at: it masks every interrupt the runtime uses (levels 1-3,
// XCHAL_EXCM_LEVEL on ESP32 cores).
const handlerIntLevel = 3

// EXCCAUSE values.
const (
	excCauseIllegal    = 0
	excCauseSyscall    = 1
	excCauseLevel1     = 4
	syscallInstruction = 3 // bytes
)

// trapFrame is the context vectors.S saves below the interrupted stack
// pointer. Keep the layout in sync with the FRAME_* offsets in vectors.S.
type trapFrame struct {
	PC, PS             uintptr
	A                  [16]uintptr
	SAR                uintptr
	EXCCAUSE, EXCVADDR uintptr
	LBEG, LEND, LCOUNT uintptr
	SCOMPARE1          uintptr
	BR                 uintptr
	ACCLO, ACCHI       uintptr
	FCR, FSR           uintptr
	F                  [16]uintptr
	_                  [14]uintptr // pad to FRAME_SIZE (240)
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
	print("pc=")
	printHex(f.PC)
	print(" ps=")
	printHex(f.PS)
	print(" exccause=", f.EXCCAUSE, " excvaddr=")
	printHex(f.EXCVADDR)
	for i := range f.A {
		if i%4 == 0 {
			print("\n")
		} else {
			print(" ")
		}
		print("a", i, "=")
		printHex(f.A[i])
	}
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

// maxCores bounds the per-core trap state (the runtime's own limit).
const maxCores = 4

// lx_inTrap[core] is 1 while that core is handling a trap (set and cleared
// by vectors.S).
//
//sigo:export lx_inTrap
var inTrap [maxCores]uint32

// lx_switchPending[core] asks vectors.S to run the scheduler before that
// core returns from its trap.
//
//sigo:export lx_switchPending
var switchPending [maxCores]uint32

// lx_trapFrame[core] is the frame of the context that core's current trap
// interrupted (stored by vectors.S).
//
//sigo:export lx_trapFrame
var trapFrames [maxCores]uintptr

// initGoroutine builds a new goroutine's first trap frame at the top of its
// stack, so the first switch into it "returns" to the start of
// startGoroutine(g) with interrupts enabled. The frame's window is a call4
// caller: startGoroutine's entry instruction rotates past it, so its a6
// becomes startGoroutine's first argument, and its a1 is the stack pointer
// that entry allocates startGoroutine's frame below. The frame memory is
// dead once the goroutine runs.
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
	if stackEnd < stackBase+trapFrameSize+stackGuardWords*4+256 {
		panic("goroutine stack too small")
	}

	frame := (*trapFrame)(unsafe.Pointer(stackEnd - trapFrameSize))
	*frame = trapFrame{}
	frame.PC = uintptr(nonstandard.PointerOf(startGoroutine))
	frame.PS = psUM | psWOE | psCallInc4 | psEXCM
	frame.A[0] = 0 // ends backtraces
	frame.A[1] = uintptr(unsafe.Pointer(frame))
	frame.A[6] = uintptr(gptr)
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
// once interrupts are enabled: immediately through a syscall from a
// goroutine with interrupts enabled, at the end of the current trap from a
// handler, or when EnableInterrupts unmasks them.
//
//go:export gosched runtime.gosched
func gosched() {
	state := DisableInterrupts()
	c := coreIndex()
	switchPending[c] = 1
	canYieldNow := state == 0 && inTrap[c] == 0
	setIntLevel(state)
	if canYieldNow {
		syscall()
	}
}

func syscall() {
	asm.Inline(`syscall`)
}

// trap handles every level-1 exception and interrupt after vectors.S saved
// the interrupted context.
//
//sigo:export lx_trap
func trap(cause uint32, frame *trapFrame) {
	switch cause {
	case excCauseSyscall:
		// gosched; switchPending is already set.
		frame.PC += syscallInstruction
	case excCauseLevel1:
		platformInterrupt()
	default:
		fault(cause, frame)
	}
}

// platformInterrupt handles a level-1 interrupt: the platform reads the
// pending lines (INTERRUPT & INTENABLE) and clears or services them.
// Platforms override it.
//
//sigo:export _lx_interrupt
//sigo:linkage weak
func platformInterrupt() {
	print("unhandled interrupt ")
	printHex(uintptr(PendingInterrupts()))
	print("\n")
	abort()
}

func fault(cause uint32, frame *trapFrame) {
	allowAllocFromInterrupt = false
	print("fault: exccause=", cause, "\n")
	frame.Dump()
	abort()
}

//go:extern runtime.allowAllocFromInterrupt
var allowAllocFromInterrupt = false
