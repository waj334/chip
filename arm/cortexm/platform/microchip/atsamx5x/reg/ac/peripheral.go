//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package ac

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Ac = (*_ac)(unsafe.Pointer(uintptr(0x42002000)))
)

type _ac struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	Evctrl   RegisterEvctrlType
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Statusa  RegisterStatusaType
	Statusb  RegisterStatusbType
	Dbgctrl  RegisterDbgctrlType
	Winctrl  RegisterWinctrlType
	_        [1]byte
	Scaler   [2]RegisterScalerType
	_        [2]byte
	Compctrl [2]RegisterCompctrlType
	_        [8]byte
	Syncbusy RegisterSyncbusyType
	Calib    RegisterCalibType
}

// RegisterCtrlaType Control A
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)&^mask)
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|RegisterCtrlaFieldSwrstMask)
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
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), 0)
		r.WaitWrite()
	}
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

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{SWRST, ENABLE} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 32)))&0x3 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{SWRST, ENABLE} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 32)))&0x3 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlaType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCtrlbType Control B
type RegisterCtrlbType uint8

func (r *RegisterCtrlbType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlbType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlbType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlbType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlbType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbFieldStart0Shift = 0
	RegisterCtrlbFieldStart0Mask  = 0x1
)

// SetStart0 Comparator 0 Start Comparison
func (r *RegisterCtrlbType) SetStart0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldStart0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldStart0Mask)
	}
}

const (
	RegisterCtrlbFieldStart1Shift = 1
	RegisterCtrlbFieldStart1Mask  = 0x2
)

// SetStart1 Comparator 1 Start Comparison
func (r *RegisterCtrlbType) SetStart1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldStart1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldStart1Mask)
	}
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

const (
	RegisterEvctrlFieldCompeo0Shift = 0
	RegisterEvctrlFieldCompeo0Mask  = 0x1
)

// GetCompeo0 Comparator 0 Event Output Enable
func (r *RegisterEvctrlType) GetCompeo0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldCompeo0Mask) != 0
}

// SetCompeo0 Comparator 0 Event Output Enable
func (r *RegisterEvctrlType) SetCompeo0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldCompeo0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldCompeo0Mask)
	}
}

const (
	RegisterEvctrlFieldCompeo1Shift = 1
	RegisterEvctrlFieldCompeo1Mask  = 0x2
)

// GetCompeo1 Comparator 1 Event Output Enable
func (r *RegisterEvctrlType) GetCompeo1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldCompeo1Mask) != 0
}

// SetCompeo1 Comparator 1 Event Output Enable
func (r *RegisterEvctrlType) SetCompeo1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldCompeo1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldCompeo1Mask)
	}
}

const (
	RegisterEvctrlFieldWineo0Shift = 4
	RegisterEvctrlFieldWineo0Mask  = 0x10
)

// GetWineo0 Window 0 Event Output Enable
func (r *RegisterEvctrlType) GetWineo0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldWineo0Mask) != 0
}

// SetWineo0 Window 0 Event Output Enable
func (r *RegisterEvctrlType) SetWineo0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldWineo0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldWineo0Mask)
	}
}

const (
	RegisterEvctrlFieldCompei0Shift = 8
	RegisterEvctrlFieldCompei0Mask  = 0x100
)

// GetCompei0 Comparator 0 Event Input Enable
func (r *RegisterEvctrlType) GetCompei0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldCompei0Mask) != 0
}

// SetCompei0 Comparator 0 Event Input Enable
func (r *RegisterEvctrlType) SetCompei0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldCompei0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldCompei0Mask)
	}
}

const (
	RegisterEvctrlFieldCompei1Shift = 9
	RegisterEvctrlFieldCompei1Mask  = 0x200
)

// GetCompei1 Comparator 1 Event Input Enable
func (r *RegisterEvctrlType) GetCompei1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldCompei1Mask) != 0
}

// SetCompei1 Comparator 1 Event Input Enable
func (r *RegisterEvctrlType) SetCompei1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldCompei1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldCompei1Mask)
	}
}

const (
	RegisterEvctrlFieldInvei0Shift = 12
	RegisterEvctrlFieldInvei0Mask  = 0x1000
)

