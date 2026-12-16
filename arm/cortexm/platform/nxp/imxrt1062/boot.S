//go:build imxrt1062

// NXP i.MX RT1062 FlexSPI1 NOR boot headers and early FlexRAM setup.
//
// At reset the NXP Boot ROM reads FlexSPI_NOR_Config at 0x60000000 to switch
// FlexSPI1 into 133 MHz Quad I/O fast-read mode (0xEB), then parses the Image
// Vector Table (IVT) at 0x60001000 and jumps directly to _boot_start before
// FlexRAM has been repartitioned. _boot_start configures the 16 x 32 KB FlexRAM
// banks (128 KB ITCM + 384 KB DTCM), points SP at the top of DTCM, copies
// .fastcode into ITCM, zeroes .usb_qh in DTCM, and jumps to Cortex-M ResetHandler.

.syntax unified
.thumb

// 512-byte FlexSPI Serial NOR Configuration Block at 0x60000000 (i.MX RT1060 RM 9.6.3.1).
.section .flashconfig, "a", %progbits
.balign 4
.global FlexSPI_NOR_Config
FlexSPI_NOR_Config:
    .long 0x42464346            // 0x000: tag "FCFB"
    .long 0x56010000            // 0x004: version V1.0.0
    .long 0x00000000            // 0x008: reserved
    .long 0x00020101            // 0x00C: readSampleClkSrc=1 (LoopbackFromDqsPad), csHoldTime=1, csSetupTime=2
    .long 0x00000000            // 0x010: columnAdressWidth=0, deviceModeCfgEnable=0
    .long 0x00000000            // 0x014: deviceModeSeq
    .long 0x00000000            // 0x018: deviceModeArg
    .long 0x00000000            // 0x01C: configCmdEnable=0
    .rept 8
    .long 0x00000000            // 0x020..0x03F: configCmdSeqs + cfgCmdArgs
    .endr
    .long 0x00000000            // 0x040: controllerMiscOption
    .long 0x01060401            // 0x044: deviceType=1 (SerialNOR), sflashPadType=4 (Quad), serialClkFreq=6 (133MHz), lutCustomSeqEnable=1
    .long 0x00000000            // 0x048: lutCustomSeq
    .long 0x00000000            // 0x04C: reserved
    .long __flexspi_flash_size  // 0x050: sflashA1Size (8 MB default on Teensy 4.1)
    .long 0x00000000            // 0x054: sflashA2Size
    .long 0x00000000            // 0x058: sflashB1Size
    .long 0x00000000            // 0x05C: sflashB2Size
    .rept 8
    .long 0x00000000            // 0x060..0x07F: pad overrides + timeouts
    .endr
    // Lookup Table (LUT) at 0x080..0x17F (64 words):
    // Sequence 0: Quad I/O Fast Read (0xEB, 24-bit 4-pad addr, 0xFF mode8, 4 dummy cycles, 4-pad read)
    .long 0x0A1804EB            // 0x080: LUT[0] CMD_SDR(0xEB, 1 pad) | RADDR_SDR(24, 4 pads)
    .long 0x32041EFF            // 0x084: LUT[1] MODE8_SDR(0xFF, 4 pads) | DUMMY_SDR(4, 4 pads)
    .long 0x00002601            // 0x088: LUT[2] READ_SDR(1, 4 pads)
    .long 0x00000000            // 0x08C: LUT[3]
    .rept 60
    .long 0x00000000            // 0x090..0x17F: LUT[4..63]
    .endr
    .rept 16
    .long 0x00000000            // 0x180..0x1BF: lutCustomSeq + reserved
    .endr
    // 64-byte Serial NOR tail at 0x1C0..0x1FF:
    .long 256                   // 0x1C0: pageSize = 256 B
    .long 4096                  // 0x1C4: sectorSize = 4096 B
    .long 1                     // 0x1C8: ipCmdSerialClkFreq = 1
    .long 0x00000000            // 0x1CC: isUniformBlockSize / reserved
    .long 0x00010000            // 0x1D0: blockSize = 64 KB
    .rept 11
    .long 0x00000000            // 0x1D4..0x1FF: reserved
    .endr

// 32-byte Image Vector Table at 0x60001000 (i.MX RT1060 RM 9.7.1.1).
.section .ivt, "a", %progbits
.balign 4
.global ImageVectorTable
ImageVectorTable:
    .long 0x412000D1            // header: tag=0xD1, length=0x0020 (BE), version=0x41
    .long _boot_start           // entry point (Thumb bit set by linker)
    .long 0x00000000            // reserved1
    .long 0x00000000            // dcd
    .long BootData              // boot_data pointer
    .long ImageVectorTable      // self pointer
    .long 0x00000000            // csf (0 = open / non-HAB boot)
    .long 0x00000000            // reserved2

// 12-byte Boot Data structure immediately following IVT at 0x60001020.
.section .bootdata, "a", %progbits
.balign 4
.global BootData
BootData:
    .long 0x60000000            // start of XIP flash image
    .long __flash_image_len     // total byte length of flash image
    .long 0x00000000            // plugin flag

// Early startup stub running from XIP flash before FlexRAM is configured.
.section .boot.text, "ax", %progbits
.balign 4
.global _boot_start
.type   _boot_start, %function
.thumb_func
_boot_start:
    cpsid i

    // Partition the 16 x 32 KB FlexRAM banks (IOMUXC_GPR @ 0x400AC000):
    //   Banks  0..3  (4 x 32 KB = 128 KB): ITCM (0b11)
    //   Banks 4..15 (12 x 32 KB = 384 KB): DTCM (0b10)
    // GPR17 = 0xAAAAAAFF, GPR16 = 0x00200007 (use GPR17, enable ITCM & DTCM),
    // GPR14 = 0x00AA0000 (512 KB max ITCM/DTCM decode aperture).
    ldr r0, =0x400AC000
    ldr r1, =0xAAAAAAFF
    str r1, [r0, #0x44]         // IOMUXC_GPR_GPR17
    ldr r1, =0x00200007
    str r1, [r0, #0x40]         // IOMUXC_GPR_GPR16
    ldr r1, =0x00AA0000
    str r1, [r0, #0x38]         // IOMUXC_GPR_GPR14
    dsb
    isb

    // Switch MSP/SP to the top of the newly mapped 384 KB DTCM region.
    ldr r0, =__stack_top
    mov sp, r0

    // Enable MemManage, BusFault, and UsageFault exceptions (SCB.SHCSR @ 0xE000ED24).
    ldr r0, =0xE000ED24
    ldr r1, [r0]
    orr r1, r1, #0x00070000
    str r1, [r0]

    // Copy .fastcode from Flash LMA (__fastcode_source) into ITCM VMA.
    ldr r0, =__fastcode_start
    ldr r1, =__fastcode_end
    ldr r2, =__fastcode_source
1:
    cmp r0, r1
    bhs 2f
    ldr r3, [r2], #4
    str r3, [r0], #4
    b   1b
2:
    // Zero .usb_qh at the start of DTCM.
    ldr r0, =__usb_qh_start
    ldr r1, =__usb_qh_end
    movs r2, #0
3:
    cmp r0, r1
    bhs 4f
    str r2, [r0], #4
    b   3b
4:
    dsb
    isb

    // Hand off to SiGo's Cortex-M runtime entry point.
    ldr r0, =ResetHandler
    bx  r0
.size _boot_start, .-_boot_start
