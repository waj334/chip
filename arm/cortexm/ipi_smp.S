.syntax unified
.thumb
.text

#ifdef SIGO_SMP

// void cortexm_handle_ipi(uint32_t reason)
//
// Invoked from a platform's cross-core IPI ISR on MSP. Spills callee-saved
// registers r4-r11 (and s16-s31 when an FPU is enabled) onto MSP so that if
// this IPI is servicing a GC Stop-The-World request, the collector core's
// conservative scan of [stwSavedMSP .. mspTop] and [stwSavedPSP .. stackEnd]
// observes every live register root on this core.
.global cortexm_handle_ipi
.type cortexm_handle_ipi, %function
.thumb_func
cortexm_handle_ipi:
#ifdef __thumb2__
    push {r4-r11, lr}
#ifdef __ARM_FP
    // Only spill s16-s31 when CPACR enables the FPU on this core; otherwise
    // vpush would raise a NOCP UsageFault inside the IPI ISR (and integer
    // goroutines have no live hardware VFP state anyway).
    ldr r4, =0xE000ED88
    ldr r4, [r4]
    tst r4, #0x00F00000
    it ne
    vpushne {s16-s31}
#endif
    // Keep MSP 8-byte aligned across the Go call (9 words = 36 bytes pushed -> pad 4 bytes).
    sub sp, sp, #4
    mrs r1, psp
    mov r2, sp
    bl runtime.handleIPI
    add sp, sp, #4
#ifdef __ARM_FP
    tst r4, #0x00F00000
    it ne
    vpopne {s16-s31}
#endif
    pop {r4-r11, pc}
#else
    // ARMv6-M Thumb-1 path (9 words + 1 alignment word = 10 words = 40 bytes, 8-byte aligned).
    push {r3, r4, r5, r6, r7, lr}
    mov r4, r8
    mov r5, r9
    mov r6, r10
    mov r7, r11
    push {r4, r5, r6, r7}

    mrs r1, psp
    mov r2, sp
    bl runtime.handleIPI

    pop {r4, r5, r6, r7}
    mov r8, r4
    mov r9, r5
    mov r10, r6
    mov r11, r7
    pop {r3, r4, r5, r6, r7, pc}
#endif
.size cortexm_handle_ipi, .-cortexm_handle_ipi
.align 4

#endif
