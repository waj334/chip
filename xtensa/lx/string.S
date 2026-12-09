// memmove, memcpy and memset for Xtensa. The Xtensa sysroots build
// picolibc's portable C string functions, which copy byte by byte (always
// under -Os, and below 16 bytes otherwise). Go needs aligned pointer-sized
// words copied and cleared whole: another core, or an interrupt, must never
// see half of a pointer. These move a word at a time once both addresses
// are word-aligned, and link ahead of libc's.

.section .text.memmove, "ax", @progbits
.balign 4
.global memmove
.type memmove, @function
.global memcpy
.type memcpy, @function
// memmove(dst=a2, src=a3, n=a4) returns dst. memcpy shares it.
memmove:
memcpy:
    entry a1, 32
    mov   a7, a2
    beqz  a4, .Lmove_ret
    // Copy forward unless dst lies inside (src, src+n): dst - src, taken
    // unsigned, is at least n when dst is below src or past the source.
    sub   a5, a2, a3
    bgeu  a5, a4, .Lfwd

    // Backward, from the ends.
    add   a2, a2, a4
    add   a3, a3, a4
    xor   a5, a2, a3
    extui a5, a5, 0, 2
    bnez  a5, .Lbbytes
1:  extui a5, a2, 0, 2
    beqz  a5, 2f
    beqz  a4, .Lmove_ret
    addi  a2, a2, -1
    addi  a3, a3, -1
    l8ui  a6, a3, 0
    s8i   a6, a2, 0
    addi  a4, a4, -1
    j     1b
2:  bltui a4, 4, .Lbbytes
    addi  a2, a2, -4
    addi  a3, a3, -4
    l32i  a6, a3, 0
    s32i  a6, a2, 0
    addi  a4, a4, -4
    j     2b
.Lbbytes:
    beqz  a4, .Lmove_ret
    addi  a2, a2, -1
    addi  a3, a3, -1
    l8ui  a6, a3, 0
    s8i   a6, a2, 0
    addi  a4, a4, -1
    j     .Lbbytes

.Lfwd:
    xor   a5, a2, a3
    extui a5, a5, 0, 2
    bnez  a5, .Lfbytes
3:  extui a5, a2, 0, 2
    beqz  a5, 4f
    beqz  a4, .Lmove_ret
    l8ui  a6, a3, 0
    s8i   a6, a2, 0
    addi  a2, a2, 1
    addi  a3, a3, 1
    addi  a4, a4, -1
    j     3b
4:  bltui a4, 4, .Lfbytes
    l32i  a6, a3, 0
    s32i  a6, a2, 0
    addi  a2, a2, 4
    addi  a3, a3, 4
    addi  a4, a4, -4
    j     4b
.Lfbytes:
    beqz  a4, .Lmove_ret
    l8ui  a6, a3, 0
    s8i   a6, a2, 0
    addi  a2, a2, 1
    addi  a3, a3, 1
    addi  a4, a4, -1
    j     .Lfbytes

.Lmove_ret:
    mov   a2, a7
    retw
.size memmove, .-memmove
.size memcpy, .-memcpy

.section .text.memset, "ax", @progbits
.balign 4
.global memset
.type memset, @function
// memset(dst=a2, c=a3, n=a4) returns dst.
memset:
    entry a1, 32
    mov   a7, a2
    extui a3, a3, 0, 8
    slli  a5, a3, 8
    or    a3, a3, a5
    slli  a5, a3, 16
    or    a3, a3, a5
1:  extui a5, a2, 0, 2
    beqz  a5, 2f
    beqz  a4, .Lset_ret
    s8i   a3, a2, 0
    addi  a2, a2, 1
    addi  a4, a4, -1
    j     1b
2:  bltui a4, 4, 3f
    s32i  a3, a2, 0
    addi  a2, a2, 4
    addi  a4, a4, -4
    j     2b
3:  beqz  a4, .Lset_ret
    s8i   a3, a2, 0
    addi  a2, a2, 1
    addi  a4, a4, -1
    j     3b
.Lset_ret:
    mov   a2, a7
    retw
.size memset, .-memset
