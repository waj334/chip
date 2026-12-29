ENTRY(_boot_start)

#ifndef NUM_CORES
#define NUM_CORES 1
#endif

#define __total_stack_size ((__stack_size) * (NUM_CORES))

/*
 * Default FlexSPI1 serial NOR flash size reported to the i.MX RT1062 Boot ROM
 * in FlexSPI_NOR_Config.sflashA1Size (8 MB on the Teensy 4.1 W25Q64JVQIM).
 * Boards with a different flash size can override this via //sigo:define.
 */
PROVIDE(__flexspi_flash_size = 0x00800000);
PROVIDE(_teensy_model_identifier = 0x25);

SECTIONS
{
    /*
     * Optional loaded sections ahead of the program outside TEXT.
     */
    #ifdef PRE_PROGRAM_SECTIONS
        PRE_PROGRAM_SECTIONS
    #endif

    /*
     * NXP i.MX RT1062 XIP boot headers in FlexSPI1 flash (0x60000000):
     *   0x60000000..0x600001FF : 512-byte FlexSPI NOR configuration block ("FCFB")
     *   0x60000200..0x60000FFF : 0xFF erased gap (skipped by HalfKay)
     *   0x60001000..0x6000101F : 32-byte Image Vector Table (IVT)
     *   0x60001020..0x6000102B : 12-byte BootData record
     *   0x60001400..           : 1024-byte-aligned Cortex-M7 vector table + code
     */
    .boot_headers ORIGIN(TEXT) :
    {
        KEEP(*(.flashconfig))
        FILL(0xFFFFFFFF)
        . = ORIGIN(TEXT) + 0x1000;
        KEEP(*(.ivt))
        KEEP(*(.bootdata))
        . = ALIGN(1024);
    } > TEXT

    .text : ALIGN(1024)
    {
        #ifdef PRE_TEXT_SECTIONS
            PRE_TEXT_SECTIONS
        #endif

        KEEP(*(.isr_vector))

        #ifdef POST_VECTOR_SECTIONS
            POST_VECTOR_SECTIONS
        #endif

        KEEP(*(.boot.text))

        *(.text)
        *(.text.*)

        *(.rodata)
        *(.rodata.*)

        . = ALIGN(8);

        PROVIDE_HIDDEN(__preinit_array_start = .);
        PROVIDE_HIDDEN(__bothinit_array_start = .);

        KEEP(*(.preinit_array))

        PROVIDE_HIDDEN(__preinit_array_end = .);
        PROVIDE_HIDDEN(__init_array_start = .);

        KEEP(*(SORT_BY_INIT_PRIORITY(.init_array.*)
               SORT_BY_INIT_PRIORITY(.ctors.*)))
        KEEP(*(.init_array .ctors))

        PROVIDE_HIDDEN(__init_array_end = .);
        PROVIDE_HIDDEN(__bothinit_array_end = .);
    } > TEXT

    /*
     * Hot functions placed in zero-wait-state ITCM (//sigo:section .fastcode).
     * The first 32 bytes of ITCM (0x00000000..0x0000001F) are reserved so the
     * MPU traps NULL pointer dereferences; with the nilguard tag the whole
     * guard (NIL_GUARD_SIZE bytes) is.
     */
#ifdef NIL_GUARD_SIZE
    .fastcode (ORIGIN(ITCM) + (NIL_GUARD_SIZE)) : ALIGN(8)
#else
    .fastcode (ORIGIN(ITCM) + 32) : ALIGN(8)
#endif
    {
        __fastcode_start = .;
        KEEP(*(.fastcode .fastcode.*))
        . = ALIGN(8);
        __fastcode_end = .;
    } > ITCM AT > TEXT

    PROVIDE(__fastcode_source = LOADADDR(.fastcode));
    PROVIDE(__fastcode_size = __fastcode_end - __fastcode_start);

    /*
     * ChipIdea USB1/USB2 Endpoint Queue Heads require 2048-byte alignment in
     * uncached DTCM. Placing .usb_qh at the start of DTCM (0x20000000) aligns
     * it with zero wasted padding bytes; startup zeroes it via [__usb_qh_start, __usb_qh_end).
     */
    .usb_qh ORIGIN(DTCM) (NOLOAD) : ALIGN(2048)
    {
        __usb_qh_start = .;
        KEEP(*(.usb_qh .usb_qh.*))
        . = ALIGN(32);
        __usb_qh_end = .;
    } > DTCM

    /* Initialized data. VMA in RAM (DTCM by default), LMA in TEXT. */
    .data : ALIGN(8)
    {
        __data_start = .;
        *(.noptrdata .noptrdata.*)
        . = ALIGN(8);
        __gc_scan_start = .;

        *(.data .data.*)
        *(.sdata .sdata.*)
        *(.gnu.linkonce.d.*)
        *(.gnu.linkonce.s.*)

        . = ALIGN(8);
        __data_end = .;
    } > RAM AT > TEXT

    PROVIDE(__data_source = LOADADDR(.data));
    PROVIDE(__data_size = __data_end - __data_start);

    /* Zero-initialized data in RAM (DTCM by default). */
    .bss (NOLOAD) : ALIGN(32)
    {
        __bss_start = .;

        *(.sbss .sbss.*)
        *(.gnu.linkonce.sb.*)
        *(.bss .bss.*)
        *(.gnu.linkonce.b.*)
        *(COMMON)

        . = ALIGN(8);
        __gc_scan_end = .;
        *(.noptrbss .noptrbss.*)
        . = ALIGN(8);
        __bss_end = .;
    } > RAM

    PROVIDE(__bss_size = __bss_end - __bss_start);

    #ifdef IPC_REGION
    .ipc_shared (NOLOAD) : ALIGN(32)
    {
        __ipc_shared_start = .;
        KEEP(*(.ipc_shared .ipc_shared.*))
        . = ALIGN(32);
        __ipc_shared_end = .;
    } > IPC_REGION
    #endif

    #ifdef HEAP_RESERVED_SECTIONS
        HEAP_RESERVED_SECTIONS
    #endif

    /* Go heap (OCRAM2 512 KB by default, or PSRAM under -tags psram). */
    .heap (NOLOAD) :
    {
        . = ALIGN(8);
        __heap_start = .;

        . = (ORIGIN(STACK) == ORIGIN(HEAP))
            ? (ORIGIN(HEAP) + LENGTH(HEAP) - __total_stack_size)
            : (ORIGIN(HEAP) + LENGTH(HEAP));

        . = ALIGN(8);
        __heap_end = .;
    } > HEAP

    /* Main / interrupt stack at the top of STACK (DTCM by default). */
    .stack ((ORIGIN(STACK) + LENGTH(STACK) - __total_stack_size) & ~7) (NOLOAD) :
    {
        . = ALIGN(8);
        __stack_bottom = .;

        . += __total_stack_size;
        . = ALIGN(8);
        __stack_top = .;
    } > STACK

    ASSERT((__stack_size & 7) == 0, "__stack_size must be 8-byte aligned")
    ASSERT((__stack_bottom & 7) == 0, "stack bottom is not 8-byte aligned")
    ASSERT((__stack_top & 7) == 0, "stack top is not 8-byte aligned")
    ASSERT(__heap_end >= __heap_start, "heap region overflowed by explicit sections")
    ASSERT(__stack_top <= ORIGIN(STACK) + LENGTH(STACK), "stack exceeds stack region")
    ASSERT(__heap_end <= __stack_bottom || ORIGIN(STACK) != ORIGIN(HEAP), "heap overlaps stack")
    ASSERT(__bss_end <= __stack_bottom || ORIGIN(RAM) != ORIGIN(STACK), ".bss overlaps stack in DTCM")

    /* Total XIP flash image span reported in BootData.length (4 KB sector aligned). */
    __flash_image_end = ALIGN(LOADADDR(.data) + SIZEOF(.data), 4096);
    PROVIDE(__flash_image_len = __flash_image_end - ORIGIN(TEXT));

    /* GC scans [__gc_scan_start, __gc_scan_end), excluding .noptrdata and .noptrbss. */

    /DISCARD/ :
    {
        *(.note .note.*)
        *(.eh_frame .eh_frame.*)
        *(.ARM.extab* .gnu.linkonce.armextab.*)
        *(.ARM.exidx*)
        *(.fini_array .fini_array.*)
        *(.dtors .dtors.*)
    }
}

__globals_start = __data_start;
__globals_end   = __bss_end;
_estack         = __stack_top;
__stack         = __stack_top;
