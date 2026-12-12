package rng

import (
	regs "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/rng"

	corerng "pkg.si-go.dev/chip/core/hal/rng"
)

var _ corerng.RNG = Rng{}

var (
	RNG Rng
)

// Rng is the STM32H7x7 RNG peripheral. It implements core/hal/rng.RNG.
type Rng struct{}

// Init enables the RNG.
func (r Rng) Init() {
	// Disable the RNG.
	regs.Rng.Cr.Store(0)

	// Configure the RNG.
	regs.Rng.Cr.SetCed(false)

	// Enable the RNG.
	regs.Rng.Cr.SetRngen(true)
}

// Uint32 returns one 32-bit word from the generator, recovering from seed and
// clock errors as described in the reference manual.
func (r Rng) Uint32() uint32 {
	for !regs.Rng.Sr.GetDrdy() {
		if regs.Rng.Sr.GetSeis() {
			// Seed error: clear, disable, re-enable per RM recovery.
			// SEIS and CEIS clear on writing 0 and ignore writing 1, so
			// store 1 to the other flag rather than read-modify-write SR,
			// which could clear a flag that set after the read.
			regs.Rng.Sr.Store(regs.RegisterSrFieldCeisMask)
			regs.Rng.Cr.SetRngen(false)
			regs.Rng.Cr.SetRngen(true)
		}
		if regs.Rng.Sr.GetCeis() {
			regs.Rng.Sr.Store(regs.RegisterSrFieldSeisMask)
		}
	}
	return regs.Rng.Dr.GetRndata()
}

// Uint64 returns two concatenated 32-bit words.
func (r Rng) Uint64() uint64 {
	return uint64(r.Uint32())<<32 | uint64(r.Uint32())
}

// Read fills p with random bytes.
func (r Rng) Read(p []byte) (int, error) {
	for i := 0; i < len(p); i += 4 {
		v := r.Uint32()
		for j := 0; j < 4 && i+j < len(p); j++ {
			p[i+j] = byte(v >> (8 * j))
		}
	}
	return len(p), nil
}
