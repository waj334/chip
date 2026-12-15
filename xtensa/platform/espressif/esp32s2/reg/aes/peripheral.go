//go:build xtensa && lx7 && esp32s2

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
	Endian          RegisterEndianType
	Trigger         RegisterTriggerType
	State           RegisterStateType
	Iv              [4]RegisterIvType
	H               [4]RegisterHType
	J0              [4]RegisterJ0Type
	T0              [4]RegisterT0Type
	Dmaenable       RegisterDmaenableType
	Blockmode       RegisterBlockmodeType
	Blocknum        RegisterBlocknumType
	Incsel          RegisterIncselType
	Aadblocknum     RegisterAadblocknumType
	Remainderbitnum RegisterRemainderbitnumType
	Continueop      RegisterContinueopType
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

// GetTextin Stores the source data when the AES Accelerator operates in the Typical AES working mode.
func (r *RegisterTextinType) GetTextin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextinFieldTextinMask) >> RegisterTextinFieldTextinShift)
}

// SetTextin Stores the source data when the AES Accelerator operates in the Typical AES working mode.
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

// GetTextout Stores the result data when the AES Accelerator operates in the Typical AES working mode.
func (r *RegisterTextoutType) GetTextout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextoutFieldTextoutMask) >> RegisterTextoutFieldTextoutShift)
}

// SetTextout Stores the result data when the AES Accelerator operates in the Typical AES working mode.
func (r *RegisterTextoutType) SetTextout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextoutFieldTextoutMask)|(uint32(value)<<RegisterTextoutFieldTextoutShift))
}

// RegisterModeType AES working mode configuration register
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

// GetMode Defines the operation type of the AES Accelerator operating under the Typical AES working mode. & 0x0(AES_EN_128): AES-EN-128 # 0x1(AES_EN_192): AES-EN-192 # 0x2(AES_EN_256): AES-EN-256 # 0x4(AES_DE_128): AES-DE-128 # 0x5(AES_DE_192): AES-DE-192 # 0x6(AES_DE_256): AES-DE-256 &
func (r *RegisterModeType) GetMode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode Defines the operation type of the AES Accelerator operating under the Typical AES working mode. & 0x0(AES_EN_128): AES-EN-128 # 0x1(AES_EN_192): AES-EN-192 # 0x2(AES_EN_256): AES-EN-256 # 0x4(AES_DE_128): AES-DE-128 # 0x5(AES_DE_192): AES-DE-192 # 0x6(AES_DE_256): AES-DE-256 &
func (r *RegisterModeType) SetMode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

// RegisterEndianType Endian configuration register
type RegisterEndianType uint32

func (r *RegisterEndianType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndianType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndianType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndianType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndianType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndianFieldEndianShift = 0
	RegisterEndianFieldEndianMask  = 0x3f
)

// GetEndian Defines the endianness of input and output texts. & [1:0] key endian # [3:2] text_in endian or in_stream endian # [5:4] text_out endian or out_stream endian # &
func (r *RegisterEndianType) GetEndian() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndianFieldEndianMask) >> RegisterEndianFieldEndianShift)
}

// SetEndian Defines the endianness of input and output texts. & [1:0] key endian # [3:2] text_in endian or in_stream endian # [5:4] text_out endian or out_stream endian # &
func (r *RegisterEndianType) SetEndian(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndianFieldEndianMask)|(uint32(value)<<RegisterEndianFieldEndianShift))
}

// RegisterTriggerType Operation start controlling register
type RegisterTriggerType uint32

func (r *RegisterTriggerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTriggerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTriggerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTriggerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTriggerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTriggerFieldTriggerShift = 0
	RegisterTriggerFieldTriggerMask  = 0x1
)

// SetTrigger Set this bit to 1 to start AES operation.
func (r *RegisterTriggerType) SetTrigger(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTriggerFieldTriggerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTriggerFieldTriggerMask)
	}
}

// RegisterStateType Operation status register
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

// GetState Stores the working status of the AES Accelerator. For details, see Table 3 for Typical AES working mode and Table 9 for DMA AES working mode. For typical AES; 0 = idle; 1 = busy. For DMA-AES; 0 = idle; 1 = busy; 2 = calculation_done.
func (r *RegisterStateType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldStateMask) >> RegisterStateFieldStateShift)
}

