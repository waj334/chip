/*
 * Program layout for the ESP32, included by the generated linker_esp32.ld
 * after MEMORY (IROM, DROM, IRAM, DRAM, SRAM1[, PSRAM]) and __stack_size.
 *
 * The second-stage bootloader copies every RAM segment of the app image
 * (IRAM code, DRAM data) into SRAM and maps the flash segments (rodata at
 * DROM, code at IROM) through core 0's cache MMU, then jumps to
 * _esp32_start (boot.S), which enters _start. So .data runs where it is
 * loaded and startup copies nothing.
 *
 * Unlike ESP32-S2/S3, SRAM0 (IRAM 0x4008_0000) is physically separate from
 * SRAM2 (DRAM 0x3FFB_DB60) and SRAM1 (0x3FFE_4360), so .iram.text does not
 * consume DRAM.
 *
 * L32R reaches only backwards, up to 256 KB: each output section keeps its
 * literal pools together with its code so the linker can place them.
 */
ENTRY(_esp32_start)

#ifndef NUM_CORES
#define NUM_CORES 1
#endif

#ifndef TRAP_STACK_SIZE
#define TRAP_STACK_SIZE 8K
#endif

#define __total_stack_size ((__stack_size) * (NUM_CORES))
#define __total_trap_stack_size ((TRAP_STACK_SIZE) * (NUM_CORES))

/* Static ROM/bootloader limit for loaded DRAM segments (ESP-IDF DRAM0_0_SEG_LEN). */
__loadable_dram_end = 0x3FFDC200;

/* Mask ROM routines (addresses from ESP-IDF's esp32.rom.ld). */
PROVIDE(ets_printf = 0x40007d54);
PROVIDE(uart_tx_one_char = 0x40009200);
PROVIDE(uart_tx_flush = 0x40009258);
PROVIDE(ets_set_appcpu_boot_addr = 0x4000689c);
PROVIDE(ets_delay_us = 0x40008534);
PROVIDE(ets_get_cpu_frequency = 0x4000855c);
PROVIDE(ets_update_cpu_frequency_rom = 0x40008550);
PROVIDE(g_ticks_per_us_pro = 0x3ffe01e0);
PROVIDE(g_ticks_per_us_app = 0x3ffe40f0);
PROVIDE(Cache_Flush_rom = 0x40009a14);
PROVIDE(Cache_Read_Disable_rom = 0x40009ab8);
PROVIDE(Cache_Read_Enable_rom = 0x40009a84);
PROVIDE(mmu_init = 0x400095a4);
PROVIDE(rom_i2c_readReg_Mask = 0x400041c0);
PROVIDE(rom_i2c_writeReg_Mask = 0x400041fc);

