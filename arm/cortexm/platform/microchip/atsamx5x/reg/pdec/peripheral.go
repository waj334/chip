//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package pdec

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Pdec = (*_pdec)(unsafe.Pointer(uintptr(0x42001c00)))
)

type _pdec struct {
	Ctrla     RegisterCtrlaType
	Ctrlbclr  RegisterCtrlbclrType
	Ctrlbset  RegisterCtrlbsetType
	Evctrl    RegisterEvctrlType
	Intenclr  RegisterIntenclrType
	Intenset  RegisterIntensetType
	Intflag   RegisterIntflagType
	_         [1]byte
	Status    RegisterStatusType
	_         [1]byte
	Dbgctrl   RegisterDbgctrlType
	Syncbusy  RegisterSyncbusyType
	Presc     RegisterPrescType
	Filter    RegisterFilterType
	_         [2]byte
	Prescbuf  RegisterPrescbufType
	Filterbuf RegisterFilterbufType
	_         [2]byte
	Count     RegisterCountType
	Cc        [2]RegisterCcType
	_         [8]byte
	Ccbuf     [2]RegisterCcbufType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777cf4e)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777cf4e)&^mask)
	r.WaitWrite()
}

func (r *RegisterCtrlaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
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
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777cf4e)|RegisterCtrlaFieldSwrstMask)
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777cf4c)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777cf4c)&^RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldModeEnumType uint8

const (
	// RegisterCtrlaFieldModeEnumQdec QDEC operating mode
	RegisterCtrlaFieldModeEnumQdec RegisterCtrlaFieldModeEnumType = 0x0

	// RegisterCtrlaFieldModeEnumHall HALL operating mode
	RegisterCtrlaFieldModeEnumHall RegisterCtrlaFieldModeEnumType = 0x1

	// RegisterCtrlaFieldModeEnumCounter COUNTER operating mode
	RegisterCtrlaFieldModeEnumCounter RegisterCtrlaFieldModeEnumType = 0x2

	RegisterCtrlaFieldModeShift = 2
	RegisterCtrlaFieldModeMask  = 0xc
)

// GetMode Operation Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// SetMode Operation Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetMode(value RegisterCtrlaFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777cf42)|(uint32(value)<<RegisterCtrlaFieldModeShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldRunstdbyShift = 6
	RegisterCtrlaFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777cf0e)|RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777cf0e)&^RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldConfEnumType uint8

const (
	// RegisterCtrlaFieldConfEnumX4 Quadrature decoder direction
	RegisterCtrlaFieldConfEnumX4 RegisterCtrlaFieldConfEnumType = 0x0

	// RegisterCtrlaFieldConfEnumX4s Secure Quadrature decoder direction
	RegisterCtrlaFieldConfEnumX4s RegisterCtrlaFieldConfEnumType = 0x1

	// RegisterCtrlaFieldConfEnumX2 Decoder direction
	RegisterCtrlaFieldConfEnumX2 RegisterCtrlaFieldConfEnumType = 0x2

	// RegisterCtrlaFieldConfEnumX2s Secure decoder direction
	RegisterCtrlaFieldConfEnumX2s RegisterCtrlaFieldConfEnumType = 0x3

	// RegisterCtrlaFieldConfEnumAutoc Auto correction mode
	RegisterCtrlaFieldConfEnumAutoc RegisterCtrlaFieldConfEnumType = 0x4

	RegisterCtrlaFieldConfShift = 8
	RegisterCtrlaFieldConfMask  = 0x700
)

// GetConf PDEC Configuration
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetConf() RegisterCtrlaFieldConfEnumType {
	return RegisterCtrlaFieldConfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldConfMask) >> RegisterCtrlaFieldConfShift)
}

// SetConf PDEC Configuration
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetConf(value RegisterCtrlaFieldConfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777c84e)|(uint32(value)<<RegisterCtrlaFieldConfShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldAlockShift = 11
	RegisterCtrlaFieldAlockMask  = 0x800
)

// GetAlock Auto Lock
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetAlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldAlockMask) != 0
}

// SetAlock Auto Lock
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetAlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777c74e)|RegisterCtrlaFieldAlockMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf777c74e)&^RegisterCtrlaFieldAlockMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldSwapShift = 14
	RegisterCtrlaFieldSwapMask  = 0x4000
)

// GetSwap PDEC Phase A and B Swap
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSwap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSwapMask) != 0
}

// SetSwap PDEC Phase A and B Swap
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetSwap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7778f4e)|RegisterCtrlaFieldSwapMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7778f4e)&^RegisterCtrlaFieldSwapMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldPerenShift = 15
	RegisterCtrlaFieldPerenMask  = 0x8000
)

// GetPeren Period Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPerenMask) != 0
}

// SetPeren Period Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7774f4e)|RegisterCtrlaFieldPerenMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7774f4e)&^RegisterCtrlaFieldPerenMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldPinen0Shift = 16
	RegisterCtrlaFieldPinen0Mask  = 0x10000
)

// GetPinen0 PDEC Input From Pin 0 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPinen0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinen0Mask) != 0
}

// SetPinen0 PDEC Input From Pin 0 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPinen0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf776cf4e)|RegisterCtrlaFieldPinen0Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf776cf4e)&^RegisterCtrlaFieldPinen0Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldPinen1Shift = 17
	RegisterCtrlaFieldPinen1Mask  = 0x20000
)

// GetPinen1 PDEC Input From Pin 1 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPinen1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinen1Mask) != 0
}

// SetPinen1 PDEC Input From Pin 1 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPinen1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf775cf4e)|RegisterCtrlaFieldPinen1Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf775cf4e)&^RegisterCtrlaFieldPinen1Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldPinen2Shift = 18
	RegisterCtrlaFieldPinen2Mask  = 0x40000
)

// GetPinen2 PDEC Input From Pin 2 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPinen2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinen2Mask) != 0
}

// SetPinen2 PDEC Input From Pin 2 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPinen2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf773cf4e)|RegisterCtrlaFieldPinen2Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf773cf4e)&^RegisterCtrlaFieldPinen2Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldPinven0Shift = 20
	RegisterCtrlaFieldPinven0Mask  = 0x100000
)

// GetPinven0 IO Pin 0 Invert Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPinven0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinven0Mask) != 0
}

// SetPinven0 IO Pin 0 Invert Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPinven0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf767cf4e)|RegisterCtrlaFieldPinven0Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf767cf4e)&^RegisterCtrlaFieldPinven0Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldPinven1Shift = 21
	RegisterCtrlaFieldPinven1Mask  = 0x200000
)

// GetPinven1 IO Pin 1 Invert Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPinven1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinven1Mask) != 0
}

// SetPinven1 IO Pin 1 Invert Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPinven1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf757cf4e)|RegisterCtrlaFieldPinven1Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf757cf4e)&^RegisterCtrlaFieldPinven1Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldPinven2Shift = 22
	RegisterCtrlaFieldPinven2Mask  = 0x400000
)

