// Symmetric coroutine switch for RV32.
//
// runtime.coroswitch_inner(c *coro)
//   a0 = pointer to the coro struct (coro.sp at offset 0)
//
// Saves ra and s0-s11 on the current stack, swaps sp with c.sp, restores the
// other side's registers and returns into it. This is a plain function-call
// switch: ra is an ordinary return address (coroEntry on first entry, see
// initCoro in coro.go), unlike the trap frames used for goroutines. a0 is
// left untouched, so coroEntry receives the coro pointer.

.equ CORO_FRAME_SIZE, 64

.section .text.runtime.coroswitch_inner, "ax", @progbits
.global runtime.coroswitch_inner
.type runtime.coroswitch_inner, @function
runtime.coroswitch_inner:
    addi sp, sp, -CORO_FRAME_SIZE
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

    lw t0, 0(a0)        // other side's saved sp
    sw sp, 0(a0)        // park this side
    mv sp, t0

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
    addi sp, sp, CORO_FRAME_SIZE
    ret
.size runtime.coroswitch_inner, .-runtime.coroswitch_inner
