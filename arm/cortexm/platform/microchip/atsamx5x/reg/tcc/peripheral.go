//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package tcc

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Tcc0 = (*_tcc)(unsafe.Pointer(uintptr(0x41016000)))
	Tcc1 = (*_tcc)(unsafe.Pointer(uintptr(0x41018000)))
	Tcc2 = (*_tcc)(unsafe.Pointer(uintptr(0x42000c00)))
	Tcc3 = (*_tcc)(unsafe.Pointer(uintptr(0x42001000)))
	Tcc4 = (*_tcc)(unsafe.Pointer(uintptr(0x43001000)))

	Instances = [5]*_tcc{
		Tcc0,
		Tcc1,
		Tcc2,
		Tcc3,
		Tcc4,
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
	Cc       [6]RegisterCcType
	_        [8]byte
	Pattbuf  RegisterPattbufType
	_        [6]byte
	Perbuf   RegisterPerbufType
	Ccbuf    [6]RegisterCcbufType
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80ff62)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80ff62)&^mask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80ff62)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80ff60)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80ff60)&^RegisterCtrlaFieldEnableMask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80ff02)|(uint32(value)<<RegisterCtrlaFieldResolutionShift))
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80f862)|(uint32(value)<<RegisterCtrlaFieldPrescalerShift))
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80f762)|RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80f762)&^RegisterCtrlaFieldRunstdbyMask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80cf62)|(uint32(value)<<RegisterCtrlaFieldPrescsyncShift))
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80bf62)|RegisterCtrlaFieldAlockMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f80bf62)&^RegisterCtrlaFieldAlockMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldMsyncShift = 15
	RegisterCtrlaFieldMsyncMask  = 0x8000
)

// GetMsync Master Synchronization (only for TCC Slave Instance)
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetMsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldMsyncMask) != 0
}

// SetMsync Master Synchronization (only for TCC Slave Instance)
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetMsync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f807f62)|RegisterCtrlaFieldMsyncMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f807f62)&^RegisterCtrlaFieldMsyncMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldDmaosShift = 23
	RegisterCtrlaFieldDmaosMask  = 0x800000
)

// GetDmaos DMA One-shot Trigger Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetDmaos() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldDmaosMask) != 0
}

// SetDmaos DMA One-shot Trigger Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetDmaos(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f00ff62)|RegisterCtrlaFieldDmaosMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f00ff62)&^RegisterCtrlaFieldDmaosMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e80ff62)|RegisterCtrlaFieldCpten0Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e80ff62)&^RegisterCtrlaFieldCpten0Mask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d80ff62)|RegisterCtrlaFieldCpten1Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d80ff62)&^RegisterCtrlaFieldCpten1Mask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b80ff62)|RegisterCtrlaFieldCpten2Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b80ff62)&^RegisterCtrlaFieldCpten2Mask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3780ff62)|RegisterCtrlaFieldCpten3Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3780ff62)&^RegisterCtrlaFieldCpten3Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldCpten4Shift = 28
	RegisterCtrlaFieldCpten4Mask  = 0x10000000
)

// GetCpten4 Capture Channel 4 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCpten4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCpten4Mask) != 0
}

// SetCpten4 Capture Channel 4 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCpten4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2f80ff62)|RegisterCtrlaFieldCpten4Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2f80ff62)&^RegisterCtrlaFieldCpten4Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldCpten5Shift = 29
	RegisterCtrlaFieldCpten5Mask  = 0x20000000
)

// GetCpten5 Capture Channel 5 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCpten5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCpten5Mask) != 0
}

// SetCpten5 Capture Channel 5 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCpten5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f80ff62)|RegisterCtrlaFieldCpten5Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f80ff62)&^RegisterCtrlaFieldCpten5Mask)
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

// GetMsync returns the MSYNC field of v.
func (v RegisterCtrlaValue) GetMsync() bool {
	return v&RegisterCtrlaFieldMsyncMask != 0
}

// WithMsync returns v with the MSYNC field set to value.
func (v RegisterCtrlaValue) WithMsync(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldMsyncMask
	}
	return v &^ RegisterCtrlaFieldMsyncMask
}

// GetDmaos returns the DMAOS field of v.
func (v RegisterCtrlaValue) GetDmaos() bool {
	return v&RegisterCtrlaFieldDmaosMask != 0
}

// WithDmaos returns v with the DMAOS field set to value.
func (v RegisterCtrlaValue) WithDmaos(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldDmaosMask
	}
	return v &^ RegisterCtrlaFieldDmaosMask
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

// GetCpten4 returns the CPTEN4 field of v.
func (v RegisterCtrlaValue) GetCpten4() bool {
	return v&RegisterCtrlaFieldCpten4Mask != 0
}

// WithCpten4 returns v with the CPTEN4 field set to value.
func (v RegisterCtrlaValue) WithCpten4(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCpten4Mask
	}
	return v &^ RegisterCtrlaFieldCpten4Mask
}

// GetCpten5 returns the CPTEN5 field of v.
func (v RegisterCtrlaValue) GetCpten5() bool {
	return v&RegisterCtrlaFieldCpten5Mask != 0
}

