//go:build arm && !riscv && !xtensa && rp2040 && rp2040

package rp2040

import "pkg.si-go.dev/chip/arm/cortexm"

const (
	// IrqReset Reset Vector, invoked on Power up and warm reset.
	IrqReset cortexm.Interrupt = -15

	// IrqNmi Non maskable Interrupt, cannot be stopped or preempted.
	IrqNmi cortexm.Interrupt = -14

	// IrqHardfault Hard Fault, all classes of Fault.
	IrqHardfault cortexm.Interrupt = -13

	// IrqSvCall System Service Call via SVC instruction.
	IrqSvCall cortexm.Interrupt = -5

	// IrqPendSv Pendable request for system service.
	IrqPendSv cortexm.Interrupt = -2

	// IrqSysTick System Tick Timer.
	IrqSysTick cortexm.Interrupt = -1

	// IrqTimerIrq0 Timer alarm 0
	IrqTimerIrq0 cortexm.Interrupt = 0

	// IrqTimerIrq1 Timer alarm 1
	IrqTimerIrq1 cortexm.Interrupt = 1

	// IrqTimerIrq2 Timer alarm 2
	IrqTimerIrq2 cortexm.Interrupt = 2

	// IrqTimerIrq3 Timer alarm 3
	IrqTimerIrq3 cortexm.Interrupt = 3

	// IrqPwmIrqWrap PWM wrap
	IrqPwmIrqWrap cortexm.Interrupt = 4

	// IrqUsbctrlIrq USB controller
	IrqUsbctrlIrq cortexm.Interrupt = 5

	// IrqXipIrq XIP SSI
	IrqXipIrq cortexm.Interrupt = 6

	// IrqPio0Irq0 PIO0 IRQ 0
	IrqPio0Irq0 cortexm.Interrupt = 7

	// IrqPio0Irq1 PIO0 IRQ 1
	IrqPio0Irq1 cortexm.Interrupt = 8

	// IrqPio1Irq0 PIO1 IRQ 0
	IrqPio1Irq0 cortexm.Interrupt = 9

	// IrqPio1Irq1 PIO1 IRQ 1
	IrqPio1Irq1 cortexm.Interrupt = 10

	// IrqDmaIrq0 DMA channel IRQ 0
	IrqDmaIrq0 cortexm.Interrupt = 11

	// IrqDmaIrq1 DMA channel IRQ 1
	IrqDmaIrq1 cortexm.Interrupt = 12

	// IrqIoIrqBank0 GPIO Bank 0
	IrqIoIrqBank0 cortexm.Interrupt = 13

	// IrqIoIrqQspi QSPI GPIO
	IrqIoIrqQspi cortexm.Interrupt = 14

	// IrqSioIrqProc0 SIO FIFO IRQ for Core 0
	IrqSioIrqProc0 cortexm.Interrupt = 15

	// IrqSioIrqProc1 SIO FIFO IRQ for Core 1
	IrqSioIrqProc1 cortexm.Interrupt = 16

	// IrqClocksIrq Clocks
	IrqClocksIrq cortexm.Interrupt = 17

	// IrqSpi0Irq SPI0
	IrqSpi0Irq cortexm.Interrupt = 18

	// IrqSpi1Irq SPI1
	IrqSpi1Irq cortexm.Interrupt = 19

	// IrqUart0Irq UART0
	IrqUart0Irq cortexm.Interrupt = 20

	// IrqUart1Irq UART1
	IrqUart1Irq cortexm.Interrupt = 21

	// IrqAdcIrqFifo ADC FIFO
	IrqAdcIrqFifo cortexm.Interrupt = 22

	// IrqI2c0Irq I2C0
	IrqI2c0Irq cortexm.Interrupt = 23

	// IrqI2c1Irq I2C1
	IrqI2c1Irq cortexm.Interrupt = 24

	// IrqRtcIrq RTC
	IrqRtcIrq cortexm.Interrupt = 25
)
