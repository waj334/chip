//go:build riscv && rv32 && rv32imc && esp32c3

package aes

import (
	"unsafe"
	"volatile"
)

var (
	Aes = (*_aes)(unsafe.Pointer(uintptr(0x6003a000)))
)

type _aes struct {
	Key0            RegisterKey0Type
	Key1            RegisterKey1Type
	Key2            RegisterKey2Type
	Key3            RegisterKey3Type
	Key4            RegisterKey4Type
	Key5            RegisterKey5Type
	Key6            RegisterKey6Type
	Key7            RegisterKey7Type
	Textin0         RegisterTextin0Type
	Textin1         RegisterTextin1Type
	Textin2         RegisterTextin2Type
	Textin3         RegisterTextin3Type
	Textout0        RegisterTextout0Type
	Textout1        RegisterTextout1Type
	Textout2        RegisterTextout2Type
	Textout3        RegisterTextout3Type
	Mode            RegisterModeType
	Endian          RegisterEndianType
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
	Intclear        RegisterIntclearType
	Intena          RegisterIntenaType
	Date            RegisterDateType
	Dmaexit         RegisterDmaexitType
}

// RegisterKey0Type Key material key_0 configure register
type RegisterKey0Type uint32

func (r *RegisterKey0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey0FieldKey0Shift = 0
	RegisterKey0FieldKey0Mask  = 0xffffffff
)

// GetKey0 This bits stores key_0 that is a part of key material.
func (r *RegisterKey0Type) GetKey0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKey0FieldKey0Mask) >> RegisterKey0FieldKey0Shift)
}

// SetKey0 This bits stores key_0 that is a part of key material.
func (r *RegisterKey0Type) SetKey0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKey0FieldKey0Mask)|(uint32(value)<<RegisterKey0FieldKey0Shift))
}

// RegisterKey1Type Key material key_1 configure register
type RegisterKey1Type uint32

func (r *RegisterKey1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey1FieldKey1Shift = 0
	RegisterKey1FieldKey1Mask  = 0xffffffff
)

// GetKey1 This bits stores key_1 that is a part of key material.
func (r *RegisterKey1Type) GetKey1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKey1FieldKey1Mask) >> RegisterKey1FieldKey1Shift)
}

// SetKey1 This bits stores key_1 that is a part of key material.
func (r *RegisterKey1Type) SetKey1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKey1FieldKey1Mask)|(uint32(value)<<RegisterKey1FieldKey1Shift))
}

// RegisterKey2Type Key material key_2 configure register
type RegisterKey2Type uint32

func (r *RegisterKey2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey2FieldKey2Shift = 0
	RegisterKey2FieldKey2Mask  = 0xffffffff
)

// GetKey2 This bits stores key_2 that is a part of key material.
func (r *RegisterKey2Type) GetKey2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKey2FieldKey2Mask) >> RegisterKey2FieldKey2Shift)
}

// SetKey2 This bits stores key_2 that is a part of key material.
func (r *RegisterKey2Type) SetKey2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKey2FieldKey2Mask)|(uint32(value)<<RegisterKey2FieldKey2Shift))
}

// RegisterKey3Type Key material key_3 configure register
type RegisterKey3Type uint32

func (r *RegisterKey3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey3FieldKey3Shift = 0
	RegisterKey3FieldKey3Mask  = 0xffffffff
)

// GetKey3 This bits stores key_3 that is a part of key material.
func (r *RegisterKey3Type) GetKey3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKey3FieldKey3Mask) >> RegisterKey3FieldKey3Shift)
}

// SetKey3 This bits stores key_3 that is a part of key material.
func (r *RegisterKey3Type) SetKey3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKey3FieldKey3Mask)|(uint32(value)<<RegisterKey3FieldKey3Shift))
}

// RegisterKey4Type Key material key_4 configure register
type RegisterKey4Type uint32

func (r *RegisterKey4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey4FieldKey4Shift = 0
	RegisterKey4FieldKey4Mask  = 0xffffffff
)

// GetKey4 This bits stores key_4 that is a part of key material.
func (r *RegisterKey4Type) GetKey4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKey4FieldKey4Mask) >> RegisterKey4FieldKey4Shift)
}

