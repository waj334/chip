//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package csu

import (
	"unsafe"
	"volatile"
)

var (
	Csu = (*_csu)(unsafe.Pointer(uintptr(0x400dc000)))
)

type _csu struct {
	Csl        [32]RegisterCslType
	_          [384]byte
	Hp0        RegisterHp0Type
	_          [20]byte
	Sa         RegisterSaType
	_          [316]byte
	Hpcontrol0 RegisterHpcontrol0Type
}

// RegisterCslType Config security level register
type RegisterCslType uint32

func (r *RegisterCslType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCslType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCslType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCslType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCslType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCslFieldSur_s2EnumType bool

const (
	// RegisterCslFieldSurs2EnumSur_s2_0 The secure user read access is disabled for the second slave.
	RegisterCslFieldSurs2EnumSur_s2_0 RegisterCslFieldSur_s2EnumType = false

	// RegisterCslFieldSurs2EnumSur_s2_1 The secure user read access is enabled for the second slave.
	RegisterCslFieldSurs2EnumSur_s2_1 RegisterCslFieldSur_s2EnumType = true

	RegisterCslFieldSurs2Shift = 0
	RegisterCslFieldSurs2Mask  = 0x1
)

// GetSurs2 Secure user read access control for the second slave
func (r *RegisterCslType) GetSurs2() RegisterCslFieldSur_s2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldSurs2Mask) != 0
}

// SetSurs2 Secure user read access control for the second slave
func (r *RegisterCslType) SetSurs2(value RegisterCslFieldSur_s2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldSurs2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldSurs2Mask)
	}
}

type RegisterCslFieldSsr_s2EnumType bool

const (
	// RegisterCslFieldSsrs2EnumSsr_s2_0 The secure supervisor read access is disabled for the second slave.
	RegisterCslFieldSsrs2EnumSsr_s2_0 RegisterCslFieldSsr_s2EnumType = false

	// RegisterCslFieldSsrs2EnumSsr_s2_1 The secure supervisor read access is enabled for the second slave.
	RegisterCslFieldSsrs2EnumSsr_s2_1 RegisterCslFieldSsr_s2EnumType = true

	RegisterCslFieldSsrs2Shift = 1
	RegisterCslFieldSsrs2Mask  = 0x2
)

// GetSsrs2 Secure supervisor read access control for the second slave
func (r *RegisterCslType) GetSsrs2() RegisterCslFieldSsr_s2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldSsrs2Mask) != 0
}

// SetSsrs2 Secure supervisor read access control for the second slave
func (r *RegisterCslType) SetSsrs2(value RegisterCslFieldSsr_s2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldSsrs2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldSsrs2Mask)
	}
}

type RegisterCslFieldNur_s2EnumType bool

const (
	// RegisterCslFieldNurs2EnumNur_s2_0 The non-secure user read access is disabled for the second slave.
	RegisterCslFieldNurs2EnumNur_s2_0 RegisterCslFieldNur_s2EnumType = false

	// RegisterCslFieldNurs2EnumNur_s2_1 The non-secure user read access is enabled for the second slave.
	RegisterCslFieldNurs2EnumNur_s2_1 RegisterCslFieldNur_s2EnumType = true

	RegisterCslFieldNurs2Shift = 2
	RegisterCslFieldNurs2Mask  = 0x4
)

// GetNurs2 Non-secure user read access control for the second slave
func (r *RegisterCslType) GetNurs2() RegisterCslFieldNur_s2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldNurs2Mask) != 0
}

// SetNurs2 Non-secure user read access control for the second slave
func (r *RegisterCslType) SetNurs2(value RegisterCslFieldNur_s2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldNurs2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldNurs2Mask)
	}
}

type RegisterCslFieldNsr_s2EnumType bool

const (
	// RegisterCslFieldNsrs2EnumNsr_s2_0 The non-secure supervisor read access is disabled for the second slave.
	RegisterCslFieldNsrs2EnumNsr_s2_0 RegisterCslFieldNsr_s2EnumType = false

	// RegisterCslFieldNsrs2EnumNsr_s2_1 The non-secure supervisor read access is enabled for the second slave.
	RegisterCslFieldNsrs2EnumNsr_s2_1 RegisterCslFieldNsr_s2EnumType = true

	RegisterCslFieldNsrs2Shift = 3
	RegisterCslFieldNsrs2Mask  = 0x8
)

// GetNsrs2 Non-secure supervisor read access control for the second slave
func (r *RegisterCslType) GetNsrs2() RegisterCslFieldNsr_s2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldNsrs2Mask) != 0
}

// SetNsrs2 Non-secure supervisor read access control for the second slave
func (r *RegisterCslType) SetNsrs2(value RegisterCslFieldNsr_s2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldNsrs2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldNsrs2Mask)
	}
}

type RegisterCslFieldSuw_s2EnumType bool

const (
	// RegisterCslFieldSuws2EnumSuw_s2_0 The secure user write access is disabled for the second slave.
	RegisterCslFieldSuws2EnumSuw_s2_0 RegisterCslFieldSuw_s2EnumType = false

	// RegisterCslFieldSuws2EnumSuw_s2_1 The secure user write access is enabled for the second slave.
	RegisterCslFieldSuws2EnumSuw_s2_1 RegisterCslFieldSuw_s2EnumType = true

	RegisterCslFieldSuws2Shift = 4
	RegisterCslFieldSuws2Mask  = 0x10
)

// GetSuws2 Secure user write access control for the second slave
func (r *RegisterCslType) GetSuws2() RegisterCslFieldSuw_s2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldSuws2Mask) != 0
}

// SetSuws2 Secure user write access control for the second slave
func (r *RegisterCslType) SetSuws2(value RegisterCslFieldSuw_s2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldSuws2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldSuws2Mask)
	}
}

type RegisterCslFieldSsw_s2EnumType bool

const (
	// RegisterCslFieldSsws2EnumSsw_s2_0 The secure supervisor write access is disabled for the second slave.
	RegisterCslFieldSsws2EnumSsw_s2_0 RegisterCslFieldSsw_s2EnumType = false

	// RegisterCslFieldSsws2EnumSsw_s2_1 The secure supervisor write access is enabled for the second slave.
	RegisterCslFieldSsws2EnumSsw_s2_1 RegisterCslFieldSsw_s2EnumType = true

	RegisterCslFieldSsws2Shift = 5
	RegisterCslFieldSsws2Mask  = 0x20
)

// GetSsws2 Secure supervisor write access control for the second slave
func (r *RegisterCslType) GetSsws2() RegisterCslFieldSsw_s2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldSsws2Mask) != 0
}

// SetSsws2 Secure supervisor write access control for the second slave
func (r *RegisterCslType) SetSsws2(value RegisterCslFieldSsw_s2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldSsws2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldSsws2Mask)
	}
}

type RegisterCslFieldNuw_s2EnumType bool

const (
	// RegisterCslFieldNuws2EnumNuw_s2_0 The non-secure user write access is disabled for the second slave.
	RegisterCslFieldNuws2EnumNuw_s2_0 RegisterCslFieldNuw_s2EnumType = false

	// RegisterCslFieldNuws2EnumNuw_s2_1 The non-secure user write access is enabled for the second slave.
	RegisterCslFieldNuws2EnumNuw_s2_1 RegisterCslFieldNuw_s2EnumType = true

	RegisterCslFieldNuws2Shift = 6
	RegisterCslFieldNuws2Mask  = 0x40
)

// GetNuws2 Non-secure user write access control for the second slave
func (r *RegisterCslType) GetNuws2() RegisterCslFieldNuw_s2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldNuws2Mask) != 0
}

// SetNuws2 Non-secure user write access control for the second slave
func (r *RegisterCslType) SetNuws2(value RegisterCslFieldNuw_s2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldNuws2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldNuws2Mask)
	}
}

type RegisterCslFieldNsw_s2EnumType bool

const (
	// RegisterCslFieldNsws2EnumNsw_s2_0 The non-secure supervisor write access is disabled for the second slave.
	RegisterCslFieldNsws2EnumNsw_s2_0 RegisterCslFieldNsw_s2EnumType = false

	// RegisterCslFieldNsws2EnumNsw_s2_1 The non-secure supervisor write access is enabled for the second slave.
	RegisterCslFieldNsws2EnumNsw_s2_1 RegisterCslFieldNsw_s2EnumType = true

	RegisterCslFieldNsws2Shift = 7
	RegisterCslFieldNsws2Mask  = 0x80
)

// GetNsws2 Non-secure supervisor write access control for the second slave
func (r *RegisterCslType) GetNsws2() RegisterCslFieldNsw_s2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldNsws2Mask) != 0
}

// SetNsws2 Non-secure supervisor write access control for the second slave
func (r *RegisterCslType) SetNsws2(value RegisterCslFieldNsw_s2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldNsws2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldNsws2Mask)
	}
}

type RegisterCslFieldLock_s2EnumType bool

const (
	// RegisterCslFieldLocks2EnumLock_s2_0 Not locked. Bits 7-0 can be written by the software.
	RegisterCslFieldLocks2EnumLock_s2_0 RegisterCslFieldLock_s2EnumType = false

	// RegisterCslFieldLocks2EnumLock_s2_1 Bits 7-0 are locked and cannot be written by the software
	RegisterCslFieldLocks2EnumLock_s2_1 RegisterCslFieldLock_s2EnumType = true

	RegisterCslFieldLocks2Shift = 8
	RegisterCslFieldLocks2Mask  = 0x100
)

// GetLocks2 The lock bit corresponding to the second slave. It is written by the secure software.
func (r *RegisterCslType) GetLocks2() RegisterCslFieldLock_s2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldLocks2Mask) != 0
}

