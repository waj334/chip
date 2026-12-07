//go:build stm32h7x7

// Package hash drives the STM32H7 HASH processor for SHA-256.
//
// The HASH processor is present on the STM32H7 parts with the cryptographic
// accelerator (for example STM32H757) and absent on others (for example
// STM32H747) even though the register map is shared. Configure detects which
// case applies with a known-answer test.
//
// HASH implements core/hal/hash.SHA256, so it can be passed to drivers in
// place of hash.Software.
package hash

import (
	"sync"
	"time"

	corehal "pkg.si-go.dev/chip/core/hal"
	corehash "pkg.si-go.dev/chip/core/hal/hash"

	reghash "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/hash"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/rcc"
)

var _ corehash.SHA256 = (*Hash)(nil)

const (
	dataTypeBytes = 2 // Byte swapping: DIN words carry bytes in stream order.

	timeout = 10 * time.Millisecond
)

// ErrUnsupported is returned by Configure on parts without a HASH processor.
const ErrUnsupported corehal.Error = "hash: HASH processor not present on this part"

// Hash is the HASH processor.
type Hash struct {
	mutex sync.Mutex
	ready bool
}

var (
	hashInstance Hash

	// HASH is the HASH processor instance.
	HASH = &hashInstance

	katInput  = [3]byte{'a', 'b', 'c'}
	katDigest = [corehash.DigestSize]byte{
		0xba, 0x78, 0x16, 0xbf, 0x8f, 0x01, 0xcf, 0xea,
		0x41, 0x41, 0x40, 0xde, 0x5d, 0xae, 0x22, 0x23,
		0xb0, 0x03, 0x61, 0xa3, 0x96, 0x17, 0x7a, 0x9c,
		0xb4, 0x10, 0xff, 0x61, 0xf2, 0x00, 0x15, 0xad,
	}
)

// Configure enables the HASH processor and verifies it with a known-answer
// test. It returns ErrUnsupported on parts without the processor; the clock is
// switched off again in that case.
func (h *Hash) Configure() error {
	h.mutex.Lock()
	rcc.Rcc.Ahb2enr.SetHashen(true)
	_ = rcc.Rcc.Ahb2enr.Load()

	// On parts without the processor the registers read as zero and ignore
	// writes, so a control register that does not keep the SHA-256 algorithm
	// bits means the block is absent.
	p := reghash.Hash
	p.Cr.SetAlgo1(true)
	p.Cr.SetAlgo0(true)
	present := p.Cr.GetAlgo1() && p.Cr.GetAlgo0()
	if !present {
		rcc.Rcc.Ahb2enr.SetHashen(false)
		h.mutex.Unlock()
		return ErrUnsupported
	}
	h.ready = true
	h.mutex.Unlock()

	got, err := h.sum256Single(katInput[:])
	if err == nil && got != katDigest {
		err = ErrUnsupported
	}
	if err != nil {
		h.mutex.Lock()
		h.ready = false
		rcc.Rcc.Ahb2enr.SetHashen(false)
		h.mutex.Unlock()
		return err
	}
	return nil
}

// Ready reports whether Configure succeeded.
func (h *Hash) Ready() bool {
	h.mutex.Lock()
	r := h.ready
	h.mutex.Unlock()
	return r
}