// SetKey4 This bits stores key_4 that is a part of key material.
func (r *RegisterKey4Type) SetKey4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKey4FieldKey4Mask)|(uint32(value)<<RegisterKey4FieldKey4Shift))
}

// RegisterKey5Type Key material key_5 configure register
type RegisterKey5Type uint32

func (r *RegisterKey5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey5FieldKey5Shift = 0
	RegisterKey5FieldKey5Mask  = 0xffffffff
)

// GetKey5 This bits stores key_5 that is a part of key material.
func (r *RegisterKey5Type) GetKey5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKey5FieldKey5Mask) >> RegisterKey5FieldKey5Shift)
}

// SetKey5 This bits stores key_5 that is a part of key material.
func (r *RegisterKey5Type) SetKey5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKey5FieldKey5Mask)|(uint32(value)<<RegisterKey5FieldKey5Shift))
}

// RegisterKey6Type Key material key_6 configure register
type RegisterKey6Type uint32

func (r *RegisterKey6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey6FieldKey6Shift = 0
	RegisterKey6FieldKey6Mask  = 0xffffffff
)

// GetKey6 This bits stores key_6 that is a part of key material.
func (r *RegisterKey6Type) GetKey6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKey6FieldKey6Mask) >> RegisterKey6FieldKey6Shift)
}

// SetKey6 This bits stores key_6 that is a part of key material.
func (r *RegisterKey6Type) SetKey6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKey6FieldKey6Mask)|(uint32(value)<<RegisterKey6FieldKey6Shift))
}

// RegisterKey7Type Key material key_7 configure register
type RegisterKey7Type uint32

func (r *RegisterKey7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey7FieldKey7Shift = 0
	RegisterKey7FieldKey7Mask  = 0xffffffff
)

// GetKey7 This bits stores key_7 that is a part of key material.
func (r *RegisterKey7Type) GetKey7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKey7FieldKey7Mask) >> RegisterKey7FieldKey7Shift)
}

// SetKey7 This bits stores key_7 that is a part of key material.
func (r *RegisterKey7Type) SetKey7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKey7FieldKey7Mask)|(uint32(value)<<RegisterKey7FieldKey7Shift))
}

// RegisterTextin0Type source text material text_in_0 configure register
type RegisterTextin0Type uint32

func (r *RegisterTextin0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextin0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextin0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextin0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextin0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextin0FieldTextin0Shift = 0
	RegisterTextin0FieldTextin0Mask  = 0xffffffff
)

// GetTextin0 This bits stores text_in_0 that is a part of source text material.
func (r *RegisterTextin0Type) GetTextin0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextin0FieldTextin0Mask) >> RegisterTextin0FieldTextin0Shift)
}

// SetTextin0 This bits stores text_in_0 that is a part of source text material.
func (r *RegisterTextin0Type) SetTextin0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextin0FieldTextin0Mask)|(uint32(value)<<RegisterTextin0FieldTextin0Shift))
}

// RegisterTextin1Type source text material text_in_1 configure register
type RegisterTextin1Type uint32

func (r *RegisterTextin1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextin1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextin1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextin1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextin1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextin1FieldTextin1Shift = 0
	RegisterTextin1FieldTextin1Mask  = 0xffffffff
)

// GetTextin1 This bits stores text_in_1 that is a part of source text material.
func (r *RegisterTextin1Type) GetTextin1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextin1FieldTextin1Mask) >> RegisterTextin1FieldTextin1Shift)
}

// SetTextin1 This bits stores text_in_1 that is a part of source text material.
func (r *RegisterTextin1Type) SetTextin1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextin1FieldTextin1Mask)|(uint32(value)<<RegisterTextin1FieldTextin1Shift))
}

// RegisterTextin2Type source text material text_in_2 configure register
type RegisterTextin2Type uint32

func (r *RegisterTextin2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextin2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextin2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextin2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextin2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextin2FieldTextin2Shift = 0
	RegisterTextin2FieldTextin2Mask  = 0xffffffff
)

// GetTextin2 This bits stores text_in_2 that is a part of source text material.
func (r *RegisterTextin2Type) GetTextin2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextin2FieldTextin2Mask) >> RegisterTextin2FieldTextin2Shift)
}

