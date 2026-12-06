// runtime.exec(args, fn unsafe.Pointer) calls fn(args). A tail call: fn
// returns straight to exec's caller.

.section .text.runtime.exec, "ax", @progbits
.global runtime.exec
.type runtime.exec, @function
runtime.exec:
    jr a1
.size runtime.exec, .-runtime.exec