// GetInvei0 Comparator 0 Input Event Invert Enable
func (r *RegisterEvctrlType) GetInvei0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldInvei0Mask) != 0
}

// SetInvei0 Comparator 0 Input Event Invert Enable
func (r *RegisterEvctrlType) SetInvei0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldInvei0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldInvei0Mask)
	}
}

const (
	RegisterEvctrlFieldInvei1Shift = 13
	RegisterEvctrlFieldInvei1Mask  = 0x2000
)

// GetInvei1 Comparator 1 Input Event Invert Enable
func (r *RegisterEvctrlType) GetInvei1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldInvei1Mask) != 0
}

// SetInvei1 Comparator 1 Input Event Invert Enable
func (r *RegisterEvctrlType) SetInvei1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldInvei1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldInvei1Mask)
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
	RegisterIntenclrFieldComp0Shift = 0
	RegisterIntenclrFieldComp0Mask  = 0x1
)

// GetComp0 Comparator 0 Interrupt Enable
func (r *RegisterIntenclrType) GetComp0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldComp0Mask) != 0
}

// ClearComp0 Comparator 0 Interrupt Enable
//
// ClearComp0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearComp0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldComp0Mask)
}

const (
	RegisterIntenclrFieldComp1Shift = 1
	RegisterIntenclrFieldComp1Mask  = 0x2
)

// GetComp1 Comparator 1 Interrupt Enable
func (r *RegisterIntenclrType) GetComp1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldComp1Mask) != 0
}

// ClearComp1 Comparator 1 Interrupt Enable
//
// ClearComp1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearComp1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldComp1Mask)
}

const (
	RegisterIntenclrFieldWin0Shift = 4
	RegisterIntenclrFieldWin0Mask  = 0x10
)

// GetWin0 Window 0 Interrupt Enable
func (r *RegisterIntenclrType) GetWin0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldWin0Mask) != 0
}

// ClearWin0 Window 0 Interrupt Enable
//
// ClearWin0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearWin0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldWin0Mask)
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
	RegisterIntensetFieldComp0Shift = 0
	RegisterIntensetFieldComp0Mask  = 0x1
)

// GetComp0 Comparator 0 Interrupt Enable
func (r *RegisterIntensetType) GetComp0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldComp0Mask) != 0
}

// SetComp0 Comparator 0 Interrupt Enable
//
// SetComp0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetComp0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldComp0Mask)
}

const (
	RegisterIntensetFieldComp1Shift = 1
	RegisterIntensetFieldComp1Mask  = 0x2
)

// GetComp1 Comparator 1 Interrupt Enable
func (r *RegisterIntensetType) GetComp1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldComp1Mask) != 0
}

// SetComp1 Comparator 1 Interrupt Enable
//
// SetComp1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetComp1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldComp1Mask)
}

const (
	RegisterIntensetFieldWin0Shift = 4
	RegisterIntensetFieldWin0Mask  = 0x10
)

// GetWin0 Window 0 Interrupt Enable
func (r *RegisterIntensetType) GetWin0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldWin0Mask) != 0
}

// SetWin0 Window 0 Interrupt Enable
//
// SetWin0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetWin0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldWin0Mask)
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
	RegisterIntflagFieldComp0Shift = 0
	RegisterIntflagFieldComp0Mask  = 0x1
)

// GetComp0 Comparator 0
func (r *RegisterIntflagType) GetComp0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldComp0Mask) != 0
}

// ClearComp0 Comparator 0
//
// ClearComp0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearComp0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldComp0Mask)
}

const (
	RegisterIntflagFieldComp1Shift = 1
	RegisterIntflagFieldComp1Mask  = 0x2
)

// GetComp1 Comparator 1
func (r *RegisterIntflagType) GetComp1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldComp1Mask) != 0
}

// ClearComp1 Comparator 1
//
// ClearComp1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearComp1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldComp1Mask)
}

const (
	RegisterIntflagFieldWin0Shift = 4
	RegisterIntflagFieldWin0Mask  = 0x10
)

// GetWin0 Window 0
func (r *RegisterIntflagType) GetWin0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldWin0Mask) != 0
}

// ClearWin0 Window 0
//
// ClearWin0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearWin0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldWin0Mask)
}