// SetLocks2 The lock bit corresponding to the second slave. It is written by the secure software.
func (r *RegisterCslType) SetLocks2(value RegisterCslFieldLock_s2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldLocks2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldLocks2Mask)
	}
}

type RegisterCslFieldSur_s1EnumType bool

const (
	// RegisterCslFieldSurs1EnumSur_s1_0 The secure user read access is disabled for the first slave.
	RegisterCslFieldSurs1EnumSur_s1_0 RegisterCslFieldSur_s1EnumType = false

	// RegisterCslFieldSurs1EnumSur_s1_1 The secure user read access is enabled for the first slave.
	RegisterCslFieldSurs1EnumSur_s1_1 RegisterCslFieldSur_s1EnumType = true

	RegisterCslFieldSurs1Shift = 16
	RegisterCslFieldSurs1Mask  = 0x10000
)

// GetSurs1 Secure user read access control for the first slave
func (r *RegisterCslType) GetSurs1() RegisterCslFieldSur_s1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldSurs1Mask) != 0
}

// SetSurs1 Secure user read access control for the first slave
func (r *RegisterCslType) SetSurs1(value RegisterCslFieldSur_s1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldSurs1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldSurs1Mask)
	}
}

type RegisterCslFieldSsr_s1EnumType bool

const (
	// RegisterCslFieldSsrs1EnumSsr_s1_0 The secure supervisor read access is disabled for the first slave.
	RegisterCslFieldSsrs1EnumSsr_s1_0 RegisterCslFieldSsr_s1EnumType = false

	// RegisterCslFieldSsrs1EnumSsr_s1_1 The secure supervisor read access is enabled for the first slave.
	RegisterCslFieldSsrs1EnumSsr_s1_1 RegisterCslFieldSsr_s1EnumType = true

	RegisterCslFieldSsrs1Shift = 17
	RegisterCslFieldSsrs1Mask  = 0x20000
)

// GetSsrs1 Secure supervisor read access control for the first slave
func (r *RegisterCslType) GetSsrs1() RegisterCslFieldSsr_s1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldSsrs1Mask) != 0
}

// SetSsrs1 Secure supervisor read access control for the first slave
func (r *RegisterCslType) SetSsrs1(value RegisterCslFieldSsr_s1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldSsrs1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldSsrs1Mask)
	}
}

type RegisterCslFieldNur_s1EnumType bool

const (
	// RegisterCslFieldNurs1EnumNur_s1_0 The non-secure user read access is disabled for the first slave.
	RegisterCslFieldNurs1EnumNur_s1_0 RegisterCslFieldNur_s1EnumType = false

	// RegisterCslFieldNurs1EnumNur_s1_1 The non-secure user read access is enabled for the first slave.
	RegisterCslFieldNurs1EnumNur_s1_1 RegisterCslFieldNur_s1EnumType = true

	RegisterCslFieldNurs1Shift = 18
	RegisterCslFieldNurs1Mask  = 0x40000
)

// GetNurs1 Non-secure user read access control for the first slave
func (r *RegisterCslType) GetNurs1() RegisterCslFieldNur_s1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldNurs1Mask) != 0
}

// SetNurs1 Non-secure user read access control for the first slave
func (r *RegisterCslType) SetNurs1(value RegisterCslFieldNur_s1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldNurs1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldNurs1Mask)
	}
}

type RegisterCslFieldNsr_s1EnumType bool

const (
	// RegisterCslFieldNsrs1EnumNsr_s1_0 The non-secure supervisor read access is disabled for the first slave.
	RegisterCslFieldNsrs1EnumNsr_s1_0 RegisterCslFieldNsr_s1EnumType = false

	// RegisterCslFieldNsrs1EnumNsr_s1_1 The non-secure supervisor read access is enabled for the first slave.
	RegisterCslFieldNsrs1EnumNsr_s1_1 RegisterCslFieldNsr_s1EnumType = true

	RegisterCslFieldNsrs1Shift = 19
	RegisterCslFieldNsrs1Mask  = 0x80000
)

// GetNsrs1 Non-secure supervisor read access control for the first slave
func (r *RegisterCslType) GetNsrs1() RegisterCslFieldNsr_s1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldNsrs1Mask) != 0
}

// SetNsrs1 Non-secure supervisor read access control for the first slave
func (r *RegisterCslType) SetNsrs1(value RegisterCslFieldNsr_s1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldNsrs1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldNsrs1Mask)
	}
}

type RegisterCslFieldSuw_s1EnumType bool

const (
	// RegisterCslFieldSuws1EnumSuw_s1_0 The secure user write access is disabled for the first slave.
	RegisterCslFieldSuws1EnumSuw_s1_0 RegisterCslFieldSuw_s1EnumType = false

	// RegisterCslFieldSuws1EnumSuw_s1_1 The secure user write access is enabled for the first slave.
	RegisterCslFieldSuws1EnumSuw_s1_1 RegisterCslFieldSuw_s1EnumType = true

	RegisterCslFieldSuws1Shift = 20
	RegisterCslFieldSuws1Mask  = 0x100000
)

// GetSuws1 Secure user write access control for the first slave
func (r *RegisterCslType) GetSuws1() RegisterCslFieldSuw_s1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldSuws1Mask) != 0
}

// SetSuws1 Secure user write access control for the first slave
func (r *RegisterCslType) SetSuws1(value RegisterCslFieldSuw_s1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldSuws1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldSuws1Mask)
	}
}

type RegisterCslFieldSsw_s1EnumType bool

const (
	// RegisterCslFieldSsws1EnumSsw_s1_0 The secure supervisor write access is disabled for the first slave.
	RegisterCslFieldSsws1EnumSsw_s1_0 RegisterCslFieldSsw_s1EnumType = false

	// RegisterCslFieldSsws1EnumSsw_s1_1 The secure supervisor write access is enabled for the first slave.
	RegisterCslFieldSsws1EnumSsw_s1_1 RegisterCslFieldSsw_s1EnumType = true

	RegisterCslFieldSsws1Shift = 21
	RegisterCslFieldSsws1Mask  = 0x200000
)

// GetSsws1 Secure supervisor write access control for the first slave
func (r *RegisterCslType) GetSsws1() RegisterCslFieldSsw_s1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldSsws1Mask) != 0
}

// SetSsws1 Secure supervisor write access control for the first slave
func (r *RegisterCslType) SetSsws1(value RegisterCslFieldSsw_s1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldSsws1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldSsws1Mask)
	}
}

type RegisterCslFieldNuw_s1EnumType bool

const (
	// RegisterCslFieldNuws1EnumNuw_s1_0 The non-secure user write access is disabled for the first slave.
	RegisterCslFieldNuws1EnumNuw_s1_0 RegisterCslFieldNuw_s1EnumType = false

	// RegisterCslFieldNuws1EnumNuw_s1_1 The non-secure user write access is enabled for the first slave.
	RegisterCslFieldNuws1EnumNuw_s1_1 RegisterCslFieldNuw_s1EnumType = true

	RegisterCslFieldNuws1Shift = 22
	RegisterCslFieldNuws1Mask  = 0x400000
)

// GetNuws1 Non-secure user write access control for the first slave
func (r *RegisterCslType) GetNuws1() RegisterCslFieldNuw_s1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldNuws1Mask) != 0
}

// SetNuws1 Non-secure user write access control for the first slave
func (r *RegisterCslType) SetNuws1(value RegisterCslFieldNuw_s1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldNuws1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldNuws1Mask)
	}
}

type RegisterCslFieldNsw_s1EnumType bool

const (
	// RegisterCslFieldNsws1EnumNsw_s1_0 The non-secure supervisor write access is disabled for the first slave.
	RegisterCslFieldNsws1EnumNsw_s1_0 RegisterCslFieldNsw_s1EnumType = false

	// RegisterCslFieldNsws1EnumNsw_s1_1 The non-secure supervisor write access is enabled for the first slave
	RegisterCslFieldNsws1EnumNsw_s1_1 RegisterCslFieldNsw_s1EnumType = true

	RegisterCslFieldNsws1Shift = 23
	RegisterCslFieldNsws1Mask  = 0x800000
)

// GetNsws1 Non-secure supervisor write access control for the first slave
func (r *RegisterCslType) GetNsws1() RegisterCslFieldNsw_s1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldNsws1Mask) != 0
}

// SetNsws1 Non-secure supervisor write access control for the first slave
func (r *RegisterCslType) SetNsws1(value RegisterCslFieldNsw_s1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldNsws1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldNsws1Mask)
	}
}

type RegisterCslFieldLock_s1EnumType bool

const (
	// RegisterCslFieldLocks1EnumLock_s1_0 Not locked. The bits 16-23 can be written by the software.
	RegisterCslFieldLocks1EnumLock_s1_0 RegisterCslFieldLock_s1EnumType = false

	// RegisterCslFieldLocks1EnumLock_s1_1 The bits 16-23 are locked and can't be written by the software.
	RegisterCslFieldLocks1EnumLock_s1_1 RegisterCslFieldLock_s1EnumType = true

	RegisterCslFieldLocks1Shift = 24
	RegisterCslFieldLocks1Mask  = 0x1000000
)

// GetLocks1 The lock bit corresponding to the first slave. It is written by the secure software.
func (r *RegisterCslType) GetLocks1() RegisterCslFieldLock_s1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCslFieldLocks1Mask) != 0
}

// SetLocks1 The lock bit corresponding to the first slave. It is written by the secure software.
func (r *RegisterCslType) SetLocks1(value RegisterCslFieldLock_s1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCslFieldLocks1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCslFieldLocks1Mask)
	}
}

// RegisterHp0Type HP0 register
type RegisterHp0Type uint32

