//go:build smp && thumb2

package cortexm

import (
	"asm"
	"asm/register"
)

type paddedSpinWord struct {
	locked uint32
	_pad   [15]uint32
}

var sramSpinLocks [16]paddedSpinWord

// defaultThumb2SpinLock implements cross-core mutual exclusion on ARMv7-M and
// ARMv8-M Mainline using LDREX/STREX exclusives over cache-line-padded SRAM
// words. Platforms with dedicated hardware spinlocks (e.g. RP2350 SIO) may
// override this weak symbol.
//
//sigo:export defaultThumb2SpinLock runtime.archSpinLock
//sigo:linkage defaultThumb2SpinLock weak
func defaultThumb2SpinLock(id uint32) {
	ptr := &sramSpinLocks[id&15].locked
	var cur, status uint32
	asm.Inline(`
	1:
		ldrex {{cur}}, [{{ptr}}]
		cmp {{cur}}, #0
		beq 2f
		wfe
		b 1b
	2:
		movs {{cur}}, #1
		strex {{status}}, {{cur}}, [{{ptr}}]
		cmp {{status}}, #0
		bne 1b
		dmb 0xF
	`,
		asm.In(ptr),
		asm.Out(&cur, asm.Reserve),
		asm.Out(&status, asm.Reserve),
		asm.Clobber(register.Memory),
		asm.Clobber(register.CC),
	)
}

//sigo:export defaultThumb2SpinUnlock runtime.archSpinUnlock
//sigo:linkage defaultThumb2SpinUnlock weak
func defaultThumb2SpinUnlock(id uint32) {
	ptr := &sramSpinLocks[id&15].locked
	var zero uint32
	asm.Inline(`
		dmb 0xF
		movs {{zero}}, #0
		str {{zero}}, [{{ptr}}]
		dsb 0xF
		sev
	`,
		asm.In(ptr),
		asm.Out(&zero, asm.Reserve),
		asm.Clobber(register.Memory),
	)
}
