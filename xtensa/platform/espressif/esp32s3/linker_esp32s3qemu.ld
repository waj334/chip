MEMORY
{
 DROM  (rx)  : ORIGIN = 0x003c000000, LENGTH = 32M  /* Flash, data bus */
 PSRAM (rwx) : ORIGIN = 0x003d000000, LENGTH = 16M  /* PSRAM, data bus */
 DRAM  (rwx) : ORIGIN = 0x003fc88000, LENGTH = 389K /* SRAM1, data bus */
 IRAM  (rwx) : ORIGIN = 0x0040378000, LENGTH = 389K /* SRAM1, instruction bus */
 IROM  (rx)  : ORIGIN = 0x0042000000, LENGTH = 32M  /* Flash, instruction bus */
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
#define STACK_REGION DRAM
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

	.dram (NOLOAD) : ALIGN(32)
	{
		__dram_start = .;
		KEEP(*(.dram))
		KEEP(*(.dram.*))
		. = ALIGN(32);
		__dram_end = .;
	} > DRAM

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
#include <esp32s3.ld>
