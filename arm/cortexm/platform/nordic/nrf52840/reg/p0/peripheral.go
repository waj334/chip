//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package p0

import (
	"unsafe"
	"volatile"
)

var (
	P0 = (*_p0)(unsafe.Pointer(uintptr(0x50000000)))
	P1 = (*_p0)(unsafe.Pointer(uintptr(0x50000300)))

	Instances = [2]*_p0{
		P0,
		P1,
	}
)

type _p0 struct {
	_          [1284]byte
	Out        RegisterOutType
	Outset     RegisterOutsetType
	Outclr     RegisterOutclrType
	In         RegisterInType
	Dir        RegisterDirType
	Dirset     RegisterDirsetType
	Dirclr     RegisterDirclrType
	Latch      RegisterLatchType
	Detectmode RegisterDetectmodeType
	_          [472]byte
	Pincnf     [32]RegisterPincnfType
}

// RegisterOutType Write GPIO port
type RegisterOutType uint32

func (r *RegisterOutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterOutFieldPin0EnumType bool

const (
	// RegisterOutFieldPin0EnumLow Pin driver is low
	RegisterOutFieldPin0EnumLow RegisterOutFieldPin0EnumType = false

	// RegisterOutFieldPin0EnumHigh Pin driver is high
	RegisterOutFieldPin0EnumHigh RegisterOutFieldPin0EnumType = true

	RegisterOutFieldPin0Shift = 0
	RegisterOutFieldPin0Mask  = 0x1
)

// GetPin0 Pin 0
func (r *RegisterOutType) GetPin0() RegisterOutFieldPin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin0Mask) != 0
}

// SetPin0 Pin 0
func (r *RegisterOutType) SetPin0(value RegisterOutFieldPin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin0Mask)
	}
}

type RegisterOutFieldPin1EnumType bool

const (
	// RegisterOutFieldPin1EnumLow Pin driver is low
	RegisterOutFieldPin1EnumLow RegisterOutFieldPin1EnumType = false

	// RegisterOutFieldPin1EnumHigh Pin driver is high
	RegisterOutFieldPin1EnumHigh RegisterOutFieldPin1EnumType = true

	RegisterOutFieldPin1Shift = 1
	RegisterOutFieldPin1Mask  = 0x2
)

// GetPin1 Pin 1
func (r *RegisterOutType) GetPin1() RegisterOutFieldPin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin1Mask) != 0
}

// SetPin1 Pin 1
func (r *RegisterOutType) SetPin1(value RegisterOutFieldPin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin1Mask)
	}
}

type RegisterOutFieldPin2EnumType bool

const (
	// RegisterOutFieldPin2EnumLow Pin driver is low
	RegisterOutFieldPin2EnumLow RegisterOutFieldPin2EnumType = false

	// RegisterOutFieldPin2EnumHigh Pin driver is high
	RegisterOutFieldPin2EnumHigh RegisterOutFieldPin2EnumType = true

	RegisterOutFieldPin2Shift = 2
	RegisterOutFieldPin2Mask  = 0x4
)

// GetPin2 Pin 2
func (r *RegisterOutType) GetPin2() RegisterOutFieldPin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin2Mask) != 0
}

// SetPin2 Pin 2
func (r *RegisterOutType) SetPin2(value RegisterOutFieldPin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin2Mask)
	}
}

type RegisterOutFieldPin3EnumType bool

const (
	// RegisterOutFieldPin3EnumLow Pin driver is low
	RegisterOutFieldPin3EnumLow RegisterOutFieldPin3EnumType = false

	// RegisterOutFieldPin3EnumHigh Pin driver is high
	RegisterOutFieldPin3EnumHigh RegisterOutFieldPin3EnumType = true

	RegisterOutFieldPin3Shift = 3
	RegisterOutFieldPin3Mask  = 0x8
)

// GetPin3 Pin 3
func (r *RegisterOutType) GetPin3() RegisterOutFieldPin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin3Mask) != 0
}

// SetPin3 Pin 3
func (r *RegisterOutType) SetPin3(value RegisterOutFieldPin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin3Mask)
	}
}

type RegisterOutFieldPin4EnumType bool

const (
	// RegisterOutFieldPin4EnumLow Pin driver is low
	RegisterOutFieldPin4EnumLow RegisterOutFieldPin4EnumType = false

	// RegisterOutFieldPin4EnumHigh Pin driver is high
	RegisterOutFieldPin4EnumHigh RegisterOutFieldPin4EnumType = true

	RegisterOutFieldPin4Shift = 4
	RegisterOutFieldPin4Mask  = 0x10
)

// GetPin4 Pin 4
func (r *RegisterOutType) GetPin4() RegisterOutFieldPin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin4Mask) != 0
}

// SetPin4 Pin 4
func (r *RegisterOutType) SetPin4(value RegisterOutFieldPin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin4Mask)
	}
}

type RegisterOutFieldPin5EnumType bool

const (
	// RegisterOutFieldPin5EnumLow Pin driver is low
	RegisterOutFieldPin5EnumLow RegisterOutFieldPin5EnumType = false

	// RegisterOutFieldPin5EnumHigh Pin driver is high
	RegisterOutFieldPin5EnumHigh RegisterOutFieldPin5EnumType = true

	RegisterOutFieldPin5Shift = 5
	RegisterOutFieldPin5Mask  = 0x20
)

// GetPin5 Pin 5
func (r *RegisterOutType) GetPin5() RegisterOutFieldPin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin5Mask) != 0
}

// SetPin5 Pin 5
func (r *RegisterOutType) SetPin5(value RegisterOutFieldPin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin5Mask)
	}
}

type RegisterOutFieldPin6EnumType bool

const (
	// RegisterOutFieldPin6EnumLow Pin driver is low
	RegisterOutFieldPin6EnumLow RegisterOutFieldPin6EnumType = false

	// RegisterOutFieldPin6EnumHigh Pin driver is high
	RegisterOutFieldPin6EnumHigh RegisterOutFieldPin6EnumType = true

	RegisterOutFieldPin6Shift = 6
	RegisterOutFieldPin6Mask  = 0x40
)

// GetPin6 Pin 6
func (r *RegisterOutType) GetPin6() RegisterOutFieldPin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin6Mask) != 0
}

// SetPin6 Pin 6
func (r *RegisterOutType) SetPin6(value RegisterOutFieldPin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin6Mask)
	}
}

type RegisterOutFieldPin7EnumType bool

const (
	// RegisterOutFieldPin7EnumLow Pin driver is low
	RegisterOutFieldPin7EnumLow RegisterOutFieldPin7EnumType = false

	// RegisterOutFieldPin7EnumHigh Pin driver is high
	RegisterOutFieldPin7EnumHigh RegisterOutFieldPin7EnumType = true

	RegisterOutFieldPin7Shift = 7
	RegisterOutFieldPin7Mask  = 0x80
)

// GetPin7 Pin 7
func (r *RegisterOutType) GetPin7() RegisterOutFieldPin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin7Mask) != 0
}

// SetPin7 Pin 7
func (r *RegisterOutType) SetPin7(value RegisterOutFieldPin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin7Mask)
	}
}

type RegisterOutFieldPin8EnumType bool

const (
	// RegisterOutFieldPin8EnumLow Pin driver is low
	RegisterOutFieldPin8EnumLow RegisterOutFieldPin8EnumType = false

	// RegisterOutFieldPin8EnumHigh Pin driver is high
	RegisterOutFieldPin8EnumHigh RegisterOutFieldPin8EnumType = true

	RegisterOutFieldPin8Shift = 8
	RegisterOutFieldPin8Mask  = 0x100
)

// GetPin8 Pin 8
func (r *RegisterOutType) GetPin8() RegisterOutFieldPin8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin8Mask) != 0
}

// SetPin8 Pin 8
func (r *RegisterOutType) SetPin8(value RegisterOutFieldPin8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin8Mask)
	}
}

type RegisterOutFieldPin9EnumType bool

const (
	// RegisterOutFieldPin9EnumLow Pin driver is low
	RegisterOutFieldPin9EnumLow RegisterOutFieldPin9EnumType = false

	// RegisterOutFieldPin9EnumHigh Pin driver is high
	RegisterOutFieldPin9EnumHigh RegisterOutFieldPin9EnumType = true

	RegisterOutFieldPin9Shift = 9
	RegisterOutFieldPin9Mask  = 0x200
)

// GetPin9 Pin 9
func (r *RegisterOutType) GetPin9() RegisterOutFieldPin9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin9Mask) != 0
}

// SetPin9 Pin 9
func (r *RegisterOutType) SetPin9(value RegisterOutFieldPin9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin9Mask)
	}
}

type RegisterOutFieldPin10EnumType bool

const (
	// RegisterOutFieldPin10EnumLow Pin driver is low
	RegisterOutFieldPin10EnumLow RegisterOutFieldPin10EnumType = false

	// RegisterOutFieldPin10EnumHigh Pin driver is high
	RegisterOutFieldPin10EnumHigh RegisterOutFieldPin10EnumType = true

	RegisterOutFieldPin10Shift = 10
	RegisterOutFieldPin10Mask  = 0x400
)

// GetPin10 Pin 10
func (r *RegisterOutType) GetPin10() RegisterOutFieldPin10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin10Mask) != 0
}

// SetPin10 Pin 10
func (r *RegisterOutType) SetPin10(value RegisterOutFieldPin10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin10Mask)
	}
}

type RegisterOutFieldPin11EnumType bool

const (
	// RegisterOutFieldPin11EnumLow Pin driver is low
	RegisterOutFieldPin11EnumLow RegisterOutFieldPin11EnumType = false

	// RegisterOutFieldPin11EnumHigh Pin driver is high
	RegisterOutFieldPin11EnumHigh RegisterOutFieldPin11EnumType = true

	RegisterOutFieldPin11Shift = 11
	RegisterOutFieldPin11Mask  = 0x800
)

// GetPin11 Pin 11
func (r *RegisterOutType) GetPin11() RegisterOutFieldPin11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin11Mask) != 0
}

// SetPin11 Pin 11
func (r *RegisterOutType) SetPin11(value RegisterOutFieldPin11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin11Mask)
	}
}

type RegisterOutFieldPin12EnumType bool

const (
	// RegisterOutFieldPin12EnumLow Pin driver is low
	RegisterOutFieldPin12EnumLow RegisterOutFieldPin12EnumType = false

	// RegisterOutFieldPin12EnumHigh Pin driver is high
	RegisterOutFieldPin12EnumHigh RegisterOutFieldPin12EnumType = true

	RegisterOutFieldPin12Shift = 12
	RegisterOutFieldPin12Mask  = 0x1000
)

// GetPin12 Pin 12
func (r *RegisterOutType) GetPin12() RegisterOutFieldPin12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin12Mask) != 0
}

// SetPin12 Pin 12
func (r *RegisterOutType) SetPin12(value RegisterOutFieldPin12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin12Mask)
	}
}

type RegisterOutFieldPin13EnumType bool

const (
	// RegisterOutFieldPin13EnumLow Pin driver is low
	RegisterOutFieldPin13EnumLow RegisterOutFieldPin13EnumType = false

	// RegisterOutFieldPin13EnumHigh Pin driver is high
	RegisterOutFieldPin13EnumHigh RegisterOutFieldPin13EnumType = true

	RegisterOutFieldPin13Shift = 13
	RegisterOutFieldPin13Mask  = 0x2000
)

// GetPin13 Pin 13
func (r *RegisterOutType) GetPin13() RegisterOutFieldPin13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin13Mask) != 0
}

// SetPin13 Pin 13
func (r *RegisterOutType) SetPin13(value RegisterOutFieldPin13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin13Mask)
	}
}

type RegisterOutFieldPin14EnumType bool

const (
	// RegisterOutFieldPin14EnumLow Pin driver is low
	RegisterOutFieldPin14EnumLow RegisterOutFieldPin14EnumType = false

	// RegisterOutFieldPin14EnumHigh Pin driver is high
	RegisterOutFieldPin14EnumHigh RegisterOutFieldPin14EnumType = true

	RegisterOutFieldPin14Shift = 14
	RegisterOutFieldPin14Mask  = 0x4000
)

// GetPin14 Pin 14
func (r *RegisterOutType) GetPin14() RegisterOutFieldPin14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin14Mask) != 0
}

// SetPin14 Pin 14
func (r *RegisterOutType) SetPin14(value RegisterOutFieldPin14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin14Mask)
	}
}

type RegisterOutFieldPin15EnumType bool

const (
	// RegisterOutFieldPin15EnumLow Pin driver is low
	RegisterOutFieldPin15EnumLow RegisterOutFieldPin15EnumType = false

	// RegisterOutFieldPin15EnumHigh Pin driver is high
	RegisterOutFieldPin15EnumHigh RegisterOutFieldPin15EnumType = true

	RegisterOutFieldPin15Shift = 15
	RegisterOutFieldPin15Mask  = 0x8000
)

// GetPin15 Pin 15
func (r *RegisterOutType) GetPin15() RegisterOutFieldPin15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin15Mask) != 0
}

// SetPin15 Pin 15
func (r *RegisterOutType) SetPin15(value RegisterOutFieldPin15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin15Mask)
	}
}

type RegisterOutFieldPin16EnumType bool

const (
	// RegisterOutFieldPin16EnumLow Pin driver is low
	RegisterOutFieldPin16EnumLow RegisterOutFieldPin16EnumType = false

	// RegisterOutFieldPin16EnumHigh Pin driver is high
	RegisterOutFieldPin16EnumHigh RegisterOutFieldPin16EnumType = true

	RegisterOutFieldPin16Shift = 16
	RegisterOutFieldPin16Mask  = 0x10000
)

// GetPin16 Pin 16
func (r *RegisterOutType) GetPin16() RegisterOutFieldPin16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin16Mask) != 0
}

// SetPin16 Pin 16
func (r *RegisterOutType) SetPin16(value RegisterOutFieldPin16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin16Mask)
	}
}

type RegisterOutFieldPin17EnumType bool

const (
	// RegisterOutFieldPin17EnumLow Pin driver is low
	RegisterOutFieldPin17EnumLow RegisterOutFieldPin17EnumType = false

	// RegisterOutFieldPin17EnumHigh Pin driver is high
	RegisterOutFieldPin17EnumHigh RegisterOutFieldPin17EnumType = true

	RegisterOutFieldPin17Shift = 17
	RegisterOutFieldPin17Mask  = 0x20000
)

// GetPin17 Pin 17
func (r *RegisterOutType) GetPin17() RegisterOutFieldPin17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin17Mask) != 0
}

// SetPin17 Pin 17
func (r *RegisterOutType) SetPin17(value RegisterOutFieldPin17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin17Mask)
	}
}

type RegisterOutFieldPin18EnumType bool

const (
	// RegisterOutFieldPin18EnumLow Pin driver is low
	RegisterOutFieldPin18EnumLow RegisterOutFieldPin18EnumType = false

	// RegisterOutFieldPin18EnumHigh Pin driver is high
	RegisterOutFieldPin18EnumHigh RegisterOutFieldPin18EnumType = true

	RegisterOutFieldPin18Shift = 18
	RegisterOutFieldPin18Mask  = 0x40000
)

// GetPin18 Pin 18
func (r *RegisterOutType) GetPin18() RegisterOutFieldPin18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin18Mask) != 0
}

// SetPin18 Pin 18
func (r *RegisterOutType) SetPin18(value RegisterOutFieldPin18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin18Mask)
	}
}

type RegisterOutFieldPin19EnumType bool

const (
	// RegisterOutFieldPin19EnumLow Pin driver is low
	RegisterOutFieldPin19EnumLow RegisterOutFieldPin19EnumType = false

	// RegisterOutFieldPin19EnumHigh Pin driver is high
	RegisterOutFieldPin19EnumHigh RegisterOutFieldPin19EnumType = true

	RegisterOutFieldPin19Shift = 19
	RegisterOutFieldPin19Mask  = 0x80000
)

// GetPin19 Pin 19
func (r *RegisterOutType) GetPin19() RegisterOutFieldPin19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin19Mask) != 0
}

// SetPin19 Pin 19
func (r *RegisterOutType) SetPin19(value RegisterOutFieldPin19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin19Mask)
	}
}

type RegisterOutFieldPin20EnumType bool

const (
	// RegisterOutFieldPin20EnumLow Pin driver is low
	RegisterOutFieldPin20EnumLow RegisterOutFieldPin20EnumType = false

	// RegisterOutFieldPin20EnumHigh Pin driver is high
	RegisterOutFieldPin20EnumHigh RegisterOutFieldPin20EnumType = true

	RegisterOutFieldPin20Shift = 20
	RegisterOutFieldPin20Mask  = 0x100000
)

// GetPin20 Pin 20
func (r *RegisterOutType) GetPin20() RegisterOutFieldPin20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin20Mask) != 0
}

// SetPin20 Pin 20
func (r *RegisterOutType) SetPin20(value RegisterOutFieldPin20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin20Mask)
	}
}

type RegisterOutFieldPin21EnumType bool

const (
	// RegisterOutFieldPin21EnumLow Pin driver is low
	RegisterOutFieldPin21EnumLow RegisterOutFieldPin21EnumType = false

	// RegisterOutFieldPin21EnumHigh Pin driver is high
	RegisterOutFieldPin21EnumHigh RegisterOutFieldPin21EnumType = true

	RegisterOutFieldPin21Shift = 21
	RegisterOutFieldPin21Mask  = 0x200000
)

// GetPin21 Pin 21
func (r *RegisterOutType) GetPin21() RegisterOutFieldPin21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin21Mask) != 0
}

// SetPin21 Pin 21
func (r *RegisterOutType) SetPin21(value RegisterOutFieldPin21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin21Mask)
	}
}

type RegisterOutFieldPin22EnumType bool

const (
	// RegisterOutFieldPin22EnumLow Pin driver is low
	RegisterOutFieldPin22EnumLow RegisterOutFieldPin22EnumType = false

	// RegisterOutFieldPin22EnumHigh Pin driver is high
	RegisterOutFieldPin22EnumHigh RegisterOutFieldPin22EnumType = true

	RegisterOutFieldPin22Shift = 22
	RegisterOutFieldPin22Mask  = 0x400000
)

// GetPin22 Pin 22
func (r *RegisterOutType) GetPin22() RegisterOutFieldPin22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin22Mask) != 0
}

// SetPin22 Pin 22
func (r *RegisterOutType) SetPin22(value RegisterOutFieldPin22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin22Mask)
	}
}

type RegisterOutFieldPin23EnumType bool

const (
	// RegisterOutFieldPin23EnumLow Pin driver is low
	RegisterOutFieldPin23EnumLow RegisterOutFieldPin23EnumType = false

	// RegisterOutFieldPin23EnumHigh Pin driver is high
	RegisterOutFieldPin23EnumHigh RegisterOutFieldPin23EnumType = true

	RegisterOutFieldPin23Shift = 23
	RegisterOutFieldPin23Mask  = 0x800000
)

// GetPin23 Pin 23
func (r *RegisterOutType) GetPin23() RegisterOutFieldPin23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin23Mask) != 0
}

// SetPin23 Pin 23
func (r *RegisterOutType) SetPin23(value RegisterOutFieldPin23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin23Mask)
	}
}

type RegisterOutFieldPin24EnumType bool

const (
	// RegisterOutFieldPin24EnumLow Pin driver is low
	RegisterOutFieldPin24EnumLow RegisterOutFieldPin24EnumType = false

	// RegisterOutFieldPin24EnumHigh Pin driver is high
	RegisterOutFieldPin24EnumHigh RegisterOutFieldPin24EnumType = true

	RegisterOutFieldPin24Shift = 24
	RegisterOutFieldPin24Mask  = 0x1000000
)

// GetPin24 Pin 24
func (r *RegisterOutType) GetPin24() RegisterOutFieldPin24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin24Mask) != 0
}

// SetPin24 Pin 24
func (r *RegisterOutType) SetPin24(value RegisterOutFieldPin24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin24Mask)
	}
}

type RegisterOutFieldPin25EnumType bool

const (
	// RegisterOutFieldPin25EnumLow Pin driver is low
	RegisterOutFieldPin25EnumLow RegisterOutFieldPin25EnumType = false

	// RegisterOutFieldPin25EnumHigh Pin driver is high
	RegisterOutFieldPin25EnumHigh RegisterOutFieldPin25EnumType = true

	RegisterOutFieldPin25Shift = 25
	RegisterOutFieldPin25Mask  = 0x2000000
)

// GetPin25 Pin 25
func (r *RegisterOutType) GetPin25() RegisterOutFieldPin25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin25Mask) != 0
}

// SetPin25 Pin 25
func (r *RegisterOutType) SetPin25(value RegisterOutFieldPin25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin25Mask)
	}
}

type RegisterOutFieldPin26EnumType bool

const (
	// RegisterOutFieldPin26EnumLow Pin driver is low
	RegisterOutFieldPin26EnumLow RegisterOutFieldPin26EnumType = false

	// RegisterOutFieldPin26EnumHigh Pin driver is high
	RegisterOutFieldPin26EnumHigh RegisterOutFieldPin26EnumType = true

	RegisterOutFieldPin26Shift = 26
	RegisterOutFieldPin26Mask  = 0x4000000
)

// GetPin26 Pin 26
func (r *RegisterOutType) GetPin26() RegisterOutFieldPin26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin26Mask) != 0
}

// SetPin26 Pin 26
func (r *RegisterOutType) SetPin26(value RegisterOutFieldPin26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin26Mask)
	}
}

type RegisterOutFieldPin27EnumType bool

const (
	// RegisterOutFieldPin27EnumLow Pin driver is low
	RegisterOutFieldPin27EnumLow RegisterOutFieldPin27EnumType = false

	// RegisterOutFieldPin27EnumHigh Pin driver is high
	RegisterOutFieldPin27EnumHigh RegisterOutFieldPin27EnumType = true

	RegisterOutFieldPin27Shift = 27
	RegisterOutFieldPin27Mask  = 0x8000000
)

// GetPin27 Pin 27
func (r *RegisterOutType) GetPin27() RegisterOutFieldPin27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin27Mask) != 0
}

// SetPin27 Pin 27
func (r *RegisterOutType) SetPin27(value RegisterOutFieldPin27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin27Mask)
	}
}

type RegisterOutFieldPin28EnumType bool

const (
	// RegisterOutFieldPin28EnumLow Pin driver is low
	RegisterOutFieldPin28EnumLow RegisterOutFieldPin28EnumType = false

	// RegisterOutFieldPin28EnumHigh Pin driver is high
	RegisterOutFieldPin28EnumHigh RegisterOutFieldPin28EnumType = true

	RegisterOutFieldPin28Shift = 28
	RegisterOutFieldPin28Mask  = 0x10000000
)

// GetPin28 Pin 28
func (r *RegisterOutType) GetPin28() RegisterOutFieldPin28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin28Mask) != 0
}

// SetPin28 Pin 28
func (r *RegisterOutType) SetPin28(value RegisterOutFieldPin28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin28Mask)
	}
}

type RegisterOutFieldPin29EnumType bool

const (
	// RegisterOutFieldPin29EnumLow Pin driver is low
	RegisterOutFieldPin29EnumLow RegisterOutFieldPin29EnumType = false

	// RegisterOutFieldPin29EnumHigh Pin driver is high
	RegisterOutFieldPin29EnumHigh RegisterOutFieldPin29EnumType = true

	RegisterOutFieldPin29Shift = 29
	RegisterOutFieldPin29Mask  = 0x20000000
)

// GetPin29 Pin 29
func (r *RegisterOutType) GetPin29() RegisterOutFieldPin29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin29Mask) != 0
}

// SetPin29 Pin 29
func (r *RegisterOutType) SetPin29(value RegisterOutFieldPin29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin29Mask)
	}
}

type RegisterOutFieldPin30EnumType bool

const (
	// RegisterOutFieldPin30EnumLow Pin driver is low
	RegisterOutFieldPin30EnumLow RegisterOutFieldPin30EnumType = false

	// RegisterOutFieldPin30EnumHigh Pin driver is high
	RegisterOutFieldPin30EnumHigh RegisterOutFieldPin30EnumType = true

	RegisterOutFieldPin30Shift = 30
	RegisterOutFieldPin30Mask  = 0x40000000
)

// GetPin30 Pin 30
func (r *RegisterOutType) GetPin30() RegisterOutFieldPin30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin30Mask) != 0
}

// SetPin30 Pin 30
func (r *RegisterOutType) SetPin30(value RegisterOutFieldPin30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin30Mask)
	}
}

type RegisterOutFieldPin31EnumType bool

const (
	// RegisterOutFieldPin31EnumLow Pin driver is low
	RegisterOutFieldPin31EnumLow RegisterOutFieldPin31EnumType = false

	// RegisterOutFieldPin31EnumHigh Pin driver is high
	RegisterOutFieldPin31EnumHigh RegisterOutFieldPin31EnumType = true

	RegisterOutFieldPin31Shift = 31
	RegisterOutFieldPin31Mask  = 0x80000000
)

// GetPin31 Pin 31
func (r *RegisterOutType) GetPin31() RegisterOutFieldPin31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPin31Mask) != 0
}

// SetPin31 Pin 31
func (r *RegisterOutType) SetPin31(value RegisterOutFieldPin31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPin31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPin31Mask)
	}
}

// RegisterOutsetType Set individual bits in GPIO port
type RegisterOutsetType uint32

func (r *RegisterOutsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterOutsetFieldPin0EnumType bool

const (
	// RegisterOutsetFieldPin0EnumLow Read: pin driver is low
	RegisterOutsetFieldPin0EnumLow RegisterOutsetFieldPin0EnumType = false

	// RegisterOutsetFieldPin0EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin0EnumHigh RegisterOutsetFieldPin0EnumType = true

	// RegisterOutsetFieldPin0EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin0EnumSet RegisterOutsetFieldPin0EnumType = true

	RegisterOutsetFieldPin0Shift = 0
	RegisterOutsetFieldPin0Mask  = 0x1
)

// GetPin0 Pin 0
func (r *RegisterOutsetType) GetPin0() RegisterOutsetFieldPin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin0Mask) != 0
}

// SetPin0 Pin 0
func (r *RegisterOutsetType) SetPin0(value RegisterOutsetFieldPin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin0Mask)
	}
}

type RegisterOutsetFieldPin1EnumType bool

const (
	// RegisterOutsetFieldPin1EnumLow Read: pin driver is low
	RegisterOutsetFieldPin1EnumLow RegisterOutsetFieldPin1EnumType = false

	// RegisterOutsetFieldPin1EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin1EnumHigh RegisterOutsetFieldPin1EnumType = true

	// RegisterOutsetFieldPin1EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin1EnumSet RegisterOutsetFieldPin1EnumType = true

	RegisterOutsetFieldPin1Shift = 1
	RegisterOutsetFieldPin1Mask  = 0x2
)

// GetPin1 Pin 1
func (r *RegisterOutsetType) GetPin1() RegisterOutsetFieldPin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin1Mask) != 0
}

// SetPin1 Pin 1
func (r *RegisterOutsetType) SetPin1(value RegisterOutsetFieldPin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin1Mask)
	}
}

type RegisterOutsetFieldPin2EnumType bool

const (
	// RegisterOutsetFieldPin2EnumLow Read: pin driver is low
	RegisterOutsetFieldPin2EnumLow RegisterOutsetFieldPin2EnumType = false

	// RegisterOutsetFieldPin2EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin2EnumHigh RegisterOutsetFieldPin2EnumType = true

	// RegisterOutsetFieldPin2EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin2EnumSet RegisterOutsetFieldPin2EnumType = true

	RegisterOutsetFieldPin2Shift = 2
	RegisterOutsetFieldPin2Mask  = 0x4
)

