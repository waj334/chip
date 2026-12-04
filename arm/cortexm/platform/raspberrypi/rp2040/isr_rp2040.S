.syntax unified
.cpu cortex-m0plus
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
.align 8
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

    // RP2040 external interrupts 0..25
    .long TimerIrq0Handler    // 0
    .long TimerIrq1Handler    // 1
    .long TimerIrq2Handler    // 2
    .long TimerIrq3Handler    // 3
    .long PwmIrqWrapHandler   // 4
    .long UsbctrlIrqHandler   // 5
    .long XipIrqHandler       // 6
    .long Pio0Irq0Handler     // 7
    .long Pio0Irq1Handler     // 8
    .long Pio1Irq0Handler     // 9
    .long Pio1Irq1Handler     // 10
    .long DmaIrq0Handler      // 11
    .long DmaIrq1Handler      // 12
    .long IoIrqBank0Handler   // 13
    .long IoIrqQspiHandler    // 14
    .long SioIrqProc0Handler  // 15
    .long SioIrqProc1Handler  // 16
    .long ClocksIrqHandler    // 17
    .long Spi0IrqHandler      // 18
    .long Spi1IrqHandler      // 19
    .long Uart0IrqHandler     // 20
    .long Uart1IrqHandler     // 21
    .long AdcIrqFifoHandler   // 22
    .long I2c0IrqHandler      // 23
    .long I2c1IrqHandler      // 24
    .long RtcIrqHandler       // 25

    IRQ ResetHandler
    IRQ NmiHandler
    IRQ HardfaultHandler
    IRQ SvCallHandler
    IRQ PendSvHandler
    IRQ SysTickHandler
    IRQ TimerIrq0Handler
    IRQ TimerIrq1Handler
    IRQ TimerIrq2Handler
    IRQ TimerIrq3Handler
    IRQ PwmIrqWrapHandler
    IRQ UsbctrlIrqHandler
    IRQ XipIrqHandler
    IRQ Pio0Irq0Handler
    IRQ Pio0Irq1Handler
    IRQ Pio1Irq0Handler
    IRQ Pio1Irq1Handler
    IRQ DmaIrq0Handler
    IRQ DmaIrq1Handler
    IRQ IoIrqBank0Handler
    IRQ IoIrqQspiHandler
    IRQ SioIrqProc0Handler
    IRQ SioIrqProc1Handler
    IRQ ClocksIrqHandler
    IRQ Spi0IrqHandler
    IRQ Spi1IrqHandler
    IRQ Uart0IrqHandler
    IRQ Uart1IrqHandler
    IRQ AdcIrqFifoHandler
    IRQ I2c0IrqHandler
    IRQ I2c1IrqHandler
    IRQ RtcIrqHandler
