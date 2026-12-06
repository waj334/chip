//go:build rv32virt

package rv32virt

import (
	"os"
	"volatile"

	"pkg.si-go.dev/chip/riscv/rv32"
)

// CLINT and PLIC addresses on QEMU virt.
const (
	clintMtimecmp = 0x0200_4000 // hart 0
	clintMtime    = 0x0200_BFF8

	plicBase      = 0x0C00_0000
	plicEnable    = plicBase + 0x2000   // hart 0 machine context
	plicThreshold = plicBase + 0x20_0000
	plicClaim     = plicBase + 0x20_0004

	// The virt machine's timebase.
	timerFrequency = 10_000_000
	ticksPerMillis = timerFrequency / 1000
)

func init() {
	// Route standard output (fmt, print/println, panic messages) through
	// semihosting so it appears on the emulator's stdout.
	os.Stdout = &rv32.Semihosting
	os.Stderr = &rv32.Semihosting

	// Report main's return or a runtime abort as the emulator's exit status.
	rv32.ExitHook = rv32.Semihosting.Exit

	rv32.Controller = plic{}
}

func mtime() uint64 {
	for {
		hi := volatile.LoadUint32((*uint32)(ptr(clintMtime + 4)))
		lo := volatile.LoadUint32((*uint32)(ptr(clintMtime)))
		if hi == volatile.LoadUint32((*uint32)(ptr(clintMtime+4))) {
			return uint64(hi)<<32 | uint64(lo)
		}
	}
}

func setMtimecmp(t uint64) {
	// Write the high word last through an impossible intermediate value so
	// the comparator never matches early.
	volatile.StoreUint32((*uint32)(ptr(clintMtimecmp+4)), 0xFFFF_FFFF)
	volatile.StoreUint32((*uint32)(ptr(clintMtimecmp)), uint32(t))
	volatile.StoreUint32((*uint32)(ptr(clintMtimecmp+4)), uint32(t>>32))
}

var nextTick uint64

//sigo:export _rv32_start_timer
func startTimer() {
	nextTick = mtime() + ticksPerMillis
	setMtimecmp(nextTick)
	volatile.StoreUint32((*uint32)(ptr(plicThreshold)), 0)
	rv32.SetMIE(rv32.MIETimer | rv32.MIEExternal)
}

//sigo:export _rv32_interrupt
func interrupt(code uint32) {
	switch code {
	case 7: // machine timer
		nextTick += ticksPerMillis
		if now := mtime(); nextTick <= now {
			// Skip ticks missed while interrupts were masked.
			nextTick = now + ticksPerMillis
		}
		setMtimecmp(nextTick)
		rv32.Tick()
	case 11: // machine external: PLIC
		for {
			source := volatile.LoadUint32((*uint32)(ptr(plicClaim)))
			if source == 0 {
				return
			}
			dispatchInterrupt(source)
			volatile.StoreUint32((*uint32)(ptr(plicClaim)), source)
		}
	}
}

//sigo:extern rv32_dispatch_interrupt
func dispatchInterrupt(line uint32)

type plic struct{}

func (plic) Enable(i rv32.Interrupt) {
	reg := (*uint32)(ptr(plicEnable + uintptr(i>>5)*4))
	volatile.StoreUint32(reg, volatile.LoadUint32(reg)|1<<(i&31))
}

func (plic) Disable(i rv32.Interrupt) {
	reg := (*uint32)(ptr(plicEnable + uintptr(i>>5)*4))
	volatile.StoreUint32(reg, volatile.LoadUint32(reg)&^(1<<(i&31)))
}

func (plic) SetPriority(i rv32.Interrupt, priority uint8) {
	volatile.StoreUint32((*uint32)(ptr(plicBase+uintptr(i)*4)), uint32(priority&7))
}
