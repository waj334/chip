// Reset entry for RV32 machine mode: set up gp, the boot stack and the trap
// vector, then enter the Go runtime (_rv32_entry in entry.go).

.section .text.start, "ax", @progbits
.global _start
.type _start, @function
_start:
    // Mask interrupts until the runtime is ready. Per-source enables are
    // the platform's: mie on QEMU virt, the interrupt matrix on ESP32 (whose
    // cores do not implement mie).
    csrci mstatus, 8

    // gp must be set without relaxation: relaxing would address
    // __global_pointer$ relative to the not-yet-valid gp.
    .option push
    .option norelax
    la gp, __global_pointer$
    .option pop

    la sp, __stack_top

    // Vectored mode (ESP32 cores support no other): exceptions enter
    // entry 0, interrupt n entry n; every entry jumps to __trap_vector.
    la t0, __trap_vectors
    ori t0, t0, 1
    csrw mtvec, t0

    call _rv32_entry

1:  wfi
    j 1b
.size _start, .-_start

#ifdef SIGO_SMP
// Secondary hart boot stub: caller/bootrom has already placed this hart's
// stack pointer in sp. Initialize gp and mtvec before entering Go.
.global _rv32_start_secondary
.type _rv32_start_secondary, @function
_rv32_start_secondary:
    csrci mstatus, 8

    .option push
    .option norelax
    la gp, __global_pointer$
    .option pop

    la t0, __trap_vectors
    ori t0, t0, 1
    csrw mtvec, t0

    call _rv32_entry_secondary

1:  wfi
    j 1b
.size _rv32_start_secondary, .-_rv32_start_secondary
#endif
