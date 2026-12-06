//go:build riscv && rp2350

package rp2350

import (
	"asm"
	"asm/register"
	"unsafe"

	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/psm"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/sio"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/ticks"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/watchdog"
	"pkg.si-go.dev/chip/riscv/rv32"
)

// Interrupt is a platform interrupt line (Hazard3 Xh3irq external IRQ 0..51).
type Interrupt = rv32.Interrupt

func DisableInterrupts() uint32     { return rv32.DisableInterrupts() }
func EnableInterrupts(state uint32) { rv32.EnableInterrupts(state) }

func DSB() {
	asm.Inline(`fence iorw, iorw`, asm.Clobber(register.Memory))
}

func DMB() {
	asm.Inline(`fence iorw, iorw`, asm.Clobber(register.Memory))
}

// WaitForEvent executes Hazard3's Xh3power h3.block (WFE equivalent: slt x0, x0, x0).
func WaitForEvent() {
	asm.Inline(`
		fence iorw, iorw
		slt x0, x0, x0
	`, asm.Clobber(register.Memory))
}

// SendEvent executes Hazard3's Xh3power h3.unblock (SEV equivalent: slt x0, x0, x1).
func SendEvent() {
	asm.Inline(`
		fence iorw, iorw
		slt x0, x0, x1
	`, asm.Clobber(register.Memory))
}

// SystemReset triggers an immediate chip reset through the RP2350 watchdog.
func SystemReset() {
	const (
		allBlocks       = 0x01FFFFFF
		keepOscillators = psm.RegisterWdselFieldRoscMask | psm.RegisterWdselFieldXoscMask
	)
	psm.Psm.Wdsel.Store(allBlocks &^ keepOscillators)
	w := watchdog.Watchdog
	w.Ctrl.Store(w.Ctrl.Load() | watchdog.RegisterCtrlFieldTriggerMask)
	for {
		rv32.WFI()
	}
}

// Hazard3 Xh3irq external interrupt controller CSRs:
//   0xBE0 meiea      - external interrupt enable array (16-bit window in [31:16], index in [4:0])
//   0xBE3 meipra     - external interrupt priority array (4x 4-bit prios in [31:16], index in [6:0])
//   0xBE4 meinext    - next highest-priority pending external IRQ ([31] = noirq, [10:2] = irq*4)
//   0xBE5 meicontext - preemption context stack (bit 1 = clearts)
type hazard3IRQController struct{}

const (
	numHazard3IRQs = 52
	mieMTIE        = 1 << 7
	mieMEIE        = 1 << 11

	mcauseMachineTimer    = 7
	mcauseMachineExternal = 11

	mtimeTickUs = 1000 // 1 ms scheduler tick from 1 MHz TICKS.RISCV
)

//sigo:extern rv32DispatchInterrupt rv32_dispatch_interrupt
func rv32DispatchInterrupt(line uint32)

func (hazard3IRQController) Enable(i rv32.Interrupt) {
	if i < 0 || i >= numHazard3IRQs {
		return
	}
	u := uint32(i)
	val := (uint32(1) << (16 + (u & 15))) | (u >> 4)
	asm.Inline(`csrs 0xbe0, {{val}}`, asm.In(val))
}

func (hazard3IRQController) Disable(i rv32.Interrupt) {
	if i < 0 || i >= numHazard3IRQs {
		return
	}
	u := uint32(i)
	val := (uint32(1) << (16 + (u & 15))) | (u >> 4)
	asm.Inline(`csrc 0xbe0, {{val}}`, asm.In(val))
}

func (hazard3IRQController) SetPriority(i rv32.Interrupt, priority uint8) {
	if i < 0 || i >= numHazard3IRQs {
		return
	}
	// Map 8-bit Cortex-M style priority (0 = highest, 0xFF = lowest) onto
	// Hazard3's 4-bit priority (15 = highest, 0 = lowest).
	h3Prio := uint32(15 - (priority >> 4))
	u := uint32(i)
	idx := u >> 2
	shift := 16 + (u&3)*4
	clrVal := (uint32(0xF) << shift) | idx
	setVal := (h3Prio << shift) | idx
	state := rv32.DisableInterrupts()
	asm.Inline(`csrc 0xbe3, {{clrVal}}`, asm.In(clrVal))
	asm.Inline(`csrs 0xbe3, {{setVal}}`, asm.In(setVal))
	rv32.EnableInterrupts(state)
}

func initHazard3IRQOnCurrentCore() {
	// Clear any residual preemption context and enable external interrupts in mie.
	var clearCtx uint32 = 2
	asm.Inline(`csrw 0xbe5, {{clearCtx}}`, asm.In(clearCtx))
	var meie uint32 = mieMEIE
	asm.Inline(`csrs mie, {{meie}}`, asm.In(meie))
}

func archPreClockInit() {
	rv32.Controller = hazard3IRQController{}
	initHazard3IRQOnCurrentCore()
}

func archPostClockInit() {
	// Drive the RISC-V machine timer from the 1 MHz tick generator (12 MHz / 12)
	// and pause MTIME when a debugger halts either core.
	const tickCycles = XOSCFrequencyHz / 1_000_000
	ticks.Ticks.Riscvcycles.SetRiscvcycles(tickCycles)
	ticks.Ticks.Riscvctrl.SetEnable(true)

	sio.Sio.Mtimectrl.Store(
		sio.RegisterMtimectrlFieldEnMask |
			sio.RegisterMtimectrlFieldDbgpausecore0Mask |
			sio.RegisterMtimectrlFieldDbgpausecore1Mask,
	)
}

