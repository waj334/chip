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

.section .text.Mps2BootEntry
.global  Mps2BootEntry
.type    Mps2BootEntry, %function
.thumb_func
Mps2BootEntry:
#ifdef SIGO_SMP
    // Read SSE-200 CPU_IDENTITY (0x5001F000). Core 0 runs ResetHandler; Core 1
    // switches to its dedicated MSP slice and waits for Core 0 to finish init.
    ldr r0, =0x5001F000
    ldr r0, [r0]
    ands r0, r0, #0xF
    beq .Lcpu0_boot

    ldr r1, =__stack_top
    ldr r2, =__stack_size
    subs r1, r1, r2
    msr msp, r1
    isb

.Lcpu1_wait:
    ldr r0, =mps2an521.core1Release
    ldr r0, [r0]
    cmp r0, #0
    bne .Lcpu1_go
    wfe
    b .Lcpu1_wait

.Lcpu1_go:
    dmb
    b cortexm.EntrySecondary

.Lcpu0_boot:
#endif
    b ResetHandler
.size Mps2BootEntry, .-Mps2BootEntry

.macro IRQ handler
    .weak  \handler
    .set   \handler, DefaultHandler
.endm

.section .isr_vector, "a", %progbits
.global  __isr_vector
__isr_vector:
    .long __stack
    .long Mps2BootEntry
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

    // SSE-200 external interrupts 0..33
    .long NonsecWatchdogResetHandler // 0
    .long NonsecWatchdogHandler      // 1
    .long S32kTimerHandler           // 2
    .long Timer0Handler              // 3
    .long Timer1Handler              // 4
    .long DualTimerHandler           // 5
    .long Mhu0Handler                // 6
    .long Mhu1Handler                // 7
    .long 0                          // 8 (reserved)
    .long MpcHandler                 // 9
    .long PpcHandler                 // 10
    .long MscHandler                 // 11
    .long BridgeErrorHandler         // 12
    .rept 19
    .long DefaultHandler             // 13..31
    .endr
    .long Uartrx0Handler             // 32
    .long Uarttx0Handler             // 33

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
    IRQ NonsecWatchdogResetHandler
    IRQ NonsecWatchdogHandler
    IRQ S32kTimerHandler
    IRQ Timer0Handler
    IRQ Timer1Handler
    IRQ DualTimerHandler
    IRQ Mhu0Handler
    IRQ Mhu1Handler
    IRQ MpcHandler
    IRQ PpcHandler
    IRQ MscHandler
    IRQ BridgeErrorHandler
    IRQ Uartrx0Handler
    IRQ Uarttx0Handler
