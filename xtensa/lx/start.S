// Reset entry for Xtensa LX cores: set up the vectors, the register
// windows, the FPU and the boot stack, then enter the Go runtime
// (_lx_entry in entry.go).

// The core's reset vector, for platforms that start the program at reset
// (the linker script keeps it only when the platform places it): jump to
// _start, wherever the image put it.
.section .reset_vector, "ax", @progbits
.global _lx_reset
.type _lx_reset, @function
_lx_reset:
    j     1f
.balign 4
.Lreset_start:
    .word _start
1:  l32r  a0, .Lreset_start
    jx    a0
.size _lx_reset, .-_lx_reset

.equ PS_UM,      0x20
.equ PS_WOE_BIT, 18

.section .text.start, "ax", @progbits
.literal_position
.literal .Lvectors, _lx_vectors
.literal .Lstack_top, __stack_top
.literal .Lentry, _lx_entry

.balign 4
.global _start
.type _start, @function
_start:
    // Reset leaves PS.EXCM set and every interrupt masked. Keep the core's
    // own interrupt sources off until the platform enables them.
    movi  a0, 0
    wsr   a0, intenable

    l32r  a2, .Lvectors
    wsr   a2, vecbase

    // One live window, at the bottom of the register file.
    wsr   a0, windowbase
    rsync
    movi  a2, 1
    wsr   a2, windowstart
    rsync

#ifdef SIGO_XTENSA_FPU
    // Coprocessor 0 is the FPU; the runtime never disables it.
    movi  a2, 1
    wsr   a2, cpenable
    rsync
#endif
#ifdef SIGO_XTENSA_LOOPS
    // No zero-overhead loop is active.
    wsr   a0, lcount
#endif

    l32r  a1, .Lstack_top

    // User vector mode with window exceptions enabled; interrupts stay
    // masked at level 3 until the runtime is ready.
    movi  a2, PS_UM | 3
    movi  a3, 1
    slli  a3, a3, PS_WOE_BIT
    or    a2, a2, a3
    wsr   a2, ps
    rsync

    // A zero return address ends backtraces here. callx4 keeps the window
    // spill of this frame to a0-a3 (no extra save area is needed above
    // __stack_top).
    l32r  a4, .Lentry
    movi  a0, 0
    callx4 a4

1:  waiti 15
    j     1b
.size _start, .-_start
