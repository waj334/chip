MEMORY
{
 FLASH   (rwx) : ORIGIN = 0x0000000000, LENGTH = 256K /* Internal Flash */
 HSRAM   (rwx) : ORIGIN = 0x0020000000, LENGTH = 128K /* Internal SRAM */
 BKUPRAM (rw)  : ORIGIN = 0x0047000000, LENGTH = 8K   /* Backup SRAM */
#ifdef EXTRA_MEMORY_REGIONS
 EXTRA_MEMORY_REGIONS
#endif
}

#ifndef TEXT_REGION
#define TEXT_REGION FLASH
#endif
#ifndef RAM_REGION
#define RAM_REGION HSRAM
#endif
#ifndef HEAP_REGION
#define HEAP_REGION HSRAM
#endif
#ifndef STACK_REGION
#define STACK_REGION HSRAM
#endif

REGION_ALIAS("TEXT",  TEXT_REGION);
REGION_ALIAS("RAM",   RAM_REGION);
REGION_ALIAS("HEAP",  HEAP_REGION);
REGION_ALIAS("STACK", STACK_REGION);

SECTIONS
{
	.flash (NOLOAD) : ALIGN(32)
	{
#ifdef NIL_GUARD_SIZE
		. += (ORIGIN(TEXT) != ORIGIN(FLASH) && ABSOLUTE(.) < (NIL_GUARD_SIZE)) ? ((NIL_GUARD_SIZE) - ABSOLUTE(.)) : 0;
#endif
		__flash_start = .;
		KEEP(*(.flash))
		KEEP(*(.flash.*))
		. = ALIGN(32);
		__flash_end = .;
	} > FLASH

	.hsram (NOLOAD) : ALIGN(32)
	{
		__hsram_start = .;
		KEEP(*(.hsram))
		KEEP(*(.hsram.*))
		. = ALIGN(32);
		__hsram_end = .;
	} > HSRAM

	.bkupram (NOLOAD) : ALIGN(32)
	{
		__bkupram_start = .;
		KEEP(*(.bkupram))
		KEEP(*(.bkupram.*))
		. = ALIGN(32);
		__bkupram_end = .;
	} > BKUPRAM
}

__stack_size = 4K;
#include <program.ld>