// WithCpten5 returns v with the CPTEN5 field set to value.
func (v RegisterCtrlaValue) WithCpten5(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCpten5Mask
	}
	return v &^ RegisterCtrlaFieldCpten5Mask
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

	// RegisterCtrlbclrFieldCmdEnumUpdate Force update or double buffered registers
	RegisterCtrlbclrFieldCmdEnumUpdate RegisterCtrlbclrFieldCmdEnumType = 0x3

	// RegisterCtrlbclrFieldCmdEnumReadsync Force COUNT read synchronization
	RegisterCtrlbclrFieldCmdEnumReadsync RegisterCtrlbclrFieldCmdEnumType = 0x4

	// RegisterCtrlbclrFieldCmdEnumDmaos One-shot DMA trigger
	RegisterCtrlbclrFieldCmdEnumDmaos RegisterCtrlbclrFieldCmdEnumType = 0x5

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

	// RegisterCtrlbsetFieldCmdEnumUpdate Force update or double buffered registers
	RegisterCtrlbsetFieldCmdEnumUpdate RegisterCtrlbsetFieldCmdEnumType = 0x3

	// RegisterCtrlbsetFieldCmdEnumReadsync Force COUNT read synchronization
	RegisterCtrlbsetFieldCmdEnumReadsync RegisterCtrlbsetFieldCmdEnumType = 0x4

	// RegisterCtrlbsetFieldCmdEnumDmaos One-shot DMA trigger
	RegisterCtrlbsetFieldCmdEnumDmaos RegisterCtrlbsetFieldCmdEnumType = 0x5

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

// GetPer Period Busy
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
	RegisterSyncbusyFieldCc4Shift = 12
	RegisterSyncbusyFieldCc4Mask  = 0x1000
)

// GetCc4 Compare Channel 4 Busy
func (r *RegisterSyncbusyType) GetCc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc4Mask) != 0
}

const (
	RegisterSyncbusyFieldCc5Shift = 13
	RegisterSyncbusyFieldCc5Mask  = 0x2000
)

// GetCc5 Compare Channel 5 Busy
func (r *RegisterSyncbusyType) GetCc5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc5Mask) != 0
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
	// RegisterFctrlaFieldBlankEnumStart Blanking applied from start of the ramp
	RegisterFctrlaFieldBlankEnumStart RegisterFctrlaFieldBlankEnumType = 0x0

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

	// RegisterFctrlaFieldCaptureEnumCaptmark Capture with ramp index as MSB value
	RegisterFctrlaFieldCaptureEnumCaptmark RegisterFctrlaFieldCaptureEnumType = 0x7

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
	RegisterFctrlaFieldBlankprescShift = 15
	RegisterFctrlaFieldBlankprescMask  = 0x8000
)

// GetBlankpresc Fault A Blanking Prescaler
func (r *RegisterFctrlaType) GetBlankpresc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFctrlaFieldBlankprescMask) != 0
}

// SetBlankpresc Fault A Blanking Prescaler
func (r *RegisterFctrlaType) SetBlankpresc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFctrlaFieldBlankprescMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFctrlaFieldBlankprescMask)
	}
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
	// RegisterFctrlbFieldBlankEnumStart Blanking applied from start of the ramp
	RegisterFctrlbFieldBlankEnumStart RegisterFctrlbFieldBlankEnumType = 0x0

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

	// RegisterFctrlbFieldCaptureEnumCaptmark Capture with ramp index as MSB value
	RegisterFctrlbFieldCaptureEnumCaptmark RegisterFctrlbFieldCaptureEnumType = 0x7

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
	RegisterFctrlbFieldBlankprescShift = 15
	RegisterFctrlbFieldBlankprescMask  = 0x8000
)

// GetBlankpresc Fault B Blanking Prescaler
func (r *RegisterFctrlbType) GetBlankpresc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFctrlbFieldBlankprescMask) != 0
}

// SetBlankpresc Fault B Blanking Prescaler
func (r *RegisterFctrlbType) SetBlankpresc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFctrlbFieldBlankprescMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFctrlbFieldBlankprescMask)
	}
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

	// RegisterEvctrlFieldEvact0EnumStamp Stamp capture
	RegisterEvctrlFieldEvact0EnumStamp RegisterEvctrlFieldEvact0EnumType = 0x6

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
	RegisterEvctrlFieldMcei4Shift = 20
	RegisterEvctrlFieldMcei4Mask  = 0x100000
)

// GetMcei4 Match or Capture Channel 4 Event Input Enable
func (r *RegisterEvctrlType) GetMcei4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMcei4Mask) != 0
}

// SetMcei4 Match or Capture Channel 4 Event Input Enable
func (r *RegisterEvctrlType) SetMcei4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMcei4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMcei4Mask)
	}
}

const (
	RegisterEvctrlFieldMcei5Shift = 21
	RegisterEvctrlFieldMcei5Mask  = 0x200000
)

// GetMcei5 Match or Capture Channel 5 Event Input Enable
func (r *RegisterEvctrlType) GetMcei5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMcei5Mask) != 0
}

// SetMcei5 Match or Capture Channel 5 Event Input Enable
func (r *RegisterEvctrlType) SetMcei5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMcei5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMcei5Mask)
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

const (
	RegisterEvctrlFieldMceo4Shift = 28
	RegisterEvctrlFieldMceo4Mask  = 0x10000000
)

// GetMceo4 Match or Capture Channel 4 Event Output Enable
func (r *RegisterEvctrlType) GetMceo4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMceo4Mask) != 0
}

// SetMceo4 Match or Capture Channel 4 Event Output Enable
func (r *RegisterEvctrlType) SetMceo4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMceo4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMceo4Mask)
	}
}

const (
	RegisterEvctrlFieldMceo5Shift = 29
	RegisterEvctrlFieldMceo5Mask  = 0x20000000
)

// GetMceo5 Match or Capture Channel 5 Event Output Enable
func (r *RegisterEvctrlType) GetMceo5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldMceo5Mask) != 0
}