func (r *RegisterHp0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHp0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHp0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHp0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHp0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHp0FieldHp_dmaEnumType bool

const (
	// RegisterHp0FieldHpdmaEnumHp_dma_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpdmaEnumHp_dma_0 RegisterHp0FieldHp_dmaEnumType = false

	// RegisterHp0FieldHpdmaEnumHp_dma_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpdmaEnumHp_dma_1 RegisterHp0FieldHp_dmaEnumType = true

	RegisterHp0FieldHpdmaShift = 2
	RegisterHp0FieldHpdmaMask  = 0x4
)

// GetHpdma Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the eDMA
func (r *RegisterHp0Type) GetHpdma() RegisterHp0FieldHp_dmaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHpdmaMask) != 0
}

// SetHpdma Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the eDMA
func (r *RegisterHp0Type) SetHpdma(value RegisterHp0FieldHp_dmaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHpdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHpdmaMask)
	}
}

type RegisterHp0FieldL_dmaEnumType bool

const (
	// RegisterHp0FieldLdmaEnumL_dma_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLdmaEnumL_dma_0 RegisterHp0FieldL_dmaEnumType = false

	// RegisterHp0FieldLdmaEnumL_dma_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHp0FieldLdmaEnumL_dma_1 RegisterHp0FieldL_dmaEnumType = true

	RegisterHp0FieldLdmaShift = 3
	RegisterHp0FieldLdmaMask  = 0x8
)

// GetLdma Lock bit set by the TZ software for the eDMA
func (r *RegisterHp0Type) GetLdma() RegisterHp0FieldL_dmaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLdmaMask) != 0
}

// SetLdma Lock bit set by the TZ software for the eDMA
func (r *RegisterHp0Type) SetLdma(value RegisterHp0FieldL_dmaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLdmaMask)
	}
}

type RegisterHp0FieldHp_lcdifEnumType bool

const (
	// RegisterHp0FieldHplcdifEnumHp_lcdif_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHplcdifEnumHp_lcdif_0 RegisterHp0FieldHp_lcdifEnumType = false

	// RegisterHp0FieldHplcdifEnumHp_lcdif_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHplcdifEnumHp_lcdif_1 RegisterHp0FieldHp_lcdifEnumType = true

	RegisterHp0FieldHplcdifShift = 4
	RegisterHp0FieldHplcdifMask  = 0x10
)

// GetHplcdif Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the LCDIF
func (r *RegisterHp0Type) GetHplcdif() RegisterHp0FieldHp_lcdifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHplcdifMask) != 0
}

// SetHplcdif Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the LCDIF
func (r *RegisterHp0Type) SetHplcdif(value RegisterHp0FieldHp_lcdifEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHplcdifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHplcdifMask)
	}
}

type RegisterHp0FieldL_lcdifEnumType bool

const (
	// RegisterHp0FieldLlcdifEnumL_lcdif_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLlcdifEnumL_lcdif_0 RegisterHp0FieldL_lcdifEnumType = false

	// RegisterHp0FieldLlcdifEnumL_lcdif_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHp0FieldLlcdifEnumL_lcdif_1 RegisterHp0FieldL_lcdifEnumType = true

	RegisterHp0FieldLlcdifShift = 5
	RegisterHp0FieldLlcdifMask  = 0x20
)

// GetLlcdif Lock bit set by the TZ software for the LCDIF
func (r *RegisterHp0Type) GetLlcdif() RegisterHp0FieldL_lcdifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLlcdifMask) != 0
}

// SetLlcdif Lock bit set by the TZ software for the LCDIF
func (r *RegisterHp0Type) SetLlcdif(value RegisterHp0FieldL_lcdifEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLlcdifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLlcdifMask)
	}
}

type RegisterHp0FieldHp_csiEnumType bool

const (
	// RegisterHp0FieldHpcsiEnumHp_csi_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpcsiEnumHp_csi_0 RegisterHp0FieldHp_csiEnumType = false

	// RegisterHp0FieldHpcsiEnumHp_csi_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpcsiEnumHp_csi_1 RegisterHp0FieldHp_csiEnumType = true

	RegisterHp0FieldHpcsiShift = 6
	RegisterHp0FieldHpcsiMask  = 0x40
)

// GetHpcsi Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the CSI
func (r *RegisterHp0Type) GetHpcsi() RegisterHp0FieldHp_csiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHpcsiMask) != 0
}

// SetHpcsi Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the CSI
func (r *RegisterHp0Type) SetHpcsi(value RegisterHp0FieldHp_csiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHpcsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHpcsiMask)
	}
}

type RegisterHp0FieldL_csiEnumType bool

const (
	// RegisterHp0FieldLcsiEnumL_csi_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLcsiEnumL_csi_0 RegisterHp0FieldL_csiEnumType = false

	// RegisterHp0FieldLcsiEnumL_csi_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHp0FieldLcsiEnumL_csi_1 RegisterHp0FieldL_csiEnumType = true

	RegisterHp0FieldLcsiShift = 7
	RegisterHp0FieldLcsiMask  = 0x80
)

// GetLcsi Lock bit set by the TZ software for the CSI
func (r *RegisterHp0Type) GetLcsi() RegisterHp0FieldL_csiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLcsiMask) != 0
}

// SetLcsi Lock bit set by the TZ software for the CSI
func (r *RegisterHp0Type) SetLcsi(value RegisterHp0FieldL_csiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLcsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLcsiMask)
	}
}

type RegisterHp0FieldHp_pxpEnumType bool

const (
	// RegisterHp0FieldHppxpEnumHp_pxp_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHppxpEnumHp_pxp_0 RegisterHp0FieldHp_pxpEnumType = false

	// RegisterHp0FieldHppxpEnumHp_pxp_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHppxpEnumHp_pxp_1 RegisterHp0FieldHp_pxpEnumType = true

	RegisterHp0FieldHppxpShift = 8
	RegisterHp0FieldHppxpMask  = 0x100
)

// GetHppxp Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the PXP
func (r *RegisterHp0Type) GetHppxp() RegisterHp0FieldHp_pxpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHppxpMask) != 0
}

// SetHppxp Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the PXP
func (r *RegisterHp0Type) SetHppxp(value RegisterHp0FieldHp_pxpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHppxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHppxpMask)
	}
}

type RegisterHp0FieldL_pxpEnumType bool

const (
	// RegisterHp0FieldLpxpEnumL_pxp_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLpxpEnumL_pxp_0 RegisterHp0FieldL_pxpEnumType = false

	// RegisterHp0FieldLpxpEnumL_pxp_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHp0FieldLpxpEnumL_pxp_1 RegisterHp0FieldL_pxpEnumType = true

	RegisterHp0FieldLpxpShift = 9
	RegisterHp0FieldLpxpMask  = 0x200
)

// GetLpxp Lock bit set by the TZ software for the PXP
func (r *RegisterHp0Type) GetLpxp() RegisterHp0FieldL_pxpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLpxpMask) != 0
}

// SetLpxp Lock bit set by the TZ software for the PXP
func (r *RegisterHp0Type) SetLpxp(value RegisterHp0FieldL_pxpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLpxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLpxpMask)
	}
}

type RegisterHp0FieldHp_dcpEnumType bool

const (
	// RegisterHp0FieldHpdcpEnumHp_dcp_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpdcpEnumHp_dcp_0 RegisterHp0FieldHp_dcpEnumType = false

	// RegisterHp0FieldHpdcpEnumHp_dcp_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpdcpEnumHp_dcp_1 RegisterHp0FieldHp_dcpEnumType = true

	RegisterHp0FieldHpdcpShift = 10
	RegisterHp0FieldHpdcpMask  = 0x400
)

// GetHpdcp Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the DCP
func (r *RegisterHp0Type) GetHpdcp() RegisterHp0FieldHp_dcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHpdcpMask) != 0
}

// SetHpdcp Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the DCP
func (r *RegisterHp0Type) SetHpdcp(value RegisterHp0FieldHp_dcpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHpdcpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHpdcpMask)
	}
}

type RegisterHp0FieldL_dcpEnumType bool

const (
	// RegisterHp0FieldLdcpEnumL_dcp_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLdcpEnumL_dcp_0 RegisterHp0FieldL_dcpEnumType = false

	// RegisterHp0FieldLdcpEnumL_dcp_1 Lock-the adjacent (next lower) bit cannot be written by the software.
	RegisterHp0FieldLdcpEnumL_dcp_1 RegisterHp0FieldL_dcpEnumType = true

	RegisterHp0FieldLdcpShift = 11
	RegisterHp0FieldLdcpMask  = 0x800
)

// GetLdcp Lock bit set by the TZ software for the DCP
func (r *RegisterHp0Type) GetLdcp() RegisterHp0FieldL_dcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLdcpMask) != 0
}

// SetLdcp Lock bit set by the TZ software for the DCP
func (r *RegisterHp0Type) SetLdcp(value RegisterHp0FieldL_dcpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLdcpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLdcpMask)
	}
}

type RegisterHp0FieldHp_enetEnumType bool

const (
	// RegisterHp0FieldHpenetEnumHp_enet_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpenetEnumHp_enet_0 RegisterHp0FieldHp_enetEnumType = false

	// RegisterHp0FieldHpenetEnumHp_enet_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpenetEnumHp_enet_1 RegisterHp0FieldHp_enetEnumType = true

	RegisterHp0FieldHpenetShift = 14
	RegisterHp0FieldHpenetMask  = 0x4000
)

// GetHpenet Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the ENET
func (r *RegisterHp0Type) GetHpenet() RegisterHp0FieldHp_enetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHpenetMask) != 0
}

// SetHpenet Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the ENET
func (r *RegisterHp0Type) SetHpenet(value RegisterHp0FieldHp_enetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHpenetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHpenetMask)
	}
}

type RegisterHp0FieldL_enetEnumType bool

