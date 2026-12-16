//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package gpio1

import (
	"unsafe"
	"volatile"
)

var (
	Gpio1 = (*_gpio1)(unsafe.Pointer(uintptr(0x401b8000)))
	Gpio2 = (*_gpio1)(unsafe.Pointer(uintptr(0x401bc000)))
	Gpio3 = (*_gpio1)(unsafe.Pointer(uintptr(0x401c0000)))
	Gpio4 = (*_gpio1)(unsafe.Pointer(uintptr(0x401c4000)))
	Gpio5 = (*_gpio1)(unsafe.Pointer(uintptr(0x400c0000)))
	Gpio6 = (*_gpio1)(unsafe.Pointer(uintptr(0x42000000)))
	Gpio7 = (*_gpio1)(unsafe.Pointer(uintptr(0x42004000)))
	Gpio8 = (*_gpio1)(unsafe.Pointer(uintptr(0x42008000)))
	Gpio9 = (*_gpio1)(unsafe.Pointer(uintptr(0x4200c000)))

	Instances = [9]*_gpio1{
		Gpio1,
		Gpio2,
		Gpio3,
		Gpio4,
		Gpio5,
		Gpio6,
		Gpio7,
		Gpio8,
		Gpio9,
	}
)

type _gpio1 struct {
	Dr       RegisterDrType
	Gdir     RegisterGdirType
	Psr      RegisterPsrType
	Icr1     RegisterIcr1Type
	Icr2     RegisterIcr2Type
	Imr      RegisterImrType
	Isr      RegisterIsrType
	Edgesel  RegisterEdgeselType
	_        [100]byte
	Drset    RegisterDrsetType
	Drclear  RegisterDrclearType
	Drtoggle RegisterDrtoggleType
}

// RegisterDrType GPIO data register
type RegisterDrType uint32

func (r *RegisterDrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDrFieldDrShift = 0
	RegisterDrFieldDrMask  = 0xffffffff
)

// GetDr DR
func (r *RegisterDrType) GetDr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDrFieldDrMask) >> RegisterDrFieldDrShift)
}

// SetDr DR
func (r *RegisterDrType) SetDr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDrFieldDrMask)|(uint32(value)<<RegisterDrFieldDrShift))
}

// RegisterGdirType GPIO direction register
type RegisterGdirType uint32

func (r *RegisterGdirType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGdirType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGdirType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGdirType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGdirType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGdirFieldGdirShift = 0
	RegisterGdirFieldGdirMask  = 0xffffffff
)

// GetGdir GDIR
func (r *RegisterGdirType) GetGdir() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGdirFieldGdirMask) >> RegisterGdirFieldGdirShift)
}

// SetGdir GDIR
func (r *RegisterGdirType) SetGdir(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGdirFieldGdirMask)|(uint32(value)<<RegisterGdirFieldGdirShift))
}

// RegisterPsrType GPIO pad status register
type RegisterPsrType uint32

func (r *RegisterPsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsrFieldPsrShift = 0
	RegisterPsrFieldPsrMask  = 0xffffffff
)

// GetPsr PSR
func (r *RegisterPsrType) GetPsr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldPsrMask) >> RegisterPsrFieldPsrShift)
}

// RegisterIcr1Type GPIO interrupt configuration register1
type RegisterIcr1Type uint32

func (r *RegisterIcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcr1FieldIcr0EnumType uint8

const (
	// RegisterIcr1FieldIcr0EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr0EnumLow_level RegisterIcr1FieldIcr0EnumType = 0x0

	// RegisterIcr1FieldIcr0EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr0EnumHigh_level RegisterIcr1FieldIcr0EnumType = 0x1

	// RegisterIcr1FieldIcr0EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr0EnumRising_edge RegisterIcr1FieldIcr0EnumType = 0x2

	// RegisterIcr1FieldIcr0EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr0EnumFalling_edge RegisterIcr1FieldIcr0EnumType = 0x3

	RegisterIcr1FieldIcr0Shift = 0
	RegisterIcr1FieldIcr0Mask  = 0x3
)

// GetIcr0 ICR0
func (r *RegisterIcr1Type) GetIcr0() RegisterIcr1FieldIcr0EnumType {
	return RegisterIcr1FieldIcr0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr0Mask) >> RegisterIcr1FieldIcr0Shift)
}

// SetIcr0 ICR0
func (r *RegisterIcr1Type) SetIcr0(value RegisterIcr1FieldIcr0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr0Mask)|(uint32(value)<<RegisterIcr1FieldIcr0Shift))
}

type RegisterIcr1FieldIcr1EnumType uint8

const (
	// RegisterIcr1FieldIcr1EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr1EnumLow_level RegisterIcr1FieldIcr1EnumType = 0x0

	// RegisterIcr1FieldIcr1EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr1EnumHigh_level RegisterIcr1FieldIcr1EnumType = 0x1

	// RegisterIcr1FieldIcr1EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr1EnumRising_edge RegisterIcr1FieldIcr1EnumType = 0x2

	// RegisterIcr1FieldIcr1EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr1EnumFalling_edge RegisterIcr1FieldIcr1EnumType = 0x3

	RegisterIcr1FieldIcr1Shift = 2
	RegisterIcr1FieldIcr1Mask  = 0xc
)

// GetIcr1 ICR1
func (r *RegisterIcr1Type) GetIcr1() RegisterIcr1FieldIcr1EnumType {
	return RegisterIcr1FieldIcr1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr1Mask) >> RegisterIcr1FieldIcr1Shift)
}

// SetIcr1 ICR1
func (r *RegisterIcr1Type) SetIcr1(value RegisterIcr1FieldIcr1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr1Mask)|(uint32(value)<<RegisterIcr1FieldIcr1Shift))
}

type RegisterIcr1FieldIcr2EnumType uint8

