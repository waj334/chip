#ifdef __thumb2__
.syntax unified
.thumb

// A debug stack and a saved context per core (gdbstub.maxCores, which is 2):
// on a multi-core chip each core enters DebugMonitorHandler on its own.
#if defined(SIGO_NUM_CORES) && SIGO_NUM_CORES >= 2
#define GDBSTUB_CORES 2
#else
#define GDBSTUB_CORES 1
#endif
#define GDBSTUB_STACK 1536

.section .bss.gdbstub_stack, "aw", %nobits
.balign 8
.global gdbstub_stack
gdbstub_stack:
    .space GDBSTUB_STACK * GDBSTUB_CORES
.global gdbstub_stack_top
gdbstub_stack_top:

// Layout of gdbstub.debugContext (128 bytes, 8-byte aligned):
//   +0..31:   r4..r11   (8 * uint32)
//   +32:      msp       (uint32)
//   +36:      psp       (uint32)
//   +40:      excReturn (uint32)
//   +44:      primask   (uint32)
//   +48:      basepri   (uint32)
//   +52:      control   (uint32)
//   +56:      fpActive  (uint32)
//   +60:      pad       (uint32)
//   +64..127: s16..s31  (16 * uint32)
.section .bss.gdbstub_ctx, "aw", %nobits
.balign 8
.global gdbstub_ctx
gdbstub_ctx:
    .space 128 * GDBSTUB_CORES

.section .bss.gdbstub_probe_ok, "aw", %nobits
.balign 4
.global gdbstub_probe_ok
gdbstub_probe_ok:
    .space 4

// uint32_t gdbstub_core_index(void): the calling core's index. It may
// clobber r0 alone. A multi-core platform overrides this default (core 0).
.section .text.gdbstub_core_index, "ax", %progbits
.weak gdbstub_core_index
.type gdbstub_core_index, %function
.thumb_func
gdbstub_core_index:
    movs r0, #0
    bx lr
.size gdbstub_core_index, .-gdbstub_core_index

.section .text.DebugMonitorHandler, "ax", %progbits
.global DebugMonitorHandler
.type DebugMonitorHandler, %function
.thumb_func
DebugMonitorHandler:
    mrs r1, primask
    cpsid i

    // r12 = this core's index; r0..r3 and r12 are stacked by the exception.
#if GDBSTUB_CORES > 1
    mov r3, lr
    bl gdbstub_core_index
    mov lr, r3
    and r12, r0, #(GDBSTUB_CORES - 1)
#else
    mov r12, #0
