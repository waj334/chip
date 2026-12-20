//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package gclk

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Gclk = (*_gclk)(unsafe.Pointer(uintptr(0x40001c00)))
)

type _gclk struct {
	Ctrla    RegisterCtrlaType
	_        [3]byte
	Syncbusy RegisterSyncbusyType
	_        [24]byte
	Genctrl  [12]RegisterGenctrlType
	_        [48]byte
	Pchctrl  [48]RegisterPchctrlType
}

// RegisterCtrlaType Control
type RegisterCtrlaType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
	r.WaitWrite()
}

func (r *RegisterCtrlaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlaFieldSwrstShift = 0
	RegisterCtrlaFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlaFieldSwrstMask)
	r.WaitWrite()
}

// RegisterCtrlaValue is a whole value of the CTRLA register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlaValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlaType) LoadValue() RegisterCtrlaValue {
	return RegisterCtrlaValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlaType) StoreValue(v RegisterCtrlaValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetSwrst returns the SWRST field of v.
func (v RegisterCtrlaValue) GetSwrst() bool {
	return v&RegisterCtrlaFieldSwrstMask != 0
}

// WithSwrst returns v with the SWRST field set to value.
func (v RegisterCtrlaValue) WithSwrst(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldSwrstMask
	}
	return v &^ RegisterCtrlaFieldSwrstMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.SWRST is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x1 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.SWRST is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x1 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlaType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterSyncbusyType Synchronization Busy
type RegisterSyncbusyType uint32

func (r *RegisterSyncbusyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSyncbusyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSyncbusyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSyncbusyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSyncbusyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSyncbusyFieldSwrstShift = 0
	RegisterSyncbusyFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset Synchroniation Busy bit
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

type RegisterSyncbusyFieldGenctrlEnumType uint16

const (
	// RegisterSyncbusyFieldGenctrlEnumGclk0 Generic clock generator 0
	RegisterSyncbusyFieldGenctrlEnumGclk0 RegisterSyncbusyFieldGenctrlEnumType = 0x1

	// RegisterSyncbusyFieldGenctrlEnumGclk1 Generic clock generator 1
	RegisterSyncbusyFieldGenctrlEnumGclk1 RegisterSyncbusyFieldGenctrlEnumType = 0x2

	// RegisterSyncbusyFieldGenctrlEnumGclk2 Generic clock generator 2
	RegisterSyncbusyFieldGenctrlEnumGclk2 RegisterSyncbusyFieldGenctrlEnumType = 0x4

	// RegisterSyncbusyFieldGenctrlEnumGclk3 Generic clock generator 3
	RegisterSyncbusyFieldGenctrlEnumGclk3 RegisterSyncbusyFieldGenctrlEnumType = 0x8

	// RegisterSyncbusyFieldGenctrlEnumGclk4 Generic clock generator 4
	RegisterSyncbusyFieldGenctrlEnumGclk4 RegisterSyncbusyFieldGenctrlEnumType = 0x10

	// RegisterSyncbusyFieldGenctrlEnumGclk5 Generic clock generator 5
	RegisterSyncbusyFieldGenctrlEnumGclk5 RegisterSyncbusyFieldGenctrlEnumType = 0x20

	// RegisterSyncbusyFieldGenctrlEnumGclk6 Generic clock generator 6
	RegisterSyncbusyFieldGenctrlEnumGclk6 RegisterSyncbusyFieldGenctrlEnumType = 0x40

	// RegisterSyncbusyFieldGenctrlEnumGclk7 Generic clock generator 7
	RegisterSyncbusyFieldGenctrlEnumGclk7 RegisterSyncbusyFieldGenctrlEnumType = 0x80

	// RegisterSyncbusyFieldGenctrlEnumGclk8 Generic clock generator 8
	RegisterSyncbusyFieldGenctrlEnumGclk8 RegisterSyncbusyFieldGenctrlEnumType = 0x100

	// RegisterSyncbusyFieldGenctrlEnumGclk9 Generic clock generator 9
	RegisterSyncbusyFieldGenctrlEnumGclk9 RegisterSyncbusyFieldGenctrlEnumType = 0x200

	// RegisterSyncbusyFieldGenctrlEnumGclk10 Generic clock generator 10
	RegisterSyncbusyFieldGenctrlEnumGclk10 RegisterSyncbusyFieldGenctrlEnumType = 0x400

	// RegisterSyncbusyFieldGenctrlEnumGclk11 Generic clock generator 11
	RegisterSyncbusyFieldGenctrlEnumGclk11 RegisterSyncbusyFieldGenctrlEnumType = 0x800

	RegisterSyncbusyFieldGenctrlShift = 2
	RegisterSyncbusyFieldGenctrlMask  = 0x3ffc
)

// GetGenctrl Generic Clock Generator Control n Synchronization Busy bits
func (r *RegisterSyncbusyType) GetGenctrl() RegisterSyncbusyFieldGenctrlEnumType {
	return RegisterSyncbusyFieldGenctrlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGenctrlMask) >> RegisterSyncbusyFieldGenctrlShift)
}

