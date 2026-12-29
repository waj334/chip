// Exception vectors, trap entry and goroutine context switch for Xtensa LX
// cores running the windowed register ABI.
//
// Every level-1 exception and interrupt (the core runs with PS.UM set, so
// both arrive at the user exception vector) saves the interrupted context
// as a FRAME_SIZE frame below the interrupted stack pointer, spills every
// other live register window to its stack, and runs the Go trap handler on
// the dedicated trap stack. With only the current window left live, a
// context is entirely in memory: its frame plus the windows spilled to its
// stack. Resuming one loads the frame into the current window, marks that
// window the only live one, and returns with rfe; the resumed code's callers
// come back through window underflow as it returns into them.
//
// The frame sits 16 bytes below the interrupted stack pointer: those 16
// bytes are the base save area where window overflow stores the
// interrupted function's caller's a0-a3.
//
// A pending context switch (lx_switchPending, set by gosched) is taken after
// the handler: runtime.schedule picks the next goroutine and the trap
// returns through that goroutine's saved frame. A new goroutine starts from
// a frame built by initGoroutine (goroutine.go) in the same layout.

// With SIGO_SMP each core has its own trap stack and its own entries in
// lx_inTrap, lx_switchPending and lx_trapFrame, indexed by the core index
// that start-up keeps in MISC0 (see start.S).

// Keep in sync with runtime.goroutine and runtime.cpuSlot (32-bit).
.equ GOROUTINE_STACK_TOP_OFFSET,   0
.equ CPU_CURRENT_GOROUTINE_OFFSET, 0
.equ CPU_LAST_GOROUTINE_OFFSET,    4

// Keep in sync with trapFrame in goroutine.go. FRAME_SIZE + 16 is 256, one
// addmi step.
.equ FRAME_PC,        0
.equ FRAME_PS,        4
.equ FRAME_A0,        8
.equ FRAME_A1,       12
.equ FRAME_A2,       16
.equ FRAME_A3,       20
.equ FRAME_A4,       24
.equ FRAME_A5,       28
.equ FRAME_A6,       32
.equ FRAME_A7,       36
.equ FRAME_A8,       40
.equ FRAME_A9,       44
.equ FRAME_A10,      48
.equ FRAME_A11,      52
.equ FRAME_A12,      56
.equ FRAME_A13,      60
.equ FRAME_A14,      64
.equ FRAME_A15,      68
.equ FRAME_SAR,      72
.equ FRAME_EXCCAUSE, 76
.equ FRAME_EXCVADDR, 80
.equ FRAME_LBEG,     84
.equ FRAME_LEND,     88
.equ FRAME_LCOUNT,   92
.equ FRAME_SCOMPARE1, 96
.equ FRAME_BR,       100
.equ FRAME_ACCLO,    104
.equ FRAME_ACCHI,    108
.equ FRAME_FCR,      112
.equ FRAME_FSR,      116
.equ FRAME_F0,       120
.equ FRAME_SIZE,     240

// PS fields.
.equ PS_EXCM,    0x10
.equ PS_UM,      0x20
.equ PS_WOE_BIT, 18

// Interrupt level the handler runs at: masks every level-1 to level-3
// interrupt (XCHAL_EXCM_LEVEL on ESP32 cores) while window exceptions stay
// enabled for the Go code it calls.
.equ HANDLER_INTLEVEL, 3

// EXCCAUSE values.
.equ EXCCAUSE_ALLOCA, 5

// Spills every live register window except the current one to its stack
// frame, through the window overflow handlers. Needs PS.WOE set, PS.EXCM
// clear and interrupts masked; a1 must be the current frame's stack pointer.
// Touching a12 after each rotation triggers an overflow for any other frame
// owning the next three quarters of the 64-register file; the rotations add
// up to a full turn, back to the current window.
.macro SPILL_ALL_WINDOWS
    and  a12, a12, a12
    rotw 3
    and  a12, a12, a12
    rotw 3
    and  a12, a12, a12
    rotw 3
    and  a12, a12, a12
    rotw 3
    and  a12, a12, a12
    rotw 4