// SetTextin2 This bits stores text_in_2 that is a part of source text material.
func (r *RegisterTextin2Type) SetTextin2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextin2FieldTextin2Mask)|(uint32(value)<<RegisterTextin2FieldTextin2Shift))
}

// RegisterTextin3Type source text material text_in_3 configure register
type RegisterTextin3Type uint32

func (r *RegisterTextin3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextin3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextin3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextin3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextin3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextin3FieldTextin3Shift = 0
	RegisterTextin3FieldTextin3Mask  = 0xffffffff
)

// GetTextin3 This bits stores text_in_3 that is a part of source text material.
func (r *RegisterTextin3Type) GetTextin3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextin3FieldTextin3Mask) >> RegisterTextin3FieldTextin3Shift)
}

// SetTextin3 This bits stores text_in_3 that is a part of source text material.
func (r *RegisterTextin3Type) SetTextin3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextin3FieldTextin3Mask)|(uint32(value)<<RegisterTextin3FieldTextin3Shift))
}

// RegisterTextout0Type result text material text_out_0 configure register
type RegisterTextout0Type uint32

func (r *RegisterTextout0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextout0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextout0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextout0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextout0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextout0FieldTextout0Shift = 0
	RegisterTextout0FieldTextout0Mask  = 0xffffffff
)

// GetTextout0 This bits stores text_out_0 that is a part of result text material.
func (r *RegisterTextout0Type) GetTextout0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextout0FieldTextout0Mask) >> RegisterTextout0FieldTextout0Shift)
}

// SetTextout0 This bits stores text_out_0 that is a part of result text material.
func (r *RegisterTextout0Type) SetTextout0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextout0FieldTextout0Mask)|(uint32(value)<<RegisterTextout0FieldTextout0Shift))
}

// RegisterTextout1Type result text material text_out_1 configure register
type RegisterTextout1Type uint32

func (r *RegisterTextout1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextout1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextout1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextout1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextout1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextout1FieldTextout1Shift = 0
	RegisterTextout1FieldTextout1Mask  = 0xffffffff
)

// GetTextout1 This bits stores text_out_1 that is a part of result text material.
func (r *RegisterTextout1Type) GetTextout1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextout1FieldTextout1Mask) >> RegisterTextout1FieldTextout1Shift)
}

// SetTextout1 This bits stores text_out_1 that is a part of result text material.
func (r *RegisterTextout1Type) SetTextout1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextout1FieldTextout1Mask)|(uint32(value)<<RegisterTextout1FieldTextout1Shift))
}

// RegisterTextout2Type result text material text_out_2 configure register
type RegisterTextout2Type uint32

func (r *RegisterTextout2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextout2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextout2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextout2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextout2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextout2FieldTextout2Shift = 0
	RegisterTextout2FieldTextout2Mask  = 0xffffffff
)

// GetTextout2 This bits stores text_out_2 that is a part of result text material.
func (r *RegisterTextout2Type) GetTextout2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextout2FieldTextout2Mask) >> RegisterTextout2FieldTextout2Shift)
}

// SetTextout2 This bits stores text_out_2 that is a part of result text material.
func (r *RegisterTextout2Type) SetTextout2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextout2FieldTextout2Mask)|(uint32(value)<<RegisterTextout2FieldTextout2Shift))
}

// RegisterTextout3Type result text material text_out_3 configure register
type RegisterTextout3Type uint32

func (r *RegisterTextout3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextout3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextout3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextout3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextout3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextout3FieldTextout3Shift = 0
	RegisterTextout3FieldTextout3Mask  = 0xffffffff
)

// GetTextout3 This bits stores text_out_3 that is a part of result text material.
func (r *RegisterTextout3Type) GetTextout3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextout3FieldTextout3Mask) >> RegisterTextout3FieldTextout3Shift)
}

// SetTextout3 This bits stores text_out_3 that is a part of result text material.
func (r *RegisterTextout3Type) SetTextout3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextout3FieldTextout3Mask)|(uint32(value)<<RegisterTextout3FieldTextout3Shift))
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

