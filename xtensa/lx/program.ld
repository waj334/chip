/*
 * Program layout for Xtensa LX cores (windowed ABI). The platform's generated
 * linker_<variant>.ld defines MEMORY, the TEXT/RAM/HEAP/STACK aliases and
 * __stack_size, then includes this file.
 */
ENTRY(_start)

#ifndef NUM_CORES
#define NUM_CORES 1
#endif

#ifndef TRAP_STACK_SIZE
#define TRAP_STACK_SIZE 8K
#endif

#define __total_stack_size ((__stack_size) * (NUM_CORES))
#define __total_trap_stack_size ((TRAP_STACK_SIZE) * (NUM_CORES))

SECTIONS
{
    /* The core's reset vector, when the platform names the region at its
       address (RESET_VECTOR_REGION): the lx reset stub jumps to _start. */
    #ifdef RESET_VECTOR_REGION
    .reset_vector ORIGIN(RESET_VECTOR_REGION) :
    {
        KEEP(*(.reset_vector))
    } > RESET_VECTOR_REGION
    #endif

    #ifdef TEXT_OFFSET
    .text (ORIGIN(TEXT) + (TEXT_OFFSET)) :
    #else
    .text :
    #endif
    {
        #ifdef PRE_TEXT_SECTIONS
            PRE_TEXT_SECTIONS
        #endif

        /* VECBASE needs 1 KB alignment. */
        . = ALIGN(1024);
        KEEP(*(.text.vectors))
        KEEP(*(.literal.start .text.start))
        KEEP(*(.literal.trap .text.trap))

        #ifdef POST_VECTOR_SECTIONS
            POST_VECTOR_SECTIONS
        #endif

        /* Literal pools stay in the same output section as their code, so
           the linker can place each one in l32r range (below it). */
        *(.literal .text)
        *(.literal.* .text.*)
        *(.iram1.literal .iram1 .iram1.*)
    } > TEXT

    .rodata :
    {
        *(.rodata)
        *(.rodata.*)

        /* Picolibc constructor arrays (see arm/cortexm/program.ld). */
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

        /* Keep .data's load address equal to its address when TEXT and
           RAM are the same region (images that run from RAM). */
        . = ALIGN(8);
    } > TEXT

    /* Initialized data. VMA in RAM, LMA in TEXT (startup copies unless they
       are equal). */
    .data : ALIGN(8)
    {
        __data_start = .;
        *(.noptrdata .noptrdata.*)
        . = ALIGN(8);
        __gc_scan_start = .;
        *(.data .data.*)
        *(.gnu.linkonce.d.*)

        *(.sdata .sdata.*)
        *(.gnu.linkonce.s.*)

        . = ALIGN(8);
        __data_end = .;
    } > RAM AT > TEXT

    PROVIDE(__data_source = LOADADDR(.data));
    PROVIDE(__data_size = __data_end - __data_start);

    .bss (NOLOAD) :
    {
        . = ALIGN(8);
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

    /* Per-core stack(s) for the trap handler (vectors.S); traps never nest. */
    .trap_stack (NOLOAD) :
    {
        . = ALIGN(16);
        __trap_stack_bottom = .;
        __trap_stack_one = . + TRAP_STACK_SIZE;
        . += __total_trap_stack_size;
        . = ALIGN(16);
        __trap_stack_top = .;
    } > RAM

    #ifdef IPC_REGION
    .ipc_shared (NOLOAD) : ALIGN(32)
    {
        __ipc_shared_start = .;
        KEEP(*(.ipc_shared .ipc_shared.*))
        . = ALIGN(32);
        __ipc_shared_end = .;
    } > IPC_REGION
    #endif

    #ifdef HEAP_RESERVED_SECTIONS
        HEAP_RESERVED_SECTIONS
    #endif

    .heap (NOLOAD) :
    {
        . = ALIGN(16);
        __heap_start = .;

        . = (ORIGIN(STACK) == ORIGIN(HEAP))
            ? (ORIGIN(HEAP) + LENGTH(HEAP) - __total_stack_size)
            : (ORIGIN(HEAP) + LENGTH(HEAP));

        . = ALIGN(16);
        __heap_end = .;
    } > HEAP

    .stack ((ORIGIN(STACK) + LENGTH(STACK) - __total_stack_size) & ~15) (NOLOAD) :
    {
        __stack_bottom = .;
        . += __total_stack_size;
        . = ALIGN(16);
        __stack_top = .;
    } > STACK

    ASSERT((__stack_size & 15) == 0, "__stack_size must be 16-byte aligned")
    ASSERT(((TRAP_STACK_SIZE) & 15) == 0, "TRAP_STACK_SIZE must be 16-byte aligned")
    ASSERT(__heap_end >= __heap_start, "heap region overflowed by explicit sections")
    ASSERT(__stack_top <= ORIGIN(STACK) + LENGTH(STACK), "stack exceeds stack region")
    ASSERT(__heap_end <= __stack_bottom || ORIGIN(STACK) != ORIGIN(HEAP), "heap overlaps stack")

    /* GC scans [__gc_scan_start, __gc_scan_end), excluding .noptrdata and .noptrbss. */

    /DISCARD/ :
    {
        #ifndef RESET_VECTOR_REGION
        *(.reset_vector)
        #endif
        *(.note .note.*)
        *(.eh_frame .eh_frame.*)
        *(.fini_array .fini_array.*)
        *(.dtors .dtors.*)
    }
}

__globals_start = __data_start;
__globals_end   = __bss_end;
__stack         = __stack_top;