const (
	// RegisterIcr1FieldIcr2EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr2EnumLow_level RegisterIcr1FieldIcr2EnumType = 0x0

	// RegisterIcr1FieldIcr2EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr2EnumHigh_level RegisterIcr1FieldIcr2EnumType = 0x1

	// RegisterIcr1FieldIcr2EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr2EnumRising_edge RegisterIcr1FieldIcr2EnumType = 0x2

	// RegisterIcr1FieldIcr2EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr2EnumFalling_edge RegisterIcr1FieldIcr2EnumType = 0x3

	RegisterIcr1FieldIcr2Shift = 4
	RegisterIcr1FieldIcr2Mask  = 0x30
)

// GetIcr2 ICR2
func (r *RegisterIcr1Type) GetIcr2() RegisterIcr1FieldIcr2EnumType {
	return RegisterIcr1FieldIcr2EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr2Mask) >> RegisterIcr1FieldIcr2Shift)
}

// SetIcr2 ICR2
func (r *RegisterIcr1Type) SetIcr2(value RegisterIcr1FieldIcr2EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr2Mask)|(uint32(value)<<RegisterIcr1FieldIcr2Shift))
}

type RegisterIcr1FieldIcr3EnumType uint8

const (
	// RegisterIcr1FieldIcr3EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr3EnumLow_level RegisterIcr1FieldIcr3EnumType = 0x0

	// RegisterIcr1FieldIcr3EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr3EnumHigh_level RegisterIcr1FieldIcr3EnumType = 0x1

	// RegisterIcr1FieldIcr3EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr3EnumRising_edge RegisterIcr1FieldIcr3EnumType = 0x2

	// RegisterIcr1FieldIcr3EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr3EnumFalling_edge RegisterIcr1FieldIcr3EnumType = 0x3

	RegisterIcr1FieldIcr3Shift = 6
	RegisterIcr1FieldIcr3Mask  = 0xc0
)

// GetIcr3 ICR3
func (r *RegisterIcr1Type) GetIcr3() RegisterIcr1FieldIcr3EnumType {
	return RegisterIcr1FieldIcr3EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr3Mask) >> RegisterIcr1FieldIcr3Shift)
}

// SetIcr3 ICR3
func (r *RegisterIcr1Type) SetIcr3(value RegisterIcr1FieldIcr3EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr3Mask)|(uint32(value)<<RegisterIcr1FieldIcr3Shift))
}

type RegisterIcr1FieldIcr4EnumType uint8

const (
	// RegisterIcr1FieldIcr4EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr4EnumLow_level RegisterIcr1FieldIcr4EnumType = 0x0

	// RegisterIcr1FieldIcr4EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr4EnumHigh_level RegisterIcr1FieldIcr4EnumType = 0x1

	// RegisterIcr1FieldIcr4EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr4EnumRising_edge RegisterIcr1FieldIcr4EnumType = 0x2

	// RegisterIcr1FieldIcr4EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr4EnumFalling_edge RegisterIcr1FieldIcr4EnumType = 0x3

	RegisterIcr1FieldIcr4Shift = 8
	RegisterIcr1FieldIcr4Mask  = 0x300
)

// GetIcr4 ICR4
func (r *RegisterIcr1Type) GetIcr4() RegisterIcr1FieldIcr4EnumType {
	return RegisterIcr1FieldIcr4EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr4Mask) >> RegisterIcr1FieldIcr4Shift)
}

// SetIcr4 ICR4
func (r *RegisterIcr1Type) SetIcr4(value RegisterIcr1FieldIcr4EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr4Mask)|(uint32(value)<<RegisterIcr1FieldIcr4Shift))
}

type RegisterIcr1FieldIcr5EnumType uint8

const (
	// RegisterIcr1FieldIcr5EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr5EnumLow_level RegisterIcr1FieldIcr5EnumType = 0x0

	// RegisterIcr1FieldIcr5EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr5EnumHigh_level RegisterIcr1FieldIcr5EnumType = 0x1

	// RegisterIcr1FieldIcr5EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr5EnumRising_edge RegisterIcr1FieldIcr5EnumType = 0x2

	// RegisterIcr1FieldIcr5EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr5EnumFalling_edge RegisterIcr1FieldIcr5EnumType = 0x3

	RegisterIcr1FieldIcr5Shift = 10
	RegisterIcr1FieldIcr5Mask  = 0xc00
)

// GetIcr5 ICR5
func (r *RegisterIcr1Type) GetIcr5() RegisterIcr1FieldIcr5EnumType {
	return RegisterIcr1FieldIcr5EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr5Mask) >> RegisterIcr1FieldIcr5Shift)
}

// SetIcr5 ICR5
func (r *RegisterIcr1Type) SetIcr5(value RegisterIcr1FieldIcr5EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr5Mask)|(uint32(value)<<RegisterIcr1FieldIcr5Shift))
}

type RegisterIcr1FieldIcr6EnumType uint8

const (
	// RegisterIcr1FieldIcr6EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr6EnumLow_level RegisterIcr1FieldIcr6EnumType = 0x0

	// RegisterIcr1FieldIcr6EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr6EnumHigh_level RegisterIcr1FieldIcr6EnumType = 0x1

	// RegisterIcr1FieldIcr6EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr6EnumRising_edge RegisterIcr1FieldIcr6EnumType = 0x2

	// RegisterIcr1FieldIcr6EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr6EnumFalling_edge RegisterIcr1FieldIcr6EnumType = 0x3

	RegisterIcr1FieldIcr6Shift = 12
	RegisterIcr1FieldIcr6Mask  = 0x3000
)

// GetIcr6 ICR6
func (r *RegisterIcr1Type) GetIcr6() RegisterIcr1FieldIcr6EnumType {
	return RegisterIcr1FieldIcr6EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr6Mask) >> RegisterIcr1FieldIcr6Shift)
}

