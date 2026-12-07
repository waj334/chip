//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package ppi

import (
	"unsafe"
	"volatile"
)

var (
	Ppi = (*_ppi)(unsafe.Pointer(uintptr(0x4001f000)))
)

type _ppi struct {
	TasksChg [6]_subTasksChg
	_        [1232]byte
	Chen     RegisterChenType
	Chenset  RegisterChensetType
	Chenclr  RegisterChenclrType
	_        [4]byte
	Ch       [20]_subCh
	_        [592]byte
	Chg      [6]RegisterChgType
	_        [248]byte
	Fork     [32]_subFork
}

type _subTasksChg struct {
	En  RegisterEnType
	Dis RegisterDisType
}

type _subCh struct {
	Eep RegisterEepType
	Tep RegisterTepType
}

type _subFork struct {
	Tep RegisterTepType
}

// RegisterChenType Channel enable register
type RegisterChenType uint32

func (r *RegisterChenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChenFieldCh0EnumType bool

const (
	// RegisterChenFieldCh0EnumDisabled Disable channel
	RegisterChenFieldCh0EnumDisabled RegisterChenFieldCh0EnumType = false

	// RegisterChenFieldCh0EnumEnabled Enable channel
	RegisterChenFieldCh0EnumEnabled RegisterChenFieldCh0EnumType = true

	RegisterChenFieldCh0Shift = 0
	RegisterChenFieldCh0Mask  = 0x1
)

// GetCh0 Enable or disable channel 0
func (r *RegisterChenType) GetCh0() RegisterChenFieldCh0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh0Mask) != 0
}

// SetCh0 Enable or disable channel 0
func (r *RegisterChenType) SetCh0(value RegisterChenFieldCh0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh0Mask)
	}
}

type RegisterChenFieldCh1EnumType bool

const (
	// RegisterChenFieldCh1EnumDisabled Disable channel
	RegisterChenFieldCh1EnumDisabled RegisterChenFieldCh1EnumType = false

	// RegisterChenFieldCh1EnumEnabled Enable channel
	RegisterChenFieldCh1EnumEnabled RegisterChenFieldCh1EnumType = true

	RegisterChenFieldCh1Shift = 1
	RegisterChenFieldCh1Mask  = 0x2
)

// GetCh1 Enable or disable channel 1
func (r *RegisterChenType) GetCh1() RegisterChenFieldCh1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh1Mask) != 0
}

// SetCh1 Enable or disable channel 1
func (r *RegisterChenType) SetCh1(value RegisterChenFieldCh1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh1Mask)
	}
}

type RegisterChenFieldCh2EnumType bool

const (
	// RegisterChenFieldCh2EnumDisabled Disable channel
	RegisterChenFieldCh2EnumDisabled RegisterChenFieldCh2EnumType = false

	// RegisterChenFieldCh2EnumEnabled Enable channel
	RegisterChenFieldCh2EnumEnabled RegisterChenFieldCh2EnumType = true

	RegisterChenFieldCh2Shift = 2
	RegisterChenFieldCh2Mask  = 0x4
)

// GetCh2 Enable or disable channel 2
func (r *RegisterChenType) GetCh2() RegisterChenFieldCh2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh2Mask) != 0
}

// SetCh2 Enable or disable channel 2
func (r *RegisterChenType) SetCh2(value RegisterChenFieldCh2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh2Mask)
	}
}

type RegisterChenFieldCh3EnumType bool

const (
	// RegisterChenFieldCh3EnumDisabled Disable channel
	RegisterChenFieldCh3EnumDisabled RegisterChenFieldCh3EnumType = false

	// RegisterChenFieldCh3EnumEnabled Enable channel
	RegisterChenFieldCh3EnumEnabled RegisterChenFieldCh3EnumType = true

	RegisterChenFieldCh3Shift = 3
	RegisterChenFieldCh3Mask  = 0x8
)

// GetCh3 Enable or disable channel 3
func (r *RegisterChenType) GetCh3() RegisterChenFieldCh3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh3Mask) != 0
}

// SetCh3 Enable or disable channel 3
func (r *RegisterChenType) SetCh3(value RegisterChenFieldCh3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh3Mask)
	}
}

type RegisterChenFieldCh4EnumType bool

const (
	// RegisterChenFieldCh4EnumDisabled Disable channel
	RegisterChenFieldCh4EnumDisabled RegisterChenFieldCh4EnumType = false

	// RegisterChenFieldCh4EnumEnabled Enable channel
	RegisterChenFieldCh4EnumEnabled RegisterChenFieldCh4EnumType = true

	RegisterChenFieldCh4Shift = 4
	RegisterChenFieldCh4Mask  = 0x10
)

// GetCh4 Enable or disable channel 4
func (r *RegisterChenType) GetCh4() RegisterChenFieldCh4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh4Mask) != 0
}

// SetCh4 Enable or disable channel 4
func (r *RegisterChenType) SetCh4(value RegisterChenFieldCh4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh4Mask)
	}
}

type RegisterChenFieldCh5EnumType bool

const (
	// RegisterChenFieldCh5EnumDisabled Disable channel
	RegisterChenFieldCh5EnumDisabled RegisterChenFieldCh5EnumType = false

	// RegisterChenFieldCh5EnumEnabled Enable channel
	RegisterChenFieldCh5EnumEnabled RegisterChenFieldCh5EnumType = true

	RegisterChenFieldCh5Shift = 5
	RegisterChenFieldCh5Mask  = 0x20
)

// GetCh5 Enable or disable channel 5
func (r *RegisterChenType) GetCh5() RegisterChenFieldCh5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh5Mask) != 0
}

// SetCh5 Enable or disable channel 5
func (r *RegisterChenType) SetCh5(value RegisterChenFieldCh5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh5Mask)
	}
}

type RegisterChenFieldCh6EnumType bool

const (
	// RegisterChenFieldCh6EnumDisabled Disable channel
	RegisterChenFieldCh6EnumDisabled RegisterChenFieldCh6EnumType = false

	// RegisterChenFieldCh6EnumEnabled Enable channel
	RegisterChenFieldCh6EnumEnabled RegisterChenFieldCh6EnumType = true

	RegisterChenFieldCh6Shift = 6
	RegisterChenFieldCh6Mask  = 0x40
)

// GetCh6 Enable or disable channel 6
func (r *RegisterChenType) GetCh6() RegisterChenFieldCh6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh6Mask) != 0
}

// SetCh6 Enable or disable channel 6
func (r *RegisterChenType) SetCh6(value RegisterChenFieldCh6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh6Mask)
	}
}

type RegisterChenFieldCh7EnumType bool

const (
	// RegisterChenFieldCh7EnumDisabled Disable channel
	RegisterChenFieldCh7EnumDisabled RegisterChenFieldCh7EnumType = false

	// RegisterChenFieldCh7EnumEnabled Enable channel
	RegisterChenFieldCh7EnumEnabled RegisterChenFieldCh7EnumType = true

	RegisterChenFieldCh7Shift = 7
	RegisterChenFieldCh7Mask  = 0x80
)

// GetCh7 Enable or disable channel 7
func (r *RegisterChenType) GetCh7() RegisterChenFieldCh7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh7Mask) != 0
}

// SetCh7 Enable or disable channel 7
func (r *RegisterChenType) SetCh7(value RegisterChenFieldCh7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh7Mask)
	}
}

type RegisterChenFieldCh8EnumType bool

const (
	// RegisterChenFieldCh8EnumDisabled Disable channel
	RegisterChenFieldCh8EnumDisabled RegisterChenFieldCh8EnumType = false

	// RegisterChenFieldCh8EnumEnabled Enable channel
	RegisterChenFieldCh8EnumEnabled RegisterChenFieldCh8EnumType = true

	RegisterChenFieldCh8Shift = 8
	RegisterChenFieldCh8Mask  = 0x100
)

// GetCh8 Enable or disable channel 8
func (r *RegisterChenType) GetCh8() RegisterChenFieldCh8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh8Mask) != 0
}

// SetCh8 Enable or disable channel 8
func (r *RegisterChenType) SetCh8(value RegisterChenFieldCh8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh8Mask)
	}
}

type RegisterChenFieldCh9EnumType bool

const (
	// RegisterChenFieldCh9EnumDisabled Disable channel
	RegisterChenFieldCh9EnumDisabled RegisterChenFieldCh9EnumType = false

	// RegisterChenFieldCh9EnumEnabled Enable channel
	RegisterChenFieldCh9EnumEnabled RegisterChenFieldCh9EnumType = true

	RegisterChenFieldCh9Shift = 9
	RegisterChenFieldCh9Mask  = 0x200
)

// GetCh9 Enable or disable channel 9
func (r *RegisterChenType) GetCh9() RegisterChenFieldCh9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh9Mask) != 0
}

// SetCh9 Enable or disable channel 9
func (r *RegisterChenType) SetCh9(value RegisterChenFieldCh9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh9Mask)
	}
}

type RegisterChenFieldCh10EnumType bool

const (
	// RegisterChenFieldCh10EnumDisabled Disable channel
	RegisterChenFieldCh10EnumDisabled RegisterChenFieldCh10EnumType = false

	// RegisterChenFieldCh10EnumEnabled Enable channel
	RegisterChenFieldCh10EnumEnabled RegisterChenFieldCh10EnumType = true

	RegisterChenFieldCh10Shift = 10
	RegisterChenFieldCh10Mask  = 0x400
)

// GetCh10 Enable or disable channel 10
func (r *RegisterChenType) GetCh10() RegisterChenFieldCh10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh10Mask) != 0
}

// SetCh10 Enable or disable channel 10
func (r *RegisterChenType) SetCh10(value RegisterChenFieldCh10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh10Mask)
	}
}

type RegisterChenFieldCh11EnumType bool

const (
	// RegisterChenFieldCh11EnumDisabled Disable channel
	RegisterChenFieldCh11EnumDisabled RegisterChenFieldCh11EnumType = false

	// RegisterChenFieldCh11EnumEnabled Enable channel
	RegisterChenFieldCh11EnumEnabled RegisterChenFieldCh11EnumType = true

	RegisterChenFieldCh11Shift = 11
	RegisterChenFieldCh11Mask  = 0x800
)

// GetCh11 Enable or disable channel 11
func (r *RegisterChenType) GetCh11() RegisterChenFieldCh11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh11Mask) != 0
}

// SetCh11 Enable or disable channel 11
func (r *RegisterChenType) SetCh11(value RegisterChenFieldCh11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh11Mask)
	}
}

type RegisterChenFieldCh12EnumType bool

const (
	// RegisterChenFieldCh12EnumDisabled Disable channel
	RegisterChenFieldCh12EnumDisabled RegisterChenFieldCh12EnumType = false

	// RegisterChenFieldCh12EnumEnabled Enable channel
	RegisterChenFieldCh12EnumEnabled RegisterChenFieldCh12EnumType = true

	RegisterChenFieldCh12Shift = 12
	RegisterChenFieldCh12Mask  = 0x1000
)

// GetCh12 Enable or disable channel 12
func (r *RegisterChenType) GetCh12() RegisterChenFieldCh12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh12Mask) != 0
}

// SetCh12 Enable or disable channel 12
func (r *RegisterChenType) SetCh12(value RegisterChenFieldCh12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh12Mask)
	}
}

type RegisterChenFieldCh13EnumType bool

const (
	// RegisterChenFieldCh13EnumDisabled Disable channel
	RegisterChenFieldCh13EnumDisabled RegisterChenFieldCh13EnumType = false

	// RegisterChenFieldCh13EnumEnabled Enable channel
	RegisterChenFieldCh13EnumEnabled RegisterChenFieldCh13EnumType = true

	RegisterChenFieldCh13Shift = 13
	RegisterChenFieldCh13Mask  = 0x2000
)

// GetCh13 Enable or disable channel 13
func (r *RegisterChenType) GetCh13() RegisterChenFieldCh13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh13Mask) != 0
}

// SetCh13 Enable or disable channel 13
func (r *RegisterChenType) SetCh13(value RegisterChenFieldCh13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh13Mask)
	}
}

type RegisterChenFieldCh14EnumType bool

const (
	// RegisterChenFieldCh14EnumDisabled Disable channel
	RegisterChenFieldCh14EnumDisabled RegisterChenFieldCh14EnumType = false

	// RegisterChenFieldCh14EnumEnabled Enable channel
	RegisterChenFieldCh14EnumEnabled RegisterChenFieldCh14EnumType = true

	RegisterChenFieldCh14Shift = 14
	RegisterChenFieldCh14Mask  = 0x4000
)

// GetCh14 Enable or disable channel 14
func (r *RegisterChenType) GetCh14() RegisterChenFieldCh14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh14Mask) != 0
}

// SetCh14 Enable or disable channel 14
func (r *RegisterChenType) SetCh14(value RegisterChenFieldCh14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh14Mask)
	}
}

type RegisterChenFieldCh15EnumType bool

const (
	// RegisterChenFieldCh15EnumDisabled Disable channel
	RegisterChenFieldCh15EnumDisabled RegisterChenFieldCh15EnumType = false

	// RegisterChenFieldCh15EnumEnabled Enable channel
	RegisterChenFieldCh15EnumEnabled RegisterChenFieldCh15EnumType = true

	RegisterChenFieldCh15Shift = 15
	RegisterChenFieldCh15Mask  = 0x8000
)

// GetCh15 Enable or disable channel 15
func (r *RegisterChenType) GetCh15() RegisterChenFieldCh15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh15Mask) != 0
}

// SetCh15 Enable or disable channel 15
func (r *RegisterChenType) SetCh15(value RegisterChenFieldCh15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh15Mask)
	}
}

type RegisterChenFieldCh16EnumType bool

