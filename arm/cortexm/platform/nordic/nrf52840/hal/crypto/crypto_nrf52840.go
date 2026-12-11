//go:build nrf52840

// Package crypto drives the nRF52840 hardware AES-128 cryptographic engines
// (ECB, CCM, and AAR) and provides zero-allocation AES-128-ECB, AES-128-CMAC,
// AES-128-CCM*, and BLE Resolvable Private Address (RPA) primitives used by
// BLE 5.4, Bluetooth Mesh, IEEE 802.15.4, Thread, and Zigbee.
package crypto

import (
	"sync"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/aar"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/ccm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/ecb"
	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/core/hal/aes"
)

// ErrAuthFailed reports a CCM tag mismatch. It is aes.ErrAuthFailed.
const ErrAuthFailed = aes.ErrAuthFailed

type ecbDMA struct {
	key        [16]byte
	cleartext  [16]byte
	ciphertext [16]byte
}

type ccmConfig struct {
	key       [16]byte
	pktCtr    [5]byte
	_pad      [2]byte
	direction byte // bit 0
	iv        [8]byte
}

var (
	ecbMutex sync.Mutex
	ecbState ecbDMA

	// CCM and AAR share peripheral ID 15 (0x4000F000).
	ccmAarMutex sync.Mutex
	ccmState    ccmConfig
	ccmInBuf    [260]byte
	ccmOutBuf   [264]byte
	ccmScratch  [310]byte

	aarIRKTable [16][16]byte
	aarAddrBuf  [12]byte // [0..2]=dummy header, [3..8]=6-byte BD_ADDR
	aarScratch  [4]byte
)

// EncryptBlock encrypts a single 16-byte AES-128 block in hardware using NRF_ECB.
func EncryptBlock(key, plain [16]byte) ([16]byte, error) {
	var out [16]byte
	err := EncryptECB(key[:], out[:], plain[:])
	return out, err
}

// EncryptECB encrypts a 16-byte block from src into dst using NRF_ECB (~7 us).
func EncryptECB(key, dst, src []byte) error {
	if len(key) != 16 || len(src) < 16 || len(dst) < 16 {
		return corehal.ErrInvalidParameter
	}

	ecbMutex.Lock()
	defer ecbMutex.Unlock()

	copy(ecbState.key[:], key)
	copy(ecbState.cleartext[:], src[:16])

	hw := ecb.Ecb
	hw.Eventsendecb.Store(0)
	hw.Eventserrorecb.Store(0)
	hw.Ecbdataptr.Store(uint32(uintptr(unsafe.Pointer(&ecbState))))
	cortexm.DSB()
	hw.Tasksstartecb.Store(1)

	start := nrf52840.Micros()
	for hw.Eventsendecb.Load() == 0 {
		if hw.Eventserrorecb.Load() != 0 {
			hw.Eventserrorecb.Store(0)
			return corehal.ErrInvalidState
		}
		if nrf52840.Micros()-start > 10_000 {
			hw.Tasksstopecb.Store(1)
			return corehal.ErrTimeout
		}
	}
	hw.Eventsendecb.Store(0)
	copy(dst[:16], ecbState.ciphertext[:])
	return nil
}

// ECB is the NRF_ECB engine as an aes.Block, for protocol code that takes
// its AES implementation as a type parameter. It is zero-size and safe for
// concurrent use; calls serialize on the peripheral. Do not use it from an
// interrupt handler.
type ECB struct{}

// EncryptBlock implements aes.Block.
func (ECB) EncryptBlock(key, plain [16]byte) ([16]byte, error) {
	return EncryptBlock(key, plain)
}

// AESCMAC computes the RFC 4493 16-byte AES-128-CMAC authentication tag over msg
// using hardware NRF_ECB acceleration (zero heap allocations).
func AESCMAC(key [16]byte, msg []byte) ([16]byte, error) {
	return aes.CMAC(ECB{}, key, msg)
}

// CCMEncrypt performs hardware-ECB-accelerated AES-128-CCM* authenticated
// encryption into dst (which must have capacity >= len(plain)+tagSize; dst may
// alias plain), returning the slice containing ciphertext || MIC.
func CCMEncrypt(key [16]byte, nonce, aad, plain []byte, tagSize int, dst []byte) ([]byte, error) {
	return aes.CCMSeal(ECB{}, key, nonce, aad, plain, tagSize, dst)
}

// CCMDecrypt performs hardware-ECB-accelerated AES-128-CCM* authenticated
// decryption of cipherAndTag into dst (which must have len >= len(cipherAndTag)-tagSize;
// dst may alias cipherAndTag), verifying the MIC in constant time.
func CCMDecrypt(key [16]byte, nonce, aad, cipherAndTag []byte, tagSize int, dst []byte) ([]byte, error) {
	return aes.CCMOpen(ECB{}, key, nonce, aad, cipherAndTag, tagSize, dst)
}