.endm

// Sets a register to the handler's PS: user vector mode, window exceptions
// enabled, interrupts masked up to HANDLER_INTLEVEL. Clobbers \tmp.
.macro HANDLER_PS reg, tmp
    movi \reg, PS_UM | HANDLER_INTLEVEL
    movi \tmp, 1
    slli \tmp, \tmp, PS_WOE_BIT
    or   \reg, \reg, \tmp
.endm

// ---------------------------------------------------------------------------
// Vector table. VECBASE points here; the offsets are fixed by the core
// configuration (identical on the ESP32, ESP32-S2 and ESP32-S3).
// ---------------------------------------------------------------------------
.section .text.vectors, "ax", @progbits
.balign 1024
.global _lx_vectors
.type _lx_vectors, @function
_lx_vectors:

// Window overflow and underflow handlers: the standard Xtensa sequences.
// a0-a3 (or more) of the frame being spilled are stored below its callee's
// stack pointer; extra registers of call8/call12 frames go to the top of
// their own frame, found through their caller's stack pointer.
.org 0x000
_WindowOverflow4:
    s32e a0, a5, -16
    s32e a1, a5, -12
    s32e a2, a5, -8
    s32e a3, a5, -4
    rfwo

.org 0x040
_WindowUnderflow4:
    l32e a0, a5, -16
    l32e a1, a5, -12
    l32e a2, a5, -8
    l32e a3, a5, -4
    rfwu

.org 0x080
_WindowOverflow8:
    s32e a0, a9, -16
    l32e a0, a1, -12
    s32e a2, a9, -8
    s32e a1, a9, -12
    s32e a3, a9, -4
    s32e a4, a0, -32
    s32e a5, a0, -28
    s32e a6, a0, -24
    s32e a7, a0, -20
    rfwo

.org 0x0C0
_WindowUnderflow8:
    l32e a1, a9, -12
    l32e a0, a9, -16
    l32e a7, a1, -12
    l32e a2, a9, -8
    l32e a4, a7, -32
    l32e a3, a9, -4
    l32e a5, a7, -28
    l32e a6, a7, -24
    l32e a7, a7, -20
    rfwu

.org 0x100
_WindowOverflow12:
    s32e a0,  a13, -16
    l32e a0,  a1,  -12
    s32e a1,  a13, -12
    s32e a2,  a13, -8
    s32e a3,  a13, -4
    s32e a4,  a0,  -48
    s32e a5,  a0,  -44
    s32e a6,  a0,  -40
    s32e a7,  a0,  -36
    s32e a8,  a0,  -32
    s32e a9,  a0,  -28
    s32e a10, a0,  -24
    s32e a11, a0,  -20
    rfwo

.org 0x140
_WindowUnderflow12:
    l32e a1,  a13, -12
    l32e a0,  a13, -16
    l32e a11, a1,  -12
    l32e a2,  a13, -8
    l32e a4,  a11, -48
    l32e a8,  a11, -32
    l32e a3,  a13, -4
    l32e a5,  a11, -44
    l32e a6,  a11, -40
    l32e a7,  a11, -36
    l32e a9,  a11, -28
    l32e a10, a11, -24
    l32e a11, a11, -20
    rfwu

// Levels 2 and above are not used: every interrupt the runtime enables is
// level 1. An unexpected one stops the core where a debugger can see it.
.org 0x180
_Level2Vector:
    break 1, 15
    j _Level2Vector

.org 0x1C0
_Level3Vector:
    break 1, 15
    j _Level3Vector

.org 0x200
_Level4Vector:
    break 1, 15
    j _Level4Vector

.org 0x240
_Level5Vector:
    break 1, 15
    j _Level5Vector

.org 0x280
_DebugVector:
    j _DebugVector

.org 0x2C0
_NMIVector:
    j _NMIVector

// The core never runs with PS.UM clear, so nothing arrives here.
.org 0x300
_KernelExceptionVector:
    break 1, 0
    j _KernelExceptionVector

.org 0x340
_UserExceptionVector:
    wsr a0, excsave1
    j _lx_user_exception

