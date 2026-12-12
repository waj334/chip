//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package aes

import (
	"unsafe"
	"volatile"
)

var (
	Aes = (*_aes)(unsafe.Pointer(uintptr(0x42002400)))
)

type _aes struct {
	Ctrla      RegisterCtrlaType
	Ctrlb      RegisterCtrlbType
	Intenclr   RegisterIntenclrType
	Intenset   RegisterIntensetType
	Intflag    RegisterIntflagType
	Databufptr RegisterDatabufptrType
	Dbgctrl    RegisterDbgctrlType
	_          [2]byte
	Keyword    [8]RegisterKeywordType
	_          [12]byte
	Indata     RegisterIndataType
	Intvectv   [4]RegisterIntvectvType
	_          [16]byte
	Hashkey    [4]RegisterHashkeyType
	Ghash      [4]RegisterGhashType
	_          [4]byte
	Ciplen     RegisterCiplenType
	Randseed   RegisterRandseedType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint32

func (r *RegisterCtrlaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlaType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7ffe)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7ffe)&^mask)
}

func (r *RegisterCtrlaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlaFieldSwrstShift = 0
	RegisterCtrlaFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7ffe)|RegisterCtrlaFieldSwrstMask)
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7ffc)|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7ffc)&^RegisterCtrlaFieldEnableMask)
	}
}

type RegisterCtrlaFieldAesmodeEnumType uint8

const (
	// RegisterCtrlaFieldAesmodeEnumEcb Electronic code book mode
	RegisterCtrlaFieldAesmodeEnumEcb RegisterCtrlaFieldAesmodeEnumType = 0x0

	// RegisterCtrlaFieldAesmodeEnumCbc Cipher block chaining mode
	RegisterCtrlaFieldAesmodeEnumCbc RegisterCtrlaFieldAesmodeEnumType = 0x1

	// RegisterCtrlaFieldAesmodeEnumOfb Output feedback mode
	RegisterCtrlaFieldAesmodeEnumOfb RegisterCtrlaFieldAesmodeEnumType = 0x2

	// RegisterCtrlaFieldAesmodeEnumCfb Cipher feedback mode
	RegisterCtrlaFieldAesmodeEnumCfb RegisterCtrlaFieldAesmodeEnumType = 0x3

	// RegisterCtrlaFieldAesmodeEnumCounter Counter mode
	RegisterCtrlaFieldAesmodeEnumCounter RegisterCtrlaFieldAesmodeEnumType = 0x4

	// RegisterCtrlaFieldAesmodeEnumCcm CCM mode
	RegisterCtrlaFieldAesmodeEnumCcm RegisterCtrlaFieldAesmodeEnumType = 0x5

	// RegisterCtrlaFieldAesmodeEnumGcm Galois counter mode
	RegisterCtrlaFieldAesmodeEnumGcm RegisterCtrlaFieldAesmodeEnumType = 0x6

	RegisterCtrlaFieldAesmodeShift = 2
	RegisterCtrlaFieldAesmodeMask  = 0x1c
)

// GetAesmode AES Modes of operation
func (r *RegisterCtrlaType) GetAesmode() RegisterCtrlaFieldAesmodeEnumType {
	return RegisterCtrlaFieldAesmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldAesmodeMask) >> RegisterCtrlaFieldAesmodeShift)
}

// SetAesmode AES Modes of operation
func (r *RegisterCtrlaType) SetAesmode(value RegisterCtrlaFieldAesmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7fe2)|(uint32(value)<<RegisterCtrlaFieldAesmodeShift))
}

type RegisterCtrlaFieldCfbsEnumType uint8