// GetPinven2 IO Pin 2 Invert Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPinven2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinven2Mask) != 0
}

// SetPinven2 IO Pin 2 Invert Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPinven2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf737cf4e)|RegisterCtrlaFieldPinven2Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf737cf4e)&^RegisterCtrlaFieldPinven2Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldAngularShift = 24
	RegisterCtrlaFieldAngularMask  = 0x7000000
)

// GetAngular Angular Counter Length
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetAngular() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldAngularMask) >> RegisterCtrlaFieldAngularShift)
}

// SetAngular Angular Counter Length
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetAngular(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf077cf4e)|(uint32(value)<<RegisterCtrlaFieldAngularShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldMaxcmpShift = 28
	RegisterCtrlaFieldMaxcmpMask  = 0xf0000000
)

// GetMaxcmp Maximum Consecutive Missing Pulses
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetMaxcmp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldMaxcmpMask) >> RegisterCtrlaFieldMaxcmpShift)
}

// SetMaxcmp Maximum Consecutive Missing Pulses
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetMaxcmp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x777cf4e)|(uint32(value)<<RegisterCtrlaFieldMaxcmpShift))
	r.WaitWrite()
}

// RegisterCtrlaValue is a whole value of the CTRLA register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlaValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlaType) LoadValue() RegisterCtrlaValue {
	return RegisterCtrlaValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlaType) StoreValue(v RegisterCtrlaValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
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

// GetEnable returns the ENABLE field of v.
func (v RegisterCtrlaValue) GetEnable() bool {
	return v&RegisterCtrlaFieldEnableMask != 0
}

// WithEnable returns v with the ENABLE field set to value.
func (v RegisterCtrlaValue) WithEnable(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldEnableMask
	}
	return v &^ RegisterCtrlaFieldEnableMask
}

// GetMode returns the MODE field of v.
func (v RegisterCtrlaValue) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((v & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// WithMode returns v with the MODE field set to value.
func (v RegisterCtrlaValue) WithMode(value RegisterCtrlaFieldModeEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldModeMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldModeShift) & RegisterCtrlaFieldModeMask)
}

// GetRunstdby returns the RUNSTDBY field of v.
func (v RegisterCtrlaValue) GetRunstdby() bool {
	return v&RegisterCtrlaFieldRunstdbyMask != 0
}

// WithRunstdby returns v with the RUNSTDBY field set to value.
func (v RegisterCtrlaValue) WithRunstdby(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldRunstdbyMask
	}
	return v &^ RegisterCtrlaFieldRunstdbyMask
}

// GetConf returns the CONF field of v.
func (v RegisterCtrlaValue) GetConf() RegisterCtrlaFieldConfEnumType {
	return RegisterCtrlaFieldConfEnumType((v & RegisterCtrlaFieldConfMask) >> RegisterCtrlaFieldConfShift)
}

// WithConf returns v with the CONF field set to value.
func (v RegisterCtrlaValue) WithConf(value RegisterCtrlaFieldConfEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldConfMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldConfShift) & RegisterCtrlaFieldConfMask)
}

// GetAlock returns the ALOCK field of v.
func (v RegisterCtrlaValue) GetAlock() bool {
	return v&RegisterCtrlaFieldAlockMask != 0
}

// WithAlock returns v with the ALOCK field set to value.
func (v RegisterCtrlaValue) WithAlock(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldAlockMask
	}
	return v &^ RegisterCtrlaFieldAlockMask
}

// GetSwap returns the SWAP field of v.
func (v RegisterCtrlaValue) GetSwap() bool {
	return v&RegisterCtrlaFieldSwapMask != 0
}

// WithSwap returns v with the SWAP field set to value.
func (v RegisterCtrlaValue) WithSwap(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldSwapMask
	}
	return v &^ RegisterCtrlaFieldSwapMask
}

// GetPeren returns the PEREN field of v.
func (v RegisterCtrlaValue) GetPeren() bool {
	return v&RegisterCtrlaFieldPerenMask != 0
}

// WithPeren returns v with the PEREN field set to value.
func (v RegisterCtrlaValue) WithPeren(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldPerenMask
	}
	return v &^ RegisterCtrlaFieldPerenMask
}

// GetPinen0 returns the PINEN0 field of v.
func (v RegisterCtrlaValue) GetPinen0() bool {
	return v&RegisterCtrlaFieldPinen0Mask != 0
}

// WithPinen0 returns v with the PINEN0 field set to value.
func (v RegisterCtrlaValue) WithPinen0(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldPinen0Mask
	}
	return v &^ RegisterCtrlaFieldPinen0Mask
}

// GetPinen1 returns the PINEN1 field of v.
func (v RegisterCtrlaValue) GetPinen1() bool {
	return v&RegisterCtrlaFieldPinen1Mask != 0
}

// WithPinen1 returns v with the PINEN1 field set to value.
func (v RegisterCtrlaValue) WithPinen1(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldPinen1Mask
	}
	return v &^ RegisterCtrlaFieldPinen1Mask
}

// GetPinen2 returns the PINEN2 field of v.
func (v RegisterCtrlaValue) GetPinen2() bool {
	return v&RegisterCtrlaFieldPinen2Mask != 0
}

// WithPinen2 returns v with the PINEN2 field set to value.
func (v RegisterCtrlaValue) WithPinen2(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldPinen2Mask
	}
	return v &^ RegisterCtrlaFieldPinen2Mask
}

// GetPinven0 returns the PINVEN0 field of v.
func (v RegisterCtrlaValue) GetPinven0() bool {
	return v&RegisterCtrlaFieldPinven0Mask != 0
}

// WithPinven0 returns v with the PINVEN0 field set to value.
func (v RegisterCtrlaValue) WithPinven0(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldPinven0Mask
	}
	return v &^ RegisterCtrlaFieldPinven0Mask
}

// GetPinven1 returns the PINVEN1 field of v.
func (v RegisterCtrlaValue) GetPinven1() bool {
	return v&RegisterCtrlaFieldPinven1Mask != 0
}

// WithPinven1 returns v with the PINVEN1 field set to value.
func (v RegisterCtrlaValue) WithPinven1(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldPinven1Mask
	}
	return v &^ RegisterCtrlaFieldPinven1Mask
}

// GetPinven2 returns the PINVEN2 field of v.
func (v RegisterCtrlaValue) GetPinven2() bool {
	return v&RegisterCtrlaFieldPinven2Mask != 0
}

// WithPinven2 returns v with the PINVEN2 field set to value.
func (v RegisterCtrlaValue) WithPinven2(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldPinven2Mask
	}
	return v &^ RegisterCtrlaFieldPinven2Mask
}

// GetAngular returns the ANGULAR field of v.
func (v RegisterCtrlaValue) GetAngular() uint8 {
	return uint8((v & RegisterCtrlaFieldAngularMask) >> RegisterCtrlaFieldAngularShift)
}

// WithAngular returns v with the ANGULAR field set to value.
func (v RegisterCtrlaValue) WithAngular(value uint8) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldAngularMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldAngularShift) & RegisterCtrlaFieldAngularMask)
}

