//go:build smp && atomics

package rv32

import (
	"asm"
	"asm/register"
)

type paddedSpinWord struct {
	locked uint32
	_pad   [15]uint32
}

var sramSpinLocks [16]paddedSpinWord

// defaultRV32SpinLock implements cross-hart mutual exclusion on RV32A targets
// using amoswap.w.aq over 64-byte-padded SRAM words with read-polling backoff.
//
//sigo:export defaultRV32SpinLock runtime.archSpinLock
//sigo:linkage defaultRV32SpinLock weak
func defaultRV32SpinLock(id uint32) {
	ptr := &sramSpinLocks[id&15].locked
	var one uint32 = 1
	var old uint32
	for {
		asm.Inline(`amoswap.w.aq {{old}}, {{one}}, ({{ptr}})`,
			asm.Out(&old),
			asm.In(one),
			asm.In(ptr),
			asm.Clobber(register.Memory),
		)
		if old == 0 {
			return
		}
		for {
			asm.Inline(`lw {{old}}, 0({{ptr}})`,
				asm.Out(&old),
				asm.In(ptr),
				asm.Clobber(register.Memory),
			)
			if old == 0 {
				break
			}
		}
	}
}

//sigo:export defaultRV32SpinUnlock runtime.archSpinUnlock
//sigo:linkage defaultRV32SpinUnlock weak
func defaultRV32SpinUnlock(id uint32) {
	ptr := &sramSpinLocks[id&15].locked
	asm.Inline(`amoswap.w.rl zero, zero, ({{ptr}})`,
		asm.In(ptr),
		asm.Clobber(register.Memory),
	)
	archSendEvent()
}
