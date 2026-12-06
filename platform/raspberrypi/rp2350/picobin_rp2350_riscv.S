//go:build riscv && rp2350_riscv

// Minimum valid RP2350 Bootrom PICOBIN_BLOCK IMAGE_DEF (Hazard3 RISC-V Executable).
// Placed immediately after .text.trap within the first 4 KB of XIP flash.
.section .picobin_block, "a", @progbits
.balign 4
.global __picobin_block
__picobin_block:
    .word 0xffffded3 // PICOBIN_BLOCK_MARKER_START
    .word 0x11010142 // IMAGE_TYPE_EXE | EXE_CPU_RISCV | EXE_CHIP_RP2350
    .word 0x00000344 // PICOBIN_BLOCK_ITEM_1BS_ENTRY_POINT (size = 3 words)
    .word _start     // Initial PC
    .word __stack_top // Initial SP
    .word 0x000004ff // PICOBIN_BLOCK_ITEM_2BS_LAST (total items size = 4 words)
    .word 0x00000000 // Self-relative loop pointer (single block)
    .word 0xab123579 // PICOBIN_BLOCK_MARKER_END