const (
	// RegisterChenFieldCh16EnumDisabled Disable channel
	RegisterChenFieldCh16EnumDisabled RegisterChenFieldCh16EnumType = false

	// RegisterChenFieldCh16EnumEnabled Enable channel
	RegisterChenFieldCh16EnumEnabled RegisterChenFieldCh16EnumType = true

	RegisterChenFieldCh16Shift = 16
	RegisterChenFieldCh16Mask  = 0x10000
)

// GetCh16 Enable or disable channel 16
func (r *RegisterChenType) GetCh16() RegisterChenFieldCh16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh16Mask) != 0
}

// SetCh16 Enable or disable channel 16
func (r *RegisterChenType) SetCh16(value RegisterChenFieldCh16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh16Mask)
	}
}

type RegisterChenFieldCh17EnumType bool

const (
	// RegisterChenFieldCh17EnumDisabled Disable channel
	RegisterChenFieldCh17EnumDisabled RegisterChenFieldCh17EnumType = false

	// RegisterChenFieldCh17EnumEnabled Enable channel
	RegisterChenFieldCh17EnumEnabled RegisterChenFieldCh17EnumType = true

	RegisterChenFieldCh17Shift = 17
	RegisterChenFieldCh17Mask  = 0x20000
)

// GetCh17 Enable or disable channel 17
func (r *RegisterChenType) GetCh17() RegisterChenFieldCh17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh17Mask) != 0
}

// SetCh17 Enable or disable channel 17
func (r *RegisterChenType) SetCh17(value RegisterChenFieldCh17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh17Mask)
	}
}

type RegisterChenFieldCh18EnumType bool

const (
	// RegisterChenFieldCh18EnumDisabled Disable channel
	RegisterChenFieldCh18EnumDisabled RegisterChenFieldCh18EnumType = false

	// RegisterChenFieldCh18EnumEnabled Enable channel
	RegisterChenFieldCh18EnumEnabled RegisterChenFieldCh18EnumType = true

	RegisterChenFieldCh18Shift = 18
	RegisterChenFieldCh18Mask  = 0x40000
)

// GetCh18 Enable or disable channel 18
func (r *RegisterChenType) GetCh18() RegisterChenFieldCh18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh18Mask) != 0
}

// SetCh18 Enable or disable channel 18
func (r *RegisterChenType) SetCh18(value RegisterChenFieldCh18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh18Mask)
	}
}

type RegisterChenFieldCh19EnumType bool

const (
	// RegisterChenFieldCh19EnumDisabled Disable channel
	RegisterChenFieldCh19EnumDisabled RegisterChenFieldCh19EnumType = false

	// RegisterChenFieldCh19EnumEnabled Enable channel
	RegisterChenFieldCh19EnumEnabled RegisterChenFieldCh19EnumType = true

	RegisterChenFieldCh19Shift = 19
	RegisterChenFieldCh19Mask  = 0x80000
)

// GetCh19 Enable or disable channel 19
func (r *RegisterChenType) GetCh19() RegisterChenFieldCh19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh19Mask) != 0
}

// SetCh19 Enable or disable channel 19
func (r *RegisterChenType) SetCh19(value RegisterChenFieldCh19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh19Mask)
	}
}

type RegisterChenFieldCh20EnumType bool

const (
	// RegisterChenFieldCh20EnumDisabled Disable channel
	RegisterChenFieldCh20EnumDisabled RegisterChenFieldCh20EnumType = false

	// RegisterChenFieldCh20EnumEnabled Enable channel
	RegisterChenFieldCh20EnumEnabled RegisterChenFieldCh20EnumType = true

	RegisterChenFieldCh20Shift = 20
	RegisterChenFieldCh20Mask  = 0x100000
)

// GetCh20 Enable or disable channel 20
func (r *RegisterChenType) GetCh20() RegisterChenFieldCh20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh20Mask) != 0
}

// SetCh20 Enable or disable channel 20
func (r *RegisterChenType) SetCh20(value RegisterChenFieldCh20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh20Mask)
	}
}

type RegisterChenFieldCh21EnumType bool

const (
	// RegisterChenFieldCh21EnumDisabled Disable channel
	RegisterChenFieldCh21EnumDisabled RegisterChenFieldCh21EnumType = false

	// RegisterChenFieldCh21EnumEnabled Enable channel
	RegisterChenFieldCh21EnumEnabled RegisterChenFieldCh21EnumType = true

	RegisterChenFieldCh21Shift = 21
	RegisterChenFieldCh21Mask  = 0x200000
)

// GetCh21 Enable or disable channel 21
func (r *RegisterChenType) GetCh21() RegisterChenFieldCh21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh21Mask) != 0
}

// SetCh21 Enable or disable channel 21
func (r *RegisterChenType) SetCh21(value RegisterChenFieldCh21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh21Mask)
	}
}

type RegisterChenFieldCh22EnumType bool

const (
	// RegisterChenFieldCh22EnumDisabled Disable channel
	RegisterChenFieldCh22EnumDisabled RegisterChenFieldCh22EnumType = false

	// RegisterChenFieldCh22EnumEnabled Enable channel
	RegisterChenFieldCh22EnumEnabled RegisterChenFieldCh22EnumType = true

	RegisterChenFieldCh22Shift = 22
	RegisterChenFieldCh22Mask  = 0x400000
)

// GetCh22 Enable or disable channel 22
func (r *RegisterChenType) GetCh22() RegisterChenFieldCh22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh22Mask) != 0
}

// SetCh22 Enable or disable channel 22
func (r *RegisterChenType) SetCh22(value RegisterChenFieldCh22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh22Mask)
	}
}

type RegisterChenFieldCh23EnumType bool

const (
	// RegisterChenFieldCh23EnumDisabled Disable channel
	RegisterChenFieldCh23EnumDisabled RegisterChenFieldCh23EnumType = false

	// RegisterChenFieldCh23EnumEnabled Enable channel
	RegisterChenFieldCh23EnumEnabled RegisterChenFieldCh23EnumType = true

	RegisterChenFieldCh23Shift = 23
	RegisterChenFieldCh23Mask  = 0x800000
)

// GetCh23 Enable or disable channel 23
func (r *RegisterChenType) GetCh23() RegisterChenFieldCh23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh23Mask) != 0
}

// SetCh23 Enable or disable channel 23
func (r *RegisterChenType) SetCh23(value RegisterChenFieldCh23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh23Mask)
	}
}

type RegisterChenFieldCh24EnumType bool

const (
	// RegisterChenFieldCh24EnumDisabled Disable channel
	RegisterChenFieldCh24EnumDisabled RegisterChenFieldCh24EnumType = false

	// RegisterChenFieldCh24EnumEnabled Enable channel
	RegisterChenFieldCh24EnumEnabled RegisterChenFieldCh24EnumType = true

	RegisterChenFieldCh24Shift = 24
	RegisterChenFieldCh24Mask  = 0x1000000
)

// GetCh24 Enable or disable channel 24
func (r *RegisterChenType) GetCh24() RegisterChenFieldCh24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh24Mask) != 0
}

// SetCh24 Enable or disable channel 24
func (r *RegisterChenType) SetCh24(value RegisterChenFieldCh24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh24Mask)
	}
}

type RegisterChenFieldCh25EnumType bool

const (
	// RegisterChenFieldCh25EnumDisabled Disable channel
	RegisterChenFieldCh25EnumDisabled RegisterChenFieldCh25EnumType = false

	// RegisterChenFieldCh25EnumEnabled Enable channel
	RegisterChenFieldCh25EnumEnabled RegisterChenFieldCh25EnumType = true

	RegisterChenFieldCh25Shift = 25
	RegisterChenFieldCh25Mask  = 0x2000000
)

// GetCh25 Enable or disable channel 25
func (r *RegisterChenType) GetCh25() RegisterChenFieldCh25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh25Mask) != 0
}

// SetCh25 Enable or disable channel 25
func (r *RegisterChenType) SetCh25(value RegisterChenFieldCh25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh25Mask)
	}
}

type RegisterChenFieldCh26EnumType bool

const (
	// RegisterChenFieldCh26EnumDisabled Disable channel
	RegisterChenFieldCh26EnumDisabled RegisterChenFieldCh26EnumType = false

	// RegisterChenFieldCh26EnumEnabled Enable channel
	RegisterChenFieldCh26EnumEnabled RegisterChenFieldCh26EnumType = true

	RegisterChenFieldCh26Shift = 26
	RegisterChenFieldCh26Mask  = 0x4000000
)

// GetCh26 Enable or disable channel 26
func (r *RegisterChenType) GetCh26() RegisterChenFieldCh26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh26Mask) != 0
}

// SetCh26 Enable or disable channel 26
func (r *RegisterChenType) SetCh26(value RegisterChenFieldCh26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh26Mask)
	}
}

type RegisterChenFieldCh27EnumType bool

const (
	// RegisterChenFieldCh27EnumDisabled Disable channel
	RegisterChenFieldCh27EnumDisabled RegisterChenFieldCh27EnumType = false

	// RegisterChenFieldCh27EnumEnabled Enable channel
	RegisterChenFieldCh27EnumEnabled RegisterChenFieldCh27EnumType = true

	RegisterChenFieldCh27Shift = 27
	RegisterChenFieldCh27Mask  = 0x8000000
)

// GetCh27 Enable or disable channel 27
func (r *RegisterChenType) GetCh27() RegisterChenFieldCh27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh27Mask) != 0
}

// SetCh27 Enable or disable channel 27
func (r *RegisterChenType) SetCh27(value RegisterChenFieldCh27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh27Mask)
	}
}

type RegisterChenFieldCh28EnumType bool

const (
	// RegisterChenFieldCh28EnumDisabled Disable channel
	RegisterChenFieldCh28EnumDisabled RegisterChenFieldCh28EnumType = false

	// RegisterChenFieldCh28EnumEnabled Enable channel
	RegisterChenFieldCh28EnumEnabled RegisterChenFieldCh28EnumType = true

	RegisterChenFieldCh28Shift = 28
	RegisterChenFieldCh28Mask  = 0x10000000
)

// GetCh28 Enable or disable channel 28
func (r *RegisterChenType) GetCh28() RegisterChenFieldCh28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh28Mask) != 0
}

// SetCh28 Enable or disable channel 28
func (r *RegisterChenType) SetCh28(value RegisterChenFieldCh28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh28Mask)
	}
}

type RegisterChenFieldCh29EnumType bool

const (
	// RegisterChenFieldCh29EnumDisabled Disable channel
	RegisterChenFieldCh29EnumDisabled RegisterChenFieldCh29EnumType = false

	// RegisterChenFieldCh29EnumEnabled Enable channel
	RegisterChenFieldCh29EnumEnabled RegisterChenFieldCh29EnumType = true

	RegisterChenFieldCh29Shift = 29
	RegisterChenFieldCh29Mask  = 0x20000000
)

// GetCh29 Enable or disable channel 29
func (r *RegisterChenType) GetCh29() RegisterChenFieldCh29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh29Mask) != 0
}

// SetCh29 Enable or disable channel 29
func (r *RegisterChenType) SetCh29(value RegisterChenFieldCh29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh29Mask)
	}
}

type RegisterChenFieldCh30EnumType bool

const (
	// RegisterChenFieldCh30EnumDisabled Disable channel
	RegisterChenFieldCh30EnumDisabled RegisterChenFieldCh30EnumType = false

	// RegisterChenFieldCh30EnumEnabled Enable channel
	RegisterChenFieldCh30EnumEnabled RegisterChenFieldCh30EnumType = true

	RegisterChenFieldCh30Shift = 30
	RegisterChenFieldCh30Mask  = 0x40000000
)

// GetCh30 Enable or disable channel 30
func (r *RegisterChenType) GetCh30() RegisterChenFieldCh30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh30Mask) != 0
}

// SetCh30 Enable or disable channel 30
func (r *RegisterChenType) SetCh30(value RegisterChenFieldCh30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh30Mask)
	}
}

type RegisterChenFieldCh31EnumType bool

const (
	// RegisterChenFieldCh31EnumDisabled Disable channel
	RegisterChenFieldCh31EnumDisabled RegisterChenFieldCh31EnumType = false

	// RegisterChenFieldCh31EnumEnabled Enable channel
	RegisterChenFieldCh31EnumEnabled RegisterChenFieldCh31EnumType = true

	RegisterChenFieldCh31Shift = 31
	RegisterChenFieldCh31Mask  = 0x80000000
)

// GetCh31 Enable or disable channel 31
func (r *RegisterChenType) GetCh31() RegisterChenFieldCh31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenFieldCh31Mask) != 0
}

// SetCh31 Enable or disable channel 31
func (r *RegisterChenType) SetCh31(value RegisterChenFieldCh31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenFieldCh31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenFieldCh31Mask)
	}
}

// RegisterChensetType Channel enable set register
type RegisterChensetType uint32

func (r *RegisterChensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChensetFieldCh0EnumType bool

const (
	// RegisterChensetFieldCh0EnumDisabled Read: channel disabled
	RegisterChensetFieldCh0EnumDisabled RegisterChensetFieldCh0EnumType = false

	// RegisterChensetFieldCh0EnumEnabled Read: channel enabled
	RegisterChensetFieldCh0EnumEnabled RegisterChensetFieldCh0EnumType = true

	// RegisterChensetFieldCh0EnumSet Write: Enable channel
	RegisterChensetFieldCh0EnumSet RegisterChensetFieldCh0EnumType = true

	RegisterChensetFieldCh0Shift = 0
	RegisterChensetFieldCh0Mask  = 0x1
)

// GetCh0 Channel 0 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh0() RegisterChensetFieldCh0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh0Mask) != 0
}

// SetCh0 Channel 0 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh0(value RegisterChensetFieldCh0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh0Mask)
	}
}

type RegisterChensetFieldCh1EnumType bool

