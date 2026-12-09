// Symmetric coroutine switch for Xtensa (windowed ABI).
//
// runtime.coroswitch_inner(c *coro)
//   a2 = pointer to the coro struct (coro.sp at offset 0)
//
// Spills every live register window of this side to its stack, parks this
// side's stack pointer in c.sp (its return address in its own frame),
// takes the other side's, and returns into the other side's caller, whose
// registers window underflow reloads from that stack. a2 is left
// untouched, so a fresh coroutine's lx_coro_start receives the coro
// pointer (see initCoro in coro.go).

.equ HANDLER_INTLEVEL, 3

.section .text.runtime.coroswitch_inner, "ax", @progbits
.literal_position
.literal .Lspill, lx_spill_windows
.balign 4
.global runtime.coroswitch_inner
.type runtime.coroswitch_inner, @function
runtime.coroswitch_inner:
    entry a1, 48
    // Masked so no interrupt splits the switch from the spill. a4-a7
    // survive the callx8 below (a8-a15 become the callee's a0-a7).
    rsil  a4, HANDLER_INTLEVEL
    l32r  a8, .Lspill
    callx8 a8

    s32i  a0, a1, 0     // this side's return address
    l32i  a9, a2, 0     // other side's stack pointer
    s32i  a1, a2, 0     // park this side
    mov   a1, a9
    l32i  a0, a1, 0     // other side's return address

    // Only this window is live: the other side's callers are in memory.
    rsr   a9, windowbase
    ssl   a9
    movi  a10, 1
    sll   a10, a10
    wsr   a10, windowstart
    rsync

    wsr   a4, ps
    rsync
    retw
.size runtime.coroswitch_inner, .-runtime.coroswitch_inner

// lx_coro_start is where a fresh coroutine's first switch returns: a call4
// frame whose a2 holds the coro pointer. It runs coroEntry(c), which does
// not return.
.section .text.lx_coro_start, "ax", @progbits
.literal_position
.literal .Lcoro_entry, runtime.coroEntry
.balign 4
.global lx_coro_start
.type lx_coro_start, @function
lx_coro_start:
    mov   a6, a2
    l32r  a4, .Lcoro_entry
    callx4 a4
1:  break 1, 15
    j     1b
.size lx_coro_start, .-lx_coro_start