// SetIcr6 ICR6
func (r *RegisterIcr1Type) SetIcr6(value RegisterIcr1FieldIcr6EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr6Mask)|(uint32(value)<<RegisterIcr1FieldIcr6Shift))
}

type RegisterIcr1FieldIcr7EnumType uint8

const (
	// RegisterIcr1FieldIcr7EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr7EnumLow_level RegisterIcr1FieldIcr7EnumType = 0x0

	// RegisterIcr1FieldIcr7EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr7EnumHigh_level RegisterIcr1FieldIcr7EnumType = 0x1

	// RegisterIcr1FieldIcr7EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr7EnumRising_edge RegisterIcr1FieldIcr7EnumType = 0x2

	// RegisterIcr1FieldIcr7EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr7EnumFalling_edge RegisterIcr1FieldIcr7EnumType = 0x3

	RegisterIcr1FieldIcr7Shift = 14
	RegisterIcr1FieldIcr7Mask  = 0xc000
)

// GetIcr7 ICR7
func (r *RegisterIcr1Type) GetIcr7() RegisterIcr1FieldIcr7EnumType {
	return RegisterIcr1FieldIcr7EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr7Mask) >> RegisterIcr1FieldIcr7Shift)
}

// SetIcr7 ICR7
func (r *RegisterIcr1Type) SetIcr7(value RegisterIcr1FieldIcr7EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr7Mask)|(uint32(value)<<RegisterIcr1FieldIcr7Shift))
}

type RegisterIcr1FieldIcr8EnumType uint8

const (
	// RegisterIcr1FieldIcr8EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr8EnumLow_level RegisterIcr1FieldIcr8EnumType = 0x0

	// RegisterIcr1FieldIcr8EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr8EnumHigh_level RegisterIcr1FieldIcr8EnumType = 0x1

	// RegisterIcr1FieldIcr8EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr8EnumRising_edge RegisterIcr1FieldIcr8EnumType = 0x2

	// RegisterIcr1FieldIcr8EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr8EnumFalling_edge RegisterIcr1FieldIcr8EnumType = 0x3

	RegisterIcr1FieldIcr8Shift = 16
	RegisterIcr1FieldIcr8Mask  = 0x30000
)

// GetIcr8 ICR8
func (r *RegisterIcr1Type) GetIcr8() RegisterIcr1FieldIcr8EnumType {
	return RegisterIcr1FieldIcr8EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr8Mask) >> RegisterIcr1FieldIcr8Shift)
}

// SetIcr8 ICR8
func (r *RegisterIcr1Type) SetIcr8(value RegisterIcr1FieldIcr8EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr8Mask)|(uint32(value)<<RegisterIcr1FieldIcr8Shift))
}

type RegisterIcr1FieldIcr9EnumType uint8

const (
	// RegisterIcr1FieldIcr9EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr9EnumLow_level RegisterIcr1FieldIcr9EnumType = 0x0

	// RegisterIcr1FieldIcr9EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr9EnumHigh_level RegisterIcr1FieldIcr9EnumType = 0x1

	// RegisterIcr1FieldIcr9EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr9EnumRising_edge RegisterIcr1FieldIcr9EnumType = 0x2

	// RegisterIcr1FieldIcr9EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr9EnumFalling_edge RegisterIcr1FieldIcr9EnumType = 0x3

	RegisterIcr1FieldIcr9Shift = 18
	RegisterIcr1FieldIcr9Mask  = 0xc0000
)

// GetIcr9 ICR9
func (r *RegisterIcr1Type) GetIcr9() RegisterIcr1FieldIcr9EnumType {
	return RegisterIcr1FieldIcr9EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr9Mask) >> RegisterIcr1FieldIcr9Shift)
}

// SetIcr9 ICR9
func (r *RegisterIcr1Type) SetIcr9(value RegisterIcr1FieldIcr9EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr9Mask)|(uint32(value)<<RegisterIcr1FieldIcr9Shift))
}

type RegisterIcr1FieldIcr10EnumType uint8

const (
	// RegisterIcr1FieldIcr10EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr10EnumLow_level RegisterIcr1FieldIcr10EnumType = 0x0

	// RegisterIcr1FieldIcr10EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr10EnumHigh_level RegisterIcr1FieldIcr10EnumType = 0x1

	// RegisterIcr1FieldIcr10EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr10EnumRising_edge RegisterIcr1FieldIcr10EnumType = 0x2

	// RegisterIcr1FieldIcr10EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr10EnumFalling_edge RegisterIcr1FieldIcr10EnumType = 0x3

	RegisterIcr1FieldIcr10Shift = 20
	RegisterIcr1FieldIcr10Mask  = 0x300000
)

// GetIcr10 ICR10
func (r *RegisterIcr1Type) GetIcr10() RegisterIcr1FieldIcr10EnumType {
	return RegisterIcr1FieldIcr10EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr10Mask) >> RegisterIcr1FieldIcr10Shift)
}

// SetIcr10 ICR10
func (r *RegisterIcr1Type) SetIcr10(value RegisterIcr1FieldIcr10EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr10Mask)|(uint32(value)<<RegisterIcr1FieldIcr10Shift))
}

type RegisterIcr1FieldIcr11EnumType uint8

const (
	// RegisterIcr1FieldIcr11EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr11EnumLow_level RegisterIcr1FieldIcr11EnumType = 0x0

	// RegisterIcr1FieldIcr11EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr11EnumHigh_level RegisterIcr1FieldIcr11EnumType = 0x1

	// RegisterIcr1FieldIcr11EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr11EnumRising_edge RegisterIcr1FieldIcr11EnumType = 0x2

	// RegisterIcr1FieldIcr11EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr11EnumFalling_edge RegisterIcr1FieldIcr11EnumType = 0x3

	RegisterIcr1FieldIcr11Shift = 22
	RegisterIcr1FieldIcr11Mask  = 0xc00000
)

