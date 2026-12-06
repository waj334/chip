MEMORY
{
 DRAM (rwx) : ORIGIN = 0x0080000000, LENGTH = 120M /* DRAM */
#ifdef EXTRA_MEMORY_REGIONS
 EXTRA_MEMORY_REGIONS
#endif
}

#ifndef TEXT_REGION
#define TEXT_REGION DRAM
#endif
#ifndef RAM_REGION
#define RAM_REGION DRAM
#endif
#ifndef HEAP_REGION
#define HEAP_REGION DRAM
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
	.dram (NOLOAD) : ALIGN(32)
	{
		__dram_start = .;
		KEEP(*(.dram))
		KEEP(*(.dram.*))
		. = ALIGN(32);
		__dram_end = .;
	} > DRAM
}

__stack_size = 64K;
#include <program.ld>
