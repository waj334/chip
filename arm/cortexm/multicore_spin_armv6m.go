//go:build smp && armv6m

package cortexm

// ARMv6-M (Cortex-M0/M0+) lacks LDREX/STREX instructions, so SMP targets such
// as RP2040 must provide hardware spinlocks (e.g. SIO.SPINLOCK[0..15]) by
// exporting strong runtime.archSpinLock / runtime.archSpinUnlock symbols.
//
//sigo:export defaultArmv6mSpinLock runtime.archSpinLock
//sigo:linkage defaultArmv6mSpinLock weak
func defaultArmv6mSpinLock(id uint32) {}

//sigo:export defaultArmv6mSpinUnlock runtime.archSpinUnlock
//sigo:linkage defaultArmv6mSpinUnlock weak
func defaultArmv6mSpinUnlock(id uint32) {
	DSB()
	SEV()
}
