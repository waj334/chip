//go:build rp2350

package rp2350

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

	IrqTimer0Irq0 cortexm.Interrupt = 0
	IrqUsbctrl    cortexm.Interrupt = 14
	IrqSioFifo    cortexm.Interrupt = 25
	IrqSioBell    cortexm.Interrupt = 26
	IrqSpi0       cortexm.Interrupt = 31
	IrqSpi1       cortexm.Interrupt = 32
	IrqUart0      cortexm.Interrupt = 33
	IrqUart1      cortexm.Interrupt = 34
	IrqI2c0       cortexm.Interrupt = 36
	IrqI2c1       cortexm.Interrupt = 37
)
