//go:build cortexm7 || cortexm55 || cortexm85

package cortexm

import (
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm/reg/cmo"
	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
)

// EnableICache invalidates and enables the L1 instruction cache. It is a no-op
// if the instruction cache is already enabled.
func EnableICache() {
	if scb.Scb.Ccr.GetIc() {
		return
	}
	cmo.Cmo.Iciallu.Store(0)
	DSB()
	ISB()
	scb.Scb.Ccr.SetIc(true)
	DSB()
	ISB()
}

// EnableDCache invalidates every set and way of the L1 data cache and enables
// it. It is a no-op if the data cache is already enabled (for example, when a
// bootloader hands over with dirty lines in cache).
func EnableDCache() {
	if scb.Scb.Ccr.GetDc() {
		return
	}
	scb.Scb.Csselr.Store(0)
	DSB()

	ccsidr := scb.Scb.Ccsidr.Load()
	sets := (ccsidr >> 13) & 0x7FFF
	ways := (ccsidr >> 3) & 0x3FF
	for s := uint32(0); s <= sets; s++ {
		for w := uint32(0); w <= ways; w++ {
			cmo.Cmo.Dcisw.Store((w << 30) | (s << 5))
		}
	}
	DSB()

	scb.Scb.Ccr.SetDc(true)
	DSB()
	ISB()
}

type DCache struct{}

func (DCache) Clean(addr unsafe.Pointer, size uintptr) {
	const lineSize = 32
	start := uintptr(addr) &^ (lineSize - 1)
	end := (uintptr(addr) + size + lineSize - 1) &^ (lineSize - 1)

	// DSB ensures prior buffer writes complete before cache lines are
	// written back, preventing stale data from reaching memory.
	DSB()
	for p := start; p < end; p += lineSize {
		cmo.Cmo.Dccmvac.SetAddress(uint32(p))
	}
	// DSB ensures all writebacks complete before subsequent code (e.g.,
	// a DMA start) executes; ISB flushes the pipeline.
	DSB()
	ISB()
}

func (DCache) Invalidate(addr unsafe.Pointer, size uintptr) {
	const lineSize = 32
	start := uintptr(addr) &^ (lineSize - 1)
	end := (uintptr(addr) + size + lineSize - 1) &^ (lineSize - 1)
	// DSB ensures prior accesses complete before cache lines are
	// invalidated, so no in-flight load returns stale data after
	// invalidation.
	DSB()
	for p := start; p < end; p += lineSize {
		cmo.Cmo.Dcimvac.SetAddress(uint32(p))
	}
	// DSB ensures all invalidations complete before subsequent code
	// (e.g., reading the buffer after DMA wrote it) executes; ISB
	// flushes the pipeline.
	DSB()
	ISB()
}

func (DCache) CleanInvalidate(addr unsafe.Pointer, size uintptr) {
	const lineSize = 32
	start := uintptr(addr) &^ (lineSize - 1)
	end := (uintptr(addr) + size + lineSize - 1) &^ (lineSize - 1)
	// DSB ensures prior buffer writes complete before cache lines are
	// written back and invalidated.
	DSB()
	for p := start; p < end; p += lineSize {
		cmo.Cmo.Dccimvac.SetAddress(uint32(p))
	}
	// DSB ensures all clean+invalidate operations complete before
	// subsequent code executes; ISB flushes the pipeline.
	DSB()
	ISB()
}
