//go:build mps2an521 && smp

package mps2an521

import (
	"sync/atomic"

	"pkg.si-go.dev/chip/arm/cortexm"
)

// mps2Core1Release is polled by CPU1 in Mps2BootEntry before entering EntrySecondary.
//
//sigo:export mps2Core1Release mps2an521.core1Release
var mps2Core1Release uint32

var pendingIPIReason [2]uint32

//sigo:export archCoreID runtime.archCoreID
func archCoreID() uint32 {
	return HardwareCoreID()
}

//sigo:export archWakeCore runtime.archWakeCore
func archWakeCore(core uint32, reason uint32) {
	if core > 1 {
		return
	}
	for {
		old := atomic.LoadUint32(&pendingIPIReason[core])
		if atomic.CompareAndSwapUint32(&pendingIPIReason[core], old, old|reason) {
			break
		}
	}
	SendMHU(core, reason)
}

//sigo:export startSecondaryCores cortexm.startSecondaryCores
func startSecondaryCores() {
	// Enable MHU1 interrupt on Core 0 (receives IPIs from Core 1).
	IrqMhu1.SetPriority(0x80)
	IrqMhu1.Enable()

	// Release Core 1 into EntrySecondary.
	atomic.StoreUint32(&mps2Core1Release, 1)
	ReleaseCPU1(0)
}

//sigo:export secondaryCorePostInit cortexm.secondaryCorePostInit
func secondaryCorePostInit() {
	// Enable MHU0 interrupt on Core 1 (receives IPIs from Core 0).
	IrqMhu0.SetPriority(0x80)
	IrqMhu0.Enable()
}

//sigo:interrupt mhu0Handler Mhu0Handler
func mhu0Handler() {
	hw := AckMHU(1)
	sw := atomic.SwapUint32(&pendingIPIReason[1], 0)
	cortexm.HandleIPI(hw | sw)
}

//sigo:interrupt mhu1Handler Mhu1Handler
func mhu1Handler() {
	hw := AckMHU(0)
	sw := atomic.SwapUint32(&pendingIPIReason[0], 0)
	cortexm.HandleIPI(hw | sw)
}