// RegisterGenctrlType Generic Clock Generator Control
type RegisterGenctrlType uint32

func (r *RegisterGenctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGenctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGenctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGenctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGenctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGenctrlFieldSrcEnumType uint8

const (
	// RegisterGenctrlFieldSrcEnumXosc0 XOSC0 oscillator output
	RegisterGenctrlFieldSrcEnumXosc0 RegisterGenctrlFieldSrcEnumType = 0x0

	// RegisterGenctrlFieldSrcEnumXosc1 XOSC1 oscillator output
	RegisterGenctrlFieldSrcEnumXosc1 RegisterGenctrlFieldSrcEnumType = 0x1

	// RegisterGenctrlFieldSrcEnumGclkin Generator input pad
	RegisterGenctrlFieldSrcEnumGclkin RegisterGenctrlFieldSrcEnumType = 0x2

	// RegisterGenctrlFieldSrcEnumGclkgen1 Generic clock generator 1 output
	RegisterGenctrlFieldSrcEnumGclkgen1 RegisterGenctrlFieldSrcEnumType = 0x3

	// RegisterGenctrlFieldSrcEnumOsculp32k OSCULP32K oscillator output
	RegisterGenctrlFieldSrcEnumOsculp32k RegisterGenctrlFieldSrcEnumType = 0x4

	// RegisterGenctrlFieldSrcEnumXosc32k XOSC32K oscillator output
	RegisterGenctrlFieldSrcEnumXosc32k RegisterGenctrlFieldSrcEnumType = 0x5

	// RegisterGenctrlFieldSrcEnumDfll DFLL output
	RegisterGenctrlFieldSrcEnumDfll RegisterGenctrlFieldSrcEnumType = 0x6

	// RegisterGenctrlFieldSrcEnumDpll0 DPLL0 output
	RegisterGenctrlFieldSrcEnumDpll0 RegisterGenctrlFieldSrcEnumType = 0x7

	// RegisterGenctrlFieldSrcEnumDpll1 DPLL1 output
	RegisterGenctrlFieldSrcEnumDpll1 RegisterGenctrlFieldSrcEnumType = 0x8

	RegisterGenctrlFieldSrcShift = 0
	RegisterGenctrlFieldSrcMask  = 0xf
)

// GetSrc Source Select
func (r *RegisterGenctrlType) GetSrc() RegisterGenctrlFieldSrcEnumType {
	return RegisterGenctrlFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldSrcMask) >> RegisterGenctrlFieldSrcShift)
}

// SetSrc Source Select
func (r *RegisterGenctrlType) SetSrc(value RegisterGenctrlFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldSrcMask)|(uint32(value)<<RegisterGenctrlFieldSrcShift))
}

const (
	RegisterGenctrlFieldGenenShift = 8
	RegisterGenctrlFieldGenenMask  = 0x100
)

// GetGenen Generic Clock Generator Enable
func (r *RegisterGenctrlType) GetGenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldGenenMask) != 0
}

// SetGenen Generic Clock Generator Enable
func (r *RegisterGenctrlType) SetGenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldGenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldGenenMask)
	}
}

const (
	RegisterGenctrlFieldIdcShift = 9
	RegisterGenctrlFieldIdcMask  = 0x200
)

// GetIdc Improve Duty Cycle
func (r *RegisterGenctrlType) GetIdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldIdcMask) != 0
}

// SetIdc Improve Duty Cycle
func (r *RegisterGenctrlType) SetIdc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldIdcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldIdcMask)
	}
}

const (
	RegisterGenctrlFieldOovShift = 10
	RegisterGenctrlFieldOovMask  = 0x400
)

// GetOov Output Off Value
func (r *RegisterGenctrlType) GetOov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldOovMask) != 0
}

// SetOov Output Off Value
func (r *RegisterGenctrlType) SetOov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldOovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldOovMask)
	}
}

const (
	RegisterGenctrlFieldOeShift = 11
	RegisterGenctrlFieldOeMask  = 0x800
)

// GetOe Output Enable
func (r *RegisterGenctrlType) GetOe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldOeMask) != 0
}

// SetOe Output Enable
func (r *RegisterGenctrlType) SetOe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldOeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldOeMask)
	}
}

type RegisterGenctrlFieldDivselEnumType bool

const (
	// RegisterGenctrlFieldDivselEnumDiv1 Divide input directly by divider factor
	RegisterGenctrlFieldDivselEnumDiv1 RegisterGenctrlFieldDivselEnumType = false

	// RegisterGenctrlFieldDivselEnumDiv2 Divide input by 2^(divider factor+ 1)
	RegisterGenctrlFieldDivselEnumDiv2 RegisterGenctrlFieldDivselEnumType = true

	RegisterGenctrlFieldDivselShift = 12
	RegisterGenctrlFieldDivselMask  = 0x1000
)

// GetDivsel Divide Selection
func (r *RegisterGenctrlType) GetDivsel() RegisterGenctrlFieldDivselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldDivselMask) != 0
}