.org 0x3C0
_DoubleExceptionVector:
    break 1, 4
    j _DoubleExceptionVector

.size _lx_vectors, .-_lx_vectors

// ---------------------------------------------------------------------------
// Trap entry: level-1 exceptions and interrupts, and gosched's syscall.
// ---------------------------------------------------------------------------
.section .text.trap, "ax", @progbits
.literal_position
.literal .Ltrap_stack_top, __trap_stack_top
.literal .Lin_trap, lx_inTrap
.literal .Lswitch_pending, lx_switchPending
.literal .Lcpus, runtime.cpus
.literal .Llx_trap, lx_trap
.literal .Lschedule, runtime.schedule
.literal .Ltrap_frame, lx_trapFrame
#ifdef SIGO_SMP
.literal .Ltrap_stack_one, __trap_stack_one
.literal .Ltrap_stack_bottom, __trap_stack_bottom
.literal .Lcurrent_cpu_slot, runtime.currentCPUSlot
#endif

.balign 4
.global _lx_user_exception
.type _lx_user_exception, @function
_lx_user_exception:
    // a0 is in EXCSAVE1, a1 the interrupted stack pointer; PS.EXCM is set,
    // so interrupts and window exceptions are off.
    rsr   a0, exccause
    bnei  a0, EXCCAUSE_ALLOCA, 1f
    j     .Lalloca
1:  addmi a1, a1, -(FRAME_SIZE + 16)
    s32i  a2, a1, FRAME_A2
    s32i  a3, a1, FRAME_A3
    rsr   a2, excsave1
    s32i  a2, a1, FRAME_A0
    addmi a2, a1, FRAME_SIZE + 16
    s32i  a2, a1, FRAME_A1
    s32i  a4,  a1, FRAME_A4
    s32i  a5,  a1, FRAME_A5
    s32i  a6,  a1, FRAME_A6
    s32i  a7,  a1, FRAME_A7
    s32i  a8,  a1, FRAME_A8
    s32i  a9,  a1, FRAME_A9
    s32i  a10, a1, FRAME_A10
    s32i  a11, a1, FRAME_A11
    s32i  a12, a1, FRAME_A12
    s32i  a13, a1, FRAME_A13
    s32i  a14, a1, FRAME_A14
    s32i  a15, a1, FRAME_A15
    rsr   a2, epc1
    s32i  a2, a1, FRAME_PC
    rsr   a2, ps
    s32i  a2, a1, FRAME_PS
    rsr   a2, sar
    s32i  a2, a1, FRAME_SAR
    rsr   a2, exccause
    s32i  a2, a1, FRAME_EXCCAUSE
    rsr   a2, excvaddr
    s32i  a2, a1, FRAME_EXCVADDR
#ifdef SIGO_XTENSA_LOOPS
    rsr   a2, lbeg
    s32i  a2, a1, FRAME_LBEG
    rsr   a2, lend
    s32i  a2, a1, FRAME_LEND
    rsr   a2, lcount
    s32i  a2, a1, FRAME_LCOUNT
#endif
#ifdef SIGO_XTENSA_S32C1I
    rsr   a2, scompare1
    s32i  a2, a1, FRAME_SCOMPARE1
#endif
#ifdef SIGO_XTENSA_BOOLEANS
    rsr   a2, br
    s32i  a2, a1, FRAME_BR
#endif
#ifdef SIGO_XTENSA_MAC16
    rsr   a2, acclo
    s32i  a2, a1, FRAME_ACCLO
    rsr   a2, acchi
    s32i  a2, a1, FRAME_ACCHI
