//go:build stm32h7x7

// Package crc drives the STM32H7 CRC calculation unit.
//
// The unit supports programmable 7, 8, 16 and 32-bit polynomials, so it can
// compute CRC-32 as well as narrower CRCs such as the CryptoAuthentication
// CRC-16. An Engine implements core/hal/crc.CRC for one algorithm; engines for
// different algorithms share the unit, which is reconfigured on demand.
package crc

import (
	"math/bits"
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	corecrc "pkg.si-go.dev/chip/core/hal/crc"

	regcrc "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/crc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/rcc"
)

const (
	polySize32 = 0
	polySize16 = 1
	polySize8  = 2
	polySize7  = 3

	revInNone = 0
	revInByte = 1
	revInWord = 3
)

var katCheckBytes = [9]byte{'1', '2', '3', '4', '5', '6', '7', '8', '9'}

const katCRC32IEEE uint32 = 0xcbf43926

var (
	mutex      sync.Mutex
	enabled    bool
	current    corecrc.Params
	configured bool
)

// Engine computes one CRC algorithm on the CRC unit.
type Engine struct {
	params   corecrc.Params
	polySize uint8
	mask     uint32
}

// New returns an Engine for algorithm p. The unit supports widths of 7, 8, 16
// and 32 bits. The first call enables the unit's clock and checks it against
// the software implementation.
func New(p corecrc.Params) (Engine, error) {
	var e Engine
	switch p.Width {
	case 32:
		e.polySize = polySize32
	case 16:
		e.polySize = polySize16
	case 8:
		e.polySize = polySize8
	case 7:
		e.polySize = polySize7
	default:
		return e, corehal.ErrInvalidParameter
	}
	e.params = p
	e.mask = uint32(0xFFFFFFFF) >> (32 - p.Width)

	mutex.Lock()
	first := !enabled
	if !enabled {
		rcc.Rcc.Ahb4enr.SetCrcen(true)
		_ = rcc.Rcc.Ahb4enr.Load() // Read back so the clock is running.
		enabled = true
	}
	mutex.Unlock()

	if first {
		kat, err := New(corecrc.CRC32IEEE)
		if err != nil {
			return e, err
		}
		if kat.Checksum(katCheckBytes[:]) != katCRC32IEEE {
			return e, corehal.ErrNotReady
		}
	}
	return e, nil
}

// Params returns the engine's algorithm.
func (e Engine) Params() corecrc.Params { return e.params }

// Checksum implements core/hal/crc.CRC.
func (e Engine) Checksum(data []byte) uint32 {
	mutex.Lock()
	p := regcrc.Crc

	if !configured || current != e.params {
		// Output reflection and XorOut are applied in software, so only the
		// polynomial, size and initial value are programmed.
		p.Cr.SetRevout(false)
		p.Cr.SetPolysize(e.polySize)
		p.Pol.SetPol(e.params.Poly & e.mask)
		p.Init.SetCrcinit(e.params.Init & e.mask)
		current = e.params
		configured = true
	}

	// Load INIT into the CRC register.
	p.Cr.SetReset(true)

	dr := (*uint32)(unsafe.Pointer(&p.Dr))
	words := len(data) / 4
	// Words are loaded directly (little endian; the Cortex-M7 handles
	// unaligned loads from normal memory).
	var base unsafe.Pointer
	if words > 0 {
		base = unsafe.Pointer(&data[0])
	}
	if e.params.RefIn {
		// Word bit reversal of a little-endian word processes byte 0 first,
		// LSB first: the reflected byte stream.
		p.Cr.SetRevin(revInWord)
		for i := 0; i < words; i++ {
			volatile.StoreUint32(dr, *(*uint32)(unsafe.Add(base, 4*i)))
		}
	} else {
		// No reversal: a big-endian word processes byte 0 first, MSB first.
		p.Cr.SetRevin(revInNone)
		for i := 0; i < words; i++ {
			volatile.StoreUint32(dr, bits.ReverseBytes32(*(*uint32)(unsafe.Add(base, 4*i))))
		}
	}

	// Remaining bytes as 8-bit writes.
	if tail := data[4*words:]; len(tail) > 0 {
		if e.params.RefIn {
			p.Cr.SetRevin(revInByte)
		}
		dr8 := (*uint8)(unsafe.Pointer(&p.Dr))
		for _, b := range tail {
			volatile.StoreUint8(dr8, b)
		}
	}

	reg := volatile.LoadUint32(dr) & e.mask
	mutex.Unlock()

	if e.params.RefOut {
		reg = corecrc.Reflect(reg, e.params.Width)
	}
	return (reg ^ e.params.XorOut) & e.mask
}
