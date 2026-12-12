//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package xts_aes

import (
	"unsafe"
	"volatile"
)

var (
	XtsAes = (*_xtsAes)(unsafe.Pointer(uintptr(0x600cc000)))
)

type _xtsAes struct {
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

// GetPlain Stores the nth 32-bit piece of plaintext.
func (r *RegisterPlainType) GetPlain() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPlainFieldPlainMask) >> RegisterPlainFieldPlainShift)
}

// SetPlain Stores the nth 32-bit piece of plaintext.
func (r *RegisterPlainType) SetPlain(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlainFieldPlainMask)|(uint32(value)<<RegisterPlainFieldPlainShift))
}

// RegisterLinesizeType XTS-AES line-size register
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
	RegisterLinesizeFieldLinesizeMask  = 0x1
)

// GetLinesize Configures the data size of one encryption.
func (r *RegisterLinesizeType) GetLinesize() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinesizeFieldLinesizeMask) != 0
}

// SetLinesize Configures the data size of one encryption.
func (r *RegisterLinesizeType) SetLinesize(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLinesizeFieldLinesizeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLinesizeFieldLinesizeMask)
	}
}

// RegisterDestinationType XTS-AES destination register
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

// GetDestination Configures the type of the external memory. Currently, it must be set to 0, as the Manual Encryption block only supports flash encryption. Errors may occurs if users write 1. 0:flash. 1: external RAM.
func (r *RegisterDestinationType) GetDestination() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDestinationFieldDestinationMask) != 0
}

// SetDestination Configures the type of the external memory. Currently, it must be set to 0, as the Manual Encryption block only supports flash encryption. Errors may occurs if users write 1. 0:flash. 1: external RAM.
func (r *RegisterDestinationType) SetDestination(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDestinationFieldDestinationMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDestinationFieldDestinationMask)
	}
}

// RegisterPhysicaladdressType physical address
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

// GetPhysicaladdress Those bits stores the physical address. If linesize is 16-byte, the physical address should be aligned of 16 bytes. If linesize is 32-byte, the physical address should be aligned of 32 bytes. If linesize is 64-byte, the physical address should be aligned of 64 bytes.
func (r *RegisterPhysicaladdressType) GetPhysicaladdress() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPhysicaladdressFieldPhysicaladdressMask) >> RegisterPhysicaladdressFieldPhysicaladdressShift)
}

// SetPhysicaladdress Those bits stores the physical address. If linesize is 16-byte, the physical address should be aligned of 16 bytes. If linesize is 32-byte, the physical address should be aligned of 32 bytes. If linesize is 64-byte, the physical address should be aligned of 64 bytes.
func (r *RegisterPhysicaladdressType) SetPhysicaladdress(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPhysicaladdressFieldPhysicaladdressMask)|(uint32(value)<<RegisterPhysicaladdressFieldPhysicaladdressShift))
}

// RegisterTriggerType XTS-AES trigger register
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

// SetTrigger Write 1 to activate manual encryption.
//
// SetTrigger sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTriggerType) SetTrigger() {
	volatile.StoreUint32((*uint32)(r), RegisterTriggerFieldTriggerMask)
}

// RegisterReleaseType XTS-AES release control register
type RegisterReleaseType uint32

func (r *RegisterReleaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReleaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterReleaseType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterReleaseType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterReleaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReleaseFieldReleaseShift = 0
	RegisterReleaseFieldReleaseMask  = 0x1
)

// SetRelease Write 1 to grant SPI1 access to encrypted result.
//
// SetRelease sets the field, leaving the other action fields of the register as they are.
func (r *RegisterReleaseType) SetRelease() {
	volatile.StoreUint32((*uint32)(r), RegisterReleaseFieldReleaseMask)
}

// RegisterDestroyType XTS-AES destroy control register
type RegisterDestroyType uint32

func (r *RegisterDestroyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDestroyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDestroyType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDestroyType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDestroyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDestroyFieldDestroyShift = 0
	RegisterDestroyFieldDestroyMask  = 0x1
)

// SetDestroy Write 1 to destroy encrypted result.
//
// SetDestroy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterDestroyType) SetDestroy() {
	volatile.StoreUint32((*uint32)(r), RegisterDestroyFieldDestroyMask)
}

// RegisterStateType XTS-AES status register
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

// GetState Those bits indicates the status of the Manual Encryption block. 0X0 (XTS_AES_IDLE): idle. 0X1 (XTS_AES_BUSY): busy with encryption. 0X2 (XTS_AES_DONE): encryption is completed, but the encrypted result is not accessible to SPI. 0X3 (XTS_AES_AVAILABLE) encrypted result is accessible and available to SPI.
func (r *RegisterStateType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldStateMask) >> RegisterStateFieldStateShift)
}

// RegisterDateType XTS-AES version control register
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

// GetDate Manual Encryption block version information.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Manual Encryption block version information.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
