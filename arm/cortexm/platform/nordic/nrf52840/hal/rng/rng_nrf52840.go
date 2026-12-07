//go:build nrf52840

// Package rng drives the nRF52840 thermal-noise hardware True Random Number
// Generator (RNG) with digital bias correction enabled.
package rng

import (
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/rng"
	corerng "pkg.si-go.dev/chip/core/hal/rng"
)

// Rng is the nRF52840 RNG peripheral. It implements core/hal/rng.RNG.
type Rng struct {
	mutex   sync.Mutex
	started bool
}

var (
	rngInstance Rng
	RNG         = &rngInstance
)

var _ corerng.RNG = (*Rng)(nil)

func (r *Rng) ensureStartedLocked() {
	if r.started {
		return
	}
	hw := rng.Rng
	hw.Config.Store(1) // DERCEN = 1 (digital bias correction enabled)
	hw.Shorts.Store(0)
	hw.Eventsvalrdy.Store(0)
	hw.Tasksstart.Store(1)
	r.started = true
}

func (r *Rng) nextByteLocked() byte {
	r.ensureStartedLocked()
	hw := rng.Rng
	for hw.Eventsvalrdy.Load() == 0 {
	}
	hw.Eventsvalrdy.Store(0)
	return byte(hw.Value.Load())
}

// Init enables the hardware TRNG with digital bias correction.
func (r *Rng) Init() {
	r.mutex.Lock()
	r.ensureStartedLocked()
	r.mutex.Unlock()
}

// Uint32 returns 32 hardware random bits.
func (r *Rng) Uint32() uint32 {
	r.mutex.Lock()
	b0 := uint32(r.nextByteLocked())
	b1 := uint32(r.nextByteLocked())
	b2 := uint32(r.nextByteLocked())
	b3 := uint32(r.nextByteLocked())
	r.mutex.Unlock()
	return b0 | b1<<8 | b2<<16 | b3<<24
}

// Uint64 returns 64 hardware random bits.
func (r *Rng) Uint64() uint64 {
	return uint64(r.Uint32())<<32 | uint64(r.Uint32())
}

// Read fills p with hardware random bytes.
func (r *Rng) Read(p []byte) (int, error) {
	r.mutex.Lock()
	for i := range p {
		p[i] = r.nextByteLocked()
	}
	r.mutex.Unlock()
	return len(p), nil
}
