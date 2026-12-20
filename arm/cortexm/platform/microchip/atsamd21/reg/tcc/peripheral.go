//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package tcc

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Tcc0 = (*_tcc)(unsafe.Pointer(uintptr(0x42002000)))
	Tcc1 = (*_tcc)(unsafe.Pointer(uintptr(0x42002400)))
	Tcc2 = (*_tcc)(unsafe.Pointer(uintptr(0x42002800)))

	Instances = [3]*_tcc{
		Tcc0,
		Tcc1,
		Tcc2,
	}
)

type _tcc struct {
	Ctrla    RegisterCtrlaType
	Ctrlbclr RegisterCtrlbclrType
	Ctrlbset RegisterCtrlbsetType
	_        [2]byte
	Syncbusy RegisterSyncbusyType
	Fctrla   RegisterFctrlaType
	Fctrlb   RegisterFctrlbType
	Wexctrl  RegisterWexctrlType
	Drvctrl  RegisterDrvctrlType
	_        [2]byte
	Dbgctrl  RegisterDbgctrlType
	_        [1]byte
	Evctrl   RegisterEvctrlType
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Status   RegisterStatusType
	Count    RegisterCountType
	Patt     RegisterPattType
	_        [2]byte
	Wave     RegisterWaveType
	Per      RegisterPerType
	Cc       [4]RegisterCcType
	_        [16]byte
	Pattb    RegisterPattbType
	_        [2]byte
	Waveb    RegisterWavebType
	Perb     RegisterPerbType
	Ccb      [4]RegisterCcbType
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf007f62)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf007f62)&^mask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf007f62)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf007f60)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf007f60)&^RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldResolutionEnumType uint8

const (
	// RegisterCtrlaFieldResolutionEnumNone Dithering is disabled
	RegisterCtrlaFieldResolutionEnumNone RegisterCtrlaFieldResolutionEnumType = 0x0

	// RegisterCtrlaFieldResolutionEnumDith4 Dithering is done every 16 PWM frames
	RegisterCtrlaFieldResolutionEnumDith4 RegisterCtrlaFieldResolutionEnumType = 0x1

	// RegisterCtrlaFieldResolutionEnumDith5 Dithering is done every 32 PWM frames
	RegisterCtrlaFieldResolutionEnumDith5 RegisterCtrlaFieldResolutionEnumType = 0x2

	// RegisterCtrlaFieldResolutionEnumDith6 Dithering is done every 64 PWM frames
	RegisterCtrlaFieldResolutionEnumDith6 RegisterCtrlaFieldResolutionEnumType = 0x3

	RegisterCtrlaFieldResolutionShift = 5
	RegisterCtrlaFieldResolutionMask  = 0x60
)

// GetResolution Enhanced Resolution
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetResolution() RegisterCtrlaFieldResolutionEnumType {
	return RegisterCtrlaFieldResolutionEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldResolutionMask) >> RegisterCtrlaFieldResolutionShift)
}

// SetResolution Enhanced Resolution
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetResolution(value RegisterCtrlaFieldResolutionEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf007f02)|(uint32(value)<<RegisterCtrlaFieldResolutionShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldPrescalerEnumType uint8

const (
	// RegisterCtrlaFieldPrescalerEnumDiv1 No division
	RegisterCtrlaFieldPrescalerEnumDiv1 RegisterCtrlaFieldPrescalerEnumType = 0x0

	// RegisterCtrlaFieldPrescalerEnumDiv2 Divide by 2
	RegisterCtrlaFieldPrescalerEnumDiv2 RegisterCtrlaFieldPrescalerEnumType = 0x1

	// RegisterCtrlaFieldPrescalerEnumDiv4 Divide by 4
	RegisterCtrlaFieldPrescalerEnumDiv4 RegisterCtrlaFieldPrescalerEnumType = 0x2

	// RegisterCtrlaFieldPrescalerEnumDiv8 Divide by 8
	RegisterCtrlaFieldPrescalerEnumDiv8 RegisterCtrlaFieldPrescalerEnumType = 0x3

	// RegisterCtrlaFieldPrescalerEnumDiv16 Divide by 16
	RegisterCtrlaFieldPrescalerEnumDiv16 RegisterCtrlaFieldPrescalerEnumType = 0x4

	// RegisterCtrlaFieldPrescalerEnumDiv64 Divide by 64
	RegisterCtrlaFieldPrescalerEnumDiv64 RegisterCtrlaFieldPrescalerEnumType = 0x5

	// RegisterCtrlaFieldPrescalerEnumDiv256 Divide by 256
	RegisterCtrlaFieldPrescalerEnumDiv256 RegisterCtrlaFieldPrescalerEnumType = 0x6

	// RegisterCtrlaFieldPrescalerEnumDiv1024 Divide by 1024
	RegisterCtrlaFieldPrescalerEnumDiv1024 RegisterCtrlaFieldPrescalerEnumType = 0x7

	RegisterCtrlaFieldPrescalerShift = 8
	RegisterCtrlaFieldPrescalerMask  = 0x700
)

// GetPrescaler Prescaler
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPrescaler() RegisterCtrlaFieldPrescalerEnumType {
	return RegisterCtrlaFieldPrescalerEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPrescalerMask) >> RegisterCtrlaFieldPrescalerShift)
}

// SetPrescaler Prescaler
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPrescaler(value RegisterCtrlaFieldPrescalerEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf007862)|(uint32(value)<<RegisterCtrlaFieldPrescalerShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldRunstdbyShift = 11
	RegisterCtrlaFieldRunstdbyMask  = 0x800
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf007762)|RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf007762)&^RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldPrescsyncEnumType uint8

const (
	// RegisterCtrlaFieldPrescsyncEnumGclk Reload or reset counter on next GCLK
	RegisterCtrlaFieldPrescsyncEnumGclk RegisterCtrlaFieldPrescsyncEnumType = 0x0

	// RegisterCtrlaFieldPrescsyncEnumPresc Reload or reset counter on next prescaler clock
	RegisterCtrlaFieldPrescsyncEnumPresc RegisterCtrlaFieldPrescsyncEnumType = 0x1

	// RegisterCtrlaFieldPrescsyncEnumResync Reload or reset counter on next GCLK and reset prescaler counter
	RegisterCtrlaFieldPrescsyncEnumResync RegisterCtrlaFieldPrescsyncEnumType = 0x2

	RegisterCtrlaFieldPrescsyncShift = 12
	RegisterCtrlaFieldPrescsyncMask  = 0x3000
)

// GetPrescsync Prescaler and Counter Synchronization Selection
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPrescsync() RegisterCtrlaFieldPrescsyncEnumType {
	return RegisterCtrlaFieldPrescsyncEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPrescsyncMask) >> RegisterCtrlaFieldPrescsyncShift)
}

// SetPrescsync Prescaler and Counter Synchronization Selection
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPrescsync(value RegisterCtrlaFieldPrescsyncEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf004f62)|(uint32(value)<<RegisterCtrlaFieldPrescsyncShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldAlockShift = 14
	RegisterCtrlaFieldAlockMask  = 0x4000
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf003f62)|RegisterCtrlaFieldAlockMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf003f62)&^RegisterCtrlaFieldAlockMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldCpten0Shift = 24
	RegisterCtrlaFieldCpten0Mask  = 0x1000000
)

// GetCpten0 Capture Channel 0 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCpten0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCpten0Mask) != 0
}

// SetCpten0 Capture Channel 0 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCpten0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe007f62)|RegisterCtrlaFieldCpten0Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe007f62)&^RegisterCtrlaFieldCpten0Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldCpten1Shift = 25
	RegisterCtrlaFieldCpten1Mask  = 0x2000000
)

// GetCpten1 Capture Channel 1 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCpten1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCpten1Mask) != 0
}

// SetCpten1 Capture Channel 1 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCpten1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xd007f62)|RegisterCtrlaFieldCpten1Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xd007f62)&^RegisterCtrlaFieldCpten1Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldCpten2Shift = 26
	RegisterCtrlaFieldCpten2Mask  = 0x4000000
)

// GetCpten2 Capture Channel 2 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCpten2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCpten2Mask) != 0
}

// SetCpten2 Capture Channel 2 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCpten2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb007f62)|RegisterCtrlaFieldCpten2Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb007f62)&^RegisterCtrlaFieldCpten2Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldCpten3Shift = 27
	RegisterCtrlaFieldCpten3Mask  = 0x8000000
)

// GetCpten3 Capture Channel 3 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCpten3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCpten3Mask) != 0
}

// SetCpten3 Capture Channel 3 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCpten3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7007f62)|RegisterCtrlaFieldCpten3Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7007f62)&^RegisterCtrlaFieldCpten3Mask)
		r.WaitWrite()
	}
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

// GetResolution returns the RESOLUTION field of v.
func (v RegisterCtrlaValue) GetResolution() RegisterCtrlaFieldResolutionEnumType {
	return RegisterCtrlaFieldResolutionEnumType((v & RegisterCtrlaFieldResolutionMask) >> RegisterCtrlaFieldResolutionShift)
}

// WithResolution returns v with the RESOLUTION field set to value.
func (v RegisterCtrlaValue) WithResolution(value RegisterCtrlaFieldResolutionEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldResolutionMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldResolutionShift) & RegisterCtrlaFieldResolutionMask)
}

// GetPrescaler returns the PRESCALER field of v.
func (v RegisterCtrlaValue) GetPrescaler() RegisterCtrlaFieldPrescalerEnumType {
	return RegisterCtrlaFieldPrescalerEnumType((v & RegisterCtrlaFieldPrescalerMask) >> RegisterCtrlaFieldPrescalerShift)
}

// WithPrescaler returns v with the PRESCALER field set to value.
func (v RegisterCtrlaValue) WithPrescaler(value RegisterCtrlaFieldPrescalerEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldPrescalerMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldPrescalerShift) & RegisterCtrlaFieldPrescalerMask)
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

// GetPrescsync returns the PRESCSYNC field of v.
func (v RegisterCtrlaValue) GetPrescsync() RegisterCtrlaFieldPrescsyncEnumType {
	return RegisterCtrlaFieldPrescsyncEnumType((v & RegisterCtrlaFieldPrescsyncMask) >> RegisterCtrlaFieldPrescsyncShift)
}

// WithPrescsync returns v with the PRESCSYNC field set to value.
func (v RegisterCtrlaValue) WithPrescsync(value RegisterCtrlaFieldPrescsyncEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldPrescsyncMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldPrescsyncShift) & RegisterCtrlaFieldPrescsyncMask)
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

// GetCpten0 returns the CPTEN0 field of v.
func (v RegisterCtrlaValue) GetCpten0() bool {
	return v&RegisterCtrlaFieldCpten0Mask != 0
}

// WithCpten0 returns v with the CPTEN0 field set to value.
func (v RegisterCtrlaValue) WithCpten0(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCpten0Mask
	}
	return v &^ RegisterCtrlaFieldCpten0Mask
}

// GetCpten1 returns the CPTEN1 field of v.
func (v RegisterCtrlaValue) GetCpten1() bool {
	return v&RegisterCtrlaFieldCpten1Mask != 0
}

// WithCpten1 returns v with the CPTEN1 field set to value.
func (v RegisterCtrlaValue) WithCpten1(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCpten1Mask
	}
	return v &^ RegisterCtrlaFieldCpten1Mask
}

// GetCpten2 returns the CPTEN2 field of v.
func (v RegisterCtrlaValue) GetCpten2() bool {
	return v&RegisterCtrlaFieldCpten2Mask != 0
}

// WithCpten2 returns v with the CPTEN2 field set to value.
func (v RegisterCtrlaValue) WithCpten2(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCpten2Mask
	}
	return v &^ RegisterCtrlaFieldCpten2Mask
}

// GetCpten3 returns the CPTEN3 field of v.
func (v RegisterCtrlaValue) GetCpten3() bool {
	return v&RegisterCtrlaFieldCpten3Mask != 0
}

// WithCpten3 returns v with the CPTEN3 field set to value.
func (v RegisterCtrlaValue) WithCpten3(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCpten3Mask
	}
	return v &^ RegisterCtrlaFieldCpten3Mask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{SWRST, ENABLE} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 8)))&0x3 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{SWRST, ENABLE} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 8)))&0x3 == 0) {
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
	RegisterCtrlbclrFieldDirShift = 0
	RegisterCtrlbclrFieldDirMask  = 0x1
)

// GetDir Counter Direction
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbclrType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldDirMask) != 0
}

// ClearDir Counter Direction
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearDir clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbclrType) ClearDir() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbclrFieldDirMask)
	r.WaitWrite()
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

const (
	RegisterCtrlbclrFieldOneshotShift = 2
	RegisterCtrlbclrFieldOneshotMask  = 0x4
)

// GetOneshot One-Shot
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbclrType) GetOneshot() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldOneshotMask) != 0
}

// ClearOneshot One-Shot
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearOneshot clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbclrType) ClearOneshot() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbclrFieldOneshotMask)
	r.WaitWrite()
}

type RegisterCtrlbclrFieldIdxcmdEnumType uint8

const (
	// RegisterCtrlbclrFieldIdxcmdEnumDisable Command disabled: Index toggles between cycles A and B
	RegisterCtrlbclrFieldIdxcmdEnumDisable RegisterCtrlbclrFieldIdxcmdEnumType = 0x0

	// RegisterCtrlbclrFieldIdxcmdEnumSet Set index: cycle B will be forced in the next cycle
	RegisterCtrlbclrFieldIdxcmdEnumSet RegisterCtrlbclrFieldIdxcmdEnumType = 0x1

	// RegisterCtrlbclrFieldIdxcmdEnumClear Clear index: cycle A will be forced in the next cycle
	RegisterCtrlbclrFieldIdxcmdEnumClear RegisterCtrlbclrFieldIdxcmdEnumType = 0x2

	// RegisterCtrlbclrFieldIdxcmdEnumHold Hold index: the next cycle will be the same as the current cycle
	RegisterCtrlbclrFieldIdxcmdEnumHold RegisterCtrlbclrFieldIdxcmdEnumType = 0x3

	RegisterCtrlbclrFieldIdxcmdShift = 3
	RegisterCtrlbclrFieldIdxcmdMask  = 0x18
)

// GetIdxcmd Ramp Index Command
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbclrType) GetIdxcmd() RegisterCtrlbclrFieldIdxcmdEnumType {
	return RegisterCtrlbclrFieldIdxcmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldIdxcmdMask) >> RegisterCtrlbclrFieldIdxcmdShift)
}

// ClearIdxcmd Ramp Index Command
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearIdxcmd clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlbclrType) ClearIdxcmd(bits RegisterCtrlbclrFieldIdxcmdEnumType) {
	volatile.StoreUint8((*uint8)(r), ((uint8(bits) << RegisterCtrlbclrFieldIdxcmdShift) & RegisterCtrlbclrFieldIdxcmdMask))
	r.WaitWrite()
}

type RegisterCtrlbclrFieldCmdEnumType uint8

const (
	// RegisterCtrlbclrFieldCmdEnumNone No action
	RegisterCtrlbclrFieldCmdEnumNone RegisterCtrlbclrFieldCmdEnumType = 0x0

	// RegisterCtrlbclrFieldCmdEnumRetrigger Clear start, restart or retrigger
	RegisterCtrlbclrFieldCmdEnumRetrigger RegisterCtrlbclrFieldCmdEnumType = 0x1

	// RegisterCtrlbclrFieldCmdEnumStop Force stop
	RegisterCtrlbclrFieldCmdEnumStop RegisterCtrlbclrFieldCmdEnumType = 0x2

	// RegisterCtrlbclrFieldCmdEnumUpdate Force update of double buffered registers
	RegisterCtrlbclrFieldCmdEnumUpdate RegisterCtrlbclrFieldCmdEnumType = 0x3

	// RegisterCtrlbclrFieldCmdEnumReadsync Force COUNT read synchronization
	RegisterCtrlbclrFieldCmdEnumReadsync RegisterCtrlbclrFieldCmdEnumType = 0x4

	RegisterCtrlbclrFieldCmdShift = 5
	RegisterCtrlbclrFieldCmdMask  = 0xe0
)

// GetCmd TCC Command
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbclrType) GetCmd() RegisterCtrlbclrFieldCmdEnumType {
	return RegisterCtrlbclrFieldCmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldCmdMask) >> RegisterCtrlbclrFieldCmdShift)
}

// ClearCmd TCC Command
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

// GetDir returns the DIR field of v.
func (v RegisterCtrlbclrValue) GetDir() bool {
	return v&RegisterCtrlbclrFieldDirMask != 0
}

// WithDir returns v with the DIR field set to value.
func (v RegisterCtrlbclrValue) WithDir(value bool) RegisterCtrlbclrValue {
	if value {
		return v | RegisterCtrlbclrFieldDirMask
	}
	return v &^ RegisterCtrlbclrFieldDirMask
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

// GetOneshot returns the ONESHOT field of v.
func (v RegisterCtrlbclrValue) GetOneshot() bool {
	return v&RegisterCtrlbclrFieldOneshotMask != 0
}

// WithOneshot returns v with the ONESHOT field set to value.
func (v RegisterCtrlbclrValue) WithOneshot(value bool) RegisterCtrlbclrValue {
	if value {
		return v | RegisterCtrlbclrFieldOneshotMask
	}
	return v &^ RegisterCtrlbclrFieldOneshotMask
}

// GetIdxcmd returns the IDXCMD field of v.
func (v RegisterCtrlbclrValue) GetIdxcmd() RegisterCtrlbclrFieldIdxcmdEnumType {
	return RegisterCtrlbclrFieldIdxcmdEnumType((v & RegisterCtrlbclrFieldIdxcmdMask) >> RegisterCtrlbclrFieldIdxcmdShift)
}

// WithIdxcmd returns v with the IDXCMD field set to value.
func (v RegisterCtrlbclrValue) WithIdxcmd(value RegisterCtrlbclrFieldIdxcmdEnumType) RegisterCtrlbclrValue {
	return (v &^ RegisterCtrlbclrFieldIdxcmdMask) | ((RegisterCtrlbclrValue(value) << RegisterCtrlbclrFieldIdxcmdShift) & RegisterCtrlbclrFieldIdxcmdMask)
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
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.CTRLB is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlbclrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x4 == 0) {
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
	RegisterCtrlbsetFieldDirShift = 0
	RegisterCtrlbsetFieldDirMask  = 0x1
)

// GetDir Counter Direction
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbsetType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldDirMask) != 0
}

// SetDir Counter Direction
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetDir sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbsetType) SetDir() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbsetFieldDirMask)
	r.WaitWrite()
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

const (
	RegisterCtrlbsetFieldOneshotShift = 2
	RegisterCtrlbsetFieldOneshotMask  = 0x4
)

// GetOneshot One-Shot
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbsetType) GetOneshot() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldOneshotMask) != 0
}

// SetOneshot One-Shot
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetOneshot sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbsetType) SetOneshot() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbsetFieldOneshotMask)
	r.WaitWrite()
}

type RegisterCtrlbsetFieldIdxcmdEnumType uint8

const (
	// RegisterCtrlbsetFieldIdxcmdEnumDisable Command disabled: Index toggles between cycles A and B
	RegisterCtrlbsetFieldIdxcmdEnumDisable RegisterCtrlbsetFieldIdxcmdEnumType = 0x0

	// RegisterCtrlbsetFieldIdxcmdEnumSet Set index: cycle B will be forced in the next cycle
	RegisterCtrlbsetFieldIdxcmdEnumSet RegisterCtrlbsetFieldIdxcmdEnumType = 0x1

	// RegisterCtrlbsetFieldIdxcmdEnumClear Clear index: cycle A will be forced in the next cycle
	RegisterCtrlbsetFieldIdxcmdEnumClear RegisterCtrlbsetFieldIdxcmdEnumType = 0x2

	// RegisterCtrlbsetFieldIdxcmdEnumHold Hold index: the next cycle will be the same as the current cycle
	RegisterCtrlbsetFieldIdxcmdEnumHold RegisterCtrlbsetFieldIdxcmdEnumType = 0x3

	RegisterCtrlbsetFieldIdxcmdShift = 3
	RegisterCtrlbsetFieldIdxcmdMask  = 0x18
)

// GetIdxcmd Ramp Index Command
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbsetType) GetIdxcmd() RegisterCtrlbsetFieldIdxcmdEnumType {
	return RegisterCtrlbsetFieldIdxcmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldIdxcmdMask) >> RegisterCtrlbsetFieldIdxcmdShift)
}

// SetIdxcmd Ramp Index Command
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetIdxcmd sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlbsetType) SetIdxcmd(bits RegisterCtrlbsetFieldIdxcmdEnumType) {
	volatile.StoreUint8((*uint8)(r), ((uint8(bits) << RegisterCtrlbsetFieldIdxcmdShift) & RegisterCtrlbsetFieldIdxcmdMask))
	r.WaitWrite()
}

type RegisterCtrlbsetFieldCmdEnumType uint8

const (
	// RegisterCtrlbsetFieldCmdEnumNone No action
	RegisterCtrlbsetFieldCmdEnumNone RegisterCtrlbsetFieldCmdEnumType = 0x0

	// RegisterCtrlbsetFieldCmdEnumRetrigger Clear start, restart or retrigger
	RegisterCtrlbsetFieldCmdEnumRetrigger RegisterCtrlbsetFieldCmdEnumType = 0x1

	// RegisterCtrlbsetFieldCmdEnumStop Force stop
	RegisterCtrlbsetFieldCmdEnumStop RegisterCtrlbsetFieldCmdEnumType = 0x2

	// RegisterCtrlbsetFieldCmdEnumUpdate Force update of double buffered registers
	RegisterCtrlbsetFieldCmdEnumUpdate RegisterCtrlbsetFieldCmdEnumType = 0x3

	// RegisterCtrlbsetFieldCmdEnumReadsync Force COUNT read synchronization
	RegisterCtrlbsetFieldCmdEnumReadsync RegisterCtrlbsetFieldCmdEnumType = 0x4

	RegisterCtrlbsetFieldCmdShift = 5
	RegisterCtrlbsetFieldCmdMask  = 0xe0
)

// GetCmd TCC Command
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbsetType) GetCmd() RegisterCtrlbsetFieldCmdEnumType {
	return RegisterCtrlbsetFieldCmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldCmdMask) >> RegisterCtrlbsetFieldCmdShift)
}

// SetCmd TCC Command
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

// GetDir returns the DIR field of v.
func (v RegisterCtrlbsetValue) GetDir() bool {
	return v&RegisterCtrlbsetFieldDirMask != 0
}

