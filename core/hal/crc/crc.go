// Package crc defines the CRC contract shared by software and hardware
// implementations, and provides the software implementation.
//
// A CRC algorithm is described by Params (the Rocksoft model). Drivers take
// the implementation as a type parameter constrained by CRC, so selecting a
// hardware CRC unit (for example the STM32H7 CRC peripheral) costs no
// interface dispatch.
package crc

// Params describes a CRC algorithm.
type Params struct {
	Width  uint8  // Register width in bits (1-32).
	Poly   uint32 // Polynomial, normal (MSB-first) form, without the top bit.
	Init   uint32 // Initial register value.
	RefIn  bool   // Reflect each input byte (process bits LSB first).
	RefOut bool   // Reflect the final register before XorOut.
	XorOut uint32 // Value XORed into the final result.
}

var (
	// CRC32IEEE is CRC-32/ISO-HDLC (Ethernet, zlib, PNG). Check: 0xCBF43926.
	CRC32IEEE = Params{Width: 32, Poly: 0x04C11DB7, Init: 0xFFFFFFFF, RefIn: true, RefOut: true, XorOut: 0xFFFFFFFF}

	// CRC32C is CRC-32/ISCSI (Castagnoli). Check: 0xE3069283.
	CRC32C = Params{Width: 32, Poly: 0x1EDC6F41, Init: 0xFFFFFFFF, RefIn: true, RefOut: true, XorOut: 0xFFFFFFFF}

	// CRC32MPEG2 is CRC-32/MPEG-2, the STM32 CRC unit's reset default.
	// Check: 0x0376E6E7.
	CRC32MPEG2 = Params{Width: 32, Poly: 0x04C11DB7, Init: 0xFFFFFFFF}

	// CRC16CryptoAuth is the CRC-16 of Microchip CryptoAuthentication
	// packets (polynomial 0x8005, reflected input, unreflected output). The
	// 16-bit result is transmitted little endian. Check: 0xBCDD.
	CRC16CryptoAuth = Params{Width: 16, Poly: 0x8005, RefIn: true}
)

// CRC computes checksums of one fixed algorithm.
type CRC interface {
	// Checksum returns the CRC of data. The result occupies the low Width
	// bits.
	Checksum(data []byte) uint32
}

// Software is the portable bitwise implementation of an algorithm.
type Software struct {
	params Params
	mask   uint32
	top    uint32
}

// NewSoftware returns a software implementation of p.
func NewSoftware(p Params) Software {
	if p.Width == 0 || p.Width > 32 {
		panic("crc: invalid width")
	}
	mask := uint32(0xFFFFFFFF) >> (32 - p.Width)
	return Software{params: p, mask: mask, top: 1 << (p.Width - 1)}
}

// Params returns the algorithm.
func (s Software) Params() Params { return s.params }

// Checksum implements CRC.
func (s Software) Checksum(data []byte) uint32 {
	p := &s.params
	reg := p.Init & s.mask
	for _, b := range data {
		if p.RefIn {
			b = reverse8(b)
		}
		for i := 7; i >= 0; i-- {
			bit := uint32(b>>uint(i)) & 1
			msb := reg & s.top
			reg = (reg << 1) & s.mask
			if (msb != 0) != (bit != 0) {
				reg ^= p.Poly & s.mask
			}
		}
	}
	if p.RefOut {
		reg = Reflect(reg, p.Width)
	}
	return (reg ^ p.XorOut) & s.mask
}

// Reflect reverses the low width bits of v.
func Reflect(v uint32, width uint8) uint32 {
	var r uint32
	for i := uint8(0); i < width; i++ {
		r = r<<1 | v&1
		v >>= 1
	}
	return r
}

func reverse8(b byte) byte {
	b = b>>4 | b<<4
	b = (b&0xCC)>>2 | (b&0x33)<<2
	b = (b&0xAA)>>1 | (b&0x55)<<1
	return b
}