const (
	// RegisterChensetFieldCh1EnumDisabled Read: channel disabled
	RegisterChensetFieldCh1EnumDisabled RegisterChensetFieldCh1EnumType = false

	// RegisterChensetFieldCh1EnumEnabled Read: channel enabled
	RegisterChensetFieldCh1EnumEnabled RegisterChensetFieldCh1EnumType = true

	// RegisterChensetFieldCh1EnumSet Write: Enable channel
	RegisterChensetFieldCh1EnumSet RegisterChensetFieldCh1EnumType = true

	RegisterChensetFieldCh1Shift = 1
	RegisterChensetFieldCh1Mask  = 0x2
)

// GetCh1 Channel 1 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh1() RegisterChensetFieldCh1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh1Mask) != 0
}

// SetCh1 Channel 1 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh1(value RegisterChensetFieldCh1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh1Mask)
	}
}

type RegisterChensetFieldCh2EnumType bool

const (
	// RegisterChensetFieldCh2EnumDisabled Read: channel disabled
	RegisterChensetFieldCh2EnumDisabled RegisterChensetFieldCh2EnumType = false

	// RegisterChensetFieldCh2EnumEnabled Read: channel enabled
	RegisterChensetFieldCh2EnumEnabled RegisterChensetFieldCh2EnumType = true

	// RegisterChensetFieldCh2EnumSet Write: Enable channel
	RegisterChensetFieldCh2EnumSet RegisterChensetFieldCh2EnumType = true

	RegisterChensetFieldCh2Shift = 2
	RegisterChensetFieldCh2Mask  = 0x4
)

// GetCh2 Channel 2 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh2() RegisterChensetFieldCh2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh2Mask) != 0
}

// SetCh2 Channel 2 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh2(value RegisterChensetFieldCh2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh2Mask)
	}
}

type RegisterChensetFieldCh3EnumType bool

const (
	// RegisterChensetFieldCh3EnumDisabled Read: channel disabled
	RegisterChensetFieldCh3EnumDisabled RegisterChensetFieldCh3EnumType = false

	// RegisterChensetFieldCh3EnumEnabled Read: channel enabled
	RegisterChensetFieldCh3EnumEnabled RegisterChensetFieldCh3EnumType = true

	// RegisterChensetFieldCh3EnumSet Write: Enable channel
	RegisterChensetFieldCh3EnumSet RegisterChensetFieldCh3EnumType = true

	RegisterChensetFieldCh3Shift = 3
	RegisterChensetFieldCh3Mask  = 0x8
)

// GetCh3 Channel 3 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh3() RegisterChensetFieldCh3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh3Mask) != 0
}

// SetCh3 Channel 3 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh3(value RegisterChensetFieldCh3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh3Mask)
	}
}

type RegisterChensetFieldCh4EnumType bool

const (
	// RegisterChensetFieldCh4EnumDisabled Read: channel disabled
	RegisterChensetFieldCh4EnumDisabled RegisterChensetFieldCh4EnumType = false

	// RegisterChensetFieldCh4EnumEnabled Read: channel enabled
	RegisterChensetFieldCh4EnumEnabled RegisterChensetFieldCh4EnumType = true

	// RegisterChensetFieldCh4EnumSet Write: Enable channel
	RegisterChensetFieldCh4EnumSet RegisterChensetFieldCh4EnumType = true

	RegisterChensetFieldCh4Shift = 4
	RegisterChensetFieldCh4Mask  = 0x10
)

// GetCh4 Channel 4 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh4() RegisterChensetFieldCh4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh4Mask) != 0
}

// SetCh4 Channel 4 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh4(value RegisterChensetFieldCh4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh4Mask)
	}
}

type RegisterChensetFieldCh5EnumType bool

const (
	// RegisterChensetFieldCh5EnumDisabled Read: channel disabled
	RegisterChensetFieldCh5EnumDisabled RegisterChensetFieldCh5EnumType = false

	// RegisterChensetFieldCh5EnumEnabled Read: channel enabled
	RegisterChensetFieldCh5EnumEnabled RegisterChensetFieldCh5EnumType = true

	// RegisterChensetFieldCh5EnumSet Write: Enable channel
	RegisterChensetFieldCh5EnumSet RegisterChensetFieldCh5EnumType = true

	RegisterChensetFieldCh5Shift = 5
	RegisterChensetFieldCh5Mask  = 0x20
)

// GetCh5 Channel 5 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh5() RegisterChensetFieldCh5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh5Mask) != 0
}

// SetCh5 Channel 5 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh5(value RegisterChensetFieldCh5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh5Mask)
	}
}

type RegisterChensetFieldCh6EnumType bool

const (
	// RegisterChensetFieldCh6EnumDisabled Read: channel disabled
	RegisterChensetFieldCh6EnumDisabled RegisterChensetFieldCh6EnumType = false

	// RegisterChensetFieldCh6EnumEnabled Read: channel enabled
	RegisterChensetFieldCh6EnumEnabled RegisterChensetFieldCh6EnumType = true

	// RegisterChensetFieldCh6EnumSet Write: Enable channel
	RegisterChensetFieldCh6EnumSet RegisterChensetFieldCh6EnumType = true

	RegisterChensetFieldCh6Shift = 6
	RegisterChensetFieldCh6Mask  = 0x40
)

// GetCh6 Channel 6 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh6() RegisterChensetFieldCh6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh6Mask) != 0
}

// SetCh6 Channel 6 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh6(value RegisterChensetFieldCh6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh6Mask)
	}
}

type RegisterChensetFieldCh7EnumType bool

const (
	// RegisterChensetFieldCh7EnumDisabled Read: channel disabled
	RegisterChensetFieldCh7EnumDisabled RegisterChensetFieldCh7EnumType = false

	// RegisterChensetFieldCh7EnumEnabled Read: channel enabled
	RegisterChensetFieldCh7EnumEnabled RegisterChensetFieldCh7EnumType = true

	// RegisterChensetFieldCh7EnumSet Write: Enable channel
	RegisterChensetFieldCh7EnumSet RegisterChensetFieldCh7EnumType = true

	RegisterChensetFieldCh7Shift = 7
	RegisterChensetFieldCh7Mask  = 0x80
)

// GetCh7 Channel 7 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh7() RegisterChensetFieldCh7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh7Mask) != 0
}

// SetCh7 Channel 7 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh7(value RegisterChensetFieldCh7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh7Mask)
	}
}

type RegisterChensetFieldCh8EnumType bool

const (
	// RegisterChensetFieldCh8EnumDisabled Read: channel disabled
	RegisterChensetFieldCh8EnumDisabled RegisterChensetFieldCh8EnumType = false

	// RegisterChensetFieldCh8EnumEnabled Read: channel enabled
	RegisterChensetFieldCh8EnumEnabled RegisterChensetFieldCh8EnumType = true

	// RegisterChensetFieldCh8EnumSet Write: Enable channel
	RegisterChensetFieldCh8EnumSet RegisterChensetFieldCh8EnumType = true

	RegisterChensetFieldCh8Shift = 8
	RegisterChensetFieldCh8Mask  = 0x100
)

// GetCh8 Channel 8 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh8() RegisterChensetFieldCh8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh8Mask) != 0
}

// SetCh8 Channel 8 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh8(value RegisterChensetFieldCh8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh8Mask)
	}
}

type RegisterChensetFieldCh9EnumType bool

const (
	// RegisterChensetFieldCh9EnumDisabled Read: channel disabled
	RegisterChensetFieldCh9EnumDisabled RegisterChensetFieldCh9EnumType = false

	// RegisterChensetFieldCh9EnumEnabled Read: channel enabled
	RegisterChensetFieldCh9EnumEnabled RegisterChensetFieldCh9EnumType = true

	// RegisterChensetFieldCh9EnumSet Write: Enable channel
	RegisterChensetFieldCh9EnumSet RegisterChensetFieldCh9EnumType = true

	RegisterChensetFieldCh9Shift = 9
	RegisterChensetFieldCh9Mask  = 0x200
)

// GetCh9 Channel 9 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh9() RegisterChensetFieldCh9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh9Mask) != 0
}

// SetCh9 Channel 9 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh9(value RegisterChensetFieldCh9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh9Mask)
	}
}

type RegisterChensetFieldCh10EnumType bool

const (
	// RegisterChensetFieldCh10EnumDisabled Read: channel disabled
	RegisterChensetFieldCh10EnumDisabled RegisterChensetFieldCh10EnumType = false

	// RegisterChensetFieldCh10EnumEnabled Read: channel enabled
	RegisterChensetFieldCh10EnumEnabled RegisterChensetFieldCh10EnumType = true

	// RegisterChensetFieldCh10EnumSet Write: Enable channel
	RegisterChensetFieldCh10EnumSet RegisterChensetFieldCh10EnumType = true

	RegisterChensetFieldCh10Shift = 10
	RegisterChensetFieldCh10Mask  = 0x400
)

// GetCh10 Channel 10 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh10() RegisterChensetFieldCh10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh10Mask) != 0
}

// SetCh10 Channel 10 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh10(value RegisterChensetFieldCh10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh10Mask)
	}
}

type RegisterChensetFieldCh11EnumType bool

const (
	// RegisterChensetFieldCh11EnumDisabled Read: channel disabled
	RegisterChensetFieldCh11EnumDisabled RegisterChensetFieldCh11EnumType = false

	// RegisterChensetFieldCh11EnumEnabled Read: channel enabled
	RegisterChensetFieldCh11EnumEnabled RegisterChensetFieldCh11EnumType = true

	// RegisterChensetFieldCh11EnumSet Write: Enable channel
	RegisterChensetFieldCh11EnumSet RegisterChensetFieldCh11EnumType = true

	RegisterChensetFieldCh11Shift = 11
	RegisterChensetFieldCh11Mask  = 0x800
)

// GetCh11 Channel 11 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh11() RegisterChensetFieldCh11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh11Mask) != 0
}

// SetCh11 Channel 11 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh11(value RegisterChensetFieldCh11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh11Mask)
	}
}

type RegisterChensetFieldCh12EnumType bool

const (
	// RegisterChensetFieldCh12EnumDisabled Read: channel disabled
	RegisterChensetFieldCh12EnumDisabled RegisterChensetFieldCh12EnumType = false

	// RegisterChensetFieldCh12EnumEnabled Read: channel enabled
	RegisterChensetFieldCh12EnumEnabled RegisterChensetFieldCh12EnumType = true

	// RegisterChensetFieldCh12EnumSet Write: Enable channel
	RegisterChensetFieldCh12EnumSet RegisterChensetFieldCh12EnumType = true

	RegisterChensetFieldCh12Shift = 12
	RegisterChensetFieldCh12Mask  = 0x1000
)

// GetCh12 Channel 12 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh12() RegisterChensetFieldCh12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh12Mask) != 0
}

// SetCh12 Channel 12 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh12(value RegisterChensetFieldCh12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh12Mask)
	}
}

type RegisterChensetFieldCh13EnumType bool

const (
	// RegisterChensetFieldCh13EnumDisabled Read: channel disabled
	RegisterChensetFieldCh13EnumDisabled RegisterChensetFieldCh13EnumType = false

	// RegisterChensetFieldCh13EnumEnabled Read: channel enabled
	RegisterChensetFieldCh13EnumEnabled RegisterChensetFieldCh13EnumType = true

	// RegisterChensetFieldCh13EnumSet Write: Enable channel
	RegisterChensetFieldCh13EnumSet RegisterChensetFieldCh13EnumType = true

	RegisterChensetFieldCh13Shift = 13
	RegisterChensetFieldCh13Mask  = 0x2000
)

// GetCh13 Channel 13 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh13() RegisterChensetFieldCh13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh13Mask) != 0
}

// SetCh13 Channel 13 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh13(value RegisterChensetFieldCh13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh13Mask)
	}
}

type RegisterChensetFieldCh14EnumType bool

const (
	// RegisterChensetFieldCh14EnumDisabled Read: channel disabled
	RegisterChensetFieldCh14EnumDisabled RegisterChensetFieldCh14EnumType = false

	// RegisterChensetFieldCh14EnumEnabled Read: channel enabled
	RegisterChensetFieldCh14EnumEnabled RegisterChensetFieldCh14EnumType = true

	// RegisterChensetFieldCh14EnumSet Write: Enable channel
	RegisterChensetFieldCh14EnumSet RegisterChensetFieldCh14EnumType = true

	RegisterChensetFieldCh14Shift = 14
	RegisterChensetFieldCh14Mask  = 0x4000
)

// GetCh14 Channel 14 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh14() RegisterChensetFieldCh14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh14Mask) != 0
}

// SetCh14 Channel 14 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh14(value RegisterChensetFieldCh14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh14Mask)
	}
}

type RegisterChensetFieldCh15EnumType bool

const (
	// RegisterChensetFieldCh15EnumDisabled Read: channel disabled
	RegisterChensetFieldCh15EnumDisabled RegisterChensetFieldCh15EnumType = false

	// RegisterChensetFieldCh15EnumEnabled Read: channel enabled
	RegisterChensetFieldCh15EnumEnabled RegisterChensetFieldCh15EnumType = true

	// RegisterChensetFieldCh15EnumSet Write: Enable channel
	RegisterChensetFieldCh15EnumSet RegisterChensetFieldCh15EnumType = true

	RegisterChensetFieldCh15Shift = 15
	RegisterChensetFieldCh15Mask  = 0x8000
)

// GetCh15 Channel 15 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh15() RegisterChensetFieldCh15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh15Mask) != 0
}

// SetCh15 Channel 15 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh15(value RegisterChensetFieldCh15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh15Mask)
	}
}

type RegisterChensetFieldCh16EnumType bool

