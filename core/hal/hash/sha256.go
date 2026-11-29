// Package hash defines the SHA-256 contract shared by software and hardware
// implementations, and provides the software implementation.
//
// Drivers take the implementation as a type parameter constrained by SHA256,
// so selecting a hardware accelerator (for example the STM32H7 HASH
// peripheral) costs no interface dispatch.
package hash

import "encoding/binary"

// DigestSize is the size of a SHA-256 digest in bytes.
const DigestSize = 32

// SHA256 computes one-shot SHA-256 digests. data is hashed as the
// concatenation of its parts.
type SHA256 interface {
	Sum256(data ...[]byte) ([DigestSize]byte, error)
}

// Software is the portable software SHA-256. It never fails.
type Software struct{}

// Sum256 implements SHA256.
func (Software) Sum256(data ...[]byte) ([DigestSize]byte, error) {
	return Sum256(data...), nil
}

const sha256BlockSize = 64

var sha256K = [64]uint32{
	0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
	0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
	0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
	0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
	0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
	0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
	0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
	0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
}

// Stream is a streaming software SHA-256. The zero value is not ready for
// use; call Reset (or use NewStream) first.
type Stream struct {
	h   [8]uint32
	buf [sha256BlockSize]byte
	n   int    // Bytes buffered in buf.
	len uint64 // Total bytes written.
}

// NewStream returns a software SHA-256 ready for writing.
func NewStream() *Stream {
	s := &Stream{}
	s.Reset()
	return s
}

// Reset restores the initial state.
func (s *Stream) Reset() {
	s.h = [8]uint32{0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19}
	s.n = 0
	s.len = 0
}

// Write adds p to the hash. It never fails.
func (s *Stream) Write(p []byte) (int, error) {
	written := len(p)
	s.len += uint64(len(p))
	if s.n > 0 {
		c := copy(s.buf[s.n:], p)
		s.n += c
		p = p[c:]
		if s.n == sha256BlockSize {
			s.block(s.buf[:])
			s.n = 0
		}
	}
	for len(p) >= sha256BlockSize {
		s.block(p[:sha256BlockSize])
		p = p[sha256BlockSize:]
	}
	if len(p) > 0 {
		s.n = copy(s.buf[:], p)
	}
	return written, nil
}

// Sum returns the digest of everything written so far without changing the
// hash state.
func (s *Stream) Sum() [DigestSize]byte {
	d := *s

	var pad [sha256BlockSize + 8]byte
	pad[0] = 0x80
	padLen := sha256BlockSize - int(d.len%sha256BlockSize)
	if padLen < 9 {
		padLen += sha256BlockSize
	}
	binary.BigEndian.PutUint64(pad[padLen-8:padLen], d.len*8)
	bits := d.len
	_, _ = d.Write(pad[:padLen])
	d.len = bits

	var out [DigestSize]byte
	for i, v := range d.h {
		binary.BigEndian.PutUint32(out[4*i:], v)
	}
	return out
}

func (s *Stream) block(p []byte) {
	var w [64]uint32
	for i := 0; i < 16; i++ {
		w[i] = binary.BigEndian.Uint32(p[4*i:])
	}
	for i := 16; i < 64; i++ {
		v1 := w[i-2]
		t1 := (v1>>17 | v1<<15) ^ (v1>>19 | v1<<13) ^ (v1 >> 10)
		v2 := w[i-15]
		t2 := (v2>>7 | v2<<25) ^ (v2>>18 | v2<<14) ^ (v2 >> 3)
		w[i] = t1 + w[i-7] + t2 + w[i-16]
	}

	a, b, c, d, e, f, g, h := s.h[0], s.h[1], s.h[2], s.h[3], s.h[4], s.h[5], s.h[6], s.h[7]
	for i := 0; i < 64; i++ {
		t1 := h + ((e>>6 | e<<26) ^ (e>>11 | e<<21) ^ (e>>25 | e<<7)) + ((e & f) ^ (^e & g)) + sha256K[i] + w[i]
		t2 := ((a>>2 | a<<30) ^ (a>>13 | a<<19) ^ (a>>22 | a<<10)) + ((a & b) ^ (a & c) ^ (b & c))
		h, g, f, e, d, c, b, a = g, f, e, d+t1, c, b, a, t1+t2
	}

	s.h[0] += a
	s.h[1] += b
	s.h[2] += c
	s.h[3] += d
	s.h[4] += e
	s.h[5] += f
	s.h[6] += g
	s.h[7] += h
}

// Sum256 returns the SHA-256 digest of the concatenation of data.
func Sum256(data ...[]byte) [DigestSize]byte {
	var s Stream
	s.Reset()
	for _, d := range data {
		_, _ = s.Write(d)
	}
	return s.Sum()
}