// SetMceo5 Match or Capture Channel 5 Event Output Enable
func (r *RegisterEvctrlType) SetMceo5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldMceo5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldMceo5Mask)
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
	RegisterIntenclrFieldUfsShift = 10
	RegisterIntenclrFieldUfsMask  = 0x400
)

// GetUfs Non-Recoverable Update Fault Interrupt Enable
func (r *RegisterIntenclrType) GetUfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldUfsMask) != 0
}

// ClearUfs Non-Recoverable Update Fault Interrupt Enable
//
// ClearUfs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearUfs() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldUfsMask)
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

const (
	RegisterIntenclrFieldMc4Shift = 20
	RegisterIntenclrFieldMc4Mask  = 0x100000
)

// GetMc4 Match or Capture Channel 4 Interrupt Enable
func (r *RegisterIntenclrType) GetMc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldMc4Mask) != 0
}

// ClearMc4 Match or Capture Channel 4 Interrupt Enable
//
// ClearMc4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldMc4Mask)
}

const (
	RegisterIntenclrFieldMc5Shift = 21
	RegisterIntenclrFieldMc5Mask  = 0x200000
)

// GetMc5 Match or Capture Channel 5 Interrupt Enable
func (r *RegisterIntenclrType) GetMc5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldMc5Mask) != 0
}

// ClearMc5 Match or Capture Channel 5 Interrupt Enable
//
// ClearMc5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc5() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldMc5Mask)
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
	RegisterIntensetFieldUfsShift = 10
	RegisterIntensetFieldUfsMask  = 0x400
)

// GetUfs Non-Recoverable Update Fault Interrupt Enable
func (r *RegisterIntensetType) GetUfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldUfsMask) != 0
}

// SetUfs Non-Recoverable Update Fault Interrupt Enable
//
// SetUfs sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetUfs() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldUfsMask)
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

const (
	RegisterIntensetFieldMc4Shift = 20
	RegisterIntensetFieldMc4Mask  = 0x100000
)

// GetMc4 Match or Capture Channel 4 Interrupt Enable
func (r *RegisterIntensetType) GetMc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldMc4Mask) != 0
}

// SetMc4 Match or Capture Channel 4 Interrupt Enable
//
// SetMc4 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldMc4Mask)
}

const (
	RegisterIntensetFieldMc5Shift = 21
	RegisterIntensetFieldMc5Mask  = 0x200000
)

// GetMc5 Match or Capture Channel 5 Interrupt Enable
func (r *RegisterIntensetType) GetMc5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldMc5Mask) != 0
}

// SetMc5 Match or Capture Channel 5 Interrupt Enable
//
// SetMc5 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc5() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldMc5Mask)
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
	RegisterIntflagFieldUfsShift = 10
	RegisterIntflagFieldUfsMask  = 0x400
)

// GetUfs Non-Recoverable Update Fault
func (r *RegisterIntflagType) GetUfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldUfsMask) != 0
}

// ClearUfs Non-Recoverable Update Fault
//
// ClearUfs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearUfs() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldUfsMask)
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

const (
	RegisterIntflagFieldMc4Shift = 20
	RegisterIntflagFieldMc4Mask  = 0x100000
)

// GetMc4 Match or Capture 4
func (r *RegisterIntflagType) GetMc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldMc4Mask) != 0
}

// ClearMc4 Match or Capture 4
//
// ClearMc4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldMc4Mask)
}

const (
	RegisterIntflagFieldMc5Shift = 21
	RegisterIntflagFieldMc5Mask  = 0x200000
)

// GetMc5 Match or Capture 5
func (r *RegisterIntflagType) GetMc5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldMc5Mask) != 0
}

// ClearMc5 Match or Capture 5
//
// ClearMc5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc5() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldMc5Mask)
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
	RegisterStatusFieldUfsShift = 2
	RegisterStatusFieldUfsMask  = 0x4
)

// GetUfs Non-recoverable Update Fault State
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetUfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldUfsMask) != 0
}

// ClearUfs Non-recoverable Update Fault State
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearUfs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearUfs() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldUfsMask)
	r.WaitWrite()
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
	RegisterStatusFieldPattbufvShift = 5
	RegisterStatusFieldPattbufvMask  = 0x20
)

// GetPattbufv Pattern Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetPattbufv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldPattbufvMask) != 0
}

// ClearPattbufv Pattern Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearPattbufv clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearPattbufv() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldPattbufvMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldPerbufvShift = 7
	RegisterStatusFieldPerbufvMask  = 0x80
)

// GetPerbufv Period Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetPerbufv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldPerbufvMask) != 0
}

// ClearPerbufv Period Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearPerbufv clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearPerbufv() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldPerbufvMask)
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
	RegisterStatusFieldCcbufv0Shift = 16
	RegisterStatusFieldCcbufv0Mask  = 0x10000
)

// GetCcbufv0 Compare Channel 0 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbufv0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbufv0Mask) != 0
}

// ClearCcbufv0 Compare Channel 0 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbufv0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv0() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbufv0Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbufv1Shift = 17
	RegisterStatusFieldCcbufv1Mask  = 0x20000
)

// GetCcbufv1 Compare Channel 1 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbufv1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbufv1Mask) != 0
}

// ClearCcbufv1 Compare Channel 1 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbufv1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv1() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbufv1Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbufv2Shift = 18
	RegisterStatusFieldCcbufv2Mask  = 0x40000
)

// GetCcbufv2 Compare Channel 2 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbufv2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbufv2Mask) != 0
}

