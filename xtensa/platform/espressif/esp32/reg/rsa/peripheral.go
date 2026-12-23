//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package rsa

import (
	"unsafe"
	"volatile"
)

var (
	Rsa = (*_rsa)(unsafe.Pointer(uintptr(0x3ff02000)))
)

type _rsa struct {
	Mmem        [32]RegisterMmemType
	_           [384]byte
	Zmem        [32]RegisterZmemType
	_           [384]byte
	Ymem        [32]RegisterYmemType
	_           [384]byte
	Xmem        [32]RegisterXmemType
	_           [384]byte
	Mprime      RegisterMprimeType
	Modexpmode  RegisterModexpmodeType
	Modexpstart RegisterModexpstartType
	Multmode    RegisterMultmodeType
	Multstart   RegisterMultstartType
	Interrupt   RegisterInterruptType
	Clean       RegisterCleanType
}

// RegisterMmemType Represents M
type RegisterMmemType uint32

func (r *RegisterMmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterZmemType Represents Z
type RegisterZmemType uint32

func (r *RegisterZmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterZmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterZmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterZmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterZmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterYmemType Represents Y
type RegisterYmemType uint32

func (r *RegisterYmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterYmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterYmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterYmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterYmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterXmemType Represents X
type RegisterXmemType uint32

func (r *RegisterXmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMprimeType uint32

func (r *RegisterMprimeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMprimeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMprimeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMprimeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMprimeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMprimeFieldMprimeShift = 0
	RegisterMprimeFieldMprimeMask  = 0xff
)

// GetMprime This register contains M’.
func (r *RegisterMprimeType) GetMprime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMprimeFieldMprimeMask) >> RegisterMprimeFieldMprimeShift)
}

// SetMprime This register contains M’.
func (r *RegisterMprimeType) SetMprime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMprimeFieldMprimeMask)|(uint32(value)<<RegisterMprimeFieldMprimeShift))
}

type RegisterModexpmodeType uint32

func (r *RegisterModexpmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModexpmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModexpmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModexpmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModexpmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterModexpmodeFieldModexpmodeShift = 0
	RegisterModexpmodeFieldModexpmodeMask  = 0x7
)

// GetModexpmode This register contains the mode of modular exponentiation.
func (r *RegisterModexpmodeType) GetModexpmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModexpmodeFieldModexpmodeMask) >> RegisterModexpmodeFieldModexpmodeShift)
}

// SetModexpmode This register contains the mode of modular exponentiation.
func (r *RegisterModexpmodeType) SetModexpmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModexpmodeFieldModexpmodeMask)|(uint32(value)<<RegisterModexpmodeFieldModexpmodeShift))
}

type RegisterModexpstartType uint32

func (r *RegisterModexpstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModexpstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModexpstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModexpstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModexpstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterModexpstartFieldModexpstartShift = 0
	RegisterModexpstartFieldModexpstartMask  = 0x1
)

// SetModexpstart Write 1 to start modular exponentiation.
func (r *RegisterModexpstartType) SetModexpstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModexpstartFieldModexpstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModexpstartFieldModexpstartMask)
	}
}

type RegisterMultmodeType uint32

func (r *RegisterMultmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMultmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMultmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMultmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMultmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMultmodeFieldMultmodeShift = 0
	RegisterMultmodeFieldMultmodeMask  = 0xf
)

// GetMultmode This register contains the mode of modular multiplication and multiplication.
func (r *RegisterMultmodeType) GetMultmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMultmodeFieldMultmodeMask) >> RegisterMultmodeFieldMultmodeShift)
}

// SetMultmode This register contains the mode of modular multiplication and multiplication.
func (r *RegisterMultmodeType) SetMultmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMultmodeFieldMultmodeMask)|(uint32(value)<<RegisterMultmodeFieldMultmodeShift))
}

type RegisterMultstartType uint32

func (r *RegisterMultstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMultstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMultstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMultstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMultstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMultstartFieldMultstartShift = 0
	RegisterMultstartFieldMultstartMask  = 0x1
)

// SetMultstart Write 1 to start modular multiplication or multiplication.
func (r *RegisterMultstartType) SetMultstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMultstartFieldMultstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMultstartFieldMultstartMask)
	}
}

type RegisterInterruptType uint32

func (r *RegisterInterruptType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterruptType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterruptType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterruptType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterruptType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterruptFieldInterruptShift = 0
	RegisterInterruptFieldInterruptMask  = 0x1
)

// GetInterrupt RSA interrupt status register. Will read 1 once an operation has completed.
func (r *RegisterInterruptType) GetInterrupt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterruptFieldInterruptMask) != 0
}

// SetInterrupt RSA interrupt status register. Will read 1 once an operation has completed.
func (r *RegisterInterruptType) SetInterrupt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterruptFieldInterruptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterruptFieldInterruptMask)
	}
}

type RegisterCleanType uint32

func (r *RegisterCleanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCleanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCleanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCleanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCleanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCleanFieldCleanShift = 0
	RegisterCleanFieldCleanMask  = 0x1
)

// GetClean This bit will read 1 once the memory initialization is completed.
func (r *RegisterCleanType) GetClean() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCleanFieldCleanMask) != 0
}