const (
	// RegisterChensetFieldCh16EnumDisabled Read: channel disabled
	RegisterChensetFieldCh16EnumDisabled RegisterChensetFieldCh16EnumType = false

	// RegisterChensetFieldCh16EnumEnabled Read: channel enabled
	RegisterChensetFieldCh16EnumEnabled RegisterChensetFieldCh16EnumType = true

	// RegisterChensetFieldCh16EnumSet Write: Enable channel
	RegisterChensetFieldCh16EnumSet RegisterChensetFieldCh16EnumType = true

	RegisterChensetFieldCh16Shift = 16
	RegisterChensetFieldCh16Mask  = 0x10000
)

// GetCh16 Channel 16 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh16() RegisterChensetFieldCh16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh16Mask) != 0
}

// SetCh16 Channel 16 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh16(value RegisterChensetFieldCh16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh16Mask)
	}
}

type RegisterChensetFieldCh17EnumType bool

const (
	// RegisterChensetFieldCh17EnumDisabled Read: channel disabled
	RegisterChensetFieldCh17EnumDisabled RegisterChensetFieldCh17EnumType = false

	// RegisterChensetFieldCh17EnumEnabled Read: channel enabled
	RegisterChensetFieldCh17EnumEnabled RegisterChensetFieldCh17EnumType = true

	// RegisterChensetFieldCh17EnumSet Write: Enable channel
	RegisterChensetFieldCh17EnumSet RegisterChensetFieldCh17EnumType = true

	RegisterChensetFieldCh17Shift = 17
	RegisterChensetFieldCh17Mask  = 0x20000
)

// GetCh17 Channel 17 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh17() RegisterChensetFieldCh17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh17Mask) != 0
}

// SetCh17 Channel 17 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh17(value RegisterChensetFieldCh17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh17Mask)
	}
}

type RegisterChensetFieldCh18EnumType bool

const (
	// RegisterChensetFieldCh18EnumDisabled Read: channel disabled
	RegisterChensetFieldCh18EnumDisabled RegisterChensetFieldCh18EnumType = false

	// RegisterChensetFieldCh18EnumEnabled Read: channel enabled
	RegisterChensetFieldCh18EnumEnabled RegisterChensetFieldCh18EnumType = true

	// RegisterChensetFieldCh18EnumSet Write: Enable channel
	RegisterChensetFieldCh18EnumSet RegisterChensetFieldCh18EnumType = true

	RegisterChensetFieldCh18Shift = 18
	RegisterChensetFieldCh18Mask  = 0x40000
)

// GetCh18 Channel 18 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh18() RegisterChensetFieldCh18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh18Mask) != 0
}

// SetCh18 Channel 18 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh18(value RegisterChensetFieldCh18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh18Mask)
	}
}

type RegisterChensetFieldCh19EnumType bool

const (
	// RegisterChensetFieldCh19EnumDisabled Read: channel disabled
	RegisterChensetFieldCh19EnumDisabled RegisterChensetFieldCh19EnumType = false

	// RegisterChensetFieldCh19EnumEnabled Read: channel enabled
	RegisterChensetFieldCh19EnumEnabled RegisterChensetFieldCh19EnumType = true

	// RegisterChensetFieldCh19EnumSet Write: Enable channel
	RegisterChensetFieldCh19EnumSet RegisterChensetFieldCh19EnumType = true

	RegisterChensetFieldCh19Shift = 19
	RegisterChensetFieldCh19Mask  = 0x80000
)

// GetCh19 Channel 19 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh19() RegisterChensetFieldCh19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh19Mask) != 0
}

// SetCh19 Channel 19 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh19(value RegisterChensetFieldCh19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh19Mask)
	}
}

type RegisterChensetFieldCh20EnumType bool

const (
	// RegisterChensetFieldCh20EnumDisabled Read: channel disabled
	RegisterChensetFieldCh20EnumDisabled RegisterChensetFieldCh20EnumType = false

	// RegisterChensetFieldCh20EnumEnabled Read: channel enabled
	RegisterChensetFieldCh20EnumEnabled RegisterChensetFieldCh20EnumType = true

	// RegisterChensetFieldCh20EnumSet Write: Enable channel
	RegisterChensetFieldCh20EnumSet RegisterChensetFieldCh20EnumType = true

	RegisterChensetFieldCh20Shift = 20
	RegisterChensetFieldCh20Mask  = 0x100000
)

// GetCh20 Channel 20 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh20() RegisterChensetFieldCh20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh20Mask) != 0
}

// SetCh20 Channel 20 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh20(value RegisterChensetFieldCh20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh20Mask)
	}
}

type RegisterChensetFieldCh21EnumType bool

const (
	// RegisterChensetFieldCh21EnumDisabled Read: channel disabled
	RegisterChensetFieldCh21EnumDisabled RegisterChensetFieldCh21EnumType = false

	// RegisterChensetFieldCh21EnumEnabled Read: channel enabled
	RegisterChensetFieldCh21EnumEnabled RegisterChensetFieldCh21EnumType = true

	// RegisterChensetFieldCh21EnumSet Write: Enable channel
	RegisterChensetFieldCh21EnumSet RegisterChensetFieldCh21EnumType = true

	RegisterChensetFieldCh21Shift = 21
	RegisterChensetFieldCh21Mask  = 0x200000
)

// GetCh21 Channel 21 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh21() RegisterChensetFieldCh21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh21Mask) != 0
}

// SetCh21 Channel 21 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh21(value RegisterChensetFieldCh21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh21Mask)
	}
}

type RegisterChensetFieldCh22EnumType bool

const (
	// RegisterChensetFieldCh22EnumDisabled Read: channel disabled
	RegisterChensetFieldCh22EnumDisabled RegisterChensetFieldCh22EnumType = false

	// RegisterChensetFieldCh22EnumEnabled Read: channel enabled
	RegisterChensetFieldCh22EnumEnabled RegisterChensetFieldCh22EnumType = true

	// RegisterChensetFieldCh22EnumSet Write: Enable channel
	RegisterChensetFieldCh22EnumSet RegisterChensetFieldCh22EnumType = true

	RegisterChensetFieldCh22Shift = 22
	RegisterChensetFieldCh22Mask  = 0x400000
)

// GetCh22 Channel 22 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh22() RegisterChensetFieldCh22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh22Mask) != 0
}

// SetCh22 Channel 22 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh22(value RegisterChensetFieldCh22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh22Mask)
	}
}

type RegisterChensetFieldCh23EnumType bool

const (
	// RegisterChensetFieldCh23EnumDisabled Read: channel disabled
	RegisterChensetFieldCh23EnumDisabled RegisterChensetFieldCh23EnumType = false

	// RegisterChensetFieldCh23EnumEnabled Read: channel enabled
	RegisterChensetFieldCh23EnumEnabled RegisterChensetFieldCh23EnumType = true

	// RegisterChensetFieldCh23EnumSet Write: Enable channel
	RegisterChensetFieldCh23EnumSet RegisterChensetFieldCh23EnumType = true

	RegisterChensetFieldCh23Shift = 23
	RegisterChensetFieldCh23Mask  = 0x800000
)

// GetCh23 Channel 23 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh23() RegisterChensetFieldCh23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh23Mask) != 0
}

// SetCh23 Channel 23 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh23(value RegisterChensetFieldCh23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh23Mask)
	}
}

type RegisterChensetFieldCh24EnumType bool

const (
	// RegisterChensetFieldCh24EnumDisabled Read: channel disabled
	RegisterChensetFieldCh24EnumDisabled RegisterChensetFieldCh24EnumType = false

	// RegisterChensetFieldCh24EnumEnabled Read: channel enabled
	RegisterChensetFieldCh24EnumEnabled RegisterChensetFieldCh24EnumType = true

	// RegisterChensetFieldCh24EnumSet Write: Enable channel
	RegisterChensetFieldCh24EnumSet RegisterChensetFieldCh24EnumType = true

	RegisterChensetFieldCh24Shift = 24
	RegisterChensetFieldCh24Mask  = 0x1000000
)

// GetCh24 Channel 24 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh24() RegisterChensetFieldCh24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh24Mask) != 0
}

// SetCh24 Channel 24 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh24(value RegisterChensetFieldCh24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh24Mask)
	}
}

type RegisterChensetFieldCh25EnumType bool

const (
	// RegisterChensetFieldCh25EnumDisabled Read: channel disabled
	RegisterChensetFieldCh25EnumDisabled RegisterChensetFieldCh25EnumType = false

	// RegisterChensetFieldCh25EnumEnabled Read: channel enabled
	RegisterChensetFieldCh25EnumEnabled RegisterChensetFieldCh25EnumType = true

	// RegisterChensetFieldCh25EnumSet Write: Enable channel
	RegisterChensetFieldCh25EnumSet RegisterChensetFieldCh25EnumType = true

	RegisterChensetFieldCh25Shift = 25
	RegisterChensetFieldCh25Mask  = 0x2000000
)

// GetCh25 Channel 25 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh25() RegisterChensetFieldCh25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh25Mask) != 0
}

// SetCh25 Channel 25 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh25(value RegisterChensetFieldCh25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh25Mask)
	}
}

type RegisterChensetFieldCh26EnumType bool

const (
	// RegisterChensetFieldCh26EnumDisabled Read: channel disabled
	RegisterChensetFieldCh26EnumDisabled RegisterChensetFieldCh26EnumType = false

	// RegisterChensetFieldCh26EnumEnabled Read: channel enabled
	RegisterChensetFieldCh26EnumEnabled RegisterChensetFieldCh26EnumType = true

	// RegisterChensetFieldCh26EnumSet Write: Enable channel
	RegisterChensetFieldCh26EnumSet RegisterChensetFieldCh26EnumType = true

	RegisterChensetFieldCh26Shift = 26
	RegisterChensetFieldCh26Mask  = 0x4000000
)

// GetCh26 Channel 26 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh26() RegisterChensetFieldCh26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh26Mask) != 0
}

// SetCh26 Channel 26 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh26(value RegisterChensetFieldCh26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh26Mask)
	}
}

type RegisterChensetFieldCh27EnumType bool

const (
	// RegisterChensetFieldCh27EnumDisabled Read: channel disabled
	RegisterChensetFieldCh27EnumDisabled RegisterChensetFieldCh27EnumType = false

	// RegisterChensetFieldCh27EnumEnabled Read: channel enabled
	RegisterChensetFieldCh27EnumEnabled RegisterChensetFieldCh27EnumType = true

	// RegisterChensetFieldCh27EnumSet Write: Enable channel
	RegisterChensetFieldCh27EnumSet RegisterChensetFieldCh27EnumType = true

	RegisterChensetFieldCh27Shift = 27
	RegisterChensetFieldCh27Mask  = 0x8000000
)

// GetCh27 Channel 27 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh27() RegisterChensetFieldCh27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh27Mask) != 0
}

// SetCh27 Channel 27 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh27(value RegisterChensetFieldCh27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh27Mask)
	}
}

type RegisterChensetFieldCh28EnumType bool

const (
	// RegisterChensetFieldCh28EnumDisabled Read: channel disabled
	RegisterChensetFieldCh28EnumDisabled RegisterChensetFieldCh28EnumType = false

	// RegisterChensetFieldCh28EnumEnabled Read: channel enabled
	RegisterChensetFieldCh28EnumEnabled RegisterChensetFieldCh28EnumType = true

	// RegisterChensetFieldCh28EnumSet Write: Enable channel
	RegisterChensetFieldCh28EnumSet RegisterChensetFieldCh28EnumType = true

	RegisterChensetFieldCh28Shift = 28
	RegisterChensetFieldCh28Mask  = 0x10000000
)

// GetCh28 Channel 28 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh28() RegisterChensetFieldCh28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh28Mask) != 0
}

// SetCh28 Channel 28 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh28(value RegisterChensetFieldCh28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh28Mask)
	}
}

type RegisterChensetFieldCh29EnumType bool

const (
	// RegisterChensetFieldCh29EnumDisabled Read: channel disabled
	RegisterChensetFieldCh29EnumDisabled RegisterChensetFieldCh29EnumType = false

	// RegisterChensetFieldCh29EnumEnabled Read: channel enabled
	RegisterChensetFieldCh29EnumEnabled RegisterChensetFieldCh29EnumType = true

	// RegisterChensetFieldCh29EnumSet Write: Enable channel
	RegisterChensetFieldCh29EnumSet RegisterChensetFieldCh29EnumType = true

	RegisterChensetFieldCh29Shift = 29
	RegisterChensetFieldCh29Mask  = 0x20000000
)

// GetCh29 Channel 29 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh29() RegisterChensetFieldCh29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh29Mask) != 0
}

// SetCh29 Channel 29 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh29(value RegisterChensetFieldCh29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh29Mask)
	}
}

type RegisterChensetFieldCh30EnumType bool

const (
	// RegisterChensetFieldCh30EnumDisabled Read: channel disabled
	RegisterChensetFieldCh30EnumDisabled RegisterChensetFieldCh30EnumType = false

	// RegisterChensetFieldCh30EnumEnabled Read: channel enabled
	RegisterChensetFieldCh30EnumEnabled RegisterChensetFieldCh30EnumType = true

	// RegisterChensetFieldCh30EnumSet Write: Enable channel
	RegisterChensetFieldCh30EnumSet RegisterChensetFieldCh30EnumType = true

	RegisterChensetFieldCh30Shift = 30
	RegisterChensetFieldCh30Mask  = 0x40000000
)

// GetCh30 Channel 30 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh30() RegisterChensetFieldCh30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh30Mask) != 0
}

// SetCh30 Channel 30 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh30(value RegisterChensetFieldCh30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh30Mask)
	}
}

type RegisterChensetFieldCh31EnumType bool

