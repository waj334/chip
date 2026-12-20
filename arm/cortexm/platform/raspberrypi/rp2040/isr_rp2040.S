//go:build arm && !riscv && !xtensa

.syntax unified
.thumb

.section .text.DefaultHandler
.global  DefaultHandler
.type    DefaultHandler, %function
.thumb_func
DefaultHandler:
    wfe
    b    DefaultHandler
.size DefaultHandler, .-DefaultHandler

.macro IRQ handler
    .weak  \handler
    .set   \handler, DefaultHandler
.endm

.section .isr_vector, "a", %progbits
.balign  256
.global  __isr_vector
__isr_vector:
    .long __stack
    .long ResetHandler
    .long NmiHandler
    .long HardfaultHandler
    .long 0
    .long 0
    .long 0
    .long 0
    .long 0
    .long 0
    .long 0
    .long SvCallHandler
    .long 0
    .long 0
    .long PendSvHandler
    .long SysTickHandler
    .long TimerIrq0Handler
    .long TimerIrq1Handler
    .long TimerIrq2Handler
    .long TimerIrq3Handler
    .long PwmIrqWrapHandler
    .long UsbctrlIrqHandler
    .long XipIrqHandler
    .long Pio0Irq0Handler
    .long Pio0Irq1Handler
    .long Pio1Irq0Handler
    .long Pio1Irq1Handler
    .long DmaIrq0Handler
    .long DmaIrq1Handler
    .long IoIrqBank0Handler
    .long IoIrqQspiHandler
    .long SioIrqProc0Handler
    .long SioIrqProc1Handler
    .long ClocksIrqHandler
    .long Spi0IrqHandler
    .long Spi1IrqHandler
    .long Uart0IrqHandler
    .long Uart1IrqHandler
    .long AdcIrqFifoHandler
    .long I2c0IrqHandler
    .long I2c1IrqHandler
    .long RtcIrqHandler

    IRQ ResetHandler             // Reset Vector, invoked on Power up and warm reset.
    IRQ NmiHandler               // Non maskable Interrupt, cannot be stopped or preempted.
    IRQ HardfaultHandler         // Hard Fault, all classes of Fault.
    IRQ SvCallHandler            // System Service Call via SVC instruction.
    IRQ PendSvHandler            // Pendable request for system service.
    IRQ SysTickHandler           // System Tick Timer.
    IRQ TimerIrq0Handler         // Timer alarm 0
    IRQ TimerIrq1Handler         // Timer alarm 1
    IRQ TimerIrq2Handler         // Timer alarm 2
    IRQ TimerIrq3Handler         // Timer alarm 3
    IRQ PwmIrqWrapHandler        // PWM wrap
    IRQ UsbctrlIrqHandler        // USB controller
    IRQ XipIrqHandler            // XIP SSI
    IRQ Pio0Irq0Handler          // PIO0 IRQ 0
    IRQ Pio0Irq1Handler          // PIO0 IRQ 1
    IRQ Pio1Irq0Handler          // PIO1 IRQ 0
    IRQ Pio1Irq1Handler          // PIO1 IRQ 1
    IRQ DmaIrq0Handler           // DMA channel IRQ 0
    IRQ DmaIrq1Handler           // DMA channel IRQ 1
    IRQ IoIrqBank0Handler        // GPIO Bank 0
    IRQ IoIrqQspiHandler         // QSPI GPIO
    IRQ SioIrqProc0Handler       // SIO FIFO IRQ for Core 0
    IRQ SioIrqProc1Handler       // SIO FIFO IRQ for Core 1
    IRQ ClocksIrqHandler         // Clocks
    IRQ Spi0IrqHandler           // SPI0
    IRQ Spi1IrqHandler           // SPI1
    IRQ Uart0IrqHandler          // UART0
    IRQ Uart1IrqHandler          // UART1
    IRQ AdcIrqFifoHandler        // ADC FIFO
    IRQ I2c0IrqHandler           // I2C0
    IRQ I2c1IrqHandler           // I2C1
    IRQ RtcIrqHandler            // RTC

