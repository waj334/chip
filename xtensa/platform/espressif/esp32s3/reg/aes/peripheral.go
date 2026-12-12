//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package aes

import (
	"unsafe"
	"volatile"
)

var (
	Aes = (*_aes)(unsafe.Pointer(uintptr(0x6003a000)))
)

type _aes struct {
	Key             [8]RegisterKeyType
	Textin          [4]RegisterTextinType
	Textout         [4]RegisterTextoutType
	Mode            RegisterModeType
	_               [4]byte
	Trigger         RegisterTriggerType
	State           RegisterStateType
	Ivmem           [4]RegisterIvmemType
	Hmem            [4]RegisterHmemType
	J0mem           [4]RegisterJ0memType
	T0mem           [4]RegisterT0memType
	Dmaenable       RegisterDmaenableType
	Blockmode       RegisterBlockmodeType
	Blocknum        RegisterBlocknumType
	Incsel          RegisterIncselType
	Aadblocknum     RegisterAadblocknumType
	Remainderbitnum RegisterRemainderbitnumType
	Continue        RegisterContinueType
	Intclr          RegisterIntclrType
	Intena          RegisterIntenaType
	Date            RegisterDateType
	Dmaexit         RegisterDmaexitType
}

// RegisterKeyType AES key register %s
type RegisterKeyType uint32

func (r *RegisterKeyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKeyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKeyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKeyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKeyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKeyFieldKeyShift = 0
	RegisterKeyFieldKeyMask  = 0xffffffff
)

// GetKey Stores AES keys.
func (r *RegisterKeyType) GetKey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKeyFieldKeyMask) >> RegisterKeyFieldKeyShift)
}

// SetKey Stores AES keys.
func (r *RegisterKeyType) SetKey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKeyFieldKeyMask)|(uint32(value)<<RegisterKeyFieldKeyShift))
}

// RegisterTextinType Source data register %s
type RegisterTextinType uint32

func (r *RegisterTextinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextinFieldTextinShift = 0
	RegisterTextinFieldTextinMask  = 0xffffffff
)

// GetTextin Stores the source data when the AES accelerator operates in the Typical AES working mode.
func (r *RegisterTextinType) GetTextin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextinFieldTextinMask) >> RegisterTextinFieldTextinShift)
}

// SetTextin Stores the source data when the AES accelerator operates in the Typical AES working mode.
func (r *RegisterTextinType) SetTextin(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextinFieldTextinMask)|(uint32(value)<<RegisterTextinFieldTextinShift))
}

// RegisterTextoutType Result data register %s
type RegisterTextoutType uint32

func (r *RegisterTextoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextoutFieldTextoutShift = 0
	RegisterTextoutFieldTextoutMask  = 0xffffffff
)

// GetTextout Stores the result data when the AES accelerator operates in the Typical AES working mode.
func (r *RegisterTextoutType) GetTextout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextoutFieldTextoutMask) >> RegisterTextoutFieldTextoutShift)
}

// SetTextout Stores the result data when the AES accelerator operates in the Typical AES working mode.
func (r *RegisterTextoutType) SetTextout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextoutFieldTextoutMask)|(uint32(value)<<RegisterTextoutFieldTextoutShift))
}

// RegisterModeType AES Mode register
type RegisterModeType uint32

func (r *RegisterModeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterModeFieldModeShift = 0
	RegisterModeFieldModeMask  = 0x7
)

// GetMode Defines the key length and the encryption/decryption of the AES accelerator.
func (r *RegisterModeType) GetMode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode Defines the key length and the encryption/decryption of the AES accelerator.
func (r *RegisterModeType) SetMode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

// RegisterTriggerType AES trigger register
type RegisterTriggerType uint32

func (r *RegisterTriggerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTriggerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTriggerType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTriggerType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterTriggerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTriggerFieldTriggerShift = 0
	RegisterTriggerFieldTriggerMask  = 0x1
)

// SetTrigger Set this bit to 1 to start AES calculation.
//
// SetTrigger sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTriggerType) SetTrigger() {
	volatile.StoreUint32((*uint32)(r), RegisterTriggerFieldTriggerMask)
}

// RegisterStateType AES state register
type RegisterStateType uint32

func (r *RegisterStateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStateFieldStateShift = 0
	RegisterStateFieldStateMask  = 0x3
)