// GetPin2 Pin 2
func (r *RegisterOutsetType) GetPin2() RegisterOutsetFieldPin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin2Mask) != 0
}

// SetPin2 Pin 2
func (r *RegisterOutsetType) SetPin2(value RegisterOutsetFieldPin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin2Mask)
	}
}

type RegisterOutsetFieldPin3EnumType bool

const (
	// RegisterOutsetFieldPin3EnumLow Read: pin driver is low
	RegisterOutsetFieldPin3EnumLow RegisterOutsetFieldPin3EnumType = false

	// RegisterOutsetFieldPin3EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin3EnumHigh RegisterOutsetFieldPin3EnumType = true

	// RegisterOutsetFieldPin3EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin3EnumSet RegisterOutsetFieldPin3EnumType = true

	RegisterOutsetFieldPin3Shift = 3
	RegisterOutsetFieldPin3Mask  = 0x8
)

// GetPin3 Pin 3
func (r *RegisterOutsetType) GetPin3() RegisterOutsetFieldPin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin3Mask) != 0
}

// SetPin3 Pin 3
func (r *RegisterOutsetType) SetPin3(value RegisterOutsetFieldPin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin3Mask)
	}
}

type RegisterOutsetFieldPin4EnumType bool

const (
	// RegisterOutsetFieldPin4EnumLow Read: pin driver is low
	RegisterOutsetFieldPin4EnumLow RegisterOutsetFieldPin4EnumType = false

	// RegisterOutsetFieldPin4EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin4EnumHigh RegisterOutsetFieldPin4EnumType = true

	// RegisterOutsetFieldPin4EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin4EnumSet RegisterOutsetFieldPin4EnumType = true

	RegisterOutsetFieldPin4Shift = 4
	RegisterOutsetFieldPin4Mask  = 0x10
)

// GetPin4 Pin 4
func (r *RegisterOutsetType) GetPin4() RegisterOutsetFieldPin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin4Mask) != 0
}

// SetPin4 Pin 4
func (r *RegisterOutsetType) SetPin4(value RegisterOutsetFieldPin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin4Mask)
	}
}

type RegisterOutsetFieldPin5EnumType bool

const (
	// RegisterOutsetFieldPin5EnumLow Read: pin driver is low
	RegisterOutsetFieldPin5EnumLow RegisterOutsetFieldPin5EnumType = false

	// RegisterOutsetFieldPin5EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin5EnumHigh RegisterOutsetFieldPin5EnumType = true

	// RegisterOutsetFieldPin5EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin5EnumSet RegisterOutsetFieldPin5EnumType = true

	RegisterOutsetFieldPin5Shift = 5
	RegisterOutsetFieldPin5Mask  = 0x20
)

// GetPin5 Pin 5
func (r *RegisterOutsetType) GetPin5() RegisterOutsetFieldPin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin5Mask) != 0
}

// SetPin5 Pin 5
func (r *RegisterOutsetType) SetPin5(value RegisterOutsetFieldPin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin5Mask)
	}
}

type RegisterOutsetFieldPin6EnumType bool

const (
	// RegisterOutsetFieldPin6EnumLow Read: pin driver is low
	RegisterOutsetFieldPin6EnumLow RegisterOutsetFieldPin6EnumType = false

	// RegisterOutsetFieldPin6EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin6EnumHigh RegisterOutsetFieldPin6EnumType = true

	// RegisterOutsetFieldPin6EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin6EnumSet RegisterOutsetFieldPin6EnumType = true

	RegisterOutsetFieldPin6Shift = 6
	RegisterOutsetFieldPin6Mask  = 0x40
)

// GetPin6 Pin 6
func (r *RegisterOutsetType) GetPin6() RegisterOutsetFieldPin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin6Mask) != 0
}

// SetPin6 Pin 6
func (r *RegisterOutsetType) SetPin6(value RegisterOutsetFieldPin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin6Mask)
	}
}

type RegisterOutsetFieldPin7EnumType bool

const (
	// RegisterOutsetFieldPin7EnumLow Read: pin driver is low
	RegisterOutsetFieldPin7EnumLow RegisterOutsetFieldPin7EnumType = false

	// RegisterOutsetFieldPin7EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin7EnumHigh RegisterOutsetFieldPin7EnumType = true

	// RegisterOutsetFieldPin7EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin7EnumSet RegisterOutsetFieldPin7EnumType = true

	RegisterOutsetFieldPin7Shift = 7
	RegisterOutsetFieldPin7Mask  = 0x80
)

// GetPin7 Pin 7
func (r *RegisterOutsetType) GetPin7() RegisterOutsetFieldPin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin7Mask) != 0
}

// SetPin7 Pin 7
func (r *RegisterOutsetType) SetPin7(value RegisterOutsetFieldPin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin7Mask)
	}
}

type RegisterOutsetFieldPin8EnumType bool

const (
	// RegisterOutsetFieldPin8EnumLow Read: pin driver is low
	RegisterOutsetFieldPin8EnumLow RegisterOutsetFieldPin8EnumType = false

	// RegisterOutsetFieldPin8EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin8EnumHigh RegisterOutsetFieldPin8EnumType = true

	// RegisterOutsetFieldPin8EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin8EnumSet RegisterOutsetFieldPin8EnumType = true

	RegisterOutsetFieldPin8Shift = 8
	RegisterOutsetFieldPin8Mask  = 0x100
)

// GetPin8 Pin 8
func (r *RegisterOutsetType) GetPin8() RegisterOutsetFieldPin8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin8Mask) != 0
}

// SetPin8 Pin 8
func (r *RegisterOutsetType) SetPin8(value RegisterOutsetFieldPin8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin8Mask)
	}
}

type RegisterOutsetFieldPin9EnumType bool

const (
	// RegisterOutsetFieldPin9EnumLow Read: pin driver is low
	RegisterOutsetFieldPin9EnumLow RegisterOutsetFieldPin9EnumType = false

	// RegisterOutsetFieldPin9EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin9EnumHigh RegisterOutsetFieldPin9EnumType = true

	// RegisterOutsetFieldPin9EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin9EnumSet RegisterOutsetFieldPin9EnumType = true

	RegisterOutsetFieldPin9Shift = 9
	RegisterOutsetFieldPin9Mask  = 0x200
)

// GetPin9 Pin 9
func (r *RegisterOutsetType) GetPin9() RegisterOutsetFieldPin9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin9Mask) != 0
}

// SetPin9 Pin 9
func (r *RegisterOutsetType) SetPin9(value RegisterOutsetFieldPin9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin9Mask)
	}
}

type RegisterOutsetFieldPin10EnumType bool

const (
	// RegisterOutsetFieldPin10EnumLow Read: pin driver is low
	RegisterOutsetFieldPin10EnumLow RegisterOutsetFieldPin10EnumType = false

	// RegisterOutsetFieldPin10EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin10EnumHigh RegisterOutsetFieldPin10EnumType = true

	// RegisterOutsetFieldPin10EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin10EnumSet RegisterOutsetFieldPin10EnumType = true

	RegisterOutsetFieldPin10Shift = 10
	RegisterOutsetFieldPin10Mask  = 0x400
)

// GetPin10 Pin 10
func (r *RegisterOutsetType) GetPin10() RegisterOutsetFieldPin10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin10Mask) != 0
}

// SetPin10 Pin 10
func (r *RegisterOutsetType) SetPin10(value RegisterOutsetFieldPin10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin10Mask)
	}
}

type RegisterOutsetFieldPin11EnumType bool

const (
	// RegisterOutsetFieldPin11EnumLow Read: pin driver is low
	RegisterOutsetFieldPin11EnumLow RegisterOutsetFieldPin11EnumType = false

	// RegisterOutsetFieldPin11EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin11EnumHigh RegisterOutsetFieldPin11EnumType = true

	// RegisterOutsetFieldPin11EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin11EnumSet RegisterOutsetFieldPin11EnumType = true

	RegisterOutsetFieldPin11Shift = 11
	RegisterOutsetFieldPin11Mask  = 0x800
)

// GetPin11 Pin 11
func (r *RegisterOutsetType) GetPin11() RegisterOutsetFieldPin11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin11Mask) != 0
}

// SetPin11 Pin 11
func (r *RegisterOutsetType) SetPin11(value RegisterOutsetFieldPin11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin11Mask)
	}
}

type RegisterOutsetFieldPin12EnumType bool

const (
	// RegisterOutsetFieldPin12EnumLow Read: pin driver is low
	RegisterOutsetFieldPin12EnumLow RegisterOutsetFieldPin12EnumType = false

	// RegisterOutsetFieldPin12EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin12EnumHigh RegisterOutsetFieldPin12EnumType = true

	// RegisterOutsetFieldPin12EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin12EnumSet RegisterOutsetFieldPin12EnumType = true

	RegisterOutsetFieldPin12Shift = 12
	RegisterOutsetFieldPin12Mask  = 0x1000
)

// GetPin12 Pin 12
func (r *RegisterOutsetType) GetPin12() RegisterOutsetFieldPin12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin12Mask) != 0
}

// SetPin12 Pin 12
func (r *RegisterOutsetType) SetPin12(value RegisterOutsetFieldPin12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin12Mask)
	}
}

type RegisterOutsetFieldPin13EnumType bool

const (
	// RegisterOutsetFieldPin13EnumLow Read: pin driver is low
	RegisterOutsetFieldPin13EnumLow RegisterOutsetFieldPin13EnumType = false

	// RegisterOutsetFieldPin13EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin13EnumHigh RegisterOutsetFieldPin13EnumType = true

	// RegisterOutsetFieldPin13EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin13EnumSet RegisterOutsetFieldPin13EnumType = true

	RegisterOutsetFieldPin13Shift = 13
	RegisterOutsetFieldPin13Mask  = 0x2000
)

// GetPin13 Pin 13
func (r *RegisterOutsetType) GetPin13() RegisterOutsetFieldPin13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin13Mask) != 0
}

// SetPin13 Pin 13
func (r *RegisterOutsetType) SetPin13(value RegisterOutsetFieldPin13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin13Mask)
	}
}

type RegisterOutsetFieldPin14EnumType bool

const (
	// RegisterOutsetFieldPin14EnumLow Read: pin driver is low
	RegisterOutsetFieldPin14EnumLow RegisterOutsetFieldPin14EnumType = false

	// RegisterOutsetFieldPin14EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin14EnumHigh RegisterOutsetFieldPin14EnumType = true

	// RegisterOutsetFieldPin14EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin14EnumSet RegisterOutsetFieldPin14EnumType = true

	RegisterOutsetFieldPin14Shift = 14
	RegisterOutsetFieldPin14Mask  = 0x4000
)

// GetPin14 Pin 14
func (r *RegisterOutsetType) GetPin14() RegisterOutsetFieldPin14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin14Mask) != 0
}

// SetPin14 Pin 14
func (r *RegisterOutsetType) SetPin14(value RegisterOutsetFieldPin14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin14Mask)
	}
}

type RegisterOutsetFieldPin15EnumType bool

const (
	// RegisterOutsetFieldPin15EnumLow Read: pin driver is low
	RegisterOutsetFieldPin15EnumLow RegisterOutsetFieldPin15EnumType = false

	// RegisterOutsetFieldPin15EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin15EnumHigh RegisterOutsetFieldPin15EnumType = true

	// RegisterOutsetFieldPin15EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin15EnumSet RegisterOutsetFieldPin15EnumType = true

	RegisterOutsetFieldPin15Shift = 15
	RegisterOutsetFieldPin15Mask  = 0x8000
)

// GetPin15 Pin 15
func (r *RegisterOutsetType) GetPin15() RegisterOutsetFieldPin15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin15Mask) != 0
}

// SetPin15 Pin 15
func (r *RegisterOutsetType) SetPin15(value RegisterOutsetFieldPin15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin15Mask)
	}
}

type RegisterOutsetFieldPin16EnumType bool

const (
	// RegisterOutsetFieldPin16EnumLow Read: pin driver is low
	RegisterOutsetFieldPin16EnumLow RegisterOutsetFieldPin16EnumType = false

	// RegisterOutsetFieldPin16EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin16EnumHigh RegisterOutsetFieldPin16EnumType = true

	// RegisterOutsetFieldPin16EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin16EnumSet RegisterOutsetFieldPin16EnumType = true

	RegisterOutsetFieldPin16Shift = 16
	RegisterOutsetFieldPin16Mask  = 0x10000
)

// GetPin16 Pin 16
func (r *RegisterOutsetType) GetPin16() RegisterOutsetFieldPin16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin16Mask) != 0
}

// SetPin16 Pin 16
func (r *RegisterOutsetType) SetPin16(value RegisterOutsetFieldPin16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin16Mask)
	}
}

type RegisterOutsetFieldPin17EnumType bool

const (
	// RegisterOutsetFieldPin17EnumLow Read: pin driver is low
	RegisterOutsetFieldPin17EnumLow RegisterOutsetFieldPin17EnumType = false

	// RegisterOutsetFieldPin17EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin17EnumHigh RegisterOutsetFieldPin17EnumType = true

	// RegisterOutsetFieldPin17EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin17EnumSet RegisterOutsetFieldPin17EnumType = true

	RegisterOutsetFieldPin17Shift = 17
	RegisterOutsetFieldPin17Mask  = 0x20000
)

// GetPin17 Pin 17
func (r *RegisterOutsetType) GetPin17() RegisterOutsetFieldPin17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin17Mask) != 0
}

// SetPin17 Pin 17
func (r *RegisterOutsetType) SetPin17(value RegisterOutsetFieldPin17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin17Mask)
	}
}

type RegisterOutsetFieldPin18EnumType bool

const (
	// RegisterOutsetFieldPin18EnumLow Read: pin driver is low
	RegisterOutsetFieldPin18EnumLow RegisterOutsetFieldPin18EnumType = false

	// RegisterOutsetFieldPin18EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin18EnumHigh RegisterOutsetFieldPin18EnumType = true

	// RegisterOutsetFieldPin18EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin18EnumSet RegisterOutsetFieldPin18EnumType = true

	RegisterOutsetFieldPin18Shift = 18
	RegisterOutsetFieldPin18Mask  = 0x40000
)

// GetPin18 Pin 18
func (r *RegisterOutsetType) GetPin18() RegisterOutsetFieldPin18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin18Mask) != 0
}

// SetPin18 Pin 18
func (r *RegisterOutsetType) SetPin18(value RegisterOutsetFieldPin18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin18Mask)
	}
}

type RegisterOutsetFieldPin19EnumType bool

const (
	// RegisterOutsetFieldPin19EnumLow Read: pin driver is low
	RegisterOutsetFieldPin19EnumLow RegisterOutsetFieldPin19EnumType = false

	// RegisterOutsetFieldPin19EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin19EnumHigh RegisterOutsetFieldPin19EnumType = true

	// RegisterOutsetFieldPin19EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin19EnumSet RegisterOutsetFieldPin19EnumType = true

	RegisterOutsetFieldPin19Shift = 19
	RegisterOutsetFieldPin19Mask  = 0x80000
)

// GetPin19 Pin 19
func (r *RegisterOutsetType) GetPin19() RegisterOutsetFieldPin19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin19Mask) != 0
}

// SetPin19 Pin 19
func (r *RegisterOutsetType) SetPin19(value RegisterOutsetFieldPin19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin19Mask)
	}
}

type RegisterOutsetFieldPin20EnumType bool

const (
	// RegisterOutsetFieldPin20EnumLow Read: pin driver is low
	RegisterOutsetFieldPin20EnumLow RegisterOutsetFieldPin20EnumType = false

	// RegisterOutsetFieldPin20EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin20EnumHigh RegisterOutsetFieldPin20EnumType = true

	// RegisterOutsetFieldPin20EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin20EnumSet RegisterOutsetFieldPin20EnumType = true

	RegisterOutsetFieldPin20Shift = 20
	RegisterOutsetFieldPin20Mask  = 0x100000
)

// GetPin20 Pin 20
func (r *RegisterOutsetType) GetPin20() RegisterOutsetFieldPin20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin20Mask) != 0
}

// SetPin20 Pin 20
func (r *RegisterOutsetType) SetPin20(value RegisterOutsetFieldPin20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin20Mask)
	}
}

type RegisterOutsetFieldPin21EnumType bool

const (
	// RegisterOutsetFieldPin21EnumLow Read: pin driver is low
	RegisterOutsetFieldPin21EnumLow RegisterOutsetFieldPin21EnumType = false

	// RegisterOutsetFieldPin21EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin21EnumHigh RegisterOutsetFieldPin21EnumType = true

	// RegisterOutsetFieldPin21EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin21EnumSet RegisterOutsetFieldPin21EnumType = true

	RegisterOutsetFieldPin21Shift = 21
	RegisterOutsetFieldPin21Mask  = 0x200000
)

// GetPin21 Pin 21
func (r *RegisterOutsetType) GetPin21() RegisterOutsetFieldPin21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin21Mask) != 0
}

// SetPin21 Pin 21
func (r *RegisterOutsetType) SetPin21(value RegisterOutsetFieldPin21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin21Mask)
	}
}

type RegisterOutsetFieldPin22EnumType bool

const (
	// RegisterOutsetFieldPin22EnumLow Read: pin driver is low
	RegisterOutsetFieldPin22EnumLow RegisterOutsetFieldPin22EnumType = false

	// RegisterOutsetFieldPin22EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin22EnumHigh RegisterOutsetFieldPin22EnumType = true

	// RegisterOutsetFieldPin22EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin22EnumSet RegisterOutsetFieldPin22EnumType = true

	RegisterOutsetFieldPin22Shift = 22
	RegisterOutsetFieldPin22Mask  = 0x400000
)

// GetPin22 Pin 22
func (r *RegisterOutsetType) GetPin22() RegisterOutsetFieldPin22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin22Mask) != 0
}

// SetPin22 Pin 22
func (r *RegisterOutsetType) SetPin22(value RegisterOutsetFieldPin22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin22Mask)
	}
}

type RegisterOutsetFieldPin23EnumType bool

const (
	// RegisterOutsetFieldPin23EnumLow Read: pin driver is low
	RegisterOutsetFieldPin23EnumLow RegisterOutsetFieldPin23EnumType = false

	// RegisterOutsetFieldPin23EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin23EnumHigh RegisterOutsetFieldPin23EnumType = true

	// RegisterOutsetFieldPin23EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin23EnumSet RegisterOutsetFieldPin23EnumType = true

	RegisterOutsetFieldPin23Shift = 23
	RegisterOutsetFieldPin23Mask  = 0x800000
)

// GetPin23 Pin 23
func (r *RegisterOutsetType) GetPin23() RegisterOutsetFieldPin23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin23Mask) != 0
}

// SetPin23 Pin 23
func (r *RegisterOutsetType) SetPin23(value RegisterOutsetFieldPin23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin23Mask)
	}
}

type RegisterOutsetFieldPin24EnumType bool

const (
	// RegisterOutsetFieldPin24EnumLow Read: pin driver is low
	RegisterOutsetFieldPin24EnumLow RegisterOutsetFieldPin24EnumType = false

	// RegisterOutsetFieldPin24EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin24EnumHigh RegisterOutsetFieldPin24EnumType = true

	// RegisterOutsetFieldPin24EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin24EnumSet RegisterOutsetFieldPin24EnumType = true

	RegisterOutsetFieldPin24Shift = 24
	RegisterOutsetFieldPin24Mask  = 0x1000000
)

// GetPin24 Pin 24
func (r *RegisterOutsetType) GetPin24() RegisterOutsetFieldPin24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin24Mask) != 0
}

// SetPin24 Pin 24
func (r *RegisterOutsetType) SetPin24(value RegisterOutsetFieldPin24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin24Mask)
	}
}

type RegisterOutsetFieldPin25EnumType bool

const (
	// RegisterOutsetFieldPin25EnumLow Read: pin driver is low
	RegisterOutsetFieldPin25EnumLow RegisterOutsetFieldPin25EnumType = false

	// RegisterOutsetFieldPin25EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin25EnumHigh RegisterOutsetFieldPin25EnumType = true

	// RegisterOutsetFieldPin25EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin25EnumSet RegisterOutsetFieldPin25EnumType = true

	RegisterOutsetFieldPin25Shift = 25
	RegisterOutsetFieldPin25Mask  = 0x2000000
)

// GetPin25 Pin 25
func (r *RegisterOutsetType) GetPin25() RegisterOutsetFieldPin25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin25Mask) != 0
}

// SetPin25 Pin 25
func (r *RegisterOutsetType) SetPin25(value RegisterOutsetFieldPin25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin25Mask)
	}
}

type RegisterOutsetFieldPin26EnumType bool

const (
	// RegisterOutsetFieldPin26EnumLow Read: pin driver is low
	RegisterOutsetFieldPin26EnumLow RegisterOutsetFieldPin26EnumType = false

	// RegisterOutsetFieldPin26EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin26EnumHigh RegisterOutsetFieldPin26EnumType = true

	// RegisterOutsetFieldPin26EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin26EnumSet RegisterOutsetFieldPin26EnumType = true

	RegisterOutsetFieldPin26Shift = 26
	RegisterOutsetFieldPin26Mask  = 0x4000000
)

// GetPin26 Pin 26
func (r *RegisterOutsetType) GetPin26() RegisterOutsetFieldPin26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin26Mask) != 0
}

// SetPin26 Pin 26
func (r *RegisterOutsetType) SetPin26(value RegisterOutsetFieldPin26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin26Mask)
	}
}

type RegisterOutsetFieldPin27EnumType bool

const (
	// RegisterOutsetFieldPin27EnumLow Read: pin driver is low
	RegisterOutsetFieldPin27EnumLow RegisterOutsetFieldPin27EnumType = false

	// RegisterOutsetFieldPin27EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin27EnumHigh RegisterOutsetFieldPin27EnumType = true

	// RegisterOutsetFieldPin27EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin27EnumSet RegisterOutsetFieldPin27EnumType = true

	RegisterOutsetFieldPin27Shift = 27
	RegisterOutsetFieldPin27Mask  = 0x8000000
)

// GetPin27 Pin 27
func (r *RegisterOutsetType) GetPin27() RegisterOutsetFieldPin27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin27Mask) != 0
}

// SetPin27 Pin 27
func (r *RegisterOutsetType) SetPin27(value RegisterOutsetFieldPin27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin27Mask)
	}
}

type RegisterOutsetFieldPin28EnumType bool

const (
	// RegisterOutsetFieldPin28EnumLow Read: pin driver is low
	RegisterOutsetFieldPin28EnumLow RegisterOutsetFieldPin28EnumType = false

	// RegisterOutsetFieldPin28EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin28EnumHigh RegisterOutsetFieldPin28EnumType = true

	// RegisterOutsetFieldPin28EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin28EnumSet RegisterOutsetFieldPin28EnumType = true

	RegisterOutsetFieldPin28Shift = 28
	RegisterOutsetFieldPin28Mask  = 0x10000000
)

// GetPin28 Pin 28
func (r *RegisterOutsetType) GetPin28() RegisterOutsetFieldPin28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin28Mask) != 0
}

// SetPin28 Pin 28
func (r *RegisterOutsetType) SetPin28(value RegisterOutsetFieldPin28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin28Mask)
	}
}

type RegisterOutsetFieldPin29EnumType bool

const (
	// RegisterOutsetFieldPin29EnumLow Read: pin driver is low
	RegisterOutsetFieldPin29EnumLow RegisterOutsetFieldPin29EnumType = false

	// RegisterOutsetFieldPin29EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin29EnumHigh RegisterOutsetFieldPin29EnumType = true

	// RegisterOutsetFieldPin29EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin29EnumSet RegisterOutsetFieldPin29EnumType = true

	RegisterOutsetFieldPin29Shift = 29
	RegisterOutsetFieldPin29Mask  = 0x20000000
)

// GetPin29 Pin 29
func (r *RegisterOutsetType) GetPin29() RegisterOutsetFieldPin29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin29Mask) != 0
}

// SetPin29 Pin 29
func (r *RegisterOutsetType) SetPin29(value RegisterOutsetFieldPin29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin29Mask)
	}
}

type RegisterOutsetFieldPin30EnumType bool

const (
	// RegisterOutsetFieldPin30EnumLow Read: pin driver is low
	RegisterOutsetFieldPin30EnumLow RegisterOutsetFieldPin30EnumType = false

	// RegisterOutsetFieldPin30EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin30EnumHigh RegisterOutsetFieldPin30EnumType = true

	// RegisterOutsetFieldPin30EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin30EnumSet RegisterOutsetFieldPin30EnumType = true

	RegisterOutsetFieldPin30Shift = 30
	RegisterOutsetFieldPin30Mask  = 0x40000000
)

// GetPin30 Pin 30
func (r *RegisterOutsetType) GetPin30() RegisterOutsetFieldPin30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin30Mask) != 0
}

// SetPin30 Pin 30
func (r *RegisterOutsetType) SetPin30(value RegisterOutsetFieldPin30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin30Mask)
	}
}

type RegisterOutsetFieldPin31EnumType bool

const (
	// RegisterOutsetFieldPin31EnumLow Read: pin driver is low
	RegisterOutsetFieldPin31EnumLow RegisterOutsetFieldPin31EnumType = false

	// RegisterOutsetFieldPin31EnumHigh Read: pin driver is high
	RegisterOutsetFieldPin31EnumHigh RegisterOutsetFieldPin31EnumType = true

	// RegisterOutsetFieldPin31EnumSet Write: a '1' sets the pin high; a '0' has no effect
	RegisterOutsetFieldPin31EnumSet RegisterOutsetFieldPin31EnumType = true

	RegisterOutsetFieldPin31Shift = 31
	RegisterOutsetFieldPin31Mask  = 0x80000000
)

// GetPin31 Pin 31
func (r *RegisterOutsetType) GetPin31() RegisterOutsetFieldPin31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldPin31Mask) != 0
}

// SetPin31 Pin 31
func (r *RegisterOutsetType) SetPin31(value RegisterOutsetFieldPin31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutsetFieldPin31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutsetFieldPin31Mask)
	}
}

// RegisterOutclrType Clear individual bits in GPIO port
type RegisterOutclrType uint32

func (r *RegisterOutclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterOutclrFieldPin0EnumType bool

const (
	// RegisterOutclrFieldPin0EnumLow Read: pin driver is low
	RegisterOutclrFieldPin0EnumLow RegisterOutclrFieldPin0EnumType = false

	// RegisterOutclrFieldPin0EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin0EnumHigh RegisterOutclrFieldPin0EnumType = true

	// RegisterOutclrFieldPin0EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin0EnumClear RegisterOutclrFieldPin0EnumType = true

	RegisterOutclrFieldPin0Shift = 0
	RegisterOutclrFieldPin0Mask  = 0x1
)

// GetPin0 Pin 0
func (r *RegisterOutclrType) GetPin0() RegisterOutclrFieldPin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin0Mask) != 0
}

// SetPin0 Pin 0
func (r *RegisterOutclrType) SetPin0(value RegisterOutclrFieldPin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin0Mask)
	}
}

type RegisterOutclrFieldPin1EnumType bool

const (
	// RegisterOutclrFieldPin1EnumLow Read: pin driver is low
	RegisterOutclrFieldPin1EnumLow RegisterOutclrFieldPin1EnumType = false

	// RegisterOutclrFieldPin1EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin1EnumHigh RegisterOutclrFieldPin1EnumType = true

	// RegisterOutclrFieldPin1EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin1EnumClear RegisterOutclrFieldPin1EnumType = true

	RegisterOutclrFieldPin1Shift = 1
	RegisterOutclrFieldPin1Mask  = 0x2
)