const (
	// RegisterHp0FieldLenetEnumL_enet_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLenetEnumL_enet_0 RegisterHp0FieldL_enetEnumType = false

	// RegisterHp0FieldLenetEnumL_enet_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHp0FieldLenetEnumL_enet_1 RegisterHp0FieldL_enetEnumType = true

	RegisterHp0FieldLenetShift = 15
	RegisterHp0FieldLenetMask  = 0x8000
)

// GetLenet Lock bit set by the TZ software for the ENET
func (r *RegisterHp0Type) GetLenet() RegisterHp0FieldL_enetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLenetMask) != 0
}

// SetLenet Lock bit set by the TZ software for the ENET
func (r *RegisterHp0Type) SetLenet(value RegisterHp0FieldL_enetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLenetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLenetMask)
	}
}

type RegisterHp0FieldHp_usdhc1EnumType bool

const (
	// RegisterHp0FieldHpusdhc1EnumHp_usdhc1_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpusdhc1EnumHp_usdhc1_0 RegisterHp0FieldHp_usdhc1EnumType = false

	// RegisterHp0FieldHpusdhc1EnumHp_usdhc1_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpusdhc1EnumHp_usdhc1_1 RegisterHp0FieldHp_usdhc1EnumType = true

	RegisterHp0FieldHpusdhc1Shift = 16
	RegisterHp0FieldHpusdhc1Mask  = 0x10000
)

// GetHpusdhc1 Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the USDHC1
func (r *RegisterHp0Type) GetHpusdhc1() RegisterHp0FieldHp_usdhc1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHpusdhc1Mask) != 0
}

// SetHpusdhc1 Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the USDHC1
func (r *RegisterHp0Type) SetHpusdhc1(value RegisterHp0FieldHp_usdhc1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHpusdhc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHpusdhc1Mask)
	}
}

type RegisterHp0FieldL_usdhc1EnumType bool

const (
	// RegisterHp0FieldLusdhc1EnumL_usdhc1_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLusdhc1EnumL_usdhc1_0 RegisterHp0FieldL_usdhc1EnumType = false

	// RegisterHp0FieldLusdhc1EnumL_usdhc1_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHp0FieldLusdhc1EnumL_usdhc1_1 RegisterHp0FieldL_usdhc1EnumType = true

	RegisterHp0FieldLusdhc1Shift = 17
	RegisterHp0FieldLusdhc1Mask  = 0x20000
)

// GetLusdhc1 Lock bit set by the TZ software for the USDHC1
func (r *RegisterHp0Type) GetLusdhc1() RegisterHp0FieldL_usdhc1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLusdhc1Mask) != 0
}

// SetLusdhc1 Lock bit set by the TZ software for the USDHC1
func (r *RegisterHp0Type) SetLusdhc1(value RegisterHp0FieldL_usdhc1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLusdhc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLusdhc1Mask)
	}
}

type RegisterHp0FieldHp_usdhc2EnumType bool

const (
	// RegisterHp0FieldHpusdhc2EnumHp_usdhc2_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpusdhc2EnumHp_usdhc2_0 RegisterHp0FieldHp_usdhc2EnumType = false

	// RegisterHp0FieldHpusdhc2EnumHp_usdhc2_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpusdhc2EnumHp_usdhc2_1 RegisterHp0FieldHp_usdhc2EnumType = true

	RegisterHp0FieldHpusdhc2Shift = 18
	RegisterHp0FieldHpusdhc2Mask  = 0x40000
)

// GetHpusdhc2 Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the USDHC2
func (r *RegisterHp0Type) GetHpusdhc2() RegisterHp0FieldHp_usdhc2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHpusdhc2Mask) != 0
}

// SetHpusdhc2 Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the USDHC2
func (r *RegisterHp0Type) SetHpusdhc2(value RegisterHp0FieldHp_usdhc2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHpusdhc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHpusdhc2Mask)
	}
}

type RegisterHp0FieldL_usdhc2EnumType bool

const (
	// RegisterHp0FieldLusdhc2EnumL_usdhc2_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLusdhc2EnumL_usdhc2_0 RegisterHp0FieldL_usdhc2EnumType = false

	// RegisterHp0FieldLusdhc2EnumL_usdhc2_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHp0FieldLusdhc2EnumL_usdhc2_1 RegisterHp0FieldL_usdhc2EnumType = true

	RegisterHp0FieldLusdhc2Shift = 19
	RegisterHp0FieldLusdhc2Mask  = 0x80000
)

// GetLusdhc2 Lock bit set by the TZ software for the USDHC2
func (r *RegisterHp0Type) GetLusdhc2() RegisterHp0FieldL_usdhc2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLusdhc2Mask) != 0
}

// SetLusdhc2 Lock bit set by the TZ software for the USDHC2
func (r *RegisterHp0Type) SetLusdhc2(value RegisterHp0FieldL_usdhc2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLusdhc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLusdhc2Mask)
	}
}

type RegisterHp0FieldHp_tpsmpEnumType bool

const (
	// RegisterHp0FieldHptpsmpEnumHp_tpsmp_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHptpsmpEnumHp_tpsmp_0 RegisterHp0FieldHp_tpsmpEnumType = false

	// RegisterHp0FieldHptpsmpEnumHp_tpsmp_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHptpsmpEnumHp_tpsmp_1 RegisterHp0FieldHp_tpsmpEnumType = true

	RegisterHp0FieldHptpsmpShift = 20
	RegisterHp0FieldHptpsmpMask  = 0x100000
)

// GetHptpsmp Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the TPSMP
func (r *RegisterHp0Type) GetHptpsmp() RegisterHp0FieldHp_tpsmpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHptpsmpMask) != 0
}

// SetHptpsmp Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the TPSMP
func (r *RegisterHp0Type) SetHptpsmp(value RegisterHp0FieldHp_tpsmpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHptpsmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHptpsmpMask)
	}
}

type RegisterHp0FieldL_tpsmpEnumType bool

const (
	// RegisterHp0FieldLtpsmpEnumL_tpsmp_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLtpsmpEnumL_tpsmp_0 RegisterHp0FieldL_tpsmpEnumType = false

	// RegisterHp0FieldLtpsmpEnumL_tpsmp_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHp0FieldLtpsmpEnumL_tpsmp_1 RegisterHp0FieldL_tpsmpEnumType = true

	RegisterHp0FieldLtpsmpShift = 21
	RegisterHp0FieldLtpsmpMask  = 0x200000
)

// GetLtpsmp Lock bit set by the TZ software for the TPSMP
func (r *RegisterHp0Type) GetLtpsmp() RegisterHp0FieldL_tpsmpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLtpsmpMask) != 0
}

// SetLtpsmp Lock bit set by the TZ software for the TPSMP
func (r *RegisterHp0Type) SetLtpsmp(value RegisterHp0FieldL_tpsmpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLtpsmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLtpsmpMask)
	}
}

type RegisterHp0FieldHp_usbEnumType bool

const (
	// RegisterHp0FieldHpusbEnumHp_usb_0 The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpusbEnumHp_usb_0 RegisterHp0FieldHp_usbEnumType = false

	// RegisterHp0FieldHpusbEnumHp_usb_1 The HP register bit is routed to the csu_hprot1 output for the corresponding master.
	RegisterHp0FieldHpusbEnumHp_usb_1 RegisterHp0FieldHp_usbEnumType = true

	RegisterHp0FieldHpusbShift = 22
	RegisterHp0FieldHpusbMask  = 0x400000
)

// GetHpusb Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the USB
func (r *RegisterHp0Type) GetHpusb() RegisterHp0FieldHp_usbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldHpusbMask) != 0
}

// SetHpusb Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the USB
func (r *RegisterHp0Type) SetHpusb(value RegisterHp0FieldHp_usbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldHpusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldHpusbMask)
	}
}

type RegisterHp0FieldL_usbEnumType bool

const (
	// RegisterHp0FieldLusbEnumL_usb_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHp0FieldLusbEnumL_usb_0 RegisterHp0FieldL_usbEnumType = false

	// RegisterHp0FieldLusbEnumL_usb_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHp0FieldLusbEnumL_usb_1 RegisterHp0FieldL_usbEnumType = true

	RegisterHp0FieldLusbShift = 23
	RegisterHp0FieldLusbMask  = 0x800000
)

// GetLusb Lock bit set by the TZ software for the USB
func (r *RegisterHp0Type) GetLusb() RegisterHp0FieldL_usbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHp0FieldLusbMask) != 0
}

// SetLusb Lock bit set by the TZ software for the USB
func (r *RegisterHp0Type) SetLusb(value RegisterHp0FieldL_usbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHp0FieldLusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHp0FieldLusbMask)
	}
}

// RegisterSaType Secure access register
type RegisterSaType uint32

func (r *RegisterSaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSaFieldNsa_dmaEnumType bool

const (
	// RegisterSaFieldNsadmaEnumNsa_dma_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsadmaEnumNsa_dma_0 RegisterSaFieldNsa_dmaEnumType = false

	// RegisterSaFieldNsadmaEnumNsa_dma_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsadmaEnumNsa_dma_1 RegisterSaFieldNsa_dmaEnumType = true

	RegisterSaFieldNsadmaShift = 2
	RegisterSaFieldNsadmaMask  = 0x4
)

// GetNsadma Non-secure access policy indicator bit
func (r *RegisterSaType) GetNsadma() RegisterSaFieldNsa_dmaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsadmaMask) != 0
}

// SetNsadma Non-secure access policy indicator bit
func (r *RegisterSaType) SetNsadma(value RegisterSaFieldNsa_dmaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsadmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsadmaMask)
	}
}

type RegisterSaFieldL_dmaEnumType bool