// ClearCcbufv2 Compare Channel 2 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbufv2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv2() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbufv2Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbufv3Shift = 19
	RegisterStatusFieldCcbufv3Mask  = 0x80000
)

// GetCcbufv3 Compare Channel 3 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbufv3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbufv3Mask) != 0
}

// ClearCcbufv3 Compare Channel 3 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbufv3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv3() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbufv3Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbufv4Shift = 20
	RegisterStatusFieldCcbufv4Mask  = 0x100000
)

// GetCcbufv4 Compare Channel 4 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbufv4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbufv4Mask) != 0
}

// ClearCcbufv4 Compare Channel 4 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbufv4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv4() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbufv4Mask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldCcbufv5Shift = 21
	RegisterStatusFieldCcbufv5Mask  = 0x200000
)

// GetCcbufv5 Compare Channel 5 Buffer Valid
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCcbufv5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCcbufv5Mask) != 0
}

// ClearCcbufv5 Compare Channel 5 Buffer Valid
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearCcbufv5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv5() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldCcbufv5Mask)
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

const (
	RegisterStatusFieldCmp4Shift = 28
	RegisterStatusFieldCmp4Mask  = 0x10000000
)

// GetCmp4 Compare Channel 4 Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCmp4Mask) != 0
}

const (
	RegisterStatusFieldCmp5Shift = 29
	RegisterStatusFieldCmp5Mask  = 0x20000000
)

// GetCmp5 Compare Channel 5 Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetCmp5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCmp5Mask) != 0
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

// GetUfs returns the UFS field of v.
func (v RegisterStatusValue) GetUfs() bool {
	return v&RegisterStatusFieldUfsMask != 0
}

// WithUfs returns v with the UFS field set to value.
func (v RegisterStatusValue) WithUfs(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldUfsMask
	}
	return v &^ RegisterStatusFieldUfsMask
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

// GetPattbufv returns the PATTBUFV field of v.
func (v RegisterStatusValue) GetPattbufv() bool {
	return v&RegisterStatusFieldPattbufvMask != 0
}

// WithPattbufv returns v with the PATTBUFV field set to value.
func (v RegisterStatusValue) WithPattbufv(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldPattbufvMask
	}
	return v &^ RegisterStatusFieldPattbufvMask
}

// GetPerbufv returns the PERBUFV field of v.
func (v RegisterStatusValue) GetPerbufv() bool {
	return v&RegisterStatusFieldPerbufvMask != 0
}

// WithPerbufv returns v with the PERBUFV field set to value.
func (v RegisterStatusValue) WithPerbufv(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldPerbufvMask
	}
	return v &^ RegisterStatusFieldPerbufvMask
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

// GetCcbufv2 returns the CCBUFV2 field of v.
func (v RegisterStatusValue) GetCcbufv2() bool {
	return v&RegisterStatusFieldCcbufv2Mask != 0
}

// WithCcbufv2 returns v with the CCBUFV2 field set to value.
func (v RegisterStatusValue) WithCcbufv2(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbufv2Mask
	}
	return v &^ RegisterStatusFieldCcbufv2Mask
}

// GetCcbufv3 returns the CCBUFV3 field of v.
func (v RegisterStatusValue) GetCcbufv3() bool {
	return v&RegisterStatusFieldCcbufv3Mask != 0
}

// WithCcbufv3 returns v with the CCBUFV3 field set to value.
func (v RegisterStatusValue) WithCcbufv3(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbufv3Mask
	}
	return v &^ RegisterStatusFieldCcbufv3Mask
}

// GetCcbufv4 returns the CCBUFV4 field of v.
func (v RegisterStatusValue) GetCcbufv4() bool {
	return v&RegisterStatusFieldCcbufv4Mask != 0
}

// WithCcbufv4 returns v with the CCBUFV4 field set to value.
func (v RegisterStatusValue) WithCcbufv4(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbufv4Mask
	}
	return v &^ RegisterStatusFieldCcbufv4Mask
}

// GetCcbufv5 returns the CCBUFV5 field of v.
func (v RegisterStatusValue) GetCcbufv5() bool {
	return v&RegisterStatusFieldCcbufv5Mask != 0
}

// WithCcbufv5 returns v with the CCBUFV5 field set to value.
func (v RegisterStatusValue) WithCcbufv5(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldCcbufv5Mask
	}
	return v &^ RegisterStatusFieldCcbufv5Mask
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

// GetCmp4 returns the CMP4 field of v.
func (v RegisterStatusValue) GetCmp4() bool {
	return v&RegisterStatusFieldCmp4Mask != 0
}

// GetCmp5 returns the CMP5 field of v.
func (v RegisterStatusValue) GetCmp5() bool {
	return v&RegisterStatusFieldCmp5Mask != 0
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

	// RegisterWaveFieldRampEnumRamp2c Critical RAMP2 operation
	RegisterWaveFieldRampEnumRamp2c RegisterWaveFieldRampEnumType = 0x3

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
	RegisterWaveFieldPol4Shift = 20
	RegisterWaveFieldPol4Mask  = 0x100000
)

// GetPol4 Channel 4 Polarity
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetPol4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldPol4Mask) != 0
}

// SetPol4 Channel 4 Polarity
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetPol4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldPol4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldPol4Mask)
	}
	r.WaitWrite()
}

const (
	RegisterWaveFieldPol5Shift = 21
	RegisterWaveFieldPol5Mask  = 0x200000
)

// GetPol5 Channel 5 Polarity
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWaveType) GetPol5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaveFieldPol5Mask) != 0
}

// SetPol5 Channel 5 Polarity
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWaveType) SetPol5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaveFieldPol5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaveFieldPol5Mask)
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