// GetPin1 Pin 1
func (r *RegisterOutclrType) GetPin1() RegisterOutclrFieldPin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin1Mask) != 0
}

// SetPin1 Pin 1
func (r *RegisterOutclrType) SetPin1(value RegisterOutclrFieldPin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin1Mask)
	}
}

type RegisterOutclrFieldPin2EnumType bool

const (
	// RegisterOutclrFieldPin2EnumLow Read: pin driver is low
	RegisterOutclrFieldPin2EnumLow RegisterOutclrFieldPin2EnumType = false

	// RegisterOutclrFieldPin2EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin2EnumHigh RegisterOutclrFieldPin2EnumType = true

	// RegisterOutclrFieldPin2EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin2EnumClear RegisterOutclrFieldPin2EnumType = true

	RegisterOutclrFieldPin2Shift = 2
	RegisterOutclrFieldPin2Mask  = 0x4
)

// GetPin2 Pin 2
func (r *RegisterOutclrType) GetPin2() RegisterOutclrFieldPin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin2Mask) != 0
}

// SetPin2 Pin 2
func (r *RegisterOutclrType) SetPin2(value RegisterOutclrFieldPin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin2Mask)
	}
}

type RegisterOutclrFieldPin3EnumType bool

const (
	// RegisterOutclrFieldPin3EnumLow Read: pin driver is low
	RegisterOutclrFieldPin3EnumLow RegisterOutclrFieldPin3EnumType = false

	// RegisterOutclrFieldPin3EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin3EnumHigh RegisterOutclrFieldPin3EnumType = true

	// RegisterOutclrFieldPin3EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin3EnumClear RegisterOutclrFieldPin3EnumType = true

	RegisterOutclrFieldPin3Shift = 3
	RegisterOutclrFieldPin3Mask  = 0x8
)

// GetPin3 Pin 3
func (r *RegisterOutclrType) GetPin3() RegisterOutclrFieldPin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin3Mask) != 0
}

// SetPin3 Pin 3
func (r *RegisterOutclrType) SetPin3(value RegisterOutclrFieldPin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin3Mask)
	}
}

type RegisterOutclrFieldPin4EnumType bool

const (
	// RegisterOutclrFieldPin4EnumLow Read: pin driver is low
	RegisterOutclrFieldPin4EnumLow RegisterOutclrFieldPin4EnumType = false

	// RegisterOutclrFieldPin4EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin4EnumHigh RegisterOutclrFieldPin4EnumType = true

	// RegisterOutclrFieldPin4EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin4EnumClear RegisterOutclrFieldPin4EnumType = true

	RegisterOutclrFieldPin4Shift = 4
	RegisterOutclrFieldPin4Mask  = 0x10
)

// GetPin4 Pin 4
func (r *RegisterOutclrType) GetPin4() RegisterOutclrFieldPin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin4Mask) != 0
}

// SetPin4 Pin 4
func (r *RegisterOutclrType) SetPin4(value RegisterOutclrFieldPin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin4Mask)
	}
}

type RegisterOutclrFieldPin5EnumType bool

const (
	// RegisterOutclrFieldPin5EnumLow Read: pin driver is low
	RegisterOutclrFieldPin5EnumLow RegisterOutclrFieldPin5EnumType = false

	// RegisterOutclrFieldPin5EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin5EnumHigh RegisterOutclrFieldPin5EnumType = true

	// RegisterOutclrFieldPin5EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin5EnumClear RegisterOutclrFieldPin5EnumType = true

	RegisterOutclrFieldPin5Shift = 5
	RegisterOutclrFieldPin5Mask  = 0x20
)

// GetPin5 Pin 5
func (r *RegisterOutclrType) GetPin5() RegisterOutclrFieldPin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin5Mask) != 0
}

// SetPin5 Pin 5
func (r *RegisterOutclrType) SetPin5(value RegisterOutclrFieldPin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin5Mask)
	}
}

type RegisterOutclrFieldPin6EnumType bool

const (
	// RegisterOutclrFieldPin6EnumLow Read: pin driver is low
	RegisterOutclrFieldPin6EnumLow RegisterOutclrFieldPin6EnumType = false

	// RegisterOutclrFieldPin6EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin6EnumHigh RegisterOutclrFieldPin6EnumType = true

	// RegisterOutclrFieldPin6EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin6EnumClear RegisterOutclrFieldPin6EnumType = true

	RegisterOutclrFieldPin6Shift = 6
	RegisterOutclrFieldPin6Mask  = 0x40
)

// GetPin6 Pin 6
func (r *RegisterOutclrType) GetPin6() RegisterOutclrFieldPin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin6Mask) != 0
}

// SetPin6 Pin 6
func (r *RegisterOutclrType) SetPin6(value RegisterOutclrFieldPin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin6Mask)
	}
}

type RegisterOutclrFieldPin7EnumType bool

const (
	// RegisterOutclrFieldPin7EnumLow Read: pin driver is low
	RegisterOutclrFieldPin7EnumLow RegisterOutclrFieldPin7EnumType = false

	// RegisterOutclrFieldPin7EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin7EnumHigh RegisterOutclrFieldPin7EnumType = true

	// RegisterOutclrFieldPin7EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin7EnumClear RegisterOutclrFieldPin7EnumType = true

	RegisterOutclrFieldPin7Shift = 7
	RegisterOutclrFieldPin7Mask  = 0x80
)

// GetPin7 Pin 7
func (r *RegisterOutclrType) GetPin7() RegisterOutclrFieldPin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin7Mask) != 0
}

// SetPin7 Pin 7
func (r *RegisterOutclrType) SetPin7(value RegisterOutclrFieldPin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin7Mask)
	}
}

type RegisterOutclrFieldPin8EnumType bool

const (
	// RegisterOutclrFieldPin8EnumLow Read: pin driver is low
	RegisterOutclrFieldPin8EnumLow RegisterOutclrFieldPin8EnumType = false

	// RegisterOutclrFieldPin8EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin8EnumHigh RegisterOutclrFieldPin8EnumType = true

	// RegisterOutclrFieldPin8EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin8EnumClear RegisterOutclrFieldPin8EnumType = true

	RegisterOutclrFieldPin8Shift = 8
	RegisterOutclrFieldPin8Mask  = 0x100
)

// GetPin8 Pin 8
func (r *RegisterOutclrType) GetPin8() RegisterOutclrFieldPin8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin8Mask) != 0
}

// SetPin8 Pin 8
func (r *RegisterOutclrType) SetPin8(value RegisterOutclrFieldPin8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin8Mask)
	}
}

type RegisterOutclrFieldPin9EnumType bool

const (
	// RegisterOutclrFieldPin9EnumLow Read: pin driver is low
	RegisterOutclrFieldPin9EnumLow RegisterOutclrFieldPin9EnumType = false

	// RegisterOutclrFieldPin9EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin9EnumHigh RegisterOutclrFieldPin9EnumType = true

	// RegisterOutclrFieldPin9EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin9EnumClear RegisterOutclrFieldPin9EnumType = true

	RegisterOutclrFieldPin9Shift = 9
	RegisterOutclrFieldPin9Mask  = 0x200
)

// GetPin9 Pin 9
func (r *RegisterOutclrType) GetPin9() RegisterOutclrFieldPin9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin9Mask) != 0
}

// SetPin9 Pin 9
func (r *RegisterOutclrType) SetPin9(value RegisterOutclrFieldPin9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin9Mask)
	}
}

type RegisterOutclrFieldPin10EnumType bool

const (
	// RegisterOutclrFieldPin10EnumLow Read: pin driver is low
	RegisterOutclrFieldPin10EnumLow RegisterOutclrFieldPin10EnumType = false

	// RegisterOutclrFieldPin10EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin10EnumHigh RegisterOutclrFieldPin10EnumType = true

	// RegisterOutclrFieldPin10EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin10EnumClear RegisterOutclrFieldPin10EnumType = true

	RegisterOutclrFieldPin10Shift = 10
	RegisterOutclrFieldPin10Mask  = 0x400
)

// GetPin10 Pin 10
func (r *RegisterOutclrType) GetPin10() RegisterOutclrFieldPin10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin10Mask) != 0
}

// SetPin10 Pin 10
func (r *RegisterOutclrType) SetPin10(value RegisterOutclrFieldPin10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin10Mask)
	}
}

type RegisterOutclrFieldPin11EnumType bool

const (
	// RegisterOutclrFieldPin11EnumLow Read: pin driver is low
	RegisterOutclrFieldPin11EnumLow RegisterOutclrFieldPin11EnumType = false

	// RegisterOutclrFieldPin11EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin11EnumHigh RegisterOutclrFieldPin11EnumType = true

	// RegisterOutclrFieldPin11EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin11EnumClear RegisterOutclrFieldPin11EnumType = true

	RegisterOutclrFieldPin11Shift = 11
	RegisterOutclrFieldPin11Mask  = 0x800
)

// GetPin11 Pin 11
func (r *RegisterOutclrType) GetPin11() RegisterOutclrFieldPin11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin11Mask) != 0
}

// SetPin11 Pin 11
func (r *RegisterOutclrType) SetPin11(value RegisterOutclrFieldPin11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin11Mask)
	}
}

type RegisterOutclrFieldPin12EnumType bool

const (
	// RegisterOutclrFieldPin12EnumLow Read: pin driver is low
	RegisterOutclrFieldPin12EnumLow RegisterOutclrFieldPin12EnumType = false

	// RegisterOutclrFieldPin12EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin12EnumHigh RegisterOutclrFieldPin12EnumType = true

	// RegisterOutclrFieldPin12EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin12EnumClear RegisterOutclrFieldPin12EnumType = true

	RegisterOutclrFieldPin12Shift = 12
	RegisterOutclrFieldPin12Mask  = 0x1000
)

// GetPin12 Pin 12
func (r *RegisterOutclrType) GetPin12() RegisterOutclrFieldPin12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin12Mask) != 0
}

// SetPin12 Pin 12
func (r *RegisterOutclrType) SetPin12(value RegisterOutclrFieldPin12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin12Mask)
	}
}

type RegisterOutclrFieldPin13EnumType bool

const (
	// RegisterOutclrFieldPin13EnumLow Read: pin driver is low
	RegisterOutclrFieldPin13EnumLow RegisterOutclrFieldPin13EnumType = false

	// RegisterOutclrFieldPin13EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin13EnumHigh RegisterOutclrFieldPin13EnumType = true

	// RegisterOutclrFieldPin13EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin13EnumClear RegisterOutclrFieldPin13EnumType = true

	RegisterOutclrFieldPin13Shift = 13
	RegisterOutclrFieldPin13Mask  = 0x2000
)

// GetPin13 Pin 13
func (r *RegisterOutclrType) GetPin13() RegisterOutclrFieldPin13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin13Mask) != 0
}

// SetPin13 Pin 13
func (r *RegisterOutclrType) SetPin13(value RegisterOutclrFieldPin13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin13Mask)
	}
}

type RegisterOutclrFieldPin14EnumType bool

const (
	// RegisterOutclrFieldPin14EnumLow Read: pin driver is low
	RegisterOutclrFieldPin14EnumLow RegisterOutclrFieldPin14EnumType = false

	// RegisterOutclrFieldPin14EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin14EnumHigh RegisterOutclrFieldPin14EnumType = true

	// RegisterOutclrFieldPin14EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin14EnumClear RegisterOutclrFieldPin14EnumType = true

	RegisterOutclrFieldPin14Shift = 14
	RegisterOutclrFieldPin14Mask  = 0x4000
)

// GetPin14 Pin 14
func (r *RegisterOutclrType) GetPin14() RegisterOutclrFieldPin14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin14Mask) != 0
}

// SetPin14 Pin 14
func (r *RegisterOutclrType) SetPin14(value RegisterOutclrFieldPin14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin14Mask)
	}
}

type RegisterOutclrFieldPin15EnumType bool

const (
	// RegisterOutclrFieldPin15EnumLow Read: pin driver is low
	RegisterOutclrFieldPin15EnumLow RegisterOutclrFieldPin15EnumType = false

	// RegisterOutclrFieldPin15EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin15EnumHigh RegisterOutclrFieldPin15EnumType = true

	// RegisterOutclrFieldPin15EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin15EnumClear RegisterOutclrFieldPin15EnumType = true

	RegisterOutclrFieldPin15Shift = 15
	RegisterOutclrFieldPin15Mask  = 0x8000
)

// GetPin15 Pin 15
func (r *RegisterOutclrType) GetPin15() RegisterOutclrFieldPin15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin15Mask) != 0
}

// SetPin15 Pin 15
func (r *RegisterOutclrType) SetPin15(value RegisterOutclrFieldPin15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin15Mask)
	}
}

type RegisterOutclrFieldPin16EnumType bool

const (
	// RegisterOutclrFieldPin16EnumLow Read: pin driver is low
	RegisterOutclrFieldPin16EnumLow RegisterOutclrFieldPin16EnumType = false

	// RegisterOutclrFieldPin16EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin16EnumHigh RegisterOutclrFieldPin16EnumType = true

	// RegisterOutclrFieldPin16EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin16EnumClear RegisterOutclrFieldPin16EnumType = true

	RegisterOutclrFieldPin16Shift = 16
	RegisterOutclrFieldPin16Mask  = 0x10000
)

// GetPin16 Pin 16
func (r *RegisterOutclrType) GetPin16() RegisterOutclrFieldPin16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin16Mask) != 0
}

// SetPin16 Pin 16
func (r *RegisterOutclrType) SetPin16(value RegisterOutclrFieldPin16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin16Mask)
	}
}

type RegisterOutclrFieldPin17EnumType bool

const (
	// RegisterOutclrFieldPin17EnumLow Read: pin driver is low
	RegisterOutclrFieldPin17EnumLow RegisterOutclrFieldPin17EnumType = false

	// RegisterOutclrFieldPin17EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin17EnumHigh RegisterOutclrFieldPin17EnumType = true

	// RegisterOutclrFieldPin17EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin17EnumClear RegisterOutclrFieldPin17EnumType = true

	RegisterOutclrFieldPin17Shift = 17
	RegisterOutclrFieldPin17Mask  = 0x20000
)

// GetPin17 Pin 17
func (r *RegisterOutclrType) GetPin17() RegisterOutclrFieldPin17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin17Mask) != 0
}

// SetPin17 Pin 17
func (r *RegisterOutclrType) SetPin17(value RegisterOutclrFieldPin17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin17Mask)
	}
}

type RegisterOutclrFieldPin18EnumType bool

const (
	// RegisterOutclrFieldPin18EnumLow Read: pin driver is low
	RegisterOutclrFieldPin18EnumLow RegisterOutclrFieldPin18EnumType = false

	// RegisterOutclrFieldPin18EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin18EnumHigh RegisterOutclrFieldPin18EnumType = true

	// RegisterOutclrFieldPin18EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin18EnumClear RegisterOutclrFieldPin18EnumType = true

	RegisterOutclrFieldPin18Shift = 18
	RegisterOutclrFieldPin18Mask  = 0x40000
)

// GetPin18 Pin 18
func (r *RegisterOutclrType) GetPin18() RegisterOutclrFieldPin18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin18Mask) != 0
}

// SetPin18 Pin 18
func (r *RegisterOutclrType) SetPin18(value RegisterOutclrFieldPin18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin18Mask)
	}
}

type RegisterOutclrFieldPin19EnumType bool

const (
	// RegisterOutclrFieldPin19EnumLow Read: pin driver is low
	RegisterOutclrFieldPin19EnumLow RegisterOutclrFieldPin19EnumType = false

	// RegisterOutclrFieldPin19EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin19EnumHigh RegisterOutclrFieldPin19EnumType = true

	// RegisterOutclrFieldPin19EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin19EnumClear RegisterOutclrFieldPin19EnumType = true

	RegisterOutclrFieldPin19Shift = 19
	RegisterOutclrFieldPin19Mask  = 0x80000
)

// GetPin19 Pin 19
func (r *RegisterOutclrType) GetPin19() RegisterOutclrFieldPin19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin19Mask) != 0
}

// SetPin19 Pin 19
func (r *RegisterOutclrType) SetPin19(value RegisterOutclrFieldPin19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin19Mask)
	}
}

type RegisterOutclrFieldPin20EnumType bool

const (
	// RegisterOutclrFieldPin20EnumLow Read: pin driver is low
	RegisterOutclrFieldPin20EnumLow RegisterOutclrFieldPin20EnumType = false

	// RegisterOutclrFieldPin20EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin20EnumHigh RegisterOutclrFieldPin20EnumType = true

	// RegisterOutclrFieldPin20EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin20EnumClear RegisterOutclrFieldPin20EnumType = true

	RegisterOutclrFieldPin20Shift = 20
	RegisterOutclrFieldPin20Mask  = 0x100000
)

// GetPin20 Pin 20
func (r *RegisterOutclrType) GetPin20() RegisterOutclrFieldPin20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin20Mask) != 0
}

// SetPin20 Pin 20
func (r *RegisterOutclrType) SetPin20(value RegisterOutclrFieldPin20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin20Mask)
	}
}

type RegisterOutclrFieldPin21EnumType bool

const (
	// RegisterOutclrFieldPin21EnumLow Read: pin driver is low
	RegisterOutclrFieldPin21EnumLow RegisterOutclrFieldPin21EnumType = false

	// RegisterOutclrFieldPin21EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin21EnumHigh RegisterOutclrFieldPin21EnumType = true

	// RegisterOutclrFieldPin21EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin21EnumClear RegisterOutclrFieldPin21EnumType = true

	RegisterOutclrFieldPin21Shift = 21
	RegisterOutclrFieldPin21Mask  = 0x200000
)

// GetPin21 Pin 21
func (r *RegisterOutclrType) GetPin21() RegisterOutclrFieldPin21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin21Mask) != 0
}

// SetPin21 Pin 21
func (r *RegisterOutclrType) SetPin21(value RegisterOutclrFieldPin21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin21Mask)
	}
}

type RegisterOutclrFieldPin22EnumType bool

const (
	// RegisterOutclrFieldPin22EnumLow Read: pin driver is low
	RegisterOutclrFieldPin22EnumLow RegisterOutclrFieldPin22EnumType = false

	// RegisterOutclrFieldPin22EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin22EnumHigh RegisterOutclrFieldPin22EnumType = true

	// RegisterOutclrFieldPin22EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin22EnumClear RegisterOutclrFieldPin22EnumType = true

	RegisterOutclrFieldPin22Shift = 22
	RegisterOutclrFieldPin22Mask  = 0x400000
)

// GetPin22 Pin 22
func (r *RegisterOutclrType) GetPin22() RegisterOutclrFieldPin22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin22Mask) != 0
}

// SetPin22 Pin 22
func (r *RegisterOutclrType) SetPin22(value RegisterOutclrFieldPin22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin22Mask)
	}
}

type RegisterOutclrFieldPin23EnumType bool

const (
	// RegisterOutclrFieldPin23EnumLow Read: pin driver is low
	RegisterOutclrFieldPin23EnumLow RegisterOutclrFieldPin23EnumType = false

	// RegisterOutclrFieldPin23EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin23EnumHigh RegisterOutclrFieldPin23EnumType = true

	// RegisterOutclrFieldPin23EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin23EnumClear RegisterOutclrFieldPin23EnumType = true

	RegisterOutclrFieldPin23Shift = 23
	RegisterOutclrFieldPin23Mask  = 0x800000
)

// GetPin23 Pin 23
func (r *RegisterOutclrType) GetPin23() RegisterOutclrFieldPin23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin23Mask) != 0
}

// SetPin23 Pin 23
func (r *RegisterOutclrType) SetPin23(value RegisterOutclrFieldPin23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin23Mask)
	}
}

type RegisterOutclrFieldPin24EnumType bool

const (
	// RegisterOutclrFieldPin24EnumLow Read: pin driver is low
	RegisterOutclrFieldPin24EnumLow RegisterOutclrFieldPin24EnumType = false

	// RegisterOutclrFieldPin24EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin24EnumHigh RegisterOutclrFieldPin24EnumType = true

	// RegisterOutclrFieldPin24EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin24EnumClear RegisterOutclrFieldPin24EnumType = true

	RegisterOutclrFieldPin24Shift = 24
	RegisterOutclrFieldPin24Mask  = 0x1000000
)

// GetPin24 Pin 24
func (r *RegisterOutclrType) GetPin24() RegisterOutclrFieldPin24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin24Mask) != 0
}

// SetPin24 Pin 24
func (r *RegisterOutclrType) SetPin24(value RegisterOutclrFieldPin24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin24Mask)
	}
}

type RegisterOutclrFieldPin25EnumType bool

const (
	// RegisterOutclrFieldPin25EnumLow Read: pin driver is low
	RegisterOutclrFieldPin25EnumLow RegisterOutclrFieldPin25EnumType = false

	// RegisterOutclrFieldPin25EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin25EnumHigh RegisterOutclrFieldPin25EnumType = true

	// RegisterOutclrFieldPin25EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin25EnumClear RegisterOutclrFieldPin25EnumType = true

	RegisterOutclrFieldPin25Shift = 25
	RegisterOutclrFieldPin25Mask  = 0x2000000
)

// GetPin25 Pin 25
func (r *RegisterOutclrType) GetPin25() RegisterOutclrFieldPin25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin25Mask) != 0
}

// SetPin25 Pin 25
func (r *RegisterOutclrType) SetPin25(value RegisterOutclrFieldPin25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin25Mask)
	}
}

type RegisterOutclrFieldPin26EnumType bool

const (
	// RegisterOutclrFieldPin26EnumLow Read: pin driver is low
	RegisterOutclrFieldPin26EnumLow RegisterOutclrFieldPin26EnumType = false

	// RegisterOutclrFieldPin26EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin26EnumHigh RegisterOutclrFieldPin26EnumType = true

	// RegisterOutclrFieldPin26EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin26EnumClear RegisterOutclrFieldPin26EnumType = true

	RegisterOutclrFieldPin26Shift = 26
	RegisterOutclrFieldPin26Mask  = 0x4000000
)

// GetPin26 Pin 26
func (r *RegisterOutclrType) GetPin26() RegisterOutclrFieldPin26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin26Mask) != 0
}

// SetPin26 Pin 26
func (r *RegisterOutclrType) SetPin26(value RegisterOutclrFieldPin26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin26Mask)
	}
}

type RegisterOutclrFieldPin27EnumType bool

const (
	// RegisterOutclrFieldPin27EnumLow Read: pin driver is low
	RegisterOutclrFieldPin27EnumLow RegisterOutclrFieldPin27EnumType = false

	// RegisterOutclrFieldPin27EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin27EnumHigh RegisterOutclrFieldPin27EnumType = true

	// RegisterOutclrFieldPin27EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin27EnumClear RegisterOutclrFieldPin27EnumType = true

	RegisterOutclrFieldPin27Shift = 27
	RegisterOutclrFieldPin27Mask  = 0x8000000
)

// GetPin27 Pin 27
func (r *RegisterOutclrType) GetPin27() RegisterOutclrFieldPin27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin27Mask) != 0
}

// SetPin27 Pin 27
func (r *RegisterOutclrType) SetPin27(value RegisterOutclrFieldPin27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin27Mask)
	}
}

type RegisterOutclrFieldPin28EnumType bool

const (
	// RegisterOutclrFieldPin28EnumLow Read: pin driver is low
	RegisterOutclrFieldPin28EnumLow RegisterOutclrFieldPin28EnumType = false

	// RegisterOutclrFieldPin28EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin28EnumHigh RegisterOutclrFieldPin28EnumType = true

	// RegisterOutclrFieldPin28EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin28EnumClear RegisterOutclrFieldPin28EnumType = true

	RegisterOutclrFieldPin28Shift = 28
	RegisterOutclrFieldPin28Mask  = 0x10000000
)

// GetPin28 Pin 28
func (r *RegisterOutclrType) GetPin28() RegisterOutclrFieldPin28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin28Mask) != 0
}

// SetPin28 Pin 28
func (r *RegisterOutclrType) SetPin28(value RegisterOutclrFieldPin28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin28Mask)
	}
}

type RegisterOutclrFieldPin29EnumType bool

const (
	// RegisterOutclrFieldPin29EnumLow Read: pin driver is low
	RegisterOutclrFieldPin29EnumLow RegisterOutclrFieldPin29EnumType = false

	// RegisterOutclrFieldPin29EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin29EnumHigh RegisterOutclrFieldPin29EnumType = true

	// RegisterOutclrFieldPin29EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin29EnumClear RegisterOutclrFieldPin29EnumType = true

	RegisterOutclrFieldPin29Shift = 29
	RegisterOutclrFieldPin29Mask  = 0x20000000
)

// GetPin29 Pin 29
func (r *RegisterOutclrType) GetPin29() RegisterOutclrFieldPin29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin29Mask) != 0
}

// SetPin29 Pin 29
func (r *RegisterOutclrType) SetPin29(value RegisterOutclrFieldPin29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin29Mask)
	}
}

type RegisterOutclrFieldPin30EnumType bool

const (
	// RegisterOutclrFieldPin30EnumLow Read: pin driver is low
	RegisterOutclrFieldPin30EnumLow RegisterOutclrFieldPin30EnumType = false

	// RegisterOutclrFieldPin30EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin30EnumHigh RegisterOutclrFieldPin30EnumType = true

	// RegisterOutclrFieldPin30EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin30EnumClear RegisterOutclrFieldPin30EnumType = true

	RegisterOutclrFieldPin30Shift = 30
	RegisterOutclrFieldPin30Mask  = 0x40000000
)

// GetPin30 Pin 30
func (r *RegisterOutclrType) GetPin30() RegisterOutclrFieldPin30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin30Mask) != 0
}

// SetPin30 Pin 30
func (r *RegisterOutclrType) SetPin30(value RegisterOutclrFieldPin30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin30Mask)
	}
}

type RegisterOutclrFieldPin31EnumType bool

const (
	// RegisterOutclrFieldPin31EnumLow Read: pin driver is low
	RegisterOutclrFieldPin31EnumLow RegisterOutclrFieldPin31EnumType = false

	// RegisterOutclrFieldPin31EnumHigh Read: pin driver is high
	RegisterOutclrFieldPin31EnumHigh RegisterOutclrFieldPin31EnumType = true

	// RegisterOutclrFieldPin31EnumClear Write: a '1' sets the pin low; a '0' has no effect
	RegisterOutclrFieldPin31EnumClear RegisterOutclrFieldPin31EnumType = true

	RegisterOutclrFieldPin31Shift = 31
	RegisterOutclrFieldPin31Mask  = 0x80000000
)

// GetPin31 Pin 31
func (r *RegisterOutclrType) GetPin31() RegisterOutclrFieldPin31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldPin31Mask) != 0
}

// SetPin31 Pin 31
func (r *RegisterOutclrType) SetPin31(value RegisterOutclrFieldPin31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutclrFieldPin31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutclrFieldPin31Mask)
	}
}

// RegisterInType Read GPIO port
type RegisterInType uint32

func (r *RegisterInType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterInFieldPin0EnumType bool

const (
	// RegisterInFieldPin0EnumLow Pin input is low
	RegisterInFieldPin0EnumLow RegisterInFieldPin0EnumType = false

	// RegisterInFieldPin0EnumHigh Pin input is high
	RegisterInFieldPin0EnumHigh RegisterInFieldPin0EnumType = true

	RegisterInFieldPin0Shift = 0
	RegisterInFieldPin0Mask  = 0x1
)

// GetPin0 Pin 0
func (r *RegisterInType) GetPin0() RegisterInFieldPin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin0Mask) != 0
}