const (
	// RegisterChensetFieldCh31EnumDisabled Read: channel disabled
	RegisterChensetFieldCh31EnumDisabled RegisterChensetFieldCh31EnumType = false

	// RegisterChensetFieldCh31EnumEnabled Read: channel enabled
	RegisterChensetFieldCh31EnumEnabled RegisterChensetFieldCh31EnumType = true

	// RegisterChensetFieldCh31EnumSet Write: Enable channel
	RegisterChensetFieldCh31EnumSet RegisterChensetFieldCh31EnumType = true

	RegisterChensetFieldCh31Shift = 31
	RegisterChensetFieldCh31Mask  = 0x80000000
)

// GetCh31 Channel 31 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) GetCh31() RegisterChensetFieldCh31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChensetFieldCh31Mask) != 0
}

// SetCh31 Channel 31 enable set register. Writing '0' has no effect.
func (r *RegisterChensetType) SetCh31(value RegisterChensetFieldCh31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChensetFieldCh31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChensetFieldCh31Mask)
	}
}

// RegisterChenclrType Channel enable clear register
type RegisterChenclrType uint32

func (r *RegisterChenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChenclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChenclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChenclrFieldCh0EnumType bool

const (
	// RegisterChenclrFieldCh0EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh0EnumDisabled RegisterChenclrFieldCh0EnumType = false

	// RegisterChenclrFieldCh0EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh0EnumEnabled RegisterChenclrFieldCh0EnumType = true

	// RegisterChenclrFieldCh0EnumClear Write: disable channel
	RegisterChenclrFieldCh0EnumClear RegisterChenclrFieldCh0EnumType = true

	RegisterChenclrFieldCh0Shift = 0
	RegisterChenclrFieldCh0Mask  = 0x1
)

// GetCh0 Channel 0 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh0() RegisterChenclrFieldCh0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh0Mask) != 0
}

// SetCh0 Channel 0 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh0(value RegisterChenclrFieldCh0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh0Mask)
	}
}

type RegisterChenclrFieldCh1EnumType bool

const (
	// RegisterChenclrFieldCh1EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh1EnumDisabled RegisterChenclrFieldCh1EnumType = false

	// RegisterChenclrFieldCh1EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh1EnumEnabled RegisterChenclrFieldCh1EnumType = true

	// RegisterChenclrFieldCh1EnumClear Write: disable channel
	RegisterChenclrFieldCh1EnumClear RegisterChenclrFieldCh1EnumType = true

	RegisterChenclrFieldCh1Shift = 1
	RegisterChenclrFieldCh1Mask  = 0x2
)

// GetCh1 Channel 1 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh1() RegisterChenclrFieldCh1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh1Mask) != 0
}

// SetCh1 Channel 1 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh1(value RegisterChenclrFieldCh1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh1Mask)
	}
}

type RegisterChenclrFieldCh2EnumType bool

const (
	// RegisterChenclrFieldCh2EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh2EnumDisabled RegisterChenclrFieldCh2EnumType = false

	// RegisterChenclrFieldCh2EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh2EnumEnabled RegisterChenclrFieldCh2EnumType = true

	// RegisterChenclrFieldCh2EnumClear Write: disable channel
	RegisterChenclrFieldCh2EnumClear RegisterChenclrFieldCh2EnumType = true

	RegisterChenclrFieldCh2Shift = 2
	RegisterChenclrFieldCh2Mask  = 0x4
)

// GetCh2 Channel 2 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh2() RegisterChenclrFieldCh2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh2Mask) != 0
}

// SetCh2 Channel 2 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh2(value RegisterChenclrFieldCh2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh2Mask)
	}
}

type RegisterChenclrFieldCh3EnumType bool

const (
	// RegisterChenclrFieldCh3EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh3EnumDisabled RegisterChenclrFieldCh3EnumType = false

	// RegisterChenclrFieldCh3EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh3EnumEnabled RegisterChenclrFieldCh3EnumType = true

	// RegisterChenclrFieldCh3EnumClear Write: disable channel
	RegisterChenclrFieldCh3EnumClear RegisterChenclrFieldCh3EnumType = true

	RegisterChenclrFieldCh3Shift = 3
	RegisterChenclrFieldCh3Mask  = 0x8
)

// GetCh3 Channel 3 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh3() RegisterChenclrFieldCh3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh3Mask) != 0
}

// SetCh3 Channel 3 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh3(value RegisterChenclrFieldCh3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh3Mask)
	}
}

type RegisterChenclrFieldCh4EnumType bool

const (
	// RegisterChenclrFieldCh4EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh4EnumDisabled RegisterChenclrFieldCh4EnumType = false

	// RegisterChenclrFieldCh4EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh4EnumEnabled RegisterChenclrFieldCh4EnumType = true

	// RegisterChenclrFieldCh4EnumClear Write: disable channel
	RegisterChenclrFieldCh4EnumClear RegisterChenclrFieldCh4EnumType = true

	RegisterChenclrFieldCh4Shift = 4
	RegisterChenclrFieldCh4Mask  = 0x10
)

// GetCh4 Channel 4 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh4() RegisterChenclrFieldCh4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh4Mask) != 0
}

// SetCh4 Channel 4 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh4(value RegisterChenclrFieldCh4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh4Mask)
	}
}

type RegisterChenclrFieldCh5EnumType bool

const (
	// RegisterChenclrFieldCh5EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh5EnumDisabled RegisterChenclrFieldCh5EnumType = false

	// RegisterChenclrFieldCh5EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh5EnumEnabled RegisterChenclrFieldCh5EnumType = true

	// RegisterChenclrFieldCh5EnumClear Write: disable channel
	RegisterChenclrFieldCh5EnumClear RegisterChenclrFieldCh5EnumType = true

	RegisterChenclrFieldCh5Shift = 5
	RegisterChenclrFieldCh5Mask  = 0x20
)

// GetCh5 Channel 5 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh5() RegisterChenclrFieldCh5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh5Mask) != 0
}

// SetCh5 Channel 5 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh5(value RegisterChenclrFieldCh5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh5Mask)
	}
}

type RegisterChenclrFieldCh6EnumType bool

const (
	// RegisterChenclrFieldCh6EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh6EnumDisabled RegisterChenclrFieldCh6EnumType = false

	// RegisterChenclrFieldCh6EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh6EnumEnabled RegisterChenclrFieldCh6EnumType = true

	// RegisterChenclrFieldCh6EnumClear Write: disable channel
	RegisterChenclrFieldCh6EnumClear RegisterChenclrFieldCh6EnumType = true

	RegisterChenclrFieldCh6Shift = 6
	RegisterChenclrFieldCh6Mask  = 0x40
)

// GetCh6 Channel 6 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh6() RegisterChenclrFieldCh6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh6Mask) != 0
}

// SetCh6 Channel 6 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh6(value RegisterChenclrFieldCh6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh6Mask)
	}
}

type RegisterChenclrFieldCh7EnumType bool

const (
	// RegisterChenclrFieldCh7EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh7EnumDisabled RegisterChenclrFieldCh7EnumType = false

	// RegisterChenclrFieldCh7EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh7EnumEnabled RegisterChenclrFieldCh7EnumType = true

	// RegisterChenclrFieldCh7EnumClear Write: disable channel
	RegisterChenclrFieldCh7EnumClear RegisterChenclrFieldCh7EnumType = true

	RegisterChenclrFieldCh7Shift = 7
	RegisterChenclrFieldCh7Mask  = 0x80
)

// GetCh7 Channel 7 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh7() RegisterChenclrFieldCh7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh7Mask) != 0
}

// SetCh7 Channel 7 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh7(value RegisterChenclrFieldCh7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh7Mask)
	}
}

type RegisterChenclrFieldCh8EnumType bool

const (
	// RegisterChenclrFieldCh8EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh8EnumDisabled RegisterChenclrFieldCh8EnumType = false

	// RegisterChenclrFieldCh8EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh8EnumEnabled RegisterChenclrFieldCh8EnumType = true

	// RegisterChenclrFieldCh8EnumClear Write: disable channel
	RegisterChenclrFieldCh8EnumClear RegisterChenclrFieldCh8EnumType = true

	RegisterChenclrFieldCh8Shift = 8
	RegisterChenclrFieldCh8Mask  = 0x100
)

// GetCh8 Channel 8 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh8() RegisterChenclrFieldCh8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh8Mask) != 0
}

// SetCh8 Channel 8 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh8(value RegisterChenclrFieldCh8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh8Mask)
	}
}

type RegisterChenclrFieldCh9EnumType bool

const (
	// RegisterChenclrFieldCh9EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh9EnumDisabled RegisterChenclrFieldCh9EnumType = false

	// RegisterChenclrFieldCh9EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh9EnumEnabled RegisterChenclrFieldCh9EnumType = true

	// RegisterChenclrFieldCh9EnumClear Write: disable channel
	RegisterChenclrFieldCh9EnumClear RegisterChenclrFieldCh9EnumType = true

	RegisterChenclrFieldCh9Shift = 9
	RegisterChenclrFieldCh9Mask  = 0x200
)

// GetCh9 Channel 9 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh9() RegisterChenclrFieldCh9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh9Mask) != 0
}

// SetCh9 Channel 9 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh9(value RegisterChenclrFieldCh9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh9Mask)
	}
}

type RegisterChenclrFieldCh10EnumType bool

const (
	// RegisterChenclrFieldCh10EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh10EnumDisabled RegisterChenclrFieldCh10EnumType = false

	// RegisterChenclrFieldCh10EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh10EnumEnabled RegisterChenclrFieldCh10EnumType = true

	// RegisterChenclrFieldCh10EnumClear Write: disable channel
	RegisterChenclrFieldCh10EnumClear RegisterChenclrFieldCh10EnumType = true

	RegisterChenclrFieldCh10Shift = 10
	RegisterChenclrFieldCh10Mask  = 0x400
)

// GetCh10 Channel 10 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh10() RegisterChenclrFieldCh10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh10Mask) != 0
}

// SetCh10 Channel 10 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh10(value RegisterChenclrFieldCh10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh10Mask)
	}
}

type RegisterChenclrFieldCh11EnumType bool

const (
	// RegisterChenclrFieldCh11EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh11EnumDisabled RegisterChenclrFieldCh11EnumType = false

	// RegisterChenclrFieldCh11EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh11EnumEnabled RegisterChenclrFieldCh11EnumType = true

	// RegisterChenclrFieldCh11EnumClear Write: disable channel
	RegisterChenclrFieldCh11EnumClear RegisterChenclrFieldCh11EnumType = true

	RegisterChenclrFieldCh11Shift = 11
	RegisterChenclrFieldCh11Mask  = 0x800
)

// GetCh11 Channel 11 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh11() RegisterChenclrFieldCh11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh11Mask) != 0
}

// SetCh11 Channel 11 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh11(value RegisterChenclrFieldCh11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh11Mask)
	}
}

type RegisterChenclrFieldCh12EnumType bool

const (
	// RegisterChenclrFieldCh12EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh12EnumDisabled RegisterChenclrFieldCh12EnumType = false

	// RegisterChenclrFieldCh12EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh12EnumEnabled RegisterChenclrFieldCh12EnumType = true

	// RegisterChenclrFieldCh12EnumClear Write: disable channel
	RegisterChenclrFieldCh12EnumClear RegisterChenclrFieldCh12EnumType = true

	RegisterChenclrFieldCh12Shift = 12
	RegisterChenclrFieldCh12Mask  = 0x1000
)

// GetCh12 Channel 12 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh12() RegisterChenclrFieldCh12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh12Mask) != 0
}

// SetCh12 Channel 12 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh12(value RegisterChenclrFieldCh12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh12Mask)
	}
}

type RegisterChenclrFieldCh13EnumType bool

const (
	// RegisterChenclrFieldCh13EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh13EnumDisabled RegisterChenclrFieldCh13EnumType = false

	// RegisterChenclrFieldCh13EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh13EnumEnabled RegisterChenclrFieldCh13EnumType = true

	// RegisterChenclrFieldCh13EnumClear Write: disable channel
	RegisterChenclrFieldCh13EnumClear RegisterChenclrFieldCh13EnumType = true

	RegisterChenclrFieldCh13Shift = 13
	RegisterChenclrFieldCh13Mask  = 0x2000
)

// GetCh13 Channel 13 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh13() RegisterChenclrFieldCh13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh13Mask) != 0
}

// SetCh13 Channel 13 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh13(value RegisterChenclrFieldCh13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh13Mask)
	}
}

type RegisterChenclrFieldCh14EnumType bool

const (
	// RegisterChenclrFieldCh14EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh14EnumDisabled RegisterChenclrFieldCh14EnumType = false

	// RegisterChenclrFieldCh14EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh14EnumEnabled RegisterChenclrFieldCh14EnumType = true

	// RegisterChenclrFieldCh14EnumClear Write: disable channel
	RegisterChenclrFieldCh14EnumClear RegisterChenclrFieldCh14EnumType = true

	RegisterChenclrFieldCh14Shift = 14
	RegisterChenclrFieldCh14Mask  = 0x4000
)

// GetCh14 Channel 14 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh14() RegisterChenclrFieldCh14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh14Mask) != 0
}

// SetCh14 Channel 14 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh14(value RegisterChenclrFieldCh14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh14Mask)
	}
}

type RegisterChenclrFieldCh15EnumType bool

const (
	// RegisterChenclrFieldCh15EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh15EnumDisabled RegisterChenclrFieldCh15EnumType = false

	// RegisterChenclrFieldCh15EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh15EnumEnabled RegisterChenclrFieldCh15EnumType = true

	// RegisterChenclrFieldCh15EnumClear Write: disable channel
	RegisterChenclrFieldCh15EnumClear RegisterChenclrFieldCh15EnumType = true

	RegisterChenclrFieldCh15Shift = 15
	RegisterChenclrFieldCh15Mask  = 0x8000
)

