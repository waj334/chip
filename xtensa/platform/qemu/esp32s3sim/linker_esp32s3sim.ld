MEMORY
{
 SYSROM (rx)  : ORIGIN = 0x0050000000, LENGTH = 64K  /* SysROM */
 SYSRAM (rwx) : ORIGIN = 0x0060000000, LENGTH = 128M /* SysRAM */
#ifdef EXTRA_MEMORY_REGIONS
 EXTRA_MEMORY_REGIONS
#endif
}

#ifndef TEXT_REGION
#define TEXT_REGION SYSRAM
#endif
#ifndef RAM_REGION
#define RAM_REGION SYSRAM
#endif
#ifndef HEAP_REGION
#define HEAP_REGION SYSRAM
#endif
#ifndef STACK_REGION
#define STACK_REGION SYSRAM
#endif

REGION_ALIAS("TEXT",  TEXT_REGION);
REGION_ALIAS("RAM",   RAM_REGION);
REGION_ALIAS("HEAP",  HEAP_REGION);
REGION_ALIAS("STACK", STACK_REGION);

SECTIONS
{
	.sysrom (NOLOAD) : ALIGN(32)
	{
		__sysrom_start = .;
		KEEP(*(.sysrom))
		KEEP(*(.sysrom.*))
		. = ALIGN(32);
		__sysrom_end = .;
	} > SYSROM

	.sysram (NOLOAD) : ALIGN(32)
	{
		__sysram_start = .;
		KEEP(*(.sysram))
		KEEP(*(.sysram.*))
		. = ALIGN(32);
		__sysram_end = .;
	} > SYSRAM
}

__stack_size = 64K;
#define RESET_VECTOR_REGION SYSROM
#include <program.ld>