// EncryptBLEPacketHardware encrypts a BLE Data PDU ([header, len, payload...])
// using the dedicated NRF_CCM hardware engine, returning [header, len+4, ciphertext || 4B MIC].
func EncryptBLEPacketHardware(key [16]byte, pktCounter uint64, direction uint8, iv [8]byte, header byte, payload, dst []byte) ([]byte, error) {
	if len(payload) > 251 || len(dst) < 2+len(payload)+4 {
		return nil, corehal.ErrInvalidParameter
	}
	if len(payload) == 0 {
		dst[0] = header
		dst[1] = 0
		return dst[:2], nil
	}

	ccmAarMutex.Lock()
	defer ccmAarMutex.Unlock()

	aar.Aar.Enable.Store(0)
	hw := ccm.Ccm
	hw.Enable.Store(0)

	ccmState.key = key
	for i := 0; i < 5; i++ {
		ccmState.pktCtr[i] = byte(pktCounter >> uint(i*8))
	}
	ccmState.pktCtr[4] &= 0x7F // 39-bit BLE packet counter
	ccmState.direction = direction & 1
	ccmState.iv = iv

	// NRF_CCM packet RAM format: [header, length, S1_pad, payload...]
	ccmInBuf[0] = header
	ccmInBuf[1] = byte(len(payload))
	ccmInBuf[2] = 0
	copy(ccmInBuf[3:], payload)

	hw.Mode.Store((0 << 0) | (1 << 24)) // Encryption + 8-bit extended length
	hw.Maxpacketsize.Store(251)
	hw.Cnfptr.Store(uint32(uintptr(unsafe.Pointer(&ccmState))))
	hw.Inptr.Store(uint32(uintptr(unsafe.Pointer(&ccmInBuf[0]))))
	hw.Outptr.Store(uint32(uintptr(unsafe.Pointer(&ccmOutBuf[0]))))
	hw.Scratchptr.Store(uint32(uintptr(unsafe.Pointer(&ccmScratch[0]))))
	hw.Shorts.Store(1 << 0) // ENDKSGEN_CRYPT
	hw.Eventsendksgen.Store(0)
	hw.Eventsendcrypt.Store(0)
	hw.Eventserror.Store(0)
	hw.Enable.Store(2)
	cortexm.DSB()
	hw.Tasksksgen.Store(1)

	start := nrf52840.Micros()
	for hw.Eventsendcrypt.Load() == 0 {
		if hw.Eventserror.Load() != 0 {
			hw.Enable.Store(0)
			return nil, corehal.ErrInvalidState
		}
		if nrf52840.Micros()-start > 10_000 {
			hw.Tasksstop.Store(1)
			hw.Enable.Store(0)
			return nil, corehal.ErrTimeout
		}
	}
	hw.Eventsendcrypt.Store(0)
	hw.Enable.Store(0)

	outLen := int(ccmOutBuf[1])
	dst[0] = ccmOutBuf[0]
	dst[1] = ccmOutBuf[1]
	copy(dst[2:2+outLen], ccmOutBuf[3:3+outLen])
	return dst[:2+outLen], nil
}

// BLEAH computes Bluetooth Core Spec Vol 3 Part H §2.2.2 random address hash
// function ah(k, r) using hardware AES-128-ECB. Both irk (16 bytes) and prand
// (3 bytes) are in standard Bluetooth little-endian wire order.
func BLEAH(irk [16]byte, prand [3]byte) ([3]byte, error) {
	var keyBE, plainBE [16]byte
	for i := 0; i < 16; i++ {
		keyBE[i] = irk[15-i]
	}
	// r' = padding (13 zero bytes) || r (MSB first)
	plainBE[13] = prand[2]
	plainBE[14] = prand[1]
	plainBE[15] = prand[0]

	enc, err := EncryptBlock(keyBE, plainBE)
	if err != nil {
		return [3]byte{}, err
	}
	// Least-significant 24 bits of e(k, r') in little-endian order.
	return [3]byte{enc[15], enc[14], enc[13]}, nil
}

// ResolveRPA resolves a 6-byte little-endian BLE Resolvable Private Address
// against up to 16 Identity Resolving Keys using the hardware NRF_AAR engine.
// Each IRK in irks is in standard Bluetooth little-endian order.
func ResolveRPA(rpa [6]byte, irks [][16]byte) (index int, resolved bool) {
	// RPA upper two bits (bits 47:46) must be 01b.
	if (rpa[5]&0xC0) != 0x40 || len(irks) == 0 {
		return -1, false
	}
	n := len(irks)
	if n > 16 {
		n = 16
	}

	ccmAarMutex.Lock()
	defer ccmAarMutex.Unlock()

	ccm.Ccm.Enable.Store(0)
	hw := aar.Aar
	hw.Enable.Store(0)

	for i := 0; i < n; i++ {
		// Convert standard Bluetooth little-endian IRK to the big-endian AES-128
		// key order expected by the nRF52840 AAR/ECB hardware AES core.
		for j := 0; j < 16; j++ {
			aarIRKTable[i][j] = irks[i][15-j]
		}
	}
	// NRF_AAR reads the 6-byte address starting at ADDRPTR + 3.
	aarAddrBuf[0] = 0
	aarAddrBuf[1] = 0
	aarAddrBuf[2] = 0
	copy(aarAddrBuf[3:9], rpa[:])

	hw.Nirk.Store(uint32(n))
	hw.Irkptr.Store(uint32(uintptr(unsafe.Pointer(&aarIRKTable[0][0]))))
	hw.Addrptr.Store(uint32(uintptr(unsafe.Pointer(&aarAddrBuf[0]))))
	hw.Scratchptr.Store(uint32(uintptr(unsafe.Pointer(&aarScratch[0]))))
	hw.Eventsend.Store(0)
	hw.Eventsresolved.Store(0)
	hw.Eventsnotresolved.Store(0)
	hw.Enable.Store(3)
	cortexm.DSB()
	hw.Tasksstart.Store(1)

	start := nrf52840.Micros()
	for hw.Eventsend.Load() == 0 {
		if nrf52840.Micros()-start > 5_000 {
			hw.Tasksstop.Store(1)
			hw.Enable.Store(0)
			return -1, false
		}
	}
	ok := hw.Eventsresolved.Load() != 0
	idx := int(hw.Status.Load() & 0x0F)
	hw.Eventsend.Store(0)
	hw.Eventsresolved.Store(0)
	hw.Eventsnotresolved.Store(0)
	hw.Enable.Store(0)
	if !ok {
		return -1, false
	}
	return idx, true
}