// GetCh15 Channel 15 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh15() RegisterChenclrFieldCh15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh15Mask) != 0
}

// SetCh15 Channel 15 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh15(value RegisterChenclrFieldCh15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh15Mask)
	}
}

type RegisterChenclrFieldCh16EnumType bool

const (
	// RegisterChenclrFieldCh16EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh16EnumDisabled RegisterChenclrFieldCh16EnumType = false

	// RegisterChenclrFieldCh16EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh16EnumEnabled RegisterChenclrFieldCh16EnumType = true

	// RegisterChenclrFieldCh16EnumClear Write: disable channel
	RegisterChenclrFieldCh16EnumClear RegisterChenclrFieldCh16EnumType = true

	RegisterChenclrFieldCh16Shift = 16
	RegisterChenclrFieldCh16Mask  = 0x10000
)

// GetCh16 Channel 16 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh16() RegisterChenclrFieldCh16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh16Mask) != 0
}

// SetCh16 Channel 16 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh16(value RegisterChenclrFieldCh16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh16Mask)
	}
}

type RegisterChenclrFieldCh17EnumType bool

const (
	// RegisterChenclrFieldCh17EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh17EnumDisabled RegisterChenclrFieldCh17EnumType = false

	// RegisterChenclrFieldCh17EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh17EnumEnabled RegisterChenclrFieldCh17EnumType = true

	// RegisterChenclrFieldCh17EnumClear Write: disable channel
	RegisterChenclrFieldCh17EnumClear RegisterChenclrFieldCh17EnumType = true

	RegisterChenclrFieldCh17Shift = 17
	RegisterChenclrFieldCh17Mask  = 0x20000
)

// GetCh17 Channel 17 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh17() RegisterChenclrFieldCh17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh17Mask) != 0
}

// SetCh17 Channel 17 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh17(value RegisterChenclrFieldCh17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh17Mask)
	}
}

type RegisterChenclrFieldCh18EnumType bool

const (
	// RegisterChenclrFieldCh18EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh18EnumDisabled RegisterChenclrFieldCh18EnumType = false

	// RegisterChenclrFieldCh18EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh18EnumEnabled RegisterChenclrFieldCh18EnumType = true

	// RegisterChenclrFieldCh18EnumClear Write: disable channel
	RegisterChenclrFieldCh18EnumClear RegisterChenclrFieldCh18EnumType = true

	RegisterChenclrFieldCh18Shift = 18
	RegisterChenclrFieldCh18Mask  = 0x40000
)

// GetCh18 Channel 18 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh18() RegisterChenclrFieldCh18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh18Mask) != 0
}

// SetCh18 Channel 18 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh18(value RegisterChenclrFieldCh18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh18Mask)
	}
}

type RegisterChenclrFieldCh19EnumType bool

const (
	// RegisterChenclrFieldCh19EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh19EnumDisabled RegisterChenclrFieldCh19EnumType = false

	// RegisterChenclrFieldCh19EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh19EnumEnabled RegisterChenclrFieldCh19EnumType = true

	// RegisterChenclrFieldCh19EnumClear Write: disable channel
	RegisterChenclrFieldCh19EnumClear RegisterChenclrFieldCh19EnumType = true

	RegisterChenclrFieldCh19Shift = 19
	RegisterChenclrFieldCh19Mask  = 0x80000
)

// GetCh19 Channel 19 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh19() RegisterChenclrFieldCh19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh19Mask) != 0
}

// SetCh19 Channel 19 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh19(value RegisterChenclrFieldCh19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh19Mask)
	}
}

type RegisterChenclrFieldCh20EnumType bool

const (
	// RegisterChenclrFieldCh20EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh20EnumDisabled RegisterChenclrFieldCh20EnumType = false

	// RegisterChenclrFieldCh20EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh20EnumEnabled RegisterChenclrFieldCh20EnumType = true

	// RegisterChenclrFieldCh20EnumClear Write: disable channel
	RegisterChenclrFieldCh20EnumClear RegisterChenclrFieldCh20EnumType = true

	RegisterChenclrFieldCh20Shift = 20
	RegisterChenclrFieldCh20Mask  = 0x100000
)

// GetCh20 Channel 20 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh20() RegisterChenclrFieldCh20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh20Mask) != 0
}

// SetCh20 Channel 20 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh20(value RegisterChenclrFieldCh20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh20Mask)
	}
}

type RegisterChenclrFieldCh21EnumType bool

const (
	// RegisterChenclrFieldCh21EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh21EnumDisabled RegisterChenclrFieldCh21EnumType = false

	// RegisterChenclrFieldCh21EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh21EnumEnabled RegisterChenclrFieldCh21EnumType = true

	// RegisterChenclrFieldCh21EnumClear Write: disable channel
	RegisterChenclrFieldCh21EnumClear RegisterChenclrFieldCh21EnumType = true

	RegisterChenclrFieldCh21Shift = 21
	RegisterChenclrFieldCh21Mask  = 0x200000
)

// GetCh21 Channel 21 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh21() RegisterChenclrFieldCh21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh21Mask) != 0
}

// SetCh21 Channel 21 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh21(value RegisterChenclrFieldCh21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh21Mask)
	}
}

type RegisterChenclrFieldCh22EnumType bool

const (
	// RegisterChenclrFieldCh22EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh22EnumDisabled RegisterChenclrFieldCh22EnumType = false

	// RegisterChenclrFieldCh22EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh22EnumEnabled RegisterChenclrFieldCh22EnumType = true

	// RegisterChenclrFieldCh22EnumClear Write: disable channel
	RegisterChenclrFieldCh22EnumClear RegisterChenclrFieldCh22EnumType = true

	RegisterChenclrFieldCh22Shift = 22
	RegisterChenclrFieldCh22Mask  = 0x400000
)

// GetCh22 Channel 22 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh22() RegisterChenclrFieldCh22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh22Mask) != 0
}

// SetCh22 Channel 22 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh22(value RegisterChenclrFieldCh22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh22Mask)
	}
}

type RegisterChenclrFieldCh23EnumType bool

const (
	// RegisterChenclrFieldCh23EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh23EnumDisabled RegisterChenclrFieldCh23EnumType = false

	// RegisterChenclrFieldCh23EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh23EnumEnabled RegisterChenclrFieldCh23EnumType = true

	// RegisterChenclrFieldCh23EnumClear Write: disable channel
	RegisterChenclrFieldCh23EnumClear RegisterChenclrFieldCh23EnumType = true

	RegisterChenclrFieldCh23Shift = 23
	RegisterChenclrFieldCh23Mask  = 0x800000
)

// GetCh23 Channel 23 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh23() RegisterChenclrFieldCh23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh23Mask) != 0
}

// SetCh23 Channel 23 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh23(value RegisterChenclrFieldCh23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh23Mask)
	}
}

type RegisterChenclrFieldCh24EnumType bool

const (
	// RegisterChenclrFieldCh24EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh24EnumDisabled RegisterChenclrFieldCh24EnumType = false

	// RegisterChenclrFieldCh24EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh24EnumEnabled RegisterChenclrFieldCh24EnumType = true

	// RegisterChenclrFieldCh24EnumClear Write: disable channel
	RegisterChenclrFieldCh24EnumClear RegisterChenclrFieldCh24EnumType = true

	RegisterChenclrFieldCh24Shift = 24
	RegisterChenclrFieldCh24Mask  = 0x1000000
)

// GetCh24 Channel 24 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh24() RegisterChenclrFieldCh24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh24Mask) != 0
}

// SetCh24 Channel 24 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh24(value RegisterChenclrFieldCh24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh24Mask)
	}
}

type RegisterChenclrFieldCh25EnumType bool

const (
	// RegisterChenclrFieldCh25EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh25EnumDisabled RegisterChenclrFieldCh25EnumType = false

	// RegisterChenclrFieldCh25EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh25EnumEnabled RegisterChenclrFieldCh25EnumType = true

	// RegisterChenclrFieldCh25EnumClear Write: disable channel
	RegisterChenclrFieldCh25EnumClear RegisterChenclrFieldCh25EnumType = true

	RegisterChenclrFieldCh25Shift = 25
	RegisterChenclrFieldCh25Mask  = 0x2000000
)

// GetCh25 Channel 25 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh25() RegisterChenclrFieldCh25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh25Mask) != 0
}

// SetCh25 Channel 25 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh25(value RegisterChenclrFieldCh25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh25Mask)
	}
}

type RegisterChenclrFieldCh26EnumType bool

const (
	// RegisterChenclrFieldCh26EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh26EnumDisabled RegisterChenclrFieldCh26EnumType = false

	// RegisterChenclrFieldCh26EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh26EnumEnabled RegisterChenclrFieldCh26EnumType = true

	// RegisterChenclrFieldCh26EnumClear Write: disable channel
	RegisterChenclrFieldCh26EnumClear RegisterChenclrFieldCh26EnumType = true

	RegisterChenclrFieldCh26Shift = 26
	RegisterChenclrFieldCh26Mask  = 0x4000000
)

// GetCh26 Channel 26 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh26() RegisterChenclrFieldCh26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh26Mask) != 0
}

// SetCh26 Channel 26 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh26(value RegisterChenclrFieldCh26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh26Mask)
	}
}

type RegisterChenclrFieldCh27EnumType bool

const (
	// RegisterChenclrFieldCh27EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh27EnumDisabled RegisterChenclrFieldCh27EnumType = false

	// RegisterChenclrFieldCh27EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh27EnumEnabled RegisterChenclrFieldCh27EnumType = true

	// RegisterChenclrFieldCh27EnumClear Write: disable channel
	RegisterChenclrFieldCh27EnumClear RegisterChenclrFieldCh27EnumType = true

	RegisterChenclrFieldCh27Shift = 27
	RegisterChenclrFieldCh27Mask  = 0x8000000
)

// GetCh27 Channel 27 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh27() RegisterChenclrFieldCh27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh27Mask) != 0
}

// SetCh27 Channel 27 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh27(value RegisterChenclrFieldCh27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh27Mask)
	}
}

type RegisterChenclrFieldCh28EnumType bool

const (
	// RegisterChenclrFieldCh28EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh28EnumDisabled RegisterChenclrFieldCh28EnumType = false

	// RegisterChenclrFieldCh28EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh28EnumEnabled RegisterChenclrFieldCh28EnumType = true

	// RegisterChenclrFieldCh28EnumClear Write: disable channel
	RegisterChenclrFieldCh28EnumClear RegisterChenclrFieldCh28EnumType = true

	RegisterChenclrFieldCh28Shift = 28
	RegisterChenclrFieldCh28Mask  = 0x10000000
)

// GetCh28 Channel 28 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh28() RegisterChenclrFieldCh28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh28Mask) != 0
}

// SetCh28 Channel 28 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh28(value RegisterChenclrFieldCh28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh28Mask)
	}
}

type RegisterChenclrFieldCh29EnumType bool

const (
	// RegisterChenclrFieldCh29EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh29EnumDisabled RegisterChenclrFieldCh29EnumType = false

	// RegisterChenclrFieldCh29EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh29EnumEnabled RegisterChenclrFieldCh29EnumType = true

	// RegisterChenclrFieldCh29EnumClear Write: disable channel
	RegisterChenclrFieldCh29EnumClear RegisterChenclrFieldCh29EnumType = true

	RegisterChenclrFieldCh29Shift = 29
	RegisterChenclrFieldCh29Mask  = 0x20000000
)

// GetCh29 Channel 29 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh29() RegisterChenclrFieldCh29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh29Mask) != 0
}

// SetCh29 Channel 29 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh29(value RegisterChenclrFieldCh29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh29Mask)
	}
}

type RegisterChenclrFieldCh30EnumType bool

const (
	// RegisterChenclrFieldCh30EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh30EnumDisabled RegisterChenclrFieldCh30EnumType = false

	// RegisterChenclrFieldCh30EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh30EnumEnabled RegisterChenclrFieldCh30EnumType = true

	// RegisterChenclrFieldCh30EnumClear Write: disable channel
	RegisterChenclrFieldCh30EnumClear RegisterChenclrFieldCh30EnumType = true

	RegisterChenclrFieldCh30Shift = 30
	RegisterChenclrFieldCh30Mask  = 0x40000000
)

// GetCh30 Channel 30 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh30() RegisterChenclrFieldCh30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh30Mask) != 0
}

// SetCh30 Channel 30 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh30(value RegisterChenclrFieldCh30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh30Mask)
	}
}

type RegisterChenclrFieldCh31EnumType bool

const (
	// RegisterChenclrFieldCh31EnumDisabled Read: channel disabled
	RegisterChenclrFieldCh31EnumDisabled RegisterChenclrFieldCh31EnumType = false

	// RegisterChenclrFieldCh31EnumEnabled Read: channel enabled
	RegisterChenclrFieldCh31EnumEnabled RegisterChenclrFieldCh31EnumType = true

	// RegisterChenclrFieldCh31EnumClear Write: disable channel
	RegisterChenclrFieldCh31EnumClear RegisterChenclrFieldCh31EnumType = true

	RegisterChenclrFieldCh31Shift = 31
	RegisterChenclrFieldCh31Mask  = 0x80000000
)

// GetCh31 Channel 31 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) GetCh31() RegisterChenclrFieldCh31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChenclrFieldCh31Mask) != 0
}

// SetCh31 Channel 31 enable clear register. Writing '0' has no effect.
func (r *RegisterChenclrType) SetCh31(value RegisterChenclrFieldCh31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChenclrFieldCh31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChenclrFieldCh31Mask)
	}
}

// RegisterChgType Description collection: Channel group n
type RegisterChgType uint32

