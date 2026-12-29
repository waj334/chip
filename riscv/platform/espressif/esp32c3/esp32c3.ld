/*
 * Program layout for the ESP32-C3, included by the generated
 * linker_esp32c3.ld after MEMORY (IROM, DROM, IRAM, DRAM) and __stack_size.
 *
 * The second-stage bootloader copies every RAM segment of the app image
 * (IRAM code, DRAM data) into SRAM and maps the flash segments (rodata at
 * DROM, code at IROM) through the cache MMU, then jumps to _start. So .data
 * runs where it is loaded and startup copies nothing.
 */
ENTRY(_start)

#ifndef TRAP_STACK_SIZE
#define TRAP_STACK_SIZE 4K
#endif

/* The bootloader runs from the top of SRAM while it loads the app
   (IDF v4.x/v5.x IRAM starts around 0x403CB700 = DRAM 0x3FCCB700, its DRAM
   above 0x3FCD5000) and the ROM keeps data above 0x3FCDE710; loaded segments
   must end below this. */
__loadable_dram_end = 0x3FCCB000;

/* Mask ROM routines (addresses from ESP-IDF's esp32c3.rom.ld). */
PROVIDE(ets_delay_us = 0x40000050);
PROVIDE(uart_tx_one_char = 0x40000068);
PROVIDE(uart_tx_flush = 0x40000080);
PROVIDE(esp_rom_spiflash_erase_block = 0x40000124);
PROVIDE(esp_rom_spiflash_erase_sector = 0x40000128);
PROVIDE(esp_rom_spiflash_write = 0x4000012c);
PROVIDE(esp_rom_spiflash_read = 0x40000130);
PROVIDE(esp_rom_spiflash_unlock = 0x40000140);
PROVIDE(Cache_Invalidate_Addr = 0x400004d4);
PROVIDE(Cache_Invalidate_ICache_All = 0x400004d8);
PROVIDE(Cache_Suspend_ICache = 0x40000524);
PROVIDE(Cache_Resume_ICache = 0x40000528);
PROVIDE(ets_update_cpu_frequency = 0x40000588);
PROVIDE(rom_i2c_readReg_Mask = 0x40001958);
PROVIDE(rom_i2c_writeReg_Mask = 0x40001960);

/* Bind memory primitives to Mask ROM (zero-wait-state, flash-cache-independent,
   and 32-bit word-aligned for APB MMIO registers such as Wi-Fi MAC crypto keys). */
memset = 0x40000354;
memcpy = 0x40000358;
memmove = 0x4000035c;
memcmp = 0x40000360;

SECTIONS
{
    /* Code that runs from SRAM: startup, the trap vector and handler,
       interrupt dispatch and handlers, and code marked .iram1 or .phyiram
       (it runs while flash is busy or the cache is off). */
    .iram.text : ALIGN(16)
    {
        _iram_text_start = .;
        KEEP(*(.text.start))
        KEEP(*(.text.trap))
        *(.text.DefaultInterruptHandler .text.rv32_dispatch_interrupt)
        *(.text.interrupt .text.interrupt.*)
        *(.iram1 .iram1.*)
        *(.phyiram .phyiram.*)
        *(.high_perf_code_iram .high_perf_code_iram.*)
        *(.isr_iram .isr_iram.*)
        *(.conn_iram .conn_iram.*)
        *(.sleep_iram .sleep_iram.*)
#ifdef WIFI_FAST_PATH_IN_IRAM
        *(.wifi0iram .wifi0iram.*)
        *(.wifirxiram .wifirxiram.*)
        *(.wifislprxiram .wifislprxiram.*)
        *(.wifislpiram .wifislpiram.*)
        *(.wifiextrairam .wifiextrairam.*)
        *(.coexiram .coexiram.*)
        *(.coexsleepiram .coexsleepiram.*)
        *(.wifiorslpiram .wifiorslpiram.*)
#endif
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
        *(.rodata.__irq_table)
        *(.noptrdata .noptrdata.*)
        . = ALIGN(8);
        __gc_scan_start = .;
        *(.data .data.*)
        *(.dram1 .dram1.*)
        . = ALIGN(8);
        PROVIDE(__global_pointer$ = . + 0x800);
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

    .trap_stack (NOLOAD) :
    {
        . = ALIGN(16);
        __trap_stack_bottom = .;
        . += TRAP_STACK_SIZE;
        __trap_stack_top = .;
    } > DRAM

    .heap (NOLOAD) :
    {
        . = ALIGN(16);
        __heap_start = .;
    } > DRAM

    __heap_end = (ORIGIN(DRAM) + LENGTH(DRAM) - __stack_size) & ~15;

    .stack ((ORIGIN(DRAM) + LENGTH(DRAM) - __stack_size) & ~15) (NOLOAD) :
    {
        __stack_bottom = .;
        . += __stack_size;
        __stack_top = .;
    } > DRAM

    /* Flash, data bus. */
    .rodata : ALIGN(16)
    {
        _rodata_start = .;
        *(.rodata .rodata.* .rodata_wlog_*)
        *(.srodata .srodata.*)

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

    /* Both flash buses translate through one MMU table indexed by the
       64 KB page within the window, so code starts on the first page past
       the rodata pages. */
    .irom.skip (NOLOAD) :
    {
        . = ORIGIN(IROM) + ALIGN(_rodata_end - ORIGIN(DROM), 0x10000);
    } > IROM

    .text : ALIGN(16)
    {
        _text_start = .;
        *(.text .text.*)
#ifndef WIFI_FAST_PATH_IN_IRAM
        *(.wifi0iram .wifi0iram.*)
        *(.wifirxiram .wifirxiram.*)
        *(.wifislprxiram .wifislprxiram.*)
        *(.wifislpiram .wifislpiram.*)
        *(.wifiextrairam .wifiextrairam.*)
        *(.coexiram .coexiram.*)
        *(.coexsleepiram .coexsleepiram.*)
        *(.wifiorslpiram .wifiorslpiram.*)
#endif
        . = ALIGN(16);
        _text_end = .;
    } > IROM

    ASSERT(__data_end <= __loadable_dram_end, "IRAM code and .data overlap the bootloader's memory")
    ASSERT(__heap_end >= __heap_start, "DRAM overflowed")
    ASSERT(__dram_end == __dram_start, "the .dram region section is not supported on the ESP32-C3; use .dram1")
    ASSERT(__iram_end == __iram_start, "the .iram region section is not loaded on the ESP32-C3; use .iram1")

    /* GC scans [__gc_scan_start, __gc_scan_end), excluding .noptrdata and .noptrbss. */

    /DISCARD/ :
    {
        *(.note .note.*)
        *(.eh_frame .eh_frame.*)
        *(.fini_array .fini_array.*)
        *(.dtors .dtors.*)
    }
}

__globals_start = __data_start;
__globals_end   = __bss_end;
__stack         = __stack_top;