// WithDir returns v with the DIR field set to value.
func (v RegisterCtrlbsetValue) WithDir(value bool) RegisterCtrlbsetValue {
	if value {
		return v | RegisterCtrlbsetFieldDirMask
	}
	return v &^ RegisterCtrlbsetFieldDirMask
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

// GetOneshot returns the ONESHOT field of v.
func (v RegisterCtrlbsetValue) GetOneshot() bool {
	return v&RegisterCtrlbsetFieldOneshotMask != 0
}

// WithOneshot returns v with the ONESHOT field set to value.
func (v RegisterCtrlbsetValue) WithOneshot(value bool) RegisterCtrlbsetValue {
	if value {
		return v | RegisterCtrlbsetFieldOneshotMask
	}
	return v &^ RegisterCtrlbsetFieldOneshotMask
}

// GetIdxcmd returns the IDXCMD field of v.
func (v RegisterCtrlbsetValue) GetIdxcmd() RegisterCtrlbsetFieldIdxcmdEnumType {
	return RegisterCtrlbsetFieldIdxcmdEnumType((v & RegisterCtrlbsetFieldIdxcmdMask) >> RegisterCtrlbsetFieldIdxcmdShift)
}

// WithIdxcmd returns v with the IDXCMD field set to value.
func (v RegisterCtrlbsetValue) WithIdxcmd(value RegisterCtrlbsetFieldIdxcmdEnumType) RegisterCtrlbsetValue {
	return (v &^ RegisterCtrlbsetFieldIdxcmdMask) | ((RegisterCtrlbsetValue(value) << RegisterCtrlbsetFieldIdxcmdShift) & RegisterCtrlbsetFieldIdxcmdMask)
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
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 3)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.CTRLB is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlbsetType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 3)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlbsetType) StoreAndWait(value uint8) {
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

// GetSwrst Swrst Busy
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable Enable Busy
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldCtrlbShift = 2
	RegisterSyncbusyFieldCtrlbMask  = 0x4
)

// GetCtrlb Ctrlb Busy
func (r *RegisterSyncbusyType) GetCtrlb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCtrlbMask) != 0
}

const (
	RegisterSyncbusyFieldStatusShift = 3
	RegisterSyncbusyFieldStatusMask  = 0x8
)

// GetStatus Status Busy
func (r *RegisterSyncbusyType) GetStatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldStatusMask) != 0
}

const (
	RegisterSyncbusyFieldCountShift = 4
	RegisterSyncbusyFieldCountMask  = 0x10
)

// GetCount Count Busy
func (r *RegisterSyncbusyType) GetCount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCountMask) != 0
}

const (
	RegisterSyncbusyFieldPattShift = 5
	RegisterSyncbusyFieldPattMask  = 0x20
)

// GetPatt Pattern Busy
func (r *RegisterSyncbusyType) GetPatt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldPattMask) != 0
}

const (
	RegisterSyncbusyFieldWaveShift = 6
	RegisterSyncbusyFieldWaveMask  = 0x40
)

// GetWave Wave Busy
func (r *RegisterSyncbusyType) GetWave() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldWaveMask) != 0
}

const (
	RegisterSyncbusyFieldPerShift = 7
	RegisterSyncbusyFieldPerMask  = 0x80
)

// GetPer Period busy
func (r *RegisterSyncbusyType) GetPer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldPerMask) != 0
}

const (
	RegisterSyncbusyFieldCc0Shift = 8
	RegisterSyncbusyFieldCc0Mask  = 0x100
)

// GetCc0 Compare Channel 0 Busy
func (r *RegisterSyncbusyType) GetCc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc0Mask) != 0
}

const (
	RegisterSyncbusyFieldCc1Shift = 9
	RegisterSyncbusyFieldCc1Mask  = 0x200
)

// GetCc1 Compare Channel 1 Busy
func (r *RegisterSyncbusyType) GetCc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc1Mask) != 0
}

const (
	RegisterSyncbusyFieldCc2Shift = 10
	RegisterSyncbusyFieldCc2Mask  = 0x400
)

// GetCc2 Compare Channel 2 Busy
func (r *RegisterSyncbusyType) GetCc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc2Mask) != 0
}

const (
	RegisterSyncbusyFieldCc3Shift = 11
	RegisterSyncbusyFieldCc3Mask  = 0x800
)

// GetCc3 Compare Channel 3 Busy
func (r *RegisterSyncbusyType) GetCc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc3Mask) != 0
}

const (
	RegisterSyncbusyFieldPattbShift = 16
	RegisterSyncbusyFieldPattbMask  = 0x10000
)

// GetPattb Pattern Buffer Busy
func (r *RegisterSyncbusyType) GetPattb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldPattbMask) != 0
}

const (
	RegisterSyncbusyFieldWavebShift = 17
	RegisterSyncbusyFieldWavebMask  = 0x20000
)

// GetWaveb Wave Buffer Busy
func (r *RegisterSyncbusyType) GetWaveb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldWavebMask) != 0
}

const (
	RegisterSyncbusyFieldPerbShift = 18
	RegisterSyncbusyFieldPerbMask  = 0x40000
)

// GetPerb Period Buffer Busy
func (r *RegisterSyncbusyType) GetPerb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldPerbMask) != 0
}

const (
	RegisterSyncbusyFieldCcb0Shift = 19
	RegisterSyncbusyFieldCcb0Mask  = 0x80000
)

// GetCcb0 Compare Channel Buffer 0 Busy
func (r *RegisterSyncbusyType) GetCcb0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCcb0Mask) != 0
}

const (
	RegisterSyncbusyFieldCcb1Shift = 20
	RegisterSyncbusyFieldCcb1Mask  = 0x100000
)

// GetCcb1 Compare Channel Buffer 1 Busy
func (r *RegisterSyncbusyType) GetCcb1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCcb1Mask) != 0
}

const (
	RegisterSyncbusyFieldCcb2Shift = 21
	RegisterSyncbusyFieldCcb2Mask  = 0x200000
)

// GetCcb2 Compare Channel Buffer 2 Busy
func (r *RegisterSyncbusyType) GetCcb2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCcb2Mask) != 0
}

const (
	RegisterSyncbusyFieldCcb3Shift = 22
	RegisterSyncbusyFieldCcb3Mask  = 0x400000
)

// GetCcb3 Compare Channel Buffer 3 Busy
func (r *RegisterSyncbusyType) GetCcb3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCcb3Mask) != 0
}

// RegisterFctrlaType Recoverable Fault A Configuration
type RegisterFctrlaType uint32

func (r *RegisterFctrlaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFctrlaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFctrlaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFctrlaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFctrlaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFctrlaFieldSrcEnumType uint8

const (
	// RegisterFctrlaFieldSrcEnumDisable Fault input disabled
	RegisterFctrlaFieldSrcEnumDisable RegisterFctrlaFieldSrcEnumType = 0x0

	// RegisterFctrlaFieldSrcEnumEnable MCEx (x=0,1) event input
	RegisterFctrlaFieldSrcEnumEnable RegisterFctrlaFieldSrcEnumType = 0x1

	// RegisterFctrlaFieldSrcEnumInvert Inverted MCEx (x=0,1) event input
	RegisterFctrlaFieldSrcEnumInvert RegisterFctrlaFieldSrcEnumType = 0x2

	// RegisterFctrlaFieldSrcEnumAltfault Alternate fault (A or B) state at the end of the previous period
	RegisterFctrlaFieldSrcEnumAltfault RegisterFctrlaFieldSrcEnumType = 0x3

	RegisterFctrlaFieldSrcShift = 0
	RegisterFctrlaFieldSrcMask  = 0x3
)

// GetSrc Fault A Source
func (r *RegisterFctrlaType) GetSrc() RegisterFctrlaFieldSrcEnumType {
	return RegisterFctrlaFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldSrcMask) >> RegisterFctrlaFieldSrcShift)
}

// SetSrc Fault A Source
func (r *RegisterFctrlaType) SetSrc(value RegisterFctrlaFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldSrcMask)|(uint32(value)<<RegisterFctrlaFieldSrcShift))
}

const (
	RegisterFctrlaFieldKeepShift = 3
	RegisterFctrlaFieldKeepMask  = 0x8
)

// GetKeep Fault A Keeper
func (r *RegisterFctrlaType) GetKeep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldKeepMask) != 0
}

// SetKeep Fault A Keeper
func (r *RegisterFctrlaType) SetKeep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFctrlaFieldKeepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldKeepMask)
	}
}

const (
	RegisterFctrlaFieldQualShift = 4
	RegisterFctrlaFieldQualMask  = 0x10
)

// GetQual Fault A Qualification
func (r *RegisterFctrlaType) GetQual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldQualMask) != 0
}

// SetQual Fault A Qualification
func (r *RegisterFctrlaType) SetQual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFctrlaFieldQualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldQualMask)
	}
}

type RegisterFctrlaFieldBlankEnumType uint8

const (
	// RegisterFctrlaFieldBlankEnumNone No blanking applied
	RegisterFctrlaFieldBlankEnumNone RegisterFctrlaFieldBlankEnumType = 0x0

	// RegisterFctrlaFieldBlankEnumRise Blanking applied from rising edge of the output waveform
	RegisterFctrlaFieldBlankEnumRise RegisterFctrlaFieldBlankEnumType = 0x1

	// RegisterFctrlaFieldBlankEnumFall Blanking applied from falling edge of the output waveform
	RegisterFctrlaFieldBlankEnumFall RegisterFctrlaFieldBlankEnumType = 0x2

	// RegisterFctrlaFieldBlankEnumBoth Blanking applied from each toggle of the output waveform
	RegisterFctrlaFieldBlankEnumBoth RegisterFctrlaFieldBlankEnumType = 0x3

	RegisterFctrlaFieldBlankShift = 5
	RegisterFctrlaFieldBlankMask  = 0x60
)

// GetBlank Fault A Blanking Mode
func (r *RegisterFctrlaType) GetBlank() RegisterFctrlaFieldBlankEnumType {
	return RegisterFctrlaFieldBlankEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldBlankMask) >> RegisterFctrlaFieldBlankShift)
}

// SetBlank Fault A Blanking Mode
func (r *RegisterFctrlaType) SetBlank(value RegisterFctrlaFieldBlankEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldBlankMask)|(uint32(value)<<RegisterFctrlaFieldBlankShift))
}

const (
	RegisterFctrlaFieldRestartShift = 7
	RegisterFctrlaFieldRestartMask  = 0x80
)

// GetRestart Fault A Restart
func (r *RegisterFctrlaType) GetRestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldRestartMask) != 0
}

// SetRestart Fault A Restart
func (r *RegisterFctrlaType) SetRestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFctrlaFieldRestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldRestartMask)
	}
}

type RegisterFctrlaFieldHaltEnumType uint8

const (
	// RegisterFctrlaFieldHaltEnumDisable Halt action disabled
	RegisterFctrlaFieldHaltEnumDisable RegisterFctrlaFieldHaltEnumType = 0x0

	// RegisterFctrlaFieldHaltEnumHw Hardware halt action
	RegisterFctrlaFieldHaltEnumHw RegisterFctrlaFieldHaltEnumType = 0x1

	// RegisterFctrlaFieldHaltEnumSw Software halt action
	RegisterFctrlaFieldHaltEnumSw RegisterFctrlaFieldHaltEnumType = 0x2

	// RegisterFctrlaFieldHaltEnumNr Non-recoverable fault
	RegisterFctrlaFieldHaltEnumNr RegisterFctrlaFieldHaltEnumType = 0x3

	RegisterFctrlaFieldHaltShift = 8
	RegisterFctrlaFieldHaltMask  = 0x300
)

// GetHalt Fault A Halt Mode
func (r *RegisterFctrlaType) GetHalt() RegisterFctrlaFieldHaltEnumType {
	return RegisterFctrlaFieldHaltEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldHaltMask) >> RegisterFctrlaFieldHaltShift)
}

// SetHalt Fault A Halt Mode
func (r *RegisterFctrlaType) SetHalt(value RegisterFctrlaFieldHaltEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldHaltMask)|(uint32(value)<<RegisterFctrlaFieldHaltShift))
}

type RegisterFctrlaFieldChselEnumType uint8

const (
	// RegisterFctrlaFieldChselEnumCc0 Capture value stored in channel 0
	RegisterFctrlaFieldChselEnumCc0 RegisterFctrlaFieldChselEnumType = 0x0

	// RegisterFctrlaFieldChselEnumCc1 Capture value stored in channel 1
	RegisterFctrlaFieldChselEnumCc1 RegisterFctrlaFieldChselEnumType = 0x1

	// RegisterFctrlaFieldChselEnumCc2 Capture value stored in channel 2
	RegisterFctrlaFieldChselEnumCc2 RegisterFctrlaFieldChselEnumType = 0x2

	// RegisterFctrlaFieldChselEnumCc3 Capture value stored in channel 3
	RegisterFctrlaFieldChselEnumCc3 RegisterFctrlaFieldChselEnumType = 0x3

	RegisterFctrlaFieldChselShift = 10
	RegisterFctrlaFieldChselMask  = 0xc00
)

// GetChsel Fault A Capture Channel
func (r *RegisterFctrlaType) GetChsel() RegisterFctrlaFieldChselEnumType {
	return RegisterFctrlaFieldChselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldChselMask) >> RegisterFctrlaFieldChselShift)
}

// SetChsel Fault A Capture Channel
func (r *RegisterFctrlaType) SetChsel(value RegisterFctrlaFieldChselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldChselMask)|(uint32(value)<<RegisterFctrlaFieldChselShift))
}

type RegisterFctrlaFieldCaptureEnumType uint8

const (
	// RegisterFctrlaFieldCaptureEnumDisable No capture
	RegisterFctrlaFieldCaptureEnumDisable RegisterFctrlaFieldCaptureEnumType = 0x0

	// RegisterFctrlaFieldCaptureEnumCapt Capture on fault
	RegisterFctrlaFieldCaptureEnumCapt RegisterFctrlaFieldCaptureEnumType = 0x1

	// RegisterFctrlaFieldCaptureEnumCaptmin Minimum capture
	RegisterFctrlaFieldCaptureEnumCaptmin RegisterFctrlaFieldCaptureEnumType = 0x2

	// RegisterFctrlaFieldCaptureEnumCaptmax Maximum capture
	RegisterFctrlaFieldCaptureEnumCaptmax RegisterFctrlaFieldCaptureEnumType = 0x3

	// RegisterFctrlaFieldCaptureEnumLocmin Minimum local detection
	RegisterFctrlaFieldCaptureEnumLocmin RegisterFctrlaFieldCaptureEnumType = 0x4

	// RegisterFctrlaFieldCaptureEnumLocmax Maximum local detection
	RegisterFctrlaFieldCaptureEnumLocmax RegisterFctrlaFieldCaptureEnumType = 0x5

	// RegisterFctrlaFieldCaptureEnumDeriv0 Minimum and maximum local detection
	RegisterFctrlaFieldCaptureEnumDeriv0 RegisterFctrlaFieldCaptureEnumType = 0x6

	RegisterFctrlaFieldCaptureShift = 12
	RegisterFctrlaFieldCaptureMask  = 0x7000
)

// GetCapture Fault A Capture Action
func (r *RegisterFctrlaType) GetCapture() RegisterFctrlaFieldCaptureEnumType {
	return RegisterFctrlaFieldCaptureEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldCaptureMask) >> RegisterFctrlaFieldCaptureShift)
}

// SetCapture Fault A Capture Action
func (r *RegisterFctrlaType) SetCapture(value RegisterFctrlaFieldCaptureEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldCaptureMask)|(uint32(value)<<RegisterFctrlaFieldCaptureShift))
}

const (
	RegisterFctrlaFieldBlankvalShift = 16
	RegisterFctrlaFieldBlankvalMask  = 0xff0000
)

// GetBlankval Fault A Blanking Time
func (r *RegisterFctrlaType) GetBlankval() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldBlankvalMask) >> RegisterFctrlaFieldBlankvalShift)
}

// SetBlankval Fault A Blanking Time
func (r *RegisterFctrlaType) SetBlankval(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldBlankvalMask)|(uint32(value)<<RegisterFctrlaFieldBlankvalShift))
}

const (
	RegisterFctrlaFieldFiltervalShift = 24
	RegisterFctrlaFieldFiltervalMask  = 0xf000000
)

// GetFilterval Fault A Filter Value
func (r *RegisterFctrlaType) GetFilterval() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldFiltervalMask) >> RegisterFctrlaFieldFiltervalShift)
}

// SetFilterval Fault A Filter Value
func (r *RegisterFctrlaType) SetFilterval(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldFiltervalMask)|(uint32(value)<<RegisterFctrlaFieldFiltervalShift))
}

// RegisterFctrlbType Recoverable Fault B Configuration
type RegisterFctrlbType uint32

func (r *RegisterFctrlbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFctrlbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFctrlbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFctrlbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFctrlbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFctrlbFieldSrcEnumType uint8

const (
	// RegisterFctrlbFieldSrcEnumDisable Fault input disabled
	RegisterFctrlbFieldSrcEnumDisable RegisterFctrlbFieldSrcEnumType = 0x0

	// RegisterFctrlbFieldSrcEnumEnable MCEx (x=0,1) event input
	RegisterFctrlbFieldSrcEnumEnable RegisterFctrlbFieldSrcEnumType = 0x1

	// RegisterFctrlbFieldSrcEnumInvert Inverted MCEx (x=0,1) event input
	RegisterFctrlbFieldSrcEnumInvert RegisterFctrlbFieldSrcEnumType = 0x2

	// RegisterFctrlbFieldSrcEnumAltfault Alternate fault (A or B) state at the end of the previous period
	RegisterFctrlbFieldSrcEnumAltfault RegisterFctrlbFieldSrcEnumType = 0x3

	RegisterFctrlbFieldSrcShift = 0
	RegisterFctrlbFieldSrcMask  = 0x3
)

// GetSrc Fault B Source
func (r *RegisterFctrlbType) GetSrc() RegisterFctrlbFieldSrcEnumType {
	return RegisterFctrlbFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldSrcMask) >> RegisterFctrlbFieldSrcShift)
}

// SetSrc Fault B Source
func (r *RegisterFctrlbType) SetSrc(value RegisterFctrlbFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldSrcMask)|(uint32(value)<<RegisterFctrlbFieldSrcShift))
}

const (
	RegisterFctrlbFieldKeepShift = 3
	RegisterFctrlbFieldKeepMask  = 0x8
)

// GetKeep Fault B Keeper
func (r *RegisterFctrlbType) GetKeep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldKeepMask) != 0
}

// SetKeep Fault B Keeper
func (r *RegisterFctrlbType) SetKeep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFctrlbFieldKeepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldKeepMask)
	}
}

const (
	RegisterFctrlbFieldQualShift = 4
	RegisterFctrlbFieldQualMask  = 0x10
)

// GetQual Fault B Qualification
func (r *RegisterFctrlbType) GetQual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldQualMask) != 0
}

// SetQual Fault B Qualification
func (r *RegisterFctrlbType) SetQual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFctrlbFieldQualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldQualMask)
	}
}

type RegisterFctrlbFieldBlankEnumType uint8

const (
	// RegisterFctrlbFieldBlankEnumNone No blanking applied
	RegisterFctrlbFieldBlankEnumNone RegisterFctrlbFieldBlankEnumType = 0x0

	// RegisterFctrlbFieldBlankEnumRise Blanking applied from rising edge of the output waveform
	RegisterFctrlbFieldBlankEnumRise RegisterFctrlbFieldBlankEnumType = 0x1

	// RegisterFctrlbFieldBlankEnumFall Blanking applied from falling edge of the output waveform
	RegisterFctrlbFieldBlankEnumFall RegisterFctrlbFieldBlankEnumType = 0x2

	// RegisterFctrlbFieldBlankEnumBoth Blanking applied from each toggle of the output waveform
	RegisterFctrlbFieldBlankEnumBoth RegisterFctrlbFieldBlankEnumType = 0x3

	RegisterFctrlbFieldBlankShift = 5
	RegisterFctrlbFieldBlankMask  = 0x60
)

// GetBlank Fault B Blanking Mode
func (r *RegisterFctrlbType) GetBlank() RegisterFctrlbFieldBlankEnumType {
	return RegisterFctrlbFieldBlankEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldBlankMask) >> RegisterFctrlbFieldBlankShift)
}

// SetBlank Fault B Blanking Mode
func (r *RegisterFctrlbType) SetBlank(value RegisterFctrlbFieldBlankEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldBlankMask)|(uint32(value)<<RegisterFctrlbFieldBlankShift))
}

const (
	RegisterFctrlbFieldRestartShift = 7
	RegisterFctrlbFieldRestartMask  = 0x80
)

// GetRestart Fault B Restart
func (r *RegisterFctrlbType) GetRestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldRestartMask) != 0
}

// SetRestart Fault B Restart
func (r *RegisterFctrlbType) SetRestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFctrlbFieldRestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldRestartMask)
	}
}

type RegisterFctrlbFieldHaltEnumType uint8

const (
	// RegisterFctrlbFieldHaltEnumDisable Halt action disabled
	RegisterFctrlbFieldHaltEnumDisable RegisterFctrlbFieldHaltEnumType = 0x0

	// RegisterFctrlbFieldHaltEnumHw Hardware halt action
	RegisterFctrlbFieldHaltEnumHw RegisterFctrlbFieldHaltEnumType = 0x1

	// RegisterFctrlbFieldHaltEnumSw Software halt action
	RegisterFctrlbFieldHaltEnumSw RegisterFctrlbFieldHaltEnumType = 0x2

	// RegisterFctrlbFieldHaltEnumNr Non-recoverable fault
	RegisterFctrlbFieldHaltEnumNr RegisterFctrlbFieldHaltEnumType = 0x3

	RegisterFctrlbFieldHaltShift = 8
	RegisterFctrlbFieldHaltMask  = 0x300
)

// GetHalt Fault B Halt Mode
func (r *RegisterFctrlbType) GetHalt() RegisterFctrlbFieldHaltEnumType {
	return RegisterFctrlbFieldHaltEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldHaltMask) >> RegisterFctrlbFieldHaltShift)
}

// SetHalt Fault B Halt Mode
func (r *RegisterFctrlbType) SetHalt(value RegisterFctrlbFieldHaltEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldHaltMask)|(uint32(value)<<RegisterFctrlbFieldHaltShift))
}

type RegisterFctrlbFieldChselEnumType uint8

const (
	// RegisterFctrlbFieldChselEnumCc0 Capture value stored in channel 0
	RegisterFctrlbFieldChselEnumCc0 RegisterFctrlbFieldChselEnumType = 0x0

	// RegisterFctrlbFieldChselEnumCc1 Capture value stored in channel 1
	RegisterFctrlbFieldChselEnumCc1 RegisterFctrlbFieldChselEnumType = 0x1

	// RegisterFctrlbFieldChselEnumCc2 Capture value stored in channel 2
	RegisterFctrlbFieldChselEnumCc2 RegisterFctrlbFieldChselEnumType = 0x2

	// RegisterFctrlbFieldChselEnumCc3 Capture value stored in channel 3
	RegisterFctrlbFieldChselEnumCc3 RegisterFctrlbFieldChselEnumType = 0x3

	RegisterFctrlbFieldChselShift = 10
	RegisterFctrlbFieldChselMask  = 0xc00
)

// GetChsel Fault B Capture Channel
func (r *RegisterFctrlbType) GetChsel() RegisterFctrlbFieldChselEnumType {
	return RegisterFctrlbFieldChselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldChselMask) >> RegisterFctrlbFieldChselShift)
}

// SetChsel Fault B Capture Channel
func (r *RegisterFctrlbType) SetChsel(value RegisterFctrlbFieldChselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldChselMask)|(uint32(value)<<RegisterFctrlbFieldChselShift))
}