#endif
#ifdef SIGO_XTENSA_FPU
    // CPENABLE stays set from start-up, so the FPU is always accessible.
    rur   a2, fcr
    s32i  a2, a1, FRAME_FCR
    rur   a2, fsr
    s32i  a2, a1, FRAME_FSR
    ssi   f0,  a1, FRAME_F0 + 0
    ssi   f1,  a1, FRAME_F0 + 4
    ssi   f2,  a1, FRAME_F0 + 8
    ssi   f3,  a1, FRAME_F0 + 12
    ssi   f4,  a1, FRAME_F0 + 16
    ssi   f5,  a1, FRAME_F0 + 20
    ssi   f6,  a1, FRAME_F0 + 24
    ssi   f7,  a1, FRAME_F0 + 28
    ssi   f8,  a1, FRAME_F0 + 32
    ssi   f9,  a1, FRAME_F0 + 36
    ssi   f10, a1, FRAME_F0 + 40
    ssi   f11, a1, FRAME_F0 + 44
    ssi   f12, a1, FRAME_F0 + 48
    ssi   f13, a1, FRAME_F0 + 52
    ssi   f14, a1, FRAME_F0 + 56
    ssi   f15, a1, FRAME_F0 + 60
#endif

    // a2 = frame from here on; it lives in this window's a0-a3, which
    // window overflow and underflow preserve across the calls below.
    mov   a2, a1

    // Spill the interrupted context's other windows. The overflow handlers
    // address the interrupted function's caller through its stack pointer,
    // so a1 goes back to that while they run. EPC1 and EXCCAUSE are saved:
    // window exceptions overwrite EPC1.
    addmi a1, a2, FRAME_SIZE + 16
    HANDLER_PS a3, a4
    wsr   a3, ps
    rsync
    SPILL_ALL_WINDOWS

    // From here to the restore: a0 = this core's runtime.cpus slot,
    // a2 = frame, a3 = core index * 4. The handler window's a0-a3 survive
    // the callx4 calls below; a4 and up do not.
#ifdef SIGO_SMP
    rsr   a3, misc0
    slli  a3, a3, 2
#else
    movi  a3, 0
#endif
    movi  a5, 1
    l32r  a4, .Lin_trap
    add   a4, a4, a3
    s32i  a5, a4, 0
    l32r  a4, .Ltrap_frame
    add   a4, a4, a3
    s32i  a2, a4, 0

    // Run the Go code on this core's trap stack.
    l32r  a1, .Ltrap_stack_top
#ifdef SIGO_SMP
    l32r  a4, .Ltrap_stack_one
    l32r  a5, .Ltrap_stack_bottom
    sub   a4, a4, a5
    srli  a5, a3, 2
1:  beqz  a5, 2f
    sub   a1, a1, a4
    addi  a5, a5, -1
    j     1b
2:  l32r  a4, .Lcurrent_cpu_slot
    callx4 a4
    mov   a0, a6
#else
    l32r  a0, .Lcpus
#endif

    // Publish the outgoing context before anything can switch goroutines.
    l32i  a5, a0, CPU_CURRENT_GOROUTINE_OFFSET
    beqz  a5, 3f
    s32i  a2, a5, GOROUTINE_STACK_TOP_OFFSET
3:
    // callx4 passes our a6 and a7 as the callee's a2 and a3, and returns
    // its a2 in our a6.
    l32i  a6, a2, FRAME_EXCCAUSE
    mov   a7, a2
    l32r  a4, .Llx_trap
    callx4 a4

    l32r  a4, .Lswitch_pending
    add   a4, a4, a3
    l32i  a5, a4, 0
    beqz  a5, .Lrestore
    movi  a5, 0
    s32i  a5, a4, 0

    // schedule returns false when the interrupted goroutine continues.
    l32r  a4, .Lschedule
    callx4 a4
    beqz  a6, .Lrestore

    l32i  a5, a0, CPU_CURRENT_GOROUTINE_OFFSET
    l32i  a6, a0, CPU_LAST_GOROUTINE_OFFSET
    beq   a5, a6, .Lrestore
    beqz  a5, .Lbad_context
    l32i  a2, a5, GOROUTINE_STACK_TOP_OFFSET

