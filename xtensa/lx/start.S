// Reset entry for Xtensa LX cores: set up the vectors, the register
// windows, the FPU and the boot stack, then enter the Go runtime
// (_lx_entry in entry.go).

// The core's reset vector, for platforms that start the program at reset
// (the linker script keeps it only when the platform places it), such as
// QEMU's sim machine, where every core resets here and PRID numbers the
// cores from 0. Core 0 jumps to _start; the others wait until
// startSecondaryCores sets lx_coreRelease, then enter _lx_start_secondary
// with their PRID as the core index (single-core builds park them).
.section .reset_vector, "ax", @progbits
.global _lx_reset
.type _lx_reset, @function
_lx_reset:
    j     1f
.balign 4
.Lreset_start:
    .word _start
#ifdef SIGO_SMP
.Lreset_secondary:
    .word _lx_start_secondary
.Lreset_release:
    .word lx_coreRelease
#endif
1:  rsr   a2, prid
    bnez  a2, 2f
    l32r  a0, .Lreset_start
    jx    a0
2:
#ifdef SIGO_SMP
    l32r  a3, .Lreset_release
3:  memw
    l32i  a4, a3, 0
    beqz  a4, 3b
    l32r  a0, .Lreset_secondary
    jx    a0
#else
3:  waiti 15
    j     3b
#endif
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
#ifdef SIGO_SMP
    // The core index (vectors.S, CoreID).
    wsr   a0, misc0
#endif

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

#ifdef SIGO_SMP
// _lx_start_secondary starts a secondary core: a2 holds its index (1 and
// up). Like _start, then the core's own boot stack (__stack_top minus
// index * __stack_size) and _lx_entry_secondary (multicore_smp.go).
.section .text.lx_start_secondary, "ax", @progbits
.literal_position
.literal .Lsec_vectors, _lx_vectors
.literal .Lsec_stack_top, __stack_top
.literal .Lsec_stack_size, __stack_size
.literal .Lsec_entry, _lx_entry_secondary

.balign 4
.global _lx_start_secondary
.type _lx_start_secondary, @function
_lx_start_secondary:
    wsr   a2, misc0
    movi  a0, 0
    wsr   a0, intenable

    l32r  a3, .Lsec_vectors
    wsr   a3, vecbase

    wsr   a0, windowbase
    rsync
    movi  a3, 1
    wsr   a3, windowstart
    rsync

#ifdef SIGO_XTENSA_FPU
    movi  a3, 1
    wsr   a3, cpenable
    rsync
#endif
#ifdef SIGO_XTENSA_LOOPS
    wsr   a0, lcount
#endif

    l32r  a1, .Lsec_stack_top
    l32r  a3, .Lsec_stack_size
    mov   a4, a2
1:  beqz  a4, 2f
    sub   a1, a1, a3
    addi  a4, a4, -1
    j     1b
2:
    movi  a3, PS_UM | 3
    movi  a4, 1
    slli  a4, a4, PS_WOE_BIT
    or    a3, a3, a4
    wsr   a3, ps
    rsync

    l32r  a4, .Lsec_entry
    movi  a0, 0
    callx4 a4

3:  waiti 15
    j     3b
.size _lx_start_secondary, .-_lx_start_secondary
#endif
