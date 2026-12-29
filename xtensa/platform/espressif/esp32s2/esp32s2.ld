/*
 * Program layout for the ESP32-S2, included by the generated
 * linker_esp32s2.ld after MEMORY (IROM, DROM, IRAM, DRAM) and __stack_size.
 *
 * The second-stage bootloader copies every RAM segment of the app image
 * (IRAM code, DRAM data) into SRAM and maps the flash segments (rodata at
 * DROM, code at IROM) through the cache MMU, then jumps to _esp32s2_start
 * (boot.S), which sets up the caches and enters _start. So .data runs
 * where it is loaded and startup copies nothing.
 *
 * L32R reaches only backwards, up to 256 KB: each output section keeps its
 * literal pools together with its code so the linker can place them.
 */
ENTRY(_esp32s2_start)

#ifndef TRAP_STACK_SIZE
#define TRAP_STACK_SIZE 8K
#endif

#define __total_stack_size (__stack_size)
#define __total_trap_stack_size (TRAP_STACK_SIZE)

/* The second-stage bootloader's loader code starts here (as DRAM) while it
   copies the app's RAM segments; they must end below it. */
__loadable_dram_end = 0x3FFDE000;

/* Mask ROM routines (addresses from ESP-IDF's esp32s2.rom.ld). */
PROVIDE(ets_printf = 0x4000fee0);
PROVIDE(uart_tx_one_char = 0x40012b10);
PROVIDE(uart_tx_flush = 0x40012b40);
PROVIDE(ets_delay_us = 0x4000d888);
PROVIDE(ets_get_cpu_frequency = 0x4000d8b0);
PROVIDE(ets_update_cpu_frequency = 0x4000d8a4);
PROVIDE(Cache_Allocate_SRAM = 0x40018d6c);
PROVIDE(Cache_Suspend_ICache = 0x40018ca4);
PROVIDE(Cache_Resume_ICache = 0x40018cdc);
PROVIDE(Cache_Set_ICache_Mode = 0x4001803c);
PROVIDE(Cache_Invalidate_ICache_All = 0x40018420);
PROVIDE(Cache_Set_DCache_Mode = 0x40018074);
PROVIDE(Cache_Invalidate_DCache_All = 0x4001842c);
PROVIDE(Cache_Enable_DCache = 0x40018d58);
PROVIDE(cache_dbus_mmu_set = 0x40018eb0);
PROVIDE(ets_efuse_get_spiconfig = 0x4000e4a0);
PROVIDE(SelectSpiQIO = 0x40015b88);
PROVIDE(esp_rom_spi_set_op_mode = 0x400179e8);
PROVIDE(esp_rom_spi_cmd_config = 0x40017c58);
PROVIDE(esp_rom_spi_cmd_start = 0x40017ba8);
PROVIDE(rom_i2c_readReg_Mask = 0x4000a9c4);
PROVIDE(rom_i2c_writeReg_Mask = 0x4000aa00);

SECTIONS
{
    /* Code that runs from SRAM: the vectors (VECBASE needs 1 KB
       alignment), startup, the trap handler and code marked .iram1 (it
       runs while flash is busy or the cache is off). */
    .iram.text : ALIGN(1024)
    {
        _iram_text_start = .;
        KEEP(*(.text.vectors))
        KEEP(*(.literal.start .text.start))
        KEEP(*(.literal.trap .text.trap))
        *(.iram1.literal .iram1 .iram1.*)
        . = ALIGN(16);
        _iram_text_end = .;
    } > IRAM

    /* IRAM and DRAM are the same SRAM: data starts past the IRAM code. */
    .dram.skip (NOLOAD) :
    {
        . = ORIGIN(DRAM) + (_iram_text_end - ORIGIN(IRAM));
    } > DRAM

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

    /* The trap handler's stack (vectors.S); traps never nest. */
    .trap_stack (NOLOAD) :
    {
        . = ALIGN(16);
        __trap_stack_bottom = .;
        __trap_stack_one = . + TRAP_STACK_SIZE;
        . += __total_trap_stack_size;
        . = ALIGN(16);
        __trap_stack_top = .;
    } > DRAM

    /* Internal SRAM reserved for DMA-capable allocators (such as Wi-Fi) when
       the main heap lives in PSRAM; empty when HEAP is already DRAM. */
    .internal_heap (NOLOAD) :
    {
        . = ALIGN(16);
        __internal_heap_start = .;
        . = (ORIGIN(HEAP) == ORIGIN(DRAM))
            ? .
            : ((ORIGIN(STACK) == ORIGIN(DRAM))
                ? (ORIGIN(DRAM) + LENGTH(DRAM) - __total_stack_size)
                : (ORIGIN(DRAM) + LENGTH(DRAM)));
        . = ALIGN(16);
        __internal_heap_end = .;
    } > DRAM

    /* The heap fills the rest of SRAM below the boot stack or, when
       HEAP_REGION selects it (the psram tag), the whole of PSRAM. */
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
       esp_app_desc_t the bootloader checks before it boots the app: magic,
       eFuse block revisions 0 to 0xFFFF (any) and the 64 KB MMU page. */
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

    /* Code starts 0x20 into the window's first page, like rodata: the
       image places each flash segment at a file offset congruent to its
       address modulo 64 KB, and its headers take the first 0x20 bytes. */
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

    ASSERT(__data_end <= __loadable_dram_end, "IRAM code and .data overlap the bootloader's memory")
    ASSERT(__heap_end >= __heap_start, "DRAM overflowed")
    ASSERT(__bss_end <= __stack_bottom, "DRAM overflowed into the boot stacks")
    ASSERT((__stack_size & 15) == 0, "__stack_size must be 16-byte aligned")
    ASSERT(((TRAP_STACK_SIZE) & 15) == 0, "TRAP_STACK_SIZE must be 16-byte aligned")
    ASSERT(__dram_end == __dram_start, "the .dram region section is not supported on the ESP32-S2; use .dram1")
    ASSERT(__iram_end == __iram_start, "the .iram region section is not loaded on the ESP32-S2; use .iram1")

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