// GetIcr11 ICR11
func (r *RegisterIcr1Type) GetIcr11() RegisterIcr1FieldIcr11EnumType {
	return RegisterIcr1FieldIcr11EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr11Mask) >> RegisterIcr1FieldIcr11Shift)
}

// SetIcr11 ICR11
func (r *RegisterIcr1Type) SetIcr11(value RegisterIcr1FieldIcr11EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr11Mask)|(uint32(value)<<RegisterIcr1FieldIcr11Shift))
}

type RegisterIcr1FieldIcr12EnumType uint8

const (
	// RegisterIcr1FieldIcr12EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr12EnumLow_level RegisterIcr1FieldIcr12EnumType = 0x0

	// RegisterIcr1FieldIcr12EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr12EnumHigh_level RegisterIcr1FieldIcr12EnumType = 0x1

	// RegisterIcr1FieldIcr12EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr12EnumRising_edge RegisterIcr1FieldIcr12EnumType = 0x2

	// RegisterIcr1FieldIcr12EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr12EnumFalling_edge RegisterIcr1FieldIcr12EnumType = 0x3

	RegisterIcr1FieldIcr12Shift = 24
	RegisterIcr1FieldIcr12Mask  = 0x3000000
)

// GetIcr12 ICR12
func (r *RegisterIcr1Type) GetIcr12() RegisterIcr1FieldIcr12EnumType {
	return RegisterIcr1FieldIcr12EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr12Mask) >> RegisterIcr1FieldIcr12Shift)
}

// SetIcr12 ICR12
func (r *RegisterIcr1Type) SetIcr12(value RegisterIcr1FieldIcr12EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr12Mask)|(uint32(value)<<RegisterIcr1FieldIcr12Shift))
}

type RegisterIcr1FieldIcr13EnumType uint8

const (
	// RegisterIcr1FieldIcr13EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr13EnumLow_level RegisterIcr1FieldIcr13EnumType = 0x0

	// RegisterIcr1FieldIcr13EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr13EnumHigh_level RegisterIcr1FieldIcr13EnumType = 0x1

	// RegisterIcr1FieldIcr13EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr13EnumRising_edge RegisterIcr1FieldIcr13EnumType = 0x2

	// RegisterIcr1FieldIcr13EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr13EnumFalling_edge RegisterIcr1FieldIcr13EnumType = 0x3

	RegisterIcr1FieldIcr13Shift = 26
	RegisterIcr1FieldIcr13Mask  = 0xc000000
)

// GetIcr13 ICR13
func (r *RegisterIcr1Type) GetIcr13() RegisterIcr1FieldIcr13EnumType {
	return RegisterIcr1FieldIcr13EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr13Mask) >> RegisterIcr1FieldIcr13Shift)
}

// SetIcr13 ICR13
func (r *RegisterIcr1Type) SetIcr13(value RegisterIcr1FieldIcr13EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr13Mask)|(uint32(value)<<RegisterIcr1FieldIcr13Shift))
}

type RegisterIcr1FieldIcr14EnumType uint8

const (
	// RegisterIcr1FieldIcr14EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr14EnumLow_level RegisterIcr1FieldIcr14EnumType = 0x0

	// RegisterIcr1FieldIcr14EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr14EnumHigh_level RegisterIcr1FieldIcr14EnumType = 0x1

	// RegisterIcr1FieldIcr14EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr14EnumRising_edge RegisterIcr1FieldIcr14EnumType = 0x2

	// RegisterIcr1FieldIcr14EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr14EnumFalling_edge RegisterIcr1FieldIcr14EnumType = 0x3

	RegisterIcr1FieldIcr14Shift = 28
	RegisterIcr1FieldIcr14Mask  = 0x30000000
)

// GetIcr14 ICR14
func (r *RegisterIcr1Type) GetIcr14() RegisterIcr1FieldIcr14EnumType {
	return RegisterIcr1FieldIcr14EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr14Mask) >> RegisterIcr1FieldIcr14Shift)
}

// SetIcr14 ICR14
func (r *RegisterIcr1Type) SetIcr14(value RegisterIcr1FieldIcr14EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr14Mask)|(uint32(value)<<RegisterIcr1FieldIcr14Shift))
}

type RegisterIcr1FieldIcr15EnumType uint8

const (
	// RegisterIcr1FieldIcr15EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr1FieldIcr15EnumLow_level RegisterIcr1FieldIcr15EnumType = 0x0

	// RegisterIcr1FieldIcr15EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr1FieldIcr15EnumHigh_level RegisterIcr1FieldIcr15EnumType = 0x1

	// RegisterIcr1FieldIcr15EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr1FieldIcr15EnumRising_edge RegisterIcr1FieldIcr15EnumType = 0x2

	// RegisterIcr1FieldIcr15EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr1FieldIcr15EnumFalling_edge RegisterIcr1FieldIcr15EnumType = 0x3

	RegisterIcr1FieldIcr15Shift = 30
	RegisterIcr1FieldIcr15Mask  = 0xc0000000
)

// GetIcr15 ICR15
func (r *RegisterIcr1Type) GetIcr15() RegisterIcr1FieldIcr15EnumType {
	return RegisterIcr1FieldIcr15EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldIcr15Mask) >> RegisterIcr1FieldIcr15Shift)
}

// SetIcr15 ICR15
func (r *RegisterIcr1Type) SetIcr15(value RegisterIcr1FieldIcr15EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr1FieldIcr15Mask)|(uint32(value)<<RegisterIcr1FieldIcr15Shift))
}

// RegisterIcr2Type GPIO interrupt configuration register2
type RegisterIcr2Type uint32

