//go:build smp

package cortexm

import "unsafe"

const (
	smpEnabled            = true
	maxSMPCores           = 4
	lockIDLibc            = 1
	IPIReasonSched uint32 = 1
	IPIReasonSTW   uint32 = 2
	// IPIReasonDebug asks a core to stop for the GDB stub (-tags gdbstub).
	IPIReasonDebug uint32 = 4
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

//sigo:extern handleIPIAsm cortexm_handle_ipi
func handleIPIAsm(reason uint32)

var (
	libcLockNest    [maxSMPCores]uint32
	libcLockPrimask [maxSMPCores]uint32
)

// CoreID returns the zero-based hardware core index of the calling Cortex-M core.
func CoreID() uint32 {
	return archCoreID()
}

// StackSizePerCore returns the per-core exception/MSP stack size configured by the linker.
func StackSizePerCore() uintptr {
	return uintptr(unsafe.Pointer(&__stack_size))
}

// SecondaryCoreMSPTop computes the initial MSP stack top for secondary core c (c >= 1).
func SecondaryCoreMSPTop(core uint32) uintptr {
	return StackTop() - uintptr(core)*StackSizePerCore()
}

// HandleIPI must be called from the platform's cross-core doorbell/FIFO ISR
// after clearing the hardware interrupt pending status.
func HandleIPI(reason uint32) {
	if reason&IPIReasonDebug != 0 {
		debugIPI()
		reason &^= IPIReasonDebug
	}
	handleIPIAsm(reason)
}

// defaultArchCoreID provides a weak fallback returning 0 when a platform does
// not override runtime.archCoreID.
//
//sigo:export defaultArchCoreID runtime.archCoreID
//sigo:linkage defaultArchCoreID weak
func defaultArchCoreID() uint32 {
	return 0
}

// defaultArchWakeCore provides a weak fallback no-op when a platform does not
// override runtime.archWakeCore.
//
//sigo:export defaultArchWakeCore runtime.archWakeCore
//sigo:linkage defaultArchWakeCore weak
func defaultArchWakeCore(core uint32, reason uint32) {
	SEV()
}

//sigo:export archWaitForEvent runtime.archWaitForEvent
func archWaitForEvent() {
	DSB()
	WFE()
}

//sigo:export archIdleWait runtime.archIdleWait
func archIdleWait(savedState uint32) {
	DSB()
	WFI()
	EnableInterrupts(savedState)
}

//sigo:export archSendEvent runtime.archSendEvent
func archSendEvent() {
	DSB()
	SEV()
}

// startSecondaryCores is overridden by SMP platforms (mps2an521, rp2040, rp2350)
// to release secondary cores into EntrySecondary after Core 0 completes init().
//
//sigo:export startSecondaryCores cortexm.startSecondaryCores
//sigo:linkage startSecondaryCores weak
func startSecondaryCores() {}

// secondaryCorePostInit is an optional per-core hook invoked on secondary cores
// before interrupts are enabled (e.g. to enable banked NVIC IPI lines).
//
//sigo:export secondaryCorePostInit cortexm.secondaryCorePostInit
//sigo:linkage secondaryCorePostInit weak
func secondaryCorePostInit() {}

// EntrySecondary is the common C/Thumb entry point for secondary SMP cores once
// their MSP has been initialized to SecondaryCoreMSPTop(coreID).
//
//sigo:export EntrySecondary cortexm.EntrySecondary
func EntrySecondary() {
	DisableInterrupts()

	initVTOR()
	initFPU()
	secondaryCorePostInit()
	debugInitCore()
	initSecondaryCoreRuntime()
	initSysTick()

	EnableInterrupts(0)
	gosched()

	for {
		WFE()
		gosched()
	}
}

func libcLockAcquire() {
	state := DisableInterrupts()
	c := archCoreID()
	if c >= maxSMPCores {
		c = 0
	}
	if libcLockNest[c] == 0 {
		archSpinLock(lockIDLibc)
		libcLockPrimask[c] = state
	}
	libcLockNest[c]++
}

func libcLockRelease() {
	c := archCoreID()
	if c >= maxSMPCores {
		c = 0
	}
	libcLockNest[c]--
	if libcLockNest[c] == 0 {
		state := libcLockPrimask[c]
		archSpinUnlock(lockIDLibc)
		EnableInterrupts(state)
	}
}
