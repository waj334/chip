//go:build esp32

// Package rng reads the ESP32 hardware random number generator at 0x3FF7_5144.
// Its output is truly random while the RF subsystem or SAR ADC runs; otherwise
// it mixes internal noise sources suitable for seeding.
package rng

import (
	"unsafe"
	"volatile"

	corerng "pkg.si-go.dev/chip/core/hal/rng"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32"
)

const rngData = 0x3FF7_5144

// Rng is the ESP32 hardware random number generator.
type Rng struct{}

var (
	rngInstance Rng

	// RNG is the hardware generator.
	RNG = &rngInstance
)

var _ corerng.RNG = (*Rng)(nil)

var last uint64

// Uint32 returns 32 random bits, spaced by at least one 2 MHz LACT tick so
// the generator's shift register refills between reads.
func (r *Rng) Uint32() uint32 {
	for esp32.Ticks()-last < 2 {
	}
	last = esp32.Ticks()
	return volatile.LoadUint32((*uint32)(unsafe.Pointer(uintptr(rngData))))
}

func (r *Rng) Uint64() uint64 {
	return uint64(r.Uint32())<<32 | uint64(r.Uint32())
}

// Read fills p with random bytes.
func (r *Rng) Read(p []byte) (int, error) {
	for i := 0; i < len(p); i += 4 {
		v := r.Uint32()
		for j := 0; j < 4 && i+j < len(p); j++ {
			p[i+j] = byte(v >> (8 * j))
		}
	}
	return len(p), nil
}
