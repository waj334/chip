MEMORY
{
 DROM      (rx)  : ORIGIN = 0x003f400000, LENGTH = 4M     /* Flash, data bus */
 PSRAM     (rw)  : ORIGIN = 0x003f800000, LENGTH = 4M     /* PSRAM, data bus */
 BOOTSTACK (rw)  : ORIGIN = 0x003ffb2730, LENGTH = 22736  /* SRAM2, boot stacks */
 TRAPSTACK (rw)  : ORIGIN = 0x003ffb9a20, LENGTH = 16640  /* SRAM2, trap stacks */
 DRAM      (rw)  : ORIGIN = 0x003ffbdb60, LENGTH = 140448 /* SRAM2, data bus */
 SRAM1     (rw)  : ORIGIN = 0x003ffe4360, LENGTH = 113824 /* SRAM1, data bus */
 IRAM      (rwx) : ORIGIN = 0x0040080000, LENGTH = 128K   /* SRAM0, instruction bus */
 IROM      (rx)  : ORIGIN = 0x00400d0000, LENGTH = 3264K  /* Flash, instruction bus */
#ifdef EXTRA_MEMORY_REGIONS
 EXTRA_MEMORY_REGIONS
#endif
}

#ifndef TEXT_REGION
#define TEXT_REGION IROM
#endif
#ifndef RAM_REGION
#define RAM_REGION DRAM
#endif
#ifndef HEAP_REGION
#define HEAP_REGION PSRAM
#endif
#ifndef STACK_REGION
#define STACK_REGION SRAM1
#endif

REGION_ALIAS("TEXT",  TEXT_REGION);
REGION_ALIAS("RAM",   RAM_REGION);
REGION_ALIAS("HEAP",  HEAP_REGION);
REGION_ALIAS("STACK", STACK_REGION);

SECTIONS
{
	.drom (NOLOAD) : ALIGN(32)
	{
		__drom_start = .;
		KEEP(*(.drom))
		KEEP(*(.drom.*))
		. = ALIGN(32);
		__drom_end = .;
	} > DROM

	.psram (NOLOAD) : ALIGN(32)
	{
		__psram_start = .;
		KEEP(*(.psram))
		KEEP(*(.psram.*))
		. = ALIGN(32);
		__psram_end = .;
	} > PSRAM

	.bootstack (NOLOAD) : ALIGN(32)
	{
		__bootstack_start = .;
		KEEP(*(.bootstack))
		KEEP(*(.bootstack.*))
		. = ALIGN(32);
		__bootstack_end = .;
	} > BOOTSTACK

	.trapstack (NOLOAD) : ALIGN(32)
	{
		__trapstack_start = .;
		KEEP(*(.trapstack))
		KEEP(*(.trapstack.*))
		. = ALIGN(32);
		__trapstack_end = .;
	} > TRAPSTACK

	.dram (NOLOAD) : ALIGN(32)
	{
		__dram_start = .;
		KEEP(*(.dram))
		KEEP(*(.dram.*))
		. = ALIGN(32);
		__dram_end = .;
	} > DRAM

	.sram1 (NOLOAD) : ALIGN(32)
	{
		__sram1_start = .;
		KEEP(*(.sram1))
		KEEP(*(.sram1.*))
		. = ALIGN(32);
		__sram1_end = .;
	} > SRAM1

	.iram (NOLOAD) : ALIGN(32)
	{
		__iram_start = .;
		KEEP(*(.iram))
		KEEP(*(.iram.*))
		. = ALIGN(32);
		__iram_end = .;
	} > IRAM

	.irom (NOLOAD) : ALIGN(32)
	{
		__irom_start = .;
		KEEP(*(.irom))
		KEEP(*(.irom.*))
		. = ALIGN(32);
		__irom_end = .;
	} > IROM
}

__stack_size = 8K;
#include <esp32.ld>