type RegisterFctrlbFieldCaptureEnumType uint8

const (
	// RegisterFctrlbFieldCaptureEnumDisable No capture
	RegisterFctrlbFieldCaptureEnumDisable RegisterFctrlbFieldCaptureEnumType = 0x0

	// RegisterFctrlbFieldCaptureEnumCapt Capture on fault
	RegisterFctrlbFieldCaptureEnumCapt RegisterFctrlbFieldCaptureEnumType = 0x1

	// RegisterFctrlbFieldCaptureEnumCaptmin Minimum capture
	RegisterFctrlbFieldCaptureEnumCaptmin RegisterFctrlbFieldCaptureEnumType = 0x2

	// RegisterFctrlbFieldCaptureEnumCaptmax Maximum capture
	RegisterFctrlbFieldCaptureEnumCaptmax RegisterFctrlbFieldCaptureEnumType = 0x3

	// RegisterFctrlbFieldCaptureEnumLocmin Minimum local detection
	RegisterFctrlbFieldCaptureEnumLocmin RegisterFctrlbFieldCaptureEnumType = 0x4

	// RegisterFctrlbFieldCaptureEnumLocmax Maximum local detection
	RegisterFctrlbFieldCaptureEnumLocmax RegisterFctrlbFieldCaptureEnumType = 0x5

	// RegisterFctrlbFieldCaptureEnumDeriv0 Minimum and maximum local detection
	RegisterFctrlbFieldCaptureEnumDeriv0 RegisterFctrlbFieldCaptureEnumType = 0x6

	RegisterFctrlbFieldCaptureShift = 12
	RegisterFctrlbFieldCaptureMask  = 0x7000
)

// GetCapture Fault B Capture Action
func (r *RegisterFctrlbType) GetCapture() RegisterFctrlbFieldCaptureEnumType {
	return RegisterFctrlbFieldCaptureEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldCaptureMask) >> RegisterFctrlbFieldCaptureShift)
}

// SetCapture Fault B Capture Action
func (r *RegisterFctrlbType) SetCapture(value RegisterFctrlbFieldCaptureEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldCaptureMask)|(uint32(value)<<RegisterFctrlbFieldCaptureShift))
}

const (
	RegisterFctrlbFieldBlankvalShift = 16
	RegisterFctrlbFieldBlankvalMask  = 0xff0000
)

// GetBlankval Fault B Blanking Time
func (r *RegisterFctrlbType) GetBlankval() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldBlankvalMask) >> RegisterFctrlbFieldBlankvalShift)
}

// SetBlankval Fault B Blanking Time
func (r *RegisterFctrlbType) SetBlankval(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldBlankvalMask)|(uint32(value)<<RegisterFctrlbFieldBlankvalShift))
}

const (
	RegisterFctrlbFieldFiltervalShift = 24
	RegisterFctrlbFieldFiltervalMask  = 0xf000000
)

// GetFilterval Fault B Filter Value
func (r *RegisterFctrlbType) GetFilterval() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldFiltervalMask) >> RegisterFctrlbFieldFiltervalShift)
}

// SetFilterval Fault B Filter Value
func (r *RegisterFctrlbType) SetFilterval(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldFiltervalMask)|(uint32(value)<<RegisterFctrlbFieldFiltervalShift))
}

// RegisterWexctrlType Waveform Extension Configuration
type RegisterWexctrlType uint32

func (r *RegisterWexctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWexctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWexctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWexctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWexctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWexctrlFieldOtmxShift = 0
	RegisterWexctrlFieldOtmxMask  = 0x3
)

// GetOtmx Output Matrix
func (r *RegisterWexctrlType) GetOtmx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWexctrlFieldOtmxMask) >> RegisterWexctrlFieldOtmxShift)
}

// SetOtmx Output Matrix
func (r *RegisterWexctrlType) SetOtmx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWexctrlFieldOtmxMask)|(uint32(value)<<RegisterWexctrlFieldOtmxShift))
}

const (
	RegisterWexctrlFieldDtien0Shift = 8
	RegisterWexctrlFieldDtien0Mask  = 0x100
)

// GetDtien0 Dead-time Insertion Generator 0 Enable
func (r *RegisterWexctrlType) GetDtien0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWexctrlFieldDtien0Mask) != 0
}

// SetDtien0 Dead-time Insertion Generator 0 Enable
func (r *RegisterWexctrlType) SetDtien0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWexctrlFieldDtien0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWexctrlFieldDtien0Mask)
	}
}

const (
	RegisterWexctrlFieldDtien1Shift = 9
	RegisterWexctrlFieldDtien1Mask  = 0x200
)

// GetDtien1 Dead-time Insertion Generator 1 Enable
func (r *RegisterWexctrlType) GetDtien1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWexctrlFieldDtien1Mask) != 0
}

// SetDtien1 Dead-time Insertion Generator 1 Enable
func (r *RegisterWexctrlType) SetDtien1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWexctrlFieldDtien1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWexctrlFieldDtien1Mask)
	}
}

const (
	RegisterWexctrlFieldDtien2Shift = 10
	RegisterWexctrlFieldDtien2Mask  = 0x400
)

// GetDtien2 Dead-time Insertion Generator 2 Enable
func (r *RegisterWexctrlType) GetDtien2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWexctrlFieldDtien2Mask) != 0
}

// SetDtien2 Dead-time Insertion Generator 2 Enable
func (r *RegisterWexctrlType) SetDtien2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWexctrlFieldDtien2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWexctrlFieldDtien2Mask)
	}
}

const (
	RegisterWexctrlFieldDtien3Shift = 11
	RegisterWexctrlFieldDtien3Mask  = 0x800
)

// GetDtien3 Dead-time Insertion Generator 3 Enable
func (r *RegisterWexctrlType) GetDtien3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWexctrlFieldDtien3Mask) != 0
}

// SetDtien3 Dead-time Insertion Generator 3 Enable
func (r *RegisterWexctrlType) SetDtien3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWexctrlFieldDtien3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWexctrlFieldDtien3Mask)
	}
}

const (
	RegisterWexctrlFieldDtlsShift = 16
	RegisterWexctrlFieldDtlsMask  = 0xff0000
)

// GetDtls Dead-time Low Side Outputs Value
func (r *RegisterWexctrlType) GetDtls() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWexctrlFieldDtlsMask) >> RegisterWexctrlFieldDtlsShift)
}

// SetDtls Dead-time Low Side Outputs Value
func (r *RegisterWexctrlType) SetDtls(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWexctrlFieldDtlsMask)|(uint32(value)<<RegisterWexctrlFieldDtlsShift))
}

const (
	RegisterWexctrlFieldDthsShift = 24
	RegisterWexctrlFieldDthsMask  = 0xff000000
)

// GetDths Dead-time High Side Outputs Value
func (r *RegisterWexctrlType) GetDths() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWexctrlFieldDthsMask) >> RegisterWexctrlFieldDthsShift)
}

// SetDths Dead-time High Side Outputs Value
func (r *RegisterWexctrlType) SetDths(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWexctrlFieldDthsMask)|(uint32(value)<<RegisterWexctrlFieldDthsShift))
}

// RegisterDrvctrlType Driver Control
type RegisterDrvctrlType uint32

func (r *RegisterDrvctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDrvctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDrvctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDrvctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDrvctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDrvctrlFieldNre0Shift = 0
	RegisterDrvctrlFieldNre0Mask  = 0x1
)

// GetNre0 Non-Recoverable State 0 Output Enable
func (r *RegisterDrvctrlType) GetNre0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNre0Mask) != 0
}

// SetNre0 Non-Recoverable State 0 Output Enable
func (r *RegisterDrvctrlType) SetNre0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNre0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNre0Mask)
	}
}

const (
	RegisterDrvctrlFieldNre1Shift = 1
	RegisterDrvctrlFieldNre1Mask  = 0x2
)

// GetNre1 Non-Recoverable State 1 Output Enable
func (r *RegisterDrvctrlType) GetNre1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNre1Mask) != 0
}

// SetNre1 Non-Recoverable State 1 Output Enable
func (r *RegisterDrvctrlType) SetNre1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNre1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNre1Mask)
	}
}

const (
	RegisterDrvctrlFieldNre2Shift = 2
	RegisterDrvctrlFieldNre2Mask  = 0x4
)

// GetNre2 Non-Recoverable State 2 Output Enable
func (r *RegisterDrvctrlType) GetNre2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNre2Mask) != 0
}

// SetNre2 Non-Recoverable State 2 Output Enable
func (r *RegisterDrvctrlType) SetNre2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNre2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNre2Mask)
	}
}

const (
	RegisterDrvctrlFieldNre3Shift = 3
	RegisterDrvctrlFieldNre3Mask  = 0x8
)

// GetNre3 Non-Recoverable State 3 Output Enable
func (r *RegisterDrvctrlType) GetNre3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNre3Mask) != 0
}

// SetNre3 Non-Recoverable State 3 Output Enable
func (r *RegisterDrvctrlType) SetNre3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNre3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNre3Mask)
	}
}

const (
	RegisterDrvctrlFieldNre4Shift = 4
	RegisterDrvctrlFieldNre4Mask  = 0x10
)

// GetNre4 Non-Recoverable State 4 Output Enable
func (r *RegisterDrvctrlType) GetNre4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNre4Mask) != 0
}

// SetNre4 Non-Recoverable State 4 Output Enable
func (r *RegisterDrvctrlType) SetNre4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNre4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNre4Mask)
	}
}

const (
	RegisterDrvctrlFieldNre5Shift = 5
	RegisterDrvctrlFieldNre5Mask  = 0x20
)

// GetNre5 Non-Recoverable State 5 Output Enable
func (r *RegisterDrvctrlType) GetNre5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNre5Mask) != 0
}

// SetNre5 Non-Recoverable State 5 Output Enable
func (r *RegisterDrvctrlType) SetNre5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNre5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNre5Mask)
	}
}

const (
	RegisterDrvctrlFieldNre6Shift = 6
	RegisterDrvctrlFieldNre6Mask  = 0x40
)

// GetNre6 Non-Recoverable State 6 Output Enable
func (r *RegisterDrvctrlType) GetNre6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNre6Mask) != 0
}

// SetNre6 Non-Recoverable State 6 Output Enable
func (r *RegisterDrvctrlType) SetNre6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNre6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNre6Mask)
	}
}

const (
	RegisterDrvctrlFieldNre7Shift = 7
	RegisterDrvctrlFieldNre7Mask  = 0x80
)

// GetNre7 Non-Recoverable State 7 Output Enable
func (r *RegisterDrvctrlType) GetNre7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNre7Mask) != 0
}

// SetNre7 Non-Recoverable State 7 Output Enable
func (r *RegisterDrvctrlType) SetNre7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNre7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNre7Mask)
	}
}

const (
	RegisterDrvctrlFieldNrv0Shift = 8
	RegisterDrvctrlFieldNrv0Mask  = 0x100
)

// GetNrv0 Non-Recoverable State 0 Output Value
func (r *RegisterDrvctrlType) GetNrv0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNrv0Mask) != 0
}

// SetNrv0 Non-Recoverable State 0 Output Value
func (r *RegisterDrvctrlType) SetNrv0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNrv0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNrv0Mask)
	}
}

const (
	RegisterDrvctrlFieldNrv1Shift = 9
	RegisterDrvctrlFieldNrv1Mask  = 0x200
)

// GetNrv1 Non-Recoverable State 1 Output Value
func (r *RegisterDrvctrlType) GetNrv1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNrv1Mask) != 0
}

// SetNrv1 Non-Recoverable State 1 Output Value
func (r *RegisterDrvctrlType) SetNrv1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNrv1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNrv1Mask)
	}
}

const (
	RegisterDrvctrlFieldNrv2Shift = 10
	RegisterDrvctrlFieldNrv2Mask  = 0x400
)

// GetNrv2 Non-Recoverable State 2 Output Value
func (r *RegisterDrvctrlType) GetNrv2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNrv2Mask) != 0
}

// SetNrv2 Non-Recoverable State 2 Output Value
func (r *RegisterDrvctrlType) SetNrv2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNrv2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNrv2Mask)
	}
}

const (
	RegisterDrvctrlFieldNrv3Shift = 11
	RegisterDrvctrlFieldNrv3Mask  = 0x800
)

// GetNrv3 Non-Recoverable State 3 Output Value
func (r *RegisterDrvctrlType) GetNrv3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNrv3Mask) != 0
}

// SetNrv3 Non-Recoverable State 3 Output Value
func (r *RegisterDrvctrlType) SetNrv3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNrv3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNrv3Mask)
	}
}

const (
	RegisterDrvctrlFieldNrv4Shift = 12
	RegisterDrvctrlFieldNrv4Mask  = 0x1000
)

// GetNrv4 Non-Recoverable State 4 Output Value
func (r *RegisterDrvctrlType) GetNrv4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNrv4Mask) != 0
}

// SetNrv4 Non-Recoverable State 4 Output Value
func (r *RegisterDrvctrlType) SetNrv4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNrv4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNrv4Mask)
	}
}

const (
	RegisterDrvctrlFieldNrv5Shift = 13
	RegisterDrvctrlFieldNrv5Mask  = 0x2000
)

// GetNrv5 Non-Recoverable State 5 Output Value
func (r *RegisterDrvctrlType) GetNrv5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNrv5Mask) != 0
}

// SetNrv5 Non-Recoverable State 5 Output Value
func (r *RegisterDrvctrlType) SetNrv5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNrv5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNrv5Mask)
	}
}

const (
	RegisterDrvctrlFieldNrv6Shift = 14
	RegisterDrvctrlFieldNrv6Mask  = 0x4000
)

// GetNrv6 Non-Recoverable State 6 Output Value
func (r *RegisterDrvctrlType) GetNrv6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNrv6Mask) != 0
}

// SetNrv6 Non-Recoverable State 6 Output Value
func (r *RegisterDrvctrlType) SetNrv6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNrv6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNrv6Mask)
	}
}

const (
	RegisterDrvctrlFieldNrv7Shift = 15
	RegisterDrvctrlFieldNrv7Mask  = 0x8000
)

// GetNrv7 Non-Recoverable State 7 Output Value
func (r *RegisterDrvctrlType) GetNrv7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldNrv7Mask) != 0
}

// SetNrv7 Non-Recoverable State 7 Output Value
func (r *RegisterDrvctrlType) SetNrv7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldNrv7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldNrv7Mask)
	}
}

const (
	RegisterDrvctrlFieldInven0Shift = 16
	RegisterDrvctrlFieldInven0Mask  = 0x10000
)

// GetInven0 Output Waveform 0 Inversion
func (r *RegisterDrvctrlType) GetInven0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldInven0Mask) != 0
}

// SetInven0 Output Waveform 0 Inversion
func (r *RegisterDrvctrlType) SetInven0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldInven0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldInven0Mask)
	}
}

const (
	RegisterDrvctrlFieldInven1Shift = 17
	RegisterDrvctrlFieldInven1Mask  = 0x20000
)

// GetInven1 Output Waveform 1 Inversion
func (r *RegisterDrvctrlType) GetInven1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldInven1Mask) != 0
}

// SetInven1 Output Waveform 1 Inversion
func (r *RegisterDrvctrlType) SetInven1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldInven1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldInven1Mask)
	}
}

const (
	RegisterDrvctrlFieldInven2Shift = 18
	RegisterDrvctrlFieldInven2Mask  = 0x40000
)

// GetInven2 Output Waveform 2 Inversion
func (r *RegisterDrvctrlType) GetInven2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldInven2Mask) != 0
}

// SetInven2 Output Waveform 2 Inversion
func (r *RegisterDrvctrlType) SetInven2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldInven2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldInven2Mask)
	}
}

const (
	RegisterDrvctrlFieldInven3Shift = 19
	RegisterDrvctrlFieldInven3Mask  = 0x80000
)

// GetInven3 Output Waveform 3 Inversion
func (r *RegisterDrvctrlType) GetInven3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldInven3Mask) != 0
}

// SetInven3 Output Waveform 3 Inversion
func (r *RegisterDrvctrlType) SetInven3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldInven3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldInven3Mask)
	}
}

const (
	RegisterDrvctrlFieldInven4Shift = 20
	RegisterDrvctrlFieldInven4Mask  = 0x100000
)

// GetInven4 Output Waveform 4 Inversion
func (r *RegisterDrvctrlType) GetInven4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldInven4Mask) != 0
}

// SetInven4 Output Waveform 4 Inversion
func (r *RegisterDrvctrlType) SetInven4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldInven4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldInven4Mask)
	}
}

const (
	RegisterDrvctrlFieldInven5Shift = 21
	RegisterDrvctrlFieldInven5Mask  = 0x200000
)

// GetInven5 Output Waveform 5 Inversion
func (r *RegisterDrvctrlType) GetInven5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldInven5Mask) != 0
}

// SetInven5 Output Waveform 5 Inversion
func (r *RegisterDrvctrlType) SetInven5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldInven5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldInven5Mask)
	}
}

const (
	RegisterDrvctrlFieldInven6Shift = 22
	RegisterDrvctrlFieldInven6Mask  = 0x400000
)

// GetInven6 Output Waveform 6 Inversion
func (r *RegisterDrvctrlType) GetInven6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldInven6Mask) != 0
}

// SetInven6 Output Waveform 6 Inversion
func (r *RegisterDrvctrlType) SetInven6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldInven6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldInven6Mask)
	}
}

const (
	RegisterDrvctrlFieldInven7Shift = 23
	RegisterDrvctrlFieldInven7Mask  = 0x800000
)

// GetInven7 Output Waveform 7 Inversion
func (r *RegisterDrvctrlType) GetInven7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldInven7Mask) != 0
}

// SetInven7 Output Waveform 7 Inversion
func (r *RegisterDrvctrlType) SetInven7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDrvctrlFieldInven7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldInven7Mask)
	}
}

const (
	RegisterDrvctrlFieldFilterval0Shift = 24
	RegisterDrvctrlFieldFilterval0Mask  = 0xf000000
)

// GetFilterval0 Non-Recoverable Fault Input 0 Filter Value
func (r *RegisterDrvctrlType) GetFilterval0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldFilterval0Mask) >> RegisterDrvctrlFieldFilterval0Shift)
}

// SetFilterval0 Non-Recoverable Fault Input 0 Filter Value
func (r *RegisterDrvctrlType) SetFilterval0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldFilterval0Mask)|(uint32(value)<<RegisterDrvctrlFieldFilterval0Shift))
}

const (
	RegisterDrvctrlFieldFilterval1Shift = 28
	RegisterDrvctrlFieldFilterval1Mask  = 0xf0000000
)

// GetFilterval1 Non-Recoverable Fault Input 1 Filter Value
func (r *RegisterDrvctrlType) GetFilterval1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDrvctrlFieldFilterval1Mask) >> RegisterDrvctrlFieldFilterval1Shift)
}

// SetFilterval1 Non-Recoverable Fault Input 1 Filter Value
func (r *RegisterDrvctrlType) SetFilterval1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDrvctrlFieldFilterval1Mask)|(uint32(value)<<RegisterDrvctrlFieldFilterval1Shift))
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

// GetDbgrun Debug Running Mode
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Debug Running Mode
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

const (
	RegisterDbgctrlFieldFddbdShift = 2
	RegisterDbgctrlFieldFddbdMask  = 0x4
)

// GetFddbd Fault Detection on Debug Break Detection
func (r *RegisterDbgctrlType) GetFddbd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldFddbdMask) != 0
}

// SetFddbd Fault Detection on Debug Break Detection
func (r *RegisterDbgctrlType) SetFddbd(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldFddbdMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldFddbdMask)
	}
}

// RegisterEvctrlType Event Control
type RegisterEvctrlType uint32

func (r *RegisterEvctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEvctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEvctrlFieldEvact0EnumType uint8

const (
	// RegisterEvctrlFieldEvact0EnumOff Event action disabled
	RegisterEvctrlFieldEvact0EnumOff RegisterEvctrlFieldEvact0EnumType = 0x0

	// RegisterEvctrlFieldEvact0EnumRetrigger Start, restart or re-trigger counter on event
	RegisterEvctrlFieldEvact0EnumRetrigger RegisterEvctrlFieldEvact0EnumType = 0x1

	// RegisterEvctrlFieldEvact0EnumCountev Count on event
	RegisterEvctrlFieldEvact0EnumCountev RegisterEvctrlFieldEvact0EnumType = 0x2

	// RegisterEvctrlFieldEvact0EnumStart Start counter on event
	RegisterEvctrlFieldEvact0EnumStart RegisterEvctrlFieldEvact0EnumType = 0x3

	// RegisterEvctrlFieldEvact0EnumInc Increment counter on event
	RegisterEvctrlFieldEvact0EnumInc RegisterEvctrlFieldEvact0EnumType = 0x4

	// RegisterEvctrlFieldEvact0EnumCount Count on active state of asynchronous event
	RegisterEvctrlFieldEvact0EnumCount RegisterEvctrlFieldEvact0EnumType = 0x5

	// RegisterEvctrlFieldEvact0EnumFault Non-recoverable fault
	RegisterEvctrlFieldEvact0EnumFault RegisterEvctrlFieldEvact0EnumType = 0x7

	RegisterEvctrlFieldEvact0Shift = 0
	RegisterEvctrlFieldEvact0Mask  = 0x7
)

// GetEvact0 Timer/counter Input Event0 Action
func (r *RegisterEvctrlType) GetEvact0() RegisterEvctrlFieldEvact0EnumType {
	return RegisterEvctrlFieldEvact0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldEvact0Mask) >> RegisterEvctrlFieldEvact0Shift)
}

// SetEvact0 Timer/counter Input Event0 Action
func (r *RegisterEvctrlType) SetEvact0(value RegisterEvctrlFieldEvact0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldEvact0Mask)|(uint32(value)<<RegisterEvctrlFieldEvact0Shift))
}

type RegisterEvctrlFieldEvact1EnumType uint8

const (
	// RegisterEvctrlFieldEvact1EnumOff Event action disabled
	RegisterEvctrlFieldEvact1EnumOff RegisterEvctrlFieldEvact1EnumType = 0x0

	// RegisterEvctrlFieldEvact1EnumRetrigger Re-trigger counter on event
	RegisterEvctrlFieldEvact1EnumRetrigger RegisterEvctrlFieldEvact1EnumType = 0x1

	// RegisterEvctrlFieldEvact1EnumDir Direction control
	RegisterEvctrlFieldEvact1EnumDir RegisterEvctrlFieldEvact1EnumType = 0x2

	// RegisterEvctrlFieldEvact1EnumStop Stop counter on event
	RegisterEvctrlFieldEvact1EnumStop RegisterEvctrlFieldEvact1EnumType = 0x3

	// RegisterEvctrlFieldEvact1EnumDec Decrement counter on event
	RegisterEvctrlFieldEvact1EnumDec RegisterEvctrlFieldEvact1EnumType = 0x4

	// RegisterEvctrlFieldEvact1EnumPpw Period capture value in CC0 register, pulse width capture value in CC1 register
	RegisterEvctrlFieldEvact1EnumPpw RegisterEvctrlFieldEvact1EnumType = 0x5

	// RegisterEvctrlFieldEvact1EnumPwp Period capture value in CC1 register, pulse width capture value in CC0 register
	RegisterEvctrlFieldEvact1EnumPwp RegisterEvctrlFieldEvact1EnumType = 0x6

	// RegisterEvctrlFieldEvact1EnumFault Non-recoverable fault
	RegisterEvctrlFieldEvact1EnumFault RegisterEvctrlFieldEvact1EnumType = 0x7

	RegisterEvctrlFieldEvact1Shift = 3
	RegisterEvctrlFieldEvact1Mask  = 0x38
)