// SetDivsel Divide Selection
func (r *RegisterGenctrlType) SetDivsel(value RegisterGenctrlFieldDivselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldDivselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldDivselMask)
	}
}

const (
	RegisterGenctrlFieldRunstdbyShift = 13
	RegisterGenctrlFieldRunstdbyMask  = 0x2000
)

// GetRunstdby Run in Standby
func (r *RegisterGenctrlType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterGenctrlType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldRunstdbyMask)
	}
}

const (
	RegisterGenctrlFieldDivShift = 16
	RegisterGenctrlFieldDivMask  = 0xffff0000
)

// GetDiv Division Factor
func (r *RegisterGenctrlType) GetDiv() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldDivMask) >> RegisterGenctrlFieldDivShift)
}

// SetDiv Division Factor
func (r *RegisterGenctrlType) SetDiv(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldDivMask)|(uint32(value)<<RegisterGenctrlFieldDivShift))
}

// RegisterPchctrlType Peripheral Clock Control
type RegisterPchctrlType uint32

func (r *RegisterPchctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPchctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPchctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPchctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPchctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPchctrlFieldGenEnumType uint8

const (
	// RegisterPchctrlFieldGenEnumGclk0 Generic clock generator 0
	RegisterPchctrlFieldGenEnumGclk0 RegisterPchctrlFieldGenEnumType = 0x0

	// RegisterPchctrlFieldGenEnumGclk1 Generic clock generator 1
	RegisterPchctrlFieldGenEnumGclk1 RegisterPchctrlFieldGenEnumType = 0x1

	// RegisterPchctrlFieldGenEnumGclk2 Generic clock generator 2
	RegisterPchctrlFieldGenEnumGclk2 RegisterPchctrlFieldGenEnumType = 0x2

	// RegisterPchctrlFieldGenEnumGclk3 Generic clock generator 3
	RegisterPchctrlFieldGenEnumGclk3 RegisterPchctrlFieldGenEnumType = 0x3

	// RegisterPchctrlFieldGenEnumGclk4 Generic clock generator 4
	RegisterPchctrlFieldGenEnumGclk4 RegisterPchctrlFieldGenEnumType = 0x4

	// RegisterPchctrlFieldGenEnumGclk5 Generic clock generator 5
	RegisterPchctrlFieldGenEnumGclk5 RegisterPchctrlFieldGenEnumType = 0x5

	// RegisterPchctrlFieldGenEnumGclk6 Generic clock generator 6
	RegisterPchctrlFieldGenEnumGclk6 RegisterPchctrlFieldGenEnumType = 0x6

	// RegisterPchctrlFieldGenEnumGclk7 Generic clock generator 7
	RegisterPchctrlFieldGenEnumGclk7 RegisterPchctrlFieldGenEnumType = 0x7

	// RegisterPchctrlFieldGenEnumGclk8 Generic clock generator 8
	RegisterPchctrlFieldGenEnumGclk8 RegisterPchctrlFieldGenEnumType = 0x8

	// RegisterPchctrlFieldGenEnumGclk9 Generic clock generator 9
	RegisterPchctrlFieldGenEnumGclk9 RegisterPchctrlFieldGenEnumType = 0x9

	// RegisterPchctrlFieldGenEnumGclk10 Generic clock generator 10
	RegisterPchctrlFieldGenEnumGclk10 RegisterPchctrlFieldGenEnumType = 0xa

	// RegisterPchctrlFieldGenEnumGclk11 Generic clock generator 11
	RegisterPchctrlFieldGenEnumGclk11 RegisterPchctrlFieldGenEnumType = 0xb

	RegisterPchctrlFieldGenShift = 0
	RegisterPchctrlFieldGenMask  = 0xf
)

// GetGen Generic Clock Generator
func (r *RegisterPchctrlType) GetGen() RegisterPchctrlFieldGenEnumType {
	return RegisterPchctrlFieldGenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPchctrlFieldGenMask) >> RegisterPchctrlFieldGenShift)
}

// SetGen Generic Clock Generator
func (r *RegisterPchctrlType) SetGen(value RegisterPchctrlFieldGenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPchctrlFieldGenMask)|(uint32(value)<<RegisterPchctrlFieldGenShift))
}

const (
	RegisterPchctrlFieldChenShift = 6
	RegisterPchctrlFieldChenMask  = 0x40
)

// GetChen Channel Enable
func (r *RegisterPchctrlType) GetChen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPchctrlFieldChenMask) != 0
}

// SetChen Channel Enable
func (r *RegisterPchctrlType) SetChen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPchctrlFieldChenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPchctrlFieldChenMask)
	}
}

const (
	RegisterPchctrlFieldWrtlockShift = 7
	RegisterPchctrlFieldWrtlockMask  = 0x80
)

// GetWrtlock Write Lock
func (r *RegisterPchctrlType) GetWrtlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPchctrlFieldWrtlockMask) != 0
}

// SetWrtlock Write Lock
func (r *RegisterPchctrlType) SetWrtlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPchctrlFieldWrtlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPchctrlFieldWrtlockMask)
	}
}