#endif
    mov r0, r1                      // r0 = primask

    ldr r1, =gdbstub_ctx
    add r1, r1, r12, lsl #7         // this core's 128-byte context
    stmia r1, {r4-r11}
    str r0, [r1, #44]

    mrs r2, msp
    mrs r3, psp
    str r2, [r1, #32]
    str r3, [r1, #36]
    str lr, [r1, #40]

    mrs r2, basepri
    mrs r3, control
    str r2, [r1, #48]
    str r3, [r1, #52]

    movs r2, #0
#ifdef __ARM_FP
    tst lr, #0x10
    bne 1f
    movs r2, #1
    add r3, r1, #64
    vstmia r3, {s16-s31}
1:
#endif
    str r2, [r1, #56]

    // Switch MSP to dedicated debug stack so paused goroutine stacks (PSP) and
    // any interrupted handler stack are never touched by the RSP loop.
    ldr r2, =gdbstub_stack_top
    movw r3, #GDBSTUB_STACK
    mul r3, r3, r12
    sub r2, r2, r3                  // this core's debug stack
    msr msp, r2
    isb sy

    // Clear BASEPRI while inside DebugMonitorHandler so the higher-priority USB
    // ISR (PRI_USB < PRI_DebugMonitor) can always preempt us, while NVIC active
    // priority blocks all lower/equal priority interrupts (app IRQs, SysTick, PendSV).
    movs r2, #0
    msr basepri, r2
    cpsie i
    isb sy

    // r4 (callee-saved, its value already in the context) keeps the core
    // index across the call; onTrap(core uint32) takes it in r0.
    mov r4, r12
    mov r0, r12
    bl gdbstub_onTrap

    cpsid i
    ldr r1, =gdbstub_ctx
    add r1, r1, r4, lsl #7

#ifdef __ARM_FP
    ldr r2, [r1, #56]
    cbz r2, 2f
    add r3, r1, #64
    vldmia r3, {s16-s31}
2:
#endif

    ldr r2, [r1, #32]
    ldr r3, [r1, #36]
    msr msp, r2
    msr psp, r3

    ldr r2, [r1, #48]
    msr basepri, r2

    ldr lr, [r1, #40]
    ldr r0, [r1, #44]
    ldmia r1, {r4-r11}

    msr primask, r0
    isb sy
    bx lr
.size DebugMonitorHandler, .-DebugMonitorHandler

// -----------------------------------------------------------------------------
// Fault-safe target memory access helpers
//
// Temporarily raises execution priority to -1 via FAULTMASK (cpsid f), disables
// MPU enforcement during HardFault/FAULTMASK (MPU_CTRL.HFNMIENA = 0), sets
// SCB->CCR.BFHFNMIGN = 1 so precise/imprecise data BusFaults are suppressed,
// executes DSB + ISB to flush write buffers, and inspects/clears SCB->CFSR.
// -----------------------------------------------------------------------------

.section .text.gdbstub_probe, "ax", %progbits

// Preserves r0, r1. Sets r4=MPU_CTRL, r5=orig MPU_CTRL, r6=orig CCR, r7=orig FAULTMASK, r12=0xFFFF.
.type .Lprobe_enter, %function
.thumb_func
.Lprobe_enter:
    mrs r7, faultmask
    cpsid f

    ldr r4, =0xE000ED94             // MPU_CTRL (RAZ/WI if no MPU)
    ldr r5, [r4]
    bic r2, r5, #2                  // Clear HFNMIENA
    str r2, [r4]

    ldr r2, =0xE000ED14             // SCB->CCR
    ldr r6, [r2]
    orr r3, r6, #0x100              // CCR.BFHFNMIGN
    str r3, [r2]

    ldr r3, =0xE000ED28             // SCB->CFSR
    movw r12, #0xFFFF               // Clear prior MMFSR | BFSR bits
    str r12, [r3]
    dsb sy
    isb sy
    bx lr

// Preserves r1, r2 (loaded value). Returns r0 = 1 on success, 0 if fault latched.
.type .Lprobe_exit, %function
.thumb_func
.Lprobe_exit:
    dsb sy
    isb sy
    ldr r3, =0xE000ED28             // SCB->CFSR
    ldr r0, [r3]
    ands r0, r0, r12
    beq 1f
    str r0, [r3]                    // W1C latched fault bits
    // Also clear SHCSR.MEMFAULTPENDED (bit 13) | BUSFAULTPENDED (bit 14) | USGFAULTPENDED (bit 12)
    // while FAULTMASK is still 1 so chips with SHCSR.*FAULTENA=1 (e.g. i.MX RT1062)
    // do not vector into BusFaultHandler when FAULTMASK/PRIMASK clear.
    ldr r3, =0xE000ED24             // SCB->SHCSR
    ldr r0, [r3]
    bic r0, r0, #0x7000
    str r0, [r3]
    movs r0, #0
    b 2f
1:
    movs r0, #1
2:
    ldr r3, =0xE000ED14             // Restore SCB->CCR
    str r6, [r3]
    str r5, [r4]                    // Restore MPU_CTRL
    dsb sy
    isb sy
    msr faultmask, r7
    isb sy
    bx lr

// uint8 gdbstub_probeRead8(uintptr addr) -> sets gdbstub_probe_ok = 1 or 0
.global gdbstub_probeRead8
.type gdbstub_probeRead8, %function
.thumb_func
gdbstub_probeRead8:
    push {r4-r7, lr}
    ldr r2, =0xFFFFF000
    cmp r0, r2
    bhs .Lread_reject
    bl .Lprobe_enter
    movs r2, #0
    ldrb r2, [r0]
    bl .Lprobe_exit
    ldr r1, =gdbstub_probe_ok
    str r0, [r1]
    cmp r0, #0
    ite eq
    moveq r0, #0
    movne r0, r2
    pop {r4-r7, pc}

// uint16 gdbstub_probeRead16(uintptr addr) -> sets gdbstub_probe_ok = 1 or 0
.global gdbstub_probeRead16
.type gdbstub_probeRead16, %function
.thumb_func
gdbstub_probeRead16:
    push {r4-r7, lr}
    ldr r2, =0xFFFFF000
    cmp r0, r2
    bhs .Lread_reject
    bl .Lprobe_enter
    movs r2, #0
    ldrh r2, [r0]
    bl .Lprobe_exit
    ldr r1, =gdbstub_probe_ok
    str r0, [r1]
    cmp r0, #0
    ite eq
    moveq r0, #0
    movne r0, r2
    pop {r4-r7, pc}

// uint32 gdbstub_probeRead32(uintptr addr) -> sets gdbstub_probe_ok = 1 or 0
.global gdbstub_probeRead32
.type gdbstub_probeRead32, %function
.thumb_func
gdbstub_probeRead32:
    push {r4-r7, lr}
    ldr r2, =0xFFFFF000
    cmp r0, r2
    bhs .Lread_reject
    bl .Lprobe_enter
    movs r2, #0
    ldr r2, [r0]
    bl .Lprobe_exit
    ldr r1, =gdbstub_probe_ok
    str r0, [r1]
    cmp r0, #0
    ite eq
    moveq r0, #0
    movne r0, r2
    pop {r4-r7, pc}

.Lread_reject:
    movs r2, #0
    ldr r1, =gdbstub_probe_ok
    str r2, [r1]
    movs r0, #0
    pop {r4-r7, pc}

// uint32 gdbstub_probeWrite8(uintptr addr, uint8 val)
.global gdbstub_probeWrite8
.type gdbstub_probeWrite8, %function
.thumb_func
gdbstub_probeWrite8:
    push {r4-r7, lr}
    ldr r2, =0xFFFFF000
    cmp r0, r2
    bhs .Lwrite_reject
    bl .Lprobe_enter
    strb r1, [r0]
    bl .Lprobe_exit
    pop {r4-r7, pc}

// uint32 gdbstub_probeWrite16(uintptr addr, uint16 val)
.global gdbstub_probeWrite16
.type gdbstub_probeWrite16, %function
.thumb_func
gdbstub_probeWrite16:
    push {r4-r7, lr}
    ldr r2, =0xFFFFF000
    cmp r0, r2
    bhs .Lwrite_reject
    bl .Lprobe_enter
    strh r1, [r0]
    bl .Lprobe_exit
    pop {r4-r7, pc}

// uint32 gdbstub_probeWrite32(uintptr addr, uint32 val)
.global gdbstub_probeWrite32
.type gdbstub_probeWrite32, %function
.thumb_func
gdbstub_probeWrite32:
    push {r4-r7, lr}
    ldr r2, =0xFFFFF000
    cmp r0, r2
    bhs .Lwrite_reject
    bl .Lprobe_enter
    str r1, [r0]
    bl .Lprobe_exit
    pop {r4-r7, pc}

.Lwrite_reject:
    movs r0, #0
    pop {r4-r7, pc}

#endif // __thumb2__