// GetMaxcmp returns the MAXCMP field of v.
func (v RegisterCtrlaValue) GetMaxcmp() uint8 {
	return uint8((v & RegisterCtrlaFieldMaxcmpMask) >> RegisterCtrlaFieldMaxcmpShift)
}

// WithMaxcmp returns v with the MAXCMP field set to value.
func (v RegisterCtrlaValue) WithMaxcmp(value uint8) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldMaxcmpMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldMaxcmpShift) & RegisterCtrlaFieldMaxcmpMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{SWRST, ENABLE} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 16)))&0x3 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{SWRST, ENABLE} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 16)))&0x3 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlaType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCtrlbclrType Control B Clear
type RegisterCtrlbclrType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlbclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlbclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlbclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
	r.WaitWrite()
}

func (r *RegisterCtrlbclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbclrFieldLupdShift = 1
	RegisterCtrlbclrFieldLupdMask  = 0x2
)

// GetLupd Lock Update
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbclrType) GetLupd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldLupdMask) != 0
}

// ClearLupd Lock Update
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearLupd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbclrType) ClearLupd() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbclrFieldLupdMask)
	r.WaitWrite()
}

type RegisterCtrlbclrFieldCmdEnumType uint8

const (
	// RegisterCtrlbclrFieldCmdEnumNone No action
	RegisterCtrlbclrFieldCmdEnumNone RegisterCtrlbclrFieldCmdEnumType = 0x0

	// RegisterCtrlbclrFieldCmdEnumRetrigger Force a counter restart or retrigger
	RegisterCtrlbclrFieldCmdEnumRetrigger RegisterCtrlbclrFieldCmdEnumType = 0x1

	// RegisterCtrlbclrFieldCmdEnumUpdate Force update of double buffered registers
	RegisterCtrlbclrFieldCmdEnumUpdate RegisterCtrlbclrFieldCmdEnumType = 0x2

	// RegisterCtrlbclrFieldCmdEnumReadsync Force a read synchronization of COUNT
	RegisterCtrlbclrFieldCmdEnumReadsync RegisterCtrlbclrFieldCmdEnumType = 0x3

	// RegisterCtrlbclrFieldCmdEnumStart Start QDEC/HALL
	RegisterCtrlbclrFieldCmdEnumStart RegisterCtrlbclrFieldCmdEnumType = 0x4

	// RegisterCtrlbclrFieldCmdEnumStop Stop QDEC/HALL
	RegisterCtrlbclrFieldCmdEnumStop RegisterCtrlbclrFieldCmdEnumType = 0x5

	RegisterCtrlbclrFieldCmdShift = 5
	RegisterCtrlbclrFieldCmdMask  = 0xe0
)

// GetCmd Command
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbclrType) GetCmd() RegisterCtrlbclrFieldCmdEnumType {
	return RegisterCtrlbclrFieldCmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldCmdMask) >> RegisterCtrlbclrFieldCmdShift)
}

// ClearCmd Command
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCmd clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlbclrType) ClearCmd(bits RegisterCtrlbclrFieldCmdEnumType) {
	volatile.StoreUint8((*uint8)(r), ((uint8(bits) << RegisterCtrlbclrFieldCmdShift) & RegisterCtrlbclrFieldCmdMask))
	r.WaitWrite()
}

// RegisterCtrlbclrValue is a whole value of the CTRLBCLR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlbclrValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlbclrType) LoadValue() RegisterCtrlbclrValue {
	return RegisterCtrlbclrValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlbclrType) StoreValue(v RegisterCtrlbclrValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetLupd returns the LUPD field of v.
func (v RegisterCtrlbclrValue) GetLupd() bool {
	return v&RegisterCtrlbclrFieldLupdMask != 0
}

// WithLupd returns v with the LUPD field set to value.
func (v RegisterCtrlbclrValue) WithLupd(value bool) RegisterCtrlbclrValue {
	if value {
		return v | RegisterCtrlbclrFieldLupdMask
	}
	return v &^ RegisterCtrlbclrFieldLupdMask
}

// GetCmd returns the CMD field of v.
func (v RegisterCtrlbclrValue) GetCmd() RegisterCtrlbclrFieldCmdEnumType {
	return RegisterCtrlbclrFieldCmdEnumType((v & RegisterCtrlbclrFieldCmdMask) >> RegisterCtrlbclrFieldCmdShift)
}

// WithCmd returns v with the CMD field set to value.
func (v RegisterCtrlbclrValue) WithCmd(value RegisterCtrlbclrFieldCmdEnumType) RegisterCtrlbclrValue {
	return (v &^ RegisterCtrlbclrFieldCmdMask) | ((RegisterCtrlbclrValue(value) << RegisterCtrlbclrFieldCmdShift) & RegisterCtrlbclrFieldCmdMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.CTRLB is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlbclrType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 12)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.CTRLB is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlbclrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 12)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlbclrType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCtrlbsetType Control B Set
type RegisterCtrlbsetType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbsetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlbsetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlbsetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlbsetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
	r.WaitWrite()
}

func (r *RegisterCtrlbsetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbsetFieldLupdShift = 1
	RegisterCtrlbsetFieldLupdMask  = 0x2
)

// GetLupd Lock Update
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbsetType) GetLupd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldLupdMask) != 0
}

// SetLupd Lock Update
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetLupd sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbsetType) SetLupd() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbsetFieldLupdMask)
	r.WaitWrite()
}

type RegisterCtrlbsetFieldCmdEnumType uint8

const (
	// RegisterCtrlbsetFieldCmdEnumNone No action
	RegisterCtrlbsetFieldCmdEnumNone RegisterCtrlbsetFieldCmdEnumType = 0x0

	// RegisterCtrlbsetFieldCmdEnumRetrigger Force a counter restart or retrigger
	RegisterCtrlbsetFieldCmdEnumRetrigger RegisterCtrlbsetFieldCmdEnumType = 0x1

	// RegisterCtrlbsetFieldCmdEnumUpdate Force update of double buffered registers
	RegisterCtrlbsetFieldCmdEnumUpdate RegisterCtrlbsetFieldCmdEnumType = 0x2

	// RegisterCtrlbsetFieldCmdEnumReadsync Force a read synchronization of COUNT
	RegisterCtrlbsetFieldCmdEnumReadsync RegisterCtrlbsetFieldCmdEnumType = 0x3

	// RegisterCtrlbsetFieldCmdEnumStart Start QDEC/HALL
	RegisterCtrlbsetFieldCmdEnumStart RegisterCtrlbsetFieldCmdEnumType = 0x4

	// RegisterCtrlbsetFieldCmdEnumStop Stop QDEC/HALL
	RegisterCtrlbsetFieldCmdEnumStop RegisterCtrlbsetFieldCmdEnumType = 0x5

	RegisterCtrlbsetFieldCmdShift = 5
	RegisterCtrlbsetFieldCmdMask  = 0xe0
)