func (r *RegisterChgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChgFieldCh0EnumType bool

const (
	// RegisterChgFieldCh0EnumExcluded Exclude
	RegisterChgFieldCh0EnumExcluded RegisterChgFieldCh0EnumType = false

	// RegisterChgFieldCh0EnumIncluded Include
	RegisterChgFieldCh0EnumIncluded RegisterChgFieldCh0EnumType = true

	RegisterChgFieldCh0Shift = 0
	RegisterChgFieldCh0Mask  = 0x1
)

// GetCh0 Include or exclude channel 0
func (r *RegisterChgType) GetCh0() RegisterChgFieldCh0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh0Mask) != 0
}

// SetCh0 Include or exclude channel 0
func (r *RegisterChgType) SetCh0(value RegisterChgFieldCh0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh0Mask)
	}
}

type RegisterChgFieldCh1EnumType bool

const (
	// RegisterChgFieldCh1EnumExcluded Exclude
	RegisterChgFieldCh1EnumExcluded RegisterChgFieldCh1EnumType = false

	// RegisterChgFieldCh1EnumIncluded Include
	RegisterChgFieldCh1EnumIncluded RegisterChgFieldCh1EnumType = true

	RegisterChgFieldCh1Shift = 1
	RegisterChgFieldCh1Mask  = 0x2
)

// GetCh1 Include or exclude channel 1
func (r *RegisterChgType) GetCh1() RegisterChgFieldCh1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh1Mask) != 0
}

// SetCh1 Include or exclude channel 1
func (r *RegisterChgType) SetCh1(value RegisterChgFieldCh1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh1Mask)
	}
}

type RegisterChgFieldCh2EnumType bool

const (
	// RegisterChgFieldCh2EnumExcluded Exclude
	RegisterChgFieldCh2EnumExcluded RegisterChgFieldCh2EnumType = false

	// RegisterChgFieldCh2EnumIncluded Include
	RegisterChgFieldCh2EnumIncluded RegisterChgFieldCh2EnumType = true

	RegisterChgFieldCh2Shift = 2
	RegisterChgFieldCh2Mask  = 0x4
)

// GetCh2 Include or exclude channel 2
func (r *RegisterChgType) GetCh2() RegisterChgFieldCh2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh2Mask) != 0
}

// SetCh2 Include or exclude channel 2
func (r *RegisterChgType) SetCh2(value RegisterChgFieldCh2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh2Mask)
	}
}

type RegisterChgFieldCh3EnumType bool

const (
	// RegisterChgFieldCh3EnumExcluded Exclude
	RegisterChgFieldCh3EnumExcluded RegisterChgFieldCh3EnumType = false

	// RegisterChgFieldCh3EnumIncluded Include
	RegisterChgFieldCh3EnumIncluded RegisterChgFieldCh3EnumType = true

	RegisterChgFieldCh3Shift = 3
	RegisterChgFieldCh3Mask  = 0x8
)

// GetCh3 Include or exclude channel 3
func (r *RegisterChgType) GetCh3() RegisterChgFieldCh3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh3Mask) != 0
}

// SetCh3 Include or exclude channel 3
func (r *RegisterChgType) SetCh3(value RegisterChgFieldCh3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh3Mask)
	}
}

type RegisterChgFieldCh4EnumType bool

const (
	// RegisterChgFieldCh4EnumExcluded Exclude
	RegisterChgFieldCh4EnumExcluded RegisterChgFieldCh4EnumType = false

	// RegisterChgFieldCh4EnumIncluded Include
	RegisterChgFieldCh4EnumIncluded RegisterChgFieldCh4EnumType = true

	RegisterChgFieldCh4Shift = 4
	RegisterChgFieldCh4Mask  = 0x10
)

// GetCh4 Include or exclude channel 4
func (r *RegisterChgType) GetCh4() RegisterChgFieldCh4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh4Mask) != 0
}

// SetCh4 Include or exclude channel 4
func (r *RegisterChgType) SetCh4(value RegisterChgFieldCh4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh4Mask)
	}
}

type RegisterChgFieldCh5EnumType bool

const (
	// RegisterChgFieldCh5EnumExcluded Exclude
	RegisterChgFieldCh5EnumExcluded RegisterChgFieldCh5EnumType = false

	// RegisterChgFieldCh5EnumIncluded Include
	RegisterChgFieldCh5EnumIncluded RegisterChgFieldCh5EnumType = true

	RegisterChgFieldCh5Shift = 5
	RegisterChgFieldCh5Mask  = 0x20
)

// GetCh5 Include or exclude channel 5
func (r *RegisterChgType) GetCh5() RegisterChgFieldCh5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh5Mask) != 0
}

// SetCh5 Include or exclude channel 5
func (r *RegisterChgType) SetCh5(value RegisterChgFieldCh5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh5Mask)
	}
}

type RegisterChgFieldCh6EnumType bool

const (
	// RegisterChgFieldCh6EnumExcluded Exclude
	RegisterChgFieldCh6EnumExcluded RegisterChgFieldCh6EnumType = false

	// RegisterChgFieldCh6EnumIncluded Include
	RegisterChgFieldCh6EnumIncluded RegisterChgFieldCh6EnumType = true

	RegisterChgFieldCh6Shift = 6
	RegisterChgFieldCh6Mask  = 0x40
)

// GetCh6 Include or exclude channel 6
func (r *RegisterChgType) GetCh6() RegisterChgFieldCh6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh6Mask) != 0
}

// SetCh6 Include or exclude channel 6
func (r *RegisterChgType) SetCh6(value RegisterChgFieldCh6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh6Mask)
	}
}

type RegisterChgFieldCh7EnumType bool

const (
	// RegisterChgFieldCh7EnumExcluded Exclude
	RegisterChgFieldCh7EnumExcluded RegisterChgFieldCh7EnumType = false

	// RegisterChgFieldCh7EnumIncluded Include
	RegisterChgFieldCh7EnumIncluded RegisterChgFieldCh7EnumType = true

	RegisterChgFieldCh7Shift = 7
	RegisterChgFieldCh7Mask  = 0x80
)

// GetCh7 Include or exclude channel 7
func (r *RegisterChgType) GetCh7() RegisterChgFieldCh7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh7Mask) != 0
}

// SetCh7 Include or exclude channel 7
func (r *RegisterChgType) SetCh7(value RegisterChgFieldCh7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh7Mask)
	}
}

type RegisterChgFieldCh8EnumType bool

const (
	// RegisterChgFieldCh8EnumExcluded Exclude
	RegisterChgFieldCh8EnumExcluded RegisterChgFieldCh8EnumType = false

	// RegisterChgFieldCh8EnumIncluded Include
	RegisterChgFieldCh8EnumIncluded RegisterChgFieldCh8EnumType = true

	RegisterChgFieldCh8Shift = 8
	RegisterChgFieldCh8Mask  = 0x100
)

// GetCh8 Include or exclude channel 8
func (r *RegisterChgType) GetCh8() RegisterChgFieldCh8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh8Mask) != 0
}

// SetCh8 Include or exclude channel 8
func (r *RegisterChgType) SetCh8(value RegisterChgFieldCh8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh8Mask)
	}
}

type RegisterChgFieldCh9EnumType bool

const (
	// RegisterChgFieldCh9EnumExcluded Exclude
	RegisterChgFieldCh9EnumExcluded RegisterChgFieldCh9EnumType = false

	// RegisterChgFieldCh9EnumIncluded Include
	RegisterChgFieldCh9EnumIncluded RegisterChgFieldCh9EnumType = true

	RegisterChgFieldCh9Shift = 9
	RegisterChgFieldCh9Mask  = 0x200
)

// GetCh9 Include or exclude channel 9
func (r *RegisterChgType) GetCh9() RegisterChgFieldCh9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh9Mask) != 0
}

// SetCh9 Include or exclude channel 9
func (r *RegisterChgType) SetCh9(value RegisterChgFieldCh9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh9Mask)
	}
}

type RegisterChgFieldCh10EnumType bool

const (
	// RegisterChgFieldCh10EnumExcluded Exclude
	RegisterChgFieldCh10EnumExcluded RegisterChgFieldCh10EnumType = false

	// RegisterChgFieldCh10EnumIncluded Include
	RegisterChgFieldCh10EnumIncluded RegisterChgFieldCh10EnumType = true

	RegisterChgFieldCh10Shift = 10
	RegisterChgFieldCh10Mask  = 0x400
)

// GetCh10 Include or exclude channel 10
func (r *RegisterChgType) GetCh10() RegisterChgFieldCh10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh10Mask) != 0
}

// SetCh10 Include or exclude channel 10
func (r *RegisterChgType) SetCh10(value RegisterChgFieldCh10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh10Mask)
	}
}

type RegisterChgFieldCh11EnumType bool

const (
	// RegisterChgFieldCh11EnumExcluded Exclude
	RegisterChgFieldCh11EnumExcluded RegisterChgFieldCh11EnumType = false

	// RegisterChgFieldCh11EnumIncluded Include
	RegisterChgFieldCh11EnumIncluded RegisterChgFieldCh11EnumType = true

	RegisterChgFieldCh11Shift = 11
	RegisterChgFieldCh11Mask  = 0x800
)

// GetCh11 Include or exclude channel 11
func (r *RegisterChgType) GetCh11() RegisterChgFieldCh11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh11Mask) != 0
}

// SetCh11 Include or exclude channel 11
func (r *RegisterChgType) SetCh11(value RegisterChgFieldCh11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh11Mask)
	}
}

type RegisterChgFieldCh12EnumType bool

const (
	// RegisterChgFieldCh12EnumExcluded Exclude
	RegisterChgFieldCh12EnumExcluded RegisterChgFieldCh12EnumType = false

	// RegisterChgFieldCh12EnumIncluded Include
	RegisterChgFieldCh12EnumIncluded RegisterChgFieldCh12EnumType = true

	RegisterChgFieldCh12Shift = 12
	RegisterChgFieldCh12Mask  = 0x1000
)

// GetCh12 Include or exclude channel 12
func (r *RegisterChgType) GetCh12() RegisterChgFieldCh12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh12Mask) != 0
}

// SetCh12 Include or exclude channel 12
func (r *RegisterChgType) SetCh12(value RegisterChgFieldCh12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh12Mask)
	}
}

type RegisterChgFieldCh13EnumType bool

const (
	// RegisterChgFieldCh13EnumExcluded Exclude
	RegisterChgFieldCh13EnumExcluded RegisterChgFieldCh13EnumType = false

	// RegisterChgFieldCh13EnumIncluded Include
	RegisterChgFieldCh13EnumIncluded RegisterChgFieldCh13EnumType = true

	RegisterChgFieldCh13Shift = 13
	RegisterChgFieldCh13Mask  = 0x2000
)

// GetCh13 Include or exclude channel 13
func (r *RegisterChgType) GetCh13() RegisterChgFieldCh13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh13Mask) != 0
}

// SetCh13 Include or exclude channel 13
func (r *RegisterChgType) SetCh13(value RegisterChgFieldCh13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh13Mask)
	}
}

type RegisterChgFieldCh14EnumType bool

const (
	// RegisterChgFieldCh14EnumExcluded Exclude
	RegisterChgFieldCh14EnumExcluded RegisterChgFieldCh14EnumType = false

	// RegisterChgFieldCh14EnumIncluded Include
	RegisterChgFieldCh14EnumIncluded RegisterChgFieldCh14EnumType = true

	RegisterChgFieldCh14Shift = 14
	RegisterChgFieldCh14Mask  = 0x4000
)

// GetCh14 Include or exclude channel 14
func (r *RegisterChgType) GetCh14() RegisterChgFieldCh14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh14Mask) != 0
}

// SetCh14 Include or exclude channel 14
func (r *RegisterChgType) SetCh14(value RegisterChgFieldCh14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh14Mask)
	}
}

type RegisterChgFieldCh15EnumType bool

const (
	// RegisterChgFieldCh15EnumExcluded Exclude
	RegisterChgFieldCh15EnumExcluded RegisterChgFieldCh15EnumType = false

	// RegisterChgFieldCh15EnumIncluded Include
	RegisterChgFieldCh15EnumIncluded RegisterChgFieldCh15EnumType = true

	RegisterChgFieldCh15Shift = 15
	RegisterChgFieldCh15Mask  = 0x8000
)

// GetCh15 Include or exclude channel 15
func (r *RegisterChgType) GetCh15() RegisterChgFieldCh15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh15Mask) != 0
}

// SetCh15 Include or exclude channel 15
func (r *RegisterChgType) SetCh15(value RegisterChgFieldCh15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh15Mask)
	}
}

type RegisterChgFieldCh16EnumType bool

const (
	// RegisterChgFieldCh16EnumExcluded Exclude
	RegisterChgFieldCh16EnumExcluded RegisterChgFieldCh16EnumType = false

	// RegisterChgFieldCh16EnumIncluded Include
	RegisterChgFieldCh16EnumIncluded RegisterChgFieldCh16EnumType = true

	RegisterChgFieldCh16Shift = 16
	RegisterChgFieldCh16Mask  = 0x10000
)

// GetCh16 Include or exclude channel 16
func (r *RegisterChgType) GetCh16() RegisterChgFieldCh16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh16Mask) != 0
}

// SetCh16 Include or exclude channel 16
func (r *RegisterChgType) SetCh16(value RegisterChgFieldCh16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh16Mask)
	}
}

type RegisterChgFieldCh17EnumType bool

const (
	// RegisterChgFieldCh17EnumExcluded Exclude
	RegisterChgFieldCh17EnumExcluded RegisterChgFieldCh17EnumType = false

	// RegisterChgFieldCh17EnumIncluded Include
	RegisterChgFieldCh17EnumIncluded RegisterChgFieldCh17EnumType = true

	RegisterChgFieldCh17Shift = 17
	RegisterChgFieldCh17Mask  = 0x20000
)

// GetCh17 Include or exclude channel 17
func (r *RegisterChgType) GetCh17() RegisterChgFieldCh17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh17Mask) != 0
}

