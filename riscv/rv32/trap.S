// Trap entry and goroutine context switch for RV32 machine mode.
//
// Every trap saves the full integer context (except sp, gp and tp) plus mepc
// and mstatus as a 128-byte frame on the interrupted stack, then runs the Go
// trap handler on the dedicated trap stack. Traps never nest: the hart clears
// mstatus.MIE on entry and mret restores it from MPIE.
//
// A pending context switch (rv32_switchPending, set by gosched) is taken
// after the handler: runtime.schedule picks the next goroutine and the trap
// returns through that goroutine's saved frame. A new goroutine starts from
// a frame built by initGoroutine (goroutine.go) in the same layout.

// Keep in sync with runtime.goroutine and runtime.cpuSlot (32-bit).
.equ GOROUTINE_STACK_TOP_OFFSET,   0
.equ CPU_CURRENT_GOROUTINE_OFFSET, 0
.equ CPU_LAST_GOROUTINE_OFFSET,    4

// Keep in sync with trapFrame in goroutine.go.
.equ FRAME_SIZE,    128
.equ FRAME_MEPC,    112
.equ FRAME_MSTATUS, 116

// Cooperative switch frame layout (16-byte aligned, matches coro.S).
.equ COOP_FRAME_SIZE,        64
.equ MSTATUS_MPPM_MPIE,      0x1880

.section .text.trap, "ax", @progbits

// Vector table for mtvec's vectored mode: 32 entries, 256-byte aligned
// (ESP32 cores ignore the low 8 bits of mtvec). Each entry is one
// uncompressed jump; __trap_vector reads mcause itself.
.balign 256
.global __trap_vectors
.type __trap_vectors, @function
__trap_vectors:
    .option push
    .option norvc
    .rept 32
    j __trap_vector
    .endr
    .option pop
.size __trap_vectors, .-__trap_vectors

.balign 4
.global __trap_vector
.type __trap_vector, @function
__trap_vector:
    addi sp, sp, -FRAME_SIZE
    sw ra,   0(sp)
    sw t0,   4(sp)
    sw t1,   8(sp)
    sw t2,  12(sp)
    sw s0,  16(sp)
    sw s1,  20(sp)
    sw a0,  24(sp)
    sw a1,  28(sp)
    sw a2,  32(sp)
    sw a3,  36(sp)
    sw a4,  40(sp)
    sw a5,  44(sp)
    sw a6,  48(sp)
    sw a7,  52(sp)
    sw s2,  56(sp)
    sw s3,  60(sp)
    sw s4,  64(sp)
    sw s5,  68(sp)
    sw s6,  72(sp)
    sw s7,  76(sp)
    sw s8,  80(sp)
    sw s9,  84(sp)
    sw s10, 88(sp)
    sw s11, 92(sp)
    sw t3,  96(sp)
    sw t4, 100(sp)
    sw t5, 104(sp)
    sw t6, 108(sp)
    csrr t0, mepc
    sw t0, FRAME_MEPC(sp)
    csrr t0, mstatus
    sw t0, FRAME_MSTATUS(sp)

#ifdef SIGO_SMP
    // s0 = outgoing trapFrame, s1 = (mhartid & 3) * 4, s2 = &cpus[coreID()].
    // All three are callee-saved and already saved in the outgoing trapFrame.
    mv s0, sp
    csrr t2, mhartid
    andi t2, t2, 3
    slli s1, t2, 2

    li t0, 1
    la t1, rv32_inTrap
    add t1, t1, s1
    sw t0, 0(t1)

    la t1, rv32_trapFrameSP
    add t1, t1, s1
    sw s0, 0(t1)

    la sp, __trap_stack_top
    la t3, __trap_stack_one
    la t4, __trap_stack_bottom
    sub t3, t3, t4
1:
    beqz t2, 2f
    sub sp, sp, t3
    addi t2, t2, -1
    j 1b
2:
    call runtime.currentCPUSlot
    mv s2, a0
    lw t1, CPU_CURRENT_GOROUTINE_OFFSET(s2)
    beqz t1, 3f
    sw s0, GOROUTINE_STACK_TOP_OFFSET(t1)
3:
    csrr a0, mcause
    mv a1, s0
    call rv32_trap

    la t0, rv32_switchPending
    add t0, t0, s1
    lw t1, 0(t0)
    beqz t1, .Lrestore
    sw zero, 0(t0)

    // schedule returns false when the interrupted goroutine continues.
    call runtime.schedule
    beqz a0, .Lrestore

    lw t1, CPU_CURRENT_GOROUTINE_OFFSET(s2)
    lw t2, CPU_LAST_GOROUTINE_OFFSET(s2)
    beq t1, t2, .Lrestore
    beqz t1, .Lbad_context
    lw s0, GOROUTINE_STACK_TOP_OFFSET(t1)