// RegisterIvType initialization vector
type RegisterIvType uint32

func (r *RegisterIvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIvFieldIvShift = 0
	RegisterIvFieldIvMask  = 0xffffffff
)

// GetIv This register stores the %sth 32-bit piece of 128-bit initialization vector
func (r *RegisterIvType) GetIv() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIvFieldIvMask) >> RegisterIvFieldIvShift)
}

// SetIv This register stores the %sth 32-bit piece of 128-bit initialization vector
func (r *RegisterIvType) SetIv(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIvFieldIvMask)|(uint32(value)<<RegisterIvFieldIvShift))
}

// RegisterHType GCM hash subkey
type RegisterHType uint32

func (r *RegisterHType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHFieldHShift = 0
	RegisterHFieldHMask  = 0xffffffff
)

// GetH GCM hash subkey
func (r *RegisterHType) GetH() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHFieldHMask) >> RegisterHFieldHShift)
}

// RegisterJ0Type J0
type RegisterJ0Type uint32

func (r *RegisterJ0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJ0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJ0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJ0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJ0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJ0FieldJ0Shift = 0
	RegisterJ0FieldJ0Mask  = 0xffffffff
)

// GetJ0 This register stores the %sth 32-bit piece of 128-bit J0
func (r *RegisterJ0Type) GetJ0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterJ0FieldJ0Mask) >> RegisterJ0FieldJ0Shift)
}

// SetJ0 This register stores the %sth 32-bit piece of 128-bit J0
func (r *RegisterJ0Type) SetJ0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterJ0FieldJ0Mask)|(uint32(value)<<RegisterJ0FieldJ0Shift))
}

// RegisterT0Type T0
type RegisterT0Type uint32

func (r *RegisterT0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0FieldT0Shift = 0
	RegisterT0FieldT0Mask  = 0xffffffff
)

// GetT0 This register stores the %sth 32-bit piece of 128-bit T0
func (r *RegisterT0Type) GetT0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0FieldT0Mask) >> RegisterT0FieldT0Shift)
}

// RegisterDmaenableType DMA enable register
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

// GetDmaenable Defines the working mode of the AES Accelerator. For details, see Table 1. 1'h0: typical AES operation 1'h1: DMA-AES operation
func (r *RegisterDmaenableType) GetDmaenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaenableFieldDmaenableMask) != 0
}

// SetDmaenable Defines the working mode of the AES Accelerator. For details, see Table 1. 1'h0: typical AES operation 1'h1: DMA-AES operation
func (r *RegisterDmaenableType) SetDmaenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaenableFieldDmaenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaenableFieldDmaenableMask)
	}
}

// RegisterBlockmodeType Block operation type register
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

// GetBlockmode Defines the operation type of the AES Accelerator operating under the DMA-AES working mode. For details, see Table 8. & 3'h0(BLOCK_MODE_ECB): ECB # 3'h1(BLOCK_MODE_CBC): CBC # 3'h2(BLOCK_MODE_OFB): OFB # 3'h3(BLOCK_MODE_CTR): CTR # 3'h4(BLOCK_MODE_CFB8): CFB-8 # 3'h5(BLOCK_MODE_CFB128): CFB-128 # 3'h6(BLOCK_MODE_GCM): GCM &
func (r *RegisterBlockmodeType) GetBlockmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlockmodeFieldBlockmodeMask) >> RegisterBlockmodeFieldBlockmodeShift)
}

// SetBlockmode Defines the operation type of the AES Accelerator operating under the DMA-AES working mode. For details, see Table 8. & 3'h0(BLOCK_MODE_ECB): ECB # 3'h1(BLOCK_MODE_CBC): CBC # 3'h2(BLOCK_MODE_OFB): OFB # 3'h3(BLOCK_MODE_CTR): CTR # 3'h4(BLOCK_MODE_CFB8): CFB-8 # 3'h5(BLOCK_MODE_CFB128): CFB-128 # 3'h6(BLOCK_MODE_GCM): GCM &
func (r *RegisterBlockmodeType) SetBlockmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlockmodeFieldBlockmodeMask)|(uint32(value)<<RegisterBlockmodeFieldBlockmodeShift))
}

// RegisterBlocknumType Block number configuration register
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