const (
	// RegisterSaFieldLdmaEnumL_dma_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLdmaEnumL_dma_0 RegisterSaFieldL_dmaEnumType = false

	// RegisterSaFieldLdmaEnumL_dma_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLdmaEnumL_dma_1 RegisterSaFieldL_dmaEnumType = true

	RegisterSaFieldLdmaShift = 3
	RegisterSaFieldLdmaMask  = 0x8
)

// GetLdma Lock bit set by the TZ software for the eDMA
func (r *RegisterSaType) GetLdma() RegisterSaFieldL_dmaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLdmaMask) != 0
}

// SetLdma Lock bit set by the TZ software for the eDMA
func (r *RegisterSaType) SetLdma(value RegisterSaFieldL_dmaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLdmaMask)
	}
}

type RegisterSaFieldNsa_lcdifEnumType bool

const (
	// RegisterSaFieldNsalcdifEnumNsa_lcdif_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsalcdifEnumNsa_lcdif_0 RegisterSaFieldNsa_lcdifEnumType = false

	// RegisterSaFieldNsalcdifEnumNsa_lcdif_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsalcdifEnumNsa_lcdif_1 RegisterSaFieldNsa_lcdifEnumType = true

	RegisterSaFieldNsalcdifShift = 4
	RegisterSaFieldNsalcdifMask  = 0x10
)

// GetNsalcdif Non-secure access policy indicator bit
func (r *RegisterSaType) GetNsalcdif() RegisterSaFieldNsa_lcdifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsalcdifMask) != 0
}

// SetNsalcdif Non-secure access policy indicator bit
func (r *RegisterSaType) SetNsalcdif(value RegisterSaFieldNsa_lcdifEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsalcdifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsalcdifMask)
	}
}

type RegisterSaFieldL_lcdifEnumType bool

const (
	// RegisterSaFieldLlcdifEnumL_lcdif_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLlcdifEnumL_lcdif_0 RegisterSaFieldL_lcdifEnumType = false

	// RegisterSaFieldLlcdifEnumL_lcdif_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLlcdifEnumL_lcdif_1 RegisterSaFieldL_lcdifEnumType = true

	RegisterSaFieldLlcdifShift = 5
	RegisterSaFieldLlcdifMask  = 0x20
)

// GetLlcdif Lock bit set by the TZ software for the LCDIF
func (r *RegisterSaType) GetLlcdif() RegisterSaFieldL_lcdifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLlcdifMask) != 0
}

// SetLlcdif Lock bit set by the TZ software for the LCDIF
func (r *RegisterSaType) SetLlcdif(value RegisterSaFieldL_lcdifEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLlcdifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLlcdifMask)
	}
}

type RegisterSaFieldNsa_csiEnumType bool

const (
	// RegisterSaFieldNsacsiEnumNsa_csi_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsacsiEnumNsa_csi_0 RegisterSaFieldNsa_csiEnumType = false

	// RegisterSaFieldNsacsiEnumNsa_csi_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsacsiEnumNsa_csi_1 RegisterSaFieldNsa_csiEnumType = true

	RegisterSaFieldNsacsiShift = 6
	RegisterSaFieldNsacsiMask  = 0x40
)

// GetNsacsi Non-secure access policy indicator bit
func (r *RegisterSaType) GetNsacsi() RegisterSaFieldNsa_csiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsacsiMask) != 0
}

// SetNsacsi Non-secure access policy indicator bit
func (r *RegisterSaType) SetNsacsi(value RegisterSaFieldNsa_csiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsacsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsacsiMask)
	}
}

type RegisterSaFieldL_csiEnumType bool

const (
	// RegisterSaFieldLcsiEnumL_csi_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLcsiEnumL_csi_0 RegisterSaFieldL_csiEnumType = false

	// RegisterSaFieldLcsiEnumL_csi_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLcsiEnumL_csi_1 RegisterSaFieldL_csiEnumType = true

	RegisterSaFieldLcsiShift = 7
	RegisterSaFieldLcsiMask  = 0x80
)

// GetLcsi Lock bit set by the TZ software for the CSI
func (r *RegisterSaType) GetLcsi() RegisterSaFieldL_csiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLcsiMask) != 0
}

// SetLcsi Lock bit set by the TZ software for the CSI
func (r *RegisterSaType) SetLcsi(value RegisterSaFieldL_csiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLcsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLcsiMask)
	}
}

type RegisterSaFieldNsa_pxpEnumType bool

const (
	// RegisterSaFieldNsapxpEnumNsa_pxp_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsapxpEnumNsa_pxp_0 RegisterSaFieldNsa_pxpEnumType = false

	// RegisterSaFieldNsapxpEnumNsa_pxp_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsapxpEnumNsa_pxp_1 RegisterSaFieldNsa_pxpEnumType = true

	RegisterSaFieldNsapxpShift = 8
	RegisterSaFieldNsapxpMask  = 0x100
)

// GetNsapxp Non-Secure Access Policy indicator bit
func (r *RegisterSaType) GetNsapxp() RegisterSaFieldNsa_pxpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsapxpMask) != 0
}

// SetNsapxp Non-Secure Access Policy indicator bit
func (r *RegisterSaType) SetNsapxp(value RegisterSaFieldNsa_pxpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsapxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsapxpMask)
	}
}

type RegisterSaFieldL_pxpEnumType bool

const (
	// RegisterSaFieldLpxpEnumL_pxp_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLpxpEnumL_pxp_0 RegisterSaFieldL_pxpEnumType = false

	// RegisterSaFieldLpxpEnumL_pxp_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLpxpEnumL_pxp_1 RegisterSaFieldL_pxpEnumType = true

	RegisterSaFieldLpxpShift = 9
	RegisterSaFieldLpxpMask  = 0x200
)

// GetLpxp Lock bit set by the TZ software for the PXP
func (r *RegisterSaType) GetLpxp() RegisterSaFieldL_pxpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLpxpMask) != 0
}

// SetLpxp Lock bit set by the TZ software for the PXP
func (r *RegisterSaType) SetLpxp(value RegisterSaFieldL_pxpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLpxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLpxpMask)
	}
}

type RegisterSaFieldNsa_dcpEnumType bool

const (
	// RegisterSaFieldNsadcpEnumNsa_dcp_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsadcpEnumNsa_dcp_0 RegisterSaFieldNsa_dcpEnumType = false

	// RegisterSaFieldNsadcpEnumNsa_dcp_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsadcpEnumNsa_dcp_1 RegisterSaFieldNsa_dcpEnumType = true

	RegisterSaFieldNsadcpShift = 10
	RegisterSaFieldNsadcpMask  = 0x400
)

// GetNsadcp Non-secure access policy indicator bit
func (r *RegisterSaType) GetNsadcp() RegisterSaFieldNsa_dcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsadcpMask) != 0
}

// SetNsadcp Non-secure access policy indicator bit
func (r *RegisterSaType) SetNsadcp(value RegisterSaFieldNsa_dcpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsadcpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsadcpMask)
	}
}

type RegisterSaFieldL_dcpEnumType bool

const (
	// RegisterSaFieldLdcpEnumL_dcp_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLdcpEnumL_dcp_0 RegisterSaFieldL_dcpEnumType = false

	// RegisterSaFieldLdcpEnumL_dcp_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLdcpEnumL_dcp_1 RegisterSaFieldL_dcpEnumType = true

	RegisterSaFieldLdcpShift = 11
	RegisterSaFieldLdcpMask  = 0x800
)

// GetLdcp Lock bit set by the TZ software for the DCP
func (r *RegisterSaType) GetLdcp() RegisterSaFieldL_dcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLdcpMask) != 0
}

// SetLdcp Lock bit set by the TZ software for the DCP
func (r *RegisterSaType) SetLdcp(value RegisterSaFieldL_dcpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLdcpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLdcpMask)
	}
}

type RegisterSaFieldNsa_enetEnumType bool

const (
	// RegisterSaFieldNsaenetEnumNsa_enet_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsaenetEnumNsa_enet_0 RegisterSaFieldNsa_enetEnumType = false

	// RegisterSaFieldNsaenetEnumNsa_enet_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsaenetEnumNsa_enet_1 RegisterSaFieldNsa_enetEnumType = true

	RegisterSaFieldNsaenetShift = 14
	RegisterSaFieldNsaenetMask  = 0x4000
)

// GetNsaenet Non-secure access policy indicator bit
func (r *RegisterSaType) GetNsaenet() RegisterSaFieldNsa_enetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsaenetMask) != 0
}

// SetNsaenet Non-secure access policy indicator bit
func (r *RegisterSaType) SetNsaenet(value RegisterSaFieldNsa_enetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsaenetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsaenetMask)
	}
}

type RegisterSaFieldL_enetEnumType bool

const (
	// RegisterSaFieldLenetEnumL_enet_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLenetEnumL_enet_0 RegisterSaFieldL_enetEnumType = false

	// RegisterSaFieldLenetEnumL_enet_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLenetEnumL_enet_1 RegisterSaFieldL_enetEnumType = true

	RegisterSaFieldLenetShift = 15
	RegisterSaFieldLenetMask  = 0x8000
)

// GetLenet Lock bit set by the TZ software for the ENET1 and ENET2
func (r *RegisterSaType) GetLenet() RegisterSaFieldL_enetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLenetMask) != 0
}

// SetLenet Lock bit set by the TZ software for the ENET1 and ENET2
func (r *RegisterSaType) SetLenet(value RegisterSaFieldL_enetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLenetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLenetMask)
	}
}

type RegisterSaFieldNsa_usdhc1EnumType bool

const (
	// RegisterSaFieldNsausdhc1EnumNsa_usdhc1_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsausdhc1EnumNsa_usdhc1_0 RegisterSaFieldNsa_usdhc1EnumType = false

	// RegisterSaFieldNsausdhc1EnumNsa_usdhc1_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsausdhc1EnumNsa_usdhc1_1 RegisterSaFieldNsa_usdhc1EnumType = true

	RegisterSaFieldNsausdhc1Shift = 16
	RegisterSaFieldNsausdhc1Mask  = 0x10000
)

