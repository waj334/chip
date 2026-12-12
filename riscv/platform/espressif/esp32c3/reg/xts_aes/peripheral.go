//go:build riscv && rv32 && rv32imc && esp32c3

package xts_aes

import (
	"unsafe"
	"volatile"
)

var (
	XtsAes = (*_xtsAes)(unsafe.Pointer(uintptr(0x600cc000)))
)

type _xtsAes struct {
	Plainmem        [4]RegisterPlainmemType
	_               [48]byte
	Linesize        RegisterLinesizeType
	Destination     RegisterDestinationType
	Physicaladdress RegisterPhysicaladdressType
	Trigger         RegisterTriggerType
	Release         RegisterReleaseType
	Destroy         RegisterDestroyType
	State           RegisterStateType
	Date            RegisterDateType
}

// RegisterPlainmemType The memory that stores plaintext
type RegisterPlainmemType uint32

func (r *RegisterPlainmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPlainmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPlainmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPlainmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPlainmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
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

// GetLinesize This bit stores the line size parameter. 0: 16Byte, 1: 32Byte.
func (r *RegisterLinesizeType) GetLinesize() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinesizeFieldLinesizeMask) != 0
}

// SetLinesize This bit stores the line size parameter. 0: 16Byte, 1: 32Byte.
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

// GetDestination This bit stores the destination. 0: flash(default). 1: reserved.
func (r *RegisterDestinationType) GetDestination() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDestinationFieldDestinationMask) != 0
}

// SetDestination This bit stores the destination. 0: flash(default). 1: reserved.
func (r *RegisterDestinationType) SetDestination(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDestinationFieldDestinationMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDestinationFieldDestinationMask)
	}
}

// RegisterPhysicaladdressType XTS-AES physical address register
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

// GetPhysicaladdress Those bits stores the physical address. If linesize is 16-byte, the physical address should be aligned of 16 bytes. If linesize is 32-byte, the physical address should be aligned of 32 bytes.
func (r *RegisterPhysicaladdressType) GetPhysicaladdress() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPhysicaladdressFieldPhysicaladdressMask) >> RegisterPhysicaladdressFieldPhysicaladdressShift)
}

// SetPhysicaladdress Those bits stores the physical address. If linesize is 16-byte, the physical address should be aligned of 16 bytes. If linesize is 32-byte, the physical address should be aligned of 32 bytes.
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

// SetTrigger Set this bit to start manual encryption calculation
//
// SetTrigger sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTriggerType) SetTrigger() {
	volatile.StoreUint32((*uint32)(r), RegisterTriggerFieldTriggerMask)
}

// RegisterReleaseType XTS-AES release register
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

// SetRelease Set this bit to release the manual encrypted result, after that the result will be visible to spi
//
// SetRelease sets the field, leaving the other action fields of the register as they are.
func (r *RegisterReleaseType) SetRelease() {
	volatile.StoreUint32((*uint32)(r), RegisterReleaseFieldReleaseMask)
}

// RegisterDestroyType XTS-AES destroy register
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

// SetDestroy Set this bit to destroy XTS-AES result.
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

// GetState Those bits shows XTS-AES status. 0=IDLE, 1=WORK, 2=RELEASE, 3=USE. IDLE means that XTS-AES is idle. WORK means that XTS-AES is busy with calculation. RELEASE means the encrypted result is generated but not visible to mspi. USE means that the encrypted result is visible to mspi.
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

// GetDate Those bits stores the version information of XTS-AES.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Those bits stores the version information of XTS-AES.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