.Lrestore:
    la t1, rv32_inTrap
    add t1, t1, s1
    sw zero, 0(t1)
    andi t0, s0, 1
    bnez t0, .Lrestore_coop
    mv sp, s0
#else
    li t0, 1
    la t1, rv32_inTrap
    sw t0, 0(t1)

    // Publish the outgoing context before anything can switch goroutines.
    la t0, runtime.cpus
    lw t1, CPU_CURRENT_GOROUTINE_OFFSET(t0)
    beqz t1, 1f
    sw sp, GOROUTINE_STACK_TOP_OFFSET(t1)
1:
    // s0 holds the frame to return through; it survives the calls below.
    mv s0, sp
    la sp, __trap_stack_top

    csrr a0, mcause
    mv a1, s0
    call rv32_trap

    la t0, rv32_switchPending
    lw t1, 0(t0)
    beqz t1, .Lrestore
    sw zero, 0(t0)

    // schedule returns false when the interrupted goroutine continues.
    call runtime.schedule
    beqz a0, .Lrestore

    la t0, runtime.cpus
    lw t1, CPU_CURRENT_GOROUTINE_OFFSET(t0)
    lw t2, CPU_LAST_GOROUTINE_OFFSET(t0)
    beq t1, t2, .Lrestore
    beqz t1, .Lbad_context
    lw s0, GOROUTINE_STACK_TOP_OFFSET(t1)

.Lrestore:
    la t1, rv32_inTrap
    sw zero, 0(t1)
    andi t0, s0, 1
    bnez t0, .Lrestore_coop
    mv sp, s0
#endif

    lw t0, FRAME_MEPC(sp)
    csrw mepc, t0
    lw t0, FRAME_MSTATUS(sp)
    csrw mstatus, t0

    lw ra,   0(sp)
    lw t1,   8(sp)
    lw t2,  12(sp)
    lw s0,  16(sp)
    lw s1,  20(sp)
    lw a0,  24(sp)
    lw a1,  28(sp)
    lw a2,  32(sp)
    lw a3,  36(sp)
    lw a4,  40(sp)
    lw a5,  44(sp)
    lw a6,  48(sp)
    lw a7,  52(sp)
    lw s2,  56(sp)
    lw s3,  60(sp)
    lw s4,  64(sp)
    lw s5,  68(sp)
    lw s6,  72(sp)
    lw s7,  76(sp)
    lw s8,  80(sp)
    lw s9,  84(sp)
    lw s10, 88(sp)
    lw s11, 92(sp)
    lw t3,  96(sp)
    lw t4, 100(sp)
    lw t5, 104(sp)
    lw t6, 108(sp)
    lw t0,   4(sp)
    addi sp, sp, FRAME_SIZE
    mret

// Resume a cooperatively-saved goroutine (stackTop bit 0 == 1) directly from
// the trap path: restore ra and s0-s11, return true in a0, and mret to ra.
.Lrestore_coop:
    andi sp, s0, -4
    lw ra,   0(sp)
    lw s0,   4(sp)
    lw s1,   8(sp)
    lw s2,  12(sp)
    lw s3,  16(sp)
    lw s4,  20(sp)
    lw s5,  24(sp)
    lw s6,  28(sp)
    lw s7,  32(sp)
    lw s8,  36(sp)
    lw s9,  40(sp)
    lw s10, 44(sp)
    lw s11, 48(sp)
    addi sp, sp, COOP_FRAME_SIZE
    csrw mepc, ra
    li t0, MSTATUS_MPPM_MPIE
    csrw mstatus, t0
    li a0, 1
    mret

// The scheduler chose no goroutine but asked for a switch.
.Lbad_context:
    ebreak
    j .Lbad_context
.size __trap_vector, .-__trap_vector

// ---------------------------------------------------------------------------
// Voluntary cooperative goroutine switching for RV32.
//
// Saves only ABI callee-saved registers ({ra, s0-s11}) in a 64-byte frame on
// the goroutine stack and tags goroutine.stackTop bit 0 = 1.
// ---------------------------------------------------------------------------
.balign 4
.global runtime.archCoopSwitchReady
.type runtime.archCoopSwitchReady, @function
runtime.archCoopSwitchReady:
    li a0, 1
    ret
