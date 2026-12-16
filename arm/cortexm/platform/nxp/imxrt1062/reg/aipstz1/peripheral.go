//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package aipstz1

import (
	"unsafe"
	"volatile"
)

var (
	Aipstz1 = (*_aipstz1)(unsafe.Pointer(uintptr(0x4007c000)))
	Aipstz2 = (*_aipstz1)(unsafe.Pointer(uintptr(0x4017c000)))
	Aipstz3 = (*_aipstz1)(unsafe.Pointer(uintptr(0x4027c000)))
	Aipstz4 = (*_aipstz1)(unsafe.Pointer(uintptr(0x4037c000)))
)

type _aipstz1 struct {
	Mpr    RegisterMprType
	_      [60]byte
	Opacr  RegisterOpacrType
	Opacr1 RegisterOpacr1Type
	Opacr2 RegisterOpacr2Type
	Opacr3 RegisterOpacr3Type
	Opacr4 RegisterOpacr4Type
}

// RegisterMprType Master Priviledge Registers
type RegisterMprType uint32

func (r *RegisterMprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMprFieldMprot5Shift = 8
	RegisterMprFieldMprot5Mask  = 0xf00
)

// GetMprot5 Master 5 Priviledge, Buffer, Read, Write Control.
func (r *RegisterMprType) GetMprot5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMprFieldMprot5Mask) >> RegisterMprFieldMprot5Shift)
}

// SetMprot5 Master 5 Priviledge, Buffer, Read, Write Control.
func (r *RegisterMprType) SetMprot5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMprFieldMprot5Mask)|(uint32(value)<<RegisterMprFieldMprot5Shift))
}

const (
	RegisterMprFieldMprot3Shift = 16
	RegisterMprFieldMprot3Mask  = 0xf0000
)

// GetMprot3 Master 3 Priviledge, Buffer, Read, Write Control.
func (r *RegisterMprType) GetMprot3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMprFieldMprot3Mask) >> RegisterMprFieldMprot3Shift)
}

// SetMprot3 Master 3 Priviledge, Buffer, Read, Write Control.
func (r *RegisterMprType) SetMprot3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMprFieldMprot3Mask)|(uint32(value)<<RegisterMprFieldMprot3Shift))
}

const (
	RegisterMprFieldMprot2Shift = 20
	RegisterMprFieldMprot2Mask  = 0xf00000
)

// GetMprot2 Master 2 Priviledge, Buffer, Read, Write Control
func (r *RegisterMprType) GetMprot2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMprFieldMprot2Mask) >> RegisterMprFieldMprot2Shift)
}

// SetMprot2 Master 2 Priviledge, Buffer, Read, Write Control
func (r *RegisterMprType) SetMprot2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMprFieldMprot2Mask)|(uint32(value)<<RegisterMprFieldMprot2Shift))
}

const (
	RegisterMprFieldMprot1Shift = 24
	RegisterMprFieldMprot1Mask  = 0xf000000
)

// GetMprot1 Master 1 Priviledge, Buffer, Read, Write Control
func (r *RegisterMprType) GetMprot1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMprFieldMprot1Mask) >> RegisterMprFieldMprot1Shift)
}

// SetMprot1 Master 1 Priviledge, Buffer, Read, Write Control
func (r *RegisterMprType) SetMprot1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMprFieldMprot1Mask)|(uint32(value)<<RegisterMprFieldMprot1Shift))
}

const (
	RegisterMprFieldMprot0Shift = 28
	RegisterMprFieldMprot0Mask  = 0xf0000000
)

// GetMprot0 Master 0 Priviledge, Buffer, Read, Write Control
func (r *RegisterMprType) GetMprot0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMprFieldMprot0Mask) >> RegisterMprFieldMprot0Shift)
}

// SetMprot0 Master 0 Priviledge, Buffer, Read, Write Control
func (r *RegisterMprType) SetMprot0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMprFieldMprot0Mask)|(uint32(value)<<RegisterMprFieldMprot0Shift))
}

// RegisterOpacrType Off-Platform Peripheral Access Control Registers
type RegisterOpacrType uint32

func (r *RegisterOpacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOpacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOpacrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOpacrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOpacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOpacrFieldOpac7Shift = 0
	RegisterOpacrFieldOpac7Mask  = 0xf
)

