//go:build gdbstub && arm && cortexm && thumb2

package cortexm

import (
	"sync/atomic"

	"pkg.si-go.dev/chip/arm/cortexm/gdbstub"
)

func pollDebugStandalone() {
	if !gdbstub.TransportBound() && atomic.LoadUint32(&_tickCount) >= 25 {
		gdbstub.EnsureStandaloneStarted()
	}
}

// debugIPI handles an IPIReasonDebug interrupt: the GDB stub's request that
// this core stop.
func debugIPI() {
	gdbstub.OnDebugIPI()
}

// debugInitCore sets up the GDB stub's debugging on a secondary core.
func debugInitCore() {
	gdbstub.InitCore()
}