// GetMode This bits decides which one operation mode will be used. 3'd0: AES-EN-128, 3'd1: AES-EN-192, 3'd2: AES-EN-256, 3'd4: AES-DE-128, 3'd5: AES-DE-192, 3'd6: AES-DE-256.
func (r *RegisterModeType) GetMode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode This bits decides which one operation mode will be used. 3'd0: AES-EN-128, 3'd1: AES-EN-192, 3'd2: AES-EN-256, 3'd4: AES-DE-128, 3'd5: AES-DE-192, 3'd6: AES-DE-256.
func (r *RegisterModeType) SetMode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

// RegisterEndianType AES Endian configure register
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

// GetEndian endian. [1:0] key endian, [3:2] text_in endian or in_stream endian, [5:4] text_out endian or out_stream endian
func (r *RegisterEndianType) GetEndian() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndianFieldEndianMask) >> RegisterEndianFieldEndianShift)
}

// SetEndian endian. [1:0] key endian, [3:2] text_in endian or in_stream endian, [5:4] text_out endian or out_stream endian
func (r *RegisterEndianType) SetEndian(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndianFieldEndianMask)|(uint32(value)<<RegisterEndianFieldEndianShift))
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

// SetTrigger Set this bit to start AES calculation.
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

// GetState Those bits shows AES status. For typical AES, 0: idle, 1: busy. For DMA-AES, 0: idle, 1: busy, 2: calculation_done.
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

// RegisterDmaenableType DMA-AES working mode register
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

// GetDmaenable 1'b0: typical AES working mode, 1'b1: DMA-AES working mode.
func (r *RegisterDmaenableType) GetDmaenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaenableFieldDmaenableMask) != 0
}

// SetDmaenable 1'b0: typical AES working mode, 1'b1: DMA-AES working mode.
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

// GetBlockmode Those bits decides which block mode will be used. 0x0: ECB, 0x1: CBC, 0x2: OFB, 0x3: CTR, 0x4: CFB-8, 0x5: CFB-128, 0x6: GCM, 0x7: reserved.
func (r *RegisterBlockmodeType) GetBlockmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlockmodeFieldBlockmodeMask) >> RegisterBlockmodeFieldBlockmodeShift)
}

// SetBlockmode Those bits decides which block mode will be used. 0x0: ECB, 0x1: CBC, 0x2: OFB, 0x3: CTR, 0x4: CFB-8, 0x5: CFB-128, 0x6: GCM, 0x7: reserved.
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

// GetBlocknum Those bits stores the number of Plaintext/ciphertext block.
func (r *RegisterBlocknumType) GetBlocknum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlocknumFieldBlocknumMask) >> RegisterBlocknumFieldBlocknumShift)
}

// SetBlocknum Those bits stores the number of Plaintext/ciphertext block.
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

// GetIncsel This bit decides the standard incrementing function. 0: INC32. 1: INC128.
func (r *RegisterIncselType) GetIncsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIncselFieldIncselMask) != 0
}

// SetIncsel This bit decides the standard incrementing function. 0: INC32. 1: INC128.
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

// SetContinue Set this bit to continue GCM operation.
//
// SetContinue sets the field, leaving the other action fields of the register as they are.
func (r *RegisterContinueType) SetContinue() {
	volatile.StoreUint32((*uint32)(r), RegisterContinueFieldContinueMask)
}

// RegisterIntclearType AES Interrupt clear register
type RegisterIntclearType uint32

func (r *RegisterIntclearType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclearType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclearType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclearType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclearType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclearFieldIntclearShift = 0
	RegisterIntclearFieldIntclearMask  = 0x1
)

// ClearIntclear Set this bit to clear the AES interrupt.
//
// ClearIntclear clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclearType) ClearIntclear() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclearFieldIntclearMask)
}

// RegisterIntenaType AES Interrupt enable register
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

// GetIntena Set this bit to enable interrupt that occurs when DMA-AES calculation is done.
func (r *RegisterIntenaType) GetIntena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIntenaMask) != 0
}

// SetIntena Set this bit to enable interrupt that occurs when DMA-AES calculation is done.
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

// SetDmaexit Set this register to leave calculation done stage. Recommend to use it after software finishes reading DMA's output buffer.
//
// SetDmaexit sets the field, leaving the other action fields of the register as they are.
func (r *RegisterDmaexitType) SetDmaexit() {
	volatile.StoreUint32((*uint32)(r), RegisterDmaexitFieldDmaexitMask)
}
