//go:build xtensa && lx7 && esp32s2

package xts_aes

import (
	"unsafe"
	"volatile"
)

var (
	XtsAes = (*_xtsAes)(unsafe.Pointer(uintptr(0x6003a100)))
)

type _xtsAes struct {
	_               [256]byte
	Plain           [16]RegisterPlainType
	Linesize        RegisterLinesizeType
	Destination     RegisterDestinationType
	Physicaladdress RegisterPhysicaladdressType
	Trigger         RegisterTriggerType
	Release         RegisterReleaseType
	Destroy         RegisterDestroyType
	State           RegisterStateType
	Date            RegisterDateType
}

// RegisterPlainType Plaintext register %s
type RegisterPlainType uint32

func (r *RegisterPlainType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPlainType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPlainType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPlainType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPlainType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPlainFieldPlainShift = 0
	RegisterPlainFieldPlainMask  = 0xffffffff
)

// GetPlain This register stores %sth 32-bit piece of plaintext.
func (r *RegisterPlainType) GetPlain() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPlainFieldPlainMask) >> RegisterPlainFieldPlainShift)
}

// SetPlain This register stores %sth 32-bit piece of plaintext.
func (r *RegisterPlainType) SetPlain(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlainFieldPlainMask)|(uint32(value)<<RegisterPlainFieldPlainShift))
}

// RegisterLinesizeType Configures the size of target memory space
type RegisterLinesizeType uint32

func (r *RegisterLinesizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLinesizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLinesizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLinesizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLinesizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLinesizeFieldLinesizeShift = 0
	RegisterLinesizeFieldLinesizeMask  = 0x3
)

// GetLinesize Configures the data size of a single encryption. 0: 128 bits. 1: 256 bits. 2: 512 bits.
func (r *RegisterLinesizeType) GetLinesize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLinesizeFieldLinesizeMask) >> RegisterLinesizeFieldLinesizeShift)
}

// SetLinesize Configures the data size of a single encryption. 0: 128 bits. 1: 256 bits. 2: 512 bits.
func (r *RegisterLinesizeType) SetLinesize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLinesizeFieldLinesizeMask)|(uint32(value)<<RegisterLinesizeFieldLinesizeShift))
}

// RegisterDestinationType Configures the type of the external memory
type RegisterDestinationType uint32

func (r *RegisterDestinationType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDestinationType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDestinationType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDestinationType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDestinationType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDestinationFieldDestinationShift = 0
	RegisterDestinationFieldDestinationMask  = 0x1
)

// GetDestination Configures the type of the external memory. Currently, it must be set to 0, as the Manual Encryption block only supports flash encryption. Errors may occur if users write 1. 0: flash. 1: external RAM.
func (r *RegisterDestinationType) GetDestination() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDestinationFieldDestinationMask) != 0
}

// SetDestination Configures the type of the external memory. Currently, it must be set to 0, as the Manual Encryption block only supports flash encryption. Errors may occur if users write 1. 0: flash. 1: external RAM.
func (r *RegisterDestinationType) SetDestination(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDestinationFieldDestinationMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDestinationFieldDestinationMask)
	}
}

// RegisterPhysicaladdressType Physical address
type RegisterPhysicaladdressType uint32

func (r *RegisterPhysicaladdressType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPhysicaladdressType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPhysicaladdressType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPhysicaladdressType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPhysicaladdressType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPhysicaladdressFieldPhysicaladdressShift = 0
	RegisterPhysicaladdressFieldPhysicaladdressMask  = 0x3fffffff
)

// GetPhysicaladdress Physical address.
func (r *RegisterPhysicaladdressType) GetPhysicaladdress() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPhysicaladdressFieldPhysicaladdressMask) >> RegisterPhysicaladdressFieldPhysicaladdressShift)
}

// SetPhysicaladdress Physical address.
func (r *RegisterPhysicaladdressType) SetPhysicaladdress(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPhysicaladdressFieldPhysicaladdressMask)|(uint32(value)<<RegisterPhysicaladdressFieldPhysicaladdressShift))
}

// RegisterTriggerType Activates AES algorithm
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

// SetTrigger Set to enable manual encryption.
func (r *RegisterTriggerType) SetTrigger(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTriggerFieldTriggerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTriggerFieldTriggerMask)
	}
}

// RegisterReleaseType Release control
type RegisterReleaseType uint32

func (r *RegisterReleaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReleaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReleaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReleaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReleaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReleaseFieldReleaseShift = 0
	RegisterReleaseFieldReleaseMask  = 0x1
)

// SetRelease Set to grant SPI1 access to encrypted result.
func (r *RegisterReleaseType) SetRelease(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReleaseFieldReleaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReleaseFieldReleaseMask)
	}
}

// RegisterDestroyType Destroys control
type RegisterDestroyType uint32

func (r *RegisterDestroyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDestroyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDestroyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDestroyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDestroyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDestroyFieldDestroyShift = 0
	RegisterDestroyFieldDestroyMask  = 0x1
)

// SetDestroy Set to destroy encrypted result.
func (r *RegisterDestroyType) SetDestroy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDestroyFieldDestroyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDestroyFieldDestroyMask)
	}
}

// RegisterStateType Status register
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

// GetState Indicates the status of the Manual Encryption block. 0x0 (XTS_AES_IDLE): idle. 0x1 (XTS_AES_BUSY): busy with encryption. 0x2 (XTS_AES_DONE): encryption is completed, but the encrypted result is not accessible to SPI. 0X3 (XTS_AES_RELEASE): encrypted result is accessible to SPI.
func (r *RegisterStateType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldStateMask) >> RegisterStateFieldStateShift)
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

// GetDate Version control register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}
