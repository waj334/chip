//go:build gdbstub && arm && !riscv && smp

#ifdef __thumb2__
.syntax unified
.thumb

// uint32_t gdbstub_core_index(void): the calling core, from SIO CPUID. It
// clobbers r0 alone, as the GDB stub's DebugMonitorHandler requires.
.section .text.gdbstub_core_index, "ax", %progbits
.global gdbstub_core_index
.type gdbstub_core_index, %function
.thumb_func
gdbstub_core_index:
    ldr r0, =0xD0000000
    ldr r0, [r0]
    bx lr
.size gdbstub_core_index, .-gdbstub_core_index
#endif
