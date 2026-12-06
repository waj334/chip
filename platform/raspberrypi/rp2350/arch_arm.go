//go:build arm && !riscv && rp2350

package rp2350

import (
	"asm"
	"asm/register"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/reg/icb"
)

// Interrupt is a platform interrupt line (NVIC IRQ on Cortex-M33, Hazard3
// Xh3irq external IRQ on RISC-V).
type Interrupt = cortexm.Interrupt

func DisableInterrupts() uint32       { return cortexm.DisableInterrupts() }
func EnableInterrupts(state uint32)   { cortexm.EnableInterrupts(state) }
func DSB()                            { cortexm.DSB() }
func DMB()                            { cortexm.DMB() }
func SystemReset()                    { cortexm.SystemReset() }
func WaitForEvent()                   { cortexm.DSB(); cortexm.WFE() }
func SendEvent()                      { cortexm.DSB(); cortexm.SEV() }

// actlrEXTEXCLALL is the Cortex-M33 ACTLR.EXTEXCLALL bit ("External
// Exclusives Allowed with no MPU", RP2350 datasheet, M33 ACTLR register).
const actlrEXTEXCLALL = 1 << 29

// enableExternalExclusives makes this core signal LDREX/STREX to the bus as
// exclusive accesses so the RP2350 Global Exclusive Monitor arbitrates them
// between the cores.
func enableExternalExclusives() {
	icb.Icb.Actlr.StoreBits(actlrEXTEXCLALL)
	cortexm.DSB()
	cortexm.ISB()
}

func archPreClockInit() {
	enableExternalExclusives()
}

func archPostClockInit() {
	cortexm.SysTickFrequency = SysFrequencyHz
}

// Bootrom lookup (RP2350 datasheet section 5.4): a 16-bit pointer to
// rom_table_lookup(code, mask) lives at 0x16 on ARM, returning a function pointer.
const (
	armBootromTableLookupOffset uintptr = 0x16
	romFlagFuncArmSec           uint32  = 0x0004
)

// ResetUSBBoot reboots into the RP2350 bootrom's USB bootloader (UF2 drive and
// PICOBOOT) via the bootrom reboot(BOOTSEL) function.
func ResetUSBBoot(activityPinMask, disableInterfaceMask uint32) int32 {
	_ = activityPinMask
	state := cortexm.DisableInterrupts()

	lookup := uintptr(*(*uint16)(unsafe.Pointer(armBootromTableLookupOffset)))
	code := romFuncReboot
	mask := romFlagFuncArmSec
	var reboot uintptr
	asm.Inline(`
		mov r0, {{code}}
		mov r1, {{mask}}
		blx {{lookup}}
		mov {{reboot}}, r0
	`,
		asm.In(code),
		asm.In(mask),
		asm.In(lookup),
		asm.Out(&reboot),
		asm.Clobber(register.R0),
		asm.Clobber(register.R1),
		asm.Clobber(register.R2),
		asm.Clobber(register.R3),
		asm.Clobber(register.R12),
		asm.Clobber(register.LR),
		asm.Clobber(register.CC),
		asm.Clobber(register.Memory),
	)
	if reboot == 0 {
		cortexm.EnableInterrupts(state)
		return ErrRebootLookup
	}

	flags := rebootTypeBootsel
	p0 := disableInterfaceMask
	fn := reboot
	var rc int32
	asm.Inline(`
		mov r0, {{flags}}
		mov r1, #10
		mov r2, {{p0}}
		mov r3, #0
		blx {{fn}}
		mov {{rc}}, r0
	`,
		asm.In(flags),
		asm.In(p0),
		asm.In(fn),
		asm.Out(&rc),
		asm.Clobber(register.R0),
		asm.Clobber(register.R1),
		asm.Clobber(register.R2),
		asm.Clobber(register.R3),
		asm.Clobber(register.R12),
		asm.Clobber(register.LR),
		asm.Clobber(register.CC),
		asm.Clobber(register.Memory),
	)
	if rc == 0 {
		start := Micros()
		for Micros()-start < 100_000 {
		}
		rc = ErrRebootTimeout
	}
	cortexm.EnableInterrupts(state)
	return rc
}