const (
	// RegisterCtrlaFieldCfbsEnumV_128bit 128-bit Input data block for Encryption/Decryption in Cipher Feedback mode
	RegisterCtrlaFieldCfbsEnumV_128bit RegisterCtrlaFieldCfbsEnumType = 0x0

	// RegisterCtrlaFieldCfbsEnumV_64bit 64-bit Input data block for Encryption/Decryption in Cipher Feedback mode
	RegisterCtrlaFieldCfbsEnumV_64bit RegisterCtrlaFieldCfbsEnumType = 0x1

	// RegisterCtrlaFieldCfbsEnumV_32bit 32-bit Input data block for Encryption/Decryption in Cipher Feedback mode
	RegisterCtrlaFieldCfbsEnumV_32bit RegisterCtrlaFieldCfbsEnumType = 0x2

	// RegisterCtrlaFieldCfbsEnumV_16bit 16-bit Input data block for Encryption/Decryption in Cipher Feedback mode
	RegisterCtrlaFieldCfbsEnumV_16bit RegisterCtrlaFieldCfbsEnumType = 0x3

	// RegisterCtrlaFieldCfbsEnumV_8bit 8-bit Input data block for Encryption/Decryption in Cipher Feedback mode
	RegisterCtrlaFieldCfbsEnumV_8bit RegisterCtrlaFieldCfbsEnumType = 0x4

	RegisterCtrlaFieldCfbsShift = 5
	RegisterCtrlaFieldCfbsMask  = 0xe0
)

// GetCfbs Cipher Feedback Block Size
func (r *RegisterCtrlaType) GetCfbs() RegisterCtrlaFieldCfbsEnumType {
	return RegisterCtrlaFieldCfbsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCfbsMask) >> RegisterCtrlaFieldCfbsShift)
}

// SetCfbs Cipher Feedback Block Size
func (r *RegisterCtrlaType) SetCfbs(value RegisterCtrlaFieldCfbsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7f1e)|(uint32(value)<<RegisterCtrlaFieldCfbsShift))
}

type RegisterCtrlaFieldKeysizeEnumType uint8

const (
	// RegisterCtrlaFieldKeysizeEnumV_128bit 128-bit Key for Encryption / Decryption
	RegisterCtrlaFieldKeysizeEnumV_128bit RegisterCtrlaFieldKeysizeEnumType = 0x0

	// RegisterCtrlaFieldKeysizeEnumV_192bit 192-bit Key for Encryption / Decryption
	RegisterCtrlaFieldKeysizeEnumV_192bit RegisterCtrlaFieldKeysizeEnumType = 0x1

	// RegisterCtrlaFieldKeysizeEnumV_256bit 256-bit Key for Encryption / Decryption
	RegisterCtrlaFieldKeysizeEnumV_256bit RegisterCtrlaFieldKeysizeEnumType = 0x2

	RegisterCtrlaFieldKeysizeShift = 8
	RegisterCtrlaFieldKeysizeMask  = 0x300
)

// GetKeysize Encryption Key Size
func (r *RegisterCtrlaType) GetKeysize() RegisterCtrlaFieldKeysizeEnumType {
	return RegisterCtrlaFieldKeysizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldKeysizeMask) >> RegisterCtrlaFieldKeysizeShift)
}

// SetKeysize Encryption Key Size
func (r *RegisterCtrlaType) SetKeysize(value RegisterCtrlaFieldKeysizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7cfe)|(uint32(value)<<RegisterCtrlaFieldKeysizeShift))
}

type RegisterCtrlaFieldCipherEnumType bool

const (
	// RegisterCtrlaFieldCipherEnumDec Decryption
	RegisterCtrlaFieldCipherEnumDec RegisterCtrlaFieldCipherEnumType = false

	// RegisterCtrlaFieldCipherEnumEnc Encryption
	RegisterCtrlaFieldCipherEnumEnc RegisterCtrlaFieldCipherEnumType = true

	RegisterCtrlaFieldCipherShift = 10
	RegisterCtrlaFieldCipherMask  = 0x400
)

// GetCipher Cipher Mode
func (r *RegisterCtrlaType) GetCipher() RegisterCtrlaFieldCipherEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCipherMask) != 0
}