// GetEvact1 Timer/counter Input Event1 Action
func (r *RegisterEvctrlType) GetEvact1() RegisterEvctrlFieldEvact1EnumType {
	return RegisterEvctrlFieldEvact1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldEvact1Mask) >> RegisterEvctrlFieldEvact1Shift)
}

// SetEvact1 Timer/counter Input Event1 Action
func (r *RegisterEvctrlType) SetEvact1(value RegisterEvctrlFieldEvact1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldEvact1Mask)|(uint32(value)<<RegisterEvctrlFieldEvact1Shift))
}

type RegisterEvctrlFieldCntselEnumType uint8

const (
	// RegisterEvctrlFieldCntselEnumStart An interrupt/event is generated when a new counter cycle starts
	RegisterEvctrlFieldCntselEnumStart RegisterEvctrlFieldCntselEnumType = 0x0

	// RegisterEvctrlFieldCntselEnumEnd An interrupt/event is generated when a counter cycle ends
	RegisterEvctrlFieldCntselEnumEnd RegisterEvctrlFieldCntselEnumType = 0x1

	// RegisterEvctrlFieldCntselEnumBetween An interrupt/event is generated when a counter cycle ends, except for the first and last cycles
	RegisterEvctrlFieldCntselEnumBetween RegisterEvctrlFieldCntselEnumType = 0x2

	// RegisterEvctrlFieldCntselEnumBoundary An interrupt/event is generated when a new counter cycle starts or a counter cycle ends
	RegisterEvctrlFieldCntselEnumBoundary RegisterEvctrlFieldCntselEnumType = 0x3

	RegisterEvctrlFieldCntselShift = 6
	RegisterEvctrlFieldCntselMask  = 0xc0
)

// GetCntsel Timer/counter Output Event Mode
func (r *RegisterEvctrlType) GetCntsel() RegisterEvctrlFieldCntselEnumType {
	return RegisterEvctrlFieldCntselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldCntselMask) >> RegisterEvctrlFieldCntselShift)
}

// SetCntsel Timer/counter Output Event Mode
func (r *RegisterEvctrlType) SetCntsel(value RegisterEvctrlFieldCntselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldCntselMask)|(uint32(value)<<RegisterEvctrlFieldCntselShift))
}

const (
	RegisterEvctrlFieldOvfeoShift = 8
	RegisterEvctrlFieldOvfeoMask  = 0x100
)

// GetOvfeo Overflow/Underflow Output Event Enable
func (r *RegisterEvctrlType) GetOvfeo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldOvfeoMask) != 0
}

// SetOvfeo Overflow/Underflow Output Event Enable
func (r *RegisterEvctrlType) SetOvfeo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldOvfeoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldOvfeoMask)
	}
}

const (
	RegisterEvctrlFieldTrgeoShift = 9
	RegisterEvctrlFieldTrgeoMask  = 0x200
)

// GetTrgeo Retrigger Output Event Enable
func (r *RegisterEvctrlType) GetTrgeo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldTrgeoMask) != 0
}

// SetTrgeo Retrigger Output Event Enable
func (r *RegisterEvctrlType) SetTrgeo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldTrgeoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldTrgeoMask)
	}
}

const (
	RegisterEvctrlFieldCnteoShift = 10
	RegisterEvctrlFieldCnteoMask  = 0x400
)

// GetCnteo Timer/counter Output Event Enable
func (r *RegisterEvctrlType) GetCnteo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldCnteoMask) != 0
}

// SetCnteo Timer/counter Output Event Enable
func (r *RegisterEvctrlType) SetCnteo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldCnteoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldCnteoMask)
	}
}

const (
	RegisterEvctrlFieldTcinv0Shift = 12
	RegisterEvctrlFieldTcinv0Mask  = 0x1000
)

// GetTcinv0 Inverted Event 0 Input Enable
func (r *RegisterEvctrlType) GetTcinv0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldTcinv0Mask) != 0
}

// SetTcinv0 Inverted Event 0 Input Enable
func (r *RegisterEvctrlType) SetTcinv0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldTcinv0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldTcinv0Mask)
	}
}

const (
	RegisterEvctrlFieldTcinv1Shift = 13
	RegisterEvctrlFieldTcinv1Mask  = 0x2000
)

// GetTcinv1 Inverted Event 1 Input Enable
func (r *RegisterEvctrlType) GetTcinv1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldTcinv1Mask) != 0
}

// SetTcinv1 Inverted Event 1 Input Enable
func (r *RegisterEvctrlType) SetTcinv1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldTcinv1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldTcinv1Mask)
	}
}

const (
	RegisterEvctrlFieldTcei0Shift = 14
	RegisterEvctrlFieldTcei0Mask  = 0x4000
)

// GetTcei0 Timer/counter Event 0 Input Enable
func (r *RegisterEvctrlType) GetTcei0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldTcei0Mask) != 0
}

// SetTcei0 Timer/counter Event 0 Input Enable
func (r *RegisterEvctrlType) SetTcei0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldTcei0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldTcei0Mask)
	}
}

const (
	RegisterEvctrlFieldTcei1Shift = 15
	RegisterEvctrlFieldTcei1Mask  = 0x8000
)

// GetTcei1 Timer/counter Event 1 Input Enable
func (r *RegisterEvctrlType) GetTcei1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldTcei1Mask) != 0
}

// SetTcei1 Timer/counter Event 1 Input Enable
func (r *RegisterEvctrlType) SetTcei1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldTcei1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldTcei1Mask)
	}
}

const (
	RegisterEvctrlFieldMcei0Shift = 16
	RegisterEvctrlFieldMcei0Mask  = 0x10000
)

// GetMcei0 Match or Capture Channel 0 Event Input Enable
func (r *RegisterEvctrlType) GetMcei0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMcei0Mask) != 0
}

// SetMcei0 Match or Capture Channel 0 Event Input Enable
func (r *RegisterEvctrlType) SetMcei0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMcei0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMcei0Mask)
	}
}

const (
	RegisterEvctrlFieldMcei1Shift = 17
	RegisterEvctrlFieldMcei1Mask  = 0x20000
)

// GetMcei1 Match or Capture Channel 1 Event Input Enable
func (r *RegisterEvctrlType) GetMcei1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMcei1Mask) != 0
}

// SetMcei1 Match or Capture Channel 1 Event Input Enable
func (r *RegisterEvctrlType) SetMcei1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMcei1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMcei1Mask)
	}
}

const (
	RegisterEvctrlFieldMcei2Shift = 18
	RegisterEvctrlFieldMcei2Mask  = 0x40000
)

// GetMcei2 Match or Capture Channel 2 Event Input Enable
func (r *RegisterEvctrlType) GetMcei2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMcei2Mask) != 0
}

// SetMcei2 Match or Capture Channel 2 Event Input Enable
func (r *RegisterEvctrlType) SetMcei2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMcei2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMcei2Mask)
	}
}

const (
	RegisterEvctrlFieldMcei3Shift = 19
	RegisterEvctrlFieldMcei3Mask  = 0x80000
)

// GetMcei3 Match or Capture Channel 3 Event Input Enable
func (r *RegisterEvctrlType) GetMcei3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMcei3Mask) != 0
}

// SetMcei3 Match or Capture Channel 3 Event Input Enable
func (r *RegisterEvctrlType) SetMcei3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMcei3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMcei3Mask)
	}
}

const (
	RegisterEvctrlFieldMceo0Shift = 24
	RegisterEvctrlFieldMceo0Mask  = 0x1000000
)

// GetMceo0 Match or Capture Channel 0 Event Output Enable
func (r *RegisterEvctrlType) GetMceo0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMceo0Mask) != 0
}

// SetMceo0 Match or Capture Channel 0 Event Output Enable
func (r *RegisterEvctrlType) SetMceo0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMceo0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMceo0Mask)
	}
}

const (
	RegisterEvctrlFieldMceo1Shift = 25
	RegisterEvctrlFieldMceo1Mask  = 0x2000000
)

// GetMceo1 Match or Capture Channel 1 Event Output Enable
func (r *RegisterEvctrlType) GetMceo1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMceo1Mask) != 0
}

// SetMceo1 Match or Capture Channel 1 Event Output Enable
func (r *RegisterEvctrlType) SetMceo1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMceo1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMceo1Mask)
	}
}

const (
	RegisterEvctrlFieldMceo2Shift = 26
	RegisterEvctrlFieldMceo2Mask  = 0x4000000
)

// GetMceo2 Match or Capture Channel 2 Event Output Enable
func (r *RegisterEvctrlType) GetMceo2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMceo2Mask) != 0
}

// SetMceo2 Match or Capture Channel 2 Event Output Enable
func (r *RegisterEvctrlType) SetMceo2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMceo2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMceo2Mask)
	}
}

const (
	RegisterEvctrlFieldMceo3Shift = 27
	RegisterEvctrlFieldMceo3Mask  = 0x8000000
)

// GetMceo3 Match or Capture Channel 3 Event Output Enable
func (r *RegisterEvctrlType) GetMceo3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMceo3Mask) != 0
}

// SetMceo3 Match or Capture Channel 3 Event Output Enable
func (r *RegisterEvctrlType) SetMceo3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMceo3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMceo3Mask)
	}
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldOvfShift = 0
	RegisterIntenclrFieldOvfMask  = 0x1
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntenclrType) GetOvf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvfMask) != 0
}

// ClearOvf Overflow Interrupt Enable
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOvf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldOvfMask)
}

const (
	RegisterIntenclrFieldTrgShift = 1
	RegisterIntenclrFieldTrgMask  = 0x2
)

// GetTrg Retrigger Interrupt Enable
func (r *RegisterIntenclrType) GetTrg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTrgMask) != 0
}

// ClearTrg Retrigger Interrupt Enable
//
// ClearTrg clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearTrg() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldTrgMask)
}

const (
	RegisterIntenclrFieldCntShift = 2
	RegisterIntenclrFieldCntMask  = 0x4
)

// GetCnt Counter Interrupt Enable
func (r *RegisterIntenclrType) GetCnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCntMask) != 0
}

// ClearCnt Counter Interrupt Enable
//
// ClearCnt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCnt() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldCntMask)
}

const (
	RegisterIntenclrFieldErrShift = 3
	RegisterIntenclrFieldErrMask  = 0x8
)

// GetErr Error Interrupt Enable
func (r *RegisterIntenclrType) GetErr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldErrMask) != 0
}

// ClearErr Error Interrupt Enable
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearErr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldErrMask)
}

const (
	RegisterIntenclrFieldDfsShift = 11
	RegisterIntenclrFieldDfsMask  = 0x800
)

// GetDfs Non-Recoverable Debug Fault Interrupt Enable
func (r *RegisterIntenclrType) GetDfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDfsMask) != 0
}

// ClearDfs Non-Recoverable Debug Fault Interrupt Enable
//
// ClearDfs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDfs() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDfsMask)
}

const (
	RegisterIntenclrFieldFaultaShift = 12
	RegisterIntenclrFieldFaultaMask  = 0x1000
)

// GetFaulta Recoverable Fault A Interrupt Enable
func (r *RegisterIntenclrType) GetFaulta() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldFaultaMask) != 0
}

// ClearFaulta Recoverable Fault A Interrupt Enable
//
// ClearFaulta clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearFaulta() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldFaultaMask)
}

const (
	RegisterIntenclrFieldFaultbShift = 13
	RegisterIntenclrFieldFaultbMask  = 0x2000
)

// GetFaultb Recoverable Fault B Interrupt Enable
func (r *RegisterIntenclrType) GetFaultb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldFaultbMask) != 0
}

// ClearFaultb Recoverable Fault B Interrupt Enable
//
// ClearFaultb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearFaultb() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldFaultbMask)
}

const (
	RegisterIntenclrFieldFault0Shift = 14
	RegisterIntenclrFieldFault0Mask  = 0x4000
)

// GetFault0 Non-Recoverable Fault 0 Interrupt Enable
func (r *RegisterIntenclrType) GetFault0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldFault0Mask) != 0
}

// ClearFault0 Non-Recoverable Fault 0 Interrupt Enable
//
// ClearFault0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearFault0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldFault0Mask)
}

const (
	RegisterIntenclrFieldFault1Shift = 15
	RegisterIntenclrFieldFault1Mask  = 0x8000
)

// GetFault1 Non-Recoverable Fault 1 Interrupt Enable
func (r *RegisterIntenclrType) GetFault1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldFault1Mask) != 0
}

// ClearFault1 Non-Recoverable Fault 1 Interrupt Enable
//
// ClearFault1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearFault1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldFault1Mask)
}

const (
	RegisterIntenclrFieldMc0Shift = 16
	RegisterIntenclrFieldMc0Mask  = 0x10000
)

// GetMc0 Match or Capture Channel 0 Interrupt Enable
func (r *RegisterIntenclrType) GetMc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldMc0Mask) != 0
}

// ClearMc0 Match or Capture Channel 0 Interrupt Enable
//
// ClearMc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldMc0Mask)
}

const (
	RegisterIntenclrFieldMc1Shift = 17
	RegisterIntenclrFieldMc1Mask  = 0x20000
)

// GetMc1 Match or Capture Channel 1 Interrupt Enable
func (r *RegisterIntenclrType) GetMc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldMc1Mask) != 0
}

// ClearMc1 Match or Capture Channel 1 Interrupt Enable
//
// ClearMc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldMc1Mask)
}

const (
	RegisterIntenclrFieldMc2Shift = 18
	RegisterIntenclrFieldMc2Mask  = 0x40000
)

// GetMc2 Match or Capture Channel 2 Interrupt Enable
func (r *RegisterIntenclrType) GetMc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldMc2Mask) != 0
}

// ClearMc2 Match or Capture Channel 2 Interrupt Enable
//
// ClearMc2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldMc2Mask)
}

const (
	RegisterIntenclrFieldMc3Shift = 19
	RegisterIntenclrFieldMc3Mask  = 0x80000
)

// GetMc3 Match or Capture Channel 3 Interrupt Enable
func (r *RegisterIntenclrType) GetMc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldMc3Mask) != 0
}

// ClearMc3 Match or Capture Channel 3 Interrupt Enable
//
// ClearMc3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldMc3Mask)
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint32

func (r *RegisterIntensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldOvfShift = 0
	RegisterIntensetFieldOvfMask  = 0x1
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntensetType) GetOvf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvfMask) != 0
}

// SetOvf Overflow Interrupt Enable
//
// SetOvf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetOvf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldOvfMask)
}

const (
	RegisterIntensetFieldTrgShift = 1
	RegisterIntensetFieldTrgMask  = 0x2
)

// GetTrg Retrigger Interrupt Enable
func (r *RegisterIntensetType) GetTrg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTrgMask) != 0
}

// SetTrg Retrigger Interrupt Enable
//
// SetTrg sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetTrg() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldTrgMask)
}

const (
	RegisterIntensetFieldCntShift = 2
	RegisterIntensetFieldCntMask  = 0x4
)

// GetCnt Counter Interrupt Enable
func (r *RegisterIntensetType) GetCnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCntMask) != 0
}

// SetCnt Counter Interrupt Enable
//
// SetCnt sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCnt() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldCntMask)
}

const (
	RegisterIntensetFieldErrShift = 3
	RegisterIntensetFieldErrMask  = 0x8
)

// GetErr Error Interrupt Enable
func (r *RegisterIntensetType) GetErr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldErrMask) != 0
}

// SetErr Error Interrupt Enable
//
// SetErr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetErr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldErrMask)
}

const (
	RegisterIntensetFieldDfsShift = 11
	RegisterIntensetFieldDfsMask  = 0x800
)

// GetDfs Non-Recoverable Debug Fault Interrupt Enable
func (r *RegisterIntensetType) GetDfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDfsMask) != 0
}

// SetDfs Non-Recoverable Debug Fault Interrupt Enable
//
// SetDfs sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDfs() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDfsMask)
}

const (
	RegisterIntensetFieldFaultaShift = 12
	RegisterIntensetFieldFaultaMask  = 0x1000
)

// GetFaulta Recoverable Fault A Interrupt Enable
func (r *RegisterIntensetType) GetFaulta() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldFaultaMask) != 0
}

// SetFaulta Recoverable Fault A Interrupt Enable
//
// SetFaulta sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetFaulta() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldFaultaMask)
}

const (
	RegisterIntensetFieldFaultbShift = 13
	RegisterIntensetFieldFaultbMask  = 0x2000
)

// GetFaultb Recoverable Fault B Interrupt Enable
func (r *RegisterIntensetType) GetFaultb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldFaultbMask) != 0
}

// SetFaultb Recoverable Fault B Interrupt Enable
//
// SetFaultb sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetFaultb() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldFaultbMask)
}

const (
	RegisterIntensetFieldFault0Shift = 14
	RegisterIntensetFieldFault0Mask  = 0x4000
)

// GetFault0 Non-Recoverable Fault 0 Interrupt Enable
func (r *RegisterIntensetType) GetFault0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldFault0Mask) != 0
}

// SetFault0 Non-Recoverable Fault 0 Interrupt Enable
//
// SetFault0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetFault0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldFault0Mask)
}

const (
	RegisterIntensetFieldFault1Shift = 15
	RegisterIntensetFieldFault1Mask  = 0x8000
)

// GetFault1 Non-Recoverable Fault 1 Interrupt Enable
func (r *RegisterIntensetType) GetFault1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldFault1Mask) != 0
}

// SetFault1 Non-Recoverable Fault 1 Interrupt Enable
//
// SetFault1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetFault1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldFault1Mask)
}

const (
	RegisterIntensetFieldMc0Shift = 16
	RegisterIntensetFieldMc0Mask  = 0x10000
)

// GetMc0 Match or Capture Channel 0 Interrupt Enable
func (r *RegisterIntensetType) GetMc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldMc0Mask) != 0
}

// SetMc0 Match or Capture Channel 0 Interrupt Enable
//
// SetMc0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldMc0Mask)
}

const (
	RegisterIntensetFieldMc1Shift = 17
	RegisterIntensetFieldMc1Mask  = 0x20000
)

// GetMc1 Match or Capture Channel 1 Interrupt Enable
func (r *RegisterIntensetType) GetMc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldMc1Mask) != 0
}

// SetMc1 Match or Capture Channel 1 Interrupt Enable
//
// SetMc1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldMc1Mask)
}

const (
	RegisterIntensetFieldMc2Shift = 18
	RegisterIntensetFieldMc2Mask  = 0x40000
)

// GetMc2 Match or Capture Channel 2 Interrupt Enable
func (r *RegisterIntensetType) GetMc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldMc2Mask) != 0
}

// SetMc2 Match or Capture Channel 2 Interrupt Enable
//
// SetMc2 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldMc2Mask)
}

const (
	RegisterIntensetFieldMc3Shift = 19
	RegisterIntensetFieldMc3Mask  = 0x80000
)

// GetMc3 Match or Capture Channel 3 Interrupt Enable
func (r *RegisterIntensetType) GetMc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldMc3Mask) != 0
}

// SetMc3 Match or Capture Channel 3 Interrupt Enable
//
// SetMc3 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldMc3Mask)
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint32

func (r *RegisterIntflagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldOvfShift = 0
	RegisterIntflagFieldOvfMask  = 0x1
)

// GetOvf Overflow
func (r *RegisterIntflagType) GetOvf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvfMask) != 0
}

// ClearOvf Overflow
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOvf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldOvfMask)
}

const (
	RegisterIntflagFieldTrgShift = 1
	RegisterIntflagFieldTrgMask  = 0x2
)

// GetTrg Retrigger
func (r *RegisterIntflagType) GetTrg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldTrgMask) != 0
}

// ClearTrg Retrigger
//
// ClearTrg clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearTrg() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldTrgMask)
}

const (
	RegisterIntflagFieldCntShift = 2
	RegisterIntflagFieldCntMask  = 0x4
)

// GetCnt Counter
func (r *RegisterIntflagType) GetCnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldCntMask) != 0
}

// ClearCnt Counter
//
// ClearCnt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCnt() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldCntMask)
}

const (
	RegisterIntflagFieldErrShift = 3
	RegisterIntflagFieldErrMask  = 0x8
)

// GetErr Error
func (r *RegisterIntflagType) GetErr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldErrMask) != 0
}

// ClearErr Error
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearErr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldErrMask)
}

const (
	RegisterIntflagFieldDfsShift = 11
	RegisterIntflagFieldDfsMask  = 0x800
)

// GetDfs Non-Recoverable Debug Fault
func (r *RegisterIntflagType) GetDfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDfsMask) != 0
}

// ClearDfs Non-Recoverable Debug Fault
//
// ClearDfs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDfs() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDfsMask)
}

const (
	RegisterIntflagFieldFaultaShift = 12
	RegisterIntflagFieldFaultaMask  = 0x1000
)

// GetFaulta Recoverable Fault A
func (r *RegisterIntflagType) GetFaulta() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldFaultaMask) != 0
}

// ClearFaulta Recoverable Fault A
//
// ClearFaulta clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearFaulta() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldFaultaMask)
}

const (
	RegisterIntflagFieldFaultbShift = 13
	RegisterIntflagFieldFaultbMask  = 0x2000
)

// GetFaultb Recoverable Fault B
func (r *RegisterIntflagType) GetFaultb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldFaultbMask) != 0
}

// ClearFaultb Recoverable Fault B
//
// ClearFaultb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearFaultb() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldFaultbMask)
}

const (
	RegisterIntflagFieldFault0Shift = 14
	RegisterIntflagFieldFault0Mask  = 0x4000
)

// GetFault0 Non-Recoverable Fault 0
func (r *RegisterIntflagType) GetFault0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldFault0Mask) != 0
}

// ClearFault0 Non-Recoverable Fault 0
//
// ClearFault0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearFault0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldFault0Mask)
}

const (
	RegisterIntflagFieldFault1Shift = 15
	RegisterIntflagFieldFault1Mask  = 0x8000
)

// GetFault1 Non-Recoverable Fault 1
func (r *RegisterIntflagType) GetFault1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldFault1Mask) != 0
}

// ClearFault1 Non-Recoverable Fault 1
//
// ClearFault1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearFault1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldFault1Mask)
}

const (
	RegisterIntflagFieldMc0Shift = 16
	RegisterIntflagFieldMc0Mask  = 0x10000
)