// GetState Stores the working status of the AES accelerator. For typical AES, 0: idle, 1: busy. For DMA-AES, 0: idle, 1: busy, 2: calculation_done.
func (r *RegisterStateType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldStateMask) >> RegisterStateFieldStateShift)
}

// RegisterIvmemType The memory that stores initialization vector
type RegisterIvmemType uint32

func (r *RegisterIvmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIvmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIvmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIvmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIvmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterHmemType The memory that stores GCM hash subkey
type RegisterHmemType uint32

func (r *RegisterHmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterJ0memType The memory that stores J0
type RegisterJ0memType uint32

func (r *RegisterJ0memType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJ0memType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJ0memType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJ0memType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJ0memType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterT0memType The memory that stores T0
type RegisterT0memType uint32

func (r *RegisterT0memType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0memType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0memType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0memType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0memType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDmaenableType AES accelerator working mode register
type RegisterDmaenableType uint32

func (r *RegisterDmaenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaenableFieldDmaenableShift = 0
	RegisterDmaenableFieldDmaenableMask  = 0x1
)

// GetDmaenable Defines the working mode of the AES accelerator. 1'b0: typical AES working mode, 1'b1: DMA-AES working mode.
func (r *RegisterDmaenableType) GetDmaenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaenableFieldDmaenableMask) != 0
}

// SetDmaenable Defines the working mode of the AES accelerator. 1'b0: typical AES working mode, 1'b1: DMA-AES working mode.
func (r *RegisterDmaenableType) SetDmaenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaenableFieldDmaenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaenableFieldDmaenableMask)
	}
}

// RegisterBlockmodeType AES cipher block mode register
type RegisterBlockmodeType uint32

func (r *RegisterBlockmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlockmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlockmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlockmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlockmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlockmodeFieldBlockmodeShift = 0
	RegisterBlockmodeFieldBlockmodeMask  = 0x7
)

// GetBlockmode Defines the block cipher mode of the AES accelerator operating under the DMA-AES working mode. 0x0: ECB, 0x1: CBC, 0x2: OFB, 0x3: CTR, 0x4: CFB-8, 0x5: CFB-128, 0x6: reserved, 0x7: reserved.
func (r *RegisterBlockmodeType) GetBlockmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlockmodeFieldBlockmodeMask) >> RegisterBlockmodeFieldBlockmodeShift)
}

// SetBlockmode Defines the block cipher mode of the AES accelerator operating under the DMA-AES working mode. 0x0: ECB, 0x1: CBC, 0x2: OFB, 0x3: CTR, 0x4: CFB-8, 0x5: CFB-128, 0x6: reserved, 0x7: reserved.
func (r *RegisterBlockmodeType) SetBlockmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlockmodeFieldBlockmodeMask)|(uint32(value)<<RegisterBlockmodeFieldBlockmodeShift))
}

// RegisterBlocknumType AES block number register
type RegisterBlocknumType uint32

func (r *RegisterBlocknumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlocknumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlocknumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlocknumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlocknumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlocknumFieldBlocknumShift = 0
	RegisterBlocknumFieldBlocknumMask  = 0xffffffff
)

// GetBlocknum Stores the Block Number of plaintext or ciphertext when the AES accelerator operates under the DMA-AES working mode.
func (r *RegisterBlocknumType) GetBlocknum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlocknumFieldBlocknumMask) >> RegisterBlocknumFieldBlocknumShift)
}

// SetBlocknum Stores the Block Number of plaintext or ciphertext when the AES accelerator operates under the DMA-AES working mode.
func (r *RegisterBlocknumType) SetBlocknum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlocknumFieldBlocknumMask)|(uint32(value)<<RegisterBlocknumFieldBlocknumShift))
}

// RegisterIncselType Standard incrementing function configure register
type RegisterIncselType uint32

func (r *RegisterIncselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIncselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIncselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIncselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIncselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIncselFieldIncselShift = 0
	RegisterIncselFieldIncselMask  = 0x1
)

// GetIncsel Defines the Standard Incrementing Function for CTR block operation. Set this bit to 0 or 1 to choose INC32 or INC128.
func (r *RegisterIncselType) GetIncsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIncselFieldIncselMask) != 0
}