func (r *RegisterIcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcr2FieldIcr16EnumType uint8

const (
	// RegisterIcr2FieldIcr16EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr16EnumLow_level RegisterIcr2FieldIcr16EnumType = 0x0

	// RegisterIcr2FieldIcr16EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr16EnumHigh_level RegisterIcr2FieldIcr16EnumType = 0x1

	// RegisterIcr2FieldIcr16EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr16EnumRising_edge RegisterIcr2FieldIcr16EnumType = 0x2

	// RegisterIcr2FieldIcr16EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr16EnumFalling_edge RegisterIcr2FieldIcr16EnumType = 0x3

	RegisterIcr2FieldIcr16Shift = 0
	RegisterIcr2FieldIcr16Mask  = 0x3
)

// GetIcr16 ICR16
func (r *RegisterIcr2Type) GetIcr16() RegisterIcr2FieldIcr16EnumType {
	return RegisterIcr2FieldIcr16EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr16Mask) >> RegisterIcr2FieldIcr16Shift)
}

// SetIcr16 ICR16
func (r *RegisterIcr2Type) SetIcr16(value RegisterIcr2FieldIcr16EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr16Mask)|(uint32(value)<<RegisterIcr2FieldIcr16Shift))
}

type RegisterIcr2FieldIcr17EnumType uint8

const (
	// RegisterIcr2FieldIcr17EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr17EnumLow_level RegisterIcr2FieldIcr17EnumType = 0x0

	// RegisterIcr2FieldIcr17EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr17EnumHigh_level RegisterIcr2FieldIcr17EnumType = 0x1

	// RegisterIcr2FieldIcr17EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr17EnumRising_edge RegisterIcr2FieldIcr17EnumType = 0x2

	// RegisterIcr2FieldIcr17EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr17EnumFalling_edge RegisterIcr2FieldIcr17EnumType = 0x3

	RegisterIcr2FieldIcr17Shift = 2
	RegisterIcr2FieldIcr17Mask  = 0xc
)

// GetIcr17 ICR17
func (r *RegisterIcr2Type) GetIcr17() RegisterIcr2FieldIcr17EnumType {
	return RegisterIcr2FieldIcr17EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr17Mask) >> RegisterIcr2FieldIcr17Shift)
}

// SetIcr17 ICR17
func (r *RegisterIcr2Type) SetIcr17(value RegisterIcr2FieldIcr17EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr17Mask)|(uint32(value)<<RegisterIcr2FieldIcr17Shift))
}

type RegisterIcr2FieldIcr18EnumType uint8

const (
	// RegisterIcr2FieldIcr18EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr18EnumLow_level RegisterIcr2FieldIcr18EnumType = 0x0

	// RegisterIcr2FieldIcr18EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr18EnumHigh_level RegisterIcr2FieldIcr18EnumType = 0x1

	// RegisterIcr2FieldIcr18EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr18EnumRising_edge RegisterIcr2FieldIcr18EnumType = 0x2

	// RegisterIcr2FieldIcr18EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr18EnumFalling_edge RegisterIcr2FieldIcr18EnumType = 0x3

	RegisterIcr2FieldIcr18Shift = 4
	RegisterIcr2FieldIcr18Mask  = 0x30
)

// GetIcr18 ICR18
func (r *RegisterIcr2Type) GetIcr18() RegisterIcr2FieldIcr18EnumType {
	return RegisterIcr2FieldIcr18EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr18Mask) >> RegisterIcr2FieldIcr18Shift)
}

// SetIcr18 ICR18
func (r *RegisterIcr2Type) SetIcr18(value RegisterIcr2FieldIcr18EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr18Mask)|(uint32(value)<<RegisterIcr2FieldIcr18Shift))
}

type RegisterIcr2FieldIcr19EnumType uint8

const (
	// RegisterIcr2FieldIcr19EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr19EnumLow_level RegisterIcr2FieldIcr19EnumType = 0x0

	// RegisterIcr2FieldIcr19EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr19EnumHigh_level RegisterIcr2FieldIcr19EnumType = 0x1

	// RegisterIcr2FieldIcr19EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr19EnumRising_edge RegisterIcr2FieldIcr19EnumType = 0x2

	// RegisterIcr2FieldIcr19EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr19EnumFalling_edge RegisterIcr2FieldIcr19EnumType = 0x3

	RegisterIcr2FieldIcr19Shift = 6
	RegisterIcr2FieldIcr19Mask  = 0xc0
)

// GetIcr19 ICR19
func (r *RegisterIcr2Type) GetIcr19() RegisterIcr2FieldIcr19EnumType {
	return RegisterIcr2FieldIcr19EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr19Mask) >> RegisterIcr2FieldIcr19Shift)
}

// SetIcr19 ICR19
func (r *RegisterIcr2Type) SetIcr19(value RegisterIcr2FieldIcr19EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr19Mask)|(uint32(value)<<RegisterIcr2FieldIcr19Shift))
}

type RegisterIcr2FieldIcr20EnumType uint8

const (
	// RegisterIcr2FieldIcr20EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr20EnumLow_level RegisterIcr2FieldIcr20EnumType = 0x0

	// RegisterIcr2FieldIcr20EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr20EnumHigh_level RegisterIcr2FieldIcr20EnumType = 0x1

	// RegisterIcr2FieldIcr20EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr20EnumRising_edge RegisterIcr2FieldIcr20EnumType = 0x2

	// RegisterIcr2FieldIcr20EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr20EnumFalling_edge RegisterIcr2FieldIcr20EnumType = 0x3

	RegisterIcr2FieldIcr20Shift = 8
	RegisterIcr2FieldIcr20Mask  = 0x300
)

// GetIcr20 ICR20
func (r *RegisterIcr2Type) GetIcr20() RegisterIcr2FieldIcr20EnumType {
	return RegisterIcr2FieldIcr20EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr20Mask) >> RegisterIcr2FieldIcr20Shift)
}

