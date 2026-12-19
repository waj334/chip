MEMORY
{
 ITCM   (rwx) : ORIGIN = 0x0000000000, LENGTH = 128K  /* Instruction TCM (4 x 32 KB FlexRAM banks) */
 DTCM   (rw)  : ORIGIN = 0x0020000000, LENGTH = 384K  /* Data TCM (12 x 32 KB FlexRAM banks, uncached) */
 OCRAM2 (rwx) : ORIGIN = 0x0020200000, LENGTH = 512K  /* On-chip RAM 2 (512 KB AXI SRAM) */
 FLASH  (rx)  : ORIGIN = 0x0060000000, LENGTH = 7936K /* FlexSPI1 XIP QSPI flash (8 MB minus EEPROM/restore area) */
 PSRAM  (rw)  : ORIGIN = 0x0070000000, LENGTH = 16M   /* Optional external QSPI PSRAM on FlexSPI2 (up to 16 MB) */
#ifdef EXTRA_MEMORY_REGIONS
 EXTRA_MEMORY_REGIONS
#endif
}

#ifndef TEXT_REGION
#define TEXT_REGION FLASH
#endif
#ifndef RAM_REGION
#define RAM_REGION DTCM
#endif
#ifndef HEAP_REGION
#define HEAP_REGION OCRAM2
#endif
#ifndef STACK_REGION
#define STACK_REGION DTCM
#endif

REGION_ALIAS("TEXT",  TEXT_REGION);
REGION_ALIAS("RAM",   RAM_REGION);
REGION_ALIAS("HEAP",  HEAP_REGION);
REGION_ALIAS("STACK", STACK_REGION);

SECTIONS
{
	.itcm (NOLOAD) : ALIGN(32)
	{
#ifdef NIL_GUARD_SIZE
		. += (ORIGIN(TEXT) != ORIGIN(ITCM) && ABSOLUTE(.) < (NIL_GUARD_SIZE)) ? ((NIL_GUARD_SIZE) - ABSOLUTE(.)) : 0;
#endif
		__itcm_start = .;
		KEEP(*(.itcm))
		KEEP(*(.itcm.*))
		. = ALIGN(32);
		__itcm_end = .;
	} > ITCM

	.dtcm (NOLOAD) : ALIGN(32)
	{
		__dtcm_start = .;
		KEEP(*(.dtcm))
		KEEP(*(.dtcm.*))
		. = ALIGN(32);
		__dtcm_end = .;
	} > DTCM

	.ocram2 (NOLOAD) : ALIGN(32)
	{
		__ocram2_start = .;
		KEEP(*(.ocram2))
		KEEP(*(.ocram2.*))
		. = ALIGN(32);
		__ocram2_end = .;
	} > OCRAM2

	.flash (NOLOAD) : ALIGN(32)
	{
		__flash_start = .;
		KEEP(*(.flash))
		KEEP(*(.flash.*))
		. = ALIGN(32);
		__flash_end = .;
	} > FLASH

	.psram (NOLOAD) : ALIGN(32)
	{
		__psram_start = .;
		KEEP(*(.psram))
		KEEP(*(.psram.*))
		. = ALIGN(32);
		__psram_end = .;
	} > PSRAM
}

__stack_size = 16K;
#include <imxrt1062.ld>