// GetOpac7 Off-platform Peripheral Access Control 7
func (r *RegisterOpacrType) GetOpac7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacrFieldOpac7Mask) >> RegisterOpacrFieldOpac7Shift)
}

// SetOpac7 Off-platform Peripheral Access Control 7
func (r *RegisterOpacrType) SetOpac7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacrFieldOpac7Mask)|(uint32(value)<<RegisterOpacrFieldOpac7Shift))
}

const (
	RegisterOpacrFieldOpac6Shift = 4
	RegisterOpacrFieldOpac6Mask  = 0xf0
)

// GetOpac6 Off-platform Peripheral Access Control 6
func (r *RegisterOpacrType) GetOpac6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacrFieldOpac6Mask) >> RegisterOpacrFieldOpac6Shift)
}

// SetOpac6 Off-platform Peripheral Access Control 6
func (r *RegisterOpacrType) SetOpac6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacrFieldOpac6Mask)|(uint32(value)<<RegisterOpacrFieldOpac6Shift))
}

const (
	RegisterOpacrFieldOpac5Shift = 8
	RegisterOpacrFieldOpac5Mask  = 0xf00
)

// GetOpac5 Off-platform Peripheral Access Control 5
func (r *RegisterOpacrType) GetOpac5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacrFieldOpac5Mask) >> RegisterOpacrFieldOpac5Shift)
}

// SetOpac5 Off-platform Peripheral Access Control 5
func (r *RegisterOpacrType) SetOpac5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacrFieldOpac5Mask)|(uint32(value)<<RegisterOpacrFieldOpac5Shift))
}

const (
	RegisterOpacrFieldOpac4Shift = 12
	RegisterOpacrFieldOpac4Mask  = 0xf000
)

// GetOpac4 Off-platform Peripheral Access Control 4
func (r *RegisterOpacrType) GetOpac4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacrFieldOpac4Mask) >> RegisterOpacrFieldOpac4Shift)
}

// SetOpac4 Off-platform Peripheral Access Control 4
func (r *RegisterOpacrType) SetOpac4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacrFieldOpac4Mask)|(uint32(value)<<RegisterOpacrFieldOpac4Shift))
}

const (
	RegisterOpacrFieldOpac3Shift = 16
	RegisterOpacrFieldOpac3Mask  = 0xf0000
)

// GetOpac3 Off-platform Peripheral Access Control 3
func (r *RegisterOpacrType) GetOpac3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacrFieldOpac3Mask) >> RegisterOpacrFieldOpac3Shift)
}

// SetOpac3 Off-platform Peripheral Access Control 3
func (r *RegisterOpacrType) SetOpac3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacrFieldOpac3Mask)|(uint32(value)<<RegisterOpacrFieldOpac3Shift))
}

const (
	RegisterOpacrFieldOpac2Shift = 20
	RegisterOpacrFieldOpac2Mask  = 0xf00000
)

// GetOpac2 Off-platform Peripheral Access Control 2
func (r *RegisterOpacrType) GetOpac2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacrFieldOpac2Mask) >> RegisterOpacrFieldOpac2Shift)
}

// SetOpac2 Off-platform Peripheral Access Control 2
func (r *RegisterOpacrType) SetOpac2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacrFieldOpac2Mask)|(uint32(value)<<RegisterOpacrFieldOpac2Shift))
}

const (
	RegisterOpacrFieldOpac1Shift = 24
	RegisterOpacrFieldOpac1Mask  = 0xf000000
)

// GetOpac1 Off-platform Peripheral Access Control 1
func (r *RegisterOpacrType) GetOpac1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacrFieldOpac1Mask) >> RegisterOpacrFieldOpac1Shift)
}

// SetOpac1 Off-platform Peripheral Access Control 1
func (r *RegisterOpacrType) SetOpac1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacrFieldOpac1Mask)|(uint32(value)<<RegisterOpacrFieldOpac1Shift))
}

const (
	RegisterOpacrFieldOpac0Shift = 28
	RegisterOpacrFieldOpac0Mask  = 0xf0000000
)

