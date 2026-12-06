//go:build riscv

.section .text.DefaultInterruptHandler, "ax", @progbits
.global  DefaultInterruptHandler
.type    DefaultInterruptHandler, @function
DefaultInterruptHandler:
    ret
.size DefaultInterruptHandler, .-DefaultInterruptHandler

.macro IRQ handler
    .weak  \handler
    .set   \handler, DefaultInterruptHandler
.endm

.section .rodata.__irq_table, "a", @progbits
.balign  4
.global  __irq_table
__irq_table:
    .word Timer0Irq0Handler
    .word Timer0Irq1Handler
    .word Timer0Irq2Handler
    .word Timer0Irq3Handler
    .word Timer1Irq0Handler
    .word Timer1Irq1Handler
    .word Timer1Irq2Handler
    .word Timer1Irq3Handler
    .word PwmIrqWrap0Handler
    .word PwmIrqWrap1Handler
    .word DmaIrq0Handler
    .word DmaIrq1Handler
    .word DmaIrq2Handler
    .word DmaIrq3Handler
    .word UsbctrlIrqHandler
    .word Pio0Irq0Handler
    .word Pio0Irq1Handler
    .word Pio1Irq0Handler
    .word Pio1Irq1Handler
    .word Pio2Irq0Handler
    .word Pio2Irq1Handler
    .word IoIrqBank0Handler
    .word IoIrqBank0NsHandler
    .word IoIrqQspiHandler
    .word IoIrqQspiNsHandler
    .word SioIrqFifoHandler
    .word SioIrqBellHandler
    .word SioIrqFifoNsHandler
    .word SioIrqBellNsHandler
    .word SioIrqMtimecmpHandler
    .word ClocksIrqHandler
    .word Spi0IrqHandler
    .word Spi1IrqHandler
    .word Uart0IrqHandler
    .word Uart1IrqHandler
    .word AdcIrqFifoHandler
    .word I2c0IrqHandler
    .word I2c1IrqHandler
    .word OtpIrqHandler
    .word TrngIrqHandler
    .word Proc0IrqCtiHandler
    .word Proc1IrqCtiHandler
    .word PllSysIrqHandler
    .word PllUsbIrqHandler
    .word PowmanIrqPowHandler
    .word PowmanIrqTimerHandler
    .word SpareIrq0Handler
    .word SpareIrq1Handler
    .word SpareIrq2Handler
    .word SpareIrq3Handler
    .word SpareIrq4Handler
    .word SpareIrq5Handler

.global  __irq_table_size
.set     __irq_table_size, 52

// rv32_dispatch_interrupt(line uint32) calls __irq_table[line], ignoring
// lines past the table.
.section .text.rv32_dispatch_interrupt, "ax", @progbits
.global  rv32_dispatch_interrupt
.type    rv32_dispatch_interrupt, @function
rv32_dispatch_interrupt:
    li   t0, 52
    bgeu a0, t0, 1f
    la   t1, __irq_table
    slli a0, a0, 2
    add  t1, t1, a0
    lw   t1, 0(t1)
    jr   t1
1:  ret
.size rv32_dispatch_interrupt, .-rv32_dispatch_interrupt

    IRQ Timer0Irq0Handler
    IRQ Timer0Irq1Handler
    IRQ Timer0Irq2Handler
    IRQ Timer0Irq3Handler
    IRQ Timer1Irq0Handler
    IRQ Timer1Irq1Handler
    IRQ Timer1Irq2Handler
    IRQ Timer1Irq3Handler
    IRQ PwmIrqWrap0Handler
    IRQ PwmIrqWrap1Handler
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
    IRQ IoIrqBank0Handler
    IRQ IoIrqBank0NsHandler
    IRQ IoIrqQspiHandler
    IRQ IoIrqQspiNsHandler
    IRQ SioIrqFifoHandler
    IRQ SioIrqBellHandler
    IRQ SioIrqFifoNsHandler
    IRQ SioIrqBellNsHandler
    IRQ SioIrqMtimecmpHandler
    IRQ ClocksIrqHandler
    IRQ Spi0IrqHandler
    IRQ Spi1IrqHandler
    IRQ Uart0IrqHandler
    IRQ Uart1IrqHandler
    IRQ AdcIrqFifoHandler
    IRQ I2c0IrqHandler
    IRQ I2c1IrqHandler
    IRQ OtpIrqHandler
    IRQ TrngIrqHandler
    IRQ Proc0IrqCtiHandler
    IRQ Proc1IrqCtiHandler
    IRQ PllSysIrqHandler
    IRQ PllUsbIrqHandler
    IRQ PowmanIrqPowHandler
    IRQ PowmanIrqTimerHandler
    IRQ SpareIrq0Handler
    IRQ SpareIrq1Handler
    IRQ SpareIrq2Handler
    IRQ SpareIrq3Handler
    IRQ SpareIrq4Handler
    IRQ SpareIrq5Handler