// GetBlocknum Stores the Block Number of plaintext or cipertext when the AES Accelerator operates under the DMA-AES working mode. For details, see Section 1.5.4.
func (r *RegisterBlocknumType) GetBlocknum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlocknumFieldBlocknumMask) >> RegisterBlocknumFieldBlocknumShift)
}

// SetBlocknum Stores the Block Number of plaintext or cipertext when the AES Accelerator operates under the DMA-AES working mode. For details, see Section 1.5.4.
func (r *RegisterBlocknumType) SetBlocknum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlocknumFieldBlocknumMask)|(uint32(value)<<RegisterBlocknumFieldBlocknumShift))
}

// RegisterIncselType Standard incrementing function register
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

// GetIncsel Defines the Standard Incrementing Function for CTR block operation. Set this bit to 0 or 1 to choose INC 32 or INC 128 .
func (r *RegisterIncselType) GetIncsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIncselFieldIncselMask) != 0
}

// SetIncsel Defines the Standard Incrementing Function for CTR block operation. Set this bit to 0 or 1 to choose INC 32 or INC 128 .
func (r *RegisterIncselType) SetIncsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIncselFieldIncselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIncselFieldIncselMask)
	}
}

// RegisterAadblocknumType AAD block number configuration register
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

// GetAadblocknum Stores the ADD Block Number for the GCM operation.
func (r *RegisterAadblocknumType) GetAadblocknum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAadblocknumFieldAadblocknumMask) >> RegisterAadblocknumFieldAadblocknumShift)
}

// SetAadblocknum Stores the ADD Block Number for the GCM operation.
func (r *RegisterAadblocknumType) SetAadblocknum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAadblocknumFieldAadblocknumMask)|(uint32(value)<<RegisterAadblocknumFieldAadblocknumShift))
}

// RegisterRemainderbitnumType Remainder bit number of plaintext/ciphertext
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

// GetRemainderbitnum Stores the Remainder Bit Number for the GCM operation.
func (r *RegisterRemainderbitnumType) GetRemainderbitnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRemainderbitnumFieldRemainderbitnumMask) >> RegisterRemainderbitnumFieldRemainderbitnumShift)
}

// SetRemainderbitnum Stores the Remainder Bit Number for the GCM operation.
func (r *RegisterRemainderbitnumType) SetRemainderbitnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRemainderbitnumFieldRemainderbitnumMask)|(uint32(value)<<RegisterRemainderbitnumFieldRemainderbitnumShift))
}

// RegisterContinueopType Operation continue controlling register
type RegisterContinueopType uint32

func (r *RegisterContinueopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterContinueopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterContinueopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterContinueopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterContinueopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterContinueopFieldContinueopShift = 0
	RegisterContinueopFieldContinueopMask  = 0x1
)

// SetContinueop Set this bit to 1 to continue AES operation.
func (r *RegisterContinueopType) SetContinueop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterContinueopFieldContinueopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterContinueopFieldContinueopMask)
	}
}

// RegisterIntclrType DMA-AES interrupt clear register
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldIntclrShift = 0
	RegisterIntclrFieldIntclrMask  = 0x1
)

// SetIntclr Set this bit to 1 to clear AES interrupt.
func (r *RegisterIntclrType) SetIntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIntclrMask)
	}
}

// RegisterIntenaType DMA-AES interrupt enable register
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

// GetIntena Set this bit to 1 to enable AES interrupt and 0 to disable interrupt.
func (r *RegisterIntenaType) GetIntena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIntenaMask) != 0
}

// SetIntena Set this bit to 1 to enable AES interrupt and 0 to disable interrupt.
func (r *RegisterIntenaType) SetIntena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIntenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIntenaMask)
	}
}

// RegisterDateType Version control register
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

// GetDate Version control register
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Version control register
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

// RegisterDmaexitType Operation exit controlling register
type RegisterDmaexitType uint32

func (r *RegisterDmaexitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaexitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaexitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaexitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaexitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaexitFieldDmaexitShift = 0
	RegisterDmaexitFieldDmaexitMask  = 0x1
)

// SetDmaexit Set this bit to 1 to exit AES operation. This register is only effective for DMA-AES operation.
func (r *RegisterDmaexitType) SetDmaexit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaexitFieldDmaexitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaexitFieldDmaexitMask)
	}
}