// GetCmd Command
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbsetType) GetCmd() RegisterCtrlbsetFieldCmdEnumType {
	return RegisterCtrlbsetFieldCmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldCmdMask) >> RegisterCtrlbsetFieldCmdShift)
}

// SetCmd Command
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetCmd sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlbsetType) SetCmd(bits RegisterCtrlbsetFieldCmdEnumType) {
	volatile.StoreUint8((*uint8)(r), ((uint8(bits) << RegisterCtrlbsetFieldCmdShift) & RegisterCtrlbsetFieldCmdMask))
	r.WaitWrite()
}

// RegisterCtrlbsetValue is a whole value of the CTRLBSET register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlbsetValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlbsetType) LoadValue() RegisterCtrlbsetValue {
	return RegisterCtrlbsetValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlbsetType) StoreValue(v RegisterCtrlbsetValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetLupd returns the LUPD field of v.
func (v RegisterCtrlbsetValue) GetLupd() bool {
	return v&RegisterCtrlbsetFieldLupdMask != 0
}

// WithLupd returns v with the LUPD field set to value.
func (v RegisterCtrlbsetValue) WithLupd(value bool) RegisterCtrlbsetValue {
	if value {
		return v | RegisterCtrlbsetFieldLupdMask
	}
	return v &^ RegisterCtrlbsetFieldLupdMask
}

// GetCmd returns the CMD field of v.
func (v RegisterCtrlbsetValue) GetCmd() RegisterCtrlbsetFieldCmdEnumType {
	return RegisterCtrlbsetFieldCmdEnumType((v & RegisterCtrlbsetFieldCmdMask) >> RegisterCtrlbsetFieldCmdShift)
}

// WithCmd returns v with the CMD field set to value.
func (v RegisterCtrlbsetValue) WithCmd(value RegisterCtrlbsetFieldCmdEnumType) RegisterCtrlbsetValue {
	return (v &^ RegisterCtrlbsetFieldCmdMask) | ((RegisterCtrlbsetValue(value) << RegisterCtrlbsetFieldCmdShift) & RegisterCtrlbsetFieldCmdMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.CTRLB is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlbsetType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 11)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.CTRLB is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlbsetType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 11)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlbsetType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterEvctrlType Event Control
type RegisterEvctrlType uint16

func (r *RegisterEvctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterEvctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterEvctrlFieldEvactEnumType uint8

const (
	// RegisterEvctrlFieldEvactEnumOff Event action disabled
	RegisterEvctrlFieldEvactEnumOff RegisterEvctrlFieldEvactEnumType = 0x0

	// RegisterEvctrlFieldEvactEnumRetrigger Start, restart or retrigger on event
	RegisterEvctrlFieldEvactEnumRetrigger RegisterEvctrlFieldEvactEnumType = 0x1

	// RegisterEvctrlFieldEvactEnumCount Count on event
	RegisterEvctrlFieldEvactEnumCount RegisterEvctrlFieldEvactEnumType = 0x2

	RegisterEvctrlFieldEvactShift = 0
	RegisterEvctrlFieldEvactMask  = 0x3
)

// GetEvact Event Action
func (r *RegisterEvctrlType) GetEvact() RegisterEvctrlFieldEvactEnumType {
	return RegisterEvctrlFieldEvactEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldEvactMask) >> RegisterEvctrlFieldEvactShift)
}

// SetEvact Event Action
func (r *RegisterEvctrlType) SetEvact(value RegisterEvctrlFieldEvactEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldEvactMask)|(uint16(value)<<RegisterEvctrlFieldEvactShift))
}

const (
	RegisterEvctrlFieldEvinvShift = 2
	RegisterEvctrlFieldEvinvMask  = 0x1c
)

// GetEvinv Inverted Event Input Enable
func (r *RegisterEvctrlType) GetEvinv() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldEvinvMask) >> RegisterEvctrlFieldEvinvShift)
}

// SetEvinv Inverted Event Input Enable
func (r *RegisterEvctrlType) SetEvinv(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldEvinvMask)|(uint16(value)<<RegisterEvctrlFieldEvinvShift))
}

const (
	RegisterEvctrlFieldEveiShift = 5
	RegisterEvctrlFieldEveiMask  = 0xe0
)

// GetEvei Event Input Enable
func (r *RegisterEvctrlType) GetEvei() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldEveiMask) >> RegisterEvctrlFieldEveiShift)
}

// SetEvei Event Input Enable
func (r *RegisterEvctrlType) SetEvei(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldEveiMask)|(uint16(value)<<RegisterEvctrlFieldEveiShift))
}

const (
	RegisterEvctrlFieldOvfeoShift = 8
	RegisterEvctrlFieldOvfeoMask  = 0x100
)

// GetOvfeo Overflow/Underflow Output Event Enable
func (r *RegisterEvctrlType) GetOvfeo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldOvfeoMask) != 0
}

// SetOvfeo Overflow/Underflow Output Event Enable
func (r *RegisterEvctrlType) SetOvfeo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldOvfeoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldOvfeoMask)
	}
}

const (
	RegisterEvctrlFieldErreoShift = 9
	RegisterEvctrlFieldErreoMask  = 0x200
)

// GetErreo Error Output Event Enable
func (r *RegisterEvctrlType) GetErreo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldErreoMask) != 0
}

// SetErreo Error Output Event Enable
func (r *RegisterEvctrlType) SetErreo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldErreoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldErreoMask)
	}
}

const (
	RegisterEvctrlFieldDireoShift = 10
	RegisterEvctrlFieldDireoMask  = 0x400
)

// GetDireo Direction Output Event Enable
func (r *RegisterEvctrlType) GetDireo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldDireoMask) != 0
}

// SetDireo Direction Output Event Enable
func (r *RegisterEvctrlType) SetDireo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldDireoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldDireoMask)
	}
}

const (
	RegisterEvctrlFieldVlceoShift = 11
	RegisterEvctrlFieldVlceoMask  = 0x800
)

// GetVlceo Velocity Output Event Enable
func (r *RegisterEvctrlType) GetVlceo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldVlceoMask) != 0
}

// SetVlceo Velocity Output Event Enable
func (r *RegisterEvctrlType) SetVlceo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldVlceoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldVlceoMask)
	}
}

const (
	RegisterEvctrlFieldMceo0Shift = 12
	RegisterEvctrlFieldMceo0Mask  = 0x1000
)

// GetMceo0 Match Channel 0 Event Output Enable
func (r *RegisterEvctrlType) GetMceo0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldMceo0Mask) != 0
}

// SetMceo0 Match Channel 0 Event Output Enable
func (r *RegisterEvctrlType) SetMceo0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldMceo0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldMceo0Mask)
	}
}

const (
	RegisterEvctrlFieldMceo1Shift = 13
	RegisterEvctrlFieldMceo1Mask  = 0x2000
)

// GetMceo1 Match Channel 1 Event Output Enable
func (r *RegisterEvctrlType) GetMceo1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldMceo1Mask) != 0
}

