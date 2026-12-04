//go:build mps2an521

package mps2an521

import "pkg.si-go.dev/chip/arm/cortexm"

const (
	IrqReset        cortexm.Interrupt = -15
	IrqNmi          cortexm.Interrupt = -14
	IrqHardfault    cortexm.Interrupt = -13
	IrqMemoryManage cortexm.Interrupt = -12
	IrqBusFault     cortexm.Interrupt = -11
	IrqUsageFault   cortexm.Interrupt = -10
	IrqSvCall       cortexm.Interrupt = -5
	IrqDebugMonitor cortexm.Interrupt = -4
	IrqPendSv       cortexm.Interrupt = -2
	IrqSysTick      cortexm.Interrupt = -1

	IrqNonsecWatchdogReset cortexm.Interrupt = 0
	IrqNonsecWatchdog      cortexm.Interrupt = 1
	IrqS32kTimer           cortexm.Interrupt = 2
	IrqTimer0              cortexm.Interrupt = 3
	IrqTimer1              cortexm.Interrupt = 4
	IrqDualTimer           cortexm.Interrupt = 5
	IrqMhu0                cortexm.Interrupt = 6
	IrqMhu1                cortexm.Interrupt = 7
	IrqMpc                 cortexm.Interrupt = 9
	IrqPpc                 cortexm.Interrupt = 10
	IrqMsc                 cortexm.Interrupt = 11
	IrqBridgeError         cortexm.Interrupt = 12
	IrqUartrx0             cortexm.Interrupt = 32
	IrqUarttx0             cortexm.Interrupt = 33
)
