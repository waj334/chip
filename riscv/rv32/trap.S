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
    mv sp, s0
    la t1, rv32_inTrap
    add t1, t1, s1
    sw zero, 0(t1)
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
    mv sp, s0
    la t1, rv32_inTrap
    sw zero, 0(t1)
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

// The scheduler chose no goroutine but asked for a switch.
.Lbad_context:
    ebreak
    j .Lbad_context
.size __trap_vector, .-__trap_vector
