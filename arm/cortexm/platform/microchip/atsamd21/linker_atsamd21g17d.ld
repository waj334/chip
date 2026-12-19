MEMORY
{
 FLASH    (rwx) : ORIGIN = 0x0000000000, LENGTH = 128K /* Internal Flash */
 RWW      (rw)  : ORIGIN = 0x0000400000, LENGTH = 4K   /* Read-While-Write EEPROM Emulation Flash */
 HMCRAMC0 (rwx) : ORIGIN = 0x0020000000, LENGTH = 16K  /* Internal SRAM */
#ifdef EXTRA_MEMORY_REGIONS
 EXTRA_MEMORY_REGIONS
#endif
}

#ifndef TEXT_REGION
#define TEXT_REGION FLASH
#endif
#ifndef RAM_REGION
#define RAM_REGION HMCRAMC0
#endif
#ifndef HEAP_REGION
#define HEAP_REGION HMCRAMC0
#endif
#ifndef STACK_REGION
#define STACK_REGION HMCRAMC0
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

	.rww (NOLOAD) : ALIGN(32)
	{
		__rww_start = .;
		KEEP(*(.rww))
		KEEP(*(.rww.*))
		. = ALIGN(32);
		__rww_end = .;
	} > RWW

	.hmcramc0 (NOLOAD) : ALIGN(32)
	{
		__hmcramc0_start = .;
		KEEP(*(.hmcramc0))
		KEEP(*(.hmcramc0.*))
		. = ALIGN(32);
		__hmcramc0_end = .;
	} > HMCRAMC0
}

__stack_size = 2K;
#include <program.ld>
