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
