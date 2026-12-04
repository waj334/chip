MEMORY
{
 FLASH (rx)  : ORIGIN = 0x10000000, LENGTH = 4M   /* External QSPI XIP Flash */
 SRAM  (rwx) : ORIGIN = 0x20000000, LENGTH = 520K /* On-chip SRAM */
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

/* Embed the required RP2350 PICOBIN_BLOCK metadata immediately after .isr_vector. */
#define POST_VECTOR_SECTIONS . = ALIGN(4); KEEP(*(.picobin_block))

__stack_size = 8K;
#include <program.ld>
