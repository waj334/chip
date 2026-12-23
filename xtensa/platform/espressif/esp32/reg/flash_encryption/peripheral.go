//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package flash_encryption

import (
	"unsafe"
	"volatile"
)

var (
	FlashEncryption = (*_flashEncryption)(unsafe.Pointer(uintptr(0x3ff46000)))
)

type _flashEncryption struct {
	Buffer  [8]RegisterBufferType
	Start   RegisterStartType
	Address RegisterAddressType
	Done    RegisterDoneType
}

type RegisterBufferType uint32

func (r *RegisterBufferType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBufferType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBufferType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBufferType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBufferType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBufferFieldBufferShift = 0
	RegisterBufferFieldBufferMask  = 0xff
)

// SetBuffer Data buffers for encryption.
func (r *RegisterBufferType) SetBuffer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBufferFieldBufferMask)|(uint32(value)<<RegisterBufferFieldBufferShift))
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
	RegisterStartFieldFlashstartShift = 0
	RegisterStartFieldFlashstartMask  = 0xff
)

// SetFlashstart Set this bit to start encryption operation on data buffer.
func (r *RegisterStartType) SetFlashstart(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStartFieldFlashstartMask)|(uint32(value)<<RegisterStartFieldFlashstartShift))
}

type RegisterAddressType uint32

func (r *RegisterAddressType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddressType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddressType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddressType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddressType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddressFieldAddressShift = 0
	RegisterAddressFieldAddressMask  = 0xff
)

// SetAddress The physical address on the off-chip flash must be 8-word boundary aligned.
func (r *RegisterAddressType) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddressFieldAddressMask)|(uint32(value)<<RegisterAddressFieldAddressShift))
}

type RegisterDoneType uint32

func (r *RegisterDoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoneFieldFlashdoneShift = 0
	RegisterDoneFieldFlashdoneMask  = 0x1
)

// GetFlashdone Set this bit when encryption operation is complete.
func (r *RegisterDoneType) GetFlashdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldFlashdoneMask) != 0
}
