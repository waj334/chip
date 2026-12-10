//go:build esp32s3sim && smp

package esp32s3sim

import (
	"sync/atomic"

	"pkg.si-go.dev/chip/xtensa/lx"
)

// pendingIPI is each core's mailbox of IPI reasons. The sim machine has no
// cross-core interrupt, so archWakeCore posts here and the core takes them
// on its next tick: up to 1 ms late, which only delays waking an idle core
// and stopping the world for the GC.
var pendingIPI [2]uint32

//sigo:export archWakeCore runtime.archWakeCore
func archWakeCore(core uint32, reason uint32) {
	if core > 1 {
		return
	}
	for {
		old := atomic.LoadUint32(&pendingIPI[core])
		if atomic.CompareAndSwapUint32(&pendingIPI[core], old, old|reason) {
			return
		}
	}
}

func pollIPI(core uint32) {
	if reason := atomic.SwapUint32(&pendingIPI[core], 0); reason != 0 {
		lx.HandleIPI(reason)
	}
}

// Every core resets into lx's reset stub, which holds the secondary core
// until this releases it.
//
//sigo:export startSecondaryCores lx.startSecondaryCores
func startSecondaryCores() {
	lx.ReleaseSecondaryCores()
}

// ATOMCTL is per core.
//
//sigo:export secondaryCorePostInit lx.secondaryCorePostInit
func secondaryCorePostInit() {
	setAtomCtl()
}

//sigo:export secondaryCoreStartTimer lx.secondaryCoreStartTimer
func secondaryCoreStartTimer() {
	startCoreTimer()
}