// SetMceo1 Match Channel 1 Event Output Enable
func (r *RegisterEvctrlType) SetMceo1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldMceo1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldMceo1Mask)
	}
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint8

func (r *RegisterIntenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldOvfShift = 0
	RegisterIntenclrFieldOvfMask  = 0x1
)

// GetOvf Overflow/Underflow Interrupt Disable
func (r *RegisterIntenclrType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldOvfMask) != 0
}

// ClearOvf Overflow/Underflow Interrupt Disable
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldOvfMask)
}

const (
	RegisterIntenclrFieldErrShift = 1
	RegisterIntenclrFieldErrMask  = 0x2
)

// GetErr Error Interrupt Disable
func (r *RegisterIntenclrType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldErrMask) != 0
}

// ClearErr Error Interrupt Disable
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldErrMask)
}

const (
	RegisterIntenclrFieldDirShift = 2
	RegisterIntenclrFieldDirMask  = 0x4
)

// GetDir Direction Interrupt Disable
func (r *RegisterIntenclrType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldDirMask) != 0
}

// ClearDir Direction Interrupt Disable
//
// ClearDir clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDir() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldDirMask)
}

const (
	RegisterIntenclrFieldVlcShift = 3
	RegisterIntenclrFieldVlcMask  = 0x8
)

// GetVlc Velocity Interrupt Disable
func (r *RegisterIntenclrType) GetVlc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldVlcMask) != 0
}

// ClearVlc Velocity Interrupt Disable
//
// ClearVlc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearVlc() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldVlcMask)
}

const (
	RegisterIntenclrFieldMc0Shift = 4
	RegisterIntenclrFieldMc0Mask  = 0x10
)

// GetMc0 Channel 0 Compare Match Disable
func (r *RegisterIntenclrType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldMc0Mask) != 0
}

// ClearMc0 Channel 0 Compare Match Disable
//
// ClearMc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldMc0Mask)
}

const (
	RegisterIntenclrFieldMc1Shift = 5
	RegisterIntenclrFieldMc1Mask  = 0x20
)

// GetMc1 Channel 1 Compare Match Disable
func (r *RegisterIntenclrType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldMc1Mask) != 0
}

// ClearMc1 Channel 1 Compare Match Disable
//
// ClearMc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldMc1Mask)
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint8

func (r *RegisterIntensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldOvfShift = 0
	RegisterIntensetFieldOvfMask  = 0x1
)

// GetOvf Overflow/Underflow Interrupt Enable
func (r *RegisterIntensetType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldOvfMask) != 0
}

// SetOvf Overflow/Underflow Interrupt Enable
//
// SetOvf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldOvfMask)
}

const (
	RegisterIntensetFieldErrShift = 1
	RegisterIntensetFieldErrMask  = 0x2
)

// GetErr Error Interrupt Enable
func (r *RegisterIntensetType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldErrMask) != 0
}

// SetErr Error Interrupt Enable
//
// SetErr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldErrMask)
}

const (
	RegisterIntensetFieldDirShift = 2
	RegisterIntensetFieldDirMask  = 0x4
)

// GetDir Direction Interrupt Enable
func (r *RegisterIntensetType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldDirMask) != 0
}

// SetDir Direction Interrupt Enable
//
// SetDir sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDir() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldDirMask)
}

const (
	RegisterIntensetFieldVlcShift = 3
	RegisterIntensetFieldVlcMask  = 0x8
)

// GetVlc Velocity Interrupt Enable
func (r *RegisterIntensetType) GetVlc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldVlcMask) != 0
}

// SetVlc Velocity Interrupt Enable
//
// SetVlc sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetVlc() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldVlcMask)
}

const (
	RegisterIntensetFieldMc0Shift = 4
	RegisterIntensetFieldMc0Mask  = 0x10
)

// GetMc0 Channel 0 Compare Match Enable
func (r *RegisterIntensetType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldMc0Mask) != 0
}

// SetMc0 Channel 0 Compare Match Enable
//
// SetMc0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldMc0Mask)
}

const (
	RegisterIntensetFieldMc1Shift = 5
	RegisterIntensetFieldMc1Mask  = 0x20
)

// GetMc1 Channel 1 Compare Match Enable
func (r *RegisterIntensetType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldMc1Mask) != 0
}

// SetMc1 Channel 1 Compare Match Enable
//
// SetMc1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldMc1Mask)
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint8

func (r *RegisterIntflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldOvfShift = 0
	RegisterIntflagFieldOvfMask  = 0x1
)

// GetOvf Overflow/Underflow
func (r *RegisterIntflagType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldOvfMask) != 0
}

// ClearOvf Overflow/Underflow
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldOvfMask)
}

const (
	RegisterIntflagFieldErrShift = 1
	RegisterIntflagFieldErrMask  = 0x2
)

// GetErr Error
func (r *RegisterIntflagType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldErrMask) != 0
}

// ClearErr Error
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldErrMask)
}

const (
	RegisterIntflagFieldDirShift = 2
	RegisterIntflagFieldDirMask  = 0x4
)

// GetDir Direction Change
func (r *RegisterIntflagType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldDirMask) != 0
}

// ClearDir Direction Change
//
// ClearDir clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDir() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldDirMask)
}

const (
	RegisterIntflagFieldVlcShift = 3
	RegisterIntflagFieldVlcMask  = 0x8
)

// GetVlc Velocity
func (r *RegisterIntflagType) GetVlc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldVlcMask) != 0
}

// ClearVlc Velocity
//
// ClearVlc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearVlc() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldVlcMask)
}

const (
	RegisterIntflagFieldMc0Shift = 4
	RegisterIntflagFieldMc0Mask  = 0x10
)

// GetMc0 Channel 0 Compare Match
func (r *RegisterIntflagType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldMc0Mask) != 0
}

// ClearMc0 Channel 0 Compare Match
//
// ClearMc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldMc0Mask)
}

const (
	RegisterIntflagFieldMc1Shift = 5
	RegisterIntflagFieldMc1Mask  = 0x20
)

// GetMc1 Channel 1 Compare Match
func (r *RegisterIntflagType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldMc1Mask) != 0
}

// ClearMc1 Channel 1 Compare Match
//
// ClearMc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldMc1Mask)
}

// RegisterStatusType Status
type RegisterStatusType uint16

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterStatusType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterStatusType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterStatusType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
	r.WaitWrite()
}

func (r *RegisterStatusType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldQerrShift = 0
	RegisterStatusFieldQerrMask  = 0x1
)

// GetQerr Quadrature Error Flag
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetQerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldQerrMask) != 0
}

// ClearQerr Quadrature Error Flag
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearQerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearQerr() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldQerrMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldIdxerrShift = 1
	RegisterStatusFieldIdxerrMask  = 0x2
)

// GetIdxerr Index Error Flag
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetIdxerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldIdxerrMask) != 0
}