// SetIcr20 ICR20
func (r *RegisterIcr2Type) SetIcr20(value RegisterIcr2FieldIcr20EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr20Mask)|(uint32(value)<<RegisterIcr2FieldIcr20Shift))
}

type RegisterIcr2FieldIcr21EnumType uint8

const (
	// RegisterIcr2FieldIcr21EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr21EnumLow_level RegisterIcr2FieldIcr21EnumType = 0x0

	// RegisterIcr2FieldIcr21EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr21EnumHigh_level RegisterIcr2FieldIcr21EnumType = 0x1

	// RegisterIcr2FieldIcr21EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr21EnumRising_edge RegisterIcr2FieldIcr21EnumType = 0x2

	// RegisterIcr2FieldIcr21EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr21EnumFalling_edge RegisterIcr2FieldIcr21EnumType = 0x3

	RegisterIcr2FieldIcr21Shift = 10
	RegisterIcr2FieldIcr21Mask  = 0xc00
)

// GetIcr21 ICR21
func (r *RegisterIcr2Type) GetIcr21() RegisterIcr2FieldIcr21EnumType {
	return RegisterIcr2FieldIcr21EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr21Mask) >> RegisterIcr2FieldIcr21Shift)
}

// SetIcr21 ICR21
func (r *RegisterIcr2Type) SetIcr21(value RegisterIcr2FieldIcr21EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr21Mask)|(uint32(value)<<RegisterIcr2FieldIcr21Shift))
}

type RegisterIcr2FieldIcr22EnumType uint8

const (
	// RegisterIcr2FieldIcr22EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr22EnumLow_level RegisterIcr2FieldIcr22EnumType = 0x0

	// RegisterIcr2FieldIcr22EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr22EnumHigh_level RegisterIcr2FieldIcr22EnumType = 0x1

	// RegisterIcr2FieldIcr22EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr22EnumRising_edge RegisterIcr2FieldIcr22EnumType = 0x2

	// RegisterIcr2FieldIcr22EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr22EnumFalling_edge RegisterIcr2FieldIcr22EnumType = 0x3

	RegisterIcr2FieldIcr22Shift = 12
	RegisterIcr2FieldIcr22Mask  = 0x3000
)

// GetIcr22 ICR22
func (r *RegisterIcr2Type) GetIcr22() RegisterIcr2FieldIcr22EnumType {
	return RegisterIcr2FieldIcr22EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr22Mask) >> RegisterIcr2FieldIcr22Shift)
}

// SetIcr22 ICR22
func (r *RegisterIcr2Type) SetIcr22(value RegisterIcr2FieldIcr22EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr22Mask)|(uint32(value)<<RegisterIcr2FieldIcr22Shift))
}

type RegisterIcr2FieldIcr23EnumType uint8

const (
	// RegisterIcr2FieldIcr23EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr23EnumLow_level RegisterIcr2FieldIcr23EnumType = 0x0

	// RegisterIcr2FieldIcr23EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr23EnumHigh_level RegisterIcr2FieldIcr23EnumType = 0x1

	// RegisterIcr2FieldIcr23EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr23EnumRising_edge RegisterIcr2FieldIcr23EnumType = 0x2

	// RegisterIcr2FieldIcr23EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr23EnumFalling_edge RegisterIcr2FieldIcr23EnumType = 0x3

	RegisterIcr2FieldIcr23Shift = 14
	RegisterIcr2FieldIcr23Mask  = 0xc000
)

// GetIcr23 ICR23
func (r *RegisterIcr2Type) GetIcr23() RegisterIcr2FieldIcr23EnumType {
	return RegisterIcr2FieldIcr23EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr23Mask) >> RegisterIcr2FieldIcr23Shift)
}

// SetIcr23 ICR23
func (r *RegisterIcr2Type) SetIcr23(value RegisterIcr2FieldIcr23EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr23Mask)|(uint32(value)<<RegisterIcr2FieldIcr23Shift))
}

type RegisterIcr2FieldIcr24EnumType uint8

const (
	// RegisterIcr2FieldIcr24EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr24EnumLow_level RegisterIcr2FieldIcr24EnumType = 0x0

	// RegisterIcr2FieldIcr24EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr24EnumHigh_level RegisterIcr2FieldIcr24EnumType = 0x1

	// RegisterIcr2FieldIcr24EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr24EnumRising_edge RegisterIcr2FieldIcr24EnumType = 0x2

	// RegisterIcr2FieldIcr24EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr24EnumFalling_edge RegisterIcr2FieldIcr24EnumType = 0x3

	RegisterIcr2FieldIcr24Shift = 16
	RegisterIcr2FieldIcr24Mask  = 0x30000
)

// GetIcr24 ICR24
func (r *RegisterIcr2Type) GetIcr24() RegisterIcr2FieldIcr24EnumType {
	return RegisterIcr2FieldIcr24EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr24Mask) >> RegisterIcr2FieldIcr24Shift)
}

// SetIcr24 ICR24
func (r *RegisterIcr2Type) SetIcr24(value RegisterIcr2FieldIcr24EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr24Mask)|(uint32(value)<<RegisterIcr2FieldIcr24Shift))
}

type RegisterIcr2FieldIcr25EnumType uint8

const (
	// RegisterIcr2FieldIcr25EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr25EnumLow_level RegisterIcr2FieldIcr25EnumType = 0x0

	// RegisterIcr2FieldIcr25EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr25EnumHigh_level RegisterIcr2FieldIcr25EnumType = 0x1

	// RegisterIcr2FieldIcr25EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr25EnumRising_edge RegisterIcr2FieldIcr25EnumType = 0x2

	// RegisterIcr2FieldIcr25EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr25EnumFalling_edge RegisterIcr2FieldIcr25EnumType = 0x3

	RegisterIcr2FieldIcr25Shift = 18
	RegisterIcr2FieldIcr25Mask  = 0xc0000
)

