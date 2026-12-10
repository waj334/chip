//go:build esp32s3

// Package rng reads the ESP32-S3 hardware random number generator. Its
// output is truly random while the RF subsystem or the SAR ADC runs (their
// noise feeds it); otherwise it mixes only internal noise sources and is
// suitable for seeding, not for keys.
package rng

import (
	"unsafe"
	"volatile"

	corerng "pkg.si-go.dev/chip/core/hal/rng"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3"
)

const rngData = 0x6003_507C

// Rng is the ESP32-S3 random number generator. It implements
// core/hal/rng.RNG.
type Rng struct{}

var (
	rngInstance Rng

	// RNG is the hardware generator.
	RNG = &rngInstance
)

var _ corerng.RNG = (*Rng)(nil)

var last uint64

// Uint32 returns 32 random bits. Consecutive reads are spaced by at least
// the generator's refill time (a few APB cycles; one 16 MHz system-timer tick is longer).
func (r *Rng) Uint32() uint32 {
	for esp32s3.Ticks() == last {
	}
	last = esp32s3.Ticks()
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