func readMtime() uint64 {
	for {
		hi := sio.Sio.Mtimeh.Load()
		lo := sio.Sio.Mtime.Load()
		if sio.Sio.Mtimeh.Load() == hi {
			return uint64(hi)<<32 | uint64(lo)
		}
	}
}

func writeMtimecmp(target uint64) {
	// Prevent spurious compare match while updating the 64-bit core-local comparator.
	sio.Sio.Mtimecmph.Store(0xFFFFFFFF)
	sio.Sio.Mtimecmp.Store(uint32(target))
	sio.Sio.Mtimecmph.Store(uint32(target >> 32))
}

func armCoreSchedulerTick() {
	writeMtimecmp(readMtime() + mtimeTickUs)
	var mtie uint32 = mieMTIE
	asm.Inline(`csrs mie, {{mtie}}`, asm.In(mtie))
}

// startTimer arms Core 0's 1 ms SIO.MTIMECMP scheduler tick.
//
//sigo:export startTimer _rv32_start_timer
func startTimer() {
	armCoreSchedulerTick()
}

// platformInterrupt dispatches Hazard3 machine timer (7) and Xh3irq external
// interrupts (11).
//
//sigo:export platformInterrupt _rv32_interrupt
//sigo:section .iram1
func platformInterrupt(code uint32) {
	switch code {
	case mcauseMachineTimer:
		now := readMtime()
		next := uint64(sio.Sio.Mtimecmph.Load())<<32 | uint64(sio.Sio.Mtimecmp.Load())
		next += mtimeTickUs
		if next <= now {
			next = now + mtimeTickUs
		}
		writeMtimecmp(next)
		if rv32.CoreID() == 0 {
			rv32.Tick()
		} else {
			rv32.SecondaryTick()
		}
	case mcauseMachineExternal:
		for {
			var next uint32
			asm.Inline(`csrr {{next}}, 0xbe4`, asm.Out(&next))
			if int32(next) < 0 {
				break
			}
			rv32DispatchInterrupt((next >> 2) & 0x1FF)
		}
	}
}

// RP2350 RISC-V bootrom lookup (datasheet section 5.4): 16-bit pointer at
// 0x7DFA points to rom_table_lookup(code, mask).
const (
	riscvBootromTableLookupOffset uintptr = 0x7DFA
	romFlagFuncRiscv              uint32  = 0x0001
)

// ResetUSBBoot reboots into the RP2350 bootrom's USB bootloader (UF2 drive and
// PICOBOOT) from Hazard3 RISC-V mode via rom_table_lookup('R'|'B'<<8, RT_FLAG_FUNC_RISCV).
func ResetUSBBoot(activityPinMask, disableInterfaceMask uint32) int32 {
	_ = activityPinMask
	state := rv32.DisableInterrupts()

	lookup := uintptr(*(*uint16)(unsafe.Pointer(riscvBootromTableLookupOffset)))
	code := romFuncReboot
	mask := romFlagFuncRiscv
	var reboot uintptr
	asm.Inline(`
		mv a0, {{code}}
		mv a1, {{mask}}
		jalr ra, {{lookup}}, 0
		mv {{reboot}}, a0
	`,
		asm.In(code),
		asm.In(mask),
		asm.In(lookup),
		asm.Out(&reboot),
		asm.Clobber(register.A0),
		asm.Clobber(register.A1),
		asm.Clobber(register.A2),
		asm.Clobber(register.A3),
		asm.Clobber(register.A4),
		asm.Clobber(register.A5),
		asm.Clobber(register.A6),
		asm.Clobber(register.A7),
		asm.Clobber(register.T0),
		asm.Clobber(register.T1),
		asm.Clobber(register.T2),
		asm.Clobber(register.T3),
		asm.Clobber(register.T4),
		asm.Clobber(register.T5),
		asm.Clobber(register.T6),
		asm.Clobber(register.RA),
		asm.Clobber(register.Memory),
	)
	if reboot == 0 {
		rv32.EnableInterrupts(state)
		return ErrRebootLookup
	}

	flags := rebootTypeBootsel
	p0 := disableInterfaceMask
	fn := reboot
	var rc int32
	asm.Inline(`
		mv a0, {{flags}}
		li a1, 10
		mv a2, {{p0}}
		li a3, 0
		jalr ra, {{fn}}, 0
		mv {{rc}}, a0
	`,
		asm.In(flags),
		asm.In(p0),
		asm.In(fn),
		asm.Out(&rc),
		asm.Clobber(register.A0),
		asm.Clobber(register.A1),
		asm.Clobber(register.A2),
		asm.Clobber(register.A3),
		asm.Clobber(register.A4),
		asm.Clobber(register.A5),
		asm.Clobber(register.A6),
		asm.Clobber(register.A7),
		asm.Clobber(register.T0),
		asm.Clobber(register.T1),
		asm.Clobber(register.T2),
		asm.Clobber(register.T3),
		asm.Clobber(register.T4),
		asm.Clobber(register.T5),
		asm.Clobber(register.T6),
		asm.Clobber(register.RA),
		asm.Clobber(register.Memory),
	)
	if rc == 0 {
		start := Micros()
		for Micros()-start < 100_000 {
		}
		rc = ErrRebootTimeout
	}
	rv32.EnableInterrupts(state)
	return rc
}
