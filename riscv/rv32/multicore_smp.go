//go:build smp

package rv32

import "unsafe"

const (
	smpEnabled             = true
	maxSMPCores            = 4
	lockIDLibc             = 1
	IPIReasonSched uint32  = 1
	IPIReasonSTW   uint32  = 2
)

//sigo:extern __stack_size
var __stack_size byte

//sigo:extern initSecondaryCoreRuntime runtime.initSecondaryCoreRuntime
func initSecondaryCoreRuntime()

//sigo:extern archSpinLock runtime.archSpinLock
func archSpinLock(id uint32)

//sigo:extern archSpinUnlock runtime.archSpinUnlock
func archSpinUnlock(id uint32)

//sigo:extern archCoreID runtime.archCoreID
func archCoreID() uint32

//sigo:extern archWaitForEvent runtime.archWaitForEvent
func archWaitForEvent()

//sigo:extern archSendEvent runtime.archSendEvent
func archSendEvent()

//sigo:extern runtimeHandleIPI runtime.handleIPI
func runtimeHandleIPI(reason uint32, savedPSP uintptr, savedMSP uintptr)

var (
	libcLockNest   [maxSMPCores]uint32
	libcLockState  [maxSMPCores]uint32
)

// CoreID returns the zero-based hardware core index of the calling hart.
func CoreID() uint32 {
	return archCoreID()
}

func coreSlotIndex() uint32 {
	return csrMhartid() & (maxSMPCores - 1)
}

func waitForEvent() {
	archWaitForEvent()
}

// StackSizePerCore returns the per-core boot stack size configured by the linker.
func StackSizePerCore() uintptr {
	return uintptr(unsafe.Pointer(&__stack_size))
}

// SecondaryCoreStackTop computes the initial boot stack top for secondary hart c (c >= 1).
func SecondaryCoreStackTop(core uint32) uintptr {
	return StackTop() - uintptr(core)*StackSizePerCore()
}

// HandleIPI must be called from the platform's cross-core doorbell/software ISR
// after clearing the hardware interrupt pending status.
func HandleIPI(reason uint32) {
	c := coreSlotIndex()
	runtimeHandleIPI(reason, trapFrameSP[c], uintptr(currentStack()))
}

// defaultArchCoreID reads mhartid when a platform does not override runtime.archCoreID.
//
//sigo:export defaultArchCoreID runtime.archCoreID
//sigo:linkage defaultArchCoreID weak
func defaultArchCoreID() uint32 {
	return csrMhartid()
}

// defaultArchWakeCore provides a weak fallback when a platform does not override
// runtime.archWakeCore.
//
//sigo:export defaultArchWakeCore runtime.archWakeCore
//sigo:linkage defaultArchWakeCore weak
func defaultArchWakeCore(core uint32, reason uint32) {
	archSendEvent()
}

// defaultArchWaitForEvent executes WFI only when machine interrupts are enabled
// (idle loop); inside masked STW IPI spin loops, platforms with event latches
// (e.g. RP2350 Hazard3 h3.block) override this symbol.
//
//sigo:export defaultArchWaitForEvent runtime.archWaitForEvent
//sigo:linkage defaultArchWaitForEvent weak
func defaultArchWaitForEvent() {
	if csrMstatus()&mstatusMIE != 0 {
		WFI()
	}
}

//sigo:export archIdleWait runtime.archIdleWait
func archIdleWait(savedState uint32) {
	WFI()
	EnableInterrupts(savedState)
}

// defaultArchSendEvent is a no-op on generic RV32 cores without cross-hart event
// instructions; platforms such as RP2350 Hazard3 override it with h3.unblock.
//
//sigo:export defaultArchSendEvent runtime.archSendEvent
//sigo:linkage defaultArchSendEvent weak
func defaultArchSendEvent() {}

// startSecondaryCores is overridden by SMP platforms to release secondary harts
// into _rv32_start_secondary after Core 0 completes package init().
//
//sigo:export startSecondaryCores rv32.startSecondaryCores
//sigo:linkage startSecondaryCores weak
func startSecondaryCores() {}

// secondaryCorePostInit is an optional per-hart hook invoked on secondary harts
// before interrupts are enabled (e.g. to configure local interrupt CSRs).
//
//sigo:export secondaryCorePostInit rv32.secondaryCorePostInit
//sigo:linkage secondaryCorePostInit weak
func secondaryCorePostInit() {}

// secondaryCoreStartTimer arms the local scheduler tick on secondary harts.
//
//sigo:export secondaryCoreStartTimer rv32.secondaryCoreStartTimer
//sigo:linkage secondaryCoreStartTimer weak
func secondaryCoreStartTimer() {}

// EntrySecondary is called from _rv32_start_secondary (start.S) once gp, sp,
// and mtvec have been initialized on a secondary hart.
//
//sigo:export EntrySecondary _rv32_entry_secondary
//sigo:required EntrySecondary
func EntrySecondary() {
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
	c := coreSlotIndex()
	if libcLockNest[c] == 0 {
		archSpinLock(lockIDLibc)
		libcLockState[c] = state
	}
	libcLockNest[c]++
}

func libcLockRelease() {
	c := coreSlotIndex()
	libcLockNest[c]--
	if libcLockNest[c] == 0 {
		state := libcLockState[c]
		archSpinUnlock(lockIDLibc)
		EnableInterrupts(state)
	}
}