// GetPol4 returns the POL4 field of v.
func (v RegisterWaveValue) GetPol4() bool {
	return v&RegisterWaveFieldPol4Mask != 0
}

// WithPol4 returns v with the POL4 field set to value.
func (v RegisterWaveValue) WithPol4(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldPol4Mask
	}
	return v &^ RegisterWaveFieldPol4Mask
}

// GetPol5 returns the POL5 field of v.
func (v RegisterWaveValue) GetPol5() bool {
	return v&RegisterWaveFieldPol5Mask != 0
}

// WithPol5 returns v with the POL5 field set to value.
func (v RegisterWaveValue) WithPol5(value bool) RegisterWaveValue {
	if value {
		return v | RegisterWaveFieldPol5Mask
	}
	return v &^ RegisterWaveFieldPol5Mask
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
	RegisterPerFieldDith4ditherShift = 0
	RegisterPerFieldDith4ditherMask  = 0xf
)

// GetDith4dither Dithering Cycle Number
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDith4dither() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDith4ditherMask) >> RegisterPerFieldDith4ditherShift)
}

// SetDith4dither Dithering Cycle Number
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDith4dither(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDith4ditherMask)|(uint32(value)<<RegisterPerFieldDith4ditherShift))
	r.WaitWrite()
}

const (
	RegisterPerFieldDith5ditherShift = 0
	RegisterPerFieldDith5ditherMask  = 0x1f
)

// GetDith5dither Dithering Cycle Number
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDith5dither() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDith5ditherMask) >> RegisterPerFieldDith5ditherShift)
}

// SetDith5dither Dithering Cycle Number
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDith5dither(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDith5ditherMask)|(uint32(value)<<RegisterPerFieldDith5ditherShift))
	r.WaitWrite()
}

const (
	RegisterPerFieldDith6ditherShift = 0
	RegisterPerFieldDith6ditherMask  = 0x3f
)

// GetDith6dither Dithering Cycle Number
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetDith6dither() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerFieldDith6ditherMask) >> RegisterPerFieldDith6ditherShift)
}

// SetDith6dither Dithering Cycle Number
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetDith6dither(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerFieldDith6ditherMask)|(uint32(value)<<RegisterPerFieldDith6ditherShift))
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

// GetDith4dither returns the DITH4_DITHER field of v.
func (v RegisterPerValue) GetDith4dither() uint8 {
	return uint8((v & RegisterPerFieldDith4ditherMask) >> RegisterPerFieldDith4ditherShift)
}

// WithDith4dither returns v with the DITH4_DITHER field set to value.
func (v RegisterPerValue) WithDith4dither(value uint8) RegisterPerValue {
	return (v &^ RegisterPerFieldDith4ditherMask) | ((RegisterPerValue(value) << RegisterPerFieldDith4ditherShift) & RegisterPerFieldDith4ditherMask)
}

// GetDith5dither returns the DITH5_DITHER field of v.
func (v RegisterPerValue) GetDith5dither() uint8 {
	return uint8((v & RegisterPerFieldDith5ditherMask) >> RegisterPerFieldDith5ditherShift)
}

// WithDith5dither returns v with the DITH5_DITHER field set to value.
func (v RegisterPerValue) WithDith5dither(value uint8) RegisterPerValue {
	return (v &^ RegisterPerFieldDith5ditherMask) | ((RegisterPerValue(value) << RegisterPerFieldDith5ditherShift) & RegisterPerFieldDith5ditherMask)
}

// GetDith6dither returns the DITH6_DITHER field of v.
func (v RegisterPerValue) GetDith6dither() uint8 {
	return uint8((v & RegisterPerFieldDith6ditherMask) >> RegisterPerFieldDith6ditherShift)
}

// WithDith6dither returns v with the DITH6_DITHER field set to value.
func (v RegisterPerValue) WithDith6dither(value uint8) RegisterPerValue {
	return (v &^ RegisterPerFieldDith6ditherMask) | ((RegisterPerValue(value) << RegisterPerFieldDith6ditherShift) & RegisterPerFieldDith6ditherMask)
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
	RegisterCcFieldDith4ditherShift = 0
	RegisterCcFieldDith4ditherMask  = 0xf
)

// GetDith4dither Dithering Cycle Number
func (r *RegisterCcType) GetDith4dither() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDith4ditherMask) >> RegisterCcFieldDith4ditherShift)
}

// SetDith4dither Dithering Cycle Number
func (r *RegisterCcType) SetDith4dither(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDith4ditherMask)|(uint32(value)<<RegisterCcFieldDith4ditherShift))
}

const (
	RegisterCcFieldDith5ditherShift = 0
	RegisterCcFieldDith5ditherMask  = 0x1f
)

// GetDith5dither Dithering Cycle Number
func (r *RegisterCcType) GetDith5dither() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDith5ditherMask) >> RegisterCcFieldDith5ditherShift)
}

// SetDith5dither Dithering Cycle Number
func (r *RegisterCcType) SetDith5dither(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDith5ditherMask)|(uint32(value)<<RegisterCcFieldDith5ditherShift))
}

const (
	RegisterCcFieldDith6ditherShift = 0
	RegisterCcFieldDith6ditherMask  = 0x3f
)

// GetDith6dither Dithering Cycle Number
func (r *RegisterCcType) GetDith6dither() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldDith6ditherMask) >> RegisterCcFieldDith6ditherShift)
}

// SetDith6dither Dithering Cycle Number
func (r *RegisterCcType) SetDith6dither(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldDith6ditherMask)|(uint32(value)<<RegisterCcFieldDith6ditherShift))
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

