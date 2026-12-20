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
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word Uart0Handler

.global  __irq_table_size
.set     __irq_table_size, 11

// rv32_dispatch_interrupt(line uint32) calls __irq_table[line], ignoring
// lines past the table.
.section .text.rv32_dispatch_interrupt, "ax", @progbits
.global  rv32_dispatch_interrupt
.type    rv32_dispatch_interrupt, @function
rv32_dispatch_interrupt:
    li   t0, 11
    bgeu a0, t0, 1f
    la   t1, __irq_table
    slli a0, a0, 2
    add  t1, t1, a0
    lw   t1, 0(t1)
    jr   t1
1:  ret
.size rv32_dispatch_interrupt, .-rv32_dispatch_interrupt

    IRQ Uart0Handler // NS16550A UART
