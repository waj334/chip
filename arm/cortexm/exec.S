.syntax unified
.thumb

// Call-frame information lets a debugger unwind through runtime.exec, both on
// a goroutine's entry path and when running deferred calls. SiGo firmware keeps
// .debug_frame, not .eh_frame.
.cfi_sections .debug_frame

.global runtime.exec
.type runtime.exec, %function
.thumb_func

runtime.exec:
    .cfi_startproc
    // Check whether runtime.exec itself was entered correctly.
    mov  r2, sp
    movs r3, #7
    tst  r2, r3
    bne  .Lbad_entry_stack_alignment

    push {r7, lr}
    .cfi_def_cfa_offset 8
    .cfi_offset r7, -8
    .cfi_offset lr, -4
    mov  r7, sp

    // Check whether our prologue preserved alignment.
    mov  r2, sp
    tst  r2, r3
    bne  .Lbad_call_stack_alignment

    blx  r1
    pop  {r7, pc}

    // Reached before the push: nothing saved yet.
    .cfi_def_cfa_offset 0
    .cfi_restore r7
    .cfi_restore lr
.Lbad_entry_stack_alignment:
    bkpt #4
    b    .Lbad_entry_stack_alignment

    // Reached after the push.
    .cfi_def_cfa_offset 8
    .cfi_offset r7, -8
    .cfi_offset lr, -4
.Lbad_call_stack_alignment:
    bkpt #5
    b    .Lbad_call_stack_alignment
    .cfi_endproc

.size runtime.exec, .-runtime.exec