// RegisterPattbufType Pattern Buffer
type RegisterPattbufType uint16

func (r *RegisterPattbufType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterPattbufType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterPattbufType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterPattbufType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterPattbufType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterPattbufFieldPgeb0Shift = 0
	RegisterPattbufFieldPgeb0Mask  = 0x1
)

// GetPgeb0 Pattern Generator 0 Output Enable Buffer
func (r *RegisterPattbufType) GetPgeb0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgeb0Mask) != 0
}

// SetPgeb0 Pattern Generator 0 Output Enable Buffer
func (r *RegisterPattbufType) SetPgeb0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgeb0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgeb0Mask)
	}
}

const (
	RegisterPattbufFieldPgeb1Shift = 1
	RegisterPattbufFieldPgeb1Mask  = 0x2
)

// GetPgeb1 Pattern Generator 1 Output Enable Buffer
func (r *RegisterPattbufType) GetPgeb1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgeb1Mask) != 0
}

// SetPgeb1 Pattern Generator 1 Output Enable Buffer
func (r *RegisterPattbufType) SetPgeb1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgeb1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgeb1Mask)
	}
}

const (
	RegisterPattbufFieldPgeb2Shift = 2
	RegisterPattbufFieldPgeb2Mask  = 0x4
)

// GetPgeb2 Pattern Generator 2 Output Enable Buffer
func (r *RegisterPattbufType) GetPgeb2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgeb2Mask) != 0
}

// SetPgeb2 Pattern Generator 2 Output Enable Buffer
func (r *RegisterPattbufType) SetPgeb2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgeb2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgeb2Mask)
	}
}

const (
	RegisterPattbufFieldPgeb3Shift = 3
	RegisterPattbufFieldPgeb3Mask  = 0x8
)

// GetPgeb3 Pattern Generator 3 Output Enable Buffer
func (r *RegisterPattbufType) GetPgeb3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgeb3Mask) != 0
}

// SetPgeb3 Pattern Generator 3 Output Enable Buffer
func (r *RegisterPattbufType) SetPgeb3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgeb3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgeb3Mask)
	}
}

const (
	RegisterPattbufFieldPgeb4Shift = 4
	RegisterPattbufFieldPgeb4Mask  = 0x10
)

// GetPgeb4 Pattern Generator 4 Output Enable Buffer
func (r *RegisterPattbufType) GetPgeb4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgeb4Mask) != 0
}

// SetPgeb4 Pattern Generator 4 Output Enable Buffer
func (r *RegisterPattbufType) SetPgeb4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgeb4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgeb4Mask)
	}
}

const (
	RegisterPattbufFieldPgeb5Shift = 5
	RegisterPattbufFieldPgeb5Mask  = 0x20
)

// GetPgeb5 Pattern Generator 5 Output Enable Buffer
func (r *RegisterPattbufType) GetPgeb5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgeb5Mask) != 0
}

// SetPgeb5 Pattern Generator 5 Output Enable Buffer
func (r *RegisterPattbufType) SetPgeb5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgeb5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgeb5Mask)
	}
}

const (
	RegisterPattbufFieldPgeb6Shift = 6
	RegisterPattbufFieldPgeb6Mask  = 0x40
)

// GetPgeb6 Pattern Generator 6 Output Enable Buffer
func (r *RegisterPattbufType) GetPgeb6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgeb6Mask) != 0
}

// SetPgeb6 Pattern Generator 6 Output Enable Buffer
func (r *RegisterPattbufType) SetPgeb6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgeb6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgeb6Mask)
	}
}

const (
	RegisterPattbufFieldPgeb7Shift = 7
	RegisterPattbufFieldPgeb7Mask  = 0x80
)

// GetPgeb7 Pattern Generator 7 Output Enable Buffer
func (r *RegisterPattbufType) GetPgeb7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgeb7Mask) != 0
}

// SetPgeb7 Pattern Generator 7 Output Enable Buffer
func (r *RegisterPattbufType) SetPgeb7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgeb7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgeb7Mask)
	}
}

const (
	RegisterPattbufFieldPgvb0Shift = 8
	RegisterPattbufFieldPgvb0Mask  = 0x100
)

// GetPgvb0 Pattern Generator 0 Output Enable
func (r *RegisterPattbufType) GetPgvb0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgvb0Mask) != 0
}

// SetPgvb0 Pattern Generator 0 Output Enable
func (r *RegisterPattbufType) SetPgvb0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgvb0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgvb0Mask)
	}
}

const (
	RegisterPattbufFieldPgvb1Shift = 9
	RegisterPattbufFieldPgvb1Mask  = 0x200
)

// GetPgvb1 Pattern Generator 1 Output Enable
func (r *RegisterPattbufType) GetPgvb1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgvb1Mask) != 0
}

// SetPgvb1 Pattern Generator 1 Output Enable
func (r *RegisterPattbufType) SetPgvb1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgvb1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgvb1Mask)
	}
}

const (
	RegisterPattbufFieldPgvb2Shift = 10
	RegisterPattbufFieldPgvb2Mask  = 0x400
)

// GetPgvb2 Pattern Generator 2 Output Enable
func (r *RegisterPattbufType) GetPgvb2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgvb2Mask) != 0
}

// SetPgvb2 Pattern Generator 2 Output Enable
func (r *RegisterPattbufType) SetPgvb2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgvb2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgvb2Mask)
	}
}

const (
	RegisterPattbufFieldPgvb3Shift = 11
	RegisterPattbufFieldPgvb3Mask  = 0x800
)

