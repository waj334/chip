// Package hash defines the SHA-256 contract shared by software and hardware
// implementations, and provides the software implementation.
//
// Drivers take the implementation as a type parameter constrained by SHA256,
// so selecting a hardware accelerator (for example the STM32H7 HASH
// peripheral) costs no interface dispatch.
package hash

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

var sha256Init = [8]uint32{
	0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
	0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
}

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
	s.h = sha256Init
	s.n = 0
	s.len = 0
}

// Write adds p to the hash. It never fails.
func (s *Stream) Write(p []byte) (int, error) {
	written := len(p)
	s.len += uint64(written)
	if s.n > 0 {
		c := copy(s.buf[s.n:], p)
		s.n += c
		p = p[c:]
		if s.n == sha256BlockSize {
			s.h = compressBlockArray(s.h, s.buf)
			s.n = 0
		}
	}
	for len(p) >= sha256BlockSize {
		s.h = compressBlockSlice(s.h, p[:sha256BlockSize])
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
	return finalize(s.h, s.buf, s.n, s.len)
}

func compressWords(state [8]uint32, w [64]uint32) [8]uint32 {
	for i := 16; i < 64; i++ {
		v1 := w[i-2]
		t1 := (v1>>17 | v1<<15) ^ (v1>>19 | v1<<13) ^ (v1 >> 10)
		v2 := w[i-15]
		t2 := (v2>>7 | v2<<25) ^ (v2>>18 | v2<<14) ^ (v2 >> 3)
		w[i] = t1 + w[i-7] + t2 + w[i-16]
	}

	a, b, c, d, e, f, g, h := state[0], state[1], state[2], state[3], state[4], state[5], state[6], state[7]
	for i := 0; i < 64; i++ {
		t1 := h + ((e>>6 | e<<26) ^ (e>>11 | e<<21) ^ (e>>25 | e<<7)) + ((e & f) ^ (^e & g)) + sha256K[i] + w[i]
		t2 := ((a>>2 | a<<30) ^ (a>>13 | a<<19) ^ (a>>22 | a<<10)) + ((a & b) ^ (a & c) ^ (b & c))
		h, g, f, e, d, c, b, a = g, f, e, d+t1, c, b, a, t1+t2
	}

	state[0] += a
	state[1] += b
	state[2] += c
	state[3] += d
	state[4] += e
	state[5] += f
	state[6] += g
	state[7] += h
	return state
}

func compressBlockSlice(state [8]uint32, p []byte) [8]uint32 {
	var w [64]uint32
	for i := 0; i < 16; i++ {
		j := 4 * i
		w[i] = uint32(p[j])<<24 | uint32(p[j+1])<<16 | uint32(p[j+2])<<8 | uint32(p[j+3])
	}
	return compressWords(state, w)
}

func compressBlockArray(state [8]uint32, p [sha256BlockSize]byte) [8]uint32 {
	var w [64]uint32
	for i := 0; i < 16; i++ {
		j := 4 * i
		w[i] = uint32(p[j])<<24 | uint32(p[j+1])<<16 | uint32(p[j+2])<<8 | uint32(p[j+3])
	}
	return compressWords(state, w)
}

func finalize(h [8]uint32, buf [sha256BlockSize]byte, n int, totalLen uint64) [DigestSize]byte {
	var blk [sha256BlockSize]byte
	for i := 0; i < n; i++ {
		blk[i] = buf[i]
	}
	blk[n] = 0x80
	if n >= 56 {
		h = compressBlockArray(h, blk)
		blk = [sha256BlockSize]byte{}
	}
	bits := totalLen * 8
	blk[56] = byte(bits >> 56)
	blk[57] = byte(bits >> 48)
	blk[58] = byte(bits >> 40)
	blk[59] = byte(bits >> 32)
	blk[60] = byte(bits >> 24)
	blk[61] = byte(bits >> 16)
	blk[62] = byte(bits >> 8)
	blk[63] = byte(bits)
	h = compressBlockArray(h, blk)

	var out [DigestSize]byte
	for i, v := range h {
		out[4*i] = byte(v >> 24)
		out[4*i+1] = byte(v >> 16)
		out[4*i+2] = byte(v >> 8)
		out[4*i+3] = byte(v)
	}
	return out
}

// Sum256 returns the SHA-256 digest of the concatenation of data.
func Sum256(data ...[]byte) [DigestSize]byte {
	h := sha256Init
	var buf [sha256BlockSize]byte
	n := 0
	var totalLen uint64

	for _, d := range data {
		totalLen += uint64(len(d))
		if n > 0 {
			for n < sha256BlockSize && len(d) > 0 {
				buf[n] = d[0]
				n++
				d = d[1:]
			}
			if n == sha256BlockSize {
				h = compressBlockArray(h, buf)
				n = 0
			}
		}
		for len(d) >= sha256BlockSize {
			h = compressBlockSlice(h, d[:sha256BlockSize])
			d = d[sha256BlockSize:]
		}
		for i := 0; i < len(d); i++ {
			buf[i] = d[i]
		}
		if len(d) > 0 {
			n = len(d)
		}
	}

	return finalize(h, buf, n, totalLen)
}