// RegisterStatusaType Status A
type RegisterStatusaType uint8

func (r *RegisterStatusaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatusaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStatusaType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStatusaType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStatusaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusaFieldState0Shift = 0
	RegisterStatusaFieldState0Mask  = 0x1
)

// GetState0 Comparator 0 Current State
func (r *RegisterStatusaType) GetState0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusaFieldState0Mask) != 0
}

const (
	RegisterStatusaFieldState1Shift = 1
	RegisterStatusaFieldState1Mask  = 0x2
)

// GetState1 Comparator 1 Current State
func (r *RegisterStatusaType) GetState1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusaFieldState1Mask) != 0
}

type RegisterStatusaFieldWstate0EnumType uint8

const (
	// RegisterStatusaFieldWstate0EnumAbove Signal is above window
	RegisterStatusaFieldWstate0EnumAbove RegisterStatusaFieldWstate0EnumType = 0x0

	// RegisterStatusaFieldWstate0EnumInside Signal is inside window
	RegisterStatusaFieldWstate0EnumInside RegisterStatusaFieldWstate0EnumType = 0x1

	// RegisterStatusaFieldWstate0EnumBelow Signal is below window
	RegisterStatusaFieldWstate0EnumBelow RegisterStatusaFieldWstate0EnumType = 0x2

	RegisterStatusaFieldWstate0Shift = 4
	RegisterStatusaFieldWstate0Mask  = 0x30
)

// GetWstate0 Window 0 Current State
func (r *RegisterStatusaType) GetWstate0() RegisterStatusaFieldWstate0EnumType {
	return RegisterStatusaFieldWstate0EnumType((volatile.LoadUint8((*uint8)(r)) & RegisterStatusaFieldWstate0Mask) >> RegisterStatusaFieldWstate0Shift)
}

// RegisterStatusbType Status B
type RegisterStatusbType uint8

func (r *RegisterStatusbType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatusbType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStatusbType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStatusbType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStatusbType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusbFieldReady0Shift = 0
	RegisterStatusbFieldReady0Mask  = 0x1
)

// GetReady0 Comparator 0 Ready
func (r *RegisterStatusbType) GetReady0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldReady0Mask) != 0
}

const (
	RegisterStatusbFieldReady1Shift = 1
	RegisterStatusbFieldReady1Mask  = 0x2
)

// GetReady1 Comparator 1 Ready
func (r *RegisterStatusbType) GetReady1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldReady1Mask) != 0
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

// GetDbgrun Debug Run
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Debug Run
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

// RegisterWinctrlType Window Control
type RegisterWinctrlType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWinctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterWinctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterWinctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterWinctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterWinctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterWinctrlFieldWen0Shift = 0
	RegisterWinctrlFieldWen0Mask  = 0x1
)

// GetWen0 Window 0 Mode Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWinctrlType) GetWen0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterWinctrlFieldWen0Mask) != 0
}

// SetWen0 Window 0 Mode Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWinctrlType) SetWen0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterWinctrlFieldWen0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterWinctrlFieldWen0Mask)
	}
	r.WaitWrite()
}

type RegisterWinctrlFieldWintsel0EnumType uint8

const (
	// RegisterWinctrlFieldWintsel0EnumAbove Interrupt on signal above window
	RegisterWinctrlFieldWintsel0EnumAbove RegisterWinctrlFieldWintsel0EnumType = 0x0

	// RegisterWinctrlFieldWintsel0EnumInside Interrupt on signal inside window
	RegisterWinctrlFieldWintsel0EnumInside RegisterWinctrlFieldWintsel0EnumType = 0x1

	// RegisterWinctrlFieldWintsel0EnumBelow Interrupt on signal below window
	RegisterWinctrlFieldWintsel0EnumBelow RegisterWinctrlFieldWintsel0EnumType = 0x2

	// RegisterWinctrlFieldWintsel0EnumOutside Interrupt on signal outside window
	RegisterWinctrlFieldWintsel0EnumOutside RegisterWinctrlFieldWintsel0EnumType = 0x3

	RegisterWinctrlFieldWintsel0Shift = 1
	RegisterWinctrlFieldWintsel0Mask  = 0x6
)

