MEMORY
{
 FLASH (rx)  : ORIGIN = 0x10000000, LENGTH = 2M   /* External QSPI XIP Flash */
 SRAM  (rwx) : ORIGIN = 0x20000000, LENGTH = 264K /* On-chip SRAM */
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

/* Place the 256-byte stage-2 XIP bootloader at 0x10000000 before .isr_vector (0x10000100). */
#define PRE_TEXT_SECTIONS KEEP(*(.boot2)) . = ALIGN(256);

__stack_size = 8K;
#include <program.ld>
