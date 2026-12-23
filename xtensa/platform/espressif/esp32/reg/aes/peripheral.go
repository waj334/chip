//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package aes

import (
	"unsafe"
	"volatile"
)

var (
	Aes = (*_aes)(unsafe.Pointer(uintptr(0x3ff01000)))
)

type _aes struct {
	Start  RegisterStartType
	Idle   RegisterIdleType
	Mode   RegisterModeType
	_      [4]byte
	Key    [8]RegisterKeyType
	Text   [4]RegisterTextType
	Endian RegisterEndianType
}

type RegisterStartType uint32

func (r *RegisterStartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStartFieldStartShift = 0
	RegisterStartFieldStartMask  = 0x1
)

// SetStart Write 1 to start the AES operation.
func (r *RegisterStartType) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStartFieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStartFieldStartMask)
	}
}

type RegisterIdleType uint32

func (r *RegisterIdleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdleFieldIdleShift = 0
	RegisterIdleFieldIdleMask  = 0x1
)

// GetIdle AES Idle register. Reads ’zero’ while the AES Accelerator is busy processing; reads ’one’ otherwise.
func (r *RegisterIdleType) GetIdle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdleFieldIdleMask) != 0
}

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
	RegisterModeFieldModeMask  = 0xff
)

// GetMode Selects the AES accelerator mode of operation. See Table 22-1 for details.
func (r *RegisterModeType) GetMode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode Selects the AES accelerator mode of operation. See Table 22-1 for details.
func (r *RegisterModeType) SetMode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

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
	RegisterKeyFieldKeyMask  = 0xff
)

// GetKey AES key material register.
func (r *RegisterKeyType) GetKey() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKeyFieldKeyMask) >> RegisterKeyFieldKeyShift)
}

// SetKey AES key material register.
func (r *RegisterKeyType) SetKey(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKeyFieldKeyMask)|(uint32(value)<<RegisterKeyFieldKeyShift))
}

type RegisterTextType uint32

func (r *RegisterTextType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextFieldTextShift = 0
	RegisterTextFieldTextMask  = 0xff
)

// GetText Plaintext and ciphertext register.
func (r *RegisterTextType) GetText() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTextFieldTextMask) >> RegisterTextFieldTextShift)
}

// SetText Plaintext and ciphertext register.
func (r *RegisterTextType) SetText(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextFieldTextMask)|(uint32(value)<<RegisterTextFieldTextShift))
}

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
	RegisterEndianFieldEndianMask  = 0x3
)

// GetEndian Endianness selection register. See Table 22-2 for details.
func (r *RegisterEndianType) GetEndian() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndianFieldEndianMask) >> RegisterEndianFieldEndianShift)
}

// SetEndian Endianness selection register. See Table 22-2 for details.
func (r *RegisterEndianType) SetEndian(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndianFieldEndianMask)|(uint32(value)<<RegisterEndianFieldEndianShift))
}