// GetOpac0 Off-platform Peripheral Access Control 0
func (r *RegisterOpacrType) GetOpac0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacrFieldOpac0Mask) >> RegisterOpacrFieldOpac0Shift)
}

// SetOpac0 Off-platform Peripheral Access Control 0
func (r *RegisterOpacrType) SetOpac0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacrFieldOpac0Mask)|(uint32(value)<<RegisterOpacrFieldOpac0Shift))
}

// RegisterOpacr1Type Off-Platform Peripheral Access Control Registers
type RegisterOpacr1Type uint32

func (r *RegisterOpacr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOpacr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOpacr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOpacr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOpacr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOpacr1FieldOpac15Shift = 0
	RegisterOpacr1FieldOpac15Mask  = 0xf
)

// GetOpac15 Off-platform Peripheral Access Control 15
func (r *RegisterOpacr1Type) GetOpac15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr1FieldOpac15Mask) >> RegisterOpacr1FieldOpac15Shift)
}

// SetOpac15 Off-platform Peripheral Access Control 15
func (r *RegisterOpacr1Type) SetOpac15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr1FieldOpac15Mask)|(uint32(value)<<RegisterOpacr1FieldOpac15Shift))
}

const (
	RegisterOpacr1FieldOpac14Shift = 4
	RegisterOpacr1FieldOpac14Mask  = 0xf0
)

// GetOpac14 Off-platform Peripheral Access Control 14
func (r *RegisterOpacr1Type) GetOpac14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr1FieldOpac14Mask) >> RegisterOpacr1FieldOpac14Shift)
}

// SetOpac14 Off-platform Peripheral Access Control 14
func (r *RegisterOpacr1Type) SetOpac14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr1FieldOpac14Mask)|(uint32(value)<<RegisterOpacr1FieldOpac14Shift))
}

const (
	RegisterOpacr1FieldOpac13Shift = 8
	RegisterOpacr1FieldOpac13Mask  = 0xf00
)

// GetOpac13 Off-platform Peripheral Access Control 13
func (r *RegisterOpacr1Type) GetOpac13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr1FieldOpac13Mask) >> RegisterOpacr1FieldOpac13Shift)
}

// SetOpac13 Off-platform Peripheral Access Control 13
func (r *RegisterOpacr1Type) SetOpac13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr1FieldOpac13Mask)|(uint32(value)<<RegisterOpacr1FieldOpac13Shift))
}

const (
	RegisterOpacr1FieldOpac12Shift = 12
	RegisterOpacr1FieldOpac12Mask  = 0xf000
)

// GetOpac12 Off-platform Peripheral Access Control 12
func (r *RegisterOpacr1Type) GetOpac12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr1FieldOpac12Mask) >> RegisterOpacr1FieldOpac12Shift)
}

// SetOpac12 Off-platform Peripheral Access Control 12
func (r *RegisterOpacr1Type) SetOpac12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr1FieldOpac12Mask)|(uint32(value)<<RegisterOpacr1FieldOpac12Shift))
}

const (
	RegisterOpacr1FieldOpac11Shift = 16
	RegisterOpacr1FieldOpac11Mask  = 0xf0000
)

// GetOpac11 Off-platform Peripheral Access Control 11
func (r *RegisterOpacr1Type) GetOpac11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr1FieldOpac11Mask) >> RegisterOpacr1FieldOpac11Shift)
}

// SetOpac11 Off-platform Peripheral Access Control 11
func (r *RegisterOpacr1Type) SetOpac11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr1FieldOpac11Mask)|(uint32(value)<<RegisterOpacr1FieldOpac11Shift))
}

const (
	RegisterOpacr1FieldOpac10Shift = 20
	RegisterOpacr1FieldOpac10Mask  = 0xf00000
)

// GetOpac10 Off-platform Peripheral Access Control 10
func (r *RegisterOpacr1Type) GetOpac10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr1FieldOpac10Mask) >> RegisterOpacr1FieldOpac10Shift)
}

// SetOpac10 Off-platform Peripheral Access Control 10
func (r *RegisterOpacr1Type) SetOpac10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr1FieldOpac10Mask)|(uint32(value)<<RegisterOpacr1FieldOpac10Shift))
}

