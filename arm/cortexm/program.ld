ENTRY(ResetHandler)

#ifndef NUM_CORES
#define NUM_CORES 1
#endif

#define __total_stack_size ((__stack_size) * (NUM_CORES))

SECTIONS
{
    /*
     * Loaded sections ahead of the program, outside the TEXT region: for
     * example a boot stub in internal flash that must run before TEXT can be
     * fetched (memory-mapped external flash).
     */
    #ifdef PRE_PROGRAM_SECTIONS
        PRE_PROGRAM_SECTIONS
    #endif

    /* Code, read-only data, init arrays. */
    #ifdef TEXT_OFFSET
    .text (ORIGIN(TEXT) + (TEXT_OFFSET)) :
    #else
    .text :
    #endif
    {
        #ifdef PRE_TEXT_SECTIONS
            PRE_TEXT_SECTIONS
        #endif

        KEEP(*(.isr_vector))

        /*
         * A nilguard build makes accesses to [0, NIL_GUARD_SIZE) fault: no
         * code or data may sit there. The vector table may, since vector
         * fetches ignore the MPU.
         */
        #ifdef NIL_GUARD_SIZE
            . += (ABSOLUTE(.) < (NIL_GUARD_SIZE)) ? ((NIL_GUARD_SIZE) - ABSOLUTE(.)) : 0;
        #endif

        #ifdef POST_VECTOR_SECTIONS
            POST_VECTOR_SECTIONS
        #endif

        *(.text)
        *(.text.*)

        *(.rodata)
        *(.rodata.*)

        /*
         * Picolibc constructor arrays.
         *
         * __bothinit_array_* covers the contiguous preinit and init
         * arrays for Picolibc builds without _init/_fini functions.
         */
        . = ALIGN(8);

        PROVIDE_HIDDEN(__preinit_array_start = .);
        PROVIDE_HIDDEN(__bothinit_array_start = .);

        KEEP(*(.preinit_array))

        PROVIDE_HIDDEN(__preinit_array_end = .);
        PROVIDE_HIDDEN(__init_array_start = .);

        KEEP(*(SORT_BY_INIT_PRIORITY(.init_array.*)
               SORT_BY_INIT_PRIORITY(.ctors.*)))
        KEEP(*(.init_array .ctors))

        PROVIDE_HIDDEN(__init_array_end = .);
        PROVIDE_HIDDEN(__bothinit_array_end = .);
    } > TEXT

    /* Initialized data. VMA in RAM, LMA in TEXT (startup copies). */
    .data :
    {
        __data_start = .;
        *(.noptrdata .noptrdata.*)
        . = ALIGN(8);
        __gc_scan_start = .;

        *(.data .data.*)
        *(.sdata .sdata.*)
        *(.gnu.linkonce.d.*)
        *(.gnu.linkonce.s.*)

        . = ALIGN(8);
        __data_end = .;
    } > RAM AT > TEXT

    PROVIDE(__data_source = LOADADDR(.data));
    PROVIDE(__data_size = __data_end - __data_start);

    /* Zero-initialized data. */
    .bss (NOLOAD) :
    {
        __bss_start = .;

        *(.sbss .sbss.*)
        *(.gnu.linkonce.sb.*)
        *(.bss .bss.*)
        *(.gnu.linkonce.b.*)
        *(COMMON)

        . = ALIGN(8);
        __gc_scan_end = .;
        *(.noptrbss .noptrbss.*)
        . = ALIGN(8);
        __bss_end = .;
    } > RAM

    PROVIDE(__bss_size = __bss_end - __bss_start);

    /*
     * Optional shared non-zeroed IPC memory region for AMP / dual-core IPC.
     * Objects annotated with //sigo:section .ipc_shared land here and are not
     * clobbered by either core's .bss initialization.
     */
    #ifdef IPC_REGION
    .ipc_shared (NOLOAD) : ALIGN(32)
    {
        __ipc_shared_start = .;
        KEEP(*(.ipc_shared .ipc_shared.*))
        . = ALIGN(32);
        __ipc_shared_end = .;
    } > IPC_REGION
    #endif

    /*
     * Explicit sections that live in the heap region must be emitted before
     * .heap consumes the rest of HEAP.
     *
     * Board/linker wrappers can define HEAP_RESERVED_SECTIONS to place fixed
     * framebuffers, DMA pools, external RAM objects, etc. before the heap.
     */
    #ifdef HEAP_RESERVED_SECTIONS
        HEAP_RESERVED_SECTIONS
    #endif

    .heap (NOLOAD) :
    {
        . = ALIGN(8);
        __heap_start = .;

        . = (ORIGIN(STACK) == ORIGIN(HEAP))
            ? (ORIGIN(HEAP) + LENGTH(HEAP) - __total_stack_size)
            : (ORIGIN(HEAP) + LENGTH(HEAP));

        . = ALIGN(8);
        __heap_end = .;
    } > HEAP

    .stack ((ORIGIN(STACK) + LENGTH(STACK) - __total_stack_size) & ~7) (NOLOAD) :
    {
        . = ALIGN(8);
        __stack_bottom = .;

        . += __total_stack_size;
        . = ALIGN(8);
        __stack_top = .;
    } > STACK

    ASSERT((__stack_size & 7) == 0, "__stack_size must be 8-byte aligned")
    ASSERT((__stack_bottom & 7) == 0, "stack bottom is not 8-byte aligned")
    ASSERT((__stack_top & 7) == 0, "stack top is not 8-byte aligned")
    ASSERT(__heap_end >= __heap_start, "heap region overflowed by explicit sections")
    ASSERT(__stack_top <= ORIGIN(STACK) + LENGTH(STACK), "stack exceeds stack region")
    ASSERT(__heap_end <= __stack_bottom || ORIGIN(STACK) != ORIGIN(HEAP), "heap overlaps stack")

    /* GC scans [__gc_scan_start, __gc_scan_end), excluding .noptrdata and .noptrbss. */

    /* Exception handling not needed on bare metal. */
    /DISCARD/ :
    {
        *(.note .note.*)
        *(.eh_frame .eh_frame.*)
        *(.ARM.extab* .gnu.linkonce.armextab.*)
        *(.ARM.exidx*)
        *(.fini_array .fini_array.*)
        *(.dtors .dtors.*)
    }
}

__globals_start = __data_start;
__globals_end   = __bss_end;
_estack         = __stack_top;
__stack         = __stack_top;