.Lrestore:
    l32r  a4, .Lin_trap
    add   a4, a4, a3
    movi  a5, 0
    s32i  a5, a4, 0

    // Interrupts and window exceptions off for the restore.
    movi  a3, PS_UM | PS_EXCM | HANDLER_INTLEVEL
    wsr   a3, ps
    rsync

    // The resumed context's callers are all in memory: only the current
    // window, which receives its registers, is live.
    rsr   a3, windowbase
    ssl   a3
    movi  a4, 1
    sll   a4, a4
    wsr   a4, windowstart
    rsync

    bbci  a2, 0, 1f
    j     .Lrestore_coop
1:

#ifdef SIGO_XTENSA_FPU
    l32i  a3, a2, FRAME_FCR
    wur   a3, fcr
    l32i  a3, a2, FRAME_FSR
    wur   a3, fsr
    lsi   f0,  a2, FRAME_F0 + 0
    lsi   f1,  a2, FRAME_F0 + 4
    lsi   f2,  a2, FRAME_F0 + 8
    lsi   f3,  a2, FRAME_F0 + 12
    lsi   f4,  a2, FRAME_F0 + 16
    lsi   f5,  a2, FRAME_F0 + 20
    lsi   f6,  a2, FRAME_F0 + 24
    lsi   f7,  a2, FRAME_F0 + 28
    lsi   f8,  a2, FRAME_F0 + 32
    lsi   f9,  a2, FRAME_F0 + 36
    lsi   f10, a2, FRAME_F0 + 40
    lsi   f11, a2, FRAME_F0 + 44
    lsi   f12, a2, FRAME_F0 + 48
    lsi   f13, a2, FRAME_F0 + 52
    lsi   f14, a2, FRAME_F0 + 56
    lsi   f15, a2, FRAME_F0 + 60
#endif
#ifdef SIGO_XTENSA_MAC16
    l32i  a3, a2, FRAME_ACCLO
    wsr   a3, acclo
    l32i  a3, a2, FRAME_ACCHI
    wsr   a3, acchi
#endif
#ifdef SIGO_XTENSA_BOOLEANS
    l32i  a3, a2, FRAME_BR
    wsr   a3, br
#endif
#ifdef SIGO_XTENSA_S32C1I
    l32i  a3, a2, FRAME_SCOMPARE1
    wsr   a3, scompare1
#endif
#ifdef SIGO_XTENSA_LOOPS
    l32i  a3, a2, FRAME_LBEG
    wsr   a3, lbeg
    l32i  a3, a2, FRAME_LEND
    wsr   a3, lend
    l32i  a3, a2, FRAME_LCOUNT
    wsr   a3, lcount
#endif
    l32i  a3, a2, FRAME_SAR
    wsr   a3, sar
    l32i  a3, a2, FRAME_PC
    wsr   a3, epc1
    // The saved PS has EXCM set; rfe clears it.
    l32i  a3, a2, FRAME_PS
    wsr   a3, ps
    rsync

    l32i  a0,  a2, FRAME_A0
    l32i  a1,  a2, FRAME_A1
    l32i  a3,  a2, FRAME_A3
    l32i  a4,  a2, FRAME_A4
    l32i  a5,  a2, FRAME_A5
    l32i  a6,  a2, FRAME_A6
    l32i  a7,  a2, FRAME_A7
    l32i  a8,  a2, FRAME_A8
    l32i  a9,  a2, FRAME_A9
    l32i  a10, a2, FRAME_A10
    l32i  a11, a2, FRAME_A11
    l32i  a12, a2, FRAME_A12
    l32i  a13, a2, FRAME_A13
    l32i  a14, a2, FRAME_A14
    l32i  a15, a2, FRAME_A15
    l32i  a2,  a2, FRAME_A2
    isync
    rfe

// Resume a cooperatively-saved goroutine (stackTop bit 0 == 1) directly from
// the trap path: restore its cooperative frame SP/a0, return true in a2, and
// retw into its caller (underflowing the caller window from its stack).
.Lrestore_coop:
    movi  a3, ~3
    and   a1, a2, a3
    l32i  a0, a1, 0
    movi  a2, 1
    movi  a3, PS_UM
    movi  a4, 1
    slli  a4, a4, PS_WOE_BIT
    or    a3, a3, a4
    wsr   a3, ps
    rsync
    retw

