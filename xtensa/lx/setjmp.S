// setjmp and longjmp for the windowed ABI. The Xtensa sysroots build
// picolibc without its machine code (see SiGo's sysroot.mk), so the runtime
// provides these for defer and panic.
//
// jmp_buf (runtime.jmp_buf, 160 bytes; 24 used):
//   0  setjmp's a0: the return address into its caller, with the call size
//   4  setjmp's a1
//   8  the caller's a0-a3, from the base save area below setjmp's a1
//
// setjmp spills every register window, so its caller's a0-a3 are in that
// save area, and copies them: the caller's later calls reuse the memory.
// longjmp spills every window (keeping the frames above the target intact),
// marks its own window the only live one, takes setjmp's a0 and a1, puts
// the saved a0-a3 back in the save area and returns: window underflow
// reloads the caller from there and from its stack.

.equ HANDLER_INTLEVEL, 3

.section .text.setjmp, "ax", @progbits
.literal_position
.literal .Lsetjmp_spill, lx_spill_windows
.balign 4
.global setjmp
.type setjmp, @function
setjmp:
    entry  a1, 32
    l32r   a8, .Lsetjmp_spill
    callx8 a8
    s32i   a0, a2, 0
    s32i   a1, a2, 4
    addi   a3, a1, -16
    l32i   a4, a3, 0
    s32i   a4, a2, 8
    l32i   a4, a3, 4
    s32i   a4, a2, 12
    l32i   a4, a3, 8
    s32i   a4, a2, 16
    l32i   a4, a3, 12
    s32i   a4, a2, 20
    movi   a2, 0
    retw
.size setjmp, .-setjmp

.section .text.longjmp, "ax", @progbits
.literal_position
.literal .Llongjmp_spill, lx_spill_windows
.balign 4
.global longjmp
.type longjmp, @function
longjmp:
    entry  a1, 32
    // longjmp(env, 0) returns 1 from setjmp.
    movi   a4, 1
    moveqz a3, a4, a3
    l32r   a8, .Llongjmp_spill
    callx8 a8
    rsil   a4, HANDLER_INTLEVEL

    rsr    a5, windowbase
    ssl    a5
    movi   a6, 1
    sll    a6, a6
    wsr    a6, windowstart
    rsync

    l32i   a0, a2, 0
    l32i   a1, a2, 4
    addi   a5, a1, -16
    l32i   a6, a2, 8
    s32i   a6, a5, 0
    l32i   a6, a2, 12
    s32i   a6, a5, 4
    l32i   a6, a2, 16
    s32i   a6, a5, 8
    l32i   a6, a2, 20
    s32i   a6, a5, 12
    mov    a2, a3

    wsr    a4, ps
    rsync
    retw
.size longjmp, .-longjmp