// GetMc0 Match or Capture 0
func (r *RegisterIntflagType) GetMc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldMc0Mask) != 0
}

// ClearMc0 Match or Capture 0
//
// ClearMc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldMc0Mask)
}

const (
	RegisterIntflagFieldMc1Shift = 17
	RegisterIntflagFieldMc1Mask  = 0x20000
)

// GetMc1 Match or Capture 1
func (r *RegisterIntflagType) GetMc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldMc1Mask) != 0
}

// ClearMc1 Match or Capture 1
//
// ClearMc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldMc1Mask)
}

const (
	RegisterIntflagFieldMc2Shift = 18
	RegisterIntflagFieldMc2Mask  = 0x40000
)

// GetMc2 Match or Capture 2
func (r *RegisterIntflagType) GetMc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldMc2Mask) != 0
}

// ClearMc2 Match or Capture 2
//
// ClearMc2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldMc2Mask)
}

const (
	RegisterIntflagFieldMc3Shift = 19
	RegisterIntflagFieldMc3Mask  = 0x80000
)

// GetMc3 Match or Capture 3
func (r *RegisterIntflagType) GetMc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldMc3Mask) != 0
}

// ClearMc3 Match or Capture 3
//
// ClearMc3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldMc3Mask)
}

// RegisterStatusType Status
type RegisterStatusType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterStatusType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterStatusType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
	r.WaitWrite()
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldStopShift = 0
	RegisterStatusFieldStopMask  = 0x1
)

// GetStop Stop
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetStop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldStopMask) != 0
}

const (
	RegisterStatusFieldIdxShift = 1
	RegisterStatusFieldIdxMask  = 0x2
)

// GetIdx Ramp
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetIdx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldIdxMask) != 0
}

const (
	RegisterStatusFieldDfsShift = 3
	RegisterStatusFieldDfsMask  = 0x8
)

// GetDfs Non-Recoverable Debug Fault State
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetDfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDfsMask) != 0
}

// ClearDfs Non-Recoverable Debug Fault State
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearDfs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearDfs() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldDfsMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldSlaveShift = 4
	RegisterStatusFieldSlaveMask  = 0x10
)

// GetSlave Slave
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetSlave() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldSlaveMask) != 0
}

const (
	RegisterStatusFieldPattbvShift = 5
	RegisterStatusFieldPattbvMask  = 0x20
)

// GetPattbv Pattern Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetPattbv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldPattbvMask) != 0
}

// ClearPattbv Pattern Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearPattbv clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearPattbv() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldPattbvMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldWavebvShift = 6
	RegisterStatusFieldWavebvMask  = 0x40
)

// GetWavebv Wave Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetWavebv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldWavebvMask) != 0
}

// ClearWavebv Wave Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearWavebv clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearWavebv() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldWavebvMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldPerbvShift = 7
	RegisterStatusFieldPerbvMask  = 0x80
)

// GetPerbv Period Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetPerbv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldPerbvMask) != 0
}

// ClearPerbv Period Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearPerbv clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearPerbv() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldPerbvMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldFaultainShift = 8
	RegisterStatusFieldFaultainMask  = 0x100
)

// GetFaultain Recoverable Fault A Input
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetFaultain() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFaultainMask) != 0
}

const (
	RegisterStatusFieldFaultbinShift = 9
	RegisterStatusFieldFaultbinMask  = 0x200
)

// GetFaultbin Recoverable Fault B Input
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetFaultbin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFaultbinMask) != 0
}

const (
	RegisterStatusFieldFault0inShift = 10
	RegisterStatusFieldFault0inMask  = 0x400
)

// GetFault0in Non-Recoverable Fault0 Input
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetFault0in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFault0inMask) != 0
}

const (
	RegisterStatusFieldFault1inShift = 11
	RegisterStatusFieldFault1inMask  = 0x800
)

// GetFault1in Non-Recoverable Fault1 Input
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetFault1in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFault1inMask) != 0
}

const (
	RegisterStatusFieldFaultaShift = 12
	RegisterStatusFieldFaultaMask  = 0x1000
)

// GetFaulta Recoverable Fault A State
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetFaulta() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFaultaMask) != 0
}

// ClearFaulta Recoverable Fault A State
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearFaulta clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearFaulta() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldFaultaMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldFaultbShift = 13
	RegisterStatusFieldFaultbMask  = 0x2000
)

// GetFaultb Recoverable Fault B State
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetFaultb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFaultbMask) != 0
}

// ClearFaultb Recoverable Fault B State
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearFaultb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearFaultb() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldFaultbMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldFault0Shift = 14
	RegisterStatusFieldFault0Mask  = 0x4000
)

// GetFault0 Non-Recoverable Fault 0 State
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetFault0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFault0Mask) != 0
}

// ClearFault0 Non-Recoverable Fault 0 State
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearFault0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearFault0() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldFault0Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldFault1Shift = 15
	RegisterStatusFieldFault1Mask  = 0x8000
)

// GetFault1 Non-Recoverable Fault 1 State
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetFault1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFault1Mask) != 0
}

// ClearFault1 Non-Recoverable Fault 1 State
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearFault1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearFault1() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldFault1Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbv0Shift = 16
	RegisterStatusFieldCcbv0Mask  = 0x10000
)

// GetCcbv0 Compare Channel 0 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbv0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbv0Mask) != 0
}

// ClearCcbv0 Compare Channel 0 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbv0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbv0() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbv0Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbv1Shift = 17
	RegisterStatusFieldCcbv1Mask  = 0x20000
)

// GetCcbv1 Compare Channel 1 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbv1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbv1Mask) != 0
}

// ClearCcbv1 Compare Channel 1 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbv1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbv1() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbv1Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbv2Shift = 18
	RegisterStatusFieldCcbv2Mask  = 0x40000
)

// GetCcbv2 Compare Channel 2 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbv2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbv2Mask) != 0
}

// ClearCcbv2 Compare Channel 2 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbv2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbv2() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbv2Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbv3Shift = 19
	RegisterStatusFieldCcbv3Mask  = 0x80000
)

// GetCcbv3 Compare Channel 3 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbv3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbv3Mask) != 0
}

// ClearCcbv3 Compare Channel 3 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbv3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbv3() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbv3Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCmp0Shift = 24
	RegisterStatusFieldCmp0Mask  = 0x1000000
)

// GetCmp0 Compare Channel 0 Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCmp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCmp0Mask) != 0
}

const (
	RegisterStatusFieldCmp1Shift = 25
	RegisterStatusFieldCmp1Mask  = 0x2000000
)

// GetCmp1 Compare Channel 1 Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCmp1Mask) != 0
}

const (
	RegisterStatusFieldCmp2Shift = 26
	RegisterStatusFieldCmp2Mask  = 0x4000000
)

// GetCmp2 Compare Channel 2 Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCmp2Mask) != 0
}

const (
	RegisterStatusFieldCmp3Shift = 27
	RegisterStatusFieldCmp3Mask  = 0x8000000
)

// GetCmp3 Compare Channel 3 Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCmp3Mask) != 0
}

// RegisterStatusValue is a whole value of the STATUS register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterStatusValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterStatusType) LoadValue() RegisterStatusValue {
	return RegisterStatusValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterStatusType) StoreValue(v RegisterStatusValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetStop returns the STOP field of v.
func (v RegisterStatusValue) GetStop() bool {
	return v&RegisterStatusFieldStopMask != 0
}

// GetIdx returns the IDX field of v.
func (v RegisterStatusValue) GetIdx() bool {
	return v&RegisterStatusFieldIdxMask != 0
}

// GetDfs returns the DFS field of v.
func (v RegisterStatusValue) GetDfs() bool {
	return v&RegisterStatusFieldDfsMask != 0
}

// WithDfs returns v with the DFS field set to value.
func (v RegisterStatusValue) WithDfs(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldDfsMask
	}
	return v &^ RegisterStatusFieldDfsMask
}

// GetSlave returns the SLAVE field of v.
func (v RegisterStatusValue) GetSlave() bool {
	return v&RegisterStatusFieldSlaveMask != 0
}

// GetPattbv returns the PATTBV field of v.
func (v RegisterStatusValue) GetPattbv() bool {
	return v&RegisterStatusFieldPattbvMask != 0
}

// WithPattbv returns v with the PATTBV field set to value.
func (v RegisterStatusValue) WithPattbv(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldPattbvMask
	}
	return v &^ RegisterStatusFieldPattbvMask
}

// GetWavebv returns the WAVEBV field of v.
func (v RegisterStatusValue) GetWavebv() bool {
	return v&RegisterStatusFieldWavebvMask != 0
}

// WithWavebv returns v with the WAVEBV field set to value.
func (v RegisterStatusValue) WithWavebv(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldWavebvMask
	}
	return v &^ RegisterStatusFieldWavebvMask
}

// GetPerbv returns the PERBV field of v.
func (v RegisterStatusValue) GetPerbv() bool {
	return v&RegisterStatusFieldPerbvMask != 0
}

// WithPerbv returns v with the PERBV field set to value.
func (v RegisterStatusValue) WithPerbv(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldPerbvMask
	}
	return v &^ RegisterStatusFieldPerbvMask
}

// GetFaultain returns the FAULTAIN field of v.
func (v RegisterStatusValue) GetFaultain() bool {
	return v&RegisterStatusFieldFaultainMask != 0
}

// GetFaultbin returns the FAULTBIN field of v.
func (v RegisterStatusValue) GetFaultbin() bool {
	return v&RegisterStatusFieldFaultbinMask != 0
}

// GetFault0in returns the FAULT0IN field of v.
func (v RegisterStatusValue) GetFault0in() bool {
	return v&RegisterStatusFieldFault0inMask != 0
}

// GetFault1in returns the FAULT1IN field of v.
func (v RegisterStatusValue) GetFault1in() bool {
	return v&RegisterStatusFieldFault1inMask != 0
}

// GetFaulta returns the FAULTA field of v.
func (v RegisterStatusValue) GetFaulta() bool {
	return v&RegisterStatusFieldFaultaMask != 0
}

// WithFaulta returns v with the FAULTA field set to value.
func (v RegisterStatusValue) WithFaulta(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldFaultaMask
	}
	return v &^ RegisterStatusFieldFaultaMask
}

// GetFaultb returns the FAULTB field of v.
func (v RegisterStatusValue) GetFaultb() bool {
	return v&RegisterStatusFieldFaultbMask != 0
}

// WithFaultb returns v with the FAULTB field set to value.
func (v RegisterStatusValue) WithFaultb(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldFaultbMask
	}
	return v &^ RegisterStatusFieldFaultbMask
}

// GetFault0 returns the FAULT0 field of v.
func (v RegisterStatusValue) GetFault0() bool {
	return v&RegisterStatusFieldFault0Mask != 0
}

// WithFault0 returns v with the FAULT0 field set to value.
func (v RegisterStatusValue) WithFault0(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldFault0Mask
	}
	return v &^ RegisterStatusFieldFault0Mask
}

// GetFault1 returns the FAULT1 field of v.
func (v RegisterStatusValue) GetFault1() bool {
	return v&RegisterStatusFieldFault1Mask != 0
}

// WithFault1 returns v with the FAULT1 field set to value.
func (v RegisterStatusValue) WithFault1(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldFault1Mask
	}
	return v &^ RegisterStatusFieldFault1Mask
}

// GetCcbv0 returns the CCBV0 field of v.
func (v RegisterStatusValue) GetCcbv0() bool {
	return v&RegisterStatusFieldCcbv0Mask != 0
}

// WithCcbv0 returns v with the CCBV0 field set to value.
func (v RegisterStatusValue) WithCcbv0(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbv0Mask
	}
	return v &^ RegisterStatusFieldCcbv0Mask
}

// GetCcbv1 returns the CCBV1 field of v.
func (v RegisterStatusValue) GetCcbv1() bool {
	return v&RegisterStatusFieldCcbv1Mask != 0
}

// WithCcbv1 returns v with the CCBV1 field set to value.
func (v RegisterStatusValue) WithCcbv1(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbv1Mask
	}
	return v &^ RegisterStatusFieldCcbv1Mask
}

// GetCcbv2 returns the CCBV2 field of v.
func (v RegisterStatusValue) GetCcbv2() bool {
	return v&RegisterStatusFieldCcbv2Mask != 0
}

// WithCcbv2 returns v with the CCBV2 field set to value.
func (v RegisterStatusValue) WithCcbv2(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbv2Mask
	}
	return v &^ RegisterStatusFieldCcbv2Mask
}

// GetCcbv3 returns the CCBV3 field of v.
func (v RegisterStatusValue) GetCcbv3() bool {
	return v&RegisterStatusFieldCcbv3Mask != 0
}

// WithCcbv3 returns v with the CCBV3 field set to value.
func (v RegisterStatusValue) WithCcbv3(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbv3Mask
	}
	return v &^ RegisterStatusFieldCcbv3Mask
}

// GetCmp0 returns the CMP0 field of v.
func (v RegisterStatusValue) GetCmp0() bool {
	return v&RegisterStatusFieldCmp0Mask != 0
}

// GetCmp1 returns the CMP1 field of v.
func (v RegisterStatusValue) GetCmp1() bool {
	return v&RegisterStatusFieldCmp1Mask != 0
}

// GetCmp2 returns the CMP2 field of v.
func (v RegisterStatusValue) GetCmp2() bool {
	return v&RegisterStatusFieldCmp2Mask != 0
}

// GetCmp3 returns the CMP3 field of v.
func (v RegisterStatusValue) GetCmp3() bool {
	return v&RegisterStatusFieldCmp3Mask != 0
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.STATUS is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterStatusType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -40)))&0x8 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.STATUS is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterStatusType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -40)))&0x8 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterStatusType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCountType Count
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
	RegisterCountFieldDefaultcountShift = 0
	RegisterCountFieldDefaultcountMask  = 0xffffff
)

// GetDefaultcount Counter Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCountType) GetDefaultcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCountFieldDefaultcountMask) >> RegisterCountFieldDefaultcountShift)
}

// SetDefaultcount Counter Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCountType) SetDefaultcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCountFieldDefaultcountMask)|(uint32(value)<<RegisterCountFieldDefaultcountShift))
	r.WaitWrite()
}

const (
	RegisterCountFieldDith4countShift = 4
	RegisterCountFieldDith4countMask  = 0xfffff0
)

// GetDith4count Counter Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCountType) GetDith4count() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCountFieldDith4countMask) >> RegisterCountFieldDith4countShift)
}

// SetDith4count Counter Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCountType) SetDith4count(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCountFieldDith4countMask)|(uint32(value)<<RegisterCountFieldDith4countShift))
	r.WaitWrite()
}

const (
	RegisterCountFieldDith5countShift = 5
	RegisterCountFieldDith5countMask  = 0xffffe0
)

// GetDith5count Counter Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCountType) GetDith5count() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCountFieldDith5countMask) >> RegisterCountFieldDith5countShift)
}

// SetDith5count Counter Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCountType) SetDith5count(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCountFieldDith5countMask)|(uint32(value)<<RegisterCountFieldDith5countShift))
	r.WaitWrite()
}

const (
	RegisterCountFieldDith6countShift = 6
	RegisterCountFieldDith6countMask  = 0xffffc0
)

// GetDith6count Counter Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCountType) GetDith6count() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCountFieldDith6countMask) >> RegisterCountFieldDith6countShift)
}

// SetDith6count Counter Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCountType) SetDith6count(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCountFieldDith6countMask)|(uint32(value)<<RegisterCountFieldDith6countShift))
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

// GetDefaultcount returns the DEFAULT_COUNT field of v.
func (v RegisterCountValue) GetDefaultcount() uint32 {
	return uint32((v & RegisterCountFieldDefaultcountMask) >> RegisterCountFieldDefaultcountShift)
}

// WithDefaultcount returns v with the DEFAULT_COUNT field set to value.
func (v RegisterCountValue) WithDefaultcount(value uint32) RegisterCountValue {
	return (v &^ RegisterCountFieldDefaultcountMask) | ((RegisterCountValue(value) << RegisterCountFieldDefaultcountShift) & RegisterCountFieldDefaultcountMask)
}

// GetDith4count returns the DITH4_COUNT field of v.
func (v RegisterCountValue) GetDith4count() uint32 {
	return uint32((v & RegisterCountFieldDith4countMask) >> RegisterCountFieldDith4countShift)
}

// WithDith4count returns v with the DITH4_COUNT field set to value.
func (v RegisterCountValue) WithDith4count(value uint32) RegisterCountValue {
	return (v &^ RegisterCountFieldDith4countMask) | ((RegisterCountValue(value) << RegisterCountFieldDith4countShift) & RegisterCountFieldDith4countMask)
}

// GetDith5count returns the DITH5_COUNT field of v.
func (v RegisterCountValue) GetDith5count() uint32 {
	return uint32((v & RegisterCountFieldDith5countMask) >> RegisterCountFieldDith5countShift)
}

// WithDith5count returns v with the DITH5_COUNT field set to value.
func (v RegisterCountValue) WithDith5count(value uint32) RegisterCountValue {
	return (v &^ RegisterCountFieldDith5countMask) | ((RegisterCountValue(value) << RegisterCountFieldDith5countShift) & RegisterCountFieldDith5countMask)
}

// GetDith6count returns the DITH6_COUNT field of v.
func (v RegisterCountValue) GetDith6count() uint32 {
	return uint32((v & RegisterCountFieldDith6countMask) >> RegisterCountFieldDith6countShift)
}

// WithDith6count returns v with the DITH6_COUNT field set to value.
func (v RegisterCountValue) WithDith6count(value uint32) RegisterCountValue {
	return (v &^ RegisterCountFieldDith6countMask) | ((RegisterCountValue(value) << RegisterCountFieldDith6countShift) & RegisterCountFieldDith6countMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.COUNT is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCountType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -44)))&0x10 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.COUNT is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCountType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -44)))&0x10 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCountType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterPattType Pattern
type RegisterPattType uint16

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterPattType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterPattType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterPattType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterPattType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterPattFieldPge0Shift = 0
	RegisterPattFieldPge0Mask  = 0x1
)

// GetPge0 Pattern Generator 0 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPge0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPge0Mask) != 0
}

// SetPge0 Pattern Generator 0 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPge0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPge0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPge0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPge1Shift = 1
	RegisterPattFieldPge1Mask  = 0x2
)

// GetPge1 Pattern Generator 1 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPge1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPge1Mask) != 0
}

// SetPge1 Pattern Generator 1 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPge1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPge1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPge1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPge2Shift = 2
	RegisterPattFieldPge2Mask  = 0x4
)

// GetPge2 Pattern Generator 2 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPge2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPge2Mask) != 0
}

// SetPge2 Pattern Generator 2 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPge2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPge2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPge2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPge3Shift = 3
	RegisterPattFieldPge3Mask  = 0x8
)

// GetPge3 Pattern Generator 3 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPge3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPge3Mask) != 0
}

// SetPge3 Pattern Generator 3 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPge3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPge3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPge3Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPge4Shift = 4
	RegisterPattFieldPge4Mask  = 0x10
)

// GetPge4 Pattern Generator 4 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPge4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPge4Mask) != 0
}

// SetPge4 Pattern Generator 4 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPge4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPge4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPge4Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPge5Shift = 5
	RegisterPattFieldPge5Mask  = 0x20
)

// GetPge5 Pattern Generator 5 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPge5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPge5Mask) != 0
}

// SetPge5 Pattern Generator 5 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPge5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPge5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPge5Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPge6Shift = 6
	RegisterPattFieldPge6Mask  = 0x40
)

// GetPge6 Pattern Generator 6 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPge6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPge6Mask) != 0
}

// SetPge6 Pattern Generator 6 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPge6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPge6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPge6Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPge7Shift = 7
	RegisterPattFieldPge7Mask  = 0x80
)

// GetPge7 Pattern Generator 7 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPge7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPge7Mask) != 0
}

// SetPge7 Pattern Generator 7 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPge7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPge7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPge7Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPgv0Shift = 8
	RegisterPattFieldPgv0Mask  = 0x100
)

// GetPgv0 Pattern Generator 0 Output Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPgv0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPgv0Mask) != 0
}

// SetPgv0 Pattern Generator 0 Output Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPgv0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPgv0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPgv0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPgv1Shift = 9
	RegisterPattFieldPgv1Mask  = 0x200
)

// GetPgv1 Pattern Generator 1 Output Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPgv1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPgv1Mask) != 0
}

// SetPgv1 Pattern Generator 1 Output Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPgv1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPgv1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPgv1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPgv2Shift = 10
	RegisterPattFieldPgv2Mask  = 0x400
)

// GetPgv2 Pattern Generator 2 Output Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPgv2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPgv2Mask) != 0
}

// SetPgv2 Pattern Generator 2 Output Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPgv2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPgv2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPgv2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPgv3Shift = 11
	RegisterPattFieldPgv3Mask  = 0x800
)

// GetPgv3 Pattern Generator 3 Output Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPgv3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPgv3Mask) != 0
}

// SetPgv3 Pattern Generator 3 Output Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPgv3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPgv3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPgv3Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPgv4Shift = 12
	RegisterPattFieldPgv4Mask  = 0x1000
)

// GetPgv4 Pattern Generator 4 Output Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPgv4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPgv4Mask) != 0
}

// SetPgv4 Pattern Generator 4 Output Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPgv4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPgv4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPgv4Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPgv5Shift = 13
	RegisterPattFieldPgv5Mask  = 0x2000
)

// GetPgv5 Pattern Generator 5 Output Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPgv5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPgv5Mask) != 0
}

// SetPgv5 Pattern Generator 5 Output Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPgv5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPgv5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPgv5Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPgv6Shift = 14
	RegisterPattFieldPgv6Mask  = 0x4000
)

// GetPgv6 Pattern Generator 6 Output Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPgv6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPgv6Mask) != 0
}

// SetPgv6 Pattern Generator 6 Output Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPgv6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPgv6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPgv6Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattFieldPgv7Shift = 15
	RegisterPattFieldPgv7Mask  = 0x8000
)

// GetPgv7 Pattern Generator 7 Output Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattType) GetPgv7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattFieldPgv7Mask) != 0
}

// SetPgv7 Pattern Generator 7 Output Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattType) SetPgv7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattFieldPgv7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattFieldPgv7Mask)
	}
	r.WaitWrite()
}

// RegisterPattValue is a whole value of the PATT register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterPattValue uint16

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterPattType) LoadValue() RegisterPattValue {
	return RegisterPattValue(volatile.LoadUint16((*uint16)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterPattType) StoreValue(v RegisterPattValue) {
	volatile.StoreUint16((*uint16)(r), uint16(v))
	r.WaitWrite()
}

// GetPge0 returns the PGE0 field of v.
func (v RegisterPattValue) GetPge0() bool {
	return v&RegisterPattFieldPge0Mask != 0
}

// WithPge0 returns v with the PGE0 field set to value.
func (v RegisterPattValue) WithPge0(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPge0Mask
	}
	return v &^ RegisterPattFieldPge0Mask
}

// GetPge1 returns the PGE1 field of v.
func (v RegisterPattValue) GetPge1() bool {
	return v&RegisterPattFieldPge1Mask != 0
}

// WithPge1 returns v with the PGE1 field set to value.
func (v RegisterPattValue) WithPge1(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPge1Mask
	}
	return v &^ RegisterPattFieldPge1Mask
}