// MOVSP found its caller's window spilled: the caller's a0-a3 sit in the
// base save area below the old stack pointer, where MOVSP cannot move them.
// Reload the caller's window through its underflow handler, whose RFWU
// marks it live, returns to this window (PS.OWB) and retries the MOVSP.
// The caller's registers that the handler reloads are free to use until
// then; nothing else is touched. a0's top two bits give the call size.
.Lalloca:
    rsr   a0, excsave1
    bbci  a0, 31, .Lalloca4
    bbci  a0, 30, .Lalloca8
    rotw  -3
    movi  a2, 3
    call0 .Lalloca_owb
    j     _WindowUnderflow12
.Lalloca8:
    rotw  -2
    movi  a2, 2
    call0 .Lalloca_owb
    j     _WindowUnderflow8
.Lalloca4:
    rotw  -1
    movi  a2, 1
    call0 .Lalloca_owb
    j     _WindowUnderflow4

// PS.OWB = WINDOWBASE + a2 (the faulting window). Uses a0-a3 of the
// caller's window; call0 puts its return address in a0.
.balign 4
.Lalloca_owb:
    rsr   a1, windowbase
    add   a1, a1, a2
    extui a1, a1, 0, 4
    slli  a1, a1, 8
    rsr   a3, ps
    movi  a2, ~0xF00
    and   a3, a3, a2
    or    a3, a3, a1
    wsr   a3, ps
    rsync
    ret

// The scheduler chose no goroutine but asked for a switch.
.Lbad_context:
    break 1, 15
    j .Lbad_context
.size _lx_user_exception, .-_lx_user_exception

// ---------------------------------------------------------------------------
// runtime.currentStack returns the lowest address of the calling goroutine's
// live stack, with every register window of its callers spilled to it, so a
// conservative scan from there sees pointers held only in registers.
// ---------------------------------------------------------------------------
.section .text.runtime.currentStack, "ax", @progbits
.balign 4
.global runtime.currentStack
.type runtime.currentStack, @function
runtime.currentStack:
    entry a1, 32
    rsil  a8, HANDLER_INTLEVEL
    SPILL_ALL_WINDOWS
    wsr   a8, ps
    rsync
    // The caller's a0-a3 were spilled to the 16 bytes below this frame.
    addi  a2, a1, -16
    retw
.size runtime.currentStack, .-runtime.currentStack

// ---------------------------------------------------------------------------
// lx_spill_windows spills every live register window of the caller's
// context to its stack. Context-switching code (coro.S) uses it.
// ---------------------------------------------------------------------------
.section .text.lx_spill_windows, "ax", @progbits
.balign 4
.global lx_spill_windows
.type lx_spill_windows, @function
lx_spill_windows:
    entry a1, 32
    rsil  a8, HANDLER_INTLEVEL
    SPILL_ALL_WINDOWS
    wsr   a8, ps
    rsync
    retw
.size lx_spill_windows, .-lx_spill_windows

// ---------------------------------------------------------------------------
// Voluntary cooperative goroutine switching for Xtensa (windowed ABI).
//
// Spills live register windows of outgoing onto its stack, saves a0 at 0(a1),
// and tags outgoing.stackTop bit 0 = 1. All f0-f15 are caller-saved in the
// Xtensa windowed ABI, so no FP state needs saving across a function call.
// ---------------------------------------------------------------------------
.section .text.runtime.archCoopSwitch, "ax", @progbits
.literal_position
.literal .Lcoop_spill, lx_spill_windows
.literal .Lcoop_switch_pending, lx_switchPending
#ifdef SIGO_SMP
.literal .Lcoop_spin_unlock, runtime.archSpinUnlock
#endif

.balign 4
.global runtime.archCoopSwitchReady
.type runtime.archCoopSwitchReady, @function
runtime.archCoopSwitchReady:
    entry a1, 32
    movi  a2, 1
    retw
.size runtime.archCoopSwitchReady, .-runtime.archCoopSwitchReady

