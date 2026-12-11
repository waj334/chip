// Package aes defines the AES-128 block contract shared by software and
// hardware implementations, the portable software implementation, and the
// CCM* and CMAC modes built on any implementation of the contract.
//
// Drivers take the implementation as a type parameter constrained by Block,
// so selecting a hardware engine (for example the nRF52840 ECB peripheral)
// costs no interface dispatch:
//
//	func Seal[B aes.Block](b B, ...) { aes.CCMSeal(b, key, nonce, aad, plain, 4, dst) }
//
// Implementations may serialize on a peripheral and must not be called from
// interrupt handlers unless their own documentation says otherwise.
package aes

import "pkg.si-go.dev/chip/core/hal"

// BlockSize is the AES block size in bytes.
const BlockSize = 16

// ErrAuthFailed reports a CCM tag that does not match. It is the same value
// as the nRF52840 HAL's crypto.ErrAuthFailed, so the two compare equal.
const ErrAuthFailed hal.Error = "crypto: CCM authentication failed"

// Block encrypts one AES-128 block. Implementations must be safe for
// concurrent use.
type Block interface {
	EncryptBlock(key, plain [16]byte) ([16]byte, error)
}

// Software is the portable AES-128 implementation. It expands the key on
// every call, keeps no state and never fails.
type Software struct{}

// EncryptBlock implements Block.
func (Software) EncryptBlock(key, plain [16]byte) ([16]byte, error) {
	return encryptBlock(&key, plain), nil
}