// GetIcr25 ICR25
func (r *RegisterIcr2Type) GetIcr25() RegisterIcr2FieldIcr25EnumType {
	return RegisterIcr2FieldIcr25EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr25Mask) >> RegisterIcr2FieldIcr25Shift)
}

// SetIcr25 ICR25
func (r *RegisterIcr2Type) SetIcr25(value RegisterIcr2FieldIcr25EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr25Mask)|(uint32(value)<<RegisterIcr2FieldIcr25Shift))
}

type RegisterIcr2FieldIcr26EnumType uint8

const (
	// RegisterIcr2FieldIcr26EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr26EnumLow_level RegisterIcr2FieldIcr26EnumType = 0x0

	// RegisterIcr2FieldIcr26EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr26EnumHigh_level RegisterIcr2FieldIcr26EnumType = 0x1

	// RegisterIcr2FieldIcr26EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr26EnumRising_edge RegisterIcr2FieldIcr26EnumType = 0x2

	// RegisterIcr2FieldIcr26EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr26EnumFalling_edge RegisterIcr2FieldIcr26EnumType = 0x3

	RegisterIcr2FieldIcr26Shift = 20
	RegisterIcr2FieldIcr26Mask  = 0x300000
)

// GetIcr26 ICR26
func (r *RegisterIcr2Type) GetIcr26() RegisterIcr2FieldIcr26EnumType {
	return RegisterIcr2FieldIcr26EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr26Mask) >> RegisterIcr2FieldIcr26Shift)
}

// SetIcr26 ICR26
func (r *RegisterIcr2Type) SetIcr26(value RegisterIcr2FieldIcr26EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr26Mask)|(uint32(value)<<RegisterIcr2FieldIcr26Shift))
}

type RegisterIcr2FieldIcr27EnumType uint8

const (
	// RegisterIcr2FieldIcr27EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr27EnumLow_level RegisterIcr2FieldIcr27EnumType = 0x0

	// RegisterIcr2FieldIcr27EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr27EnumHigh_level RegisterIcr2FieldIcr27EnumType = 0x1

	// RegisterIcr2FieldIcr27EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr27EnumRising_edge RegisterIcr2FieldIcr27EnumType = 0x2

	// RegisterIcr2FieldIcr27EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr27EnumFalling_edge RegisterIcr2FieldIcr27EnumType = 0x3

	RegisterIcr2FieldIcr27Shift = 22
	RegisterIcr2FieldIcr27Mask  = 0xc00000
)

// GetIcr27 ICR27
func (r *RegisterIcr2Type) GetIcr27() RegisterIcr2FieldIcr27EnumType {
	return RegisterIcr2FieldIcr27EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr27Mask) >> RegisterIcr2FieldIcr27Shift)
}

// SetIcr27 ICR27
func (r *RegisterIcr2Type) SetIcr27(value RegisterIcr2FieldIcr27EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr27Mask)|(uint32(value)<<RegisterIcr2FieldIcr27Shift))
}

type RegisterIcr2FieldIcr28EnumType uint8

const (
	// RegisterIcr2FieldIcr28EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr28EnumLow_level RegisterIcr2FieldIcr28EnumType = 0x0

	// RegisterIcr2FieldIcr28EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr28EnumHigh_level RegisterIcr2FieldIcr28EnumType = 0x1

	// RegisterIcr2FieldIcr28EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr28EnumRising_edge RegisterIcr2FieldIcr28EnumType = 0x2

	// RegisterIcr2FieldIcr28EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr28EnumFalling_edge RegisterIcr2FieldIcr28EnumType = 0x3

	RegisterIcr2FieldIcr28Shift = 24
	RegisterIcr2FieldIcr28Mask  = 0x3000000
)

// GetIcr28 ICR28
func (r *RegisterIcr2Type) GetIcr28() RegisterIcr2FieldIcr28EnumType {
	return RegisterIcr2FieldIcr28EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr28Mask) >> RegisterIcr2FieldIcr28Shift)
}

// SetIcr28 ICR28
func (r *RegisterIcr2Type) SetIcr28(value RegisterIcr2FieldIcr28EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr28Mask)|(uint32(value)<<RegisterIcr2FieldIcr28Shift))
}

type RegisterIcr2FieldIcr29EnumType uint8

const (
	// RegisterIcr2FieldIcr29EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr29EnumLow_level RegisterIcr2FieldIcr29EnumType = 0x0

	// RegisterIcr2FieldIcr29EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr29EnumHigh_level RegisterIcr2FieldIcr29EnumType = 0x1

	// RegisterIcr2FieldIcr29EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr29EnumRising_edge RegisterIcr2FieldIcr29EnumType = 0x2

	// RegisterIcr2FieldIcr29EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr29EnumFalling_edge RegisterIcr2FieldIcr29EnumType = 0x3

	RegisterIcr2FieldIcr29Shift = 26
	RegisterIcr2FieldIcr29Mask  = 0xc000000
)

// GetIcr29 ICR29
func (r *RegisterIcr2Type) GetIcr29() RegisterIcr2FieldIcr29EnumType {
	return RegisterIcr2FieldIcr29EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr29Mask) >> RegisterIcr2FieldIcr29Shift)
}

// SetIcr29 ICR29
func (r *RegisterIcr2Type) SetIcr29(value RegisterIcr2FieldIcr29EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr29Mask)|(uint32(value)<<RegisterIcr2FieldIcr29Shift))
}

type RegisterIcr2FieldIcr30EnumType uint8

const (
	// RegisterIcr2FieldIcr30EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr30EnumLow_level RegisterIcr2FieldIcr30EnumType = 0x0

	// RegisterIcr2FieldIcr30EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr30EnumHigh_level RegisterIcr2FieldIcr30EnumType = 0x1

	// RegisterIcr2FieldIcr30EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr30EnumRising_edge RegisterIcr2FieldIcr30EnumType = 0x2

	// RegisterIcr2FieldIcr30EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr30EnumFalling_edge RegisterIcr2FieldIcr30EnumType = 0x3

	RegisterIcr2FieldIcr30Shift = 28
	RegisterIcr2FieldIcr30Mask  = 0x30000000
)

