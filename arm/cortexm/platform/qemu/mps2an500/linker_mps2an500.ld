MEMORY
{
 SSRAM1  (rwx) : ORIGIN = 0x0000000000, LENGTH = 4M  /* ZBT SSRAM1 (code) */
 SSRAM23 (rwx) : ORIGIN = 0x0020000000, LENGTH = 4M  /* ZBT SSRAM2 and SSRAM3 (data) */
 PSRAM   (rwx) : ORIGIN = 0x0060000000, LENGTH = 16M /* PSRAM (heap) */
#ifdef EXTRA_MEMORY_REGIONS
 EXTRA_MEMORY_REGIONS
#endif
}

#ifndef TEXT_REGION
#define TEXT_REGION SSRAM1
#endif
#ifndef RAM_REGION
#define RAM_REGION SSRAM23
#endif
#ifndef HEAP_REGION
#define HEAP_REGION PSRAM
#endif
#ifndef STACK_REGION
#define STACK_REGION SSRAM23
#endif

REGION_ALIAS("TEXT",  TEXT_REGION);
REGION_ALIAS("RAM",   RAM_REGION);
REGION_ALIAS("HEAP",  HEAP_REGION);
REGION_ALIAS("STACK", STACK_REGION);

SECTIONS
{
	.ssram1 (NOLOAD) : ALIGN(32)
	{
#ifdef NIL_GUARD_SIZE
		. += (ORIGIN(TEXT) != ORIGIN(SSRAM1) && ABSOLUTE(.) < (NIL_GUARD_SIZE)) ? ((NIL_GUARD_SIZE) - ABSOLUTE(.)) : 0;
#endif
		__ssram1_start = .;
		KEEP(*(.ssram1))
		KEEP(*(.ssram1.*))
		. = ALIGN(32);
		__ssram1_end = .;
	} > SSRAM1

	.ssram23 (NOLOAD) : ALIGN(32)
	{
		__ssram23_start = .;
		KEEP(*(.ssram23))
		KEEP(*(.ssram23.*))
		. = ALIGN(32);
		__ssram23_end = .;
	} > SSRAM23

	.psram (NOLOAD) : ALIGN(32)
	{
		__psram_start = .;
		KEEP(*(.psram))
		KEEP(*(.psram.*))
		. = ALIGN(32);
		__psram_end = .;
	} > PSRAM
}

__stack_size = 64K;
#include <program.ld>