// GetPgvb3 Pattern Generator 3 Output Enable
func (r *RegisterPattbufType) GetPgvb3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgvb3Mask) != 0
}

// SetPgvb3 Pattern Generator 3 Output Enable
func (r *RegisterPattbufType) SetPgvb3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgvb3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgvb3Mask)
	}
}

const (
	RegisterPattbufFieldPgvb4Shift = 12
	RegisterPattbufFieldPgvb4Mask  = 0x1000
)

// GetPgvb4 Pattern Generator 4 Output Enable
func (r *RegisterPattbufType) GetPgvb4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgvb4Mask) != 0
}

// SetPgvb4 Pattern Generator 4 Output Enable
func (r *RegisterPattbufType) SetPgvb4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgvb4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgvb4Mask)
	}
}

const (
	RegisterPattbufFieldPgvb5Shift = 13
	RegisterPattbufFieldPgvb5Mask  = 0x2000
)

// GetPgvb5 Pattern Generator 5 Output Enable
func (r *RegisterPattbufType) GetPgvb5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgvb5Mask) != 0
}

// SetPgvb5 Pattern Generator 5 Output Enable
func (r *RegisterPattbufType) SetPgvb5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgvb5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgvb5Mask)
	}
}

const (
	RegisterPattbufFieldPgvb6Shift = 14
	RegisterPattbufFieldPgvb6Mask  = 0x4000
)

// GetPgvb6 Pattern Generator 6 Output Enable
func (r *RegisterPattbufType) GetPgvb6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgvb6Mask) != 0
}

// SetPgvb6 Pattern Generator 6 Output Enable
func (r *RegisterPattbufType) SetPgvb6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgvb6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgvb6Mask)
	}
}

const (
	RegisterPattbufFieldPgvb7Shift = 15
	RegisterPattbufFieldPgvb7Mask  = 0x8000
)

// GetPgvb7 Pattern Generator 7 Output Enable
func (r *RegisterPattbufType) GetPgvb7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPattbufFieldPgvb7Mask) != 0
}

// SetPgvb7 Pattern Generator 7 Output Enable
func (r *RegisterPattbufType) SetPgvb7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPattbufFieldPgvb7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPattbufFieldPgvb7Mask)
	}
}

// RegisterPerbufType Period Buffer
type RegisterPerbufType uint32

func (r *RegisterPerbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPerbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPerbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPerbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerbufFieldDith4ditherbufShift = 0
	RegisterPerbufFieldDith4ditherbufMask  = 0xf
)

// GetDith4ditherbuf Dithering Buffer Cycle Number
func (r *RegisterPerbufType) GetDith4ditherbuf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerbufFieldDith4ditherbufMask) >> RegisterPerbufFieldDith4ditherbufShift)
}

// SetDith4ditherbuf Dithering Buffer Cycle Number
func (r *RegisterPerbufType) SetDith4ditherbuf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbufFieldDith4ditherbufMask)|(uint32(value)<<RegisterPerbufFieldDith4ditherbufShift))
}

const (
	RegisterPerbufFieldDith5ditherbufShift = 0
	RegisterPerbufFieldDith5ditherbufMask  = 0x1f
)

// GetDith5ditherbuf Dithering Buffer Cycle Number
func (r *RegisterPerbufType) GetDith5ditherbuf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerbufFieldDith5ditherbufMask) >> RegisterPerbufFieldDith5ditherbufShift)
}

// SetDith5ditherbuf Dithering Buffer Cycle Number
func (r *RegisterPerbufType) SetDith5ditherbuf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbufFieldDith5ditherbufMask)|(uint32(value)<<RegisterPerbufFieldDith5ditherbufShift))
}

const (
	RegisterPerbufFieldDith6ditherbufShift = 0
	RegisterPerbufFieldDith6ditherbufMask  = 0x3f
)

// GetDith6ditherbuf Dithering Buffer Cycle Number
func (r *RegisterPerbufType) GetDith6ditherbuf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPerbufFieldDith6ditherbufMask) >> RegisterPerbufFieldDith6ditherbufShift)
}

// SetDith6ditherbuf Dithering Buffer Cycle Number
func (r *RegisterPerbufType) SetDith6ditherbuf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbufFieldDith6ditherbufMask)|(uint32(value)<<RegisterPerbufFieldDith6ditherbufShift))
}

const (
	RegisterPerbufFieldDefaultperbufShift = 0
	RegisterPerbufFieldDefaultperbufMask  = 0xffffff
)

// GetDefaultperbuf Period Buffer Value
func (r *RegisterPerbufType) GetDefaultperbuf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerbufFieldDefaultperbufMask) >> RegisterPerbufFieldDefaultperbufShift)
}

// SetDefaultperbuf Period Buffer Value
func (r *RegisterPerbufType) SetDefaultperbuf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbufFieldDefaultperbufMask)|(uint32(value)<<RegisterPerbufFieldDefaultperbufShift))
}

const (
	RegisterPerbufFieldDith4perbufShift = 4
	RegisterPerbufFieldDith4perbufMask  = 0xfffff0
)

// GetDith4perbuf Period Buffer Value
func (r *RegisterPerbufType) GetDith4perbuf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerbufFieldDith4perbufMask) >> RegisterPerbufFieldDith4perbufShift)
}

// SetDith4perbuf Period Buffer Value
func (r *RegisterPerbufType) SetDith4perbuf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbufFieldDith4perbufMask)|(uint32(value)<<RegisterPerbufFieldDith4perbufShift))
}

const (
	RegisterPerbufFieldDith5perbufShift = 5
	RegisterPerbufFieldDith5perbufMask  = 0xffffe0
)