// ClearIdxerr Index Error Flag
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearIdxerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearIdxerr() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldIdxerrMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldMperrShift = 2
	RegisterStatusFieldMperrMask  = 0x4
)

// GetMperr Missing Pulse Error flag
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetMperr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldMperrMask) != 0
}

// ClearMperr Missing Pulse Error flag
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearMperr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearMperr() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldMperrMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldWinerrShift = 4
	RegisterStatusFieldWinerrMask  = 0x10
)

// GetWinerr Window Error Flag
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetWinerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldWinerrMask) != 0
}

// ClearWinerr Window Error Flag
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearWinerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearWinerr() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldWinerrMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldHerrShift = 5
	RegisterStatusFieldHerrMask  = 0x20
)

// GetHerr Hall Error Flag
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetHerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldHerrMask) != 0
}

// ClearHerr Hall Error Flag
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearHerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearHerr() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldHerrMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldStopShift = 6
	RegisterStatusFieldStopMask  = 0x40
)

// GetStop Stop
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetStop() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldStopMask) != 0
}

const (
	RegisterStatusFieldDirShift = 7
	RegisterStatusFieldDirMask  = 0x80
)

// GetDir Direction Status Flag
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetDir() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldDirMask) != 0
}

const (
	RegisterStatusFieldPrescbufvShift = 8
	RegisterStatusFieldPrescbufvMask  = 0x100
)

// GetPrescbufv Prescaler Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetPrescbufv() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldPrescbufvMask) != 0
}

// ClearPrescbufv Prescaler Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearPrescbufv clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearPrescbufv() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldPrescbufvMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldFilterbufvShift = 9
	RegisterStatusFieldFilterbufvMask  = 0x200
)

// GetFilterbufv Filter Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetFilterbufv() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldFilterbufvMask) != 0
}

// ClearFilterbufv Filter Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearFilterbufv clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearFilterbufv() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldFilterbufvMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbufv0Shift = 12
	RegisterStatusFieldCcbufv0Mask  = 0x1000
)

// GetCcbufv0 Compare Channel 0 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbufv0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCcbufv0Mask) != 0
}

// ClearCcbufv0 Compare Channel 0 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbufv0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv0() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldCcbufv0Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbufv1Shift = 13
	RegisterStatusFieldCcbufv1Mask  = 0x2000
)

// GetCcbufv1 Compare Channel 1 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbufv1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCcbufv1Mask) != 0
}

// ClearCcbufv1 Compare Channel 1 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbufv1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv1() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldCcbufv1Mask)
	r.WaitWrite()
}

// RegisterStatusValue is a whole value of the STATUS register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterStatusValue uint16

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterStatusType) LoadValue() RegisterStatusValue {
	return RegisterStatusValue(volatile.LoadUint16((*uint16)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterStatusType) StoreValue(v RegisterStatusValue) {
	volatile.StoreUint16((*uint16)(r), uint16(v))
	r.WaitWrite()
}

// GetQerr returns the QERR field of v.
func (v RegisterStatusValue) GetQerr() bool {
	return v&RegisterStatusFieldQerrMask != 0
}

// WithQerr returns v with the QERR field set to value.
func (v RegisterStatusValue) WithQerr(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldQerrMask
	}
	return v &^ RegisterStatusFieldQerrMask
}

// GetIdxerr returns the IDXERR field of v.
func (v RegisterStatusValue) GetIdxerr() bool {
	return v&RegisterStatusFieldIdxerrMask != 0
}

// WithIdxerr returns v with the IDXERR field set to value.
func (v RegisterStatusValue) WithIdxerr(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldIdxerrMask
	}
	return v &^ RegisterStatusFieldIdxerrMask
}

// GetMperr returns the MPERR field of v.
func (v RegisterStatusValue) GetMperr() bool {
	return v&RegisterStatusFieldMperrMask != 0
}

// WithMperr returns v with the MPERR field set to value.
func (v RegisterStatusValue) WithMperr(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldMperrMask
	}
	return v &^ RegisterStatusFieldMperrMask
}

// GetWinerr returns the WINERR field of v.
func (v RegisterStatusValue) GetWinerr() bool {
	return v&RegisterStatusFieldWinerrMask != 0
}

// WithWinerr returns v with the WINERR field set to value.
func (v RegisterStatusValue) WithWinerr(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldWinerrMask
	}
	return v &^ RegisterStatusFieldWinerrMask
}

// GetHerr returns the HERR field of v.
func (v RegisterStatusValue) GetHerr() bool {
	return v&RegisterStatusFieldHerrMask != 0
}

// WithHerr returns v with the HERR field set to value.
func (v RegisterStatusValue) WithHerr(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldHerrMask
	}
	return v &^ RegisterStatusFieldHerrMask
}

// GetStop returns the STOP field of v.
func (v RegisterStatusValue) GetStop() bool {
	return v&RegisterStatusFieldStopMask != 0
}

// GetDir returns the DIR field of v.
func (v RegisterStatusValue) GetDir() bool {
	return v&RegisterStatusFieldDirMask != 0
}

// GetPrescbufv returns the PRESCBUFV field of v.
func (v RegisterStatusValue) GetPrescbufv() bool {
	return v&RegisterStatusFieldPrescbufvMask != 0
}

// WithPrescbufv returns v with the PRESCBUFV field set to value.
func (v RegisterStatusValue) WithPrescbufv(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldPrescbufvMask
	}
	return v &^ RegisterStatusFieldPrescbufvMask
}

// GetFilterbufv returns the FILTERBUFV field of v.
func (v RegisterStatusValue) GetFilterbufv() bool {
	return v&RegisterStatusFieldFilterbufvMask != 0
}

// WithFilterbufv returns v with the FILTERBUFV field set to value.
func (v RegisterStatusValue) WithFilterbufv(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldFilterbufvMask
	}
	return v &^ RegisterStatusFieldFilterbufvMask
}

// GetCcbufv0 returns the CCBUFV0 field of v.
func (v RegisterStatusValue) GetCcbufv0() bool {
	return v&RegisterStatusFieldCcbufv0Mask != 0
}

// WithCcbufv0 returns v with the CCBUFV0 field set to value.
func (v RegisterStatusValue) WithCcbufv0(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbufv0Mask
	}
	return v &^ RegisterStatusFieldCcbufv0Mask
}

// GetCcbufv1 returns the CCBUFV1 field of v.
func (v RegisterStatusValue) GetCcbufv1() bool {
	return v&RegisterStatusFieldCcbufv1Mask != 0
}

// WithCcbufv1 returns v with the CCBUFV1 field set to value.
func (v RegisterStatusValue) WithCcbufv1(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbufv1Mask
	}
	return v &^ RegisterStatusFieldCcbufv1Mask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.STATUS is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterStatusType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x8 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.STATUS is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterStatusType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x8 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterStatusType) StoreAndWait(value uint16) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterDbgctrlType Debug Control
type RegisterDbgctrlType uint8