// GetIcr30 ICR30
func (r *RegisterIcr2Type) GetIcr30() RegisterIcr2FieldIcr30EnumType {
	return RegisterIcr2FieldIcr30EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr30Mask) >> RegisterIcr2FieldIcr30Shift)
}

// SetIcr30 ICR30
func (r *RegisterIcr2Type) SetIcr30(value RegisterIcr2FieldIcr30EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr30Mask)|(uint32(value)<<RegisterIcr2FieldIcr30Shift))
}

type RegisterIcr2FieldIcr31EnumType uint8

const (
	// RegisterIcr2FieldIcr31EnumLow_level Interrupt n is low-level sensitive.
	RegisterIcr2FieldIcr31EnumLow_level RegisterIcr2FieldIcr31EnumType = 0x0

	// RegisterIcr2FieldIcr31EnumHigh_level Interrupt n is high-level sensitive.
	RegisterIcr2FieldIcr31EnumHigh_level RegisterIcr2FieldIcr31EnumType = 0x1

	// RegisterIcr2FieldIcr31EnumRising_edge Interrupt n is rising-edge sensitive.
	RegisterIcr2FieldIcr31EnumRising_edge RegisterIcr2FieldIcr31EnumType = 0x2

	// RegisterIcr2FieldIcr31EnumFalling_edge Interrupt n is falling-edge sensitive.
	RegisterIcr2FieldIcr31EnumFalling_edge RegisterIcr2FieldIcr31EnumType = 0x3

	RegisterIcr2FieldIcr31Shift = 30
	RegisterIcr2FieldIcr31Mask  = 0xc0000000
)

// GetIcr31 ICR31
func (r *RegisterIcr2Type) GetIcr31() RegisterIcr2FieldIcr31EnumType {
	return RegisterIcr2FieldIcr31EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldIcr31Mask) >> RegisterIcr2FieldIcr31Shift)
}

// SetIcr31 ICR31
func (r *RegisterIcr2Type) SetIcr31(value RegisterIcr2FieldIcr31EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcr2FieldIcr31Mask)|(uint32(value)<<RegisterIcr2FieldIcr31Shift))
}

// RegisterImrType GPIO interrupt mask register
type RegisterImrType uint32

func (r *RegisterImrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImrFieldImrShift = 0
	RegisterImrFieldImrMask  = 0xffffffff
)

// GetImr IMR
func (r *RegisterImrType) GetImr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldImrMask) >> RegisterImrFieldImrShift)
}

// SetImr IMR
func (r *RegisterImrType) SetImr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImrFieldImrMask)|(uint32(value)<<RegisterImrFieldImrShift))
}

// RegisterIsrType GPIO interrupt status register
type RegisterIsrType uint32

func (r *RegisterIsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsrFieldIsrShift = 0
	RegisterIsrFieldIsrMask  = 0xffffffff
)

// GetIsr ISR
func (r *RegisterIsrType) GetIsr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldIsrMask) >> RegisterIsrFieldIsrShift)
}

// ClearIsr ISR
//
// ClearIsr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterIsrType) ClearIsr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterIsrFieldIsrShift) & RegisterIsrFieldIsrMask))
}

// RegisterEdgeselType GPIO edge select register
type RegisterEdgeselType uint32

func (r *RegisterEdgeselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdgeselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdgeselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdgeselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdgeselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdgeselFieldGpioedgeselShift = 0
	RegisterEdgeselFieldGpioedgeselMask  = 0xffffffff
)

// GetGpioedgesel GPIO_EDGE_SEL
func (r *RegisterEdgeselType) GetGpioedgesel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEdgeselFieldGpioedgeselMask) >> RegisterEdgeselFieldGpioedgeselShift)
}

// SetGpioedgesel GPIO_EDGE_SEL
func (r *RegisterEdgeselType) SetGpioedgesel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdgeselFieldGpioedgeselMask)|(uint32(value)<<RegisterEdgeselFieldGpioedgeselShift))
}

// RegisterDrsetType GPIO data register SET
type RegisterDrsetType uint32

func (r *RegisterDrsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDrsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDrsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDrsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDrsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDrsetFieldDrsetShift = 0
	RegisterDrsetFieldDrsetMask  = 0xffffffff
)

// SetDrset DR_SET
func (r *RegisterDrsetType) SetDrset(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDrsetFieldDrsetMask)|(uint32(value)<<RegisterDrsetFieldDrsetShift))
}

// RegisterDrclearType GPIO data register CLEAR
type RegisterDrclearType uint32

func (r *RegisterDrclearType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDrclearType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDrclearType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDrclearType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDrclearType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDrclearFieldDrclearShift = 0
	RegisterDrclearFieldDrclearMask  = 0xffffffff
)

// SetDrclear DR_CLEAR
func (r *RegisterDrclearType) SetDrclear(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDrclearFieldDrclearMask)|(uint32(value)<<RegisterDrclearFieldDrclearShift))
}

// RegisterDrtoggleType GPIO data register TOGGLE
type RegisterDrtoggleType uint32

func (r *RegisterDrtoggleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDrtoggleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDrtoggleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDrtoggleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDrtoggleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDrtoggleFieldDrtoggleShift = 0
	RegisterDrtoggleFieldDrtoggleMask  = 0xffffffff
)

// SetDrtoggle DR_TOGGLE
func (r *RegisterDrtoggleType) SetDrtoggle(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDrtoggleFieldDrtoggleMask)|(uint32(value)<<RegisterDrtoggleFieldDrtoggleShift))
}