// GetNsausdhc1 Non-secure access policy indicator bit
func (r *RegisterSaType) GetNsausdhc1() RegisterSaFieldNsa_usdhc1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsausdhc1Mask) != 0
}

// SetNsausdhc1 Non-secure access policy indicator bit
func (r *RegisterSaType) SetNsausdhc1(value RegisterSaFieldNsa_usdhc1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsausdhc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsausdhc1Mask)
	}
}

type RegisterSaFieldL_usdhc1EnumType bool

const (
	// RegisterSaFieldLusdhc1EnumL_usdhc1_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLusdhc1EnumL_usdhc1_0 RegisterSaFieldL_usdhc1EnumType = false

	// RegisterSaFieldLusdhc1EnumL_usdhc1_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLusdhc1EnumL_usdhc1_1 RegisterSaFieldL_usdhc1EnumType = true

	RegisterSaFieldLusdhc1Shift = 17
	RegisterSaFieldLusdhc1Mask  = 0x20000
)

// GetLusdhc1 Lock bit set by the TZ software for the USDHC1
func (r *RegisterSaType) GetLusdhc1() RegisterSaFieldL_usdhc1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLusdhc1Mask) != 0
}

// SetLusdhc1 Lock bit set by the TZ software for the USDHC1
func (r *RegisterSaType) SetLusdhc1(value RegisterSaFieldL_usdhc1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLusdhc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLusdhc1Mask)
	}
}

type RegisterSaFieldNsa_usdhc2EnumType bool

const (
	// RegisterSaFieldNsausdhc2EnumNsa_usdhc2_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsausdhc2EnumNsa_usdhc2_0 RegisterSaFieldNsa_usdhc2EnumType = false

	// RegisterSaFieldNsausdhc2EnumNsa_usdhc2_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsausdhc2EnumNsa_usdhc2_1 RegisterSaFieldNsa_usdhc2EnumType = true

	RegisterSaFieldNsausdhc2Shift = 18
	RegisterSaFieldNsausdhc2Mask  = 0x40000
)

// GetNsausdhc2 Non-secure access policy indicator bit
func (r *RegisterSaType) GetNsausdhc2() RegisterSaFieldNsa_usdhc2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsausdhc2Mask) != 0
}

// SetNsausdhc2 Non-secure access policy indicator bit
func (r *RegisterSaType) SetNsausdhc2(value RegisterSaFieldNsa_usdhc2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsausdhc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsausdhc2Mask)
	}
}

type RegisterSaFieldL_usdhc2EnumType bool

const (
	// RegisterSaFieldLusdhc2EnumL_usdhc2_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLusdhc2EnumL_usdhc2_0 RegisterSaFieldL_usdhc2EnumType = false

	// RegisterSaFieldLusdhc2EnumL_usdhc2_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLusdhc2EnumL_usdhc2_1 RegisterSaFieldL_usdhc2EnumType = true

	RegisterSaFieldLusdhc2Shift = 19
	RegisterSaFieldLusdhc2Mask  = 0x80000
)

// GetLusdhc2 Lock bit set by the TZ software for the USDHC2
func (r *RegisterSaType) GetLusdhc2() RegisterSaFieldL_usdhc2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLusdhc2Mask) != 0
}

// SetLusdhc2 Lock bit set by the TZ software for the USDHC2
func (r *RegisterSaType) SetLusdhc2(value RegisterSaFieldL_usdhc2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLusdhc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLusdhc2Mask)
	}
}

type RegisterSaFieldNsa_tpsmpEnumType bool

const (
	// RegisterSaFieldNsatpsmpEnumNsa_tpsmp_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsatpsmpEnumNsa_tpsmp_0 RegisterSaFieldNsa_tpsmpEnumType = false

	// RegisterSaFieldNsatpsmpEnumNsa_tpsmp_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsatpsmpEnumNsa_tpsmp_1 RegisterSaFieldNsa_tpsmpEnumType = true

	RegisterSaFieldNsatpsmpShift = 20
	RegisterSaFieldNsatpsmpMask  = 0x100000
)

// GetNsatpsmp Non-secure access policy indicator bit
func (r *RegisterSaType) GetNsatpsmp() RegisterSaFieldNsa_tpsmpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsatpsmpMask) != 0
}

// SetNsatpsmp Non-secure access policy indicator bit
func (r *RegisterSaType) SetNsatpsmp(value RegisterSaFieldNsa_tpsmpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsatpsmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsatpsmpMask)
	}
}

type RegisterSaFieldL_tpsmpEnumType bool

const (
	// RegisterSaFieldLtpsmpEnumL_tpsmp_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLtpsmpEnumL_tpsmp_0 RegisterSaFieldL_tpsmpEnumType = false

	// RegisterSaFieldLtpsmpEnumL_tpsmp_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLtpsmpEnumL_tpsmp_1 RegisterSaFieldL_tpsmpEnumType = true

	RegisterSaFieldLtpsmpShift = 21
	RegisterSaFieldLtpsmpMask  = 0x200000
)

// GetLtpsmp Lock bit set by the TZ software for the TPSMP
func (r *RegisterSaType) GetLtpsmp() RegisterSaFieldL_tpsmpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLtpsmpMask) != 0
}

// SetLtpsmp Lock bit set by the TZ software for the TPSMP
func (r *RegisterSaType) SetLtpsmp(value RegisterSaFieldL_tpsmpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLtpsmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLtpsmpMask)
	}
}

type RegisterSaFieldNsa_usbEnumType bool

const (
	// RegisterSaFieldNsausbEnumNsa_usb_0 Secure access for the corresponding type-1 master
	RegisterSaFieldNsausbEnumNsa_usb_0 RegisterSaFieldNsa_usbEnumType = false

	// RegisterSaFieldNsausbEnumNsa_usb_1 Non-secure access for the corresponding type-1 master
	RegisterSaFieldNsausbEnumNsa_usb_1 RegisterSaFieldNsa_usbEnumType = true

	RegisterSaFieldNsausbShift = 22
	RegisterSaFieldNsausbMask  = 0x400000
)

// GetNsausb Non-secure access policy indicator bit
func (r *RegisterSaType) GetNsausb() RegisterSaFieldNsa_usbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldNsausbMask) != 0
}

// SetNsausb Non-secure access policy indicator bit
func (r *RegisterSaType) SetNsausb(value RegisterSaFieldNsa_usbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldNsausbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldNsausbMask)
	}
}

type RegisterSaFieldL_usbEnumType bool

const (
	// RegisterSaFieldLusbEnumL_usb_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterSaFieldLusbEnumL_usb_0 RegisterSaFieldL_usbEnumType = false

	// RegisterSaFieldLusbEnumL_usb_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterSaFieldLusbEnumL_usb_1 RegisterSaFieldL_usbEnumType = true

	RegisterSaFieldLusbShift = 23
	RegisterSaFieldLusbMask  = 0x800000
)

// GetLusb Lock bit set by the TZ software for the USB
func (r *RegisterSaType) GetLusb() RegisterSaFieldL_usbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaFieldLusbMask) != 0
}

// SetLusb Lock bit set by the TZ software for the USB
func (r *RegisterSaType) SetLusb(value RegisterSaFieldL_usbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaFieldLusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaFieldLusbMask)
	}
}

// RegisterHpcontrol0Type HPCONTROL0 register
type RegisterHpcontrol0Type uint32

func (r *RegisterHpcontrol0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpcontrol0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHpcontrol0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHpcontrol0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHpcontrol0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHpcontrol0FieldHpc_dmaEnumType bool

const (
	// RegisterHpcontrol0FieldHpcdmaEnumHpc_dma_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpcdmaEnumHpc_dma_0 RegisterHpcontrol0FieldHpc_dmaEnumType = false

	// RegisterHpcontrol0FieldHpcdmaEnumHpc_dma_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpcdmaEnumHpc_dma_1 RegisterHpcontrol0FieldHpc_dmaEnumType = true

	RegisterHpcontrol0FieldHpcdmaShift = 2
	RegisterHpcontrol0FieldHpcdmaMask  = 0x4
)

// GetHpcdma Indicates the privilege/user mode for the eDMA
func (r *RegisterHpcontrol0Type) GetHpcdma() RegisterHpcontrol0FieldHpc_dmaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpcdmaMask) != 0
}

// SetHpcdma Indicates the privilege/user mode for the eDMA
func (r *RegisterHpcontrol0Type) SetHpcdma(value RegisterHpcontrol0FieldHpc_dmaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpcdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpcdmaMask)
	}
}

type RegisterHpcontrol0FieldL_dmaEnumType bool

const (
	// RegisterHpcontrol0FieldLdmaEnumL_dma_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLdmaEnumL_dma_0 RegisterHpcontrol0FieldL_dmaEnumType = false

	// RegisterHpcontrol0FieldLdmaEnumL_dma_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLdmaEnumL_dma_1 RegisterHpcontrol0FieldL_dmaEnumType = true

	RegisterHpcontrol0FieldLdmaShift = 3
	RegisterHpcontrol0FieldLdmaMask  = 0x8
)

// GetLdma Lock bit set by the TZ software for the eDMA
func (r *RegisterHpcontrol0Type) GetLdma() RegisterHpcontrol0FieldL_dmaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLdmaMask) != 0
}

// SetLdma Lock bit set by the TZ software for the eDMA
func (r *RegisterHpcontrol0Type) SetLdma(value RegisterHpcontrol0FieldL_dmaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLdmaMask)
	}
}

type RegisterHpcontrol0FieldHpc_lcdifEnumType bool

