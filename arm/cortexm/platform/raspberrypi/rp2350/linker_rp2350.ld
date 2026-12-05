MEMORY
{
 FLASH (rx)  : ORIGIN = 0x0010000000, LENGTH = 4M   /* External QSPI XIP Flash */
 SRAM  (rwx) : ORIGIN = 0x0020000000, LENGTH = 520K /* On-chip SRAM (SRAM0-9) */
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
#define POST_VECTOR_SECTIONS . = ALIGN(4); KEEP(*(.picobin_block))
#include <program.ld>
