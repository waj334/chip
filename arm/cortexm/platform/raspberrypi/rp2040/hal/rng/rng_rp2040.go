//go:build rp2040

// Package rng gathers random bits from the RP2040 ring oscillator (ROSC).
//
// ROSC.RANDOMBIT samples the free-running ring oscillator; pairs of samples
// pass through a von Neumann extractor to remove bias. The RP2040 has no
// health-tested TRNG: the output suits seeding and non-cryptographic use,
// and degrades if the ROSC is stopped or retuned (it runs from reset and
// startup leaves it running).
package rng

import (
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/rosc"
	corerng "pkg.si-go.dev/chip/core/hal/rng"
)

// Rosc draws random bits from the RP2040 ring oscillator (ROSC RANDOMBIT). It
// implements core/hal/rng.RNG.
type Rosc struct {
	mutex sync.Mutex
}

// ROSC is the ring-oscillator random bit source.
var (
	rngInstance Rosc
	ROSC        = &rngInstance
)

var _ corerng.RNG = (*Rosc)(nil)

// sampleGap is the number of extra RANDOMBIT reads between two samples, so
// that the ROSC (~6 MHz) has moved on between them at 125 MHz clk_sys.
const sampleGap = 24

func sample() uint32 {
	for i := 0; i < sampleGap; i++ {
		_ = rosc.Rosc.Randombit.Load()
	}
	return rosc.Rosc.Randombit.Load() & 1
}

// bit returns one debiased bit: unequal sample pairs 01 and 10 map to 0 and
// 1; equal pairs are discarded.
func bit() uint32 {
	for {
		a, b := sample(), sample()
		if a != b {
			return a
		}
	}
}

// Init is a no-op, kept for API parity with the RP2350 TRNG.
func (r *Rosc) Init() {}

// Uint32 returns 32 random bits.
func (r *Rosc) Uint32() uint32 {
	r.mutex.Lock()
	var v uint32
	for i := 0; i < 32; i++ {
		v = v<<1 | bit()
	}
	r.mutex.Unlock()
	return v
}

// Uint64 returns 64 random bits.
func (r *Rosc) Uint64() uint64 {
	return uint64(r.Uint32())<<32 | uint64(r.Uint32())
}

// Read fills p with random bytes. It never fails.
func (r *Rosc) Read(p []byte) (int, error) {
	for i := 0; i < len(p); i += 4 {
		v := r.Uint32()
		for j := 0; j < 4 && i+j < len(p); j++ {
			p[i+j] = byte(v >> (8 * j))
		}
	}
	return len(p), nil
}