const (
	RegisterOpacr1FieldOpac9Shift = 24
	RegisterOpacr1FieldOpac9Mask  = 0xf000000
)

// GetOpac9 Off-platform Peripheral Access Control 9
func (r *RegisterOpacr1Type) GetOpac9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr1FieldOpac9Mask) >> RegisterOpacr1FieldOpac9Shift)
}

// SetOpac9 Off-platform Peripheral Access Control 9
func (r *RegisterOpacr1Type) SetOpac9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr1FieldOpac9Mask)|(uint32(value)<<RegisterOpacr1FieldOpac9Shift))
}

const (
	RegisterOpacr1FieldOpac8Shift = 28
	RegisterOpacr1FieldOpac8Mask  = 0xf0000000
)

// GetOpac8 Off-platform Peripheral Access Control 8
func (r *RegisterOpacr1Type) GetOpac8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr1FieldOpac8Mask) >> RegisterOpacr1FieldOpac8Shift)
}

// SetOpac8 Off-platform Peripheral Access Control 8
func (r *RegisterOpacr1Type) SetOpac8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr1FieldOpac8Mask)|(uint32(value)<<RegisterOpacr1FieldOpac8Shift))
}

// RegisterOpacr2Type Off-Platform Peripheral Access Control Registers
type RegisterOpacr2Type uint32

func (r *RegisterOpacr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOpacr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOpacr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOpacr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOpacr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOpacr2FieldOpac23Shift = 0
	RegisterOpacr2FieldOpac23Mask  = 0xf
)

// GetOpac23 Off-platform Peripheral Access Control 23
func (r *RegisterOpacr2Type) GetOpac23() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr2FieldOpac23Mask) >> RegisterOpacr2FieldOpac23Shift)
}

// SetOpac23 Off-platform Peripheral Access Control 23
func (r *RegisterOpacr2Type) SetOpac23(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr2FieldOpac23Mask)|(uint32(value)<<RegisterOpacr2FieldOpac23Shift))
}

const (
	RegisterOpacr2FieldOpac22Shift = 4
	RegisterOpacr2FieldOpac22Mask  = 0xf0
)

// GetOpac22 Off-platform Peripheral Access Control 22
func (r *RegisterOpacr2Type) GetOpac22() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr2FieldOpac22Mask) >> RegisterOpacr2FieldOpac22Shift)
}

// SetOpac22 Off-platform Peripheral Access Control 22
func (r *RegisterOpacr2Type) SetOpac22(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr2FieldOpac22Mask)|(uint32(value)<<RegisterOpacr2FieldOpac22Shift))
}

const (
	RegisterOpacr2FieldOpac21Shift = 8
	RegisterOpacr2FieldOpac21Mask  = 0xf00
)

// GetOpac21 Off-platform Peripheral Access Control 21
func (r *RegisterOpacr2Type) GetOpac21() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr2FieldOpac21Mask) >> RegisterOpacr2FieldOpac21Shift)
}

// SetOpac21 Off-platform Peripheral Access Control 21
func (r *RegisterOpacr2Type) SetOpac21(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr2FieldOpac21Mask)|(uint32(value)<<RegisterOpacr2FieldOpac21Shift))
}

const (
	RegisterOpacr2FieldOpac20Shift = 12
	RegisterOpacr2FieldOpac20Mask  = 0xf000
)

// GetOpac20 Off-platform Peripheral Access Control 20
func (r *RegisterOpacr2Type) GetOpac20() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr2FieldOpac20Mask) >> RegisterOpacr2FieldOpac20Shift)
}

// SetOpac20 Off-platform Peripheral Access Control 20
func (r *RegisterOpacr2Type) SetOpac20(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr2FieldOpac20Mask)|(uint32(value)<<RegisterOpacr2FieldOpac20Shift))
}

const (
	RegisterOpacr2FieldOpac19Shift = 16
	RegisterOpacr2FieldOpac19Mask  = 0xf0000
)

// GetOpac19 Off-platform Peripheral Access Control 19
func (r *RegisterOpacr2Type) GetOpac19() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr2FieldOpac19Mask) >> RegisterOpacr2FieldOpac19Shift)
}