// GetWintsel0 Window 0 Interrupt Selection
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterWinctrlType) GetWintsel0() RegisterWinctrlFieldWintsel0EnumType {
	return RegisterWinctrlFieldWintsel0EnumType((volatile.LoadUint8((*uint8)(r)) & RegisterWinctrlFieldWintsel0Mask) >> RegisterWinctrlFieldWintsel0Shift)
}

// SetWintsel0 Window 0 Interrupt Selection
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterWinctrlType) SetWintsel0(value RegisterWinctrlFieldWintsel0EnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterWinctrlFieldWintsel0Mask)|(uint8(value)<<RegisterWinctrlFieldWintsel0Shift))
	r.WaitWrite()
}

// RegisterWinctrlValue is a whole value of the WINCTRL register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterWinctrlValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterWinctrlType) LoadValue() RegisterWinctrlValue {
	return RegisterWinctrlValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterWinctrlType) StoreValue(v RegisterWinctrlValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetWen0 returns the WEN0 field of v.
func (v RegisterWinctrlValue) GetWen0() bool {
	return v&RegisterWinctrlFieldWen0Mask != 0
}

// WithWen0 returns v with the WEN0 field set to value.
func (v RegisterWinctrlValue) WithWen0(value bool) RegisterWinctrlValue {
	if value {
		return v | RegisterWinctrlFieldWen0Mask
	}
	return v &^ RegisterWinctrlFieldWen0Mask
}

// GetWintsel0 returns the WINTSEL0 field of v.
func (v RegisterWinctrlValue) GetWintsel0() RegisterWinctrlFieldWintsel0EnumType {
	return RegisterWinctrlFieldWintsel0EnumType((v & RegisterWinctrlFieldWintsel0Mask) >> RegisterWinctrlFieldWintsel0Shift)
}

// WithWintsel0 returns v with the WINTSEL0 field set to value.
func (v RegisterWinctrlValue) WithWintsel0(value RegisterWinctrlFieldWintsel0EnumType) RegisterWinctrlValue {
	return (v &^ RegisterWinctrlFieldWintsel0Mask) | ((RegisterWinctrlValue(value) << RegisterWinctrlFieldWintsel0Shift) & RegisterWinctrlFieldWintsel0Mask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.WINCTRL is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterWinctrlType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 22)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.WINCTRL is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterWinctrlType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 22)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterWinctrlType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterScalerType Scaler n
type RegisterScalerType uint8

func (r *RegisterScalerType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterScalerType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterScalerType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterScalerType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterScalerType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterScalerFieldValueShift = 0
	RegisterScalerFieldValueMask  = 0x3f
)

// GetValue Scaler Value
func (r *RegisterScalerType) GetValue() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterScalerFieldValueMask) >> RegisterScalerFieldValueShift)
}

// SetValue Scaler Value
func (r *RegisterScalerType) SetValue(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterScalerFieldValueMask)|(uint8(value)<<RegisterScalerFieldValueShift))
}

// RegisterCompctrlType Comparator Control n
type RegisterCompctrlType uint32

func (r *RegisterCompctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCompctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCompctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCompctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCompctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCompctrlFieldEnableShift = 1
	RegisterCompctrlFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCompctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCompctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCompctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldEnableMask)
	}
}

const (
	RegisterCompctrlFieldSingleShift = 2
	RegisterCompctrlFieldSingleMask  = 0x4
)

// GetSingle Single-Shot Mode
func (r *RegisterCompctrlType) GetSingle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldSingleMask) != 0
}

// SetSingle Single-Shot Mode
func (r *RegisterCompctrlType) SetSingle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCompctrlFieldSingleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldSingleMask)
	}
}

type RegisterCompctrlFieldIntselEnumType uint8

const (
	// RegisterCompctrlFieldIntselEnumToggle Interrupt on comparator output toggle
	RegisterCompctrlFieldIntselEnumToggle RegisterCompctrlFieldIntselEnumType = 0x0

	// RegisterCompctrlFieldIntselEnumRising Interrupt on comparator output rising
	RegisterCompctrlFieldIntselEnumRising RegisterCompctrlFieldIntselEnumType = 0x1

	// RegisterCompctrlFieldIntselEnumFalling Interrupt on comparator output falling
	RegisterCompctrlFieldIntselEnumFalling RegisterCompctrlFieldIntselEnumType = 0x2

	// RegisterCompctrlFieldIntselEnumEoc Interrupt on end of comparison (single-shot mode only)
	RegisterCompctrlFieldIntselEnumEoc RegisterCompctrlFieldIntselEnumType = 0x3

	RegisterCompctrlFieldIntselShift = 3
	RegisterCompctrlFieldIntselMask  = 0x18
)