const (
	// RegisterHpcontrol0FieldHpclcdifEnumHpc_lcdif_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpclcdifEnumHpc_lcdif_0 RegisterHpcontrol0FieldHpc_lcdifEnumType = false

	// RegisterHpcontrol0FieldHpclcdifEnumHpc_lcdif_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpclcdifEnumHpc_lcdif_1 RegisterHpcontrol0FieldHpc_lcdifEnumType = true

	RegisterHpcontrol0FieldHpclcdifShift = 4
	RegisterHpcontrol0FieldHpclcdifMask  = 0x10
)

// GetHpclcdif Indicates the privilege/user mode for the LCDIF
func (r *RegisterHpcontrol0Type) GetHpclcdif() RegisterHpcontrol0FieldHpc_lcdifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpclcdifMask) != 0
}

// SetHpclcdif Indicates the privilege/user mode for the LCDIF
func (r *RegisterHpcontrol0Type) SetHpclcdif(value RegisterHpcontrol0FieldHpc_lcdifEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpclcdifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpclcdifMask)
	}
}

type RegisterHpcontrol0FieldL_lcdifEnumType bool

const (
	// RegisterHpcontrol0FieldLlcdifEnumL_lcdif_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLlcdifEnumL_lcdif_0 RegisterHpcontrol0FieldL_lcdifEnumType = false

	// RegisterHpcontrol0FieldLlcdifEnumL_lcdif_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLlcdifEnumL_lcdif_1 RegisterHpcontrol0FieldL_lcdifEnumType = true

	RegisterHpcontrol0FieldLlcdifShift = 5
	RegisterHpcontrol0FieldLlcdifMask  = 0x20
)

// GetLlcdif Lock bit set by the TZ software for the LCDIF
func (r *RegisterHpcontrol0Type) GetLlcdif() RegisterHpcontrol0FieldL_lcdifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLlcdifMask) != 0
}

// SetLlcdif Lock bit set by the TZ software for the LCDIF
func (r *RegisterHpcontrol0Type) SetLlcdif(value RegisterHpcontrol0FieldL_lcdifEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLlcdifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLlcdifMask)
	}
}

type RegisterHpcontrol0FieldHpc_csiEnumType bool

const (
	// RegisterHpcontrol0FieldHpccsiEnumHpc_csi_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpccsiEnumHpc_csi_0 RegisterHpcontrol0FieldHpc_csiEnumType = false

	// RegisterHpcontrol0FieldHpccsiEnumHpc_csi_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpccsiEnumHpc_csi_1 RegisterHpcontrol0FieldHpc_csiEnumType = true

	RegisterHpcontrol0FieldHpccsiShift = 6
	RegisterHpcontrol0FieldHpccsiMask  = 0x40
)

// GetHpccsi Indicates the privilege/user mode for the CSI
func (r *RegisterHpcontrol0Type) GetHpccsi() RegisterHpcontrol0FieldHpc_csiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpccsiMask) != 0
}

// SetHpccsi Indicates the privilege/user mode for the CSI
func (r *RegisterHpcontrol0Type) SetHpccsi(value RegisterHpcontrol0FieldHpc_csiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpccsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpccsiMask)
	}
}

type RegisterHpcontrol0FieldL_csiEnumType bool

const (
	// RegisterHpcontrol0FieldLcsiEnumL_csi_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLcsiEnumL_csi_0 RegisterHpcontrol0FieldL_csiEnumType = false

	// RegisterHpcontrol0FieldLcsiEnumL_csi_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLcsiEnumL_csi_1 RegisterHpcontrol0FieldL_csiEnumType = true

	RegisterHpcontrol0FieldLcsiShift = 7
	RegisterHpcontrol0FieldLcsiMask  = 0x80
)

// GetLcsi Lock bit set by the TZ software for the CSI
func (r *RegisterHpcontrol0Type) GetLcsi() RegisterHpcontrol0FieldL_csiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLcsiMask) != 0
}

// SetLcsi Lock bit set by the TZ software for the CSI
func (r *RegisterHpcontrol0Type) SetLcsi(value RegisterHpcontrol0FieldL_csiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLcsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLcsiMask)
	}
}

type RegisterHpcontrol0FieldHpc_pxpEnumType bool

const (
	// RegisterHpcontrol0FieldHpcpxpEnumHpc_pxp_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpcpxpEnumHpc_pxp_0 RegisterHpcontrol0FieldHpc_pxpEnumType = false

	// RegisterHpcontrol0FieldHpcpxpEnumHpc_pxp_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpcpxpEnumHpc_pxp_1 RegisterHpcontrol0FieldHpc_pxpEnumType = true

	RegisterHpcontrol0FieldHpcpxpShift = 8
	RegisterHpcontrol0FieldHpcpxpMask  = 0x100
)

// GetHpcpxp Indicates the privilege/user mode for the PXP
func (r *RegisterHpcontrol0Type) GetHpcpxp() RegisterHpcontrol0FieldHpc_pxpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpcpxpMask) != 0
}

// SetHpcpxp Indicates the privilege/user mode for the PXP
func (r *RegisterHpcontrol0Type) SetHpcpxp(value RegisterHpcontrol0FieldHpc_pxpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpcpxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpcpxpMask)
	}
}

type RegisterHpcontrol0FieldL_pxpEnumType bool

const (
	// RegisterHpcontrol0FieldLpxpEnumL_pxp_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLpxpEnumL_pxp_0 RegisterHpcontrol0FieldL_pxpEnumType = false

	// RegisterHpcontrol0FieldLpxpEnumL_pxp_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLpxpEnumL_pxp_1 RegisterHpcontrol0FieldL_pxpEnumType = true

	RegisterHpcontrol0FieldLpxpShift = 9
	RegisterHpcontrol0FieldLpxpMask  = 0x200
)

// GetLpxp Lock bit set by the TZ software for the PXP
func (r *RegisterHpcontrol0Type) GetLpxp() RegisterHpcontrol0FieldL_pxpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLpxpMask) != 0
}

// SetLpxp Lock bit set by the TZ software for the PXP
func (r *RegisterHpcontrol0Type) SetLpxp(value RegisterHpcontrol0FieldL_pxpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLpxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLpxpMask)
	}
}

type RegisterHpcontrol0FieldHpc_dcpEnumType bool

const (
	// RegisterHpcontrol0FieldHpcdcpEnumHpc_dcp_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpcdcpEnumHpc_dcp_0 RegisterHpcontrol0FieldHpc_dcpEnumType = false

	// RegisterHpcontrol0FieldHpcdcpEnumHpc_dcp_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpcdcpEnumHpc_dcp_1 RegisterHpcontrol0FieldHpc_dcpEnumType = true

	RegisterHpcontrol0FieldHpcdcpShift = 10
	RegisterHpcontrol0FieldHpcdcpMask  = 0x400
)

// GetHpcdcp Indicates the privilege/user mode for the DCP
func (r *RegisterHpcontrol0Type) GetHpcdcp() RegisterHpcontrol0FieldHpc_dcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpcdcpMask) != 0
}

// SetHpcdcp Indicates the privilege/user mode for the DCP
func (r *RegisterHpcontrol0Type) SetHpcdcp(value RegisterHpcontrol0FieldHpc_dcpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpcdcpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpcdcpMask)
	}
}

type RegisterHpcontrol0FieldL_dcpEnumType bool

const (
	// RegisterHpcontrol0FieldLdcpEnumL_dcp_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLdcpEnumL_dcp_0 RegisterHpcontrol0FieldL_dcpEnumType = false

	// RegisterHpcontrol0FieldLdcpEnumL_dcp_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLdcpEnumL_dcp_1 RegisterHpcontrol0FieldL_dcpEnumType = true

	RegisterHpcontrol0FieldLdcpShift = 11
	RegisterHpcontrol0FieldLdcpMask  = 0x800
)

// GetLdcp Lock bit set by the TZ software for the DCP
func (r *RegisterHpcontrol0Type) GetLdcp() RegisterHpcontrol0FieldL_dcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLdcpMask) != 0
}

// SetLdcp Lock bit set by the TZ software for the DCP
func (r *RegisterHpcontrol0Type) SetLdcp(value RegisterHpcontrol0FieldL_dcpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLdcpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLdcpMask)
	}
}

type RegisterHpcontrol0FieldHpc_enetEnumType bool

const (
	// RegisterHpcontrol0FieldHpcenetEnumHpc_enet_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpcenetEnumHpc_enet_0 RegisterHpcontrol0FieldHpc_enetEnumType = false

	// RegisterHpcontrol0FieldHpcenetEnumHpc_enet_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpcenetEnumHpc_enet_1 RegisterHpcontrol0FieldHpc_enetEnumType = true

	RegisterHpcontrol0FieldHpcenetShift = 14
	RegisterHpcontrol0FieldHpcenetMask  = 0x4000
)

// GetHpcenet Indicates the privilege/user mode for the ENET
func (r *RegisterHpcontrol0Type) GetHpcenet() RegisterHpcontrol0FieldHpc_enetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpcenetMask) != 0
}

// SetHpcenet Indicates the privilege/user mode for the ENET
func (r *RegisterHpcontrol0Type) SetHpcenet(value RegisterHpcontrol0FieldHpc_enetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpcenetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpcenetMask)
	}
}

type RegisterHpcontrol0FieldL_enetEnumType bool

const (
	// RegisterHpcontrol0FieldLenetEnumL_enet_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLenetEnumL_enet_0 RegisterHpcontrol0FieldL_enetEnumType = false

	// RegisterHpcontrol0FieldLenetEnumL_enet_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLenetEnumL_enet_1 RegisterHpcontrol0FieldL_enetEnumType = true

	RegisterHpcontrol0FieldLenetShift = 15
	RegisterHpcontrol0FieldLenetMask  = 0x8000
)