.size runtime.archCoopSwitchReady, .-runtime.archCoopSwitchReady

// bool runtime.archCoopSwitch(outgoing=a0, next=a1, savedState=a2, activeCorePtr=a3)
// PRECONDITION: thread mode (rv32_inTrap == 0), interrupts masked (MIE == 0),
//               schedulerSpinLock held on SMP, next.stackTop & 1 != 0.
.balign 4
.global runtime.archCoopSwitch
.type runtime.archCoopSwitch, @function
runtime.archCoopSwitch:
    addi sp, sp, -COOP_FRAME_SIZE
    sw ra,   0(sp)
    sw s0,   4(sp)
    sw s1,   8(sp)
    sw s2,  12(sp)
    sw s3,  16(sp)
    sw s4,  20(sp)
    sw s5,  24(sp)
    sw s6,  28(sp)
    sw s7,  32(sp)
    sw s8,  36(sp)
    sw s9,  40(sp)
    sw s10, 44(sp)
    sw s11, 48(sp)

    ori t0, sp, 1
    sw t0, GOROUTINE_STACK_TOP_OFFSET(a0)

    // Switch SP to next's cooperative frame before releasing outgoing on SMP.
    lw t0, GOROUTINE_STACK_TOP_OFFSET(a1)
    andi sp, t0, -4
    mv s0, a2                  // preserve savedState across archSpinUnlock

#ifdef SIGO_SMP
    fence rw, rw
    li t0, -1
    sb t0, 0(a3)               // outgoing.activeCore = -1
    li a0, 0                   // lockIDSched = 0
    call runtime.archSpinUnlock
#endif

    mv t1, s0                  // t1 = savedState
    lw ra,   0(sp)
    lw s0,   4(sp)
    lw s1,   8(sp)
    lw s2,  12(sp)
    lw s3,  16(sp)
    lw s4,  20(sp)
    lw s5,  24(sp)
    lw s6,  28(sp)
    lw s7,  32(sp)
    lw s8,  36(sp)
    lw s9,  40(sp)
    lw s10, 44(sp)
    lw s11, 48(sp)
    addi sp, sp, COOP_FRAME_SIZE

    bnez t1, 1f
    csrsi mstatus, 8           // unmask MIE when savedState == 0
1:
    li a0, 1
    ret
.size runtime.archCoopSwitch, .-runtime.archCoopSwitch

// bool runtime.archCoopSwitchToPendSV(outgoing=a0, slot=a1, idleScratchSP=a2, activeCorePtr=a3)
// Saves outgoing cooperatively, switches SP to this hart's private idle scratch
// area, clears slot.currentGoroutine so __trap_vector skips re-saving outgoing,
// releases schedulerSpinLock, and enters ecall to restore next's trapFrame.
.balign 4
.global runtime.archCoopSwitchToPendSV
.type runtime.archCoopSwitchToPendSV, @function
runtime.archCoopSwitchToPendSV:
    addi sp, sp, -COOP_FRAME_SIZE
    sw ra,   0(sp)
    sw s0,   4(sp)
    sw s1,   8(sp)
    sw s2,  12(sp)
    sw s3,  16(sp)
    sw s4,  20(sp)
    sw s5,  24(sp)
    sw s6,  28(sp)
    sw s7,  32(sp)
    sw s8,  36(sp)
    sw s9,  40(sp)
    sw s10, 44(sp)
    sw s11, 48(sp)

    ori t0, sp, 1
    sw t0, GOROUTINE_STACK_TOP_OFFSET(a0)

    mv sp, a2
    sw zero, CPU_CURRENT_GOROUTINE_OFFSET(a1)
    sw zero, CPU_LAST_GOROUTINE_OFFSET(a1)
#ifdef SIGO_SMP
    fence rw, rw
#endif
    li t0, -1
    sb t0, 0(a3)               // outgoing.activeCore = -1
#ifdef SIGO_SMP
    li a0, 0
    call runtime.archSpinUnlock
    csrr t0, mhartid
    andi t0, t0, 3
    slli t0, t0, 2
    la t1, rv32_switchPending
    add t1, t1, t0
#else
    la t1, rv32_switchPending
#endif
    li t0, 1
    sw t0, 0(t1)
    csrsi mstatus, 8
.Lrv32_coop_ecall:
    ecall
    j .Lrv32_coop_ecall
.size runtime.archCoopSwitchToPendSV, .-runtime.archCoopSwitchToPendSV
