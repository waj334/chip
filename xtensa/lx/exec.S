// runtime.exec(args, fn unsafe.Pointer) calls fn(args).

.section .text.runtime.exec, "ax", @progbits
.balign 4
.global runtime.exec
.type runtime.exec, @function
runtime.exec:
    entry  a1, 32
    mov    a10, a2
    callx8 a3
    retw
.size runtime.exec, .-runtime.exec
