//go:build atsamd21 && atsamd21j17d

package atsamd21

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

	// IrqPm Power Manager
	IrqPm cortexm.Interrupt = 0

	// IrqSysctrl System Controller
	IrqSysctrl cortexm.Interrupt = 1

	// IrqWdt Watchdog Timer
	IrqWdt cortexm.Interrupt = 2

	// IrqRtc Real Time Counter
	IrqRtc cortexm.Interrupt = 3

	// IrqEic External Interrupt Controller
	IrqEic cortexm.Interrupt = 4

	// IrqNvmctrl Non-Volatile Memory Controller
	IrqNvmctrl cortexm.Interrupt = 5

	// IrqDmac Direct Memory Controller
	IrqDmac cortexm.Interrupt = 6

	// IrqUsb Universal Serial Bus
	IrqUsb cortexm.Interrupt = 7

	// IrqEvsys Event Systems
	IrqEvsys cortexm.Interrupt = 8

	// IrqSercom0 Serial Communication Interface 0
	IrqSercom0 cortexm.Interrupt = 9

	// IrqSercom1 Serial Communication Interface 1
	IrqSercom1 cortexm.Interrupt = 10

	// IrqSercom2 Serial Communication Interface 2
	IrqSercom2 cortexm.Interrupt = 11

	// IrqSercom3 Serial Communication Interface 3
	IrqSercom3 cortexm.Interrupt = 12

	// IrqSercom4 Serial Communication Interface 4
	IrqSercom4 cortexm.Interrupt = 13

	// IrqSercom5 Serial Communication Interface 5
	IrqSercom5 cortexm.Interrupt = 14

	// IrqTcc0 Timer/Counter for Control Applications 0
	IrqTcc0 cortexm.Interrupt = 15

	// IrqTcc1 Timer/Counter for Control Applications 1
	IrqTcc1 cortexm.Interrupt = 16

	// IrqTcc2 Timer/Counter for Control Applications 2
	IrqTcc2 cortexm.Interrupt = 17

	// IrqTc3 Timer/Counter 3
	IrqTc3 cortexm.Interrupt = 18

	// IrqTc4 Timer/Counter 4
	IrqTc4 cortexm.Interrupt = 19

	// IrqTc5 Timer/Counter 5
	IrqTc5 cortexm.Interrupt = 20

	// IrqTc6 Timer/Counter 6
	IrqTc6 cortexm.Interrupt = 21

	// IrqTc7 Timer/Counter 7
	IrqTc7 cortexm.Interrupt = 22

	// IrqAdc Analog-to-Digital Converter
	IrqAdc cortexm.Interrupt = 23

	// IrqAc Analog Comparators
	IrqAc cortexm.Interrupt = 24

	// IrqDac Digital-to-Analog Converter
	IrqDac cortexm.Interrupt = 25

	// IrqPtc Peripheral Touch Controller
	IrqPtc cortexm.Interrupt = 26

	// IrqI2s Inter-IC Sound Controller
	IrqI2s cortexm.Interrupt = 27

	// IrqTcc3 Timer/Counter for Control Applications 3
	IrqTcc3 cortexm.Interrupt = 29
)
