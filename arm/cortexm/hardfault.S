.syntax unified
.thumb

// HardfaultHandler, and on ARMv7-M and later MemoryManageHandler too, pass
// the exception frame to runtime.hardfault. It returns only when it has
// redirected the frame (a nil access caught by the nilguard MPU region now
// resumes in runtime.panicmem), and the handler returns from the exception.
.global HardfaultHandler
.type HardfaultHandler, %function
.thumb_func
#ifdef __thumb2__
.global MemoryManageHandler
.type MemoryManageHandler, %function
.thumb_func
MemoryManageHandler:
#endif
HardfaultHandler:
#if defined(__thumb2__) && defined(__ARM_FP)
    // A NOCP UsageFault taken while PRIMASK=1 escalates to HardFault with
    // HFSR.FORCED (0x40000000) and CFSR.NOCP (0x00080000) set. Forward it to
    // UsageFaultHandler so lazy FPU activation works even with IRQs masked.
    ldr   r0, =0xE000ED28
    ldr   r1, [r0]
    tst   r1, #0x00080000
    beq   .Lhardfault_real
    ldr   r2, =0xE000ED2C
    mov   r1, #0x40000000
    str   r1, [r2]
    b     UsageFaultHandler
.Lhardfault_real:
#endif
#ifdef __thumb2__
    tst   lr, #4
    ite   eq
    mrseq r0, msp
    mrsne r0, psp
    push  {r4, lr}
    bl    runtime.hardfault
    pop   {r4, pc}
#else
    mov   r1, lr
    lsrs  r1, #2
    bcc   use_msp
    mrs   r0, psp
    b     1f
use_msp:
    mrs   r0, msp
1:
#endif
    bl    runtime.hardfault
2:
    b     2b

#ifdef __thumb2__
// The address runtime.hardfault resumes a nil access caught by the nilguard
// MPU region at. Go can't name a function's code as data.
.section .rodata.nilFaultResume, "a", %progbits
.balign 4
.global nilFaultResume
nilFaultResume:
    .word runtime.panicmem
#endif
