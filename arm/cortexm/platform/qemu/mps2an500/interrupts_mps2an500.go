//go:build arm && !riscv && !xtensa && mps2an500 && mps2an500

package mps2an500

import "pkg.si-go.dev/chip/arm/cortexm"

const (
	// IrqReset Reset Vector, invoked on Power up and warm reset.
	IrqReset cortexm.Interrupt = -15

	// IrqNmi Non maskable Interrupt, cannot be stopped or preempted.
	IrqNmi cortexm.Interrupt = -14

	// IrqHardfault Hard Fault, all classes of Fault.
	IrqHardfault cortexm.Interrupt = -13

	// IrqMemoryManage Memory Management, MPU mismatch, including Access Violation and No Match.
	IrqMemoryManage cortexm.Interrupt = -12

	// IrqBusFault Bus Fault, Pre-Fetch-, Memory Access Fault, other address/memory related Fault.
	IrqBusFault cortexm.Interrupt = -11

	// IrqUsageFault Usage Fault, i.e. Undef Instruction, Illegal State Transition
	IrqUsageFault cortexm.Interrupt = -10

	// IrqSvCall System Service Call via SVC instruction.
	IrqSvCall cortexm.Interrupt = -5

	// IrqDebugMonitor Debug Monitor.
	IrqDebugMonitor cortexm.Interrupt = -4

	// IrqPendSv Pendable request for system service.
	IrqPendSv cortexm.Interrupt = -2

	// IrqSysTick System Tick Timer.
	IrqSysTick cortexm.Interrupt = -1

	// IrqUartrx0 UART 0 receive interrupt
	IrqUartrx0 cortexm.Interrupt = 0
)