type RegisterInFieldPin1EnumType bool

const (
	// RegisterInFieldPin1EnumLow Pin input is low
	RegisterInFieldPin1EnumLow RegisterInFieldPin1EnumType = false

	// RegisterInFieldPin1EnumHigh Pin input is high
	RegisterInFieldPin1EnumHigh RegisterInFieldPin1EnumType = true

	RegisterInFieldPin1Shift = 1
	RegisterInFieldPin1Mask  = 0x2
)

// GetPin1 Pin 1
func (r *RegisterInType) GetPin1() RegisterInFieldPin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin1Mask) != 0
}

type RegisterInFieldPin2EnumType bool

const (
	// RegisterInFieldPin2EnumLow Pin input is low
	RegisterInFieldPin2EnumLow RegisterInFieldPin2EnumType = false

	// RegisterInFieldPin2EnumHigh Pin input is high
	RegisterInFieldPin2EnumHigh RegisterInFieldPin2EnumType = true

	RegisterInFieldPin2Shift = 2
	RegisterInFieldPin2Mask  = 0x4
)

// GetPin2 Pin 2
func (r *RegisterInType) GetPin2() RegisterInFieldPin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin2Mask) != 0
}

type RegisterInFieldPin3EnumType bool

const (
	// RegisterInFieldPin3EnumLow Pin input is low
	RegisterInFieldPin3EnumLow RegisterInFieldPin3EnumType = false

	// RegisterInFieldPin3EnumHigh Pin input is high
	RegisterInFieldPin3EnumHigh RegisterInFieldPin3EnumType = true

	RegisterInFieldPin3Shift = 3
	RegisterInFieldPin3Mask  = 0x8
)

// GetPin3 Pin 3
func (r *RegisterInType) GetPin3() RegisterInFieldPin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin3Mask) != 0
}

type RegisterInFieldPin4EnumType bool

const (
	// RegisterInFieldPin4EnumLow Pin input is low
	RegisterInFieldPin4EnumLow RegisterInFieldPin4EnumType = false

	// RegisterInFieldPin4EnumHigh Pin input is high
	RegisterInFieldPin4EnumHigh RegisterInFieldPin4EnumType = true

	RegisterInFieldPin4Shift = 4
	RegisterInFieldPin4Mask  = 0x10
)

// GetPin4 Pin 4
func (r *RegisterInType) GetPin4() RegisterInFieldPin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin4Mask) != 0
}

type RegisterInFieldPin5EnumType bool

const (
	// RegisterInFieldPin5EnumLow Pin input is low
	RegisterInFieldPin5EnumLow RegisterInFieldPin5EnumType = false

	// RegisterInFieldPin5EnumHigh Pin input is high
	RegisterInFieldPin5EnumHigh RegisterInFieldPin5EnumType = true

	RegisterInFieldPin5Shift = 5
	RegisterInFieldPin5Mask  = 0x20
)

// GetPin5 Pin 5
func (r *RegisterInType) GetPin5() RegisterInFieldPin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin5Mask) != 0
}

type RegisterInFieldPin6EnumType bool

const (
	// RegisterInFieldPin6EnumLow Pin input is low
	RegisterInFieldPin6EnumLow RegisterInFieldPin6EnumType = false

	// RegisterInFieldPin6EnumHigh Pin input is high
	RegisterInFieldPin6EnumHigh RegisterInFieldPin6EnumType = true

	RegisterInFieldPin6Shift = 6
	RegisterInFieldPin6Mask  = 0x40
)

// GetPin6 Pin 6
func (r *RegisterInType) GetPin6() RegisterInFieldPin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin6Mask) != 0
}

type RegisterInFieldPin7EnumType bool

const (
	// RegisterInFieldPin7EnumLow Pin input is low
	RegisterInFieldPin7EnumLow RegisterInFieldPin7EnumType = false

	// RegisterInFieldPin7EnumHigh Pin input is high
	RegisterInFieldPin7EnumHigh RegisterInFieldPin7EnumType = true

	RegisterInFieldPin7Shift = 7
	RegisterInFieldPin7Mask  = 0x80
)

// GetPin7 Pin 7
func (r *RegisterInType) GetPin7() RegisterInFieldPin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin7Mask) != 0
}

type RegisterInFieldPin8EnumType bool

const (
	// RegisterInFieldPin8EnumLow Pin input is low
	RegisterInFieldPin8EnumLow RegisterInFieldPin8EnumType = false

	// RegisterInFieldPin8EnumHigh Pin input is high
	RegisterInFieldPin8EnumHigh RegisterInFieldPin8EnumType = true

	RegisterInFieldPin8Shift = 8
	RegisterInFieldPin8Mask  = 0x100
)

// GetPin8 Pin 8
func (r *RegisterInType) GetPin8() RegisterInFieldPin8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin8Mask) != 0
}

type RegisterInFieldPin9EnumType bool

const (
	// RegisterInFieldPin9EnumLow Pin input is low
	RegisterInFieldPin9EnumLow RegisterInFieldPin9EnumType = false

	// RegisterInFieldPin9EnumHigh Pin input is high
	RegisterInFieldPin9EnumHigh RegisterInFieldPin9EnumType = true

	RegisterInFieldPin9Shift = 9
	RegisterInFieldPin9Mask  = 0x200
)

// GetPin9 Pin 9
func (r *RegisterInType) GetPin9() RegisterInFieldPin9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin9Mask) != 0
}

type RegisterInFieldPin10EnumType bool

const (
	// RegisterInFieldPin10EnumLow Pin input is low
	RegisterInFieldPin10EnumLow RegisterInFieldPin10EnumType = false

	// RegisterInFieldPin10EnumHigh Pin input is high
	RegisterInFieldPin10EnumHigh RegisterInFieldPin10EnumType = true

	RegisterInFieldPin10Shift = 10
	RegisterInFieldPin10Mask  = 0x400
)

// GetPin10 Pin 10
func (r *RegisterInType) GetPin10() RegisterInFieldPin10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin10Mask) != 0
}

type RegisterInFieldPin11EnumType bool

const (
	// RegisterInFieldPin11EnumLow Pin input is low
	RegisterInFieldPin11EnumLow RegisterInFieldPin11EnumType = false

	// RegisterInFieldPin11EnumHigh Pin input is high
	RegisterInFieldPin11EnumHigh RegisterInFieldPin11EnumType = true

	RegisterInFieldPin11Shift = 11
	RegisterInFieldPin11Mask  = 0x800
)

// GetPin11 Pin 11
func (r *RegisterInType) GetPin11() RegisterInFieldPin11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin11Mask) != 0
}

type RegisterInFieldPin12EnumType bool

const (
	// RegisterInFieldPin12EnumLow Pin input is low
	RegisterInFieldPin12EnumLow RegisterInFieldPin12EnumType = false

	// RegisterInFieldPin12EnumHigh Pin input is high
	RegisterInFieldPin12EnumHigh RegisterInFieldPin12EnumType = true

	RegisterInFieldPin12Shift = 12
	RegisterInFieldPin12Mask  = 0x1000
)

// GetPin12 Pin 12
func (r *RegisterInType) GetPin12() RegisterInFieldPin12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin12Mask) != 0
}

type RegisterInFieldPin13EnumType bool

const (
	// RegisterInFieldPin13EnumLow Pin input is low
	RegisterInFieldPin13EnumLow RegisterInFieldPin13EnumType = false

	// RegisterInFieldPin13EnumHigh Pin input is high
	RegisterInFieldPin13EnumHigh RegisterInFieldPin13EnumType = true

	RegisterInFieldPin13Shift = 13
	RegisterInFieldPin13Mask  = 0x2000
)

// GetPin13 Pin 13
func (r *RegisterInType) GetPin13() RegisterInFieldPin13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin13Mask) != 0
}

type RegisterInFieldPin14EnumType bool

const (
	// RegisterInFieldPin14EnumLow Pin input is low
	RegisterInFieldPin14EnumLow RegisterInFieldPin14EnumType = false

	// RegisterInFieldPin14EnumHigh Pin input is high
	RegisterInFieldPin14EnumHigh RegisterInFieldPin14EnumType = true

	RegisterInFieldPin14Shift = 14
	RegisterInFieldPin14Mask  = 0x4000
)

// GetPin14 Pin 14
func (r *RegisterInType) GetPin14() RegisterInFieldPin14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin14Mask) != 0
}

type RegisterInFieldPin15EnumType bool

const (
	// RegisterInFieldPin15EnumLow Pin input is low
	RegisterInFieldPin15EnumLow RegisterInFieldPin15EnumType = false

	// RegisterInFieldPin15EnumHigh Pin input is high
	RegisterInFieldPin15EnumHigh RegisterInFieldPin15EnumType = true

	RegisterInFieldPin15Shift = 15
	RegisterInFieldPin15Mask  = 0x8000
)

// GetPin15 Pin 15
func (r *RegisterInType) GetPin15() RegisterInFieldPin15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin15Mask) != 0
}

type RegisterInFieldPin16EnumType bool

const (
	// RegisterInFieldPin16EnumLow Pin input is low
	RegisterInFieldPin16EnumLow RegisterInFieldPin16EnumType = false

	// RegisterInFieldPin16EnumHigh Pin input is high
	RegisterInFieldPin16EnumHigh RegisterInFieldPin16EnumType = true

	RegisterInFieldPin16Shift = 16
	RegisterInFieldPin16Mask  = 0x10000
)

// GetPin16 Pin 16
func (r *RegisterInType) GetPin16() RegisterInFieldPin16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin16Mask) != 0
}

type RegisterInFieldPin17EnumType bool

const (
	// RegisterInFieldPin17EnumLow Pin input is low
	RegisterInFieldPin17EnumLow RegisterInFieldPin17EnumType = false

	// RegisterInFieldPin17EnumHigh Pin input is high
	RegisterInFieldPin17EnumHigh RegisterInFieldPin17EnumType = true

	RegisterInFieldPin17Shift = 17
	RegisterInFieldPin17Mask  = 0x20000
)

// GetPin17 Pin 17
func (r *RegisterInType) GetPin17() RegisterInFieldPin17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin17Mask) != 0
}

type RegisterInFieldPin18EnumType bool

const (
	// RegisterInFieldPin18EnumLow Pin input is low
	RegisterInFieldPin18EnumLow RegisterInFieldPin18EnumType = false

	// RegisterInFieldPin18EnumHigh Pin input is high
	RegisterInFieldPin18EnumHigh RegisterInFieldPin18EnumType = true

	RegisterInFieldPin18Shift = 18
	RegisterInFieldPin18Mask  = 0x40000
)

// GetPin18 Pin 18
func (r *RegisterInType) GetPin18() RegisterInFieldPin18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin18Mask) != 0
}

type RegisterInFieldPin19EnumType bool

const (
	// RegisterInFieldPin19EnumLow Pin input is low
	RegisterInFieldPin19EnumLow RegisterInFieldPin19EnumType = false

	// RegisterInFieldPin19EnumHigh Pin input is high
	RegisterInFieldPin19EnumHigh RegisterInFieldPin19EnumType = true

	RegisterInFieldPin19Shift = 19
	RegisterInFieldPin19Mask  = 0x80000
)

// GetPin19 Pin 19
func (r *RegisterInType) GetPin19() RegisterInFieldPin19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin19Mask) != 0
}

type RegisterInFieldPin20EnumType bool

const (
	// RegisterInFieldPin20EnumLow Pin input is low
	RegisterInFieldPin20EnumLow RegisterInFieldPin20EnumType = false

	// RegisterInFieldPin20EnumHigh Pin input is high
	RegisterInFieldPin20EnumHigh RegisterInFieldPin20EnumType = true

	RegisterInFieldPin20Shift = 20
	RegisterInFieldPin20Mask  = 0x100000
)

// GetPin20 Pin 20
func (r *RegisterInType) GetPin20() RegisterInFieldPin20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin20Mask) != 0
}

type RegisterInFieldPin21EnumType bool

const (
	// RegisterInFieldPin21EnumLow Pin input is low
	RegisterInFieldPin21EnumLow RegisterInFieldPin21EnumType = false

	// RegisterInFieldPin21EnumHigh Pin input is high
	RegisterInFieldPin21EnumHigh RegisterInFieldPin21EnumType = true

	RegisterInFieldPin21Shift = 21
	RegisterInFieldPin21Mask  = 0x200000
)

// GetPin21 Pin 21
func (r *RegisterInType) GetPin21() RegisterInFieldPin21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin21Mask) != 0
}

type RegisterInFieldPin22EnumType bool

const (
	// RegisterInFieldPin22EnumLow Pin input is low
	RegisterInFieldPin22EnumLow RegisterInFieldPin22EnumType = false

	// RegisterInFieldPin22EnumHigh Pin input is high
	RegisterInFieldPin22EnumHigh RegisterInFieldPin22EnumType = true

	RegisterInFieldPin22Shift = 22
	RegisterInFieldPin22Mask  = 0x400000
)

// GetPin22 Pin 22
func (r *RegisterInType) GetPin22() RegisterInFieldPin22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin22Mask) != 0
}

type RegisterInFieldPin23EnumType bool

const (
	// RegisterInFieldPin23EnumLow Pin input is low
	RegisterInFieldPin23EnumLow RegisterInFieldPin23EnumType = false

	// RegisterInFieldPin23EnumHigh Pin input is high
	RegisterInFieldPin23EnumHigh RegisterInFieldPin23EnumType = true

	RegisterInFieldPin23Shift = 23
	RegisterInFieldPin23Mask  = 0x800000
)

// GetPin23 Pin 23
func (r *RegisterInType) GetPin23() RegisterInFieldPin23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin23Mask) != 0
}

type RegisterInFieldPin24EnumType bool

const (
	// RegisterInFieldPin24EnumLow Pin input is low
	RegisterInFieldPin24EnumLow RegisterInFieldPin24EnumType = false

	// RegisterInFieldPin24EnumHigh Pin input is high
	RegisterInFieldPin24EnumHigh RegisterInFieldPin24EnumType = true

	RegisterInFieldPin24Shift = 24
	RegisterInFieldPin24Mask  = 0x1000000
)

// GetPin24 Pin 24
func (r *RegisterInType) GetPin24() RegisterInFieldPin24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin24Mask) != 0
}

type RegisterInFieldPin25EnumType bool

const (
	// RegisterInFieldPin25EnumLow Pin input is low
	RegisterInFieldPin25EnumLow RegisterInFieldPin25EnumType = false

	// RegisterInFieldPin25EnumHigh Pin input is high
	RegisterInFieldPin25EnumHigh RegisterInFieldPin25EnumType = true

	RegisterInFieldPin25Shift = 25
	RegisterInFieldPin25Mask  = 0x2000000
)

// GetPin25 Pin 25
func (r *RegisterInType) GetPin25() RegisterInFieldPin25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin25Mask) != 0
}

type RegisterInFieldPin26EnumType bool

const (
	// RegisterInFieldPin26EnumLow Pin input is low
	RegisterInFieldPin26EnumLow RegisterInFieldPin26EnumType = false

	// RegisterInFieldPin26EnumHigh Pin input is high
	RegisterInFieldPin26EnumHigh RegisterInFieldPin26EnumType = true

	RegisterInFieldPin26Shift = 26
	RegisterInFieldPin26Mask  = 0x4000000
)

// GetPin26 Pin 26
func (r *RegisterInType) GetPin26() RegisterInFieldPin26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin26Mask) != 0
}

type RegisterInFieldPin27EnumType bool

const (
	// RegisterInFieldPin27EnumLow Pin input is low
	RegisterInFieldPin27EnumLow RegisterInFieldPin27EnumType = false

	// RegisterInFieldPin27EnumHigh Pin input is high
	RegisterInFieldPin27EnumHigh RegisterInFieldPin27EnumType = true

	RegisterInFieldPin27Shift = 27
	RegisterInFieldPin27Mask  = 0x8000000
)

// GetPin27 Pin 27
func (r *RegisterInType) GetPin27() RegisterInFieldPin27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin27Mask) != 0
}

type RegisterInFieldPin28EnumType bool

const (
	// RegisterInFieldPin28EnumLow Pin input is low
	RegisterInFieldPin28EnumLow RegisterInFieldPin28EnumType = false

	// RegisterInFieldPin28EnumHigh Pin input is high
	RegisterInFieldPin28EnumHigh RegisterInFieldPin28EnumType = true

	RegisterInFieldPin28Shift = 28
	RegisterInFieldPin28Mask  = 0x10000000
)

// GetPin28 Pin 28
func (r *RegisterInType) GetPin28() RegisterInFieldPin28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin28Mask) != 0
}

type RegisterInFieldPin29EnumType bool

const (
	// RegisterInFieldPin29EnumLow Pin input is low
	RegisterInFieldPin29EnumLow RegisterInFieldPin29EnumType = false

	// RegisterInFieldPin29EnumHigh Pin input is high
	RegisterInFieldPin29EnumHigh RegisterInFieldPin29EnumType = true

	RegisterInFieldPin29Shift = 29
	RegisterInFieldPin29Mask  = 0x20000000
)

// GetPin29 Pin 29
func (r *RegisterInType) GetPin29() RegisterInFieldPin29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin29Mask) != 0
}

type RegisterInFieldPin30EnumType bool

const (
	// RegisterInFieldPin30EnumLow Pin input is low
	RegisterInFieldPin30EnumLow RegisterInFieldPin30EnumType = false

	// RegisterInFieldPin30EnumHigh Pin input is high
	RegisterInFieldPin30EnumHigh RegisterInFieldPin30EnumType = true

	RegisterInFieldPin30Shift = 30
	RegisterInFieldPin30Mask  = 0x40000000
)

// GetPin30 Pin 30
func (r *RegisterInType) GetPin30() RegisterInFieldPin30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin30Mask) != 0
}

type RegisterInFieldPin31EnumType bool

const (
	// RegisterInFieldPin31EnumLow Pin input is low
	RegisterInFieldPin31EnumLow RegisterInFieldPin31EnumType = false

	// RegisterInFieldPin31EnumHigh Pin input is high
	RegisterInFieldPin31EnumHigh RegisterInFieldPin31EnumType = true

	RegisterInFieldPin31Shift = 31
	RegisterInFieldPin31Mask  = 0x80000000
)

// GetPin31 Pin 31
func (r *RegisterInType) GetPin31() RegisterInFieldPin31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInFieldPin31Mask) != 0
}

// RegisterDirType Direction of GPIO pins
type RegisterDirType uint32

func (r *RegisterDirType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDirType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDirType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDirType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDirFieldPin0EnumType bool

const (
	// RegisterDirFieldPin0EnumInput Pin set as input
	RegisterDirFieldPin0EnumInput RegisterDirFieldPin0EnumType = false

	// RegisterDirFieldPin0EnumOutput Pin set as output
	RegisterDirFieldPin0EnumOutput RegisterDirFieldPin0EnumType = true

	RegisterDirFieldPin0Shift = 0
	RegisterDirFieldPin0Mask  = 0x1
)

// GetPin0 Pin 0
func (r *RegisterDirType) GetPin0() RegisterDirFieldPin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin0Mask) != 0
}

// SetPin0 Pin 0
func (r *RegisterDirType) SetPin0(value RegisterDirFieldPin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin0Mask)
	}
}

type RegisterDirFieldPin1EnumType bool

const (
	// RegisterDirFieldPin1EnumInput Pin set as input
	RegisterDirFieldPin1EnumInput RegisterDirFieldPin1EnumType = false

	// RegisterDirFieldPin1EnumOutput Pin set as output
	RegisterDirFieldPin1EnumOutput RegisterDirFieldPin1EnumType = true

	RegisterDirFieldPin1Shift = 1
	RegisterDirFieldPin1Mask  = 0x2
)

// GetPin1 Pin 1
func (r *RegisterDirType) GetPin1() RegisterDirFieldPin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin1Mask) != 0
}

// SetPin1 Pin 1
func (r *RegisterDirType) SetPin1(value RegisterDirFieldPin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin1Mask)
	}
}

type RegisterDirFieldPin2EnumType bool

const (
	// RegisterDirFieldPin2EnumInput Pin set as input
	RegisterDirFieldPin2EnumInput RegisterDirFieldPin2EnumType = false

	// RegisterDirFieldPin2EnumOutput Pin set as output
	RegisterDirFieldPin2EnumOutput RegisterDirFieldPin2EnumType = true

	RegisterDirFieldPin2Shift = 2
	RegisterDirFieldPin2Mask  = 0x4
)

// GetPin2 Pin 2
func (r *RegisterDirType) GetPin2() RegisterDirFieldPin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin2Mask) != 0
}

// SetPin2 Pin 2
func (r *RegisterDirType) SetPin2(value RegisterDirFieldPin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin2Mask)
	}
}

type RegisterDirFieldPin3EnumType bool

const (
	// RegisterDirFieldPin3EnumInput Pin set as input
	RegisterDirFieldPin3EnumInput RegisterDirFieldPin3EnumType = false

	// RegisterDirFieldPin3EnumOutput Pin set as output
	RegisterDirFieldPin3EnumOutput RegisterDirFieldPin3EnumType = true

	RegisterDirFieldPin3Shift = 3
	RegisterDirFieldPin3Mask  = 0x8
)

// GetPin3 Pin 3
func (r *RegisterDirType) GetPin3() RegisterDirFieldPin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin3Mask) != 0
}

// SetPin3 Pin 3
func (r *RegisterDirType) SetPin3(value RegisterDirFieldPin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin3Mask)
	}
}

type RegisterDirFieldPin4EnumType bool

const (
	// RegisterDirFieldPin4EnumInput Pin set as input
	RegisterDirFieldPin4EnumInput RegisterDirFieldPin4EnumType = false

	// RegisterDirFieldPin4EnumOutput Pin set as output
	RegisterDirFieldPin4EnumOutput RegisterDirFieldPin4EnumType = true

	RegisterDirFieldPin4Shift = 4
	RegisterDirFieldPin4Mask  = 0x10
)

// GetPin4 Pin 4
func (r *RegisterDirType) GetPin4() RegisterDirFieldPin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin4Mask) != 0
}

// SetPin4 Pin 4
func (r *RegisterDirType) SetPin4(value RegisterDirFieldPin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin4Mask)
	}
}

type RegisterDirFieldPin5EnumType bool

const (
	// RegisterDirFieldPin5EnumInput Pin set as input
	RegisterDirFieldPin5EnumInput RegisterDirFieldPin5EnumType = false

	// RegisterDirFieldPin5EnumOutput Pin set as output
	RegisterDirFieldPin5EnumOutput RegisterDirFieldPin5EnumType = true

	RegisterDirFieldPin5Shift = 5
	RegisterDirFieldPin5Mask  = 0x20
)

// GetPin5 Pin 5
func (r *RegisterDirType) GetPin5() RegisterDirFieldPin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin5Mask) != 0
}

// SetPin5 Pin 5
func (r *RegisterDirType) SetPin5(value RegisterDirFieldPin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin5Mask)
	}
}

type RegisterDirFieldPin6EnumType bool

const (
	// RegisterDirFieldPin6EnumInput Pin set as input
	RegisterDirFieldPin6EnumInput RegisterDirFieldPin6EnumType = false

	// RegisterDirFieldPin6EnumOutput Pin set as output
	RegisterDirFieldPin6EnumOutput RegisterDirFieldPin6EnumType = true

	RegisterDirFieldPin6Shift = 6
	RegisterDirFieldPin6Mask  = 0x40
)

// GetPin6 Pin 6
func (r *RegisterDirType) GetPin6() RegisterDirFieldPin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin6Mask) != 0
}

// SetPin6 Pin 6
func (r *RegisterDirType) SetPin6(value RegisterDirFieldPin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin6Mask)
	}
}

type RegisterDirFieldPin7EnumType bool

const (
	// RegisterDirFieldPin7EnumInput Pin set as input
	RegisterDirFieldPin7EnumInput RegisterDirFieldPin7EnumType = false

	// RegisterDirFieldPin7EnumOutput Pin set as output
	RegisterDirFieldPin7EnumOutput RegisterDirFieldPin7EnumType = true

	RegisterDirFieldPin7Shift = 7
	RegisterDirFieldPin7Mask  = 0x80
)

// GetPin7 Pin 7
func (r *RegisterDirType) GetPin7() RegisterDirFieldPin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin7Mask) != 0
}

// SetPin7 Pin 7
func (r *RegisterDirType) SetPin7(value RegisterDirFieldPin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin7Mask)
	}
}

type RegisterDirFieldPin8EnumType bool

const (
	// RegisterDirFieldPin8EnumInput Pin set as input
	RegisterDirFieldPin8EnumInput RegisterDirFieldPin8EnumType = false

	// RegisterDirFieldPin8EnumOutput Pin set as output
	RegisterDirFieldPin8EnumOutput RegisterDirFieldPin8EnumType = true

	RegisterDirFieldPin8Shift = 8
	RegisterDirFieldPin8Mask  = 0x100
)

// GetPin8 Pin 8
func (r *RegisterDirType) GetPin8() RegisterDirFieldPin8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin8Mask) != 0
}

// SetPin8 Pin 8
func (r *RegisterDirType) SetPin8(value RegisterDirFieldPin8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin8Mask)
	}
}

type RegisterDirFieldPin9EnumType bool

const (
	// RegisterDirFieldPin9EnumInput Pin set as input
	RegisterDirFieldPin9EnumInput RegisterDirFieldPin9EnumType = false

	// RegisterDirFieldPin9EnumOutput Pin set as output
	RegisterDirFieldPin9EnumOutput RegisterDirFieldPin9EnumType = true

	RegisterDirFieldPin9Shift = 9
	RegisterDirFieldPin9Mask  = 0x200
)

// GetPin9 Pin 9
func (r *RegisterDirType) GetPin9() RegisterDirFieldPin9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin9Mask) != 0
}

// SetPin9 Pin 9
func (r *RegisterDirType) SetPin9(value RegisterDirFieldPin9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin9Mask)
	}
}

type RegisterDirFieldPin10EnumType bool

const (
	// RegisterDirFieldPin10EnumInput Pin set as input
	RegisterDirFieldPin10EnumInput RegisterDirFieldPin10EnumType = false

	// RegisterDirFieldPin10EnumOutput Pin set as output
	RegisterDirFieldPin10EnumOutput RegisterDirFieldPin10EnumType = true

	RegisterDirFieldPin10Shift = 10
	RegisterDirFieldPin10Mask  = 0x400
)

// GetPin10 Pin 10
func (r *RegisterDirType) GetPin10() RegisterDirFieldPin10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin10Mask) != 0
}

// SetPin10 Pin 10
func (r *RegisterDirType) SetPin10(value RegisterDirFieldPin10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin10Mask)
	}
}

type RegisterDirFieldPin11EnumType bool

const (
	// RegisterDirFieldPin11EnumInput Pin set as input
	RegisterDirFieldPin11EnumInput RegisterDirFieldPin11EnumType = false

	// RegisterDirFieldPin11EnumOutput Pin set as output
	RegisterDirFieldPin11EnumOutput RegisterDirFieldPin11EnumType = true

	RegisterDirFieldPin11Shift = 11
	RegisterDirFieldPin11Mask  = 0x800
)

// GetPin11 Pin 11
func (r *RegisterDirType) GetPin11() RegisterDirFieldPin11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin11Mask) != 0
}

