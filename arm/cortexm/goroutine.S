.syntax unified
.thumb
.text

// Call-frame information lets a debugger unwind out of PendSvHandler. Its
// return address is the EXC_RETURN value in LR; from there GDB's M-profile
// exception unwinder reads the interrupted context's hardware frame. SiGo
// firmware keeps .debug_frame, not .eh_frame.
.cfi_sections .debug_frame

// Keep these offsets in sync with runtime.goroutine on 32-bit Cortex-M:
//
//   type goroutine struct {
//       stackTop unsafe.Pointer // +0
//       __func struct {
//           f         unsafe.Pointer // +4
//           args      unsafe.Pointer // +8
//           stackSize uintptr        // +12
//       }
//       stack unsafe.Pointer // +16
//       ...
//   }
.equ GOROUTINE_STACK_TOP_OFFSET,   0
.equ GOROUTINE_STACK_SIZE_OFFSET, 12
.equ GOROUTINE_STACK_OFFSET,      16

// Keep these offsets in sync with runtime.cpuSlot on 32-bit Cortex-M:
//
//   type cpuSlot struct {
//       currentGoroutine *goroutine // +0
//       lastGoroutine    *goroutine // +4
//       lastExcReturn    uintptr    // +8
//       lastRestorePSP   uintptr    // +12
//       ...
//   }
.equ CPU_CURRENT_GOROUTINE_OFFSET, 0
.equ CPU_LAST_GOROUTINE_OFFSET,    4
.equ CPU_LAST_EXC_RETURN_OFFSET,   8
.equ CPU_LAST_RESTORE_PSP_OFFSET, 12

// Software-saved context:
//   r4-r11 + EXC_RETURN = 9 words = 36 bytes
.equ SOFTWARE_CONTEXT_SIZE,       36

// s16-s31 are software-saved only when EXC_RETURN[4] == 0.
.equ FP_HIGH_CONTEXT_SIZE,        64

// Hardware exception-frame sizes, excluding the optional 4-byte alignment pad.
.equ BASIC_EXCEPTION_FRAME_SIZE,  32
.equ FP_EXCEPTION_FRAME_SIZE,    104

// The low end of every goroutine stack is reserved for 16 canary words.
.equ STACK_GUARD_SIZE,            64

.equ XPSR_T_BIT,          0x01000000
.equ XPSR_STACK_ALIGN_BIT,     0x00000200
.equ EXC_RETURN_THREAD_PSP,     0xFFFFFFFD
.equ EXC_RETURN_THREAD_PSP_FP,  0xFFFFFFED

.equ STACKED_XPSR_OFFSET, 28
.equ SCB_ICSR_ADDR,       0xE000ED04
.equ SCB_ICSR_PENDSVSET,  0x10000000

.global runtime.cpus
.global runtime.currentCPUSlot
#ifdef SIGO_SMP
.global runtime.archSpinUnlock
#endif

.global PendSvHandler
.type PendSvHandler, %function
.thumb_func
PendSvHandler:
    .cfi_startproc
    // PendSV must run with interrupts masked while the outgoing context is
    // captured, the scheduler updates the goroutine ring, and the incoming
    // context is restored.
    cpsid i

    // Resolve this CPU core's cpuSlot ONCE and save {cpuSlot, EXC_RETURN} on
    // MSP (8-byte aligned) for reuse after schedule() and on restore.
#ifdef SIGO_SMP
    push {r0, lr}
    .cfi_def_cfa_offset 8
    .cfi_offset lr, -4
    bl runtime.currentCPUSlot
    mov r2, r0
#ifdef __thumb2__
    pop {r0, lr}
    .cfi_def_cfa_offset 0
    .cfi_restore lr
#else
    pop {r0, r3}
    .cfi_def_cfa_offset 0
    .cfi_register lr, r3
    mov lr, r3
    .cfi_restore lr
#endif
#else
    ldr r2, =runtime.cpus