// GetLenet Lock bit set by the TZ software for the ENET
func (r *RegisterHpcontrol0Type) GetLenet() RegisterHpcontrol0FieldL_enetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLenetMask) != 0
}

// SetLenet Lock bit set by the TZ software for the ENET
func (r *RegisterHpcontrol0Type) SetLenet(value RegisterHpcontrol0FieldL_enetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLenetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLenetMask)
	}
}

type RegisterHpcontrol0FieldHpc_usdhc1EnumType bool

const (
	// RegisterHpcontrol0FieldHpcusdhc1EnumHpc_usdhc1_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpcusdhc1EnumHpc_usdhc1_0 RegisterHpcontrol0FieldHpc_usdhc1EnumType = false

	// RegisterHpcontrol0FieldHpcusdhc1EnumHpc_usdhc1_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpcusdhc1EnumHpc_usdhc1_1 RegisterHpcontrol0FieldHpc_usdhc1EnumType = true

	RegisterHpcontrol0FieldHpcusdhc1Shift = 16
	RegisterHpcontrol0FieldHpcusdhc1Mask  = 0x10000
)

// GetHpcusdhc1 Indicates the privilege/user mode for the USDHC1
func (r *RegisterHpcontrol0Type) GetHpcusdhc1() RegisterHpcontrol0FieldHpc_usdhc1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpcusdhc1Mask) != 0
}

// SetHpcusdhc1 Indicates the privilege/user mode for the USDHC1
func (r *RegisterHpcontrol0Type) SetHpcusdhc1(value RegisterHpcontrol0FieldHpc_usdhc1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpcusdhc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpcusdhc1Mask)
	}
}

type RegisterHpcontrol0FieldL_usdhc1EnumType bool

const (
	// RegisterHpcontrol0FieldLusdhc1EnumL_usdhc1_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLusdhc1EnumL_usdhc1_0 RegisterHpcontrol0FieldL_usdhc1EnumType = false

	// RegisterHpcontrol0FieldLusdhc1EnumL_usdhc1_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLusdhc1EnumL_usdhc1_1 RegisterHpcontrol0FieldL_usdhc1EnumType = true

	RegisterHpcontrol0FieldLusdhc1Shift = 17
	RegisterHpcontrol0FieldLusdhc1Mask  = 0x20000
)

// GetLusdhc1 Lock bit set by the TZ software for the USDHC1
func (r *RegisterHpcontrol0Type) GetLusdhc1() RegisterHpcontrol0FieldL_usdhc1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLusdhc1Mask) != 0
}

// SetLusdhc1 Lock bit set by the TZ software for the USDHC1
func (r *RegisterHpcontrol0Type) SetLusdhc1(value RegisterHpcontrol0FieldL_usdhc1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLusdhc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLusdhc1Mask)
	}
}

type RegisterHpcontrol0FieldHpc_usdhc2EnumType bool

const (
	// RegisterHpcontrol0FieldHpcusdhc2EnumHpc_usdhc2_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpcusdhc2EnumHpc_usdhc2_0 RegisterHpcontrol0FieldHpc_usdhc2EnumType = false

	// RegisterHpcontrol0FieldHpcusdhc2EnumHpc_usdhc2_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpcusdhc2EnumHpc_usdhc2_1 RegisterHpcontrol0FieldHpc_usdhc2EnumType = true

	RegisterHpcontrol0FieldHpcusdhc2Shift = 18
	RegisterHpcontrol0FieldHpcusdhc2Mask  = 0x40000
)

// GetHpcusdhc2 Indicates the privilege/user mode for the USDHC2
func (r *RegisterHpcontrol0Type) GetHpcusdhc2() RegisterHpcontrol0FieldHpc_usdhc2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpcusdhc2Mask) != 0
}

// SetHpcusdhc2 Indicates the privilege/user mode for the USDHC2
func (r *RegisterHpcontrol0Type) SetHpcusdhc2(value RegisterHpcontrol0FieldHpc_usdhc2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpcusdhc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpcusdhc2Mask)
	}
}

type RegisterHpcontrol0FieldL_usdhc2EnumType bool

const (
	// RegisterHpcontrol0FieldLusdhc2EnumL_usdhc2_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLusdhc2EnumL_usdhc2_0 RegisterHpcontrol0FieldL_usdhc2EnumType = false

	// RegisterHpcontrol0FieldLusdhc2EnumL_usdhc2_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLusdhc2EnumL_usdhc2_1 RegisterHpcontrol0FieldL_usdhc2EnumType = true

	RegisterHpcontrol0FieldLusdhc2Shift = 19
	RegisterHpcontrol0FieldLusdhc2Mask  = 0x80000
)

// GetLusdhc2 Lock bit set by the TZ software for the USDHC2.
func (r *RegisterHpcontrol0Type) GetLusdhc2() RegisterHpcontrol0FieldL_usdhc2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLusdhc2Mask) != 0
}

// SetLusdhc2 Lock bit set by the TZ software for the USDHC2.
func (r *RegisterHpcontrol0Type) SetLusdhc2(value RegisterHpcontrol0FieldL_usdhc2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLusdhc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLusdhc2Mask)
	}
}

type RegisterHpcontrol0FieldHpc_tpsmpEnumType bool

const (
	// RegisterHpcontrol0FieldHpctpsmpEnumHpc_tpsmp_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpctpsmpEnumHpc_tpsmp_0 RegisterHpcontrol0FieldHpc_tpsmpEnumType = false

	// RegisterHpcontrol0FieldHpctpsmpEnumHpc_tpsmp_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpctpsmpEnumHpc_tpsmp_1 RegisterHpcontrol0FieldHpc_tpsmpEnumType = true

	RegisterHpcontrol0FieldHpctpsmpShift = 20
	RegisterHpcontrol0FieldHpctpsmpMask  = 0x100000
)

// GetHpctpsmp Indicates the privilege/user mode for the TPSMP
func (r *RegisterHpcontrol0Type) GetHpctpsmp() RegisterHpcontrol0FieldHpc_tpsmpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpctpsmpMask) != 0
}

// SetHpctpsmp Indicates the privilege/user mode for the TPSMP
func (r *RegisterHpcontrol0Type) SetHpctpsmp(value RegisterHpcontrol0FieldHpc_tpsmpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpctpsmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpctpsmpMask)
	}
}

type RegisterHpcontrol0FieldL_tpsmpEnumType bool

const (
	// RegisterHpcontrol0FieldLtpsmpEnumL_tpsmp_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLtpsmpEnumL_tpsmp_0 RegisterHpcontrol0FieldL_tpsmpEnumType = false

	// RegisterHpcontrol0FieldLtpsmpEnumL_tpsmp_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLtpsmpEnumL_tpsmp_1 RegisterHpcontrol0FieldL_tpsmpEnumType = true

	RegisterHpcontrol0FieldLtpsmpShift = 21
	RegisterHpcontrol0FieldLtpsmpMask  = 0x200000
)

// GetLtpsmp Lock bit set by the TZ software for the TPSMP.
func (r *RegisterHpcontrol0Type) GetLtpsmp() RegisterHpcontrol0FieldL_tpsmpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLtpsmpMask) != 0
}

// SetLtpsmp Lock bit set by the TZ software for the TPSMP.
func (r *RegisterHpcontrol0Type) SetLtpsmp(value RegisterHpcontrol0FieldL_tpsmpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLtpsmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLtpsmpMask)
	}
}

type RegisterHpcontrol0FieldHpc_usbEnumType bool

const (
	// RegisterHpcontrol0FieldHpcusbEnumHpc_usb_0 User mode for the corresponding master
	RegisterHpcontrol0FieldHpcusbEnumHpc_usb_0 RegisterHpcontrol0FieldHpc_usbEnumType = false

	// RegisterHpcontrol0FieldHpcusbEnumHpc_usb_1 Supervisor mode for the corresponding master
	RegisterHpcontrol0FieldHpcusbEnumHpc_usb_1 RegisterHpcontrol0FieldHpc_usbEnumType = true

	RegisterHpcontrol0FieldHpcusbShift = 22
	RegisterHpcontrol0FieldHpcusbMask  = 0x400000
)

// GetHpcusb Indicates the privilege/user mode for the USB
func (r *RegisterHpcontrol0Type) GetHpcusb() RegisterHpcontrol0FieldHpc_usbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldHpcusbMask) != 0
}

// SetHpcusb Indicates the privilege/user mode for the USB
func (r *RegisterHpcontrol0Type) SetHpcusb(value RegisterHpcontrol0FieldHpc_usbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldHpcusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldHpcusbMask)
	}
}

type RegisterHpcontrol0FieldL_usbEnumType bool

const (
	// RegisterHpcontrol0FieldLusbEnumL_usb_0 No lock-the adjacent (next lower) bit can be written by the software.
	RegisterHpcontrol0FieldLusbEnumL_usb_0 RegisterHpcontrol0FieldL_usbEnumType = false

	// RegisterHpcontrol0FieldLusbEnumL_usb_1 Lock-the adjacent (next lower) bit can't be written by the software.
	RegisterHpcontrol0FieldLusbEnumL_usb_1 RegisterHpcontrol0FieldL_usbEnumType = true

	RegisterHpcontrol0FieldLusbShift = 23
	RegisterHpcontrol0FieldLusbMask  = 0x800000
)

// GetLusb Lock bit set by the TZ software for the USB.
func (r *RegisterHpcontrol0Type) GetLusb() RegisterHpcontrol0FieldL_usbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcontrol0FieldLusbMask) != 0
}

// SetLusb Lock bit set by the TZ software for the USB.
func (r *RegisterHpcontrol0Type) SetLusb(value RegisterHpcontrol0FieldL_usbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcontrol0FieldLusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcontrol0FieldLusbMask)
	}
}