// SetIncsel Defines the Standard Incrementing Function for CTR block operation. Set this bit to 0 or 1 to choose INC32 or INC128.
func (r *RegisterIncselType) SetIncsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIncselFieldIncselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIncselFieldIncselMask)
	}
}

// RegisterAadblocknumType Additional Authential Data block number register
type RegisterAadblocknumType uint32

func (r *RegisterAadblocknumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAadblocknumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAadblocknumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAadblocknumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAadblocknumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAadblocknumFieldAadblocknumShift = 0
	RegisterAadblocknumFieldAadblocknumMask  = 0xffffffff
)

// GetAadblocknum Those bits stores the number of AAD block.
func (r *RegisterAadblocknumType) GetAadblocknum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAadblocknumFieldAadblocknumMask) >> RegisterAadblocknumFieldAadblocknumShift)
}

// SetAadblocknum Those bits stores the number of AAD block.
func (r *RegisterAadblocknumType) SetAadblocknum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAadblocknumFieldAadblocknumMask)|(uint32(value)<<RegisterAadblocknumFieldAadblocknumShift))
}

// RegisterRemainderbitnumType AES remainder bit number register
type RegisterRemainderbitnumType uint32

func (r *RegisterRemainderbitnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRemainderbitnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRemainderbitnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRemainderbitnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRemainderbitnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRemainderbitnumFieldRemainderbitnumShift = 0
	RegisterRemainderbitnumFieldRemainderbitnumMask  = 0x7f
)

// GetRemainderbitnum Those bits stores the number of remainder bit.
func (r *RegisterRemainderbitnumType) GetRemainderbitnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRemainderbitnumFieldRemainderbitnumMask) >> RegisterRemainderbitnumFieldRemainderbitnumShift)
}

// SetRemainderbitnum Those bits stores the number of remainder bit.
func (r *RegisterRemainderbitnumType) SetRemainderbitnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRemainderbitnumFieldRemainderbitnumMask)|(uint32(value)<<RegisterRemainderbitnumFieldRemainderbitnumShift))
}

// RegisterContinueType AES continue register
type RegisterContinueType uint32

func (r *RegisterContinueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterContinueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterContinueType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterContinueType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterContinueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterContinueFieldContinueShift = 0
	RegisterContinueFieldContinueMask  = 0x1
)

// SetContinue Set this bit to 1 to continue GCM operation.
//
// SetContinue sets the field, leaving the other action fields of the register as they are.
func (r *RegisterContinueType) SetContinue() {
	volatile.StoreUint32((*uint32)(r), RegisterContinueFieldContinueMask)
}

// RegisterIntclrType AES Interrupt clear register
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldIntclearShift = 0
	RegisterIntclrFieldIntclearMask  = 0x1
)

// ClearIntclear Set this bit to 1 to clear AES interrupt.
//
// ClearIntclear clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearIntclear() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldIntclearMask)
}

// RegisterIntenaType DMA-AES Interrupt enable register
type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldIntenaShift = 0
	RegisterIntenaFieldIntenaMask  = 0x1
)

// GetIntena Set this bit to 1 to enable AES interrupt and 0 to disable interrupt. This field is only effective for DMA-AES operation.
func (r *RegisterIntenaType) GetIntena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIntenaMask) != 0
}

// SetIntena Set this bit to 1 to enable AES interrupt and 0 to disable interrupt. This field is only effective for DMA-AES operation.
func (r *RegisterIntenaType) SetIntena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIntenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIntenaMask)
	}
}

// RegisterDateType AES version control register
type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0x3fffffff
)

// GetDate This bits stores the version information of AES.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate This bits stores the version information of AES.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

// RegisterDmaexitType AES-DMA exit config
type RegisterDmaexitType uint32

func (r *RegisterDmaexitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaexitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDmaexitType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDmaexitType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDmaexitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaexitFieldDmaexitShift = 0
	RegisterDmaexitFieldDmaexitMask  = 0x1
)

// SetDmaexit Set this bit to 1 to exit AES operation. This field is only effective for DMA-AES operation.
//
// SetDmaexit sets the field, leaving the other action fields of the register as they are.
func (r *RegisterDmaexitType) SetDmaexit() {
	volatile.StoreUint32((*uint32)(r), RegisterDmaexitFieldDmaexitMask)
}
