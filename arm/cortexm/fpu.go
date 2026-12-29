//go:build arm && fpu

package cortexm

import (
	"pkg.si-go.dev/chip/arm/cortexm/reg/fpu"
	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
)

type extendedExceptionFrame struct {
	Sn    [16]float32
	FPSCR uintptr
	_     uintptr // Reserved
}

func (e extendedExceptionFrame) Dump() {
	for i := range e.Sn {
		print("S", i, ": ", e.Sn[i], "\n")
	}
	printHexLine("FPSCR: ", e.FPSCR)
}

type extendedGoroutineContext struct {
	Sn [16]float32
}

//sigo:extern _fpuEnabled runtime._fpuEnabled
var _fpuEnabled bool

func initFPU() {
	if _fpuEnabled {
		// Enable UsageFault so NOCP traps enter UsageFaultHandler instead of
		// escalating to HardFault once Thread mode runs with PRIMASK=0.
		scb.Scb.Shcsr.SetUsgfaultena(true)

		// Keep CP10/CP11 enabled during early boot (__go_pkg_init runs with
		// PRIMASK=1 where a UsageFault would escalate to HardFault).
		// PendSvHandler disables CPACR on the very first switch into a basic
		// goroutine so integer goroutines stay lazily FPU-disabled.
		scb.Scb.Cpacr.SetCp10(scb.RegisterCpacrFieldCp10EnumFull)
		scb.Scb.Cpacr.SetCp11(scb.RegisterCpacrFieldCp11EnumFull)

		// ASPEN=1: hardware automatically sets CONTROL.FPCA on the first FP
		// instruction and automatically stacks the extended exception frame
		// (and selects the FP EXC_RETURN) whenever FPCA is set at exception
		// entry. LSPEN=1: lazy FP stacking.
		fpu.Fpu.Fpccr.SetAspen(true)
		fpu.Fpu.Fpccr.SetLspen(true)
	}
}
