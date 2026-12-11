package aes

func shiftLeft(in [16]byte) (out [16]byte) {
	var carry byte
	for i := 15; i >= 0; i-- {
		out[i] = in[i]<<1 | carry
		carry = in[i] >> 7
	}
	return out
}

// CMAC computes the AES-128-CMAC tag of msg (RFC 4493).
func CMAC[B Block](b B, key [16]byte, msg []byte) ([16]byte, error) {
	var zero [16]byte
	l, err := b.EncryptBlock(key, zero)
	if err != nil {
		return zero, err
	}
	k1 := shiftLeft(l)
	if l[0]&0x80 != 0 {
		k1[15] ^= 0x87
	}
	k2 := shiftLeft(k1)
	if k1[0]&0x80 != 0 {
		k2[15] ^= 0x87
	}

	n := (len(msg) + 15) / 16
	complete := n > 0 && len(msg)%16 == 0
	if n == 0 {
		n = 1
	}
	var x, block [16]byte
	for i := 0; i < n-1; i++ {
		for j := range block {
			block[j] = x[j] ^ msg[16*i+j]
		}
		if x, err = b.EncryptBlock(key, block); err != nil {
			return zero, err
		}
	}
	var last [16]byte
	rem := copy(last[:], msg[16*(n-1):])
	sub := &k1
	if !complete {
		last[rem] = 0x80
		sub = &k2
	}
	for j := range block {
		block[j] = x[j] ^ last[j] ^ sub[j]
	}
	return b.EncryptBlock(key, block)
}