// SetPin11 Pin 11
func (r *RegisterDirType) SetPin11(value RegisterDirFieldPin11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin11Mask)
	}
}

type RegisterDirFieldPin12EnumType bool

const (
	// RegisterDirFieldPin12EnumInput Pin set as input
	RegisterDirFieldPin12EnumInput RegisterDirFieldPin12EnumType = false

	// RegisterDirFieldPin12EnumOutput Pin set as output
	RegisterDirFieldPin12EnumOutput RegisterDirFieldPin12EnumType = true

	RegisterDirFieldPin12Shift = 12
	RegisterDirFieldPin12Mask  = 0x1000
)

// GetPin12 Pin 12
func (r *RegisterDirType) GetPin12() RegisterDirFieldPin12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin12Mask) != 0
}

// SetPin12 Pin 12
func (r *RegisterDirType) SetPin12(value RegisterDirFieldPin12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin12Mask)
	}
}

type RegisterDirFieldPin13EnumType bool

const (
	// RegisterDirFieldPin13EnumInput Pin set as input
	RegisterDirFieldPin13EnumInput RegisterDirFieldPin13EnumType = false

	// RegisterDirFieldPin13EnumOutput Pin set as output
	RegisterDirFieldPin13EnumOutput RegisterDirFieldPin13EnumType = true

	RegisterDirFieldPin13Shift = 13
	RegisterDirFieldPin13Mask  = 0x2000
)

// GetPin13 Pin 13
func (r *RegisterDirType) GetPin13() RegisterDirFieldPin13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin13Mask) != 0
}

// SetPin13 Pin 13
func (r *RegisterDirType) SetPin13(value RegisterDirFieldPin13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin13Mask)
	}
}

type RegisterDirFieldPin14EnumType bool

const (
	// RegisterDirFieldPin14EnumInput Pin set as input
	RegisterDirFieldPin14EnumInput RegisterDirFieldPin14EnumType = false

	// RegisterDirFieldPin14EnumOutput Pin set as output
	RegisterDirFieldPin14EnumOutput RegisterDirFieldPin14EnumType = true

	RegisterDirFieldPin14Shift = 14
	RegisterDirFieldPin14Mask  = 0x4000
)

// GetPin14 Pin 14
func (r *RegisterDirType) GetPin14() RegisterDirFieldPin14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin14Mask) != 0
}

// SetPin14 Pin 14
func (r *RegisterDirType) SetPin14(value RegisterDirFieldPin14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin14Mask)
	}
}

type RegisterDirFieldPin15EnumType bool

const (
	// RegisterDirFieldPin15EnumInput Pin set as input
	RegisterDirFieldPin15EnumInput RegisterDirFieldPin15EnumType = false

	// RegisterDirFieldPin15EnumOutput Pin set as output
	RegisterDirFieldPin15EnumOutput RegisterDirFieldPin15EnumType = true

	RegisterDirFieldPin15Shift = 15
	RegisterDirFieldPin15Mask  = 0x8000
)

// GetPin15 Pin 15
func (r *RegisterDirType) GetPin15() RegisterDirFieldPin15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin15Mask) != 0
}

// SetPin15 Pin 15
func (r *RegisterDirType) SetPin15(value RegisterDirFieldPin15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin15Mask)
	}
}

type RegisterDirFieldPin16EnumType bool

const (
	// RegisterDirFieldPin16EnumInput Pin set as input
	RegisterDirFieldPin16EnumInput RegisterDirFieldPin16EnumType = false

	// RegisterDirFieldPin16EnumOutput Pin set as output
	RegisterDirFieldPin16EnumOutput RegisterDirFieldPin16EnumType = true

	RegisterDirFieldPin16Shift = 16
	RegisterDirFieldPin16Mask  = 0x10000
)

// GetPin16 Pin 16
func (r *RegisterDirType) GetPin16() RegisterDirFieldPin16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin16Mask) != 0
}

// SetPin16 Pin 16
func (r *RegisterDirType) SetPin16(value RegisterDirFieldPin16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin16Mask)
	}
}

type RegisterDirFieldPin17EnumType bool

const (
	// RegisterDirFieldPin17EnumInput Pin set as input
	RegisterDirFieldPin17EnumInput RegisterDirFieldPin17EnumType = false

	// RegisterDirFieldPin17EnumOutput Pin set as output
	RegisterDirFieldPin17EnumOutput RegisterDirFieldPin17EnumType = true

	RegisterDirFieldPin17Shift = 17
	RegisterDirFieldPin17Mask  = 0x20000
)

// GetPin17 Pin 17
func (r *RegisterDirType) GetPin17() RegisterDirFieldPin17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin17Mask) != 0
}

// SetPin17 Pin 17
func (r *RegisterDirType) SetPin17(value RegisterDirFieldPin17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin17Mask)
	}
}

type RegisterDirFieldPin18EnumType bool

const (
	// RegisterDirFieldPin18EnumInput Pin set as input
	RegisterDirFieldPin18EnumInput RegisterDirFieldPin18EnumType = false

	// RegisterDirFieldPin18EnumOutput Pin set as output
	RegisterDirFieldPin18EnumOutput RegisterDirFieldPin18EnumType = true

	RegisterDirFieldPin18Shift = 18
	RegisterDirFieldPin18Mask  = 0x40000
)

// GetPin18 Pin 18
func (r *RegisterDirType) GetPin18() RegisterDirFieldPin18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin18Mask) != 0
}

// SetPin18 Pin 18
func (r *RegisterDirType) SetPin18(value RegisterDirFieldPin18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin18Mask)
	}
}

type RegisterDirFieldPin19EnumType bool

const (
	// RegisterDirFieldPin19EnumInput Pin set as input
	RegisterDirFieldPin19EnumInput RegisterDirFieldPin19EnumType = false

	// RegisterDirFieldPin19EnumOutput Pin set as output
	RegisterDirFieldPin19EnumOutput RegisterDirFieldPin19EnumType = true

	RegisterDirFieldPin19Shift = 19
	RegisterDirFieldPin19Mask  = 0x80000
)

// GetPin19 Pin 19
func (r *RegisterDirType) GetPin19() RegisterDirFieldPin19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin19Mask) != 0
}

// SetPin19 Pin 19
func (r *RegisterDirType) SetPin19(value RegisterDirFieldPin19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin19Mask)
	}
}

type RegisterDirFieldPin20EnumType bool

const (
	// RegisterDirFieldPin20EnumInput Pin set as input
	RegisterDirFieldPin20EnumInput RegisterDirFieldPin20EnumType = false

	// RegisterDirFieldPin20EnumOutput Pin set as output
	RegisterDirFieldPin20EnumOutput RegisterDirFieldPin20EnumType = true

	RegisterDirFieldPin20Shift = 20
	RegisterDirFieldPin20Mask  = 0x100000
)

// GetPin20 Pin 20
func (r *RegisterDirType) GetPin20() RegisterDirFieldPin20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin20Mask) != 0
}

// SetPin20 Pin 20
func (r *RegisterDirType) SetPin20(value RegisterDirFieldPin20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin20Mask)
	}
}

type RegisterDirFieldPin21EnumType bool

const (
	// RegisterDirFieldPin21EnumInput Pin set as input
	RegisterDirFieldPin21EnumInput RegisterDirFieldPin21EnumType = false

	// RegisterDirFieldPin21EnumOutput Pin set as output
	RegisterDirFieldPin21EnumOutput RegisterDirFieldPin21EnumType = true

	RegisterDirFieldPin21Shift = 21
	RegisterDirFieldPin21Mask  = 0x200000
)

// GetPin21 Pin 21
func (r *RegisterDirType) GetPin21() RegisterDirFieldPin21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin21Mask) != 0
}

// SetPin21 Pin 21
func (r *RegisterDirType) SetPin21(value RegisterDirFieldPin21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin21Mask)
	}
}

type RegisterDirFieldPin22EnumType bool

const (
	// RegisterDirFieldPin22EnumInput Pin set as input
	RegisterDirFieldPin22EnumInput RegisterDirFieldPin22EnumType = false

	// RegisterDirFieldPin22EnumOutput Pin set as output
	RegisterDirFieldPin22EnumOutput RegisterDirFieldPin22EnumType = true

	RegisterDirFieldPin22Shift = 22
	RegisterDirFieldPin22Mask  = 0x400000
)

// GetPin22 Pin 22
func (r *RegisterDirType) GetPin22() RegisterDirFieldPin22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin22Mask) != 0
}

// SetPin22 Pin 22
func (r *RegisterDirType) SetPin22(value RegisterDirFieldPin22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin22Mask)
	}
}

type RegisterDirFieldPin23EnumType bool

const (
	// RegisterDirFieldPin23EnumInput Pin set as input
	RegisterDirFieldPin23EnumInput RegisterDirFieldPin23EnumType = false

	// RegisterDirFieldPin23EnumOutput Pin set as output
	RegisterDirFieldPin23EnumOutput RegisterDirFieldPin23EnumType = true

	RegisterDirFieldPin23Shift = 23
	RegisterDirFieldPin23Mask  = 0x800000
)

// GetPin23 Pin 23
func (r *RegisterDirType) GetPin23() RegisterDirFieldPin23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin23Mask) != 0
}

// SetPin23 Pin 23
func (r *RegisterDirType) SetPin23(value RegisterDirFieldPin23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin23Mask)
	}
}

type RegisterDirFieldPin24EnumType bool

const (
	// RegisterDirFieldPin24EnumInput Pin set as input
	RegisterDirFieldPin24EnumInput RegisterDirFieldPin24EnumType = false

	// RegisterDirFieldPin24EnumOutput Pin set as output
	RegisterDirFieldPin24EnumOutput RegisterDirFieldPin24EnumType = true

	RegisterDirFieldPin24Shift = 24
	RegisterDirFieldPin24Mask  = 0x1000000
)

// GetPin24 Pin 24
func (r *RegisterDirType) GetPin24() RegisterDirFieldPin24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin24Mask) != 0
}

// SetPin24 Pin 24
func (r *RegisterDirType) SetPin24(value RegisterDirFieldPin24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin24Mask)
	}
}

type RegisterDirFieldPin25EnumType bool

const (
	// RegisterDirFieldPin25EnumInput Pin set as input
	RegisterDirFieldPin25EnumInput RegisterDirFieldPin25EnumType = false

	// RegisterDirFieldPin25EnumOutput Pin set as output
	RegisterDirFieldPin25EnumOutput RegisterDirFieldPin25EnumType = true

	RegisterDirFieldPin25Shift = 25
	RegisterDirFieldPin25Mask  = 0x2000000
)

// GetPin25 Pin 25
func (r *RegisterDirType) GetPin25() RegisterDirFieldPin25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin25Mask) != 0
}

// SetPin25 Pin 25
func (r *RegisterDirType) SetPin25(value RegisterDirFieldPin25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin25Mask)
	}
}

type RegisterDirFieldPin26EnumType bool

const (
	// RegisterDirFieldPin26EnumInput Pin set as input
	RegisterDirFieldPin26EnumInput RegisterDirFieldPin26EnumType = false

	// RegisterDirFieldPin26EnumOutput Pin set as output
	RegisterDirFieldPin26EnumOutput RegisterDirFieldPin26EnumType = true

	RegisterDirFieldPin26Shift = 26
	RegisterDirFieldPin26Mask  = 0x4000000
)

// GetPin26 Pin 26
func (r *RegisterDirType) GetPin26() RegisterDirFieldPin26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin26Mask) != 0
}

// SetPin26 Pin 26
func (r *RegisterDirType) SetPin26(value RegisterDirFieldPin26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin26Mask)
	}
}

type RegisterDirFieldPin27EnumType bool

const (
	// RegisterDirFieldPin27EnumInput Pin set as input
	RegisterDirFieldPin27EnumInput RegisterDirFieldPin27EnumType = false

	// RegisterDirFieldPin27EnumOutput Pin set as output
	RegisterDirFieldPin27EnumOutput RegisterDirFieldPin27EnumType = true

	RegisterDirFieldPin27Shift = 27
	RegisterDirFieldPin27Mask  = 0x8000000
)

// GetPin27 Pin 27
func (r *RegisterDirType) GetPin27() RegisterDirFieldPin27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin27Mask) != 0
}

// SetPin27 Pin 27
func (r *RegisterDirType) SetPin27(value RegisterDirFieldPin27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin27Mask)
	}
}

type RegisterDirFieldPin28EnumType bool

const (
	// RegisterDirFieldPin28EnumInput Pin set as input
	RegisterDirFieldPin28EnumInput RegisterDirFieldPin28EnumType = false

	// RegisterDirFieldPin28EnumOutput Pin set as output
	RegisterDirFieldPin28EnumOutput RegisterDirFieldPin28EnumType = true

	RegisterDirFieldPin28Shift = 28
	RegisterDirFieldPin28Mask  = 0x10000000
)

// GetPin28 Pin 28
func (r *RegisterDirType) GetPin28() RegisterDirFieldPin28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin28Mask) != 0
}

// SetPin28 Pin 28
func (r *RegisterDirType) SetPin28(value RegisterDirFieldPin28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin28Mask)
	}
}

type RegisterDirFieldPin29EnumType bool

const (
	// RegisterDirFieldPin29EnumInput Pin set as input
	RegisterDirFieldPin29EnumInput RegisterDirFieldPin29EnumType = false

	// RegisterDirFieldPin29EnumOutput Pin set as output
	RegisterDirFieldPin29EnumOutput RegisterDirFieldPin29EnumType = true

	RegisterDirFieldPin29Shift = 29
	RegisterDirFieldPin29Mask  = 0x20000000
)

// GetPin29 Pin 29
func (r *RegisterDirType) GetPin29() RegisterDirFieldPin29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin29Mask) != 0
}

// SetPin29 Pin 29
func (r *RegisterDirType) SetPin29(value RegisterDirFieldPin29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin29Mask)
	}
}

type RegisterDirFieldPin30EnumType bool

const (
	// RegisterDirFieldPin30EnumInput Pin set as input
	RegisterDirFieldPin30EnumInput RegisterDirFieldPin30EnumType = false

	// RegisterDirFieldPin30EnumOutput Pin set as output
	RegisterDirFieldPin30EnumOutput RegisterDirFieldPin30EnumType = true

	RegisterDirFieldPin30Shift = 30
	RegisterDirFieldPin30Mask  = 0x40000000
)

// GetPin30 Pin 30
func (r *RegisterDirType) GetPin30() RegisterDirFieldPin30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin30Mask) != 0
}

// SetPin30 Pin 30
func (r *RegisterDirType) SetPin30(value RegisterDirFieldPin30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin30Mask)
	}
}

type RegisterDirFieldPin31EnumType bool

const (
	// RegisterDirFieldPin31EnumInput Pin set as input
	RegisterDirFieldPin31EnumInput RegisterDirFieldPin31EnumType = false

	// RegisterDirFieldPin31EnumOutput Pin set as output
	RegisterDirFieldPin31EnumOutput RegisterDirFieldPin31EnumType = true

	RegisterDirFieldPin31Shift = 31
	RegisterDirFieldPin31Mask  = 0x80000000
)

// GetPin31 Pin 31
func (r *RegisterDirType) GetPin31() RegisterDirFieldPin31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldPin31Mask) != 0
}

// SetPin31 Pin 31
func (r *RegisterDirType) SetPin31(value RegisterDirFieldPin31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirFieldPin31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldPin31Mask)
	}
}

// RegisterDirsetType DIR set register
type RegisterDirsetType uint32

func (r *RegisterDirsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDirsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDirsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDirsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDirsetFieldPin0EnumType bool

const (
	// RegisterDirsetFieldPin0EnumInput Read: pin set as input
	RegisterDirsetFieldPin0EnumInput RegisterDirsetFieldPin0EnumType = false

	// RegisterDirsetFieldPin0EnumOutput Read: pin set as output
	RegisterDirsetFieldPin0EnumOutput RegisterDirsetFieldPin0EnumType = true

	// RegisterDirsetFieldPin0EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin0EnumSet RegisterDirsetFieldPin0EnumType = true

	RegisterDirsetFieldPin0Shift = 0
	RegisterDirsetFieldPin0Mask  = 0x1
)

// GetPin0 Set as output pin 0
func (r *RegisterDirsetType) GetPin0() RegisterDirsetFieldPin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin0Mask) != 0
}

// SetPin0 Set as output pin 0
func (r *RegisterDirsetType) SetPin0(value RegisterDirsetFieldPin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin0Mask)
	}
}

type RegisterDirsetFieldPin1EnumType bool

const (
	// RegisterDirsetFieldPin1EnumInput Read: pin set as input
	RegisterDirsetFieldPin1EnumInput RegisterDirsetFieldPin1EnumType = false

	// RegisterDirsetFieldPin1EnumOutput Read: pin set as output
	RegisterDirsetFieldPin1EnumOutput RegisterDirsetFieldPin1EnumType = true

	// RegisterDirsetFieldPin1EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin1EnumSet RegisterDirsetFieldPin1EnumType = true

	RegisterDirsetFieldPin1Shift = 1
	RegisterDirsetFieldPin1Mask  = 0x2
)

// GetPin1 Set as output pin 1
func (r *RegisterDirsetType) GetPin1() RegisterDirsetFieldPin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin1Mask) != 0
}

// SetPin1 Set as output pin 1
func (r *RegisterDirsetType) SetPin1(value RegisterDirsetFieldPin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin1Mask)
	}
}

type RegisterDirsetFieldPin2EnumType bool

const (
	// RegisterDirsetFieldPin2EnumInput Read: pin set as input
	RegisterDirsetFieldPin2EnumInput RegisterDirsetFieldPin2EnumType = false

	// RegisterDirsetFieldPin2EnumOutput Read: pin set as output
	RegisterDirsetFieldPin2EnumOutput RegisterDirsetFieldPin2EnumType = true

	// RegisterDirsetFieldPin2EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin2EnumSet RegisterDirsetFieldPin2EnumType = true

	RegisterDirsetFieldPin2Shift = 2
	RegisterDirsetFieldPin2Mask  = 0x4
)

// GetPin2 Set as output pin 2
func (r *RegisterDirsetType) GetPin2() RegisterDirsetFieldPin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin2Mask) != 0
}

// SetPin2 Set as output pin 2
func (r *RegisterDirsetType) SetPin2(value RegisterDirsetFieldPin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin2Mask)
	}
}

type RegisterDirsetFieldPin3EnumType bool

const (
	// RegisterDirsetFieldPin3EnumInput Read: pin set as input
	RegisterDirsetFieldPin3EnumInput RegisterDirsetFieldPin3EnumType = false

	// RegisterDirsetFieldPin3EnumOutput Read: pin set as output
	RegisterDirsetFieldPin3EnumOutput RegisterDirsetFieldPin3EnumType = true

	// RegisterDirsetFieldPin3EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin3EnumSet RegisterDirsetFieldPin3EnumType = true

	RegisterDirsetFieldPin3Shift = 3
	RegisterDirsetFieldPin3Mask  = 0x8
)

// GetPin3 Set as output pin 3
func (r *RegisterDirsetType) GetPin3() RegisterDirsetFieldPin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin3Mask) != 0
}

// SetPin3 Set as output pin 3
func (r *RegisterDirsetType) SetPin3(value RegisterDirsetFieldPin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin3Mask)
	}
}

type RegisterDirsetFieldPin4EnumType bool

const (
	// RegisterDirsetFieldPin4EnumInput Read: pin set as input
	RegisterDirsetFieldPin4EnumInput RegisterDirsetFieldPin4EnumType = false

	// RegisterDirsetFieldPin4EnumOutput Read: pin set as output
	RegisterDirsetFieldPin4EnumOutput RegisterDirsetFieldPin4EnumType = true

	// RegisterDirsetFieldPin4EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin4EnumSet RegisterDirsetFieldPin4EnumType = true

	RegisterDirsetFieldPin4Shift = 4
	RegisterDirsetFieldPin4Mask  = 0x10
)

// GetPin4 Set as output pin 4
func (r *RegisterDirsetType) GetPin4() RegisterDirsetFieldPin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin4Mask) != 0
}

// SetPin4 Set as output pin 4
func (r *RegisterDirsetType) SetPin4(value RegisterDirsetFieldPin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin4Mask)
	}
}

type RegisterDirsetFieldPin5EnumType bool

const (
	// RegisterDirsetFieldPin5EnumInput Read: pin set as input
	RegisterDirsetFieldPin5EnumInput RegisterDirsetFieldPin5EnumType = false

	// RegisterDirsetFieldPin5EnumOutput Read: pin set as output
	RegisterDirsetFieldPin5EnumOutput RegisterDirsetFieldPin5EnumType = true

	// RegisterDirsetFieldPin5EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin5EnumSet RegisterDirsetFieldPin5EnumType = true

	RegisterDirsetFieldPin5Shift = 5
	RegisterDirsetFieldPin5Mask  = 0x20
)

// GetPin5 Set as output pin 5
func (r *RegisterDirsetType) GetPin5() RegisterDirsetFieldPin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin5Mask) != 0
}

// SetPin5 Set as output pin 5
func (r *RegisterDirsetType) SetPin5(value RegisterDirsetFieldPin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin5Mask)
	}
}

type RegisterDirsetFieldPin6EnumType bool

const (
	// RegisterDirsetFieldPin6EnumInput Read: pin set as input
	RegisterDirsetFieldPin6EnumInput RegisterDirsetFieldPin6EnumType = false

	// RegisterDirsetFieldPin6EnumOutput Read: pin set as output
	RegisterDirsetFieldPin6EnumOutput RegisterDirsetFieldPin6EnumType = true

	// RegisterDirsetFieldPin6EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin6EnumSet RegisterDirsetFieldPin6EnumType = true

	RegisterDirsetFieldPin6Shift = 6
	RegisterDirsetFieldPin6Mask  = 0x40
)

// GetPin6 Set as output pin 6
func (r *RegisterDirsetType) GetPin6() RegisterDirsetFieldPin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin6Mask) != 0
}

// SetPin6 Set as output pin 6
func (r *RegisterDirsetType) SetPin6(value RegisterDirsetFieldPin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin6Mask)
	}
}

type RegisterDirsetFieldPin7EnumType bool

const (
	// RegisterDirsetFieldPin7EnumInput Read: pin set as input
	RegisterDirsetFieldPin7EnumInput RegisterDirsetFieldPin7EnumType = false

	// RegisterDirsetFieldPin7EnumOutput Read: pin set as output
	RegisterDirsetFieldPin7EnumOutput RegisterDirsetFieldPin7EnumType = true

	// RegisterDirsetFieldPin7EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin7EnumSet RegisterDirsetFieldPin7EnumType = true

	RegisterDirsetFieldPin7Shift = 7
	RegisterDirsetFieldPin7Mask  = 0x80
)

// GetPin7 Set as output pin 7
func (r *RegisterDirsetType) GetPin7() RegisterDirsetFieldPin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin7Mask) != 0
}

// SetPin7 Set as output pin 7
func (r *RegisterDirsetType) SetPin7(value RegisterDirsetFieldPin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin7Mask)
	}
}

type RegisterDirsetFieldPin8EnumType bool

const (
	// RegisterDirsetFieldPin8EnumInput Read: pin set as input
	RegisterDirsetFieldPin8EnumInput RegisterDirsetFieldPin8EnumType = false

	// RegisterDirsetFieldPin8EnumOutput Read: pin set as output
	RegisterDirsetFieldPin8EnumOutput RegisterDirsetFieldPin8EnumType = true

	// RegisterDirsetFieldPin8EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin8EnumSet RegisterDirsetFieldPin8EnumType = true

	RegisterDirsetFieldPin8Shift = 8
	RegisterDirsetFieldPin8Mask  = 0x100
)

// GetPin8 Set as output pin 8
func (r *RegisterDirsetType) GetPin8() RegisterDirsetFieldPin8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin8Mask) != 0
}

// SetPin8 Set as output pin 8
func (r *RegisterDirsetType) SetPin8(value RegisterDirsetFieldPin8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin8Mask)
	}
}

type RegisterDirsetFieldPin9EnumType bool

const (
	// RegisterDirsetFieldPin9EnumInput Read: pin set as input
	RegisterDirsetFieldPin9EnumInput RegisterDirsetFieldPin9EnumType = false

	// RegisterDirsetFieldPin9EnumOutput Read: pin set as output
	RegisterDirsetFieldPin9EnumOutput RegisterDirsetFieldPin9EnumType = true

	// RegisterDirsetFieldPin9EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin9EnumSet RegisterDirsetFieldPin9EnumType = true

	RegisterDirsetFieldPin9Shift = 9
	RegisterDirsetFieldPin9Mask  = 0x200
)

// GetPin9 Set as output pin 9
func (r *RegisterDirsetType) GetPin9() RegisterDirsetFieldPin9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin9Mask) != 0
}

// SetPin9 Set as output pin 9
func (r *RegisterDirsetType) SetPin9(value RegisterDirsetFieldPin9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin9Mask)
	}
}

type RegisterDirsetFieldPin10EnumType bool

const (
	// RegisterDirsetFieldPin10EnumInput Read: pin set as input
	RegisterDirsetFieldPin10EnumInput RegisterDirsetFieldPin10EnumType = false

	// RegisterDirsetFieldPin10EnumOutput Read: pin set as output
	RegisterDirsetFieldPin10EnumOutput RegisterDirsetFieldPin10EnumType = true

	// RegisterDirsetFieldPin10EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin10EnumSet RegisterDirsetFieldPin10EnumType = true

	RegisterDirsetFieldPin10Shift = 10
	RegisterDirsetFieldPin10Mask  = 0x400
)

// GetPin10 Set as output pin 10
func (r *RegisterDirsetType) GetPin10() RegisterDirsetFieldPin10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin10Mask) != 0
}

// SetPin10 Set as output pin 10
func (r *RegisterDirsetType) SetPin10(value RegisterDirsetFieldPin10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin10Mask)
	}
}

type RegisterDirsetFieldPin11EnumType bool

const (
	// RegisterDirsetFieldPin11EnumInput Read: pin set as input
	RegisterDirsetFieldPin11EnumInput RegisterDirsetFieldPin11EnumType = false

	// RegisterDirsetFieldPin11EnumOutput Read: pin set as output
	RegisterDirsetFieldPin11EnumOutput RegisterDirsetFieldPin11EnumType = true

	// RegisterDirsetFieldPin11EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin11EnumSet RegisterDirsetFieldPin11EnumType = true

	RegisterDirsetFieldPin11Shift = 11
	RegisterDirsetFieldPin11Mask  = 0x800
)

// GetPin11 Set as output pin 11
func (r *RegisterDirsetType) GetPin11() RegisterDirsetFieldPin11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin11Mask) != 0
}

// SetPin11 Set as output pin 11
func (r *RegisterDirsetType) SetPin11(value RegisterDirsetFieldPin11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin11Mask)
	}
}

type RegisterDirsetFieldPin12EnumType bool

const (
	// RegisterDirsetFieldPin12EnumInput Read: pin set as input
	RegisterDirsetFieldPin12EnumInput RegisterDirsetFieldPin12EnumType = false

	// RegisterDirsetFieldPin12EnumOutput Read: pin set as output
	RegisterDirsetFieldPin12EnumOutput RegisterDirsetFieldPin12EnumType = true

	// RegisterDirsetFieldPin12EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin12EnumSet RegisterDirsetFieldPin12EnumType = true

	RegisterDirsetFieldPin12Shift = 12
	RegisterDirsetFieldPin12Mask  = 0x1000
)

