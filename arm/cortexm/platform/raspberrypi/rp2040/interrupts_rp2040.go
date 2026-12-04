//go:build rp2040

package rp2040

import "pkg.si-go.dev/chip/arm/cortexm"

const (
	IrqReset     cortexm.Interrupt = -15
	IrqNmi       cortexm.Interrupt = -14
	IrqHardfault cortexm.Interrupt = -13
	IrqSvCall    cortexm.Interrupt = -5
	IrqPendSv    cortexm.Interrupt = -2
	IrqSysTick   cortexm.Interrupt = -1

	IrqTimer0     cortexm.Interrupt = 0
	IrqTimer1     cortexm.Interrupt = 1
	IrqTimer2     cortexm.Interrupt = 2
	IrqTimer3     cortexm.Interrupt = 3
	IrqPwmWrap    cortexm.Interrupt = 4
	IrqUsbctrl    cortexm.Interrupt = 5
	IrqXip        cortexm.Interrupt = 6
	IrqPio0Irq0   cortexm.Interrupt = 7
	IrqPio0Irq1   cortexm.Interrupt = 8
	IrqPio1Irq0   cortexm.Interrupt = 9
	IrqPio1Irq1   cortexm.Interrupt = 10
	IrqDma0       cortexm.Interrupt = 11
	IrqDma1       cortexm.Interrupt = 12
	IrqIoBank0    cortexm.Interrupt = 13
	IrqIoQspi     cortexm.Interrupt = 14
	IrqSioProc0   cortexm.Interrupt = 15
	IrqSioProc1   cortexm.Interrupt = 16
	IrqClocks     cortexm.Interrupt = 17
	IrqSpi0       cortexm.Interrupt = 18
	IrqSpi1       cortexm.Interrupt = 19
	IrqUart0      cortexm.Interrupt = 20
	IrqUart1      cortexm.Interrupt = 21
	IrqAdcFifo    cortexm.Interrupt = 22
	IrqI2c0       cortexm.Interrupt = 23
	IrqI2c1       cortexm.Interrupt = 24
	IrqRtc        cortexm.Interrupt = 25
)
