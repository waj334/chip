MEMORY
{
 FLASH (rx)  : ORIGIN = 0x0010000000, LENGTH = 2M   /* External QSPI XIP Flash */
 SRAM  (rwx) : ORIGIN = 0x0020000000, LENGTH = 264K /* On-chip striped + banked SRAM */
#ifdef EXTRA_MEMORY_REGIONS
 EXTRA_MEMORY_REGIONS
#endif
}

#ifndef TEXT_REGION
#define TEXT_REGION FLASH
#endif
#ifndef RAM_REGION
#define RAM_REGION SRAM
#endif
#ifndef HEAP_REGION
#define HEAP_REGION SRAM
#endif
#ifndef STACK_REGION
#define STACK_REGION SRAM
#endif

REGION_ALIAS("TEXT",  TEXT_REGION);
REGION_ALIAS("RAM",   RAM_REGION);
REGION_ALIAS("HEAP",  HEAP_REGION);
REGION_ALIAS("STACK", STACK_REGION);

SECTIONS
{
	.flash (NOLOAD) : ALIGN(32)
	{
		__flash_start = .;
		KEEP(*(.flash))
		KEEP(*(.flash.*))
		. = ALIGN(32);
		__flash_end = .;
	} > FLASH

	.sram (NOLOAD) : ALIGN(32)
	{
		__sram_start = .;
		KEEP(*(.sram))
		KEEP(*(.sram.*))
		. = ALIGN(32);
		__sram_end = .;
	} > SRAM
}

__stack_size = 8K;
#define PRE_TEXT_SECTIONS KEEP(*(.boot2)) . = ALIGN(256);
#include <program.ld>