// GetPin12 Set as output pin 12
func (r *RegisterDirsetType) GetPin12() RegisterDirsetFieldPin12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin12Mask) != 0
}

// SetPin12 Set as output pin 12
func (r *RegisterDirsetType) SetPin12(value RegisterDirsetFieldPin12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin12Mask)
	}
}

type RegisterDirsetFieldPin13EnumType bool

const (
	// RegisterDirsetFieldPin13EnumInput Read: pin set as input
	RegisterDirsetFieldPin13EnumInput RegisterDirsetFieldPin13EnumType = false

	// RegisterDirsetFieldPin13EnumOutput Read: pin set as output
	RegisterDirsetFieldPin13EnumOutput RegisterDirsetFieldPin13EnumType = true

	// RegisterDirsetFieldPin13EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin13EnumSet RegisterDirsetFieldPin13EnumType = true

	RegisterDirsetFieldPin13Shift = 13
	RegisterDirsetFieldPin13Mask  = 0x2000
)

// GetPin13 Set as output pin 13
func (r *RegisterDirsetType) GetPin13() RegisterDirsetFieldPin13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin13Mask) != 0
}

// SetPin13 Set as output pin 13
func (r *RegisterDirsetType) SetPin13(value RegisterDirsetFieldPin13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin13Mask)
	}
}

type RegisterDirsetFieldPin14EnumType bool

const (
	// RegisterDirsetFieldPin14EnumInput Read: pin set as input
	RegisterDirsetFieldPin14EnumInput RegisterDirsetFieldPin14EnumType = false

	// RegisterDirsetFieldPin14EnumOutput Read: pin set as output
	RegisterDirsetFieldPin14EnumOutput RegisterDirsetFieldPin14EnumType = true

	// RegisterDirsetFieldPin14EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin14EnumSet RegisterDirsetFieldPin14EnumType = true

	RegisterDirsetFieldPin14Shift = 14
	RegisterDirsetFieldPin14Mask  = 0x4000
)

// GetPin14 Set as output pin 14
func (r *RegisterDirsetType) GetPin14() RegisterDirsetFieldPin14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin14Mask) != 0
}

// SetPin14 Set as output pin 14
func (r *RegisterDirsetType) SetPin14(value RegisterDirsetFieldPin14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin14Mask)
	}
}

type RegisterDirsetFieldPin15EnumType bool

const (
	// RegisterDirsetFieldPin15EnumInput Read: pin set as input
	RegisterDirsetFieldPin15EnumInput RegisterDirsetFieldPin15EnumType = false

	// RegisterDirsetFieldPin15EnumOutput Read: pin set as output
	RegisterDirsetFieldPin15EnumOutput RegisterDirsetFieldPin15EnumType = true

	// RegisterDirsetFieldPin15EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin15EnumSet RegisterDirsetFieldPin15EnumType = true

	RegisterDirsetFieldPin15Shift = 15
	RegisterDirsetFieldPin15Mask  = 0x8000
)

// GetPin15 Set as output pin 15
func (r *RegisterDirsetType) GetPin15() RegisterDirsetFieldPin15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin15Mask) != 0
}

// SetPin15 Set as output pin 15
func (r *RegisterDirsetType) SetPin15(value RegisterDirsetFieldPin15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin15Mask)
	}
}

type RegisterDirsetFieldPin16EnumType bool

const (
	// RegisterDirsetFieldPin16EnumInput Read: pin set as input
	RegisterDirsetFieldPin16EnumInput RegisterDirsetFieldPin16EnumType = false

	// RegisterDirsetFieldPin16EnumOutput Read: pin set as output
	RegisterDirsetFieldPin16EnumOutput RegisterDirsetFieldPin16EnumType = true

	// RegisterDirsetFieldPin16EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin16EnumSet RegisterDirsetFieldPin16EnumType = true

	RegisterDirsetFieldPin16Shift = 16
	RegisterDirsetFieldPin16Mask  = 0x10000
)

// GetPin16 Set as output pin 16
func (r *RegisterDirsetType) GetPin16() RegisterDirsetFieldPin16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin16Mask) != 0
}

// SetPin16 Set as output pin 16
func (r *RegisterDirsetType) SetPin16(value RegisterDirsetFieldPin16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin16Mask)
	}
}

type RegisterDirsetFieldPin17EnumType bool

const (
	// RegisterDirsetFieldPin17EnumInput Read: pin set as input
	RegisterDirsetFieldPin17EnumInput RegisterDirsetFieldPin17EnumType = false

	// RegisterDirsetFieldPin17EnumOutput Read: pin set as output
	RegisterDirsetFieldPin17EnumOutput RegisterDirsetFieldPin17EnumType = true

	// RegisterDirsetFieldPin17EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin17EnumSet RegisterDirsetFieldPin17EnumType = true

	RegisterDirsetFieldPin17Shift = 17
	RegisterDirsetFieldPin17Mask  = 0x20000
)

// GetPin17 Set as output pin 17
func (r *RegisterDirsetType) GetPin17() RegisterDirsetFieldPin17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin17Mask) != 0
}

// SetPin17 Set as output pin 17
func (r *RegisterDirsetType) SetPin17(value RegisterDirsetFieldPin17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin17Mask)
	}
}

type RegisterDirsetFieldPin18EnumType bool

const (
	// RegisterDirsetFieldPin18EnumInput Read: pin set as input
	RegisterDirsetFieldPin18EnumInput RegisterDirsetFieldPin18EnumType = false

	// RegisterDirsetFieldPin18EnumOutput Read: pin set as output
	RegisterDirsetFieldPin18EnumOutput RegisterDirsetFieldPin18EnumType = true

	// RegisterDirsetFieldPin18EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin18EnumSet RegisterDirsetFieldPin18EnumType = true

	RegisterDirsetFieldPin18Shift = 18
	RegisterDirsetFieldPin18Mask  = 0x40000
)

// GetPin18 Set as output pin 18
func (r *RegisterDirsetType) GetPin18() RegisterDirsetFieldPin18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin18Mask) != 0
}

// SetPin18 Set as output pin 18
func (r *RegisterDirsetType) SetPin18(value RegisterDirsetFieldPin18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin18Mask)
	}
}

type RegisterDirsetFieldPin19EnumType bool

const (
	// RegisterDirsetFieldPin19EnumInput Read: pin set as input
	RegisterDirsetFieldPin19EnumInput RegisterDirsetFieldPin19EnumType = false

	// RegisterDirsetFieldPin19EnumOutput Read: pin set as output
	RegisterDirsetFieldPin19EnumOutput RegisterDirsetFieldPin19EnumType = true

	// RegisterDirsetFieldPin19EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin19EnumSet RegisterDirsetFieldPin19EnumType = true

	RegisterDirsetFieldPin19Shift = 19
	RegisterDirsetFieldPin19Mask  = 0x80000
)

// GetPin19 Set as output pin 19
func (r *RegisterDirsetType) GetPin19() RegisterDirsetFieldPin19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin19Mask) != 0
}

// SetPin19 Set as output pin 19
func (r *RegisterDirsetType) SetPin19(value RegisterDirsetFieldPin19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin19Mask)
	}
}

type RegisterDirsetFieldPin20EnumType bool

const (
	// RegisterDirsetFieldPin20EnumInput Read: pin set as input
	RegisterDirsetFieldPin20EnumInput RegisterDirsetFieldPin20EnumType = false

	// RegisterDirsetFieldPin20EnumOutput Read: pin set as output
	RegisterDirsetFieldPin20EnumOutput RegisterDirsetFieldPin20EnumType = true

	// RegisterDirsetFieldPin20EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin20EnumSet RegisterDirsetFieldPin20EnumType = true

	RegisterDirsetFieldPin20Shift = 20
	RegisterDirsetFieldPin20Mask  = 0x100000
)

// GetPin20 Set as output pin 20
func (r *RegisterDirsetType) GetPin20() RegisterDirsetFieldPin20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin20Mask) != 0
}

// SetPin20 Set as output pin 20
func (r *RegisterDirsetType) SetPin20(value RegisterDirsetFieldPin20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin20Mask)
	}
}

type RegisterDirsetFieldPin21EnumType bool

const (
	// RegisterDirsetFieldPin21EnumInput Read: pin set as input
	RegisterDirsetFieldPin21EnumInput RegisterDirsetFieldPin21EnumType = false

	// RegisterDirsetFieldPin21EnumOutput Read: pin set as output
	RegisterDirsetFieldPin21EnumOutput RegisterDirsetFieldPin21EnumType = true

	// RegisterDirsetFieldPin21EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin21EnumSet RegisterDirsetFieldPin21EnumType = true

	RegisterDirsetFieldPin21Shift = 21
	RegisterDirsetFieldPin21Mask  = 0x200000
)

// GetPin21 Set as output pin 21
func (r *RegisterDirsetType) GetPin21() RegisterDirsetFieldPin21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin21Mask) != 0
}

// SetPin21 Set as output pin 21
func (r *RegisterDirsetType) SetPin21(value RegisterDirsetFieldPin21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin21Mask)
	}
}

type RegisterDirsetFieldPin22EnumType bool

const (
	// RegisterDirsetFieldPin22EnumInput Read: pin set as input
	RegisterDirsetFieldPin22EnumInput RegisterDirsetFieldPin22EnumType = false

	// RegisterDirsetFieldPin22EnumOutput Read: pin set as output
	RegisterDirsetFieldPin22EnumOutput RegisterDirsetFieldPin22EnumType = true

	// RegisterDirsetFieldPin22EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin22EnumSet RegisterDirsetFieldPin22EnumType = true

	RegisterDirsetFieldPin22Shift = 22
	RegisterDirsetFieldPin22Mask  = 0x400000
)

// GetPin22 Set as output pin 22
func (r *RegisterDirsetType) GetPin22() RegisterDirsetFieldPin22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin22Mask) != 0
}

// SetPin22 Set as output pin 22
func (r *RegisterDirsetType) SetPin22(value RegisterDirsetFieldPin22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin22Mask)
	}
}

type RegisterDirsetFieldPin23EnumType bool

const (
	// RegisterDirsetFieldPin23EnumInput Read: pin set as input
	RegisterDirsetFieldPin23EnumInput RegisterDirsetFieldPin23EnumType = false

	// RegisterDirsetFieldPin23EnumOutput Read: pin set as output
	RegisterDirsetFieldPin23EnumOutput RegisterDirsetFieldPin23EnumType = true

	// RegisterDirsetFieldPin23EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin23EnumSet RegisterDirsetFieldPin23EnumType = true

	RegisterDirsetFieldPin23Shift = 23
	RegisterDirsetFieldPin23Mask  = 0x800000
)

// GetPin23 Set as output pin 23
func (r *RegisterDirsetType) GetPin23() RegisterDirsetFieldPin23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin23Mask) != 0
}

// SetPin23 Set as output pin 23
func (r *RegisterDirsetType) SetPin23(value RegisterDirsetFieldPin23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin23Mask)
	}
}

type RegisterDirsetFieldPin24EnumType bool

const (
	// RegisterDirsetFieldPin24EnumInput Read: pin set as input
	RegisterDirsetFieldPin24EnumInput RegisterDirsetFieldPin24EnumType = false

	// RegisterDirsetFieldPin24EnumOutput Read: pin set as output
	RegisterDirsetFieldPin24EnumOutput RegisterDirsetFieldPin24EnumType = true

	// RegisterDirsetFieldPin24EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin24EnumSet RegisterDirsetFieldPin24EnumType = true

	RegisterDirsetFieldPin24Shift = 24
	RegisterDirsetFieldPin24Mask  = 0x1000000
)

// GetPin24 Set as output pin 24
func (r *RegisterDirsetType) GetPin24() RegisterDirsetFieldPin24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin24Mask) != 0
}

// SetPin24 Set as output pin 24
func (r *RegisterDirsetType) SetPin24(value RegisterDirsetFieldPin24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin24Mask)
	}
}

type RegisterDirsetFieldPin25EnumType bool

const (
	// RegisterDirsetFieldPin25EnumInput Read: pin set as input
	RegisterDirsetFieldPin25EnumInput RegisterDirsetFieldPin25EnumType = false

	// RegisterDirsetFieldPin25EnumOutput Read: pin set as output
	RegisterDirsetFieldPin25EnumOutput RegisterDirsetFieldPin25EnumType = true

	// RegisterDirsetFieldPin25EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin25EnumSet RegisterDirsetFieldPin25EnumType = true

	RegisterDirsetFieldPin25Shift = 25
	RegisterDirsetFieldPin25Mask  = 0x2000000
)

// GetPin25 Set as output pin 25
func (r *RegisterDirsetType) GetPin25() RegisterDirsetFieldPin25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin25Mask) != 0
}

// SetPin25 Set as output pin 25
func (r *RegisterDirsetType) SetPin25(value RegisterDirsetFieldPin25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin25Mask)
	}
}

type RegisterDirsetFieldPin26EnumType bool

const (
	// RegisterDirsetFieldPin26EnumInput Read: pin set as input
	RegisterDirsetFieldPin26EnumInput RegisterDirsetFieldPin26EnumType = false

	// RegisterDirsetFieldPin26EnumOutput Read: pin set as output
	RegisterDirsetFieldPin26EnumOutput RegisterDirsetFieldPin26EnumType = true

	// RegisterDirsetFieldPin26EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin26EnumSet RegisterDirsetFieldPin26EnumType = true

	RegisterDirsetFieldPin26Shift = 26
	RegisterDirsetFieldPin26Mask  = 0x4000000
)

// GetPin26 Set as output pin 26
func (r *RegisterDirsetType) GetPin26() RegisterDirsetFieldPin26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin26Mask) != 0
}

// SetPin26 Set as output pin 26
func (r *RegisterDirsetType) SetPin26(value RegisterDirsetFieldPin26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin26Mask)
	}
}

type RegisterDirsetFieldPin27EnumType bool

const (
	// RegisterDirsetFieldPin27EnumInput Read: pin set as input
	RegisterDirsetFieldPin27EnumInput RegisterDirsetFieldPin27EnumType = false

	// RegisterDirsetFieldPin27EnumOutput Read: pin set as output
	RegisterDirsetFieldPin27EnumOutput RegisterDirsetFieldPin27EnumType = true

	// RegisterDirsetFieldPin27EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin27EnumSet RegisterDirsetFieldPin27EnumType = true

	RegisterDirsetFieldPin27Shift = 27
	RegisterDirsetFieldPin27Mask  = 0x8000000
)

// GetPin27 Set as output pin 27
func (r *RegisterDirsetType) GetPin27() RegisterDirsetFieldPin27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin27Mask) != 0
}

// SetPin27 Set as output pin 27
func (r *RegisterDirsetType) SetPin27(value RegisterDirsetFieldPin27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin27Mask)
	}
}

type RegisterDirsetFieldPin28EnumType bool

const (
	// RegisterDirsetFieldPin28EnumInput Read: pin set as input
	RegisterDirsetFieldPin28EnumInput RegisterDirsetFieldPin28EnumType = false

	// RegisterDirsetFieldPin28EnumOutput Read: pin set as output
	RegisterDirsetFieldPin28EnumOutput RegisterDirsetFieldPin28EnumType = true

	// RegisterDirsetFieldPin28EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin28EnumSet RegisterDirsetFieldPin28EnumType = true

	RegisterDirsetFieldPin28Shift = 28
	RegisterDirsetFieldPin28Mask  = 0x10000000
)

// GetPin28 Set as output pin 28
func (r *RegisterDirsetType) GetPin28() RegisterDirsetFieldPin28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin28Mask) != 0
}

// SetPin28 Set as output pin 28
func (r *RegisterDirsetType) SetPin28(value RegisterDirsetFieldPin28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin28Mask)
	}
}

type RegisterDirsetFieldPin29EnumType bool

const (
	// RegisterDirsetFieldPin29EnumInput Read: pin set as input
	RegisterDirsetFieldPin29EnumInput RegisterDirsetFieldPin29EnumType = false

	// RegisterDirsetFieldPin29EnumOutput Read: pin set as output
	RegisterDirsetFieldPin29EnumOutput RegisterDirsetFieldPin29EnumType = true

	// RegisterDirsetFieldPin29EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin29EnumSet RegisterDirsetFieldPin29EnumType = true

	RegisterDirsetFieldPin29Shift = 29
	RegisterDirsetFieldPin29Mask  = 0x20000000
)

// GetPin29 Set as output pin 29
func (r *RegisterDirsetType) GetPin29() RegisterDirsetFieldPin29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin29Mask) != 0
}

// SetPin29 Set as output pin 29
func (r *RegisterDirsetType) SetPin29(value RegisterDirsetFieldPin29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin29Mask)
	}
}

type RegisterDirsetFieldPin30EnumType bool

const (
	// RegisterDirsetFieldPin30EnumInput Read: pin set as input
	RegisterDirsetFieldPin30EnumInput RegisterDirsetFieldPin30EnumType = false

	// RegisterDirsetFieldPin30EnumOutput Read: pin set as output
	RegisterDirsetFieldPin30EnumOutput RegisterDirsetFieldPin30EnumType = true

	// RegisterDirsetFieldPin30EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin30EnumSet RegisterDirsetFieldPin30EnumType = true

	RegisterDirsetFieldPin30Shift = 30
	RegisterDirsetFieldPin30Mask  = 0x40000000
)

// GetPin30 Set as output pin 30
func (r *RegisterDirsetType) GetPin30() RegisterDirsetFieldPin30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin30Mask) != 0
}

// SetPin30 Set as output pin 30
func (r *RegisterDirsetType) SetPin30(value RegisterDirsetFieldPin30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin30Mask)
	}
}

type RegisterDirsetFieldPin31EnumType bool

const (
	// RegisterDirsetFieldPin31EnumInput Read: pin set as input
	RegisterDirsetFieldPin31EnumInput RegisterDirsetFieldPin31EnumType = false

	// RegisterDirsetFieldPin31EnumOutput Read: pin set as output
	RegisterDirsetFieldPin31EnumOutput RegisterDirsetFieldPin31EnumType = true

	// RegisterDirsetFieldPin31EnumSet Write: a '1' sets pin to output; a '0' has no effect
	RegisterDirsetFieldPin31EnumSet RegisterDirsetFieldPin31EnumType = true

	RegisterDirsetFieldPin31Shift = 31
	RegisterDirsetFieldPin31Mask  = 0x80000000
)

// GetPin31 Set as output pin 31
func (r *RegisterDirsetType) GetPin31() RegisterDirsetFieldPin31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldPin31Mask) != 0
}

// SetPin31 Set as output pin 31
func (r *RegisterDirsetType) SetPin31(value RegisterDirsetFieldPin31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirsetFieldPin31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirsetFieldPin31Mask)
	}
}

// RegisterDirclrType DIR clear register
type RegisterDirclrType uint32

func (r *RegisterDirclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDirclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDirclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDirclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDirclrFieldPin0EnumType bool

const (
	// RegisterDirclrFieldPin0EnumInput Read: pin set as input
	RegisterDirclrFieldPin0EnumInput RegisterDirclrFieldPin0EnumType = false

	// RegisterDirclrFieldPin0EnumOutput Read: pin set as output
	RegisterDirclrFieldPin0EnumOutput RegisterDirclrFieldPin0EnumType = true

	// RegisterDirclrFieldPin0EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin0EnumClear RegisterDirclrFieldPin0EnumType = true

	RegisterDirclrFieldPin0Shift = 0
	RegisterDirclrFieldPin0Mask  = 0x1
)

// GetPin0 Set as input pin 0
func (r *RegisterDirclrType) GetPin0() RegisterDirclrFieldPin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin0Mask) != 0
}

// SetPin0 Set as input pin 0
func (r *RegisterDirclrType) SetPin0(value RegisterDirclrFieldPin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin0Mask)
	}
}

type RegisterDirclrFieldPin1EnumType bool

const (
	// RegisterDirclrFieldPin1EnumInput Read: pin set as input
	RegisterDirclrFieldPin1EnumInput RegisterDirclrFieldPin1EnumType = false

	// RegisterDirclrFieldPin1EnumOutput Read: pin set as output
	RegisterDirclrFieldPin1EnumOutput RegisterDirclrFieldPin1EnumType = true

	// RegisterDirclrFieldPin1EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin1EnumClear RegisterDirclrFieldPin1EnumType = true

	RegisterDirclrFieldPin1Shift = 1
	RegisterDirclrFieldPin1Mask  = 0x2
)

// GetPin1 Set as input pin 1
func (r *RegisterDirclrType) GetPin1() RegisterDirclrFieldPin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin1Mask) != 0
}

// SetPin1 Set as input pin 1
func (r *RegisterDirclrType) SetPin1(value RegisterDirclrFieldPin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin1Mask)
	}
}

type RegisterDirclrFieldPin2EnumType bool

const (
	// RegisterDirclrFieldPin2EnumInput Read: pin set as input
	RegisterDirclrFieldPin2EnumInput RegisterDirclrFieldPin2EnumType = false

	// RegisterDirclrFieldPin2EnumOutput Read: pin set as output
	RegisterDirclrFieldPin2EnumOutput RegisterDirclrFieldPin2EnumType = true

	// RegisterDirclrFieldPin2EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin2EnumClear RegisterDirclrFieldPin2EnumType = true

	RegisterDirclrFieldPin2Shift = 2
	RegisterDirclrFieldPin2Mask  = 0x4
)

// GetPin2 Set as input pin 2
func (r *RegisterDirclrType) GetPin2() RegisterDirclrFieldPin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin2Mask) != 0
}

// SetPin2 Set as input pin 2
func (r *RegisterDirclrType) SetPin2(value RegisterDirclrFieldPin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin2Mask)
	}
}

type RegisterDirclrFieldPin3EnumType bool

const (
	// RegisterDirclrFieldPin3EnumInput Read: pin set as input
	RegisterDirclrFieldPin3EnumInput RegisterDirclrFieldPin3EnumType = false

	// RegisterDirclrFieldPin3EnumOutput Read: pin set as output
	RegisterDirclrFieldPin3EnumOutput RegisterDirclrFieldPin3EnumType = true

	// RegisterDirclrFieldPin3EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin3EnumClear RegisterDirclrFieldPin3EnumType = true

	RegisterDirclrFieldPin3Shift = 3
	RegisterDirclrFieldPin3Mask  = 0x8
)

// GetPin3 Set as input pin 3
func (r *RegisterDirclrType) GetPin3() RegisterDirclrFieldPin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin3Mask) != 0
}

// SetPin3 Set as input pin 3
func (r *RegisterDirclrType) SetPin3(value RegisterDirclrFieldPin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin3Mask)
	}
}

type RegisterDirclrFieldPin4EnumType bool

const (
	// RegisterDirclrFieldPin4EnumInput Read: pin set as input
	RegisterDirclrFieldPin4EnumInput RegisterDirclrFieldPin4EnumType = false

	// RegisterDirclrFieldPin4EnumOutput Read: pin set as output
	RegisterDirclrFieldPin4EnumOutput RegisterDirclrFieldPin4EnumType = true

	// RegisterDirclrFieldPin4EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin4EnumClear RegisterDirclrFieldPin4EnumType = true

	RegisterDirclrFieldPin4Shift = 4
	RegisterDirclrFieldPin4Mask  = 0x10
)

// GetPin4 Set as input pin 4
func (r *RegisterDirclrType) GetPin4() RegisterDirclrFieldPin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin4Mask) != 0
}

// SetPin4 Set as input pin 4
func (r *RegisterDirclrType) SetPin4(value RegisterDirclrFieldPin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin4Mask)
	}
}

type RegisterDirclrFieldPin5EnumType bool

const (
	// RegisterDirclrFieldPin5EnumInput Read: pin set as input
	RegisterDirclrFieldPin5EnumInput RegisterDirclrFieldPin5EnumType = false

	// RegisterDirclrFieldPin5EnumOutput Read: pin set as output
	RegisterDirclrFieldPin5EnumOutput RegisterDirclrFieldPin5EnumType = true

	// RegisterDirclrFieldPin5EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin5EnumClear RegisterDirclrFieldPin5EnumType = true

	RegisterDirclrFieldPin5Shift = 5
	RegisterDirclrFieldPin5Mask  = 0x20
)

// GetPin5 Set as input pin 5
func (r *RegisterDirclrType) GetPin5() RegisterDirclrFieldPin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin5Mask) != 0
}

// SetPin5 Set as input pin 5
func (r *RegisterDirclrType) SetPin5(value RegisterDirclrFieldPin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin5Mask)
	}
}

type RegisterDirclrFieldPin6EnumType bool

const (
	// RegisterDirclrFieldPin6EnumInput Read: pin set as input
	RegisterDirclrFieldPin6EnumInput RegisterDirclrFieldPin6EnumType = false

	// RegisterDirclrFieldPin6EnumOutput Read: pin set as output
	RegisterDirclrFieldPin6EnumOutput RegisterDirclrFieldPin6EnumType = true

	// RegisterDirclrFieldPin6EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin6EnumClear RegisterDirclrFieldPin6EnumType = true

	RegisterDirclrFieldPin6Shift = 6
	RegisterDirclrFieldPin6Mask  = 0x40
)

// GetPin6 Set as input pin 6
func (r *RegisterDirclrType) GetPin6() RegisterDirclrFieldPin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin6Mask) != 0
}

// SetPin6 Set as input pin 6
func (r *RegisterDirclrType) SetPin6(value RegisterDirclrFieldPin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin6Mask)
	}
}

type RegisterDirclrFieldPin7EnumType bool

const (
	// RegisterDirclrFieldPin7EnumInput Read: pin set as input
	RegisterDirclrFieldPin7EnumInput RegisterDirclrFieldPin7EnumType = false

	// RegisterDirclrFieldPin7EnumOutput Read: pin set as output
	RegisterDirclrFieldPin7EnumOutput RegisterDirclrFieldPin7EnumType = true

	// RegisterDirclrFieldPin7EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin7EnumClear RegisterDirclrFieldPin7EnumType = true

	RegisterDirclrFieldPin7Shift = 7
	RegisterDirclrFieldPin7Mask  = 0x80
)

// GetPin7 Set as input pin 7
func (r *RegisterDirclrType) GetPin7() RegisterDirclrFieldPin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin7Mask) != 0
}

// SetPin7 Set as input pin 7
func (r *RegisterDirclrType) SetPin7(value RegisterDirclrFieldPin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin7Mask)
	}
}

type RegisterDirclrFieldPin8EnumType bool

const (
	// RegisterDirclrFieldPin8EnumInput Read: pin set as input
	RegisterDirclrFieldPin8EnumInput RegisterDirclrFieldPin8EnumType = false

	// RegisterDirclrFieldPin8EnumOutput Read: pin set as output
	RegisterDirclrFieldPin8EnumOutput RegisterDirclrFieldPin8EnumType = true

	// RegisterDirclrFieldPin8EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin8EnumClear RegisterDirclrFieldPin8EnumType = true

	RegisterDirclrFieldPin8Shift = 8
	RegisterDirclrFieldPin8Mask  = 0x100
)

// GetPin8 Set as input pin 8
func (r *RegisterDirclrType) GetPin8() RegisterDirclrFieldPin8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin8Mask) != 0
}

// SetPin8 Set as input pin 8
func (r *RegisterDirclrType) SetPin8(value RegisterDirclrFieldPin8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin8Mask)
	}
}

type RegisterDirclrFieldPin9EnumType bool

