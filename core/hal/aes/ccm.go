package aes

import (
	"unsafe"

	"pkg.si-go.dev/chip/core/hal"
)

// CCMSeal performs AES-128-CCM* authenticated encryption (RFC 3610, with the
// IEEE 802.15.4 extension that allows tagSize 0 for encryption only). It
// writes ciphertext || tag into dst and returns that slice.
//
// nonce must be 7..13 bytes and tagSize one of 0, 4, 6, 8, 10, 12, 14 or 16.
// dst needs len(plain)+tagSize bytes. dst may alias plain exactly; any other
// overlap is rejected. Invalid parameters return hal.ErrInvalidParameter.
func CCMSeal[B Block](b B, key [16]byte, nonce, aad, plain []byte, tagSize int, dst []byte) ([]byte, error) {
	if !validCCM(nonce, aad, len(plain), tagSize) || len(dst) < len(plain)+tagSize ||
		inexactOverlap(dst[:len(plain)], plain) {
		return nil, hal.ErrInvalidParameter
	}
	mac, err := ccmCBCMAC(b, &key, nonce, aad, plain, tagSize)
	if err != nil {
		return nil, err
	}
	if err := ccmCTR(b, &key, nonce, plain, dst); err != nil {
		return nil, err
	}
	s0, err := ccmCounterBlock(b, &key, nonce, 0)
	if err != nil {
		return nil, err
	}
	for j := 0; j < tagSize; j++ {
		dst[len(plain)+j] = mac[j] ^ s0[j]
	}
	return dst[:len(plain)+tagSize], nil
}

// CCMOpen verifies and decrypts ciphertext || tag produced by CCMSeal into
// dst, which needs len(ciphertext)-tagSize bytes and may alias ciphertext
// exactly. The tag is compared in constant time. On a mismatch dst is zeroed
// and ErrAuthFailed is returned.
func CCMOpen[B Block](b B, key [16]byte, nonce, aad, ciphertext []byte, tagSize int, dst []byte) ([]byte, error) {
	if len(ciphertext) < tagSize {
		return nil, hal.ErrInvalidParameter
	}
	msgLen := len(ciphertext) - tagSize
	if !validCCM(nonce, aad, msgLen, tagSize) || len(dst) < msgLen ||
		inexactOverlap(dst[:msgLen], ciphertext[:msgLen]) {
		return nil, hal.ErrInvalidParameter
	}
	var recvTag [16]byte
	copy(recvTag[:tagSize], ciphertext[msgLen:])
	if err := ccmCTR(b, &key, nonce, ciphertext[:msgLen], dst); err != nil {
		return nil, err
	}
	if tagSize > 0 {
		mac, err := ccmCBCMAC(b, &key, nonce, aad, dst[:msgLen], tagSize)
		if err != nil {
			return nil, err
		}
		s0, err := ccmCounterBlock(b, &key, nonce, 0)
		if err != nil {
			return nil, err
		}
		var diff byte
		for j := 0; j < tagSize; j++ {
			diff |= recvTag[j] ^ mac[j] ^ s0[j]
		}
		if diff != 0 {
			for i := 0; i < msgLen; i++ {
				dst[i] = 0
			}
			return nil, ErrAuthFailed
		}
	}
	return dst[:msgLen], nil
}

func validCCM(nonce, aad []byte, msgLen, tagSize int) bool {
	if len(nonce) < 7 || len(nonce) > 13 || len(aad) >= 0xFF00 {
		return false
	}
	// The length field has L = 15-len(nonce) bytes.
	if l := 15 - len(nonce); l < 4 && msgLen >= 1<<(8*uint(l)) {
		return false
	}
	switch tagSize {
	case 0, 4, 6, 8, 10, 12, 14, 16:
		return true
	}
	return false
}

func ccmCBCMAC[B Block](b B, key *[16]byte, nonce, aad, plain []byte, tagSize int) ([16]byte, error) {
	var block [16]byte
	l := 15 - len(nonce)
	if len(aad) > 0 {
		block[0] |= 1 << 6
	}
	if tagSize > 0 {
		block[0] |= byte((tagSize-2)/2) << 3
	}
	block[0] |= byte(l - 1)
	copy(block[1:], nonce)
	for i := 0; i < l && i < 8; i++ {
		block[15-i] = byte(uint64(len(plain)) >> (8 * uint(i)))
	}
	mac, err := b.EncryptBlock(*key, block)
	if err != nil {
		return mac, err
	}

	if len(aad) > 0 {
		block = [16]byte{byte(len(aad) >> 8), byte(len(aad))}
		pos := 2
		for off := 0; off < len(aad); {
			n := copy(block[pos:], aad[off:])
			off += n
			pos += n
			if pos == 16 || off == len(aad) {
				for j := range block {
					block[j] ^= mac[j]
				}
				if mac, err = b.EncryptBlock(*key, block); err != nil {
					return mac, err
				}
				block = [16]byte{}
				pos = 0
			}
		}
	}

	for off := 0; off < len(plain); off += 16 {
		block = [16]byte{}
		copy(block[:], plain[off:])
		for j := range block {
			block[j] ^= mac[j]
		}
		if mac, err = b.EncryptBlock(*key, block); err != nil {
			return mac, err
		}
	}
	return mac, nil
}

func ccmCounterBlock[B Block](b B, key *[16]byte, nonce []byte, counter uint32) ([16]byte, error) {
	l := 15 - len(nonce)
	var a [16]byte
	a[0] = byte(l - 1)
	copy(a[1:], nonce)
	for i := 0; i < l && i < 4; i++ {
		a[15-i] = byte(counter >> (8 * uint(i)))
	}
	return b.EncryptBlock(*key, a)
}

// ccmCTR XORs src with counter blocks 1, 2, ... into dst. It is safe when dst
// aliases src exactly.
func ccmCTR[B Block](b B, key *[16]byte, nonce, src, dst []byte) error {
	for off := 0; off < len(src); off += 16 {
		ks, err := ccmCounterBlock(b, key, nonce, uint32(off/16+1))
		if err != nil {
			return err
		}
		end := off + 16
		if end > len(src) {
			end = len(src)
		}
		for j := off; j < end; j++ {
			dst[j] = src[j] ^ ks[j-off]
		}
	}
	return nil
}

// inexactOverlap reports whether x and y share memory at different offsets.
func inexactOverlap(x, y []byte) bool {
	if len(x) == 0 || len(y) == 0 || &x[0] == &y[0] {
		return false
	}
	x0 := uintptr(unsafe.Pointer(&x[0]))
	y0 := uintptr(unsafe.Pointer(&y[0]))
	return x0 <= y0+uintptr(len(y)-1) && y0 <= x0+uintptr(len(x)-1)
}
