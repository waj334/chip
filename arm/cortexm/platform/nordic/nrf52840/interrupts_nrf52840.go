//go:build arm && !riscv && !xtensa && nrf52840 && nrf52840

package nrf52840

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

	IrqPowerClock                   cortexm.Interrupt = 0
	IrqRadio                        cortexm.Interrupt = 1
	IrqUarte0Uart0                  cortexm.Interrupt = 2
	IrqSpim0Spis0Twim0Twis0Spi0Twi0 cortexm.Interrupt = 3
	IrqSpim1Spis1Twim1Twis1Spi1Twi1 cortexm.Interrupt = 4
	IrqNfct                         cortexm.Interrupt = 5
	IrqGpiote                       cortexm.Interrupt = 6
	IrqSaadc                        cortexm.Interrupt = 7
	IrqTimer0                       cortexm.Interrupt = 8
	IrqTimer1                       cortexm.Interrupt = 9
	IrqTimer2                       cortexm.Interrupt = 10
	IrqRtc0                         cortexm.Interrupt = 11
	IrqTemp                         cortexm.Interrupt = 12
	IrqRng                          cortexm.Interrupt = 13
	IrqEcb                          cortexm.Interrupt = 14
	IrqCcmAar                       cortexm.Interrupt = 15
	IrqWdt                          cortexm.Interrupt = 16
	IrqRtc1                         cortexm.Interrupt = 17
	IrqQdec                         cortexm.Interrupt = 18
	IrqCompLpcomp                   cortexm.Interrupt = 19
	IrqSwi0Egu0                     cortexm.Interrupt = 20
	IrqSwi1Egu1                     cortexm.Interrupt = 21
	IrqSwi2Egu2                     cortexm.Interrupt = 22
	IrqSwi3Egu3                     cortexm.Interrupt = 23
	IrqSwi4Egu4                     cortexm.Interrupt = 24
	IrqSwi5Egu5                     cortexm.Interrupt = 25
	IrqTimer3                       cortexm.Interrupt = 26
	IrqTimer4                       cortexm.Interrupt = 27
	IrqPwm0                         cortexm.Interrupt = 28
	IrqPdm                          cortexm.Interrupt = 29
	IrqMwu                          cortexm.Interrupt = 32
	IrqPwm1                         cortexm.Interrupt = 33
	IrqPwm2                         cortexm.Interrupt = 34
	IrqSpim2Spis2Spi2               cortexm.Interrupt = 35
	IrqRtc2                         cortexm.Interrupt = 36
	IrqI2s                          cortexm.Interrupt = 37
	IrqFpu                          cortexm.Interrupt = 38
	IrqUsbd                         cortexm.Interrupt = 39
	IrqUarte1                       cortexm.Interrupt = 40
	IrqQspi                         cortexm.Interrupt = 41
	IrqCryptocell                   cortexm.Interrupt = 42
	IrqPwm3                         cortexm.Interrupt = 45
	IrqSpim3                        cortexm.Interrupt = 47
)
