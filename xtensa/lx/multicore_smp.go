//go:build smp

package lx

import (
	"asm"
	"sync/atomic"
	"unsafe"
)

const (
	smpEnabled            = true
	lockIDLibc            = 1
	IPIReasonSched uint32 = 1
	IPIReasonSTW   uint32 = 2
)

//sigo:extern __stack_size
var __stack_size byte

//sigo:extern initSecondaryCoreRuntime runtime.initSecondaryCoreRuntime
func initSecondaryCoreRuntime()

//sigo:extern archSpinLock runtime.archSpinLock
func archSpinLock(id uint32)

//sigo:extern archSpinUnlock runtime.archSpinUnlock
func archSpinUnlock(id uint32)

//sigo:extern archWaitForEvent runtime.archWaitForEvent
func archWaitForEvent()

//sigo:extern runtimeHandleIPI runtime.handleIPI
func runtimeHandleIPI(reason uint32, savedPSP uintptr, savedMSP uintptr)

var (
	libcLockNest  [maxCores]uint32
	libcLockState [maxCores]uint32
)

// lx_coreRelease lets secondary cores waiting in the reset stub (start.S)
// start; see ReleaseSecondaryCores.
//
//sigo:export lx_coreRelease
var coreRelease uint32

// coreIndex returns the calling core's index, which start-up keeps in MISC0
// (start.S).
func coreIndex() (c uint32) {
	asm.Inline(`rsr {{c}}, misc0`, asm.Out(&c))
	return c & (maxCores - 1)
}

// CoreID returns the zero-based index of the calling core.
func CoreID() uint32 {
	return coreIndex()
}

func waitForEvent() {
	archWaitForEvent()
}

// StackSizePerCore returns the per-core boot stack size configured by the
// linker.
func StackSizePerCore() uintptr {
	return uintptr(unsafe.Pointer(&__stack_size))
}

// ReleaseSecondaryCores lets cores parked in the reset stub (start.S) enter
// the runtime. Platforms whose secondary cores start at the reset vector
// call it from startSecondaryCores.
func ReleaseSecondaryCores() {
	atomic.StoreUint32(&coreRelease, 1)
}

// HandleIPI must be called from the platform's cross-core interrupt handler
// (or the poll that stands in for one) after acknowledging it.
func HandleIPI(reason uint32) {
	runtimeHandleIPI(reason, trapFrames[coreIndex()], uintptr(currentStack()))
}

//sigo:extern currentStack runtime.currentStack
func currentStack() unsafe.Pointer

//sigo:export defaultArchCoreID runtime.archCoreID
//sigo:linkage defaultArchCoreID weak
func defaultArchCoreID() uint32 {
	return coreIndex()
}

// defaultArchWakeCore does nothing: platforms with a cross-core interrupt
// (or a polled mailbox) override runtime.archWakeCore.
//
//sigo:export defaultArchWakeCore runtime.archWakeCore
//sigo:linkage defaultArchWakeCore weak
func defaultArchWakeCore(core uint32, reason uint32) {}

// defaultArchWaitForEvent sleeps until an interrupt only when interrupts are
// enabled (the idle loop); inside masked stop-the-world spins it returns at
// once, as WAITI would unmask interrupts.
//
//sigo:export defaultArchWaitForEvent runtime.archWaitForEvent
//sigo:linkage defaultArchWaitForEvent weak
func defaultArchWaitForEvent() {
	if readPS()&psIntLevelMask == 0 {
		WaitForInterrupt()
	}
}

// defaultArchSendEvent does nothing: Xtensa has no cross-core event signal.
//
//sigo:export defaultArchSendEvent runtime.archSendEvent
//sigo:linkage defaultArchSendEvent weak
func defaultArchSendEvent() {}

// startSecondaryCores is overridden by SMP platforms to start the secondary
// cores once core 0 has run package initialization.
//
//sigo:export startSecondaryCores lx.startSecondaryCores
//sigo:linkage startSecondaryCores weak
func startSecondaryCores() {}

// secondaryCorePostInit is an optional per-core hook run on secondary cores
// before interrupts are enabled (e.g. per-core special registers).
//
//sigo:export secondaryCorePostInit lx.secondaryCorePostInit
//sigo:linkage secondaryCorePostInit weak
func secondaryCorePostInit() {}

// secondaryCoreStartTimer arms the local scheduler tick on secondary cores.
//
//sigo:export secondaryCoreStartTimer lx.secondaryCoreStartTimer
//sigo:linkage secondaryCoreStartTimer weak
func secondaryCoreStartTimer() {}

// entrySecondary is called from _lx_start_secondary (start.S) with the
// core's stack, VECBASE and register windows set.
//
//sigo:export entrySecondary _lx_entry_secondary
//sigo:required entrySecondary
func entrySecondary() {
	DisableInterrupts()

	secondaryCorePostInit()
	initSecondaryCoreRuntime()
	secondaryCoreStartTimer()

	EnableInterrupts(0)
	gosched()

	for {
		waitForEvent()
		gosched()
	}
}

func libcLockAcquire() {
	state := DisableInterrupts()
	c := coreIndex()
	if libcLockNest[c] == 0 {
		archSpinLock(lockIDLibc)
		libcLockState[c] = state
	}
	libcLockNest[c]++
}

func libcLockRelease() {
	c := coreIndex()
	libcLockNest[c]--
	if libcLockNest[c] == 0 {
		state := libcLockState[c]
		archSpinUnlock(lockIDLibc)
		EnableInterrupts(state)
	}
}