// GetIntsel Interrupt Selection
func (r *RegisterCompctrlType) GetIntsel() RegisterCompctrlFieldIntselEnumType {
	return RegisterCompctrlFieldIntselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldIntselMask) >> RegisterCompctrlFieldIntselShift)
}

// SetIntsel Interrupt Selection
func (r *RegisterCompctrlType) SetIntsel(value RegisterCompctrlFieldIntselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldIntselMask)|(uint32(value)<<RegisterCompctrlFieldIntselShift))
}

const (
	RegisterCompctrlFieldRunstdbyShift = 6
	RegisterCompctrlFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterCompctrlType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterCompctrlType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCompctrlFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldRunstdbyMask)
	}
}

type RegisterCompctrlFieldMuxnegEnumType uint8

const (
	// RegisterCompctrlFieldMuxnegEnumPin0 I/O pin 0
	RegisterCompctrlFieldMuxnegEnumPin0 RegisterCompctrlFieldMuxnegEnumType = 0x0

	// RegisterCompctrlFieldMuxnegEnumPin1 I/O pin 1
	RegisterCompctrlFieldMuxnegEnumPin1 RegisterCompctrlFieldMuxnegEnumType = 0x1

	// RegisterCompctrlFieldMuxnegEnumPin2 I/O pin 2
	RegisterCompctrlFieldMuxnegEnumPin2 RegisterCompctrlFieldMuxnegEnumType = 0x2

	// RegisterCompctrlFieldMuxnegEnumPin3 I/O pin 3
	RegisterCompctrlFieldMuxnegEnumPin3 RegisterCompctrlFieldMuxnegEnumType = 0x3

	// RegisterCompctrlFieldMuxnegEnumGnd Ground
	RegisterCompctrlFieldMuxnegEnumGnd RegisterCompctrlFieldMuxnegEnumType = 0x4

	// RegisterCompctrlFieldMuxnegEnumVscale VDD scaler
	RegisterCompctrlFieldMuxnegEnumVscale RegisterCompctrlFieldMuxnegEnumType = 0x5

	// RegisterCompctrlFieldMuxnegEnumBandgap Internal bandgap voltage
	RegisterCompctrlFieldMuxnegEnumBandgap RegisterCompctrlFieldMuxnegEnumType = 0x6

	// RegisterCompctrlFieldMuxnegEnumDac DAC output
	RegisterCompctrlFieldMuxnegEnumDac RegisterCompctrlFieldMuxnegEnumType = 0x7

	RegisterCompctrlFieldMuxnegShift = 8
	RegisterCompctrlFieldMuxnegMask  = 0x700
)

// GetMuxneg Negative Input Mux Selection
func (r *RegisterCompctrlType) GetMuxneg() RegisterCompctrlFieldMuxnegEnumType {
	return RegisterCompctrlFieldMuxnegEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldMuxnegMask) >> RegisterCompctrlFieldMuxnegShift)
}

// SetMuxneg Negative Input Mux Selection
func (r *RegisterCompctrlType) SetMuxneg(value RegisterCompctrlFieldMuxnegEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldMuxnegMask)|(uint32(value)<<RegisterCompctrlFieldMuxnegShift))
}

type RegisterCompctrlFieldMuxposEnumType uint8