const (
	// RegisterDirclrFieldPin9EnumInput Read: pin set as input
	RegisterDirclrFieldPin9EnumInput RegisterDirclrFieldPin9EnumType = false

	// RegisterDirclrFieldPin9EnumOutput Read: pin set as output
	RegisterDirclrFieldPin9EnumOutput RegisterDirclrFieldPin9EnumType = true

	// RegisterDirclrFieldPin9EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin9EnumClear RegisterDirclrFieldPin9EnumType = true

	RegisterDirclrFieldPin9Shift = 9
	RegisterDirclrFieldPin9Mask  = 0x200
)

// GetPin9 Set as input pin 9
func (r *RegisterDirclrType) GetPin9() RegisterDirclrFieldPin9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin9Mask) != 0
}

// SetPin9 Set as input pin 9
func (r *RegisterDirclrType) SetPin9(value RegisterDirclrFieldPin9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin9Mask)
	}
}

type RegisterDirclrFieldPin10EnumType bool

const (
	// RegisterDirclrFieldPin10EnumInput Read: pin set as input
	RegisterDirclrFieldPin10EnumInput RegisterDirclrFieldPin10EnumType = false

	// RegisterDirclrFieldPin10EnumOutput Read: pin set as output
	RegisterDirclrFieldPin10EnumOutput RegisterDirclrFieldPin10EnumType = true

	// RegisterDirclrFieldPin10EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin10EnumClear RegisterDirclrFieldPin10EnumType = true

	RegisterDirclrFieldPin10Shift = 10
	RegisterDirclrFieldPin10Mask  = 0x400
)

// GetPin10 Set as input pin 10
func (r *RegisterDirclrType) GetPin10() RegisterDirclrFieldPin10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin10Mask) != 0
}

// SetPin10 Set as input pin 10
func (r *RegisterDirclrType) SetPin10(value RegisterDirclrFieldPin10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin10Mask)
	}
}

type RegisterDirclrFieldPin11EnumType bool

const (
	// RegisterDirclrFieldPin11EnumInput Read: pin set as input
	RegisterDirclrFieldPin11EnumInput RegisterDirclrFieldPin11EnumType = false

	// RegisterDirclrFieldPin11EnumOutput Read: pin set as output
	RegisterDirclrFieldPin11EnumOutput RegisterDirclrFieldPin11EnumType = true

	// RegisterDirclrFieldPin11EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin11EnumClear RegisterDirclrFieldPin11EnumType = true

	RegisterDirclrFieldPin11Shift = 11
	RegisterDirclrFieldPin11Mask  = 0x800
)

// GetPin11 Set as input pin 11
func (r *RegisterDirclrType) GetPin11() RegisterDirclrFieldPin11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin11Mask) != 0
}

// SetPin11 Set as input pin 11
func (r *RegisterDirclrType) SetPin11(value RegisterDirclrFieldPin11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin11Mask)
	}
}

type RegisterDirclrFieldPin12EnumType bool

const (
	// RegisterDirclrFieldPin12EnumInput Read: pin set as input
	RegisterDirclrFieldPin12EnumInput RegisterDirclrFieldPin12EnumType = false

	// RegisterDirclrFieldPin12EnumOutput Read: pin set as output
	RegisterDirclrFieldPin12EnumOutput RegisterDirclrFieldPin12EnumType = true

	// RegisterDirclrFieldPin12EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin12EnumClear RegisterDirclrFieldPin12EnumType = true

	RegisterDirclrFieldPin12Shift = 12
	RegisterDirclrFieldPin12Mask  = 0x1000
)

// GetPin12 Set as input pin 12
func (r *RegisterDirclrType) GetPin12() RegisterDirclrFieldPin12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin12Mask) != 0
}

// SetPin12 Set as input pin 12
func (r *RegisterDirclrType) SetPin12(value RegisterDirclrFieldPin12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin12Mask)
	}
}

type RegisterDirclrFieldPin13EnumType bool

const (
	// RegisterDirclrFieldPin13EnumInput Read: pin set as input
	RegisterDirclrFieldPin13EnumInput RegisterDirclrFieldPin13EnumType = false

	// RegisterDirclrFieldPin13EnumOutput Read: pin set as output
	RegisterDirclrFieldPin13EnumOutput RegisterDirclrFieldPin13EnumType = true

	// RegisterDirclrFieldPin13EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin13EnumClear RegisterDirclrFieldPin13EnumType = true

	RegisterDirclrFieldPin13Shift = 13
	RegisterDirclrFieldPin13Mask  = 0x2000
)

// GetPin13 Set as input pin 13
func (r *RegisterDirclrType) GetPin13() RegisterDirclrFieldPin13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin13Mask) != 0
}

// SetPin13 Set as input pin 13
func (r *RegisterDirclrType) SetPin13(value RegisterDirclrFieldPin13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin13Mask)
	}
}

type RegisterDirclrFieldPin14EnumType bool

const (
	// RegisterDirclrFieldPin14EnumInput Read: pin set as input
	RegisterDirclrFieldPin14EnumInput RegisterDirclrFieldPin14EnumType = false

	// RegisterDirclrFieldPin14EnumOutput Read: pin set as output
	RegisterDirclrFieldPin14EnumOutput RegisterDirclrFieldPin14EnumType = true

	// RegisterDirclrFieldPin14EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin14EnumClear RegisterDirclrFieldPin14EnumType = true

	RegisterDirclrFieldPin14Shift = 14
	RegisterDirclrFieldPin14Mask  = 0x4000
)

// GetPin14 Set as input pin 14
func (r *RegisterDirclrType) GetPin14() RegisterDirclrFieldPin14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin14Mask) != 0
}

// SetPin14 Set as input pin 14
func (r *RegisterDirclrType) SetPin14(value RegisterDirclrFieldPin14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin14Mask)
	}
}

type RegisterDirclrFieldPin15EnumType bool

const (
	// RegisterDirclrFieldPin15EnumInput Read: pin set as input
	RegisterDirclrFieldPin15EnumInput RegisterDirclrFieldPin15EnumType = false

	// RegisterDirclrFieldPin15EnumOutput Read: pin set as output
	RegisterDirclrFieldPin15EnumOutput RegisterDirclrFieldPin15EnumType = true

	// RegisterDirclrFieldPin15EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin15EnumClear RegisterDirclrFieldPin15EnumType = true

	RegisterDirclrFieldPin15Shift = 15
	RegisterDirclrFieldPin15Mask  = 0x8000
)

// GetPin15 Set as input pin 15
func (r *RegisterDirclrType) GetPin15() RegisterDirclrFieldPin15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin15Mask) != 0
}

// SetPin15 Set as input pin 15
func (r *RegisterDirclrType) SetPin15(value RegisterDirclrFieldPin15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin15Mask)
	}
}

type RegisterDirclrFieldPin16EnumType bool

const (
	// RegisterDirclrFieldPin16EnumInput Read: pin set as input
	RegisterDirclrFieldPin16EnumInput RegisterDirclrFieldPin16EnumType = false

	// RegisterDirclrFieldPin16EnumOutput Read: pin set as output
	RegisterDirclrFieldPin16EnumOutput RegisterDirclrFieldPin16EnumType = true

	// RegisterDirclrFieldPin16EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin16EnumClear RegisterDirclrFieldPin16EnumType = true

	RegisterDirclrFieldPin16Shift = 16
	RegisterDirclrFieldPin16Mask  = 0x10000
)

// GetPin16 Set as input pin 16
func (r *RegisterDirclrType) GetPin16() RegisterDirclrFieldPin16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin16Mask) != 0
}

// SetPin16 Set as input pin 16
func (r *RegisterDirclrType) SetPin16(value RegisterDirclrFieldPin16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin16Mask)
	}
}

type RegisterDirclrFieldPin17EnumType bool

const (
	// RegisterDirclrFieldPin17EnumInput Read: pin set as input
	RegisterDirclrFieldPin17EnumInput RegisterDirclrFieldPin17EnumType = false

	// RegisterDirclrFieldPin17EnumOutput Read: pin set as output
	RegisterDirclrFieldPin17EnumOutput RegisterDirclrFieldPin17EnumType = true

	// RegisterDirclrFieldPin17EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin17EnumClear RegisterDirclrFieldPin17EnumType = true

	RegisterDirclrFieldPin17Shift = 17
	RegisterDirclrFieldPin17Mask  = 0x20000
)

// GetPin17 Set as input pin 17
func (r *RegisterDirclrType) GetPin17() RegisterDirclrFieldPin17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin17Mask) != 0
}

// SetPin17 Set as input pin 17
func (r *RegisterDirclrType) SetPin17(value RegisterDirclrFieldPin17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin17Mask)
	}
}

type RegisterDirclrFieldPin18EnumType bool

const (
	// RegisterDirclrFieldPin18EnumInput Read: pin set as input
	RegisterDirclrFieldPin18EnumInput RegisterDirclrFieldPin18EnumType = false

	// RegisterDirclrFieldPin18EnumOutput Read: pin set as output
	RegisterDirclrFieldPin18EnumOutput RegisterDirclrFieldPin18EnumType = true

	// RegisterDirclrFieldPin18EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin18EnumClear RegisterDirclrFieldPin18EnumType = true

	RegisterDirclrFieldPin18Shift = 18
	RegisterDirclrFieldPin18Mask  = 0x40000
)

// GetPin18 Set as input pin 18
func (r *RegisterDirclrType) GetPin18() RegisterDirclrFieldPin18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin18Mask) != 0
}

// SetPin18 Set as input pin 18
func (r *RegisterDirclrType) SetPin18(value RegisterDirclrFieldPin18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin18Mask)
	}
}

type RegisterDirclrFieldPin19EnumType bool

const (
	// RegisterDirclrFieldPin19EnumInput Read: pin set as input
	RegisterDirclrFieldPin19EnumInput RegisterDirclrFieldPin19EnumType = false

	// RegisterDirclrFieldPin19EnumOutput Read: pin set as output
	RegisterDirclrFieldPin19EnumOutput RegisterDirclrFieldPin19EnumType = true

	// RegisterDirclrFieldPin19EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin19EnumClear RegisterDirclrFieldPin19EnumType = true

	RegisterDirclrFieldPin19Shift = 19
	RegisterDirclrFieldPin19Mask  = 0x80000
)

// GetPin19 Set as input pin 19
func (r *RegisterDirclrType) GetPin19() RegisterDirclrFieldPin19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin19Mask) != 0
}

// SetPin19 Set as input pin 19
func (r *RegisterDirclrType) SetPin19(value RegisterDirclrFieldPin19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin19Mask)
	}
}

type RegisterDirclrFieldPin20EnumType bool

const (
	// RegisterDirclrFieldPin20EnumInput Read: pin set as input
	RegisterDirclrFieldPin20EnumInput RegisterDirclrFieldPin20EnumType = false

	// RegisterDirclrFieldPin20EnumOutput Read: pin set as output
	RegisterDirclrFieldPin20EnumOutput RegisterDirclrFieldPin20EnumType = true

	// RegisterDirclrFieldPin20EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin20EnumClear RegisterDirclrFieldPin20EnumType = true

	RegisterDirclrFieldPin20Shift = 20
	RegisterDirclrFieldPin20Mask  = 0x100000
)

// GetPin20 Set as input pin 20
func (r *RegisterDirclrType) GetPin20() RegisterDirclrFieldPin20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin20Mask) != 0
}

// SetPin20 Set as input pin 20
func (r *RegisterDirclrType) SetPin20(value RegisterDirclrFieldPin20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin20Mask)
	}
}

type RegisterDirclrFieldPin21EnumType bool

const (
	// RegisterDirclrFieldPin21EnumInput Read: pin set as input
	RegisterDirclrFieldPin21EnumInput RegisterDirclrFieldPin21EnumType = false

	// RegisterDirclrFieldPin21EnumOutput Read: pin set as output
	RegisterDirclrFieldPin21EnumOutput RegisterDirclrFieldPin21EnumType = true

	// RegisterDirclrFieldPin21EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin21EnumClear RegisterDirclrFieldPin21EnumType = true

	RegisterDirclrFieldPin21Shift = 21
	RegisterDirclrFieldPin21Mask  = 0x200000
)

// GetPin21 Set as input pin 21
func (r *RegisterDirclrType) GetPin21() RegisterDirclrFieldPin21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin21Mask) != 0
}

// SetPin21 Set as input pin 21
func (r *RegisterDirclrType) SetPin21(value RegisterDirclrFieldPin21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin21Mask)
	}
}

type RegisterDirclrFieldPin22EnumType bool

const (
	// RegisterDirclrFieldPin22EnumInput Read: pin set as input
	RegisterDirclrFieldPin22EnumInput RegisterDirclrFieldPin22EnumType = false

	// RegisterDirclrFieldPin22EnumOutput Read: pin set as output
	RegisterDirclrFieldPin22EnumOutput RegisterDirclrFieldPin22EnumType = true

	// RegisterDirclrFieldPin22EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin22EnumClear RegisterDirclrFieldPin22EnumType = true

	RegisterDirclrFieldPin22Shift = 22
	RegisterDirclrFieldPin22Mask  = 0x400000
)

// GetPin22 Set as input pin 22
func (r *RegisterDirclrType) GetPin22() RegisterDirclrFieldPin22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin22Mask) != 0
}

// SetPin22 Set as input pin 22
func (r *RegisterDirclrType) SetPin22(value RegisterDirclrFieldPin22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin22Mask)
	}
}

type RegisterDirclrFieldPin23EnumType bool

const (
	// RegisterDirclrFieldPin23EnumInput Read: pin set as input
	RegisterDirclrFieldPin23EnumInput RegisterDirclrFieldPin23EnumType = false

	// RegisterDirclrFieldPin23EnumOutput Read: pin set as output
	RegisterDirclrFieldPin23EnumOutput RegisterDirclrFieldPin23EnumType = true

	// RegisterDirclrFieldPin23EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin23EnumClear RegisterDirclrFieldPin23EnumType = true

	RegisterDirclrFieldPin23Shift = 23
	RegisterDirclrFieldPin23Mask  = 0x800000
)

// GetPin23 Set as input pin 23
func (r *RegisterDirclrType) GetPin23() RegisterDirclrFieldPin23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin23Mask) != 0
}

// SetPin23 Set as input pin 23
func (r *RegisterDirclrType) SetPin23(value RegisterDirclrFieldPin23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin23Mask)
	}
}

type RegisterDirclrFieldPin24EnumType bool

const (
	// RegisterDirclrFieldPin24EnumInput Read: pin set as input
	RegisterDirclrFieldPin24EnumInput RegisterDirclrFieldPin24EnumType = false

	// RegisterDirclrFieldPin24EnumOutput Read: pin set as output
	RegisterDirclrFieldPin24EnumOutput RegisterDirclrFieldPin24EnumType = true

	// RegisterDirclrFieldPin24EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin24EnumClear RegisterDirclrFieldPin24EnumType = true

	RegisterDirclrFieldPin24Shift = 24
	RegisterDirclrFieldPin24Mask  = 0x1000000
)

// GetPin24 Set as input pin 24
func (r *RegisterDirclrType) GetPin24() RegisterDirclrFieldPin24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin24Mask) != 0
}

// SetPin24 Set as input pin 24
func (r *RegisterDirclrType) SetPin24(value RegisterDirclrFieldPin24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin24Mask)
	}
}

type RegisterDirclrFieldPin25EnumType bool

const (
	// RegisterDirclrFieldPin25EnumInput Read: pin set as input
	RegisterDirclrFieldPin25EnumInput RegisterDirclrFieldPin25EnumType = false

	// RegisterDirclrFieldPin25EnumOutput Read: pin set as output
	RegisterDirclrFieldPin25EnumOutput RegisterDirclrFieldPin25EnumType = true

	// RegisterDirclrFieldPin25EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin25EnumClear RegisterDirclrFieldPin25EnumType = true

	RegisterDirclrFieldPin25Shift = 25
	RegisterDirclrFieldPin25Mask  = 0x2000000
)

// GetPin25 Set as input pin 25
func (r *RegisterDirclrType) GetPin25() RegisterDirclrFieldPin25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin25Mask) != 0
}

// SetPin25 Set as input pin 25
func (r *RegisterDirclrType) SetPin25(value RegisterDirclrFieldPin25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin25Mask)
	}
}

type RegisterDirclrFieldPin26EnumType bool

const (
	// RegisterDirclrFieldPin26EnumInput Read: pin set as input
	RegisterDirclrFieldPin26EnumInput RegisterDirclrFieldPin26EnumType = false

	// RegisterDirclrFieldPin26EnumOutput Read: pin set as output
	RegisterDirclrFieldPin26EnumOutput RegisterDirclrFieldPin26EnumType = true

	// RegisterDirclrFieldPin26EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin26EnumClear RegisterDirclrFieldPin26EnumType = true

	RegisterDirclrFieldPin26Shift = 26
	RegisterDirclrFieldPin26Mask  = 0x4000000
)

// GetPin26 Set as input pin 26
func (r *RegisterDirclrType) GetPin26() RegisterDirclrFieldPin26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin26Mask) != 0
}

// SetPin26 Set as input pin 26
func (r *RegisterDirclrType) SetPin26(value RegisterDirclrFieldPin26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin26Mask)
	}
}

type RegisterDirclrFieldPin27EnumType bool

const (
	// RegisterDirclrFieldPin27EnumInput Read: pin set as input
	RegisterDirclrFieldPin27EnumInput RegisterDirclrFieldPin27EnumType = false

	// RegisterDirclrFieldPin27EnumOutput Read: pin set as output
	RegisterDirclrFieldPin27EnumOutput RegisterDirclrFieldPin27EnumType = true

	// RegisterDirclrFieldPin27EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin27EnumClear RegisterDirclrFieldPin27EnumType = true

	RegisterDirclrFieldPin27Shift = 27
	RegisterDirclrFieldPin27Mask  = 0x8000000
)

// GetPin27 Set as input pin 27
func (r *RegisterDirclrType) GetPin27() RegisterDirclrFieldPin27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin27Mask) != 0
}

// SetPin27 Set as input pin 27
func (r *RegisterDirclrType) SetPin27(value RegisterDirclrFieldPin27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin27Mask)
	}
}

type RegisterDirclrFieldPin28EnumType bool

const (
	// RegisterDirclrFieldPin28EnumInput Read: pin set as input
	RegisterDirclrFieldPin28EnumInput RegisterDirclrFieldPin28EnumType = false

	// RegisterDirclrFieldPin28EnumOutput Read: pin set as output
	RegisterDirclrFieldPin28EnumOutput RegisterDirclrFieldPin28EnumType = true

	// RegisterDirclrFieldPin28EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin28EnumClear RegisterDirclrFieldPin28EnumType = true

	RegisterDirclrFieldPin28Shift = 28
	RegisterDirclrFieldPin28Mask  = 0x10000000
)

// GetPin28 Set as input pin 28
func (r *RegisterDirclrType) GetPin28() RegisterDirclrFieldPin28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin28Mask) != 0
}

// SetPin28 Set as input pin 28
func (r *RegisterDirclrType) SetPin28(value RegisterDirclrFieldPin28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin28Mask)
	}
}

type RegisterDirclrFieldPin29EnumType bool

const (
	// RegisterDirclrFieldPin29EnumInput Read: pin set as input
	RegisterDirclrFieldPin29EnumInput RegisterDirclrFieldPin29EnumType = false

	// RegisterDirclrFieldPin29EnumOutput Read: pin set as output
	RegisterDirclrFieldPin29EnumOutput RegisterDirclrFieldPin29EnumType = true

	// RegisterDirclrFieldPin29EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin29EnumClear RegisterDirclrFieldPin29EnumType = true

	RegisterDirclrFieldPin29Shift = 29
	RegisterDirclrFieldPin29Mask  = 0x20000000
)

// GetPin29 Set as input pin 29
func (r *RegisterDirclrType) GetPin29() RegisterDirclrFieldPin29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin29Mask) != 0
}

// SetPin29 Set as input pin 29
func (r *RegisterDirclrType) SetPin29(value RegisterDirclrFieldPin29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin29Mask)
	}
}

type RegisterDirclrFieldPin30EnumType bool

const (
	// RegisterDirclrFieldPin30EnumInput Read: pin set as input
	RegisterDirclrFieldPin30EnumInput RegisterDirclrFieldPin30EnumType = false

	// RegisterDirclrFieldPin30EnumOutput Read: pin set as output
	RegisterDirclrFieldPin30EnumOutput RegisterDirclrFieldPin30EnumType = true

	// RegisterDirclrFieldPin30EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin30EnumClear RegisterDirclrFieldPin30EnumType = true

	RegisterDirclrFieldPin30Shift = 30
	RegisterDirclrFieldPin30Mask  = 0x40000000
)

// GetPin30 Set as input pin 30
func (r *RegisterDirclrType) GetPin30() RegisterDirclrFieldPin30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin30Mask) != 0
}

// SetPin30 Set as input pin 30
func (r *RegisterDirclrType) SetPin30(value RegisterDirclrFieldPin30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin30Mask)
	}
}

type RegisterDirclrFieldPin31EnumType bool

const (
	// RegisterDirclrFieldPin31EnumInput Read: pin set as input
	RegisterDirclrFieldPin31EnumInput RegisterDirclrFieldPin31EnumType = false

	// RegisterDirclrFieldPin31EnumOutput Read: pin set as output
	RegisterDirclrFieldPin31EnumOutput RegisterDirclrFieldPin31EnumType = true

	// RegisterDirclrFieldPin31EnumClear Write: a '1' sets pin to input; a '0' has no effect
	RegisterDirclrFieldPin31EnumClear RegisterDirclrFieldPin31EnumType = true

	RegisterDirclrFieldPin31Shift = 31
	RegisterDirclrFieldPin31Mask  = 0x80000000
)

// GetPin31 Set as input pin 31
func (r *RegisterDirclrType) GetPin31() RegisterDirclrFieldPin31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldPin31Mask) != 0
}

// SetPin31 Set as input pin 31
func (r *RegisterDirclrType) SetPin31(value RegisterDirclrFieldPin31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirclrFieldPin31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirclrFieldPin31Mask)
	}
}

// RegisterLatchType Latch register indicating what GPIO pins that have met the criteria set in the PIN_CNF[n].SENSE registers
type RegisterLatchType uint32

func (r *RegisterLatchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLatchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLatchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLatchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLatchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLatchFieldPin0EnumType bool

const (
	// RegisterLatchFieldPin0EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin0EnumNotlatched RegisterLatchFieldPin0EnumType = false

	// RegisterLatchFieldPin0EnumLatched Criteria has been met
	RegisterLatchFieldPin0EnumLatched RegisterLatchFieldPin0EnumType = true

	RegisterLatchFieldPin0Shift = 0
	RegisterLatchFieldPin0Mask  = 0x1
)

// GetPin0 Status on whether PIN0 has met criteria set in PIN_CNF0.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin0() RegisterLatchFieldPin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin0Mask) != 0
}

// SetPin0 Status on whether PIN0 has met criteria set in PIN_CNF0.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin0(value RegisterLatchFieldPin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin0Mask)
	}
}

type RegisterLatchFieldPin1EnumType bool

const (
	// RegisterLatchFieldPin1EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin1EnumNotlatched RegisterLatchFieldPin1EnumType = false

	// RegisterLatchFieldPin1EnumLatched Criteria has been met
	RegisterLatchFieldPin1EnumLatched RegisterLatchFieldPin1EnumType = true

	RegisterLatchFieldPin1Shift = 1
	RegisterLatchFieldPin1Mask  = 0x2
)

// GetPin1 Status on whether PIN1 has met criteria set in PIN_CNF1.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin1() RegisterLatchFieldPin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin1Mask) != 0
}

// SetPin1 Status on whether PIN1 has met criteria set in PIN_CNF1.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin1(value RegisterLatchFieldPin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin1Mask)
	}
}

type RegisterLatchFieldPin2EnumType bool

const (
	// RegisterLatchFieldPin2EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin2EnumNotlatched RegisterLatchFieldPin2EnumType = false

	// RegisterLatchFieldPin2EnumLatched Criteria has been met
	RegisterLatchFieldPin2EnumLatched RegisterLatchFieldPin2EnumType = true

	RegisterLatchFieldPin2Shift = 2
	RegisterLatchFieldPin2Mask  = 0x4
)

// GetPin2 Status on whether PIN2 has met criteria set in PIN_CNF2.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin2() RegisterLatchFieldPin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin2Mask) != 0
}

// SetPin2 Status on whether PIN2 has met criteria set in PIN_CNF2.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin2(value RegisterLatchFieldPin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin2Mask)
	}
}

type RegisterLatchFieldPin3EnumType bool

const (
	// RegisterLatchFieldPin3EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin3EnumNotlatched RegisterLatchFieldPin3EnumType = false

	// RegisterLatchFieldPin3EnumLatched Criteria has been met
	RegisterLatchFieldPin3EnumLatched RegisterLatchFieldPin3EnumType = true

	RegisterLatchFieldPin3Shift = 3
	RegisterLatchFieldPin3Mask  = 0x8
)

// GetPin3 Status on whether PIN3 has met criteria set in PIN_CNF3.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin3() RegisterLatchFieldPin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin3Mask) != 0
}

// SetPin3 Status on whether PIN3 has met criteria set in PIN_CNF3.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin3(value RegisterLatchFieldPin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin3Mask)
	}
}

type RegisterLatchFieldPin4EnumType bool

const (
	// RegisterLatchFieldPin4EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin4EnumNotlatched RegisterLatchFieldPin4EnumType = false

	// RegisterLatchFieldPin4EnumLatched Criteria has been met
	RegisterLatchFieldPin4EnumLatched RegisterLatchFieldPin4EnumType = true

	RegisterLatchFieldPin4Shift = 4
	RegisterLatchFieldPin4Mask  = 0x10
)

// GetPin4 Status on whether PIN4 has met criteria set in PIN_CNF4.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin4() RegisterLatchFieldPin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin4Mask) != 0
}

// SetPin4 Status on whether PIN4 has met criteria set in PIN_CNF4.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin4(value RegisterLatchFieldPin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin4Mask)
	}
}

type RegisterLatchFieldPin5EnumType bool

const (
	// RegisterLatchFieldPin5EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin5EnumNotlatched RegisterLatchFieldPin5EnumType = false

	// RegisterLatchFieldPin5EnumLatched Criteria has been met
	RegisterLatchFieldPin5EnumLatched RegisterLatchFieldPin5EnumType = true

	RegisterLatchFieldPin5Shift = 5
	RegisterLatchFieldPin5Mask  = 0x20
)

// GetPin5 Status on whether PIN5 has met criteria set in PIN_CNF5.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin5() RegisterLatchFieldPin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin5Mask) != 0
}

// SetPin5 Status on whether PIN5 has met criteria set in PIN_CNF5.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin5(value RegisterLatchFieldPin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin5Mask)
	}
}

type RegisterLatchFieldPin6EnumType bool

const (
	// RegisterLatchFieldPin6EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin6EnumNotlatched RegisterLatchFieldPin6EnumType = false

	// RegisterLatchFieldPin6EnumLatched Criteria has been met
	RegisterLatchFieldPin6EnumLatched RegisterLatchFieldPin6EnumType = true

	RegisterLatchFieldPin6Shift = 6
	RegisterLatchFieldPin6Mask  = 0x40
)

// GetPin6 Status on whether PIN6 has met criteria set in PIN_CNF6.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin6() RegisterLatchFieldPin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin6Mask) != 0
}

// SetPin6 Status on whether PIN6 has met criteria set in PIN_CNF6.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin6(value RegisterLatchFieldPin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin6Mask)
	}
}