// GetPge2 returns the PGE2 field of v.
func (v RegisterPattValue) GetPge2() bool {
	return v&RegisterPattFieldPge2Mask != 0
}

// WithPge2 returns v with the PGE2 field set to value.
func (v RegisterPattValue) WithPge2(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPge2Mask
	}
	return v &^ RegisterPattFieldPge2Mask
}

// GetPge3 returns the PGE3 field of v.
func (v RegisterPattValue) GetPge3() bool {
	return v&RegisterPattFieldPge3Mask != 0
}

// WithPge3 returns v with the PGE3 field set to value.
func (v RegisterPattValue) WithPge3(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPge3Mask
	}
	return v &^ RegisterPattFieldPge3Mask
}

// GetPge4 returns the PGE4 field of v.
func (v RegisterPattValue) GetPge4() bool {
	return v&RegisterPattFieldPge4Mask != 0
}

// WithPge4 returns v with the PGE4 field set to value.
func (v RegisterPattValue) WithPge4(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPge4Mask
	}
	return v &^ RegisterPattFieldPge4Mask
}

// GetPge5 returns the PGE5 field of v.
func (v RegisterPattValue) GetPge5() bool {
	return v&RegisterPattFieldPge5Mask != 0
}

// WithPge5 returns v with the PGE5 field set to value.
func (v RegisterPattValue) WithPge5(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPge5Mask
	}
	return v &^ RegisterPattFieldPge5Mask
}

// GetPge6 returns the PGE6 field of v.
func (v RegisterPattValue) GetPge6() bool {
	return v&RegisterPattFieldPge6Mask != 0
}

// WithPge6 returns v with the PGE6 field set to value.
func (v RegisterPattValue) WithPge6(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPge6Mask
	}
	return v &^ RegisterPattFieldPge6Mask
}

// GetPge7 returns the PGE7 field of v.
func (v RegisterPattValue) GetPge7() bool {
	return v&RegisterPattFieldPge7Mask != 0
}

// WithPge7 returns v with the PGE7 field set to value.
func (v RegisterPattValue) WithPge7(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPge7Mask
	}
	return v &^ RegisterPattFieldPge7Mask
}

// GetPgv0 returns the PGV0 field of v.
func (v RegisterPattValue) GetPgv0() bool {
	return v&RegisterPattFieldPgv0Mask != 0
}

// WithPgv0 returns v with the PGV0 field set to value.
func (v RegisterPattValue) WithPgv0(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPgv0Mask
	}
	return v &^ RegisterPattFieldPgv0Mask
}

// GetPgv1 returns the PGV1 field of v.
func (v RegisterPattValue) GetPgv1() bool {
	return v&RegisterPattFieldPgv1Mask != 0
}

// WithPgv1 returns v with the PGV1 field set to value.
func (v RegisterPattValue) WithPgv1(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPgv1Mask
	}
	return v &^ RegisterPattFieldPgv1Mask
}

// GetPgv2 returns the PGV2 field of v.
func (v RegisterPattValue) GetPgv2() bool {
	return v&RegisterPattFieldPgv2Mask != 0
}

// WithPgv2 returns v with the PGV2 field set to value.
func (v RegisterPattValue) WithPgv2(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPgv2Mask
	}
	return v &^ RegisterPattFieldPgv2Mask
}

// GetPgv3 returns the PGV3 field of v.
func (v RegisterPattValue) GetPgv3() bool {
	return v&RegisterPattFieldPgv3Mask != 0
}

// WithPgv3 returns v with the PGV3 field set to value.
func (v RegisterPattValue) WithPgv3(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPgv3Mask
	}
	return v &^ RegisterPattFieldPgv3Mask
}

// GetPgv4 returns the PGV4 field of v.
func (v RegisterPattValue) GetPgv4() bool {
	return v&RegisterPattFieldPgv4Mask != 0
}

// WithPgv4 returns v with the PGV4 field set to value.
func (v RegisterPattValue) WithPgv4(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPgv4Mask
	}
	return v &^ RegisterPattFieldPgv4Mask
}

// GetPgv5 returns the PGV5 field of v.
func (v RegisterPattValue) GetPgv5() bool {
	return v&RegisterPattFieldPgv5Mask != 0
}

// WithPgv5 returns v with the PGV5 field set to value.
func (v RegisterPattValue) WithPgv5(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPgv5Mask
	}
	return v &^ RegisterPattFieldPgv5Mask
}

// GetPgv6 returns the PGV6 field of v.
func (v RegisterPattValue) GetPgv6() bool {
	return v&RegisterPattFieldPgv6Mask != 0
}

// WithPgv6 returns v with the PGV6 field set to value.
func (v RegisterPattValue) WithPgv6(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPgv6Mask
	}
	return v &^ RegisterPattFieldPgv6Mask
}

// GetPgv7 returns the PGV7 field of v.
func (v RegisterPattValue) GetPgv7() bool {
	return v&RegisterPattFieldPgv7Mask != 0
}

// WithPgv7 returns v with the PGV7 field set to value.
func (v RegisterPattValue) WithPgv7(value bool) RegisterPattValue {
	if value {
		return v | RegisterPattFieldPgv7Mask
	}
	return v &^ RegisterPattFieldPgv7Mask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.PATT is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterPattType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -48)))&0x20 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.PATT is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterPattType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -48)))&0x20 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterPattType) StoreAndWait(value uint16) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterWaveType Waveform Control
type RegisterWaveType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterWaveType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterWaveType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterWaveType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterWaveType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterWaveFieldWavegenEnumType uint8

const (
	// RegisterWaveFieldWavegenEnumNfrq Normal frequency
	RegisterWaveFieldWavegenEnumNfrq RegisterWaveFieldWavegenEnumType = 0x0

	// RegisterWaveFieldWavegenEnumMfrq Match frequency
	RegisterWaveFieldWavegenEnumMfrq RegisterWaveFieldWavegenEnumType = 0x1

	// RegisterWaveFieldWavegenEnumNpwm Normal PWM
	RegisterWaveFieldWavegenEnumNpwm RegisterWaveFieldWavegenEnumType = 0x2

	// RegisterWaveFieldWavegenEnumDscritical Dual-slope critical
	RegisterWaveFieldWavegenEnumDscritical RegisterWaveFieldWavegenEnumType = 0x4

	// RegisterWaveFieldWavegenEnumDsbottom Dual-slope with interrupt/event condition when COUNT reaches ZERO
	RegisterWaveFieldWavegenEnumDsbottom RegisterWaveFieldWavegenEnumType = 0x5

	// RegisterWaveFieldWavegenEnumDsboth Dual-slope with interrupt/event condition when COUNT reaches ZERO or TOP
	RegisterWaveFieldWavegenEnumDsboth RegisterWaveFieldWavegenEnumType = 0x6

	// RegisterWaveFieldWavegenEnumDstop Dual-slope with interrupt/event condition when COUNT reaches TOP
	RegisterWaveFieldWavegenEnumDstop RegisterWaveFieldWavegenEnumType = 0x7

	RegisterWaveFieldWavegenShift = 0
	RegisterWaveFieldWavegenMask  = 0x7
)

// GetWavegen Waveform Generation
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetWavegen() RegisterWaveFieldWavegenEnumType {
	return RegisterWaveFieldWavegenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldWavegenMask) >> RegisterWaveFieldWavegenShift)
}

// SetWavegen Waveform Generation
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetWavegen(value RegisterWaveFieldWavegenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldWavegenMask)|(uint32(value)<<RegisterWaveFieldWavegenShift))
	r.WaitWrite()
}

type RegisterWaveFieldRampEnumType uint8

const (
	// RegisterWaveFieldRampEnumRamp1 RAMP1 operation
	RegisterWaveFieldRampEnumRamp1 RegisterWaveFieldRampEnumType = 0x0

	// RegisterWaveFieldRampEnumRamp2a Alternative RAMP2 operation
	RegisterWaveFieldRampEnumRamp2a RegisterWaveFieldRampEnumType = 0x1

	// RegisterWaveFieldRampEnumRamp2 RAMP2 operation
	RegisterWaveFieldRampEnumRamp2 RegisterWaveFieldRampEnumType = 0x2

	RegisterWaveFieldRampShift = 4
	RegisterWaveFieldRampMask  = 0x30
)

// GetRamp Ramp Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetRamp() RegisterWaveFieldRampEnumType {
	return RegisterWaveFieldRampEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldRampMask) >> RegisterWaveFieldRampShift)
}

// SetRamp Ramp Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetRamp(value RegisterWaveFieldRampEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldRampMask)|(uint32(value)<<RegisterWaveFieldRampShift))
	r.WaitWrite()
}

const (
	RegisterWaveFieldCiperenShift = 7
	RegisterWaveFieldCiperenMask  = 0x80
)

// GetCiperen Circular period Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetCiperen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldCiperenMask) != 0
}

// SetCiperen Circular period Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetCiperen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldCiperenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldCiperenMask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldCiccen0Shift = 8
	RegisterWaveFieldCiccen0Mask  = 0x100
)

// GetCiccen0 Circular Channel 0 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetCiccen0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldCiccen0Mask) != 0
}

// SetCiccen0 Circular Channel 0 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetCiccen0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldCiccen0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldCiccen0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldCiccen1Shift = 9
	RegisterWaveFieldCiccen1Mask  = 0x200
)

// GetCiccen1 Circular Channel 1 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetCiccen1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldCiccen1Mask) != 0
}

// SetCiccen1 Circular Channel 1 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetCiccen1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldCiccen1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldCiccen1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldCiccen2Shift = 10
	RegisterWaveFieldCiccen2Mask  = 0x400
)

// GetCiccen2 Circular Channel 2 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetCiccen2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldCiccen2Mask) != 0
}

// SetCiccen2 Circular Channel 2 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetCiccen2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldCiccen2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldCiccen2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldCiccen3Shift = 11
	RegisterWaveFieldCiccen3Mask  = 0x800
)

// GetCiccen3 Circular Channel 3 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetCiccen3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldCiccen3Mask) != 0
}

// SetCiccen3 Circular Channel 3 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetCiccen3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldCiccen3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldCiccen3Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldPol0Shift = 16
	RegisterWaveFieldPol0Mask  = 0x10000
)

// GetPol0 Channel 0 Polarity
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetPol0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldPol0Mask) != 0
}

// SetPol0 Channel 0 Polarity
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetPol0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldPol0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldPol0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldPol1Shift = 17
	RegisterWaveFieldPol1Mask  = 0x20000
)

// GetPol1 Channel 1 Polarity
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetPol1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldPol1Mask) != 0
}

// SetPol1 Channel 1 Polarity
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetPol1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldPol1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldPol1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldPol2Shift = 18
	RegisterWaveFieldPol2Mask  = 0x40000
)

// GetPol2 Channel 2 Polarity
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetPol2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldPol2Mask) != 0
}

// SetPol2 Channel 2 Polarity
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetPol2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldPol2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldPol2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldPol3Shift = 19
	RegisterWaveFieldPol3Mask  = 0x80000
)

// GetPol3 Channel 3 Polarity
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetPol3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldPol3Mask) != 0
}

// SetPol3 Channel 3 Polarity
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetPol3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldPol3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldPol3Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldSwap0Shift = 24
	RegisterWaveFieldSwap0Mask  = 0x1000000
)

// GetSwap0 Swap DTI Output Pair 0
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetSwap0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldSwap0Mask) != 0
}

// SetSwap0 Swap DTI Output Pair 0
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetSwap0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldSwap0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldSwap0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldSwap1Shift = 25
	RegisterWaveFieldSwap1Mask  = 0x2000000
)

// GetSwap1 Swap DTI Output Pair 1
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetSwap1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldSwap1Mask) != 0
}

// SetSwap1 Swap DTI Output Pair 1
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetSwap1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldSwap1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldSwap1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldSwap2Shift = 26
	RegisterWaveFieldSwap2Mask  = 0x4000000
)

// GetSwap2 Swap DTI Output Pair 2
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetSwap2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldSwap2Mask) != 0
}

// SetSwap2 Swap DTI Output Pair 2
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetSwap2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldSwap2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldSwap2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldSwap3Shift = 27
	RegisterWaveFieldSwap3Mask  = 0x8000000
)

// GetSwap3 Swap DTI Output Pair 3
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetSwap3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldSwap3Mask) != 0
}

// SetSwap3 Swap DTI Output Pair 3
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetSwap3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldSwap3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldSwap3Mask)
	}
	r.WaitWrite()
}

// RegisterWaveValue is a whole value of the WAVE register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterWaveValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterWaveType) LoadValue() RegisterWaveValue {
	return RegisterWaveValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterWaveType) StoreValue(v RegisterWaveValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetWavegen returns the WAVEGEN field of v.
func (v RegisterWaveValue) GetWavegen() RegisterWaveFieldWavegenEnumType {
	return RegisterWaveFieldWavegenEnumType((v & RegisterWaveFieldWavegenMask) >> RegisterWaveFieldWavegenShift)
}

// WithWavegen returns v with the WAVEGEN field set to value.
func (v RegisterWaveValue) WithWavegen(value RegisterWaveFieldWavegenEnumType) RegisterWaveValue {
	return (v &^ RegisterWaveFieldWavegenMask) | ((RegisterWaveValue(value) << RegisterWaveFieldWavegenShift) & RegisterWaveFieldWavegenMask)
}

// GetRamp returns the RAMP field of v.
func (v RegisterWaveValue) GetRamp() RegisterWaveFieldRampEnumType {
	return RegisterWaveFieldRampEnumType((v & RegisterWaveFieldRampMask) >> RegisterWaveFieldRampShift)
}

// WithRamp returns v with the RAMP field set to value.
func (v RegisterWaveValue) WithRamp(value RegisterWaveFieldRampEnumType) RegisterWaveValue {
	return (v &^ RegisterWaveFieldRampMask) | ((RegisterWaveValue(value) << RegisterWaveFieldRampShift) & RegisterWaveFieldRampMask)
}

// GetCiperen returns the CIPEREN field of v.
func (v RegisterWaveValue) GetCiperen() bool {
	return v&RegisterWaveFieldCiperenMask != 0
}

// WithCiperen returns v with the CIPEREN field set to value.
func (v RegisterWaveValue) WithCiperen(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldCiperenMask
	}
	return v &^ RegisterWaveFieldCiperenMask
}

// GetCiccen0 returns the CICCEN0 field of v.
func (v RegisterWaveValue) GetCiccen0() bool {
	return v&RegisterWaveFieldCiccen0Mask != 0
}

// WithCiccen0 returns v with the CICCEN0 field set to value.
func (v RegisterWaveValue) WithCiccen0(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldCiccen0Mask
	}
	return v &^ RegisterWaveFieldCiccen0Mask
}

// GetCiccen1 returns the CICCEN1 field of v.
func (v RegisterWaveValue) GetCiccen1() bool {
	return v&RegisterWaveFieldCiccen1Mask != 0
}

// WithCiccen1 returns v with the CICCEN1 field set to value.
func (v RegisterWaveValue) WithCiccen1(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldCiccen1Mask
	}
	return v &^ RegisterWaveFieldCiccen1Mask
}

// GetCiccen2 returns the CICCEN2 field of v.
func (v RegisterWaveValue) GetCiccen2() bool {
	return v&RegisterWaveFieldCiccen2Mask != 0
}

// WithCiccen2 returns v with the CICCEN2 field set to value.
func (v RegisterWaveValue) WithCiccen2(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldCiccen2Mask
	}
	return v &^ RegisterWaveFieldCiccen2Mask
}

// GetCiccen3 returns the CICCEN3 field of v.
func (v RegisterWaveValue) GetCiccen3() bool {
	return v&RegisterWaveFieldCiccen3Mask != 0
}

// WithCiccen3 returns v with the CICCEN3 field set to value.
func (v RegisterWaveValue) WithCiccen3(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldCiccen3Mask
	}
	return v &^ RegisterWaveFieldCiccen3Mask
}

// GetPol0 returns the POL0 field of v.
func (v RegisterWaveValue) GetPol0() bool {
	return v&RegisterWaveFieldPol0Mask != 0
}

// WithPol0 returns v with the POL0 field set to value.
func (v RegisterWaveValue) WithPol0(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldPol0Mask
	}
	return v &^ RegisterWaveFieldPol0Mask
}

// GetPol1 returns the POL1 field of v.
func (v RegisterWaveValue) GetPol1() bool {
	return v&RegisterWaveFieldPol1Mask != 0
}

// WithPol1 returns v with the POL1 field set to value.
func (v RegisterWaveValue) WithPol1(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldPol1Mask
	}
	return v &^ RegisterWaveFieldPol1Mask
}

// GetPol2 returns the POL2 field of v.
func (v RegisterWaveValue) GetPol2() bool {
	return v&RegisterWaveFieldPol2Mask != 0
}

// WithPol2 returns v with the POL2 field set to value.
func (v RegisterWaveValue) WithPol2(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldPol2Mask
	}
	return v &^ RegisterWaveFieldPol2Mask
}

// GetPol3 returns the POL3 field of v.
func (v RegisterWaveValue) GetPol3() bool {
	return v&RegisterWaveFieldPol3Mask != 0
}

// WithPol3 returns v with the POL3 field set to value.
func (v RegisterWaveValue) WithPol3(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldPol3Mask
	}
	return v &^ RegisterWaveFieldPol3Mask
}

// GetSwap0 returns the SWAP0 field of v.
func (v RegisterWaveValue) GetSwap0() bool {
	return v&RegisterWaveFieldSwap0Mask != 0
}

// WithSwap0 returns v with the SWAP0 field set to value.
func (v RegisterWaveValue) WithSwap0(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldSwap0Mask
	}
	return v &^ RegisterWaveFieldSwap0Mask
}

// GetSwap1 returns the SWAP1 field of v.
func (v RegisterWaveValue) GetSwap1() bool {
	return v&RegisterWaveFieldSwap1Mask != 0
}

// WithSwap1 returns v with the SWAP1 field set to value.
func (v RegisterWaveValue) WithSwap1(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldSwap1Mask
	}
	return v &^ RegisterWaveFieldSwap1Mask
}

// GetSwap2 returns the SWAP2 field of v.
func (v RegisterWaveValue) GetSwap2() bool {
	return v&RegisterWaveFieldSwap2Mask != 0
}

// WithSwap2 returns v with the SWAP2 field set to value.
func (v RegisterWaveValue) WithSwap2(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldSwap2Mask
	}
	return v &^ RegisterWaveFieldSwap2Mask
}

// GetSwap3 returns the SWAP3 field of v.
func (v RegisterWaveValue) GetSwap3() bool {
	return v&RegisterWaveFieldSwap3Mask != 0
}

// WithSwap3 returns v with the SWAP3 field set to value.
func (v RegisterWaveValue) WithSwap3(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldSwap3Mask
	}
	return v &^ RegisterWaveFieldSwap3Mask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.WAVE is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterWaveType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -52)))&0x40 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.WAVE is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterWaveType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -52)))&0x40 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterWaveType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterPerType Period
type RegisterPerType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterPerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterPerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterPerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterPerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerFieldDith4dithercyShift = 0
	RegisterPerFieldDith4dithercyMask  = 0xf
)

// GetDith4dithercy Dithering Cycle Number
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDith4dithercy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDith4dithercyMask) >> RegisterPerFieldDith4dithercyShift)
}

// SetDith4dithercy Dithering Cycle Number
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDith4dithercy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDith4dithercyMask)|(uint32(value)<<RegisterPerFieldDith4dithercyShift))
	r.WaitWrite()
}

const (
	RegisterPerFieldDith5dithercyShift = 0
	RegisterPerFieldDith5dithercyMask  = 0x1f
)

// GetDith5dithercy Dithering Cycle Number
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDith5dithercy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDith5dithercyMask) >> RegisterPerFieldDith5dithercyShift)
}

// SetDith5dithercy Dithering Cycle Number
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDith5dithercy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDith5dithercyMask)|(uint32(value)<<RegisterPerFieldDith5dithercyShift))
	r.WaitWrite()
}

const (
	RegisterPerFieldDith6dithercyShift = 0
	RegisterPerFieldDith6dithercyMask  = 0x3f
)

// GetDith6dithercy Dithering Cycle Number
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDith6dithercy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDith6dithercyMask) >> RegisterPerFieldDith6dithercyShift)
}

// SetDith6dithercy Dithering Cycle Number
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDith6dithercy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDith6dithercyMask)|(uint32(value)<<RegisterPerFieldDith6dithercyShift))
	r.WaitWrite()
}

const (
	RegisterPerFieldDefaultperShift = 0
	RegisterPerFieldDefaultperMask  = 0xffffff
)

// GetDefaultper Period Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDefaultper() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDefaultperMask) >> RegisterPerFieldDefaultperShift)
}

// SetDefaultper Period Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDefaultper(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDefaultperMask)|(uint32(value)<<RegisterPerFieldDefaultperShift))
	r.WaitWrite()
}

const (
	RegisterPerFieldDith4perShift = 4
	RegisterPerFieldDith4perMask  = 0xfffff0
)

// GetDith4per Period Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDith4per() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDith4perMask) >> RegisterPerFieldDith4perShift)
}

// SetDith4per Period Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDith4per(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDith4perMask)|(uint32(value)<<RegisterPerFieldDith4perShift))
	r.WaitWrite()
}

const (
	RegisterPerFieldDith5perShift = 5
	RegisterPerFieldDith5perMask  = 0xffffe0
)

// GetDith5per Period Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDith5per() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDith5perMask) >> RegisterPerFieldDith5perShift)
}

// SetDith5per Period Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDith5per(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDith5perMask)|(uint32(value)<<RegisterPerFieldDith5perShift))
	r.WaitWrite()
}

const (
	RegisterPerFieldDith6perShift = 6
	RegisterPerFieldDith6perMask  = 0xffffc0
)

// GetDith6per Period Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDith6per() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDith6perMask) >> RegisterPerFieldDith6perShift)
}

// SetDith6per Period Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDith6per(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDith6perMask)|(uint32(value)<<RegisterPerFieldDith6perShift))
	r.WaitWrite()
}

