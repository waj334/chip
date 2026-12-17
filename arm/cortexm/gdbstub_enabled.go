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