func (r *RegisterDbgctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDbgctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDbgctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDbgctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDbgctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDbgctrlFieldDbgrunShift = 0
	RegisterDbgctrlFieldDbgrunMask  = 0x1
)

// GetDbgrun Debug Run Mode
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Debug Run Mode
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

// RegisterSyncbusyType Synchronization Status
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

// GetSwrst Software Reset Synchronization Busy
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable Enable Synchronization Busy
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldCtrlbShift = 2
	RegisterSyncbusyFieldCtrlbMask  = 0x4
)

// GetCtrlb Control B Synchronization Busy
func (r *RegisterSyncbusyType) GetCtrlb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCtrlbMask) != 0
}

const (
	RegisterSyncbusyFieldStatusShift = 3
	RegisterSyncbusyFieldStatusMask  = 0x8
)

// GetStatus Status Synchronization Busy
func (r *RegisterSyncbusyType) GetStatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldStatusMask) != 0
}

const (
	RegisterSyncbusyFieldPrescShift = 4
	RegisterSyncbusyFieldPrescMask  = 0x10
)

// GetPresc Prescaler Synchronization Busy
func (r *RegisterSyncbusyType) GetPresc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldPrescMask) != 0
}

const (
	RegisterSyncbusyFieldFilterShift = 5
	RegisterSyncbusyFieldFilterMask  = 0x20
)

// GetFilter Filter Synchronization Busy
func (r *RegisterSyncbusyType) GetFilter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldFilterMask) != 0
}

const (
	RegisterSyncbusyFieldCountShift = 6
	RegisterSyncbusyFieldCountMask  = 0x40
)

// GetCount Count Synchronization Busy
func (r *RegisterSyncbusyType) GetCount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCountMask) != 0
}

const (
	RegisterSyncbusyFieldCc0Shift = 7
	RegisterSyncbusyFieldCc0Mask  = 0x80
)

// GetCc0 Compare Channel 0 Synchronization Busy
func (r *RegisterSyncbusyType) GetCc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc0Mask) != 0
}

const (
	RegisterSyncbusyFieldCc1Shift = 8
	RegisterSyncbusyFieldCc1Mask  = 0x100
)

// GetCc1 Compare Channel 1 Synchronization Busy
func (r *RegisterSyncbusyType) GetCc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc1Mask) != 0
}

// RegisterPrescType Prescaler Value
type RegisterPrescType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPrescType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterPrescType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterPrescType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterPrescType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterPrescType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterPrescFieldPrescEnumType uint8

const (
	// RegisterPrescFieldPrescEnumDiv1 No division
	RegisterPrescFieldPrescEnumDiv1 RegisterPrescFieldPrescEnumType = 0x0

	// RegisterPrescFieldPrescEnumDiv2 Divide by 2
	RegisterPrescFieldPrescEnumDiv2 RegisterPrescFieldPrescEnumType = 0x1

	// RegisterPrescFieldPrescEnumDiv4 Divide by 4
	RegisterPrescFieldPrescEnumDiv4 RegisterPrescFieldPrescEnumType = 0x2

	// RegisterPrescFieldPrescEnumDiv8 Divide by 8
	RegisterPrescFieldPrescEnumDiv8 RegisterPrescFieldPrescEnumType = 0x3

	// RegisterPrescFieldPrescEnumDiv16 Divide by 16
	RegisterPrescFieldPrescEnumDiv16 RegisterPrescFieldPrescEnumType = 0x4

	// RegisterPrescFieldPrescEnumDiv32 Divide by 32
	RegisterPrescFieldPrescEnumDiv32 RegisterPrescFieldPrescEnumType = 0x5

	// RegisterPrescFieldPrescEnumDiv64 Divide by 64
	RegisterPrescFieldPrescEnumDiv64 RegisterPrescFieldPrescEnumType = 0x6

	// RegisterPrescFieldPrescEnumDiv128 Divide by 128
	RegisterPrescFieldPrescEnumDiv128 RegisterPrescFieldPrescEnumType = 0x7

	// RegisterPrescFieldPrescEnumDiv256 Divide by 256
	RegisterPrescFieldPrescEnumDiv256 RegisterPrescFieldPrescEnumType = 0x8

	// RegisterPrescFieldPrescEnumDiv512 Divide by 512
	RegisterPrescFieldPrescEnumDiv512 RegisterPrescFieldPrescEnumType = 0x9

	// RegisterPrescFieldPrescEnumDiv1024 Divide by 1024
	RegisterPrescFieldPrescEnumDiv1024 RegisterPrescFieldPrescEnumType = 0xa

	RegisterPrescFieldPrescShift = 0
	RegisterPrescFieldPrescMask  = 0xf
)

// GetPresc Prescaler Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPrescType) GetPresc() RegisterPrescFieldPrescEnumType {
	return RegisterPrescFieldPrescEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterPrescFieldPrescMask) >> RegisterPrescFieldPrescShift)
}

// SetPresc Prescaler Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPrescType) SetPresc(value RegisterPrescFieldPrescEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPrescFieldPrescMask)|(uint8(value)<<RegisterPrescFieldPrescShift))
	r.WaitWrite()
}

// RegisterPrescValue is a whole value of the PRESC register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterPrescValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterPrescType) LoadValue() RegisterPrescValue {
	return RegisterPrescValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterPrescType) StoreValue(v RegisterPrescValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetPresc returns the PRESC field of v.
func (v RegisterPrescValue) GetPresc() RegisterPrescFieldPrescEnumType {
	return RegisterPrescFieldPrescEnumType((v & RegisterPrescFieldPrescMask) >> RegisterPrescFieldPrescShift)
}

// WithPresc returns v with the PRESC field set to value.
func (v RegisterPrescValue) WithPresc(value RegisterPrescFieldPrescEnumType) RegisterPrescValue {
	return (v &^ RegisterPrescFieldPrescMask) | ((RegisterPrescValue(value) << RegisterPrescFieldPrescShift) & RegisterPrescFieldPrescMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.PRESC is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterPrescType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -4)))&0x10 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.PRESC is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterPrescType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -4)))&0x10 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterPrescType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterFilterType Filter Value
type RegisterFilterType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterFilterType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterFilterType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterFilterType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterFilterType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterFilterType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterFilterFieldFilterShift = 0
	RegisterFilterFieldFilterMask  = 0xff
)

// GetFilter Filter Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterFilterType) GetFilter() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterFilterFieldFilterMask) >> RegisterFilterFieldFilterShift)
}

// SetFilter Filter Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterFilterType) SetFilter(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterFilterFieldFilterMask)|(uint8(value)<<RegisterFilterFieldFilterShift))
	r.WaitWrite()
}