// GetDith5perbuf Period Buffer Value
func (r *RegisterPerbufType) GetDith5perbuf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerbufFieldDith5perbufMask) >> RegisterPerbufFieldDith5perbufShift)
}

// SetDith5perbuf Period Buffer Value
func (r *RegisterPerbufType) SetDith5perbuf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbufFieldDith5perbufMask)|(uint32(value)<<RegisterPerbufFieldDith5perbufShift))
}

const (
	RegisterPerbufFieldDith6perbufShift = 6
	RegisterPerbufFieldDith6perbufMask  = 0xffffc0
)

// GetDith6perbuf Period Buffer Value
func (r *RegisterPerbufType) GetDith6perbuf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerbufFieldDith6perbufMask) >> RegisterPerbufFieldDith6perbufShift)
}

// SetDith6perbuf Period Buffer Value
func (r *RegisterPerbufType) SetDith6perbuf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerbufFieldDith6perbufMask)|(uint32(value)<<RegisterPerbufFieldDith6perbufShift))
}

// RegisterCcbufType Compare and Capture Buffer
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
	RegisterCcbufFieldDith4ccbufShift = 0
	RegisterCcbufFieldDith4ccbufMask  = 0xf
)

// GetDith4ccbuf Channel Compare/Capture Buffer Value
func (r *RegisterCcbufType) GetDith4ccbuf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcbufFieldDith4ccbufMask) >> RegisterCcbufFieldDith4ccbufShift)
}

// SetDith4ccbuf Channel Compare/Capture Buffer Value
func (r *RegisterCcbufType) SetDith4ccbuf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbufFieldDith4ccbufMask)|(uint32(value)<<RegisterCcbufFieldDith4ccbufShift))
}

const (
	RegisterCcbufFieldDith5ditherbufShift = 0
	RegisterCcbufFieldDith5ditherbufMask  = 0x1f
)

// GetDith5ditherbuf Dithering Buffer Cycle Number
func (r *RegisterCcbufType) GetDith5ditherbuf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcbufFieldDith5ditherbufMask) >> RegisterCcbufFieldDith5ditherbufShift)
}

// SetDith5ditherbuf Dithering Buffer Cycle Number
func (r *RegisterCcbufType) SetDith5ditherbuf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbufFieldDith5ditherbufMask)|(uint32(value)<<RegisterCcbufFieldDith5ditherbufShift))
}

const (
	RegisterCcbufFieldDith6ditherbufShift = 0
	RegisterCcbufFieldDith6ditherbufMask  = 0x3f
)

// GetDith6ditherbuf Dithering Buffer Cycle Number
func (r *RegisterCcbufType) GetDith6ditherbuf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcbufFieldDith6ditherbufMask) >> RegisterCcbufFieldDith6ditherbufShift)
}

// SetDith6ditherbuf Dithering Buffer Cycle Number
func (r *RegisterCcbufType) SetDith6ditherbuf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbufFieldDith6ditherbufMask)|(uint32(value)<<RegisterCcbufFieldDith6ditherbufShift))
}

const (
	RegisterCcbufFieldDefaultccbufShift = 0
	RegisterCcbufFieldDefaultccbufMask  = 0xffffff
)

// GetDefaultccbuf Channel Compare/Capture Buffer Value
func (r *RegisterCcbufType) GetDefaultccbuf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcbufFieldDefaultccbufMask) >> RegisterCcbufFieldDefaultccbufShift)
}

// SetDefaultccbuf Channel Compare/Capture Buffer Value
func (r *RegisterCcbufType) SetDefaultccbuf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbufFieldDefaultccbufMask)|(uint32(value)<<RegisterCcbufFieldDefaultccbufShift))
}

const (
	RegisterCcbufFieldDith4ditherbufShift = 4
	RegisterCcbufFieldDith4ditherbufMask  = 0xfffff0
)

// GetDith4ditherbuf Dithering Buffer Cycle Number
func (r *RegisterCcbufType) GetDith4ditherbuf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcbufFieldDith4ditherbufMask) >> RegisterCcbufFieldDith4ditherbufShift)
}

// SetDith4ditherbuf Dithering Buffer Cycle Number
func (r *RegisterCcbufType) SetDith4ditherbuf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbufFieldDith4ditherbufMask)|(uint32(value)<<RegisterCcbufFieldDith4ditherbufShift))
}

const (
	RegisterCcbufFieldDith5ccbufShift = 5
	RegisterCcbufFieldDith5ccbufMask  = 0xffffe0
)

// GetDith5ccbuf Channel Compare/Capture Buffer Value
func (r *RegisterCcbufType) GetDith5ccbuf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcbufFieldDith5ccbufMask) >> RegisterCcbufFieldDith5ccbufShift)
}

// SetDith5ccbuf Channel Compare/Capture Buffer Value
func (r *RegisterCcbufType) SetDith5ccbuf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbufFieldDith5ccbufMask)|(uint32(value)<<RegisterCcbufFieldDith5ccbufShift))
}

const (
	RegisterCcbufFieldDith6ccbufShift = 6
	RegisterCcbufFieldDith6ccbufMask  = 0xffffc0
)

// GetDith6ccbuf Channel Compare/Capture Buffer Value
func (r *RegisterCcbufType) GetDith6ccbuf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcbufFieldDith6ccbufMask) >> RegisterCcbufFieldDith6ccbufShift)
}

// SetDith6ccbuf Channel Compare/Capture Buffer Value
func (r *RegisterCcbufType) SetDith6ccbuf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbufFieldDith6ccbufMask)|(uint32(value)<<RegisterCcbufFieldDith6ccbufShift))
}
