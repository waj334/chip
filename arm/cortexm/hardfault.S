.syntax unified
.thumb

.global HardfaultHandler
.type HardfaultHandler, %function
.thumb_func
HardfaultHandler:
#ifdef __thumb2__
    tst   lr, #4
    ite   eq
    mrseq r0, msp
    mrsne r0, psp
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
