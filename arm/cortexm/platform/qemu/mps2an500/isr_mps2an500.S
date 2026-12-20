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
    .long MemoryManageHandler
    .long BusFaultHandler
    .long UsageFaultHandler
    .long 0
    .long 0
    .long 0
    .long 0
    .long SvCallHandler
    .long DebugMonitorHandler
    .long 0
    .long PendSvHandler
    .long SysTickHandler
    .long Uartrx0Handler

    IRQ ResetHandler             // Reset Vector, invoked on Power up and warm reset.
    IRQ NmiHandler               // Non maskable Interrupt, cannot be stopped or preempted.
    IRQ HardfaultHandler         // Hard Fault, all classes of Fault.
    IRQ MemoryManageHandler      // Memory Management, MPU mismatch, including Access Violation and No Match.
    IRQ BusFaultHandler          // Bus Fault, Pre-Fetch-, Memory Access Fault, other address/memory related Fault.
    IRQ UsageFaultHandler        // Usage Fault, i.e. Undef Instruction, Illegal State Transition
    IRQ SvCallHandler            // System Service Call via SVC instruction.
    IRQ DebugMonitorHandler      // Debug Monitor.
    IRQ PendSvHandler            // Pendable request for system service.
    IRQ SysTickHandler           // System Tick Timer.
    IRQ Uartrx0Handler           // UART 0 receive interrupt