// RegisterPerValue is a whole value of the PER register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterPerValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterPerType) LoadValue() RegisterPerValue {
	return RegisterPerValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterPerType) StoreValue(v RegisterPerValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetDith4dithercy returns the DITH4_DITHERCY field of v.
func (v RegisterPerValue) GetDith4dithercy() uint8 {
	return uint8((v & RegisterPerFieldDith4dithercyMask) >> RegisterPerFieldDith4dithercyShift)
}

// WithDith4dithercy returns v with the DITH4_DITHERCY field set to value.
func (v RegisterPerValue) WithDith4dithercy(value uint8) RegisterPerValue {
	return (v &^ RegisterPerFieldDith4dithercyMask) | ((RegisterPerValue(value) << RegisterPerFieldDith4dithercyShift) & RegisterPerFieldDith4dithercyMask)
}

// GetDith5dithercy returns the DITH5_DITHERCY field of v.
func (v RegisterPerValue) GetDith5dithercy() uint8 {
	return uint8((v & RegisterPerFieldDith5dithercyMask) >> RegisterPerFieldDith5dithercyShift)
}

// WithDith5dithercy returns v with the DITH5_DITHERCY field set to value.
func (v RegisterPerValue) WithDith5dithercy(value uint8) RegisterPerValue {
	return (v &^ RegisterPerFieldDith5dithercyMask) | ((RegisterPerValue(value) << RegisterPerFieldDith5dithercyShift) & RegisterPerFieldDith5dithercyMask)
}

// GetDith6dithercy returns the DITH6_DITHERCY field of v.
func (v RegisterPerValue) GetDith6dithercy() uint8 {
	return uint8((v & RegisterPerFieldDith6dithercyMask) >> RegisterPerFieldDith6dithercyShift)
}

// WithDith6dithercy returns v with the DITH6_DITHERCY field set to value.
func (v RegisterPerValue) WithDith6dithercy(value uint8) RegisterPerValue {
	return (v &^ RegisterPerFieldDith6dithercyMask) | ((RegisterPerValue(value) << RegisterPerFieldDith6dithercyShift) & RegisterPerFieldDith6dithercyMask)
}

// GetDefaultper returns the DEFAULT_PER field of v.
func (v RegisterPerValue) GetDefaultper() uint32 {
	return uint32((v & RegisterPerFieldDefaultperMask) >> RegisterPerFieldDefaultperShift)
}

// WithDefaultper returns v with the DEFAULT_PER field set to value.
func (v RegisterPerValue) WithDefaultper(value uint32) RegisterPerValue {
	return (v &^ RegisterPerFieldDefaultperMask) | ((RegisterPerValue(value) << RegisterPerFieldDefaultperShift) & RegisterPerFieldDefaultperMask)
}

// GetDith4per returns the DITH4_PER field of v.
func (v RegisterPerValue) GetDith4per() uint32 {
	return uint32((v & RegisterPerFieldDith4perMask) >> RegisterPerFieldDith4perShift)
}

// WithDith4per returns v with the DITH4_PER field set to value.
func (v RegisterPerValue) WithDith4per(value uint32) RegisterPerValue {
	return (v &^ RegisterPerFieldDith4perMask) | ((RegisterPerValue(value) << RegisterPerFieldDith4perShift) & RegisterPerFieldDith4perMask)
}

// GetDith5per returns the DITH5_PER field of v.
func (v RegisterPerValue) GetDith5per() uint32 {
	return uint32((v & RegisterPerFieldDith5perMask) >> RegisterPerFieldDith5perShift)
}

// WithDith5per returns v with the DITH5_PER field set to value.
func (v RegisterPerValue) WithDith5per(value uint32) RegisterPerValue {
	return (v &^ RegisterPerFieldDith5perMask) | ((RegisterPerValue(value) << RegisterPerFieldDith5perShift) & RegisterPerFieldDith5perMask)
}

// GetDith6per returns the DITH6_PER field of v.
func (v RegisterPerValue) GetDith6per() uint32 {
	return uint32((v & RegisterPerFieldDith6perMask) >> RegisterPerFieldDith6perShift)
}

// WithDith6per returns v with the DITH6_PER field set to value.
func (v RegisterPerValue) WithDith6per(value uint32) RegisterPerValue {
	return (v &^ RegisterPerFieldDith6perMask) | ((RegisterPerValue(value) << RegisterPerFieldDith6perShift) & RegisterPerFieldDith6perMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.PER is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterPerType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -56)))&0x80 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.PER is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterPerType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -56)))&0x80 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterPerType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCcType Compare and Capture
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
	RegisterCcFieldDith4dithercyShift = 0
	RegisterCcFieldDith4dithercyMask  = 0xf
)

// GetDith4dithercy Dithering Cycle Number
func (r *RegisterCcType) GetDith4dithercy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDith4dithercyMask) >> RegisterCcFieldDith4dithercyShift)
}

// SetDith4dithercy Dithering Cycle Number
func (r *RegisterCcType) SetDith4dithercy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDith4dithercyMask)|(uint32(value)<<RegisterCcFieldDith4dithercyShift))
}

const (
	RegisterCcFieldDith5dithercyShift = 0
	RegisterCcFieldDith5dithercyMask  = 0x1f
)

// GetDith5dithercy Dithering Cycle Number
func (r *RegisterCcType) GetDith5dithercy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDith5dithercyMask) >> RegisterCcFieldDith5dithercyShift)
}

// SetDith5dithercy Dithering Cycle Number
func (r *RegisterCcType) SetDith5dithercy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDith5dithercyMask)|(uint32(value)<<RegisterCcFieldDith5dithercyShift))
}

const (
	RegisterCcFieldDith6dithercyShift = 0
	RegisterCcFieldDith6dithercyMask  = 0x3f
)

// GetDith6dithercy Dithering Cycle Number
func (r *RegisterCcType) GetDith6dithercy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDith6dithercyMask) >> RegisterCcFieldDith6dithercyShift)
}

// SetDith6dithercy Dithering Cycle Number
func (r *RegisterCcType) SetDith6dithercy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDith6dithercyMask)|(uint32(value)<<RegisterCcFieldDith6dithercyShift))
}

const (
	RegisterCcFieldDefaultccShift = 0
	RegisterCcFieldDefaultccMask  = 0xffffff
)

// GetDefaultcc Channel Compare/Capture Value
func (r *RegisterCcType) GetDefaultcc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDefaultccMask) >> RegisterCcFieldDefaultccShift)
}

// SetDefaultcc Channel Compare/Capture Value
func (r *RegisterCcType) SetDefaultcc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDefaultccMask)|(uint32(value)<<RegisterCcFieldDefaultccShift))
}

const (
	RegisterCcFieldDith4ccShift = 4
	RegisterCcFieldDith4ccMask  = 0xfffff0
)

// GetDith4cc Channel Compare/Capture Value
func (r *RegisterCcType) GetDith4cc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDith4ccMask) >> RegisterCcFieldDith4ccShift)
}

// SetDith4cc Channel Compare/Capture Value
func (r *RegisterCcType) SetDith4cc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDith4ccMask)|(uint32(value)<<RegisterCcFieldDith4ccShift))
}

const (
	RegisterCcFieldDith5ccShift = 5
	RegisterCcFieldDith5ccMask  = 0xffffe0
)

// GetDith5cc Channel Compare/Capture Value
func (r *RegisterCcType) GetDith5cc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDith5ccMask) >> RegisterCcFieldDith5ccShift)
}

// SetDith5cc Channel Compare/Capture Value
func (r *RegisterCcType) SetDith5cc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDith5ccMask)|(uint32(value)<<RegisterCcFieldDith5ccShift))
}

const (
	RegisterCcFieldDith6ccShift = 6
	RegisterCcFieldDith6ccMask  = 0xffffc0
)

// GetDith6cc Channel Compare/Capture Value
func (r *RegisterCcType) GetDith6cc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDith6ccMask) >> RegisterCcFieldDith6ccShift)
}

// SetDith6cc Channel Compare/Capture Value
func (r *RegisterCcType) SetDith6cc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDith6ccMask)|(uint32(value)<<RegisterCcFieldDith6ccShift))
}

// RegisterPattbType Pattern Buffer
type RegisterPattbType uint16

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterPattbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterPattbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterPattbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterPattbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterPattbFieldPgeb0Shift = 0
	RegisterPattbFieldPgeb0Mask  = 0x1
)

// GetPgeb0 Pattern Generator 0 Output Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgeb0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgeb0Mask) != 0
}

// SetPgeb0 Pattern Generator 0 Output Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgeb0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgeb0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgeb0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgeb1Shift = 1
	RegisterPattbFieldPgeb1Mask  = 0x2
)

// GetPgeb1 Pattern Generator 1 Output Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgeb1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgeb1Mask) != 0
}

// SetPgeb1 Pattern Generator 1 Output Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgeb1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgeb1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgeb1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgeb2Shift = 2
	RegisterPattbFieldPgeb2Mask  = 0x4
)

// GetPgeb2 Pattern Generator 2 Output Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgeb2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgeb2Mask) != 0
}

// SetPgeb2 Pattern Generator 2 Output Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgeb2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgeb2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgeb2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgeb3Shift = 3
	RegisterPattbFieldPgeb3Mask  = 0x8
)

// GetPgeb3 Pattern Generator 3 Output Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgeb3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgeb3Mask) != 0
}

// SetPgeb3 Pattern Generator 3 Output Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgeb3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgeb3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgeb3Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgeb4Shift = 4
	RegisterPattbFieldPgeb4Mask  = 0x10
)

// GetPgeb4 Pattern Generator 4 Output Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgeb4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgeb4Mask) != 0
}

// SetPgeb4 Pattern Generator 4 Output Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgeb4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgeb4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgeb4Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgeb5Shift = 5
	RegisterPattbFieldPgeb5Mask  = 0x20
)

// GetPgeb5 Pattern Generator 5 Output Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgeb5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgeb5Mask) != 0
}

// SetPgeb5 Pattern Generator 5 Output Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgeb5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgeb5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgeb5Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgeb6Shift = 6
	RegisterPattbFieldPgeb6Mask  = 0x40
)

// GetPgeb6 Pattern Generator 6 Output Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgeb6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgeb6Mask) != 0
}

// SetPgeb6 Pattern Generator 6 Output Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgeb6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgeb6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgeb6Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgeb7Shift = 7
	RegisterPattbFieldPgeb7Mask  = 0x80
)

// GetPgeb7 Pattern Generator 7 Output Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgeb7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgeb7Mask) != 0
}

// SetPgeb7 Pattern Generator 7 Output Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgeb7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgeb7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgeb7Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgvb0Shift = 8
	RegisterPattbFieldPgvb0Mask  = 0x100
)

// GetPgvb0 Pattern Generator 0 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgvb0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgvb0Mask) != 0
}

// SetPgvb0 Pattern Generator 0 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgvb0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgvb0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgvb0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgvb1Shift = 9
	RegisterPattbFieldPgvb1Mask  = 0x200
)

// GetPgvb1 Pattern Generator 1 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgvb1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgvb1Mask) != 0
}

// SetPgvb1 Pattern Generator 1 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgvb1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgvb1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgvb1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgvb2Shift = 10
	RegisterPattbFieldPgvb2Mask  = 0x400
)

// GetPgvb2 Pattern Generator 2 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgvb2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgvb2Mask) != 0
}

// SetPgvb2 Pattern Generator 2 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgvb2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgvb2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgvb2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgvb3Shift = 11
	RegisterPattbFieldPgvb3Mask  = 0x800
)

// GetPgvb3 Pattern Generator 3 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgvb3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgvb3Mask) != 0
}

// SetPgvb3 Pattern Generator 3 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgvb3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgvb3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgvb3Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgvb4Shift = 12
	RegisterPattbFieldPgvb4Mask  = 0x1000
)

// GetPgvb4 Pattern Generator 4 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgvb4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgvb4Mask) != 0
}

// SetPgvb4 Pattern Generator 4 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgvb4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgvb4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgvb4Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgvb5Shift = 13
	RegisterPattbFieldPgvb5Mask  = 0x2000
)

// GetPgvb5 Pattern Generator 5 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgvb5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgvb5Mask) != 0
}

// SetPgvb5 Pattern Generator 5 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgvb5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgvb5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgvb5Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgvb6Shift = 14
	RegisterPattbFieldPgvb6Mask  = 0x4000
)

// GetPgvb6 Pattern Generator 6 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgvb6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgvb6Mask) != 0
}

// SetPgvb6 Pattern Generator 6 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgvb6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgvb6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgvb6Mask)
	}
	r.WaitWrite()
}

const (
	RegisterPattbFieldPgvb7Shift = 15
	RegisterPattbFieldPgvb7Mask  = 0x8000
)

// GetPgvb7 Pattern Generator 7 Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPattbType) GetPgvb7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbFieldPgvb7Mask) != 0
}

// SetPgvb7 Pattern Generator 7 Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPattbType) SetPgvb7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbFieldPgvb7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbFieldPgvb7Mask)
	}
	r.WaitWrite()
}

// RegisterPattbValue is a whole value of the PATTB register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterPattbValue uint16

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterPattbType) LoadValue() RegisterPattbValue {
	return RegisterPattbValue(volatile.LoadUint16((*uint16)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterPattbType) StoreValue(v RegisterPattbValue) {
	volatile.StoreUint16((*uint16)(r), uint16(v))
	r.WaitWrite()
}

// GetPgeb0 returns the PGEB0 field of v.
func (v RegisterPattbValue) GetPgeb0() bool {
	return v&RegisterPattbFieldPgeb0Mask != 0
}

// WithPgeb0 returns v with the PGEB0 field set to value.
func (v RegisterPattbValue) WithPgeb0(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgeb0Mask
	}
	return v &^ RegisterPattbFieldPgeb0Mask
}

// GetPgeb1 returns the PGEB1 field of v.
func (v RegisterPattbValue) GetPgeb1() bool {
	return v&RegisterPattbFieldPgeb1Mask != 0
}

// WithPgeb1 returns v with the PGEB1 field set to value.
func (v RegisterPattbValue) WithPgeb1(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgeb1Mask
	}
	return v &^ RegisterPattbFieldPgeb1Mask
}

// GetPgeb2 returns the PGEB2 field of v.
func (v RegisterPattbValue) GetPgeb2() bool {
	return v&RegisterPattbFieldPgeb2Mask != 0
}

// WithPgeb2 returns v with the PGEB2 field set to value.
func (v RegisterPattbValue) WithPgeb2(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgeb2Mask
	}
	return v &^ RegisterPattbFieldPgeb2Mask
}

// GetPgeb3 returns the PGEB3 field of v.
func (v RegisterPattbValue) GetPgeb3() bool {
	return v&RegisterPattbFieldPgeb3Mask != 0
}

// WithPgeb3 returns v with the PGEB3 field set to value.
func (v RegisterPattbValue) WithPgeb3(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgeb3Mask
	}
	return v &^ RegisterPattbFieldPgeb3Mask
}

// GetPgeb4 returns the PGEB4 field of v.
func (v RegisterPattbValue) GetPgeb4() bool {
	return v&RegisterPattbFieldPgeb4Mask != 0
}

// WithPgeb4 returns v with the PGEB4 field set to value.
func (v RegisterPattbValue) WithPgeb4(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgeb4Mask
	}
	return v &^ RegisterPattbFieldPgeb4Mask
}

// GetPgeb5 returns the PGEB5 field of v.
func (v RegisterPattbValue) GetPgeb5() bool {
	return v&RegisterPattbFieldPgeb5Mask != 0
}

// WithPgeb5 returns v with the PGEB5 field set to value.
func (v RegisterPattbValue) WithPgeb5(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgeb5Mask
	}
	return v &^ RegisterPattbFieldPgeb5Mask
}

// GetPgeb6 returns the PGEB6 field of v.
func (v RegisterPattbValue) GetPgeb6() bool {
	return v&RegisterPattbFieldPgeb6Mask != 0
}

// WithPgeb6 returns v with the PGEB6 field set to value.
func (v RegisterPattbValue) WithPgeb6(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgeb6Mask
	}
	return v &^ RegisterPattbFieldPgeb6Mask
}

// GetPgeb7 returns the PGEB7 field of v.
func (v RegisterPattbValue) GetPgeb7() bool {
	return v&RegisterPattbFieldPgeb7Mask != 0
}

// WithPgeb7 returns v with the PGEB7 field set to value.
func (v RegisterPattbValue) WithPgeb7(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgeb7Mask
	}
	return v &^ RegisterPattbFieldPgeb7Mask
}

// GetPgvb0 returns the PGVB0 field of v.
func (v RegisterPattbValue) GetPgvb0() bool {
	return v&RegisterPattbFieldPgvb0Mask != 0
}

// WithPgvb0 returns v with the PGVB0 field set to value.
func (v RegisterPattbValue) WithPgvb0(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgvb0Mask
	}
	return v &^ RegisterPattbFieldPgvb0Mask
}

// GetPgvb1 returns the PGVB1 field of v.
func (v RegisterPattbValue) GetPgvb1() bool {
	return v&RegisterPattbFieldPgvb1Mask != 0
}

// WithPgvb1 returns v with the PGVB1 field set to value.
func (v RegisterPattbValue) WithPgvb1(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgvb1Mask
	}
	return v &^ RegisterPattbFieldPgvb1Mask
}

// GetPgvb2 returns the PGVB2 field of v.
func (v RegisterPattbValue) GetPgvb2() bool {
	return v&RegisterPattbFieldPgvb2Mask != 0
}

// WithPgvb2 returns v with the PGVB2 field set to value.
func (v RegisterPattbValue) WithPgvb2(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgvb2Mask
	}
	return v &^ RegisterPattbFieldPgvb2Mask
}

// GetPgvb3 returns the PGVB3 field of v.
func (v RegisterPattbValue) GetPgvb3() bool {
	return v&RegisterPattbFieldPgvb3Mask != 0
}

// WithPgvb3 returns v with the PGVB3 field set to value.
func (v RegisterPattbValue) WithPgvb3(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgvb3Mask
	}
	return v &^ RegisterPattbFieldPgvb3Mask
}

// GetPgvb4 returns the PGVB4 field of v.
func (v RegisterPattbValue) GetPgvb4() bool {
	return v&RegisterPattbFieldPgvb4Mask != 0
}

// WithPgvb4 returns v with the PGVB4 field set to value.
func (v RegisterPattbValue) WithPgvb4(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgvb4Mask
	}
	return v &^ RegisterPattbFieldPgvb4Mask
}

// GetPgvb5 returns the PGVB5 field of v.
func (v RegisterPattbValue) GetPgvb5() bool {
	return v&RegisterPattbFieldPgvb5Mask != 0
}

// WithPgvb5 returns v with the PGVB5 field set to value.
func (v RegisterPattbValue) WithPgvb5(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgvb5Mask
	}
	return v &^ RegisterPattbFieldPgvb5Mask
}

// GetPgvb6 returns the PGVB6 field of v.
func (v RegisterPattbValue) GetPgvb6() bool {
	return v&RegisterPattbFieldPgvb6Mask != 0
}

// WithPgvb6 returns v with the PGVB6 field set to value.
func (v RegisterPattbValue) WithPgvb6(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgvb6Mask
	}
	return v &^ RegisterPattbFieldPgvb6Mask
}

// GetPgvb7 returns the PGVB7 field of v.
func (v RegisterPattbValue) GetPgvb7() bool {
	return v&RegisterPattbFieldPgvb7Mask != 0
}

// WithPgvb7 returns v with the PGVB7 field set to value.
func (v RegisterPattbValue) WithPgvb7(value bool) RegisterPattbValue {
	if value {
		return v | RegisterPattbFieldPgvb7Mask
	}
	return v &^ RegisterPattbFieldPgvb7Mask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.PATTB is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterPattbType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -92)))&0x10000 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.PATTB is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterPattbType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -92)))&0x10000 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterPattbType) StoreAndWait(value uint16) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterWavebType Waveform Control Buffer
type RegisterWavebType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterWavebType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterWavebType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterWavebType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterWavebType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterWavebFieldWavegenbEnumType uint8

const (
	// RegisterWavebFieldWavegenbEnumNfrq Normal frequency
	RegisterWavebFieldWavegenbEnumNfrq RegisterWavebFieldWavegenbEnumType = 0x0

	// RegisterWavebFieldWavegenbEnumMfrq Match frequency
	RegisterWavebFieldWavegenbEnumMfrq RegisterWavebFieldWavegenbEnumType = 0x1

	// RegisterWavebFieldWavegenbEnumNpwm Normal PWM
	RegisterWavebFieldWavegenbEnumNpwm RegisterWavebFieldWavegenbEnumType = 0x2

	// RegisterWavebFieldWavegenbEnumDscritical Dual-slope critical
	RegisterWavebFieldWavegenbEnumDscritical RegisterWavebFieldWavegenbEnumType = 0x4

	// RegisterWavebFieldWavegenbEnumDsbottom Dual-slope with interrupt/event condition when COUNT reaches ZERO
	RegisterWavebFieldWavegenbEnumDsbottom RegisterWavebFieldWavegenbEnumType = 0x5

	// RegisterWavebFieldWavegenbEnumDsboth Dual-slope with interrupt/event condition when COUNT reaches ZERO or TOP
	RegisterWavebFieldWavegenbEnumDsboth RegisterWavebFieldWavegenbEnumType = 0x6

	// RegisterWavebFieldWavegenbEnumDstop Dual-slope with interrupt/event condition when COUNT reaches TOP
	RegisterWavebFieldWavegenbEnumDstop RegisterWavebFieldWavegenbEnumType = 0x7

	RegisterWavebFieldWavegenbShift = 0
	RegisterWavebFieldWavegenbMask  = 0x7
)

// GetWavegenb Waveform Generation Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetWavegenb() RegisterWavebFieldWavegenbEnumType {
	return RegisterWavebFieldWavegenbEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldWavegenbMask) >> RegisterWavebFieldWavegenbShift)
}

// SetWavegenb Waveform Generation Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetWavegenb(value RegisterWavebFieldWavegenbEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldWavegenbMask)|(uint32(value)<<RegisterWavebFieldWavegenbShift))
	r.WaitWrite()
}

type RegisterWavebFieldRampbEnumType uint8

const (
	// RegisterWavebFieldRampbEnumRamp1 RAMP1 operation
	RegisterWavebFieldRampbEnumRamp1 RegisterWavebFieldRampbEnumType = 0x0

	// RegisterWavebFieldRampbEnumRamp2a Alternative RAMP2 operation
	RegisterWavebFieldRampbEnumRamp2a RegisterWavebFieldRampbEnumType = 0x1

	// RegisterWavebFieldRampbEnumRamp2 RAMP2 operation
	RegisterWavebFieldRampbEnumRamp2 RegisterWavebFieldRampbEnumType = 0x2

	RegisterWavebFieldRampbShift = 4
	RegisterWavebFieldRampbMask  = 0x30
)

// GetRampb Ramp Mode Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetRampb() RegisterWavebFieldRampbEnumType {
	return RegisterWavebFieldRampbEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldRampbMask) >> RegisterWavebFieldRampbShift)
}

// SetRampb Ramp Mode Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetRampb(value RegisterWavebFieldRampbEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldRampbMask)|(uint32(value)<<RegisterWavebFieldRampbShift))
	r.WaitWrite()
}

const (
	RegisterWavebFieldCiperenbShift = 7
	RegisterWavebFieldCiperenbMask  = 0x80
)

// GetCiperenb Circular Period Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetCiperenb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldCiperenbMask) != 0
}

// SetCiperenb Circular Period Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetCiperenb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldCiperenbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldCiperenbMask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldCiccenb0Shift = 8
	RegisterWavebFieldCiccenb0Mask  = 0x100
)

// GetCiccenb0 Circular Channel 0 Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetCiccenb0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldCiccenb0Mask) != 0
}

// SetCiccenb0 Circular Channel 0 Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetCiccenb0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldCiccenb0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldCiccenb0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldCiccenb1Shift = 9
	RegisterWavebFieldCiccenb1Mask  = 0x200
)

// GetCiccenb1 Circular Channel 1 Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetCiccenb1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldCiccenb1Mask) != 0
}

