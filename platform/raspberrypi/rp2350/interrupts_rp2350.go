//go:build arm && !riscv && !xtensa && rp2350 && rp2350

package rp2350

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

	IrqTimer0Irq0     cortexm.Interrupt = 0
	IrqTimer0Irq1     cortexm.Interrupt = 1
	IrqTimer0Irq2     cortexm.Interrupt = 2
	IrqTimer0Irq3     cortexm.Interrupt = 3
	IrqTimer1Irq0     cortexm.Interrupt = 4
	IrqTimer1Irq1     cortexm.Interrupt = 5
	IrqTimer1Irq2     cortexm.Interrupt = 6
	IrqTimer1Irq3     cortexm.Interrupt = 7
	IrqPwmIrqWrap0    cortexm.Interrupt = 8
	IrqPwmIrqWrap1    cortexm.Interrupt = 9
	IrqDmaIrq0        cortexm.Interrupt = 10
	IrqDmaIrq1        cortexm.Interrupt = 11
	IrqDmaIrq2        cortexm.Interrupt = 12
	IrqDmaIrq3        cortexm.Interrupt = 13
	IrqUsbctrlIrq     cortexm.Interrupt = 14
	IrqPio0Irq0       cortexm.Interrupt = 15
	IrqPio0Irq1       cortexm.Interrupt = 16
	IrqPio1Irq0       cortexm.Interrupt = 17
	IrqPio1Irq1       cortexm.Interrupt = 18
	IrqPio2Irq0       cortexm.Interrupt = 19
	IrqPio2Irq1       cortexm.Interrupt = 20
	IrqIoIrqBank0     cortexm.Interrupt = 21
	IrqIoIrqBank0Ns   cortexm.Interrupt = 22
	IrqIoIrqQspi      cortexm.Interrupt = 23
	IrqIoIrqQspiNs    cortexm.Interrupt = 24
	IrqSioIrqFifo     cortexm.Interrupt = 25
	IrqSioIrqBell     cortexm.Interrupt = 26
	IrqSioIrqFifoNs   cortexm.Interrupt = 27
	IrqSioIrqBellNs   cortexm.Interrupt = 28
	IrqSioIrqMtimecmp cortexm.Interrupt = 29
	IrqClocksIrq      cortexm.Interrupt = 30
	IrqSpi0Irq        cortexm.Interrupt = 31
	IrqSpi1Irq        cortexm.Interrupt = 32
	IrqUart0Irq       cortexm.Interrupt = 33
	IrqUart1Irq       cortexm.Interrupt = 34
	IrqAdcIrqFifo     cortexm.Interrupt = 35
	IrqI2c0Irq        cortexm.Interrupt = 36
	IrqI2c1Irq        cortexm.Interrupt = 37
	IrqOtpIrq         cortexm.Interrupt = 38
	IrqTrngIrq        cortexm.Interrupt = 39
	IrqProc0IrqCti    cortexm.Interrupt = 40
	IrqProc1IrqCti    cortexm.Interrupt = 41
	IrqPllSysIrq      cortexm.Interrupt = 42
	IrqPllUsbIrq      cortexm.Interrupt = 43
	IrqPowmanIrqPow   cortexm.Interrupt = 44
	IrqPowmanIrqTimer cortexm.Interrupt = 45
	IrqSpareIrq0      cortexm.Interrupt = 46
	IrqSpareIrq1      cortexm.Interrupt = 47
	IrqSpareIrq2      cortexm.Interrupt = 48
	IrqSpareIrq3      cortexm.Interrupt = 49
	IrqSpareIrq4      cortexm.Interrupt = 50
	IrqSpareIrq5      cortexm.Interrupt = 51
)