// RegisterFilterValue is a whole value of the FILTER register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterFilterValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterFilterType) LoadValue() RegisterFilterValue {
	return RegisterFilterValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterFilterType) StoreValue(v RegisterFilterValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetFilter returns the FILTER field of v.
func (v RegisterFilterValue) GetFilter() uint8 {
	return uint8((v & RegisterFilterFieldFilterMask) >> RegisterFilterFieldFilterShift)
}

// WithFilter returns v with the FILTER field set to value.
func (v RegisterFilterValue) WithFilter(value uint8) RegisterFilterValue {
	return (v &^ RegisterFilterFieldFilterMask) | ((RegisterFilterValue(value) << RegisterFilterFieldFilterShift) & RegisterFilterFieldFilterMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.FILTER is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterFilterType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -5)))&0x20 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.FILTER is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterFilterType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -5)))&0x20 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterFilterType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterPrescbufType Prescaler Buffer Value
type RegisterPrescbufType uint8

func (r *RegisterPrescbufType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPrescbufType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPrescbufType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPrescbufType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPrescbufType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterPrescbufFieldPrescbufEnumType uint8

const (
	// RegisterPrescbufFieldPrescbufEnumDiv1 No division
	RegisterPrescbufFieldPrescbufEnumDiv1 RegisterPrescbufFieldPrescbufEnumType = 0x0

	// RegisterPrescbufFieldPrescbufEnumDiv2 Divide by 2
	RegisterPrescbufFieldPrescbufEnumDiv2 RegisterPrescbufFieldPrescbufEnumType = 0x1

	// RegisterPrescbufFieldPrescbufEnumDiv4 Divide by 4
	RegisterPrescbufFieldPrescbufEnumDiv4 RegisterPrescbufFieldPrescbufEnumType = 0x2

	// RegisterPrescbufFieldPrescbufEnumDiv8 Divide by 8
	RegisterPrescbufFieldPrescbufEnumDiv8 RegisterPrescbufFieldPrescbufEnumType = 0x3

	// RegisterPrescbufFieldPrescbufEnumDiv16 Divide by 16
	RegisterPrescbufFieldPrescbufEnumDiv16 RegisterPrescbufFieldPrescbufEnumType = 0x4

	// RegisterPrescbufFieldPrescbufEnumDiv32 Divide by 32
	RegisterPrescbufFieldPrescbufEnumDiv32 RegisterPrescbufFieldPrescbufEnumType = 0x5

	// RegisterPrescbufFieldPrescbufEnumDiv64 Divide by 64
	RegisterPrescbufFieldPrescbufEnumDiv64 RegisterPrescbufFieldPrescbufEnumType = 0x6

	// RegisterPrescbufFieldPrescbufEnumDiv128 Divide by 128
	RegisterPrescbufFieldPrescbufEnumDiv128 RegisterPrescbufFieldPrescbufEnumType = 0x7

	// RegisterPrescbufFieldPrescbufEnumDiv256 Divide by 256
	RegisterPrescbufFieldPrescbufEnumDiv256 RegisterPrescbufFieldPrescbufEnumType = 0x8

	// RegisterPrescbufFieldPrescbufEnumDiv512 Divide by 512
	RegisterPrescbufFieldPrescbufEnumDiv512 RegisterPrescbufFieldPrescbufEnumType = 0x9

	// RegisterPrescbufFieldPrescbufEnumDiv1024 Divide by 1024
	RegisterPrescbufFieldPrescbufEnumDiv1024 RegisterPrescbufFieldPrescbufEnumType = 0xa

	RegisterPrescbufFieldPrescbufShift = 0
	RegisterPrescbufFieldPrescbufMask  = 0xf
)

// GetPrescbuf Prescaler Buffer Value
func (r *RegisterPrescbufType) GetPrescbuf() RegisterPrescbufFieldPrescbufEnumType {
	return RegisterPrescbufFieldPrescbufEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterPrescbufFieldPrescbufMask) >> RegisterPrescbufFieldPrescbufShift)
}

// SetPrescbuf Prescaler Buffer Value
func (r *RegisterPrescbufType) SetPrescbuf(value RegisterPrescbufFieldPrescbufEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPrescbufFieldPrescbufMask)|(uint8(value)<<RegisterPrescbufFieldPrescbufShift))
}

// RegisterFilterbufType Filter Buffer Value
type RegisterFilterbufType uint8

func (r *RegisterFilterbufType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterFilterbufType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterFilterbufType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterFilterbufType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterFilterbufType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterFilterbufFieldFilterbufShift = 0
	RegisterFilterbufFieldFilterbufMask  = 0xff
)

// GetFilterbuf Filter Buffer Value
func (r *RegisterFilterbufType) GetFilterbuf() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterFilterbufFieldFilterbufMask) >> RegisterFilterbufFieldFilterbufShift)
}

// SetFilterbuf Filter Buffer Value
func (r *RegisterFilterbufType) SetFilterbuf(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterFilterbufFieldFilterbufMask)|(uint8(value)<<RegisterFilterbufFieldFilterbufShift))
}

// RegisterCountType Counter Value
type RegisterCountType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterCountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterCountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterCountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCountFieldCountShift = 0
	RegisterCountFieldCountMask  = 0xffff
)

// GetCount Counter Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCountType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCountFieldCountMask) >> RegisterCountFieldCountShift)
}

// SetCount Counter Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCountType) SetCount(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCountFieldCountMask)|(uint32(value)<<RegisterCountFieldCountShift))
	r.WaitWrite()
}

// RegisterCountValue is a whole value of the COUNT register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCountValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCountType) LoadValue() RegisterCountValue {
	return RegisterCountValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCountType) StoreValue(v RegisterCountValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetCount returns the COUNT field of v.
func (v RegisterCountValue) GetCount() uint16 {
	return uint16((v & RegisterCountFieldCountMask) >> RegisterCountFieldCountShift)
}

// WithCount returns v with the COUNT field set to value.
func (v RegisterCountValue) WithCount(value uint16) RegisterCountValue {
	return (v &^ RegisterCountFieldCountMask) | ((RegisterCountValue(value) << RegisterCountFieldCountShift) & RegisterCountFieldCountMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.COUNT is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCountType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -12)))&0x40 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.COUNT is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCountType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -12)))&0x40 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCountType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCcType Channel n Compare Value
type RegisterCcType uint32

func (r *RegisterCcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcFieldCcShift = 0
	RegisterCcFieldCcMask  = 0xffff
)

// GetCc Channel Compare Value
func (r *RegisterCcType) GetCc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldCcMask) >> RegisterCcFieldCcShift)
}

// SetCc Channel Compare Value
func (r *RegisterCcType) SetCc(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldCcMask)|(uint32(value)<<RegisterCcFieldCcShift))
}

// RegisterCcbufType Channel Compare Buffer Value
type RegisterCcbufType uint32

func (r *RegisterCcbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcbufFieldCcbufShift = 0
	RegisterCcbufFieldCcbufMask  = 0xffff
)

// GetCcbuf Channel Compare Buffer Value
func (r *RegisterCcbufType) GetCcbuf() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCcbufFieldCcbufMask) >> RegisterCcbufFieldCcbufShift)
}

// SetCcbuf Channel Compare Buffer Value
func (r *RegisterCcbufType) SetCcbuf(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbufFieldCcbufMask)|(uint32(value)<<RegisterCcbufFieldCcbufShift))
}
