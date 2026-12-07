// Package rng defines the hardware random number generator contract shared by
// platform implementations.
package rng

import "io"

// RNG is a hardware random number generator. Implementations initialize the
// peripheral on first use or in their platform Configure.
type RNG interface {
	// Read fills p with random bytes. It always returns len(p), nil unless
	// the generator reports an unrecoverable fault.
	io.Reader

	// Uint32 returns 32 random bits.
	Uint32() uint32

	// Uint64 returns 64 random bits.
	Uint64() uint64
}