// SetOpac19 Off-platform Peripheral Access Control 19
func (r *RegisterOpacr2Type) SetOpac19(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr2FieldOpac19Mask)|(uint32(value)<<RegisterOpacr2FieldOpac19Shift))
}

const (
	RegisterOpacr2FieldOpac18Shift = 20
	RegisterOpacr2FieldOpac18Mask  = 0xf00000
)

// GetOpac18 Off-platform Peripheral Access Control 18
func (r *RegisterOpacr2Type) GetOpac18() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr2FieldOpac18Mask) >> RegisterOpacr2FieldOpac18Shift)
}

// SetOpac18 Off-platform Peripheral Access Control 18
func (r *RegisterOpacr2Type) SetOpac18(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr2FieldOpac18Mask)|(uint32(value)<<RegisterOpacr2FieldOpac18Shift))
}

const (
	RegisterOpacr2FieldOpac17Shift = 24
	RegisterOpacr2FieldOpac17Mask  = 0xf000000
)

// GetOpac17 Off-platform Peripheral Access Control 17
func (r *RegisterOpacr2Type) GetOpac17() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr2FieldOpac17Mask) >> RegisterOpacr2FieldOpac17Shift)
}

// SetOpac17 Off-platform Peripheral Access Control 17
func (r *RegisterOpacr2Type) SetOpac17(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr2FieldOpac17Mask)|(uint32(value)<<RegisterOpacr2FieldOpac17Shift))
}

const (
	RegisterOpacr2FieldOpac16Shift = 28
	RegisterOpacr2FieldOpac16Mask  = 0xf0000000
)

// GetOpac16 Off-platform Peripheral Access Control 16
func (r *RegisterOpacr2Type) GetOpac16() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr2FieldOpac16Mask) >> RegisterOpacr2FieldOpac16Shift)
}

// SetOpac16 Off-platform Peripheral Access Control 16
func (r *RegisterOpacr2Type) SetOpac16(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr2FieldOpac16Mask)|(uint32(value)<<RegisterOpacr2FieldOpac16Shift))
}

// RegisterOpacr3Type Off-Platform Peripheral Access Control Registers
type RegisterOpacr3Type uint32

func (r *RegisterOpacr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOpacr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOpacr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOpacr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOpacr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOpacr3FieldOpac31Shift = 0
	RegisterOpacr3FieldOpac31Mask  = 0xf
)

// GetOpac31 Off-platform Peripheral Access Control 31
func (r *RegisterOpacr3Type) GetOpac31() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr3FieldOpac31Mask) >> RegisterOpacr3FieldOpac31Shift)
}

// SetOpac31 Off-platform Peripheral Access Control 31
func (r *RegisterOpacr3Type) SetOpac31(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr3FieldOpac31Mask)|(uint32(value)<<RegisterOpacr3FieldOpac31Shift))
}

const (
	RegisterOpacr3FieldOpac30Shift = 4
	RegisterOpacr3FieldOpac30Mask  = 0xf0
)

// GetOpac30 Off-platform Peripheral Access Control 30
func (r *RegisterOpacr3Type) GetOpac30() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr3FieldOpac30Mask) >> RegisterOpacr3FieldOpac30Shift)
}

// SetOpac30 Off-platform Peripheral Access Control 30
func (r *RegisterOpacr3Type) SetOpac30(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr3FieldOpac30Mask)|(uint32(value)<<RegisterOpacr3FieldOpac30Shift))
}

const (
	RegisterOpacr3FieldOpac29Shift = 8
	RegisterOpacr3FieldOpac29Mask  = 0xf00
)

// GetOpac29 Off-platform Peripheral Access Control 29
func (r *RegisterOpacr3Type) GetOpac29() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr3FieldOpac29Mask) >> RegisterOpacr3FieldOpac29Shift)
}

// SetOpac29 Off-platform Peripheral Access Control 29
func (r *RegisterOpacr3Type) SetOpac29(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr3FieldOpac29Mask)|(uint32(value)<<RegisterOpacr3FieldOpac29Shift))
}

const (
	RegisterOpacr3FieldOpac28Shift = 12
	RegisterOpacr3FieldOpac28Mask  = 0xf000
)