// SetCipher Cipher Mode
func (r *RegisterCtrlaType) SetCipher(value RegisterCtrlaFieldCipherEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7bfe)|RegisterCtrlaFieldCipherMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7bfe)&^RegisterCtrlaFieldCipherMask)
	}
}

type RegisterCtrlaFieldStartmodeEnumType bool

const (
	// RegisterCtrlaFieldStartmodeEnumManual Start Encryption / Decryption in Manual mode
	RegisterCtrlaFieldStartmodeEnumManual RegisterCtrlaFieldStartmodeEnumType = false

	// RegisterCtrlaFieldStartmodeEnumAuto Start Encryption / Decryption in Auto mode
	RegisterCtrlaFieldStartmodeEnumAuto RegisterCtrlaFieldStartmodeEnumType = true

	RegisterCtrlaFieldStartmodeShift = 11
	RegisterCtrlaFieldStartmodeMask  = 0x800
)

// GetStartmode Start Mode Select
func (r *RegisterCtrlaType) GetStartmode() RegisterCtrlaFieldStartmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldStartmodeMask) != 0
}

// SetStartmode Start Mode Select
func (r *RegisterCtrlaType) SetStartmode(value RegisterCtrlaFieldStartmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf77fe)|RegisterCtrlaFieldStartmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf77fe)&^RegisterCtrlaFieldStartmodeMask)
	}
}

type RegisterCtrlaFieldLodEnumType bool

const (
	// RegisterCtrlaFieldLodEnumNone No effect
	RegisterCtrlaFieldLodEnumNone RegisterCtrlaFieldLodEnumType = false

	// RegisterCtrlaFieldLodEnumLast Start encryption in Last Output Data mode
	RegisterCtrlaFieldLodEnumLast RegisterCtrlaFieldLodEnumType = true

	RegisterCtrlaFieldLodShift = 12
	RegisterCtrlaFieldLodMask  = 0x1000
)

// GetLod Last Output Data Mode
func (r *RegisterCtrlaType) GetLod() RegisterCtrlaFieldLodEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldLodMask) != 0
}

// SetLod Last Output Data Mode
func (r *RegisterCtrlaType) SetLod(value RegisterCtrlaFieldLodEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf6ffe)|RegisterCtrlaFieldLodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf6ffe)&^RegisterCtrlaFieldLodMask)
	}
}

type RegisterCtrlaFieldKeygenEnumType bool

const (
	// RegisterCtrlaFieldKeygenEnumNone No effect
	RegisterCtrlaFieldKeygenEnumNone RegisterCtrlaFieldKeygenEnumType = false

	// RegisterCtrlaFieldKeygenEnumLast Start Computation of the last NK words of the expanded key
	RegisterCtrlaFieldKeygenEnumLast RegisterCtrlaFieldKeygenEnumType = true

	RegisterCtrlaFieldKeygenShift = 13
	RegisterCtrlaFieldKeygenMask  = 0x2000
)

// GetKeygen Last Key Generation
func (r *RegisterCtrlaType) GetKeygen() RegisterCtrlaFieldKeygenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldKeygenMask) != 0
}

// SetKeygen Last Key Generation
func (r *RegisterCtrlaType) SetKeygen(value RegisterCtrlaFieldKeygenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf5ffe)|RegisterCtrlaFieldKeygenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf5ffe)&^RegisterCtrlaFieldKeygenMask)
	}
}

type RegisterCtrlaFieldXorkeyEnumType bool

const (
	// RegisterCtrlaFieldXorkeyEnumNone No effect
	RegisterCtrlaFieldXorkeyEnumNone RegisterCtrlaFieldXorkeyEnumType = false

	// RegisterCtrlaFieldXorkeyEnumXor The user keyword gets XORed with the previous keyword register content.
	RegisterCtrlaFieldXorkeyEnumXor RegisterCtrlaFieldXorkeyEnumType = true

	RegisterCtrlaFieldXorkeyShift = 14
	RegisterCtrlaFieldXorkeyMask  = 0x4000
)