// bool runtime.archCoopSwitch(outgoing=a2, next=a3, savedState=a4, activeCorePtr=a5)
// PRECONDITION: thread mode (lx_inTrap == 0), interrupts masked (INTLEVEL >= 3),
//               schedulerSpinLock held on SMP, next.stackTop & 1 != 0.
.balign 4
.global runtime.archCoopSwitch
.type runtime.archCoopSwitch, @function
runtime.archCoopSwitch:
    entry a1, 48
    l32r  a8, .Lcoop_spill
    callx8 a8

    s32i  a0, a1, 0
    addi  a8, a1, 1
    s32i  a8, a2, GOROUTINE_STACK_TOP_OFFSET

    // Switch to next's stack before releasing outgoing on SMP. Keep a6 = next
    // frame SP and step a1 down 16 bytes during archSpinUnlock so its frame
    // cannot overwrite next's caller base save area at [next_sp - 16, next_sp).
    l32i  a9, a3, GOROUTINE_STACK_TOP_OFFSET
    movi  a8, ~3
    and   a6, a9, a8

#ifdef SIGO_SMP
    addi  a1, a6, -16
    rsr   a9, windowbase
    ssl   a9
    movi  a10, 1
    sll   a10, a10
    wsr   a10, windowstart
    rsync

    memw
    movi  a8, -1
    s8i   a8, a5, 0            // outgoing.activeCore = -1
    movi  a10, 0               // lockIDSched = 0
    l32r  a8, .Lcoop_spin_unlock
    callx8 a8
#endif

    mov   a1, a6
    l32i  a0, a1, 0
    rsr   a9, windowbase
    ssl   a9
    movi  a10, 1
    sll   a10, a10
    wsr   a10, windowstart
    rsync

    // Restore caller's PS.INTLEVEL from savedState (a4).
    rsr   a8, ps
    movi  a9, ~0xF
    and   a8, a8, a9
    extui a9, a4, 0, 4
    or    a8, a8, a9
    wsr   a8, ps
    rsync

    movi  a2, 1
    retw
.size runtime.archCoopSwitch, .-runtime.archCoopSwitch

// bool runtime.archCoopSwitchToPendSV(outgoing=a2, slot=a3, idleScratchSP=a4, activeCorePtr=a5)
// Saves outgoing cooperatively, switches SP to this core's private idle
// scratch area, clears slot.currentGoroutine so _lx_user_exception skips
// re-saving outgoing, releases schedulerSpinLock, and triggers syscall.
.balign 4
.global runtime.archCoopSwitchToPendSV
.type runtime.archCoopSwitchToPendSV, @function
runtime.archCoopSwitchToPendSV:
    entry a1, 48
    l32r  a8, .Lcoop_spill
    callx8 a8

    s32i  a0, a1, 0
    addi  a8, a1, 1
    s32i  a8, a2, GOROUTINE_STACK_TOP_OFFSET

    mov   a1, a4
    rsr   a9, windowbase
    ssl   a9
    movi  a10, 1
    sll   a10, a10
    wsr   a10, windowstart
    rsync

    movi  a8, 0
    s32i  a8, a3, CPU_CURRENT_GOROUTINE_OFFSET
    s32i  a8, a3, CPU_LAST_GOROUTINE_OFFSET
#ifdef SIGO_SMP
    memw
#endif
    movi  a8, -1
    s8i   a8, a5, 0            // outgoing.activeCore = -1
#ifdef SIGO_SMP
    movi  a10, 0
    l32r  a8, .Lcoop_spin_unlock
    callx8 a8
    rsr   a9, windowbase
    ssl   a9
    movi  a10, 1
    sll   a10, a10
    wsr   a10, windowstart
    rsync
    rsr   a8, misc0
    slli  a8, a8, 2
    l32r  a9, .Lcoop_switch_pending
    add   a9, a9, a8
#else
    l32r  a9, .Lcoop_switch_pending
#endif
    movi  a8, 1
    s32i  a8, a9, 0
    rsil  a8, 0
.Llx_coop_syscall:
    syscall
    j     .Llx_coop_syscall
.size runtime.archCoopSwitchToPendSV, .-runtime.archCoopSwitchToPendSV