func (h *Hash) sum256Single(data []byte) ([corehash.DigestSize]byte, error) {
	var digest [corehash.DigestSize]byte

	h.mutex.Lock()
	if !h.ready {
		h.mutex.Unlock()
		return digest, corehal.ErrNotReady
	}

	p := reghash.Hash

	p.Cr.SetAlgo1(true)
	p.Cr.SetAlgo0(true)
	p.Cr.SetMode(false)
	p.Cr.SetDatatype(dataTypeBytes)
	p.Cr.SetInit(true)

	p.Str.SetNblw(uint8(8 * (len(data) % 4)))

	var word uint32
	n := 0
	for _, b := range data {
		word |= uint32(b) << (8 * n)
		n++
		if n == 4 {
			p.Din.Store(word)
			word, n = 0, 0
		}
	}
	if n > 0 {
		p.Din.Store(word)
	}

	p.Str.SetDcal(true)
	deadline := time.Now().Add(timeout)
	for !p.Sr.GetDcis() || p.Sr.GetBusy() {
		if time.Now().After(deadline) {
			h.mutex.Unlock()
			return digest, corehal.ErrTimeout
		}
	}

	words := [8]uint32{
		p.Hashhr0.Load(), p.Hashhr1.Load(), p.Hashhr2.Load(), p.Hashhr3.Load(),
		p.Hashhr4.Load(), p.Hashhr5.Load(), p.Hashhr6.Load(), p.Hashhr7.Load(),
	}
	h.mutex.Unlock()

	for i, w := range words {
		digest[4*i] = byte(w >> 24)
		digest[4*i+1] = byte(w >> 16)
		digest[4*i+2] = byte(w >> 8)
		digest[4*i+3] = byte(w)
	}
	return digest, nil
}

// Sum256 implements core/hal/hash.SHA256: it returns the SHA-256 digest of
// the concatenation of data.
func (h *Hash) Sum256(data ...[]byte) ([corehash.DigestSize]byte, error) {
	var digest [corehash.DigestSize]byte

	h.mutex.Lock()
	if !h.ready {
		h.mutex.Unlock()
		return digest, corehal.ErrNotReady
	}

	p := reghash.Hash

	total := 0
	for _, d := range data {
		total += len(d)
	}

	// SHA-256 (ALGO = 0b11), hash mode, byte data, then initialize.
	p.Cr.SetAlgo1(true)
	p.Cr.SetAlgo0(true)
	p.Cr.SetMode(false)
	p.Cr.SetDatatype(dataTypeBytes)
	p.Cr.SetInit(true)

	// Number of valid bits in the last word, set before the data (as ST's
	// HAL does).
	p.Str.SetNblw(uint8(8 * (total % 4)))

	// Stream the bytes as little-endian words; the byte-swapping data type
	// restores stream order. Writes stall on the bus while the FIFO is full.
	var word uint32
	n := 0
	for _, d := range data {
		for _, b := range d {
			word |= uint32(b) << (8 * n)
			n++
			if n == 4 {
				p.Din.Store(word)
				word, n = 0, 0
			}
		}
	}
	if n > 0 {
		p.Din.Store(word)
	}

	// Start the final digest calculation and wait for completion.
	p.Str.SetDcal(true)
	deadline := time.Now().Add(timeout)
	for !p.Sr.GetDcis() || p.Sr.GetBusy() {
		if time.Now().After(deadline) {
			h.mutex.Unlock()
			return digest, corehal.ErrTimeout
		}
	}

	words := [8]uint32{
		p.Hashhr0.Load(), p.Hashhr1.Load(), p.Hashhr2.Load(), p.Hashhr3.Load(),
		p.Hashhr4.Load(), p.Hashhr5.Load(), p.Hashhr6.Load(), p.Hashhr7.Load(),
	}
	h.mutex.Unlock()

	for i, w := range words {
		digest[4*i] = byte(w >> 24)
		digest[4*i+1] = byte(w >> 16)
		digest[4*i+2] = byte(w >> 8)
		digest[4*i+3] = byte(w)
	}
	return digest, nil
}

// Fallback is a SHA-256 implementation that uses the HASH processor when it
// is present and configured, and the software implementation otherwise. It
// lets the same build run on parts with and without the processor (for
// example STM32H757 and STM32H747).
type Fallback struct {
	h *Hash
}

// WithFallback returns a Fallback over h. Call h.Configure first; if it
// fails, the software implementation is used.
func WithFallback(h *Hash) Fallback { return Fallback{h: h} }

// Hardware reports whether the HASH processor is in use.
func (f Fallback) Hardware() bool { return f.h.Ready() }

// Sum256 implements core/hal/hash.SHA256.
func (f Fallback) Sum256(data ...[]byte) ([corehash.DigestSize]byte, error) {
	if f.h.Ready() {
		return f.h.Sum256(data...)
	}
	return corehash.Sum256(data...), nil
}