// GetOpac28 Off-platform Peripheral Access Control 28
func (r *RegisterOpacr3Type) GetOpac28() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr3FieldOpac28Mask) >> RegisterOpacr3FieldOpac28Shift)
}

// SetOpac28 Off-platform Peripheral Access Control 28
func (r *RegisterOpacr3Type) SetOpac28(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr3FieldOpac28Mask)|(uint32(value)<<RegisterOpacr3FieldOpac28Shift))
}

const (
	RegisterOpacr3FieldOpac27Shift = 16
	RegisterOpacr3FieldOpac27Mask  = 0xf0000
)

// GetOpac27 Off-platform Peripheral Access Control 27
func (r *RegisterOpacr3Type) GetOpac27() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr3FieldOpac27Mask) >> RegisterOpacr3FieldOpac27Shift)
}

// SetOpac27 Off-platform Peripheral Access Control 27
func (r *RegisterOpacr3Type) SetOpac27(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr3FieldOpac27Mask)|(uint32(value)<<RegisterOpacr3FieldOpac27Shift))
}

const (
	RegisterOpacr3FieldOpac26Shift = 20
	RegisterOpacr3FieldOpac26Mask  = 0xf00000
)

// GetOpac26 Off-platform Peripheral Access Control 26
func (r *RegisterOpacr3Type) GetOpac26() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr3FieldOpac26Mask) >> RegisterOpacr3FieldOpac26Shift)
}

// SetOpac26 Off-platform Peripheral Access Control 26
func (r *RegisterOpacr3Type) SetOpac26(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr3FieldOpac26Mask)|(uint32(value)<<RegisterOpacr3FieldOpac26Shift))
}

const (
	RegisterOpacr3FieldOpac25Shift = 24
	RegisterOpacr3FieldOpac25Mask  = 0xf000000
)

// GetOpac25 Off-platform Peripheral Access Control 25
func (r *RegisterOpacr3Type) GetOpac25() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr3FieldOpac25Mask) >> RegisterOpacr3FieldOpac25Shift)
}

// SetOpac25 Off-platform Peripheral Access Control 25
func (r *RegisterOpacr3Type) SetOpac25(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr3FieldOpac25Mask)|(uint32(value)<<RegisterOpacr3FieldOpac25Shift))
}

const (
	RegisterOpacr3FieldOpac24Shift = 28
	RegisterOpacr3FieldOpac24Mask  = 0xf0000000
)

// GetOpac24 Off-platform Peripheral Access Control 24
func (r *RegisterOpacr3Type) GetOpac24() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr3FieldOpac24Mask) >> RegisterOpacr3FieldOpac24Shift)
}

// SetOpac24 Off-platform Peripheral Access Control 24
func (r *RegisterOpacr3Type) SetOpac24(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr3FieldOpac24Mask)|(uint32(value)<<RegisterOpacr3FieldOpac24Shift))
}

// RegisterOpacr4Type Off-Platform Peripheral Access Control Registers
type RegisterOpacr4Type uint32

func (r *RegisterOpacr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOpacr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOpacr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOpacr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOpacr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOpacr4FieldOpac33Shift = 24
	RegisterOpacr4FieldOpac33Mask  = 0xf000000
)

// GetOpac33 Off-platform Peripheral Access Control 33
func (r *RegisterOpacr4Type) GetOpac33() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr4FieldOpac33Mask) >> RegisterOpacr4FieldOpac33Shift)
}

// SetOpac33 Off-platform Peripheral Access Control 33
func (r *RegisterOpacr4Type) SetOpac33(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr4FieldOpac33Mask)|(uint32(value)<<RegisterOpacr4FieldOpac33Shift))
}

const (
	RegisterOpacr4FieldOpac32Shift = 28
	RegisterOpacr4FieldOpac32Mask  = 0xf0000000
)

// GetOpac32 Off-platform Peripheral Access Control 32
func (r *RegisterOpacr4Type) GetOpac32() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOpacr4FieldOpac32Mask) >> RegisterOpacr4FieldOpac32Shift)
}

// SetOpac32 Off-platform Peripheral Access Control 32
func (r *RegisterOpacr4Type) SetOpac32(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpacr4FieldOpac32Mask)|(uint32(value)<<RegisterOpacr4FieldOpac32Shift))
}