// GetXorkey XOR Key Operation
func (r *RegisterCtrlaType) GetXorkey() RegisterCtrlaFieldXorkeyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldXorkeyMask) != 0
}

// SetXorkey XOR Key Operation
func (r *RegisterCtrlaType) SetXorkey(value RegisterCtrlaFieldXorkeyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3ffe)|RegisterCtrlaFieldXorkeyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3ffe)&^RegisterCtrlaFieldXorkeyMask)
	}
}

const (
	RegisterCtrlaFieldCtypeShift = 16
	RegisterCtrlaFieldCtypeMask  = 0xf0000
)

// GetCtype Counter Measure Type
func (r *RegisterCtrlaType) GetCtype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCtypeMask) >> RegisterCtrlaFieldCtypeShift)
}

// SetCtype Counter Measure Type
func (r *RegisterCtrlaType) SetCtype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffe)|(uint32(value)<<RegisterCtrlaFieldCtypeShift))
}

// RegisterCtrlbType Control B
type RegisterCtrlbType uint8

func (r *RegisterCtrlbType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlbType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlbType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlbType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlbType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbFieldStartShift = 0
	RegisterCtrlbFieldStartMask  = 0x1
)

// GetStart Start Encryption/Decryption
func (r *RegisterCtrlbType) GetStart() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldStartMask) != 0
}

// SetStart Start Encryption/Decryption
func (r *RegisterCtrlbType) SetStart(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldStartMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldStartMask)
	}
}

const (
	RegisterCtrlbFieldNewmsgShift = 1
	RegisterCtrlbFieldNewmsgMask  = 0x2
)

// GetNewmsg New message
func (r *RegisterCtrlbType) GetNewmsg() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldNewmsgMask) != 0
}

// SetNewmsg New message
func (r *RegisterCtrlbType) SetNewmsg(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldNewmsgMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldNewmsgMask)
	}
}

const (
	RegisterCtrlbFieldEomShift = 2
	RegisterCtrlbFieldEomMask  = 0x4
)

// GetEom End of message
func (r *RegisterCtrlbType) GetEom() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldEomMask) != 0
}

// SetEom End of message
func (r *RegisterCtrlbType) SetEom(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldEomMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldEomMask)
	}
}

const (
	RegisterCtrlbFieldGfmulShift = 3
	RegisterCtrlbFieldGfmulMask  = 0x8
)

// GetGfmul GF Multiplication
func (r *RegisterCtrlbType) GetGfmul() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldGfmulMask) != 0
}

// SetGfmul GF Multiplication
func (r *RegisterCtrlbType) SetGfmul(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldGfmulMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldGfmulMask)
	}
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint8

func (r *RegisterIntenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldEnccmpShift = 0
	RegisterIntenclrFieldEnccmpMask  = 0x1
)

// GetEnccmp Encryption Complete Interrupt Enable
func (r *RegisterIntenclrType) GetEnccmp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldEnccmpMask) != 0
}

// ClearEnccmp Encryption Complete Interrupt Enable
//
// ClearEnccmp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEnccmp() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldEnccmpMask)
}

const (
	RegisterIntenclrFieldGfmcmpShift = 1
	RegisterIntenclrFieldGfmcmpMask  = 0x2
)

// GetGfmcmp GF Multiplication Complete Interrupt Enable
func (r *RegisterIntenclrType) GetGfmcmp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldGfmcmpMask) != 0
}

// ClearGfmcmp GF Multiplication Complete Interrupt Enable
//
// ClearGfmcmp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearGfmcmp() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldGfmcmpMask)
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint8

func (r *RegisterIntensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldEnccmpShift = 0
	RegisterIntensetFieldEnccmpMask  = 0x1
)

