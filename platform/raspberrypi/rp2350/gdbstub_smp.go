//go:build gdbstub && arm && !riscv && rp2350 && smp

package rp2350

import (
	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/gdbstub"
)

// The GDB stub (-tags gdbstub) debugs both cores under SMP: it stops the
// other core through the SIO doorbell, as the scheduler's IPIs do.
func init() {
	gdbstub.ConfigureCores(2, func(core uint32) {
		archWakeCore(core, cortexm.IPIReasonDebug)
	})
}