const (
	// RegisterCompctrlFieldMuxposEnumPin0 I/O pin 0
	RegisterCompctrlFieldMuxposEnumPin0 RegisterCompctrlFieldMuxposEnumType = 0x0

	// RegisterCompctrlFieldMuxposEnumPin1 I/O pin 1
	RegisterCompctrlFieldMuxposEnumPin1 RegisterCompctrlFieldMuxposEnumType = 0x1

	// RegisterCompctrlFieldMuxposEnumPin2 I/O pin 2
	RegisterCompctrlFieldMuxposEnumPin2 RegisterCompctrlFieldMuxposEnumType = 0x2

	// RegisterCompctrlFieldMuxposEnumPin3 I/O pin 3
	RegisterCompctrlFieldMuxposEnumPin3 RegisterCompctrlFieldMuxposEnumType = 0x3

	// RegisterCompctrlFieldMuxposEnumVscale VDD Scaler
	RegisterCompctrlFieldMuxposEnumVscale RegisterCompctrlFieldMuxposEnumType = 0x4

	RegisterCompctrlFieldMuxposShift = 12
	RegisterCompctrlFieldMuxposMask  = 0x7000
)

// GetMuxpos Positive Input Mux Selection
func (r *RegisterCompctrlType) GetMuxpos() RegisterCompctrlFieldMuxposEnumType {
	return RegisterCompctrlFieldMuxposEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldMuxposMask) >> RegisterCompctrlFieldMuxposShift)
}

// SetMuxpos Positive Input Mux Selection
func (r *RegisterCompctrlType) SetMuxpos(value RegisterCompctrlFieldMuxposEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldMuxposMask)|(uint32(value)<<RegisterCompctrlFieldMuxposShift))
}

const (
	RegisterCompctrlFieldSwapShift = 15
	RegisterCompctrlFieldSwapMask  = 0x8000
)

// GetSwap Swap Inputs and Invert
func (r *RegisterCompctrlType) GetSwap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldSwapMask) != 0
}

// SetSwap Swap Inputs and Invert
func (r *RegisterCompctrlType) SetSwap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCompctrlFieldSwapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldSwapMask)
	}
}

type RegisterCompctrlFieldSpeedEnumType uint8

const (
	// RegisterCompctrlFieldSpeedEnumHigh High speed
	RegisterCompctrlFieldSpeedEnumHigh RegisterCompctrlFieldSpeedEnumType = 0x3

	RegisterCompctrlFieldSpeedShift = 16
	RegisterCompctrlFieldSpeedMask  = 0x30000
)

// GetSpeed Speed Selection
func (r *RegisterCompctrlType) GetSpeed() RegisterCompctrlFieldSpeedEnumType {
	return RegisterCompctrlFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldSpeedMask) >> RegisterCompctrlFieldSpeedShift)
}

// SetSpeed Speed Selection
func (r *RegisterCompctrlType) SetSpeed(value RegisterCompctrlFieldSpeedEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldSpeedMask)|(uint32(value)<<RegisterCompctrlFieldSpeedShift))
}

const (
	RegisterCompctrlFieldHystenShift = 19
	RegisterCompctrlFieldHystenMask  = 0x80000
)

// GetHysten Hysteresis Enable
func (r *RegisterCompctrlType) GetHysten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldHystenMask) != 0
}

// SetHysten Hysteresis Enable
func (r *RegisterCompctrlType) SetHysten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCompctrlFieldHystenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldHystenMask)
	}
}

type RegisterCompctrlFieldHystEnumType uint8

const (
	// RegisterCompctrlFieldHystEnumHyst50 50mV
	RegisterCompctrlFieldHystEnumHyst50 RegisterCompctrlFieldHystEnumType = 0x0

	// RegisterCompctrlFieldHystEnumHyst100 100mV
	RegisterCompctrlFieldHystEnumHyst100 RegisterCompctrlFieldHystEnumType = 0x1

	// RegisterCompctrlFieldHystEnumHyst150 150mV
	RegisterCompctrlFieldHystEnumHyst150 RegisterCompctrlFieldHystEnumType = 0x2

	RegisterCompctrlFieldHystShift = 20
	RegisterCompctrlFieldHystMask  = 0x300000
)

// GetHyst Hysteresis Level
func (r *RegisterCompctrlType) GetHyst() RegisterCompctrlFieldHystEnumType {
	return RegisterCompctrlFieldHystEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldHystMask) >> RegisterCompctrlFieldHystShift)
}

// SetHyst Hysteresis Level
func (r *RegisterCompctrlType) SetHyst(value RegisterCompctrlFieldHystEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldHystMask)|(uint32(value)<<RegisterCompctrlFieldHystShift))
}