// SetCiccenb1 Circular Channel 1 Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetCiccenb1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldCiccenb1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldCiccenb1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldCiccenb2Shift = 10
	RegisterWavebFieldCiccenb2Mask  = 0x400
)

// GetCiccenb2 Circular Channel 2 Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetCiccenb2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldCiccenb2Mask) != 0
}

// SetCiccenb2 Circular Channel 2 Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetCiccenb2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldCiccenb2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldCiccenb2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldCiccenb3Shift = 11
	RegisterWavebFieldCiccenb3Mask  = 0x800
)

// GetCiccenb3 Circular Channel 3 Enable Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetCiccenb3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldCiccenb3Mask) != 0
}

// SetCiccenb3 Circular Channel 3 Enable Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetCiccenb3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldCiccenb3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldCiccenb3Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldPolb0Shift = 16
	RegisterWavebFieldPolb0Mask  = 0x10000
)

// GetPolb0 Channel 0 Polarity Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetPolb0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldPolb0Mask) != 0
}

// SetPolb0 Channel 0 Polarity Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetPolb0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldPolb0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldPolb0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldPolb1Shift = 17
	RegisterWavebFieldPolb1Mask  = 0x20000
)

// GetPolb1 Channel 1 Polarity Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetPolb1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldPolb1Mask) != 0
}

// SetPolb1 Channel 1 Polarity Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetPolb1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldPolb1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldPolb1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldPolb2Shift = 18
	RegisterWavebFieldPolb2Mask  = 0x40000
)

// GetPolb2 Channel 2 Polarity Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetPolb2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldPolb2Mask) != 0
}

// SetPolb2 Channel 2 Polarity Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetPolb2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldPolb2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldPolb2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldPolb3Shift = 19
	RegisterWavebFieldPolb3Mask  = 0x80000
)

// GetPolb3 Channel 3 Polarity Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetPolb3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldPolb3Mask) != 0
}

// SetPolb3 Channel 3 Polarity Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetPolb3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldPolb3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldPolb3Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldSwapb0Shift = 24
	RegisterWavebFieldSwapb0Mask  = 0x1000000
)

// GetSwapb0 Swap DTI Output Pair 0 Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetSwapb0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldSwapb0Mask) != 0
}

// SetSwapb0 Swap DTI Output Pair 0 Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetSwapb0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldSwapb0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldSwapb0Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldSwapb1Shift = 25
	RegisterWavebFieldSwapb1Mask  = 0x2000000
)

// GetSwapb1 Swap DTI Output Pair 1 Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetSwapb1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldSwapb1Mask) != 0
}

// SetSwapb1 Swap DTI Output Pair 1 Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetSwapb1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldSwapb1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldSwapb1Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldSwapb2Shift = 26
	RegisterWavebFieldSwapb2Mask  = 0x4000000
)

// GetSwapb2 Swap DTI Output Pair 2 Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetSwapb2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldSwapb2Mask) != 0
}

// SetSwapb2 Swap DTI Output Pair 2 Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetSwapb2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldSwapb2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldSwapb2Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWavebFieldSwapb3Shift = 27
	RegisterWavebFieldSwapb3Mask  = 0x8000000
)

// GetSwapb3 Swap DTI Output Pair 3 Buffer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWavebType) GetSwapb3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWavebFieldSwapb3Mask) != 0
}

// SetSwapb3 Swap DTI Output Pair 3 Buffer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWavebType) SetSwapb3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWavebFieldSwapb3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWavebFieldSwapb3Mask)
	}
	r.WaitWrite()
}

// RegisterWavebValue is a whole value of the WAVEB register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterWavebValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterWavebType) LoadValue() RegisterWavebValue {
	return RegisterWavebValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterWavebType) StoreValue(v RegisterWavebValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetWavegenb returns the WAVEGENB field of v.
func (v RegisterWavebValue) GetWavegenb() RegisterWavebFieldWavegenbEnumType {
	return RegisterWavebFieldWavegenbEnumType((v & RegisterWavebFieldWavegenbMask) >> RegisterWavebFieldWavegenbShift)
}

// WithWavegenb returns v with the WAVEGENB field set to value.
func (v RegisterWavebValue) WithWavegenb(value RegisterWavebFieldWavegenbEnumType) RegisterWavebValue {
	return (v &^ RegisterWavebFieldWavegenbMask) | ((RegisterWavebValue(value) << RegisterWavebFieldWavegenbShift) & RegisterWavebFieldWavegenbMask)
}

// GetRampb returns the RAMPB field of v.
func (v RegisterWavebValue) GetRampb() RegisterWavebFieldRampbEnumType {
	return RegisterWavebFieldRampbEnumType((v & RegisterWavebFieldRampbMask) >> RegisterWavebFieldRampbShift)
}

// WithRampb returns v with the RAMPB field set to value.
func (v RegisterWavebValue) WithRampb(value RegisterWavebFieldRampbEnumType) RegisterWavebValue {
	return (v &^ RegisterWavebFieldRampbMask) | ((RegisterWavebValue(value) << RegisterWavebFieldRampbShift) & RegisterWavebFieldRampbMask)
}

// GetCiperenb returns the CIPERENB field of v.
func (v RegisterWavebValue) GetCiperenb() bool {
	return v&RegisterWavebFieldCiperenbMask != 0
}

// WithCiperenb returns v with the CIPERENB field set to value.
func (v RegisterWavebValue) WithCiperenb(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldCiperenbMask
	}
	return v &^ RegisterWavebFieldCiperenbMask
}

// GetCiccenb0 returns the CICCENB0 field of v.
func (v RegisterWavebValue) GetCiccenb0() bool {
	return v&RegisterWavebFieldCiccenb0Mask != 0
}

// WithCiccenb0 returns v with the CICCENB0 field set to value.
func (v RegisterWavebValue) WithCiccenb0(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldCiccenb0Mask
	}
	return v &^ RegisterWavebFieldCiccenb0Mask
}

// GetCiccenb1 returns the CICCENB1 field of v.
func (v RegisterWavebValue) GetCiccenb1() bool {
	return v&RegisterWavebFieldCiccenb1Mask != 0
}

// WithCiccenb1 returns v with the CICCENB1 field set to value.
func (v RegisterWavebValue) WithCiccenb1(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldCiccenb1Mask
	}
	return v &^ RegisterWavebFieldCiccenb1Mask
}

// GetCiccenb2 returns the CICCENB2 field of v.
func (v RegisterWavebValue) GetCiccenb2() bool {
	return v&RegisterWavebFieldCiccenb2Mask != 0
}

// WithCiccenb2 returns v with the CICCENB2 field set to value.
func (v RegisterWavebValue) WithCiccenb2(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldCiccenb2Mask
	}
	return v &^ RegisterWavebFieldCiccenb2Mask
}

// GetCiccenb3 returns the CICCENB3 field of v.
func (v RegisterWavebValue) GetCiccenb3() bool {
	return v&RegisterWavebFieldCiccenb3Mask != 0
}

// WithCiccenb3 returns v with the CICCENB3 field set to value.
func (v RegisterWavebValue) WithCiccenb3(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldCiccenb3Mask
	}
	return v &^ RegisterWavebFieldCiccenb3Mask
}

// GetPolb0 returns the POLB0 field of v.
func (v RegisterWavebValue) GetPolb0() bool {
	return v&RegisterWavebFieldPolb0Mask != 0
}

// WithPolb0 returns v with the POLB0 field set to value.
func (v RegisterWavebValue) WithPolb0(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldPolb0Mask
	}
	return v &^ RegisterWavebFieldPolb0Mask
}

// GetPolb1 returns the POLB1 field of v.
func (v RegisterWavebValue) GetPolb1() bool {
	return v&RegisterWavebFieldPolb1Mask != 0
}

// WithPolb1 returns v with the POLB1 field set to value.
func (v RegisterWavebValue) WithPolb1(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldPolb1Mask
	}
	return v &^ RegisterWavebFieldPolb1Mask
}

// GetPolb2 returns the POLB2 field of v.
func (v RegisterWavebValue) GetPolb2() bool {
	return v&RegisterWavebFieldPolb2Mask != 0
}

// WithPolb2 returns v with the POLB2 field set to value.
func (v RegisterWavebValue) WithPolb2(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldPolb2Mask
	}
	return v &^ RegisterWavebFieldPolb2Mask
}

// GetPolb3 returns the POLB3 field of v.
func (v RegisterWavebValue) GetPolb3() bool {
	return v&RegisterWavebFieldPolb3Mask != 0
}

// WithPolb3 returns v with the POLB3 field set to value.
func (v RegisterWavebValue) WithPolb3(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldPolb3Mask
	}
	return v &^ RegisterWavebFieldPolb3Mask
}

// GetSwapb0 returns the SWAPB0 field of v.
func (v RegisterWavebValue) GetSwapb0() bool {
	return v&RegisterWavebFieldSwapb0Mask != 0
}

// WithSwapb0 returns v with the SWAPB0 field set to value.
func (v RegisterWavebValue) WithSwapb0(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldSwapb0Mask
	}
	return v &^ RegisterWavebFieldSwapb0Mask
}

// GetSwapb1 returns the SWAPB1 field of v.
func (v RegisterWavebValue) GetSwapb1() bool {
	return v&RegisterWavebFieldSwapb1Mask != 0
}

// WithSwapb1 returns v with the SWAPB1 field set to value.
func (v RegisterWavebValue) WithSwapb1(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldSwapb1Mask
	}
	return v &^ RegisterWavebFieldSwapb1Mask
}

// GetSwapb2 returns the SWAPB2 field of v.
func (v RegisterWavebValue) GetSwapb2() bool {
	return v&RegisterWavebFieldSwapb2Mask != 0
}

// WithSwapb2 returns v with the SWAPB2 field set to value.
func (v RegisterWavebValue) WithSwapb2(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldSwapb2Mask
	}
	return v &^ RegisterWavebFieldSwapb2Mask
}

// GetSwapb3 returns the SWAPB3 field of v.
func (v RegisterWavebValue) GetSwapb3() bool {
	return v&RegisterWavebFieldSwapb3Mask != 0
}

// WithSwapb3 returns v with the SWAPB3 field set to value.
func (v RegisterWavebValue) WithSwapb3(value bool) RegisterWavebValue {
	if value {
		return v | RegisterWavebFieldSwapb3Mask
	}
	return v &^ RegisterWavebFieldSwapb3Mask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.WAVEB is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterWavebType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -96)))&0x20000 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.WAVEB is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterWavebType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -96)))&0x20000 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterWavebType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterPerbType Period Buffer
type RegisterPerbType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterPerbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterPerbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterPerbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterPerbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerbFieldDith4dithercybShift = 0
	RegisterPerbFieldDith4dithercybMask  = 0xf
)

// GetDith4dithercyb Dithering Buffer Cycle Number
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerbType) GetDith4dithercyb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerbFieldDith4dithercybMask) >> RegisterPerbFieldDith4dithercybShift)
}

// SetDith4dithercyb Dithering Buffer Cycle Number
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerbType) SetDith4dithercyb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbFieldDith4dithercybMask)|(uint32(value)<<RegisterPerbFieldDith4dithercybShift))
	r.WaitWrite()
}

const (
	RegisterPerbFieldDith5dithercybShift = 0
	RegisterPerbFieldDith5dithercybMask  = 0x1f
)

// GetDith5dithercyb Dithering Buffer Cycle Number
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerbType) GetDith5dithercyb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerbFieldDith5dithercybMask) >> RegisterPerbFieldDith5dithercybShift)
}

// SetDith5dithercyb Dithering Buffer Cycle Number
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerbType) SetDith5dithercyb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbFieldDith5dithercybMask)|(uint32(value)<<RegisterPerbFieldDith5dithercybShift))
	r.WaitWrite()
}

const (
	RegisterPerbFieldDith6dithercybShift = 0
	RegisterPerbFieldDith6dithercybMask  = 0x3f
)

// GetDith6dithercyb Dithering Buffer Cycle Number
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerbType) GetDith6dithercyb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerbFieldDith6dithercybMask) >> RegisterPerbFieldDith6dithercybShift)
}

// SetDith6dithercyb Dithering Buffer Cycle Number
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerbType) SetDith6dithercyb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbFieldDith6dithercybMask)|(uint32(value)<<RegisterPerbFieldDith6dithercybShift))
	r.WaitWrite()
}

const (
	RegisterPerbFieldDefaultperbShift = 0
	RegisterPerbFieldDefaultperbMask  = 0xffffff
)

// GetDefaultperb Period Buffer Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerbType) GetDefaultperb() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerbFieldDefaultperbMask) >> RegisterPerbFieldDefaultperbShift)
}

// SetDefaultperb Period Buffer Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerbType) SetDefaultperb(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbFieldDefaultperbMask)|(uint32(value)<<RegisterPerbFieldDefaultperbShift))
	r.WaitWrite()
}

const (
	RegisterPerbFieldDith4perbShift = 4
	RegisterPerbFieldDith4perbMask  = 0xfffff0
)

// GetDith4perb Period Buffer Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerbType) GetDith4perb() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerbFieldDith4perbMask) >> RegisterPerbFieldDith4perbShift)
}

// SetDith4perb Period Buffer Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerbType) SetDith4perb(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbFieldDith4perbMask)|(uint32(value)<<RegisterPerbFieldDith4perbShift))
	r.WaitWrite()
}

const (
	RegisterPerbFieldDith5perbShift = 5
	RegisterPerbFieldDith5perbMask  = 0xffffe0
)

// GetDith5perb Period Buffer Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerbType) GetDith5perb() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerbFieldDith5perbMask) >> RegisterPerbFieldDith5perbShift)
}

// SetDith5perb Period Buffer Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerbType) SetDith5perb(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbFieldDith5perbMask)|(uint32(value)<<RegisterPerbFieldDith5perbShift))
	r.WaitWrite()
}

const (
	RegisterPerbFieldDith6perbShift = 6
	RegisterPerbFieldDith6perbMask  = 0xffffc0
)

// GetDith6perb Period Buffer Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerbType) GetDith6perb() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerbFieldDith6perbMask) >> RegisterPerbFieldDith6perbShift)
}

// SetDith6perb Period Buffer Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerbType) SetDith6perb(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbFieldDith6perbMask)|(uint32(value)<<RegisterPerbFieldDith6perbShift))
	r.WaitWrite()
}

// RegisterPerbValue is a whole value of the PERB register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterPerbValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterPerbType) LoadValue() RegisterPerbValue {
	return RegisterPerbValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterPerbType) StoreValue(v RegisterPerbValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetDith4dithercyb returns the DITH4_DITHERCYB field of v.
func (v RegisterPerbValue) GetDith4dithercyb() uint8 {
	return uint8((v & RegisterPerbFieldDith4dithercybMask) >> RegisterPerbFieldDith4dithercybShift)
}

// WithDith4dithercyb returns v with the DITH4_DITHERCYB field set to value.
func (v RegisterPerbValue) WithDith4dithercyb(value uint8) RegisterPerbValue {
	return (v &^ RegisterPerbFieldDith4dithercybMask) | ((RegisterPerbValue(value) << RegisterPerbFieldDith4dithercybShift) & RegisterPerbFieldDith4dithercybMask)
}

// GetDith5dithercyb returns the DITH5_DITHERCYB field of v.
func (v RegisterPerbValue) GetDith5dithercyb() uint8 {
	return uint8((v & RegisterPerbFieldDith5dithercybMask) >> RegisterPerbFieldDith5dithercybShift)
}

// WithDith5dithercyb returns v with the DITH5_DITHERCYB field set to value.
func (v RegisterPerbValue) WithDith5dithercyb(value uint8) RegisterPerbValue {
	return (v &^ RegisterPerbFieldDith5dithercybMask) | ((RegisterPerbValue(value) << RegisterPerbFieldDith5dithercybShift) & RegisterPerbFieldDith5dithercybMask)
}

// GetDith6dithercyb returns the DITH6_DITHERCYB field of v.
func (v RegisterPerbValue) GetDith6dithercyb() uint8 {
	return uint8((v & RegisterPerbFieldDith6dithercybMask) >> RegisterPerbFieldDith6dithercybShift)
}

// WithDith6dithercyb returns v with the DITH6_DITHERCYB field set to value.
func (v RegisterPerbValue) WithDith6dithercyb(value uint8) RegisterPerbValue {
	return (v &^ RegisterPerbFieldDith6dithercybMask) | ((RegisterPerbValue(value) << RegisterPerbFieldDith6dithercybShift) & RegisterPerbFieldDith6dithercybMask)
}

// GetDefaultperb returns the DEFAULT_PERB field of v.
func (v RegisterPerbValue) GetDefaultperb() uint32 {
	return uint32((v & RegisterPerbFieldDefaultperbMask) >> RegisterPerbFieldDefaultperbShift)
}

// WithDefaultperb returns v with the DEFAULT_PERB field set to value.
func (v RegisterPerbValue) WithDefaultperb(value uint32) RegisterPerbValue {
	return (v &^ RegisterPerbFieldDefaultperbMask) | ((RegisterPerbValue(value) << RegisterPerbFieldDefaultperbShift) & RegisterPerbFieldDefaultperbMask)
}

// GetDith4perb returns the DITH4_PERB field of v.
func (v RegisterPerbValue) GetDith4perb() uint32 {
	return uint32((v & RegisterPerbFieldDith4perbMask) >> RegisterPerbFieldDith4perbShift)
}

// WithDith4perb returns v with the DITH4_PERB field set to value.
func (v RegisterPerbValue) WithDith4perb(value uint32) RegisterPerbValue {
	return (v &^ RegisterPerbFieldDith4perbMask) | ((RegisterPerbValue(value) << RegisterPerbFieldDith4perbShift) & RegisterPerbFieldDith4perbMask)
}

// GetDith5perb returns the DITH5_PERB field of v.
func (v RegisterPerbValue) GetDith5perb() uint32 {
	return uint32((v & RegisterPerbFieldDith5perbMask) >> RegisterPerbFieldDith5perbShift)
}

// WithDith5perb returns v with the DITH5_PERB field set to value.
func (v RegisterPerbValue) WithDith5perb(value uint32) RegisterPerbValue {
	return (v &^ RegisterPerbFieldDith5perbMask) | ((RegisterPerbValue(value) << RegisterPerbFieldDith5perbShift) & RegisterPerbFieldDith5perbMask)
}

// GetDith6perb returns the DITH6_PERB field of v.
func (v RegisterPerbValue) GetDith6perb() uint32 {
	return uint32((v & RegisterPerbFieldDith6perbMask) >> RegisterPerbFieldDith6perbShift)
}

// WithDith6perb returns v with the DITH6_PERB field set to value.
func (v RegisterPerbValue) WithDith6perb(value uint32) RegisterPerbValue {
	return (v &^ RegisterPerbFieldDith6perbMask) | ((RegisterPerbValue(value) << RegisterPerbFieldDith6perbShift) & RegisterPerbFieldDith6perbMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.PERB is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterPerbType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -100)))&0x40000 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.PERB is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterPerbType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -100)))&0x40000 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterPerbType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCcbType Compare and Capture Buffer
type RegisterCcbType uint32

func (r *RegisterCcbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcbFieldDith4dithercybShift = 0
	RegisterCcbFieldDith4dithercybMask  = 0xf
)

// GetDith4dithercyb Dithering Buffer Cycle Number
func (r *RegisterCcbType) GetDith4dithercyb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcbFieldDith4dithercybMask) >> RegisterCcbFieldDith4dithercybShift)
}

// SetDith4dithercyb Dithering Buffer Cycle Number
func (r *RegisterCcbType) SetDith4dithercyb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbFieldDith4dithercybMask)|(uint32(value)<<RegisterCcbFieldDith4dithercybShift))
}

const (
	RegisterCcbFieldDith5dithercybShift = 0
	RegisterCcbFieldDith5dithercybMask  = 0x1f
)

// GetDith5dithercyb Dithering Buffer Cycle Number
func (r *RegisterCcbType) GetDith5dithercyb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcbFieldDith5dithercybMask) >> RegisterCcbFieldDith5dithercybShift)
}

// SetDith5dithercyb Dithering Buffer Cycle Number
func (r *RegisterCcbType) SetDith5dithercyb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbFieldDith5dithercybMask)|(uint32(value)<<RegisterCcbFieldDith5dithercybShift))
}

const (
	RegisterCcbFieldDith6dithercybShift = 0
	RegisterCcbFieldDith6dithercybMask  = 0x3f
)

// GetDith6dithercyb Dithering Buffer Cycle Number
func (r *RegisterCcbType) GetDith6dithercyb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcbFieldDith6dithercybMask) >> RegisterCcbFieldDith6dithercybShift)
}

// SetDith6dithercyb Dithering Buffer Cycle Number
func (r *RegisterCcbType) SetDith6dithercyb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbFieldDith6dithercybMask)|(uint32(value)<<RegisterCcbFieldDith6dithercybShift))
}

const (
	RegisterCcbFieldDefaultccbShift = 0
	RegisterCcbFieldDefaultccbMask  = 0xffffff
)

// GetDefaultccb Channel Compare/Capture Buffer Value
func (r *RegisterCcbType) GetDefaultccb() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcbFieldDefaultccbMask) >> RegisterCcbFieldDefaultccbShift)
}

// SetDefaultccb Channel Compare/Capture Buffer Value
func (r *RegisterCcbType) SetDefaultccb(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbFieldDefaultccbMask)|(uint32(value)<<RegisterCcbFieldDefaultccbShift))
}

const (
	RegisterCcbFieldDith4ccbShift = 4
	RegisterCcbFieldDith4ccbMask  = 0xfffff0
)

// GetDith4ccb Channel Compare/Capture Buffer Value
func (r *RegisterCcbType) GetDith4ccb() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcbFieldDith4ccbMask) >> RegisterCcbFieldDith4ccbShift)
}

// SetDith4ccb Channel Compare/Capture Buffer Value
func (r *RegisterCcbType) SetDith4ccb(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbFieldDith4ccbMask)|(uint32(value)<<RegisterCcbFieldDith4ccbShift))
}

const (
	RegisterCcbFieldDith5ccbShift = 5
	RegisterCcbFieldDith5ccbMask  = 0xffffe0
)

// GetDith5ccb Channel Compare/Capture Buffer Value
func (r *RegisterCcbType) GetDith5ccb() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcbFieldDith5ccbMask) >> RegisterCcbFieldDith5ccbShift)
}

// SetDith5ccb Channel Compare/Capture Buffer Value
func (r *RegisterCcbType) SetDith5ccb(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbFieldDith5ccbMask)|(uint32(value)<<RegisterCcbFieldDith5ccbShift))
}

const (
	RegisterCcbFieldDith6ccbShift = 6
	RegisterCcbFieldDith6ccbMask  = 0xffffc0
)

// GetDith6ccb Channel Compare/Capture Buffer Value
func (r *RegisterCcbType) GetDith6ccb() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcbFieldDith6ccbMask) >> RegisterCcbFieldDith6ccbShift)
}

// SetDith6ccb Channel Compare/Capture Buffer Value
func (r *RegisterCcbType) SetDith6ccb(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbFieldDith6ccbMask)|(uint32(value)<<RegisterCcbFieldDith6ccbShift))
}
