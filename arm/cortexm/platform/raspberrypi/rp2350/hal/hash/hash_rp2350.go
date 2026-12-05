//go:build rp2350

// Package hash drives the RP2350 SHA-256 accelerator.
package hash

import (
	"runtime"
	"sync"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/sha256"
	corehal "pkg.si-go.dev/chip/core/hal"
	corehash "pkg.si-go.dev/chip/core/hal/hash"
)

// ErrWriteNotReady reports that the accelerator flagged a write while busy.
const ErrWriteNotReady corehal.Error = "hash: SHA-256 data written while not ready"

// Hash is the SHA-256 accelerator. It hashes one message at a time; calls
// from several goroutines are serialized.
type Hash struct {
	mutex  sync.Mutex
	inited bool
	block  [blockSize]byte // message block being assembled; guarded by mutex
}

// SHA256 is the single RP2350 SHA-256 accelerator.
var (
	sha256Instance Hash
	SHA256         = &sha256Instance
)

var _ corehash.SHA256 = (*Hash)(nil)

const (
	csrStart     = sha256.RegisterCsrFieldStartMask
	csrWdataRdy  = sha256.RegisterCsrFieldWdatardyMask
	csrSumVld    = sha256.RegisterCsrFieldSumvldMask
	csrErrNotRdy = sha256.RegisterCsrFieldErrwdatanotrdyMask
	csrBswap     = sha256.RegisterCsrFieldBswapMask
	csrDma32     = 2 << sha256.RegisterCsrFieldDmasizeShift

	blockSize = 64
)

// Configure takes the accelerator out of reset. Sum256 calls it on first use.
func (h *Hash) Configure() error {
	h.mutex.Lock()
	h.initLocked()
	h.mutex.Unlock()
	return nil
}

func (h *Hash) initLocked() {
	if !h.inited {
		rp2350.ResetPeripheral(rp2350.ResetBitSHA256)
		h.inited = true
	}
}

// feedBlock writes one 64-byte block. With BSWAP set the accelerator swaps
// each little-endian word written, so bytes go in memory order.
func feedBlock(b *[blockSize]byte) {
	s := sha256.Sha256
	for i := 0; i < blockSize; i += 4 {
		w := uint32(b[i]) | uint32(b[i+1])<<8 | uint32(b[i+2])<<16 | uint32(b[i+3])<<24
		for s.Csr.Load()&csrWdataRdy == 0 {
		}
		s.Wdata.Store(w)
	}
}

// Sum256 returns the SHA-256 digest of the concatenation of data.
func (h *Hash) Sum256(data ...[]byte) ([corehash.DigestSize]byte, error) {
	var digest [corehash.DigestSize]byte
	n := 0
	var total uint64

	h.mutex.Lock()
	block := &h.block
	h.initLocked()
	s := sha256.Sha256
	s.Csr.Store(csrBswap | csrDma32 | csrStart)

	for _, part := range data {
		total += uint64(len(part))
		for len(part) > 0 {
			c := copy(block[n:], part)
			n += c
			part = part[c:]
			if n == blockSize {
				feedBlock(block)
				n = 0
			}
		}
	}

	// Padding: 0x80, zeros, then the 64-bit big-endian message length in bits.
	block[n] = 0x80
	n++
	if n > blockSize-8 {
		for n < blockSize {
			block[n] = 0
			n++
		}
		feedBlock(block)
		n = 0
	}
	for n < blockSize-8 {
		block[n] = 0
		n++
	}
	bits := total * 8
	for i := 0; i < 8; i++ {
		block[blockSize-1-i] = byte(bits >> (8 * i))
	}
	feedBlock(block)

	for s.Csr.Load()&csrSumVld == 0 {
		runtime.Gosched()
	}
	if s.Csr.Load()&csrErrNotRdy != 0 {
		h.mutex.Unlock()
		return digest, ErrWriteNotReady
	}
	// SUM0..7 are consecutive words; each is stored big-endian. (Indexing
	// instead of slicing keeps digest off the heap.)
	for i := 0; i < 8; i++ {
		w := volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(&s.Sum0), i*4)))
		digest[4*i] = byte(w >> 24)
		digest[4*i+1] = byte(w >> 16)
		digest[4*i+2] = byte(w >> 8)
		digest[4*i+3] = byte(w)
	}
	h.mutex.Unlock()
	return digest, nil
}