type RegisterCompctrlFieldFlenEnumType uint8

const (
	// RegisterCompctrlFieldFlenEnumOff No filtering
	RegisterCompctrlFieldFlenEnumOff RegisterCompctrlFieldFlenEnumType = 0x0

	// RegisterCompctrlFieldFlenEnumMaj3 3-bit majority function (2 of 3)
	RegisterCompctrlFieldFlenEnumMaj3 RegisterCompctrlFieldFlenEnumType = 0x1

	// RegisterCompctrlFieldFlenEnumMaj5 5-bit majority function (3 of 5)
	RegisterCompctrlFieldFlenEnumMaj5 RegisterCompctrlFieldFlenEnumType = 0x2

	RegisterCompctrlFieldFlenShift = 24
	RegisterCompctrlFieldFlenMask  = 0x7000000
)

// GetFlen Filter Length
func (r *RegisterCompctrlType) GetFlen() RegisterCompctrlFieldFlenEnumType {
	return RegisterCompctrlFieldFlenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldFlenMask) >> RegisterCompctrlFieldFlenShift)
}

// SetFlen Filter Length
func (r *RegisterCompctrlType) SetFlen(value RegisterCompctrlFieldFlenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldFlenMask)|(uint32(value)<<RegisterCompctrlFieldFlenShift))
}

type RegisterCompctrlFieldOutEnumType uint8

const (
	// RegisterCompctrlFieldOutEnumOff The output of COMPn is not routed to the COMPn I/O port
	RegisterCompctrlFieldOutEnumOff RegisterCompctrlFieldOutEnumType = 0x0

	// RegisterCompctrlFieldOutEnumAsync The asynchronous output of COMPn is routed to the COMPn I/O port
	RegisterCompctrlFieldOutEnumAsync RegisterCompctrlFieldOutEnumType = 0x1

	// RegisterCompctrlFieldOutEnumSync The synchronous output (including filtering) of COMPn is routed to the COMPn I/O port
	RegisterCompctrlFieldOutEnumSync RegisterCompctrlFieldOutEnumType = 0x2

	RegisterCompctrlFieldOutShift = 28
	RegisterCompctrlFieldOutMask  = 0x30000000
)

// GetOut Output
func (r *RegisterCompctrlType) GetOut() RegisterCompctrlFieldOutEnumType {
	return RegisterCompctrlFieldOutEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldOutMask) >> RegisterCompctrlFieldOutShift)
}

// SetOut Output
func (r *RegisterCompctrlType) SetOut(value RegisterCompctrlFieldOutEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldOutMask)|(uint32(value)<<RegisterCompctrlFieldOutShift))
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
	RegisterSyncbusyFieldWinctrlShift = 2
	RegisterSyncbusyFieldWinctrlMask  = 0x4
)

// GetWinctrl WINCTRL Synchronization Busy
func (r *RegisterSyncbusyType) GetWinctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldWinctrlMask) != 0
}

const (
	RegisterSyncbusyFieldCompctrl0Shift = 3
	RegisterSyncbusyFieldCompctrl0Mask  = 0x8
)

// GetCompctrl0 COMPCTRL 0 Synchronization Busy
func (r *RegisterSyncbusyType) GetCompctrl0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCompctrl0Mask) != 0
}

const (
	RegisterSyncbusyFieldCompctrl1Shift = 4
	RegisterSyncbusyFieldCompctrl1Mask  = 0x10
)

// GetCompctrl1 COMPCTRL 1 Synchronization Busy
func (r *RegisterSyncbusyType) GetCompctrl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCompctrl1Mask) != 0
}

// RegisterCalibType Calibration
type RegisterCalibType uint16

func (r *RegisterCalibType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCalibType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCalibType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCalibType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCalibType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCalibFieldBias0Shift = 0
	RegisterCalibFieldBias0Mask  = 0x3
)

// GetBias0 COMP0/1 Bias Scaling
func (r *RegisterCalibType) GetBias0() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCalibFieldBias0Mask) >> RegisterCalibFieldBias0Shift)
}

// SetBias0 COMP0/1 Bias Scaling
func (r *RegisterCalibType) SetBias0(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCalibFieldBias0Mask)|(uint16(value)<<RegisterCalibFieldBias0Shift))
}
