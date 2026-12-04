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
.align 8
.global  __isr_vector
__isr_vector:
    .long __stack
    .long ResetHandler
    .long NmiHandler
    .long HardfaultHandler
    .long MemoryManageHandler
    .long BusFaultHandler
    .long UsageFaultHandler
    .long SecureFaultHandler
    .long 0
    .long 0
    .long 0
    .long SvCallHandler
    .long DebugMonitorHandler
    .long 0
    .long PendSvHandler
    .long SysTickHandler

    // RP2350 external interrupts 0..37
    .long Timer0Irq0Handler // 0
    .long Timer0Irq1Handler // 1
    .long Timer0Irq2Handler // 2
    .long Timer0Irq3Handler // 3
    .long Timer1Irq0Handler // 4
    .long Timer1Irq1Handler // 5
    .long Timer1Irq2Handler // 6
    .long Timer1Irq3Handler // 7
    .long PwmWrap0Handler   // 8
    .long PwmWrap1Handler   // 9
    .long DmaIrq0Handler    // 10
    .long DmaIrq1Handler    // 11
    .long DmaIrq2Handler    // 12
    .long DmaIrq3Handler    // 13
    .long UsbctrlIrqHandler // 14
    .long Pio0Irq0Handler   // 15
    .long Pio0Irq1Handler   // 16
    .long Pio1Irq0Handler   // 17
    .long Pio1Irq1Handler   // 18
    .long Pio2Irq0Handler   // 19
    .long Pio2Irq1Handler   // 20
    .long IoBank0Handler    // 21
    .long DefaultHandler    // 22
    .long DefaultHandler    // 23
    .long DefaultHandler    // 24
    .long SioIrqFifoHandler // 25
    .long SioIrqBellHandler // 26
    .long DefaultHandler    // 27
    .long DefaultHandler    // 28
    .long DefaultHandler    // 29
    .long DefaultHandler    // 30
    .long Spi0IrqHandler    // 31
    .long Spi1IrqHandler    // 32
    .long Uart0IrqHandler   // 33
    .long Uart1IrqHandler   // 34
    .long DefaultHandler    // 35
    .long I2c0IrqHandler    // 36
    .long I2c1IrqHandler    // 37

    IRQ ResetHandler
    IRQ NmiHandler
    IRQ HardfaultHandler
    IRQ MemoryManageHandler
    IRQ BusFaultHandler
    IRQ UsageFaultHandler
    IRQ SecureFaultHandler
    IRQ SvCallHandler
    IRQ DebugMonitorHandler
    IRQ PendSvHandler
    IRQ SysTickHandler
    IRQ Timer0Irq0Handler
    IRQ Timer0Irq1Handler
    IRQ Timer0Irq2Handler
    IRQ Timer0Irq3Handler
    IRQ Timer1Irq0Handler
    IRQ Timer1Irq1Handler
    IRQ Timer1Irq2Handler
    IRQ Timer1Irq3Handler
    IRQ PwmWrap0Handler
    IRQ PwmWrap1Handler
    IRQ DmaIrq0Handler
    IRQ DmaIrq1Handler
    IRQ DmaIrq2Handler
    IRQ DmaIrq3Handler
    IRQ UsbctrlIrqHandler
    IRQ Pio0Irq0Handler
    IRQ Pio0Irq1Handler
    IRQ Pio1Irq0Handler
    IRQ Pio1Irq1Handler
    IRQ Pio2Irq0Handler
    IRQ Pio2Irq1Handler
    IRQ IoBank0Handler
    IRQ SioIrqFifoHandler
    IRQ SioIrqBellHandler
    IRQ Spi0IrqHandler
    IRQ Spi1IrqHandler
    IRQ Uart0IrqHandler
    IRQ Uart1IrqHandler
    IRQ I2c0IrqHandler
    IRQ I2c1IrqHandler