type RegisterLatchFieldPin7EnumType bool

const (
	// RegisterLatchFieldPin7EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin7EnumNotlatched RegisterLatchFieldPin7EnumType = false

	// RegisterLatchFieldPin7EnumLatched Criteria has been met
	RegisterLatchFieldPin7EnumLatched RegisterLatchFieldPin7EnumType = true

	RegisterLatchFieldPin7Shift = 7
	RegisterLatchFieldPin7Mask  = 0x80
)

// GetPin7 Status on whether PIN7 has met criteria set in PIN_CNF7.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin7() RegisterLatchFieldPin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin7Mask) != 0
}

// SetPin7 Status on whether PIN7 has met criteria set in PIN_CNF7.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin7(value RegisterLatchFieldPin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin7Mask)
	}
}

type RegisterLatchFieldPin8EnumType bool

const (
	// RegisterLatchFieldPin8EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin8EnumNotlatched RegisterLatchFieldPin8EnumType = false

	// RegisterLatchFieldPin8EnumLatched Criteria has been met
	RegisterLatchFieldPin8EnumLatched RegisterLatchFieldPin8EnumType = true

	RegisterLatchFieldPin8Shift = 8
	RegisterLatchFieldPin8Mask  = 0x100
)

// GetPin8 Status on whether PIN8 has met criteria set in PIN_CNF8.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin8() RegisterLatchFieldPin8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin8Mask) != 0
}

// SetPin8 Status on whether PIN8 has met criteria set in PIN_CNF8.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin8(value RegisterLatchFieldPin8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin8Mask)
	}
}

type RegisterLatchFieldPin9EnumType bool

const (
	// RegisterLatchFieldPin9EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin9EnumNotlatched RegisterLatchFieldPin9EnumType = false

	// RegisterLatchFieldPin9EnumLatched Criteria has been met
	RegisterLatchFieldPin9EnumLatched RegisterLatchFieldPin9EnumType = true

	RegisterLatchFieldPin9Shift = 9
	RegisterLatchFieldPin9Mask  = 0x200
)

// GetPin9 Status on whether PIN9 has met criteria set in PIN_CNF9.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin9() RegisterLatchFieldPin9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin9Mask) != 0
}

// SetPin9 Status on whether PIN9 has met criteria set in PIN_CNF9.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin9(value RegisterLatchFieldPin9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin9Mask)
	}
}

type RegisterLatchFieldPin10EnumType bool

const (
	// RegisterLatchFieldPin10EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin10EnumNotlatched RegisterLatchFieldPin10EnumType = false

	// RegisterLatchFieldPin10EnumLatched Criteria has been met
	RegisterLatchFieldPin10EnumLatched RegisterLatchFieldPin10EnumType = true

	RegisterLatchFieldPin10Shift = 10
	RegisterLatchFieldPin10Mask  = 0x400
)

// GetPin10 Status on whether PIN10 has met criteria set in PIN_CNF10.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin10() RegisterLatchFieldPin10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin10Mask) != 0
}

// SetPin10 Status on whether PIN10 has met criteria set in PIN_CNF10.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin10(value RegisterLatchFieldPin10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin10Mask)
	}
}

type RegisterLatchFieldPin11EnumType bool

const (
	// RegisterLatchFieldPin11EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin11EnumNotlatched RegisterLatchFieldPin11EnumType = false

	// RegisterLatchFieldPin11EnumLatched Criteria has been met
	RegisterLatchFieldPin11EnumLatched RegisterLatchFieldPin11EnumType = true

	RegisterLatchFieldPin11Shift = 11
	RegisterLatchFieldPin11Mask  = 0x800
)

// GetPin11 Status on whether PIN11 has met criteria set in PIN_CNF11.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin11() RegisterLatchFieldPin11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin11Mask) != 0
}

// SetPin11 Status on whether PIN11 has met criteria set in PIN_CNF11.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin11(value RegisterLatchFieldPin11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin11Mask)
	}
}

type RegisterLatchFieldPin12EnumType bool

const (
	// RegisterLatchFieldPin12EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin12EnumNotlatched RegisterLatchFieldPin12EnumType = false

	// RegisterLatchFieldPin12EnumLatched Criteria has been met
	RegisterLatchFieldPin12EnumLatched RegisterLatchFieldPin12EnumType = true

	RegisterLatchFieldPin12Shift = 12
	RegisterLatchFieldPin12Mask  = 0x1000
)

// GetPin12 Status on whether PIN12 has met criteria set in PIN_CNF12.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin12() RegisterLatchFieldPin12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin12Mask) != 0
}

// SetPin12 Status on whether PIN12 has met criteria set in PIN_CNF12.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin12(value RegisterLatchFieldPin12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin12Mask)
	}
}

type RegisterLatchFieldPin13EnumType bool

const (
	// RegisterLatchFieldPin13EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin13EnumNotlatched RegisterLatchFieldPin13EnumType = false

	// RegisterLatchFieldPin13EnumLatched Criteria has been met
	RegisterLatchFieldPin13EnumLatched RegisterLatchFieldPin13EnumType = true

	RegisterLatchFieldPin13Shift = 13
	RegisterLatchFieldPin13Mask  = 0x2000
)

// GetPin13 Status on whether PIN13 has met criteria set in PIN_CNF13.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin13() RegisterLatchFieldPin13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin13Mask) != 0
}

// SetPin13 Status on whether PIN13 has met criteria set in PIN_CNF13.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin13(value RegisterLatchFieldPin13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin13Mask)
	}
}

type RegisterLatchFieldPin14EnumType bool

const (
	// RegisterLatchFieldPin14EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin14EnumNotlatched RegisterLatchFieldPin14EnumType = false

	// RegisterLatchFieldPin14EnumLatched Criteria has been met
	RegisterLatchFieldPin14EnumLatched RegisterLatchFieldPin14EnumType = true

	RegisterLatchFieldPin14Shift = 14
	RegisterLatchFieldPin14Mask  = 0x4000
)

// GetPin14 Status on whether PIN14 has met criteria set in PIN_CNF14.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin14() RegisterLatchFieldPin14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin14Mask) != 0
}

// SetPin14 Status on whether PIN14 has met criteria set in PIN_CNF14.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin14(value RegisterLatchFieldPin14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin14Mask)
	}
}

type RegisterLatchFieldPin15EnumType bool

const (
	// RegisterLatchFieldPin15EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin15EnumNotlatched RegisterLatchFieldPin15EnumType = false

	// RegisterLatchFieldPin15EnumLatched Criteria has been met
	RegisterLatchFieldPin15EnumLatched RegisterLatchFieldPin15EnumType = true

	RegisterLatchFieldPin15Shift = 15
	RegisterLatchFieldPin15Mask  = 0x8000
)

// GetPin15 Status on whether PIN15 has met criteria set in PIN_CNF15.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin15() RegisterLatchFieldPin15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin15Mask) != 0
}

// SetPin15 Status on whether PIN15 has met criteria set in PIN_CNF15.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin15(value RegisterLatchFieldPin15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin15Mask)
	}
}

type RegisterLatchFieldPin16EnumType bool

const (
	// RegisterLatchFieldPin16EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin16EnumNotlatched RegisterLatchFieldPin16EnumType = false

	// RegisterLatchFieldPin16EnumLatched Criteria has been met
	RegisterLatchFieldPin16EnumLatched RegisterLatchFieldPin16EnumType = true

	RegisterLatchFieldPin16Shift = 16
	RegisterLatchFieldPin16Mask  = 0x10000
)

// GetPin16 Status on whether PIN16 has met criteria set in PIN_CNF16.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin16() RegisterLatchFieldPin16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin16Mask) != 0
}

// SetPin16 Status on whether PIN16 has met criteria set in PIN_CNF16.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin16(value RegisterLatchFieldPin16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin16Mask)
	}
}

type RegisterLatchFieldPin17EnumType bool

const (
	// RegisterLatchFieldPin17EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin17EnumNotlatched RegisterLatchFieldPin17EnumType = false

	// RegisterLatchFieldPin17EnumLatched Criteria has been met
	RegisterLatchFieldPin17EnumLatched RegisterLatchFieldPin17EnumType = true

	RegisterLatchFieldPin17Shift = 17
	RegisterLatchFieldPin17Mask  = 0x20000
)

// GetPin17 Status on whether PIN17 has met criteria set in PIN_CNF17.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin17() RegisterLatchFieldPin17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin17Mask) != 0
}

// SetPin17 Status on whether PIN17 has met criteria set in PIN_CNF17.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin17(value RegisterLatchFieldPin17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin17Mask)
	}
}

type RegisterLatchFieldPin18EnumType bool

const (
	// RegisterLatchFieldPin18EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin18EnumNotlatched RegisterLatchFieldPin18EnumType = false

	// RegisterLatchFieldPin18EnumLatched Criteria has been met
	RegisterLatchFieldPin18EnumLatched RegisterLatchFieldPin18EnumType = true

	RegisterLatchFieldPin18Shift = 18
	RegisterLatchFieldPin18Mask  = 0x40000
)

// GetPin18 Status on whether PIN18 has met criteria set in PIN_CNF18.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin18() RegisterLatchFieldPin18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin18Mask) != 0
}

// SetPin18 Status on whether PIN18 has met criteria set in PIN_CNF18.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin18(value RegisterLatchFieldPin18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin18Mask)
	}
}

type RegisterLatchFieldPin19EnumType bool

const (
	// RegisterLatchFieldPin19EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin19EnumNotlatched RegisterLatchFieldPin19EnumType = false

	// RegisterLatchFieldPin19EnumLatched Criteria has been met
	RegisterLatchFieldPin19EnumLatched RegisterLatchFieldPin19EnumType = true

	RegisterLatchFieldPin19Shift = 19
	RegisterLatchFieldPin19Mask  = 0x80000
)

// GetPin19 Status on whether PIN19 has met criteria set in PIN_CNF19.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin19() RegisterLatchFieldPin19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin19Mask) != 0
}

// SetPin19 Status on whether PIN19 has met criteria set in PIN_CNF19.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin19(value RegisterLatchFieldPin19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin19Mask)
	}
}

type RegisterLatchFieldPin20EnumType bool

const (
	// RegisterLatchFieldPin20EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin20EnumNotlatched RegisterLatchFieldPin20EnumType = false

	// RegisterLatchFieldPin20EnumLatched Criteria has been met
	RegisterLatchFieldPin20EnumLatched RegisterLatchFieldPin20EnumType = true

	RegisterLatchFieldPin20Shift = 20
	RegisterLatchFieldPin20Mask  = 0x100000
)

// GetPin20 Status on whether PIN20 has met criteria set in PIN_CNF20.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin20() RegisterLatchFieldPin20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin20Mask) != 0
}

// SetPin20 Status on whether PIN20 has met criteria set in PIN_CNF20.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin20(value RegisterLatchFieldPin20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin20Mask)
	}
}

type RegisterLatchFieldPin21EnumType bool

const (
	// RegisterLatchFieldPin21EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin21EnumNotlatched RegisterLatchFieldPin21EnumType = false

	// RegisterLatchFieldPin21EnumLatched Criteria has been met
	RegisterLatchFieldPin21EnumLatched RegisterLatchFieldPin21EnumType = true

	RegisterLatchFieldPin21Shift = 21
	RegisterLatchFieldPin21Mask  = 0x200000
)

// GetPin21 Status on whether PIN21 has met criteria set in PIN_CNF21.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin21() RegisterLatchFieldPin21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin21Mask) != 0
}

// SetPin21 Status on whether PIN21 has met criteria set in PIN_CNF21.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin21(value RegisterLatchFieldPin21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin21Mask)
	}
}

type RegisterLatchFieldPin22EnumType bool

const (
	// RegisterLatchFieldPin22EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin22EnumNotlatched RegisterLatchFieldPin22EnumType = false

	// RegisterLatchFieldPin22EnumLatched Criteria has been met
	RegisterLatchFieldPin22EnumLatched RegisterLatchFieldPin22EnumType = true

	RegisterLatchFieldPin22Shift = 22
	RegisterLatchFieldPin22Mask  = 0x400000
)

// GetPin22 Status on whether PIN22 has met criteria set in PIN_CNF22.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin22() RegisterLatchFieldPin22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin22Mask) != 0
}

// SetPin22 Status on whether PIN22 has met criteria set in PIN_CNF22.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin22(value RegisterLatchFieldPin22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin22Mask)
	}
}

type RegisterLatchFieldPin23EnumType bool

const (
	// RegisterLatchFieldPin23EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin23EnumNotlatched RegisterLatchFieldPin23EnumType = false

	// RegisterLatchFieldPin23EnumLatched Criteria has been met
	RegisterLatchFieldPin23EnumLatched RegisterLatchFieldPin23EnumType = true

	RegisterLatchFieldPin23Shift = 23
	RegisterLatchFieldPin23Mask  = 0x800000
)

// GetPin23 Status on whether PIN23 has met criteria set in PIN_CNF23.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin23() RegisterLatchFieldPin23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin23Mask) != 0
}

// SetPin23 Status on whether PIN23 has met criteria set in PIN_CNF23.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin23(value RegisterLatchFieldPin23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin23Mask)
	}
}

type RegisterLatchFieldPin24EnumType bool

const (
	// RegisterLatchFieldPin24EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin24EnumNotlatched RegisterLatchFieldPin24EnumType = false

	// RegisterLatchFieldPin24EnumLatched Criteria has been met
	RegisterLatchFieldPin24EnumLatched RegisterLatchFieldPin24EnumType = true

	RegisterLatchFieldPin24Shift = 24
	RegisterLatchFieldPin24Mask  = 0x1000000
)

// GetPin24 Status on whether PIN24 has met criteria set in PIN_CNF24.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin24() RegisterLatchFieldPin24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin24Mask) != 0
}

// SetPin24 Status on whether PIN24 has met criteria set in PIN_CNF24.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin24(value RegisterLatchFieldPin24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin24Mask)
	}
}

type RegisterLatchFieldPin25EnumType bool

const (
	// RegisterLatchFieldPin25EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin25EnumNotlatched RegisterLatchFieldPin25EnumType = false

	// RegisterLatchFieldPin25EnumLatched Criteria has been met
	RegisterLatchFieldPin25EnumLatched RegisterLatchFieldPin25EnumType = true

	RegisterLatchFieldPin25Shift = 25
	RegisterLatchFieldPin25Mask  = 0x2000000
)

// GetPin25 Status on whether PIN25 has met criteria set in PIN_CNF25.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin25() RegisterLatchFieldPin25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin25Mask) != 0
}

// SetPin25 Status on whether PIN25 has met criteria set in PIN_CNF25.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin25(value RegisterLatchFieldPin25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin25Mask)
	}
}

type RegisterLatchFieldPin26EnumType bool

const (
	// RegisterLatchFieldPin26EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin26EnumNotlatched RegisterLatchFieldPin26EnumType = false

	// RegisterLatchFieldPin26EnumLatched Criteria has been met
	RegisterLatchFieldPin26EnumLatched RegisterLatchFieldPin26EnumType = true

	RegisterLatchFieldPin26Shift = 26
	RegisterLatchFieldPin26Mask  = 0x4000000
)

// GetPin26 Status on whether PIN26 has met criteria set in PIN_CNF26.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin26() RegisterLatchFieldPin26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin26Mask) != 0
}

// SetPin26 Status on whether PIN26 has met criteria set in PIN_CNF26.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin26(value RegisterLatchFieldPin26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin26Mask)
	}
}

type RegisterLatchFieldPin27EnumType bool

const (
	// RegisterLatchFieldPin27EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin27EnumNotlatched RegisterLatchFieldPin27EnumType = false

	// RegisterLatchFieldPin27EnumLatched Criteria has been met
	RegisterLatchFieldPin27EnumLatched RegisterLatchFieldPin27EnumType = true

	RegisterLatchFieldPin27Shift = 27
	RegisterLatchFieldPin27Mask  = 0x8000000
)

// GetPin27 Status on whether PIN27 has met criteria set in PIN_CNF27.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin27() RegisterLatchFieldPin27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin27Mask) != 0
}

// SetPin27 Status on whether PIN27 has met criteria set in PIN_CNF27.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin27(value RegisterLatchFieldPin27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin27Mask)
	}
}

type RegisterLatchFieldPin28EnumType bool

const (
	// RegisterLatchFieldPin28EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin28EnumNotlatched RegisterLatchFieldPin28EnumType = false

	// RegisterLatchFieldPin28EnumLatched Criteria has been met
	RegisterLatchFieldPin28EnumLatched RegisterLatchFieldPin28EnumType = true

	RegisterLatchFieldPin28Shift = 28
	RegisterLatchFieldPin28Mask  = 0x10000000
)

// GetPin28 Status on whether PIN28 has met criteria set in PIN_CNF28.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin28() RegisterLatchFieldPin28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin28Mask) != 0
}

// SetPin28 Status on whether PIN28 has met criteria set in PIN_CNF28.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin28(value RegisterLatchFieldPin28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin28Mask)
	}
}

type RegisterLatchFieldPin29EnumType bool

const (
	// RegisterLatchFieldPin29EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin29EnumNotlatched RegisterLatchFieldPin29EnumType = false

	// RegisterLatchFieldPin29EnumLatched Criteria has been met
	RegisterLatchFieldPin29EnumLatched RegisterLatchFieldPin29EnumType = true

	RegisterLatchFieldPin29Shift = 29
	RegisterLatchFieldPin29Mask  = 0x20000000
)

// GetPin29 Status on whether PIN29 has met criteria set in PIN_CNF29.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin29() RegisterLatchFieldPin29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin29Mask) != 0
}

// SetPin29 Status on whether PIN29 has met criteria set in PIN_CNF29.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin29(value RegisterLatchFieldPin29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin29Mask)
	}
}

type RegisterLatchFieldPin30EnumType bool

const (
	// RegisterLatchFieldPin30EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin30EnumNotlatched RegisterLatchFieldPin30EnumType = false

	// RegisterLatchFieldPin30EnumLatched Criteria has been met
	RegisterLatchFieldPin30EnumLatched RegisterLatchFieldPin30EnumType = true

	RegisterLatchFieldPin30Shift = 30
	RegisterLatchFieldPin30Mask  = 0x40000000
)

// GetPin30 Status on whether PIN30 has met criteria set in PIN_CNF30.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin30() RegisterLatchFieldPin30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin30Mask) != 0
}

// SetPin30 Status on whether PIN30 has met criteria set in PIN_CNF30.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin30(value RegisterLatchFieldPin30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin30Mask)
	}
}

type RegisterLatchFieldPin31EnumType bool

const (
	// RegisterLatchFieldPin31EnumNotlatched Criteria has not been met
	RegisterLatchFieldPin31EnumNotlatched RegisterLatchFieldPin31EnumType = false

	// RegisterLatchFieldPin31EnumLatched Criteria has been met
	RegisterLatchFieldPin31EnumLatched RegisterLatchFieldPin31EnumType = true

	RegisterLatchFieldPin31Shift = 31
	RegisterLatchFieldPin31Mask  = 0x80000000
)

// GetPin31 Status on whether PIN31 has met criteria set in PIN_CNF31.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) GetPin31() RegisterLatchFieldPin31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLatchFieldPin31Mask) != 0
}

// SetPin31 Status on whether PIN31 has met criteria set in PIN_CNF31.SENSE register. Write '1' to clear.
func (r *RegisterLatchType) SetPin31(value RegisterLatchFieldPin31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLatchFieldPin31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLatchFieldPin31Mask)
	}
}

// RegisterDetectmodeType Select between default DETECT signal behavior and LDETECT mode
type RegisterDetectmodeType uint32

func (r *RegisterDetectmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDetectmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDetectmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDetectmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDetectmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDetectmodeFieldDetectmodeEnumType bool

const (
	// RegisterDetectmodeFieldDetectmodeEnumDefault DETECT directly connected to PIN DETECT signals
	RegisterDetectmodeFieldDetectmodeEnumDefault RegisterDetectmodeFieldDetectmodeEnumType = false

	// RegisterDetectmodeFieldDetectmodeEnumLdetect Use the latched LDETECT behavior
	RegisterDetectmodeFieldDetectmodeEnumLdetect RegisterDetectmodeFieldDetectmodeEnumType = true

	RegisterDetectmodeFieldDetectmodeShift = 0
	RegisterDetectmodeFieldDetectmodeMask  = 0x1
)

// GetDetectmode Select between default DETECT signal behavior and LDETECT mode
func (r *RegisterDetectmodeType) GetDetectmode() RegisterDetectmodeFieldDetectmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDetectmodeFieldDetectmodeMask) != 0
}

// SetDetectmode Select between default DETECT signal behavior and LDETECT mode
func (r *RegisterDetectmodeType) SetDetectmode(value RegisterDetectmodeFieldDetectmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDetectmodeFieldDetectmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDetectmodeFieldDetectmodeMask)
	}
}

// RegisterPincnfType Description collection: Configuration of GPIO pins
type RegisterPincnfType uint32

func (r *RegisterPincnfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPincnfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPincnfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPincnfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPincnfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPincnfFieldDirEnumType bool

const (
	// RegisterPincnfFieldDirEnumInput Configure pin as an input pin
	RegisterPincnfFieldDirEnumInput RegisterPincnfFieldDirEnumType = false

	// RegisterPincnfFieldDirEnumOutput Configure pin as an output pin
	RegisterPincnfFieldDirEnumOutput RegisterPincnfFieldDirEnumType = true

	RegisterPincnfFieldDirShift = 0
	RegisterPincnfFieldDirMask  = 0x1
)

// GetDir Pin direction. Same physical register as DIR register
func (r *RegisterPincnfType) GetDir() RegisterPincnfFieldDirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPincnfFieldDirMask) != 0
}

// SetDir Pin direction. Same physical register as DIR register
func (r *RegisterPincnfType) SetDir(value RegisterPincnfFieldDirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPincnfFieldDirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPincnfFieldDirMask)
	}
}

type RegisterPincnfFieldInputEnumType bool

const (
	// RegisterPincnfFieldInputEnumConnect Connect input buffer
	RegisterPincnfFieldInputEnumConnect RegisterPincnfFieldInputEnumType = false

	// RegisterPincnfFieldInputEnumDisconnect Disconnect input buffer
	RegisterPincnfFieldInputEnumDisconnect RegisterPincnfFieldInputEnumType = true

	RegisterPincnfFieldInputShift = 1
	RegisterPincnfFieldInputMask  = 0x2
)

// GetInput Connect or disconnect input buffer
func (r *RegisterPincnfType) GetInput() RegisterPincnfFieldInputEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPincnfFieldInputMask) != 0
}

// SetInput Connect or disconnect input buffer
func (r *RegisterPincnfType) SetInput(value RegisterPincnfFieldInputEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPincnfFieldInputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPincnfFieldInputMask)
	}
}

type RegisterPincnfFieldPullEnumType uint8

const (
	// RegisterPincnfFieldPullEnumDisabled No pull
	RegisterPincnfFieldPullEnumDisabled RegisterPincnfFieldPullEnumType = 0x0

	// RegisterPincnfFieldPullEnumPulldown Pull down on pin
	RegisterPincnfFieldPullEnumPulldown RegisterPincnfFieldPullEnumType = 0x1

	// RegisterPincnfFieldPullEnumPullup Pull up on pin
	RegisterPincnfFieldPullEnumPullup RegisterPincnfFieldPullEnumType = 0x3

	RegisterPincnfFieldPullShift = 2
	RegisterPincnfFieldPullMask  = 0xc
)

// GetPull Pull configuration
func (r *RegisterPincnfType) GetPull() RegisterPincnfFieldPullEnumType {
	return RegisterPincnfFieldPullEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPincnfFieldPullMask) >> RegisterPincnfFieldPullShift)
}

// SetPull Pull configuration
func (r *RegisterPincnfType) SetPull(value RegisterPincnfFieldPullEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPincnfFieldPullMask)|(uint32(value)<<RegisterPincnfFieldPullShift))
}

type RegisterPincnfFieldDriveEnumType uint8

const (
	// RegisterPincnfFieldDriveEnumS0s1 Standard '0', standard '1'
	RegisterPincnfFieldDriveEnumS0s1 RegisterPincnfFieldDriveEnumType = 0x0

	// RegisterPincnfFieldDriveEnumH0s1 High drive '0', standard '1'
	RegisterPincnfFieldDriveEnumH0s1 RegisterPincnfFieldDriveEnumType = 0x1

	// RegisterPincnfFieldDriveEnumS0h1 Standard '0', high drive '1'
	RegisterPincnfFieldDriveEnumS0h1 RegisterPincnfFieldDriveEnumType = 0x2

	// RegisterPincnfFieldDriveEnumH0h1 High drive '0', high 'drive '1''
	RegisterPincnfFieldDriveEnumH0h1 RegisterPincnfFieldDriveEnumType = 0x3

	// RegisterPincnfFieldDriveEnumD0s1 Disconnect '0' standard '1' (normally used for wired-or connections)
	RegisterPincnfFieldDriveEnumD0s1 RegisterPincnfFieldDriveEnumType = 0x4

	// RegisterPincnfFieldDriveEnumD0h1 Disconnect '0', high drive '1' (normally used for wired-or connections)
	RegisterPincnfFieldDriveEnumD0h1 RegisterPincnfFieldDriveEnumType = 0x5

	// RegisterPincnfFieldDriveEnumS0d1 Standard '0'. disconnect '1' (normally used for wired-and connections)
	RegisterPincnfFieldDriveEnumS0d1 RegisterPincnfFieldDriveEnumType = 0x6

	// RegisterPincnfFieldDriveEnumH0d1 High drive '0', disconnect '1' (normally used for wired-and connections)
	RegisterPincnfFieldDriveEnumH0d1 RegisterPincnfFieldDriveEnumType = 0x7

	RegisterPincnfFieldDriveShift = 8
	RegisterPincnfFieldDriveMask  = 0x700
)

// GetDrive Drive configuration
func (r *RegisterPincnfType) GetDrive() RegisterPincnfFieldDriveEnumType {
	return RegisterPincnfFieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPincnfFieldDriveMask) >> RegisterPincnfFieldDriveShift)
}

// SetDrive Drive configuration
func (r *RegisterPincnfType) SetDrive(value RegisterPincnfFieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPincnfFieldDriveMask)|(uint32(value)<<RegisterPincnfFieldDriveShift))
}

type RegisterPincnfFieldSenseEnumType uint8

const (
	// RegisterPincnfFieldSenseEnumDisabled Disabled
	RegisterPincnfFieldSenseEnumDisabled RegisterPincnfFieldSenseEnumType = 0x0

	// RegisterPincnfFieldSenseEnumHigh Sense for high level
	RegisterPincnfFieldSenseEnumHigh RegisterPincnfFieldSenseEnumType = 0x2

	// RegisterPincnfFieldSenseEnumLow Sense for low level
	RegisterPincnfFieldSenseEnumLow RegisterPincnfFieldSenseEnumType = 0x3

	RegisterPincnfFieldSenseShift = 16
	RegisterPincnfFieldSenseMask  = 0x30000
)

// GetSense Pin sensing mechanism
func (r *RegisterPincnfType) GetSense() RegisterPincnfFieldSenseEnumType {
	return RegisterPincnfFieldSenseEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPincnfFieldSenseMask) >> RegisterPincnfFieldSenseShift)
}

// SetSense Pin sensing mechanism
func (r *RegisterPincnfType) SetSense(value RegisterPincnfFieldSenseEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPincnfFieldSenseMask)|(uint32(value)<<RegisterPincnfFieldSenseShift))
}
