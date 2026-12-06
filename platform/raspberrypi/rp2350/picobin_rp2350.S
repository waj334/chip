//go:build arm && !riscv && rp2350

.syntax unified
.thumb

// Minimum valid RP2350 Bootrom PICOBIN_BLOCK IMAGE_DEF (ARM Secure Executable).
// Placed immediately after .isr_vector within the first 4 KB of XIP flash.
.section .picobin_block, "a", %progbits
.align 2
.global __picobin_block
__picobin_block:
    .word 0xffffded3 // PICOBIN_BLOCK_MARKER_START
    .word 0x10210142 // IMAGE_TYPE_EXE | EXE_SECURITY_S | EXE_CPU_ARM | EXE_CHIP_RP2350
    .word 0x000001ff // PICOBIN_BLOCK_ITEM_2BS_LAST (size = 1 word)
    .word 0x00000000 // Self-relative loop pointer (single block)
    .word 0xab123579 // PICOBIN_BLOCK_MARKER_END