#endif
    push {r2, lr}
    .cfi_def_cfa_offset 8
    .cfi_offset lr, -4
    ldr r3, [r2, #CPU_CURRENT_GOROUTINE_OFFSET]
    cmp r3, #0
    beq .Lrun_scheduler

    // Once a goroutine is running, PendSV must have interrupted Thread mode
    // using PSP.  If it ever preempts another handler, LR will contain F1/E1.
    ldr r0, =EXC_RETURN_THREAD_PSP
    cmp lr, r0
    beq .Lentry_exc_return_valid
#ifdef __ARM_FP
    ldr r0, =EXC_RETURN_THREAD_PSP_FP
    cmp lr, r0
    beq .Lentry_exc_return_valid
#endif
    b .Lbad_entry_exc_return

.Lentry_exc_return_valid:

    //--------------------------------------------------------------------------
    // Save and validate the outgoing context.
    //--------------------------------------------------------------------------
    mrs r1, psp                         // r1 = hardware exception-frame base

    // r0 = allocation base
    // r2 = allocation end
    ldr r0, [r3, #GOROUTINE_STACK_OFFSET]
    ldr r2, [r3, #GOROUTINE_STACK_SIZE_OFFSET]
    adds r2, r0, r2

    // PSP itself must already lie inside the outgoing stack allocation.  This
    // catches an overflow caused by hardware exception stacking before PendSV
    // writes another byte.
    cmp r1, r0
    blo .Loutgoing_stack_overflow
    cmp r1, r2
    bhs .Loutgoing_stack_overflow

    // Verify that the complete hardware-created frame lies below allocation
    // end.  The optional alignment word is indicated by stacked xPSR[9].
#ifdef __ARM_FP
    tst lr, #0x10
    beq .Lvalidate_outgoing_fp_frame
#endif

.Lvalidate_outgoing_basic_frame:
    // Require PSP + 32 <= allocation end before reading stacked xPSR.
    // Use only low registers here so this path also assembles for ARMv6-M.
    mov r0, r1
    adds r0, r0, #BASIC_EXCEPTION_FRAME_SIZE
    cmp r0, r2
    bhi .Loutgoing_stack_overflow

    ldr r0, [r1, #28]                  // stacked xPSR
    ldr r2, =XPSR_STACK_ALIGN_BIT
    tst r0, r2
    beq .Lvalidate_outgoing_save_space

    // Alignment pad present: require PSP + 36 <= allocation end.
    ldr r0, [r3, #GOROUTINE_STACK_OFFSET]
    ldr r2, [r3, #GOROUTINE_STACK_SIZE_OFFSET]
    adds r2, r0, r2
    mov r0, r1
    adds r0, r0, #(BASIC_EXCEPTION_FRAME_SIZE + 4)
    cmp r0, r2
    bhi .Loutgoing_stack_overflow
    b .Lvalidate_outgoing_save_space

.Loutgoing_stack_overflow:
    b .Lstack_overflow

#ifdef __ARM_FP
.Lvalidate_outgoing_fp_frame:
    // Require PSP + 104 <= allocation end.
    mov r12, r1
    add r12, r12, #FP_EXCEPTION_FRAME_SIZE
    cmp r12, r2
    bhi .Lstack_overflow

    // xPSR is at +28 even for an extended frame.
    ldr r12, [r1, #STACKED_XPSR_OFFSET]
    ldr r2, =XPSR_STACK_ALIGN_BIT
    tst r12, r2
    beq .Lvalidate_outgoing_save_space

    // Alignment pad present: require PSP + 108 <= allocation end.
    ldr r2, [r3, #GOROUTINE_STACK_SIZE_OFFSET]
    adds r2, r0, r2
    mov r12, r1
    add r12, r12, #(FP_EXCEPTION_FRAME_SIZE + 4)
    cmp r12, r2
    bhi .Lstack_overflow
#endif

.Lvalidate_outgoing_save_space:
    // Reload allocation base because the frame checks use r0 as a scratch.
    ldr r0, [r3, #GOROUTINE_STACK_OFFSET]

    // Compute the stack pointer that the software save is about to produce.
    // Do this before VSTMDB/STMDB so an overflow cannot corrupt a neighbor.
    mov r2, r1
    subs r2, r2, #SOFTWARE_CONTEXT_SIZE
#ifdef __ARM_FP
    tst lr, #0x10
    it eq
    subeq r2, r2, #FP_HIGH_CONTEXT_SIZE
#endif

    // The prospective saved SP must remain above the 64-byte guard region.
    adds r0, r0, #STACK_GUARD_SIZE
    cmp r2, r0
    blo .Loutgoing_stack_overflow

#ifdef __thumb2__
#ifdef __ARM_FP
    // Save s16-s31 first.  The integer block is then pushed beneath it, so the
    // restore path reads r4-r11/EXC_RETURN first and the FP block second.
    tst lr, #0x10
    it eq
    vstmdbeq r1!, {s16-s31}
#endif
    stmdb r1!, {r4-r11, lr}
#else
    // ARMv6-M has no supported FPU target here.  Reserve and populate the same
    // nine-word integer context used by initGoroutine.
    subs r1, r1, #SOFTWARE_CONTEXT_SIZE

    str r4, [r1, #0]
    str r5, [r1, #4]
    str r6, [r1, #8]
    str r7, [r1, #12]

    mov r2, r8
    str r2, [r1, #16]
    mov r2, r9
    str r2, [r1, #20]
    mov r2, r10
    str r2, [r1, #24]
    mov r2, r11
    str r2, [r1, #28]
    mov r2, lr
    str r2, [r1, #32]
#endif

    // Publish the outgoing software-context base only after the full save has
    // completed successfully.
    str r1, [r3, #GOROUTINE_STACK_TOP_OFFSET]

.Lrun_scheduler:
    //--------------------------------------------------------------------------
    // The outgoing context is now durable.  The scheduler may safely change
    // currentGoroutine/lastGoroutine and unlink an exiting goroutine.
    // MSP already holds {cpuSlot, entry_EXC_RETURN} (8-byte aligned).
    //--------------------------------------------------------------------------
    bl runtime.schedule

    // schedule() returns false when the interrupted goroutine should continue.
    // Its callee-saved integer and FP registers are still live in the CPU, and
    // PSP still points at its hardware exception frame, so no restore is needed.
    cmp r0, #0
    beq .Lrestore_and_return

    // Reload cached cpuSlot from MSP and check incoming vs outgoing goroutine.
    ldr r1, [sp, #0]
    ldr r2, [r1, #CPU_CURRENT_GOROUTINE_OFFSET]
    ldr r3, [r1, #CPU_LAST_GOROUTINE_OFFSET]
    cmp r3, r2
    beq .Lrestore_and_return

.Lrestore_incoming:
    //--------------------------------------------------------------------------
    // Validate the incoming saved context before loading any callee-saved regs.
    // r2 already holds this core's incoming currentGoroutine.
    //--------------------------------------------------------------------------
    cmp r2, #0
    beq .Lbad_saved_context

    ldr r0, [r2, #GOROUTINE_STACK_TOP_OFFSET]  // candidate software-context base
    movs r1, #1
    tst r0, r1
    bne .Lrestore_coop_in_pendsv

    ldr r1, [r2, #GOROUTINE_STACK_OFFSET]      // allocation base
    ldr r3, [r2, #GOROUTINE_STACK_SIZE_OFFSET]
    adds r3, r1, r3                            // allocation end

    // Saved SP must be above the guard and leave room for the 9-word software
    // context before we read its saved EXC_RETURN word.
    adds r1, r1, #STACK_GUARD_SIZE
    cmp r0, r1
    blo .Lstack_overflow

    mov r1, r0
    adds r1, r1, #SOFTWARE_CONTEXT_SIZE
    cmp r1, r3
    bhi .Lstack_overflow

    // With an 8-byte-aligned hardware frame and a 36-byte software frame, the
    // saved software-context base is naturally 4 modulo 8.
    movs r1, #7
    ands r1, r0
    cmp r1, #4
    bne .Lbad_saved_context

    // Validate the saved EXC_RETURN before it controls FP frame interpretation.
    ldr r1, [r0, #32]
    ldr r2, =EXC_RETURN_THREAD_PSP
    cmp r1, r2
    beq .Lvalidate_incoming_basic_frame
#ifdef __ARM_FP
    ldr r2, =EXC_RETURN_THREAD_PSP_FP
    cmp r1, r2
    beq .Lvalidate_incoming_fp_frame
#endif
    b .Lbad_saved_context

.Lvalidate_incoming_basic_frame:
    // Layout from saved SP:
    //   +0   software r4-r11/EXC_RETURN (36 bytes)
    //   +36  basic hardware frame       (32 bytes)
    //   +68  optional alignment pad
    mov r2, r0
    adds r2, r2, #(SOFTWARE_CONTEXT_SIZE + BASIC_EXCEPTION_FRAME_SIZE)
    cmp r2, r3
    bhi .Lstack_overflow

    ldr r2, [r0, #(SOFTWARE_CONTEXT_SIZE + 28)] // stacked xPSR at +64
    ldr r1, =XPSR_T_BIT
    tst r2, r1
    beq .Lbad_stacked_xpsr

    ldr r1, =XPSR_STACK_ALIGN_BIT
    tst r2, r1
    beq .Lrestore_integer_context

    mov r2, r0
    adds r2, r2, #(SOFTWARE_CONTEXT_SIZE + BASIC_EXCEPTION_FRAME_SIZE + 4)
    cmp r2, r3
    bhi .Lstack_overflow
    b .Lrestore_integer_context

#ifdef __ARM_FP
.Lvalidate_incoming_fp_frame:
    // Layout:
    //   +0    r4-r11/EXC_RETURN       36 bytes
    //   +36   s16-s31                 64 bytes
    //   +100  hardware extended frame 104 bytes
    //   +204  optional alignment word
    mov r2, r0
    add r2, r2, #(SOFTWARE_CONTEXT_SIZE + FP_HIGH_CONTEXT_SIZE + FP_EXCEPTION_FRAME_SIZE)
    cmp r2, r3
    bhi .Lstack_overflow

    // 36 + 64 + 28 = 128.
    ldr r2, [r0, #(SOFTWARE_CONTEXT_SIZE + FP_HIGH_CONTEXT_SIZE + STACKED_XPSR_OFFSET)]
    ldr r1, =XPSR_T_BIT
    tst r2, r1
    beq .Lbad_stacked_xpsr

    ldr r1, =XPSR_STACK_ALIGN_BIT
    tst r2, r1
    beq .Lrestore_integer_context

    mov r2, r0
    add r2, r2, #(SOFTWARE_CONTEXT_SIZE + FP_HIGH_CONTEXT_SIZE + FP_EXCEPTION_FRAME_SIZE + 4)
    cmp r2, r3
    bhi .Lstack_overflow
#endif

.Lrestore_integer_context:
#ifdef __thumb2__
    ldmia r0!, {r4-r12}                // r12 receives saved EXC_RETURN
    mov lr, r12
    // LR now holds the incoming EXC_RETURN but PSP still points at the
    // outgoing frame: there is no consistent caller until PSP is switched.
    .cfi_undefined lr

#ifdef __ARM_FP
    tst lr, #0x10
    it eq
    vldmiaeq r0!, {s16-s31}
#endif
#else
    ldr r4, [r0, #0]
    ldr r5, [r0, #4]
    ldr r6, [r0, #8]
    ldr r7, [r0, #12]

    ldr r3, [r0, #16]
    mov r8, r3
    ldr r3, [r0, #20]
    mov r9, r3
    ldr r3, [r0, #24]
    mov r10, r3
    ldr r3, [r0, #28]
    mov r11, r3
    ldr r3, [r0, #32]
    mov lr, r3
    .cfi_undefined lr
    adds r0, r0, #SOFTWARE_CONTEXT_SIZE
#endif

.Lfinish_restore:
    // Record the exact state used for exception return in this core's cached
    // cpuSlot and pop {cpuSlot, old_EXC_RETURN} from MSP.
    ldr r2, [sp, #0]
    add sp, sp, #8
    .cfi_def_cfa_offset 0
    mov r3, lr
    str r3, [r2, #CPU_LAST_EXC_RETURN_OFFSET]
    str r0, [r2, #CPU_LAST_RESTORE_PSP_OFFSET]

    msr psp, r0
    // The caller is now the incoming goroutine, described by LR and PSP.
    .cfi_same_value lr
    isb
    cpsie i
    bx lr

.Lrestore_coop_in_pendsv:
    //--------------------------------------------------------------------------
    // Promote a cooperatively-saved goroutine (bit 0 of stackTop == 1) to an
    // exception-return frame so PendSV can resume it cleanly after preemption.
    // r0 = tagged stackTop, r2 = incoming *goroutine.
    //--------------------------------------------------------------------------
#ifdef __thumb2__
    and r12, r0, #3                            // r12 = tag bits (1=int, 3=fp)
    bic r0, r0, #3                             // r0 = clean cooperative SP
    ldr r1, [r2, #GOROUTINE_STACK_OFFSET]
    ldr r3, [r2, #GOROUTINE_STACK_SIZE_OFFSET]
    adds r3, r1, r3                            // allocation end
    adds r1, r1, #STACK_GUARD_SIZE             // guard top
    cmp r0, r1
    blo .Lstack_overflow
    add r2, r0, #SOFTWARE_CONTEXT_SIZE
    cmp r2, r3
    bhi .Lstack_overflow

    // Save {guardTop, tag} on MSP temporarily while loading callee-saved regs.
    push {r1, r12}
    .cfi_adjust_cfa_offset 8

    ldmia r0!, {r4-r11, r12}                   // r12 = saved return LR
    mov r2, r12
    pop {r1, r3}                               // r1 = guardTop, r3 = tag
    .cfi_adjust_cfa_offset -8

#ifdef __ARM_FP
    tst r3, #2
    beq .Lcoop_promote_basic
    vldmia r0!, {s16-s31}
    // Synthesize an 8-byte-aligned 104-byte FP exception frame so hardware
    // preserves CONTROL.FPCA = 1 across exception return.
    ldr r12, =XPSR_T_BIT
    tst r0, #4
    itt ne
    subne r0, r0, #4
    orrne r12, r12, #XPSR_STACK_ALIGN_BIT
    sub r0, r0, #FP_EXCEPTION_FRAME_SIZE
    cmp r0, r1
    blo .Lstack_overflow
    movs r3, #1
    str r3, [r0, #0]                           // stacked r0 = true
    movs r3, #0
    str r3, [r0, #4]                           // r1
    str r3, [r0, #8]                           // r2
    str r3, [r0, #12]                          // r3
    str r3, [r0, #16]                          // r12
    str r2, [r0, #20]                          // lr (with Thumb bit)
    bic r3, r2, #1
    str r3, [r0, #24]                          // pc (Thumb bit cleared)
    str r12, [r0, #28]                         // xPSR
    // Zero caller-saved s0-s15, FPSCR, reserved (18 words at +32..+100).
    movs r3, #0
    add r1, r0, #32
    add r12, r0, #FP_EXCEPTION_FRAME_SIZE
.Lcoop_zero_fp_frame:
    str r3, [r1], #4
    cmp r1, r12
    blo .Lcoop_zero_fp_frame
    ldr lr, =EXC_RETURN_THREAD_PSP_FP
    .cfi_undefined lr
    b .Lfinish_restore
#endif

.Lcoop_promote_basic:
    ldr r12, =XPSR_T_BIT
    tst r0, #4
    itt ne
    subne r0, r0, #4
    orrne r12, r12, #XPSR_STACK_ALIGN_BIT
    sub r0, r0, #BASIC_EXCEPTION_FRAME_SIZE
    cmp r0, r1
    blo .Lstack_overflow
    movs r3, #1
    str r3, [r0, #0]                           // stacked r0 = true
    movs r3, #0
    str r3, [r0, #4]                           // r1
    str r3, [r0, #8]                           // r2
    str r3, [r0, #12]                          // r3
    str r3, [r0, #16]                          // r12
    str r2, [r0, #20]                          // lr
    bic r3, r2, #1
    str r3, [r0, #24]                          // pc
    str r12, [r0, #28]                         // xPSR
    ldr lr, =EXC_RETURN_THREAD_PSP
    .cfi_undefined lr
    b .Lfinish_restore
#else
    // ARMv6-M (Thumb-1, no FPU): tag is always 1.
    movs r1, #3
    bics r0, r0, r1
    ldr r1, [r2, #GOROUTINE_STACK_OFFSET]
    ldr r3, [r2, #GOROUTINE_STACK_SIZE_OFFSET]
    adds r3, r1, r3
    adds r1, r1, #STACK_GUARD_SIZE
    cmp r0, r1
    blo .Lstack_overflow
    mov r2, r0
    adds r2, r2, #SOFTWARE_CONTEXT_SIZE
    cmp r2, r3
    bhi .Lstack_overflow

    push {r1}
    .cfi_adjust_cfa_offset 4
    ldr r4, [r0, #0]
    ldr r5, [r0, #4]
    ldr r6, [r0, #8]
    ldr r7, [r0, #12]
    ldr r3, [r0, #16]
    mov r8, r3
    ldr r3, [r0, #20]
    mov r9, r3
    ldr r3, [r0, #24]
    mov r10, r3
    ldr r3, [r0, #28]
    mov r11, r3
    ldr r2, [r0, #32]                          // r2 = saved lr
    adds r0, r0, #SOFTWARE_CONTEXT_SIZE
    pop {r1}                                   // r1 = guardTop
    .cfi_adjust_cfa_offset -4

    ldr r3, =XPSR_T_BIT
    movs r1, #4
    tst r0, r1
    beq .Lcoop_t1_aligned
    subs r0, r0, #4
    ldr r1, =XPSR_STACK_ALIGN_BIT
    orrs r3, r3, r1
.Lcoop_t1_aligned:
    subs r0, r0, #BASIC_EXCEPTION_FRAME_SIZE
    movs r1, #1
    str r1, [r0, #0]                           // stacked r0 = true
    movs r1, #0
    str r1, [r0, #4]
    str r1, [r0, #8]
    str r1, [r0, #12]
    str r1, [r0, #16]
    str r2, [r0, #20]                          // lr
    lsrs r1, r2, #1
    lsls r1, r1, #1
    str r1, [r0, #24]                          // pc (Thumb bit cleared)
    str r3, [r0, #28]                          // xPSR
    ldr r1, =EXC_RETURN_THREAD_PSP
    mov lr, r1
    .cfi_undefined lr
    b .Lfinish_restore
#endif

.Lrestore_and_return:
#ifdef __thumb2__
    pop {r1, lr}
    .cfi_def_cfa_offset 0
    .cfi_restore lr
#else
    pop {r1, r2}
    .cfi_def_cfa_offset 0
    .cfi_register lr, r2
    mov lr, r2
    .cfi_restore lr
#endif
    cpsie i
    bx lr

// Distinct breakpoints make the failing invariant obvious when debugging.
.Lbad_entry_exc_return:
    bkpt #1                            // PendSV entered from invalid mode/stack
    b .Lbad_entry_exc_return

.Lbad_saved_context:
    bkpt #0                            // malformed saved software context
    b .Lbad_saved_context

.Lbad_stacked_xpsr:
    bkpt #2                            // stacked xPSR has T-bit clear
    b .Lbad_stacked_xpsr

.Lstack_overflow:
    bkpt #3                            // stack bounds/guard violation
    b .Lstack_overflow
    .cfi_endproc

.size PendSvHandler, .-PendSvHandler
.align 4

//------------------------------------------------------------------------------
// Voluntary cooperative goroutine switching (runtime.archCoopSwitch*).
//
// Saves only AAPCS callee-saved registers ({r4-r11, lr}, plus {s16-s31} when
// CONTROL.FPCA == 1) on PSP and tags goroutine.stackTop bit 0 = 1 (bit 1 = FP),
// avoiding PendSV hardware exception stacking and validation on voluntary parks.
//------------------------------------------------------------------------------
.global runtime.archCoopSwitchReady
.type runtime.archCoopSwitchReady, %function
.thumb_func
runtime.archCoopSwitchReady:
    movs r0, #1
    bx lr
.size runtime.archCoopSwitchReady, .-runtime.archCoopSwitchReady

// bool runtime.archCoopSwitch(outgoing=r0, next=r1, savedPrimask=r2, activeCorePtr=r3)
// PRECONDITION: Thread mode on PSP, interrupts masked (cpsid i),
//               schedulerSpinLock held on SMP, next.stackTop & 1 != 0.
.global runtime.archCoopSwitch
.type runtime.archCoopSwitch, %function
.thumb_func
runtime.archCoopSwitch:
#ifdef __thumb2__
#ifdef __ARM_FP
    mrs  r12, control
    tst  r12, #4                               // CONTROL.FPCA?
    beq  .Lcoop_save_int
    vstmdb sp!, {s16-s31}
    movs r12, #3                               // tag: coop + s16-s31
    b    .Lcoop_push_int
.Lcoop_save_int:
    movs r12, #1                               // tag: coop integer
.Lcoop_push_int:
#else
    movs r12, #1
#endif
    stmdb sp!, {r4-r11, lr}

    // Guard check before publishing outgoing.stackTop.
    ldr  r4, [r0, #GOROUTINE_STACK_OFFSET]
    adds r4, r4, #STACK_GUARD_SIZE
    cmp  sp, r4
    blo  .Lcoop_stack_overflow

    mov  r4, sp
    orr  r4, r4, r12
    str  r4, [r0, #GOROUTINE_STACK_TOP_OFFSET]

    // Switch SP to next's stack before releasing outgoing on SMP.
    ldr  r4, [r1, #GOROUTINE_STACK_TOP_OFFSET] // r4 = next tagged SP
    bic  r5, r4, #3
    mov  sp, r5
    mov  r5, r2                                // r5 = savedPrimask

#ifdef SIGO_SMP
    dmb  sy
    movs r0, #0xFF                             // int8(-1)
    strb r0, [r3]                              // outgoing.activeCore = -1
    movs r0, #0                                // lockIDSched = 0
    bl   runtime.archSpinUnlock
#endif

    mov  r0, sp
    mov  r1, r4                                // r1 = next tagged SP
    mov  r2, r5                                // r2 = savedPrimask
    ldmia r0!, {r4-r11, r12}
    mov  lr, r12
#ifdef __ARM_FP
    tst  r1, #2
    beq  .Lcoop_no_fp_restore
    vldmia r0!, {s16-s31}
    b    .Lcoop_fp_done
.Lcoop_no_fp_restore:
    mrs  r3, control
    tst  r3, #4
    beq  .Lcoop_fp_done
    bic  r3, r3, #4
    msr  control, r3
    isb
.Lcoop_fp_done:
#endif
    mov  sp, r0
    movs r0, #1
    msr  primask, r2
    bx   lr
#else
    // ARMv6-M (Thumb-1, no FPU)
    sub  sp, sp, #SOFTWARE_CONTEXT_SIZE
    str  r4, [sp, #0]
    str  r5, [sp, #4]
    str  r6, [sp, #8]
    str  r7, [sp, #12]
    mov  r4, r8
    str  r4, [sp, #16]
    mov  r4, r9
    str  r4, [sp, #20]
    mov  r4, r10
    str  r4, [sp, #24]
    mov  r4, r11
    str  r4, [sp, #28]
    mov  r4, lr
    str  r4, [sp, #32]

    ldr  r4, [r0, #GOROUTINE_STACK_OFFSET]
    adds r4, r4, #STACK_GUARD_SIZE
    mov  r5, sp
    cmp  r5, r4
    blo  .Lcoop_stack_overflow

    movs r4, #1
    orrs r5, r5, r4
    str  r5, [r0, #GOROUTINE_STACK_TOP_OFFSET]

    ldr  r4, [r1, #GOROUTINE_STACK_TOP_OFFSET]
    movs r5, #3
    bics r4, r4, r5
    mov  sp, r4
    mov  r5, r2                                // r5 = savedPrimask

#ifdef SIGO_SMP
    dmb  sy
    movs r0, #0xFF
    strb r0, [r3]
    movs r0, #0
    bl   runtime.archSpinUnlock
#endif

    mov  r0, sp
    mov  r2, r5
    ldr  r4, [r0, #0]
    ldr  r5, [r0, #4]
    ldr  r6, [r0, #8]
    ldr  r7, [r0, #12]
    ldr  r1, [r0, #16]
    mov  r8, r1
    ldr  r1, [r0, #20]
    mov  r9, r1
    ldr  r1, [r0, #24]
    mov  r10, r1
    ldr  r1, [r0, #28]
    mov  r11, r1
    ldr  r1, [r0, #32]
    mov  lr, r1
    adds r0, r0, #SOFTWARE_CONTEXT_SIZE
    mov  sp, r0
    movs r0, #1
    msr  primask, r2
    bx   lr
#endif

.Lcoop_stack_overflow:
    bkpt #3
    b    .Lcoop_stack_overflow
.size runtime.archCoopSwitch, .-runtime.archCoopSwitch

// bool runtime.archCoopSwitchToPendSV(outgoing=r0, slot=r1, idleScratchSP=r2, activeCorePtr=r3)
// Saves outgoing cooperatively, switches PSP to this core's private idle
// scratch area, clears slot.currentGoroutine so PendSV skips re-saving
// outgoing, releases schedulerSpinLock, and enters PendSV to restore next.
.global runtime.archCoopSwitchToPendSV
.type runtime.archCoopSwitchToPendSV, %function
.thumb_func
runtime.archCoopSwitchToPendSV:
#ifdef __thumb2__
#ifdef __ARM_FP
    mrs  r12, control
    tst  r12, #4
    beq  .Lcoop_pendsv_int
    vstmdb sp!, {s16-s31}
    movs r12, #3
    b    .Lcoop_pendsv_push
.Lcoop_pendsv_int:
    movs r12, #1
.Lcoop_pendsv_push:
#else
    movs r12, #1
#endif
    stmdb sp!, {r4-r11, lr}

    ldr  r4, [r0, #GOROUTINE_STACK_OFFSET]
    adds r4, r4, #STACK_GUARD_SIZE
    cmp  sp, r4
    blo  .Lcoop_stack_overflow

    mov  r4, sp
    orr  r4, r4, r12
    str  r4, [r0, #GOROUTINE_STACK_TOP_OFFSET]

    // Switch PSP to this core's private idle scratch area so PendSV hardware
    // stacking cannot touch outgoing's stack after outgoing.activeCore = -1.
    mov  sp, r2
    movs r4, #0
    str  r4, [r1, #CPU_CURRENT_GOROUTINE_OFFSET]
    str  r4, [r1, #CPU_LAST_GOROUTINE_OFFSET]
#ifdef SIGO_SMP
    dmb  sy
#endif
    movs r4, #0xFF
    strb r4, [r3]                              // outgoing.activeCore = -1
#ifdef SIGO_SMP
    movs r0, #0
    bl   runtime.archSpinUnlock
#endif
    ldr  r0, =SCB_ICSR_ADDR
    ldr  r1, =SCB_ICSR_PENDSVSET
    str  r1, [r0]
    dsb
    isb
    cpsie i
.Lcoop_wait_pendsv:
    b    .Lcoop_wait_pendsv
#else
    // ARMv6-M (Thumb-1, no FPU)
    sub  sp, sp, #SOFTWARE_CONTEXT_SIZE
    str  r4, [sp, #0]
    str  r5, [sp, #4]
    str  r6, [sp, #8]
    str  r7, [sp, #12]
    mov  r4, r8
    str  r4, [sp, #16]
    mov  r4, r9
    str  r4, [sp, #20]
    mov  r4, r10
    str  r4, [sp, #24]
    mov  r4, r11
    str  r4, [sp, #28]
    mov  r4, lr
    str  r4, [sp, #32]

    ldr  r4, [r0, #GOROUTINE_STACK_OFFSET]
    adds r4, r4, #STACK_GUARD_SIZE
    mov  r5, sp
    cmp  r5, r4
    blo  .Lcoop_stack_overflow

    movs r4, #1
    orrs r5, r5, r4
    str  r5, [r0, #GOROUTINE_STACK_TOP_OFFSET]

    mov  sp, r2
    movs r4, #0
    str  r4, [r1, #CPU_CURRENT_GOROUTINE_OFFSET]
    str  r4, [r1, #CPU_LAST_GOROUTINE_OFFSET]
#ifdef SIGO_SMP
    dmb  sy
#endif
    movs r4, #0xFF
    strb r4, [r3]
#ifdef SIGO_SMP
    movs r0, #0
    bl   runtime.archSpinUnlock
#endif
    ldr  r0, =SCB_ICSR_ADDR
    ldr  r1, =SCB_ICSR_PENDSVSET
    str  r1, [r0]
    dsb
    isb
    cpsie i
.Lcoop_wait_pendsv_t1:
    b    .Lcoop_wait_pendsv_t1
#endif
.size runtime.archCoopSwitchToPendSV, .-runtime.archCoopSwitchToPendSV
.align 4