// SetCh17 Include or exclude channel 17
func (r *RegisterChgType) SetCh17(value RegisterChgFieldCh17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh17Mask)
	}
}

type RegisterChgFieldCh18EnumType bool

const (
	// RegisterChgFieldCh18EnumExcluded Exclude
	RegisterChgFieldCh18EnumExcluded RegisterChgFieldCh18EnumType = false

	// RegisterChgFieldCh18EnumIncluded Include
	RegisterChgFieldCh18EnumIncluded RegisterChgFieldCh18EnumType = true

	RegisterChgFieldCh18Shift = 18
	RegisterChgFieldCh18Mask  = 0x40000
)

// GetCh18 Include or exclude channel 18
func (r *RegisterChgType) GetCh18() RegisterChgFieldCh18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh18Mask) != 0
}

// SetCh18 Include or exclude channel 18
func (r *RegisterChgType) SetCh18(value RegisterChgFieldCh18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh18Mask)
	}
}

type RegisterChgFieldCh19EnumType bool

const (
	// RegisterChgFieldCh19EnumExcluded Exclude
	RegisterChgFieldCh19EnumExcluded RegisterChgFieldCh19EnumType = false

	// RegisterChgFieldCh19EnumIncluded Include
	RegisterChgFieldCh19EnumIncluded RegisterChgFieldCh19EnumType = true

	RegisterChgFieldCh19Shift = 19
	RegisterChgFieldCh19Mask  = 0x80000
)

// GetCh19 Include or exclude channel 19
func (r *RegisterChgType) GetCh19() RegisterChgFieldCh19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh19Mask) != 0
}

// SetCh19 Include or exclude channel 19
func (r *RegisterChgType) SetCh19(value RegisterChgFieldCh19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh19Mask)
	}
}

type RegisterChgFieldCh20EnumType bool

const (
	// RegisterChgFieldCh20EnumExcluded Exclude
	RegisterChgFieldCh20EnumExcluded RegisterChgFieldCh20EnumType = false

	// RegisterChgFieldCh20EnumIncluded Include
	RegisterChgFieldCh20EnumIncluded RegisterChgFieldCh20EnumType = true

	RegisterChgFieldCh20Shift = 20
	RegisterChgFieldCh20Mask  = 0x100000
)

// GetCh20 Include or exclude channel 20
func (r *RegisterChgType) GetCh20() RegisterChgFieldCh20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh20Mask) != 0
}

// SetCh20 Include or exclude channel 20
func (r *RegisterChgType) SetCh20(value RegisterChgFieldCh20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh20Mask)
	}
}

type RegisterChgFieldCh21EnumType bool

const (
	// RegisterChgFieldCh21EnumExcluded Exclude
	RegisterChgFieldCh21EnumExcluded RegisterChgFieldCh21EnumType = false

	// RegisterChgFieldCh21EnumIncluded Include
	RegisterChgFieldCh21EnumIncluded RegisterChgFieldCh21EnumType = true

	RegisterChgFieldCh21Shift = 21
	RegisterChgFieldCh21Mask  = 0x200000
)

// GetCh21 Include or exclude channel 21
func (r *RegisterChgType) GetCh21() RegisterChgFieldCh21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh21Mask) != 0
}

// SetCh21 Include or exclude channel 21
func (r *RegisterChgType) SetCh21(value RegisterChgFieldCh21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh21Mask)
	}
}

type RegisterChgFieldCh22EnumType bool

const (
	// RegisterChgFieldCh22EnumExcluded Exclude
	RegisterChgFieldCh22EnumExcluded RegisterChgFieldCh22EnumType = false

	// RegisterChgFieldCh22EnumIncluded Include
	RegisterChgFieldCh22EnumIncluded RegisterChgFieldCh22EnumType = true

	RegisterChgFieldCh22Shift = 22
	RegisterChgFieldCh22Mask  = 0x400000
)

// GetCh22 Include or exclude channel 22
func (r *RegisterChgType) GetCh22() RegisterChgFieldCh22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh22Mask) != 0
}

// SetCh22 Include or exclude channel 22
func (r *RegisterChgType) SetCh22(value RegisterChgFieldCh22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh22Mask)
	}
}

type RegisterChgFieldCh23EnumType bool

const (
	// RegisterChgFieldCh23EnumExcluded Exclude
	RegisterChgFieldCh23EnumExcluded RegisterChgFieldCh23EnumType = false

	// RegisterChgFieldCh23EnumIncluded Include
	RegisterChgFieldCh23EnumIncluded RegisterChgFieldCh23EnumType = true

	RegisterChgFieldCh23Shift = 23
	RegisterChgFieldCh23Mask  = 0x800000
)

// GetCh23 Include or exclude channel 23
func (r *RegisterChgType) GetCh23() RegisterChgFieldCh23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh23Mask) != 0
}

// SetCh23 Include or exclude channel 23
func (r *RegisterChgType) SetCh23(value RegisterChgFieldCh23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh23Mask)
	}
}

type RegisterChgFieldCh24EnumType bool

const (
	// RegisterChgFieldCh24EnumExcluded Exclude
	RegisterChgFieldCh24EnumExcluded RegisterChgFieldCh24EnumType = false

	// RegisterChgFieldCh24EnumIncluded Include
	RegisterChgFieldCh24EnumIncluded RegisterChgFieldCh24EnumType = true

	RegisterChgFieldCh24Shift = 24
	RegisterChgFieldCh24Mask  = 0x1000000
)

// GetCh24 Include or exclude channel 24
func (r *RegisterChgType) GetCh24() RegisterChgFieldCh24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh24Mask) != 0
}

// SetCh24 Include or exclude channel 24
func (r *RegisterChgType) SetCh24(value RegisterChgFieldCh24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh24Mask)
	}
}

type RegisterChgFieldCh25EnumType bool

const (
	// RegisterChgFieldCh25EnumExcluded Exclude
	RegisterChgFieldCh25EnumExcluded RegisterChgFieldCh25EnumType = false

	// RegisterChgFieldCh25EnumIncluded Include
	RegisterChgFieldCh25EnumIncluded RegisterChgFieldCh25EnumType = true

	RegisterChgFieldCh25Shift = 25
	RegisterChgFieldCh25Mask  = 0x2000000
)

// GetCh25 Include or exclude channel 25
func (r *RegisterChgType) GetCh25() RegisterChgFieldCh25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh25Mask) != 0
}

// SetCh25 Include or exclude channel 25
func (r *RegisterChgType) SetCh25(value RegisterChgFieldCh25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh25Mask)
	}
}

type RegisterChgFieldCh26EnumType bool

const (
	// RegisterChgFieldCh26EnumExcluded Exclude
	RegisterChgFieldCh26EnumExcluded RegisterChgFieldCh26EnumType = false

	// RegisterChgFieldCh26EnumIncluded Include
	RegisterChgFieldCh26EnumIncluded RegisterChgFieldCh26EnumType = true

	RegisterChgFieldCh26Shift = 26
	RegisterChgFieldCh26Mask  = 0x4000000
)

// GetCh26 Include or exclude channel 26
func (r *RegisterChgType) GetCh26() RegisterChgFieldCh26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh26Mask) != 0
}

// SetCh26 Include or exclude channel 26
func (r *RegisterChgType) SetCh26(value RegisterChgFieldCh26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh26Mask)
	}
}

type RegisterChgFieldCh27EnumType bool

const (
	// RegisterChgFieldCh27EnumExcluded Exclude
	RegisterChgFieldCh27EnumExcluded RegisterChgFieldCh27EnumType = false

	// RegisterChgFieldCh27EnumIncluded Include
	RegisterChgFieldCh27EnumIncluded RegisterChgFieldCh27EnumType = true

	RegisterChgFieldCh27Shift = 27
	RegisterChgFieldCh27Mask  = 0x8000000
)

// GetCh27 Include or exclude channel 27
func (r *RegisterChgType) GetCh27() RegisterChgFieldCh27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh27Mask) != 0
}

// SetCh27 Include or exclude channel 27
func (r *RegisterChgType) SetCh27(value RegisterChgFieldCh27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh27Mask)
	}
}

type RegisterChgFieldCh28EnumType bool

const (
	// RegisterChgFieldCh28EnumExcluded Exclude
	RegisterChgFieldCh28EnumExcluded RegisterChgFieldCh28EnumType = false

	// RegisterChgFieldCh28EnumIncluded Include
	RegisterChgFieldCh28EnumIncluded RegisterChgFieldCh28EnumType = true

	RegisterChgFieldCh28Shift = 28
	RegisterChgFieldCh28Mask  = 0x10000000
)

// GetCh28 Include or exclude channel 28
func (r *RegisterChgType) GetCh28() RegisterChgFieldCh28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh28Mask) != 0
}

// SetCh28 Include or exclude channel 28
func (r *RegisterChgType) SetCh28(value RegisterChgFieldCh28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh28Mask)
	}
}

type RegisterChgFieldCh29EnumType bool

const (
	// RegisterChgFieldCh29EnumExcluded Exclude
	RegisterChgFieldCh29EnumExcluded RegisterChgFieldCh29EnumType = false

	// RegisterChgFieldCh29EnumIncluded Include
	RegisterChgFieldCh29EnumIncluded RegisterChgFieldCh29EnumType = true

	RegisterChgFieldCh29Shift = 29
	RegisterChgFieldCh29Mask  = 0x20000000
)

// GetCh29 Include or exclude channel 29
func (r *RegisterChgType) GetCh29() RegisterChgFieldCh29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh29Mask) != 0
}

// SetCh29 Include or exclude channel 29
func (r *RegisterChgType) SetCh29(value RegisterChgFieldCh29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh29Mask)
	}
}

type RegisterChgFieldCh30EnumType bool

const (
	// RegisterChgFieldCh30EnumExcluded Exclude
	RegisterChgFieldCh30EnumExcluded RegisterChgFieldCh30EnumType = false

	// RegisterChgFieldCh30EnumIncluded Include
	RegisterChgFieldCh30EnumIncluded RegisterChgFieldCh30EnumType = true

	RegisterChgFieldCh30Shift = 30
	RegisterChgFieldCh30Mask  = 0x40000000
)

// GetCh30 Include or exclude channel 30
func (r *RegisterChgType) GetCh30() RegisterChgFieldCh30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh30Mask) != 0
}

// SetCh30 Include or exclude channel 30
func (r *RegisterChgType) SetCh30(value RegisterChgFieldCh30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh30Mask)
	}
}

type RegisterChgFieldCh31EnumType bool

const (
	// RegisterChgFieldCh31EnumExcluded Exclude
	RegisterChgFieldCh31EnumExcluded RegisterChgFieldCh31EnumType = false

	// RegisterChgFieldCh31EnumIncluded Include
	RegisterChgFieldCh31EnumIncluded RegisterChgFieldCh31EnumType = true

	RegisterChgFieldCh31Shift = 31
	RegisterChgFieldCh31Mask  = 0x80000000
)

// GetCh31 Include or exclude channel 31
func (r *RegisterChgType) GetCh31() RegisterChgFieldCh31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChgFieldCh31Mask) != 0
}

// SetCh31 Include or exclude channel 31
func (r *RegisterChgType) SetCh31(value RegisterChgFieldCh31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChgFieldCh31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChgFieldCh31Mask)
	}
}

// RegisterEnType Description cluster: Enable channel group n
type RegisterEnType uint32

func (r *RegisterEnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEnFieldEnEnumType bool

const (
	// RegisterEnFieldEnEnumTrigger Trigger task
	RegisterEnFieldEnEnumTrigger RegisterEnFieldEnEnumType = true

	RegisterEnFieldEnShift = 0
	RegisterEnFieldEnMask  = 0x1
)

// SetEn Enable channel group n
func (r *RegisterEnType) SetEn(value RegisterEnFieldEnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldEnMask)
	}
}

// RegisterDisType Description cluster: Disable channel group n
type RegisterDisType uint32

func (r *RegisterDisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDisFieldDisEnumType bool

const (
	// RegisterDisFieldDisEnumTrigger Trigger task
	RegisterDisFieldDisEnumTrigger RegisterDisFieldDisEnumType = true

	RegisterDisFieldDisShift = 0
	RegisterDisFieldDisMask  = 0x1
)

// SetDis Disable channel group n
func (r *RegisterDisType) SetDis(value RegisterDisFieldDisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDisFieldDisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDisFieldDisMask)
	}
}

// RegisterEepType Description cluster: Channel n event endpoint
type RegisterEepType uint32

func (r *RegisterEepType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEepType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEepType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEepType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEepType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEepFieldEepShift = 0
	RegisterEepFieldEepMask  = 0xffffffff
)

// GetEep Pointer to event register. Accepts only addresses to registers from the Event group.
func (r *RegisterEepType) GetEep() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEepFieldEepMask) >> RegisterEepFieldEepShift)
}

// SetEep Pointer to event register. Accepts only addresses to registers from the Event group.
func (r *RegisterEepType) SetEep(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEepFieldEepMask)|(uint32(value)<<RegisterEepFieldEepShift))
}

// RegisterTepType Description cluster: Channel n task endpoint
type RegisterTepType uint32

func (r *RegisterTepType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTepType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTepType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTepType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTepType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTepFieldTepShift = 0
	RegisterTepFieldTepMask  = 0xffffffff
)

// GetTep Pointer to task register. Accepts only addresses to registers from the Task group.
func (r *RegisterTepType) GetTep() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTepFieldTepMask) >> RegisterTepFieldTepShift)
}

// SetTep Pointer to task register. Accepts only addresses to registers from the Task group.
func (r *RegisterTepType) SetTep(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTepFieldTepMask)|(uint32(value)<<RegisterTepFieldTepShift))
}
