.syntax unified
.cpu cortex-m0plus
.thumb

// uint32_t rp2040_read_bootsel(void)
//
// Samples the BOOTSEL button wired to QSPI_SS without executing any
// instructions or literal loads from XIP flash (both code and literal pool
// reside in .data in SRAM at 0x20000000).
//
// Call only after parking any peer SMP core in SRAM and masking local IRQs.
// Returns r0 = 1 when BOOTSEL is pressed (QSPI_SS pulled low), 0 when released.
.section .data.rp2040_read_bootsel, "awx", %progbits
.balign 4
.global rp2040_read_bootsel
.type rp2040_read_bootsel, %function
.thumb_func
rp2040_read_bootsel:
    push {r4, lr}

    ldr  r0, .Lss_ctrl_xor
    ldr  r1, .Loe_disable
    ldr  r2, .Lsio_gpio_hi_in
    ldr  r3, .Lxip_ssi_sr

    // 1. Wait until XIP_SSI.SR.BUSY (bit 0) is clear before floating QSPI_SS.
1:
    ldr  r4, [r3, #0]
    lsrs r4, r4, #1
    bcs  1b

    // 2. Float QSPI_SS (OEOVER: 0 -> 2).
    str  r1, [r0, #0]

    // 3. Spin ~1000 iterations in SRAM (~24 us at 125 MHz) for pad RC settling.
    movs r4, #250
    lsls r4, r4, #2
2:
    subs r4, r4, #1
    bne  2b

    // 4. Sample SIO.GPIO_HI_IN (bit 1 is QSPI_SSn: 0 = pressed, 1 = released).
    ldr  r3, [r2, #0]

    // 5. Re-enable QSPI_SS output (OEOVER: 2 -> 0).
    str  r1, [r0, #0]

    // 6. Spin ~1000 iterations in SRAM (~24 us) while QSPI_SS slews back to
    //    3.3 V against any pressed 1 kOhm BOOT pull-down and satisfies flash
    //    t_SHSL (/CS high deselect time) before returning to XIP flash.
    movs r4, #250
    lsls r4, r4, #2
3:
    subs r4, r4, #1
    bne  3b

    dsb
    isb

    lsrs r3, r3, #1
    movs r0, #1
    bics r0, r3
    pop  {r4, pc}

.balign 4
.Lss_ctrl_xor:
    .word 0x4001900c // IO_QSPI_BASE (0x40018000) + XOR (0x1000) + GPIO_QSPI_SS_CTRL (0x0c)
.Loe_disable:
    .word 0x00002000 // OEOVER = Disable (2 << 12)
.Lsio_gpio_hi_in:
    .word 0xd0000008 // SIO_BASE (0xd0000000) + GPIO_HI_IN (0x08)
.Lxip_ssi_sr:
    .word 0x18000028 // XIP_SSI_BASE (0x18000000) + SR (0x28)

// void rp2040_bootsel_park_peer(volatile uint32_t *doorbell)
//
// Parks the peer SMP core in SRAM with interrupts masked while the other core
// temporarily floats QSPI_SS.
//   r0 = &xipParkDoorbell[core] (transitions 1 -> 2 when parked, spins until 0)
.balign 4
.global rp2040_bootsel_park_peer
.type rp2040_bootsel_park_peer, %function
.thumb_func
rp2040_bootsel_park_peer:
    // Allow any speculative XIP instruction prefetch on this core to complete.
    movs r1, #32
1:
    subs r1, r1, #1
    bne  1b

    dsb
    movs r1, #2
    str  r1, [r0, #0]
    dsb
    sev

2:
    ldr  r1, [r0, #0]
    cmp  r1, #0
    bne  2b

    dsb
    isb
    bx   lr