// GetEnccmp Encryption Complete Interrupt Enable
func (r *RegisterIntensetType) GetEnccmp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldEnccmpMask) != 0
}

// SetEnccmp Encryption Complete Interrupt Enable
//
// SetEnccmp sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEnccmp() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldEnccmpMask)
}

const (
	RegisterIntensetFieldGfmcmpShift = 1
	RegisterIntensetFieldGfmcmpMask  = 0x2
)

// GetGfmcmp GF Multiplication Complete Interrupt Enable
func (r *RegisterIntensetType) GetGfmcmp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldGfmcmpMask) != 0
}

// SetGfmcmp GF Multiplication Complete Interrupt Enable
//
// SetGfmcmp sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetGfmcmp() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldGfmcmpMask)
}

// RegisterIntflagType Interrupt Flag Status
type RegisterIntflagType uint8

func (r *RegisterIntflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldEnccmpShift = 0
	RegisterIntflagFieldEnccmpMask  = 0x1
)

// GetEnccmp Encryption Complete
func (r *RegisterIntflagType) GetEnccmp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldEnccmpMask) != 0
}

// ClearEnccmp Encryption Complete
//
// ClearEnccmp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearEnccmp() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldEnccmpMask)
}

const (
	RegisterIntflagFieldGfmcmpShift = 1
	RegisterIntflagFieldGfmcmpMask  = 0x2
)

// GetGfmcmp GF Multiplication Complete
func (r *RegisterIntflagType) GetGfmcmp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldGfmcmpMask) != 0
}

// ClearGfmcmp GF Multiplication Complete
//
// ClearGfmcmp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearGfmcmp() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldGfmcmpMask)
}

// RegisterDatabufptrType Data buffer pointer
type RegisterDatabufptrType uint8

func (r *RegisterDatabufptrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDatabufptrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDatabufptrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDatabufptrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDatabufptrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDatabufptrFieldIndataptrShift = 0
	RegisterDatabufptrFieldIndataptrMask  = 0x3
)

// GetIndataptr Input Data Pointer
func (r *RegisterDatabufptrType) GetIndataptr() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterDatabufptrFieldIndataptrMask) >> RegisterDatabufptrFieldIndataptrShift)
}

// SetIndataptr Input Data Pointer
func (r *RegisterDatabufptrType) SetIndataptr(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterDatabufptrFieldIndataptrMask)|(uint8(value)<<RegisterDatabufptrFieldIndataptrShift))
}

// RegisterDbgctrlType Debug control
type RegisterDbgctrlType uint8

func (r *RegisterDbgctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDbgctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDbgctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDbgctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDbgctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDbgctrlFieldDbgrunShift = 0
	RegisterDbgctrlFieldDbgrunMask  = 0x1
)

// GetDbgrun Debug Run
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Debug Run
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

// RegisterKeywordType Keyword n
type RegisterKeywordType uint32

func (r *RegisterKeywordType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKeywordType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKeywordType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKeywordType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKeywordType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterIndataType Indata
type RegisterIndataType uint32

func (r *RegisterIndataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterIntvectvType Initialisation Vector n
type RegisterIntvectvType uint32

func (r *RegisterIntvectvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntvectvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntvectvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntvectvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntvectvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterHashkeyType Hash key n
type RegisterHashkeyType uint32

func (r *RegisterHashkeyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHashkeyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHashkeyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHashkeyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHashkeyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGhashType Galois Hash n
type RegisterGhashType uint32

func (r *RegisterGhashType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGhashType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGhashType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGhashType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGhashType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterCiplenType Cipher Length
type RegisterCiplenType uint32

func (r *RegisterCiplenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCiplenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCiplenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCiplenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCiplenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterRandseedType Random Seed
type RegisterRandseedType uint32

func (r *RegisterRandseedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandseedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandseedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandseedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandseedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