SECTIONS
{
    /* Code that runs from dedicated SRAM0 IRAM: the vectors (VECBASE needs
       1 KB alignment), startup, the trap handler, core 1's entry and code
       marked .iram1 (it runs while flash is busy or the cache is off). */
    .iram.text : ALIGN(1024)
    {
        _iram_text_start = .;
        KEEP(*(.text.vectors))
        KEEP(*(.literal.start .text.start))
        KEEP(*(.literal.trap .text.trap))
        KEEP(*(.literal.lx_start_secondary .text.lx_start_secondary))
        *(.iram1.literal .iram1 .iram1.*)
        . = ALIGN(16);
        _iram_text_end = .;
    } > IRAM

    .data : ALIGN(16)
    {
        __data_start = .;
        *(.noptrdata .noptrdata.*)
        . = ALIGN(8);
        __gc_scan_start = .;
        *(.data .data.*)
        *(.dram1 .dram1.*)
        *(.sdata .sdata.*)
        . = ALIGN(16);
        __data_end = .;
    } > DRAM

    __data_source = __data_start;
    __data_size = __data_end - __data_start;

    .bss (NOLOAD) :
    {
        . = ALIGN(8);
        __bss_start = .;
        *(.sbss .sbss.*)
        *(.bss .bss.*)
        *(COMMON)
        . = ALIGN(8);
        __gc_scan_end = .;
        *(.noptrbss .noptrbss.*)
        . = ALIGN(8);
        __bss_end = .;
    } > DRAM

    __bss_size = __bss_end - __bss_start;

    /* Per-core stacks for the trap handler (vectors.S); traps never nest. */
    .trap_stack (NOLOAD) :
    {
        . = ALIGN(16);
        __trap_stack_bottom = .;
        __trap_stack_one = . + TRAP_STACK_SIZE;
        . += __total_trap_stack_size;
        . = ALIGN(16);
        __trap_stack_top = .;
    } > TRAPSTACK

    /* Remaining SRAM2 DRAM (above .data and .bss, up to 0x3FFE_0000) forms
       the dedicated internal-DRAM arena for DMA-capable radio allocations
       (Wi-Fi/BLE). */
    .internal_heap (NOLOAD) :
    {
        . = ALIGN(16);
        __internal_heap_start = .;
        . = ORIGIN(DRAM) + LENGTH(DRAM);
        . = ALIGN(16);
        __internal_heap_end = .;
    } > DRAM

    /* The Go/libc heap fills the rest of SRAM1 below the boot stacks or,
       when HEAP_REGION selects it (ESP32QEMU), the whole 4 MB of PSRAM. */
    .heap (NOLOAD) :
    {
        . = ALIGN(16);
        __heap_start = .;
        . = (ORIGIN(HEAP) == ORIGIN(STACK))
            ? (ORIGIN(HEAP) + LENGTH(HEAP) - __total_stack_size)
            : (ORIGIN(HEAP) + LENGTH(HEAP));
        . = ALIGN(16);
        __heap_end = .;
    } > HEAP

    .stack ((ORIGIN(STACK) + LENGTH(STACK) - __total_stack_size) & ~15) (NOLOAD) :
    {
        __stack_bottom = .;
        . += __total_stack_size;
        . = ALIGN(16);
        __stack_top = .;
    } > STACK

    /* Flash, data bus. The image's first segment starts here, 0x20 bytes
       into the page (the image and segment headers), and opens with the
       esp_app_desc_t the bootloader checks before it boots the app. */
    .rodata ORIGIN(DROM) + 0x20 :
    {
        _rodata_start = .;
        _app_desc = .;
        LONG(0xABCD5432)
        . = _app_desc + 48;
        BYTE(0x73) BYTE(0x69) BYTE(0x67) BYTE(0x6F) /* project_name "sigo" */
        . = _app_desc + 176;
        SHORT(0)
        SHORT(0xFFFF)
        BYTE(16)
        . = _app_desc + 256;
        *(.rodata .rodata.* .rodata_wlog_*)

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
        . = ALIGN(16);
        _rodata_end = .;
    } > DROM

    /* Flash, instruction bus. DROM0 (MMU 0..63) and IRAM0 (MMU 64..255)
       use separate halves of the Flash MMU table, so code starts 0x20 into
       the window's first page. */
    .text ORIGIN(IROM) + 0x20 :
    {
        _text_start = .;
        *(.literal .text)
        *(.literal.* .text.*)
        /* Code the Espressif radio libraries would put in SRAM runs from
           flash: nothing runs with the flash cache off while they are in
           use. Their literals come first, as L32R only reaches backwards. */
        *(.phyiram.literal .phyiram.*.literal .wifi0iram.*.literal
          .wifirxiram.*.literal .wifislprxiram.*.literal
          .wifislpiram.*.literal .wifiextrairam.*.literal
          .coexiram.*.literal .coexsleepiram.*.literal
          .wifiorslpiram.*.literal)
        *(.phyiram .phyiram.* .wifi0iram .wifi0iram.* .wifirxiram
          .wifirxiram.* .wifislprxiram .wifislprxiram.* .wifislpiram
          .wifislpiram.* .wifiextrairam .wifiextrairam.* .coexiram
          .coexiram.* .coexsleepiram .coexsleepiram.* .wifiorslpiram
          .wifiorslpiram.*)
        . = ALIGN(16);
        _text_end = .;
    } > IROM

    ASSERT(__data_end <= __loadable_dram_end, "DRAM .data overlaps the ROM/bootloader load limit")
    ASSERT(__bss_end <= ORIGIN(DRAM) + LENGTH(DRAM), "DRAM .bss overflowed SRAM2")
    ASSERT(__heap_end >= __heap_start, "Heap region overflowed")
    ASSERT(__trap_stack_top <= ORIGIN(TRAPSTACK) + LENGTH(TRAPSTACK), "Trap stacks overflowed TRAPSTACK")
    ASSERT(__stack_bottom >= ORIGIN(STACK), "Boot stacks overflowed STACK")
    ASSERT((__stack_size & 15) == 0, "__stack_size must be 16-byte aligned")
    ASSERT(((TRAP_STACK_SIZE) & 15) == 0, "TRAP_STACK_SIZE must be 16-byte aligned")
    ASSERT(__dram_end == __dram_start, "the .dram region section is not supported on the ESP32; use .dram1")
    ASSERT(__iram_end == __iram_start, "the .iram region section is not loaded on the ESP32; use .iram1")

    /* GC scans [__gc_scan_start, __gc_scan_end), excluding .noptrdata and .noptrbss. */

    /DISCARD/ :
    {
        *(.reset_vector)
        *(.note .note.*)
        *(.eh_frame .eh_frame.*)
        *(.fini_array .fini_array.*)
        *(.dtors .dtors.*)
    }
}

__globals_start = __data_start;
__globals_end   = __bss_end;
__stack         = __stack_top;
