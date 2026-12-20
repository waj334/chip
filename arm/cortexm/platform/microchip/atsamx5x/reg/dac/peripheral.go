//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package dac

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Dac = (*_dac)(unsafe.Pointer(uintptr(0x43002400)))
)

type _dac struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	Evctrl   RegisterEvctrlType
	_        [1]byte
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Status   RegisterStatusType
	Syncbusy RegisterSyncbusyType
	Dacctrl  [2]RegisterDacctrlType
	Data     [2]RegisterDataType
	Databuf  [2]RegisterDatabufType
	Dbgctrl  RegisterDbgctrlType
	_        [3]byte
	Result   [2]RegisterResultType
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

// GetEnable Enable DAC Controller
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable DAC Controller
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
	RegisterCtrlbFieldDiffShift = 0
	RegisterCtrlbFieldDiffMask  = 0x1
)

// GetDiff Differential mode enable
func (r *RegisterCtrlbType) GetDiff() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldDiffMask) != 0
}

// SetDiff Differential mode enable
func (r *RegisterCtrlbType) SetDiff(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldDiffMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldDiffMask)
	}
}

type RegisterCtrlbFieldRefselEnumType uint8

const (
	// RegisterCtrlbFieldRefselEnumVrefpu External reference unbuffered
	RegisterCtrlbFieldRefselEnumVrefpu RegisterCtrlbFieldRefselEnumType = 0x0

	// RegisterCtrlbFieldRefselEnumVddana Analog supply
	RegisterCtrlbFieldRefselEnumVddana RegisterCtrlbFieldRefselEnumType = 0x1

	// RegisterCtrlbFieldRefselEnumVrefpb External reference buffered
	RegisterCtrlbFieldRefselEnumVrefpb RegisterCtrlbFieldRefselEnumType = 0x2

	// RegisterCtrlbFieldRefselEnumIntref Internal bandgap reference
	RegisterCtrlbFieldRefselEnumIntref RegisterCtrlbFieldRefselEnumType = 0x3

	RegisterCtrlbFieldRefselShift = 1
	RegisterCtrlbFieldRefselMask  = 0x6
)

// GetRefsel Reference Selection for DAC0/1
func (r *RegisterCtrlbType) GetRefsel() RegisterCtrlbFieldRefselEnumType {
	return RegisterCtrlbFieldRefselEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldRefselMask) >> RegisterCtrlbFieldRefselShift)
}

// SetRefsel Reference Selection for DAC0/1
func (r *RegisterCtrlbType) SetRefsel(value RegisterCtrlbFieldRefselEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldRefselMask)|(uint8(value)<<RegisterCtrlbFieldRefselShift))
}

// RegisterEvctrlType Event Control
type RegisterEvctrlType uint8

func (r *RegisterEvctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEvctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEvctrlFieldStartei0Shift = 0
	RegisterEvctrlFieldStartei0Mask  = 0x1
)

// GetStartei0 Start Conversion Event Input DAC 0
func (r *RegisterEvctrlType) GetStartei0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldStartei0Mask) != 0
}

// SetStartei0 Start Conversion Event Input DAC 0
func (r *RegisterEvctrlType) SetStartei0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldStartei0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldStartei0Mask)
	}
}

const (
	RegisterEvctrlFieldStartei1Shift = 1
	RegisterEvctrlFieldStartei1Mask  = 0x2
)

// GetStartei1 Start Conversion Event Input DAC 1
func (r *RegisterEvctrlType) GetStartei1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldStartei1Mask) != 0
}

// SetStartei1 Start Conversion Event Input DAC 1
func (r *RegisterEvctrlType) SetStartei1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldStartei1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldStartei1Mask)
	}
}

const (
	RegisterEvctrlFieldEmptyeo0Shift = 2
	RegisterEvctrlFieldEmptyeo0Mask  = 0x4
)

// GetEmptyeo0 Data Buffer Empty Event Output DAC 0
func (r *RegisterEvctrlType) GetEmptyeo0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldEmptyeo0Mask) != 0
}

// SetEmptyeo0 Data Buffer Empty Event Output DAC 0
func (r *RegisterEvctrlType) SetEmptyeo0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldEmptyeo0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldEmptyeo0Mask)
	}
}

const (
	RegisterEvctrlFieldEmptyeo1Shift = 3
	RegisterEvctrlFieldEmptyeo1Mask  = 0x8
)

// GetEmptyeo1 Data Buffer Empty Event Output DAC 1
func (r *RegisterEvctrlType) GetEmptyeo1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldEmptyeo1Mask) != 0
}

// SetEmptyeo1 Data Buffer Empty Event Output DAC 1
func (r *RegisterEvctrlType) SetEmptyeo1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldEmptyeo1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldEmptyeo1Mask)
	}
}

const (
	RegisterEvctrlFieldInvei0Shift = 4
	RegisterEvctrlFieldInvei0Mask  = 0x10
)

// GetInvei0 Enable Invertion of DAC 0 input event
func (r *RegisterEvctrlType) GetInvei0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldInvei0Mask) != 0
}

// SetInvei0 Enable Invertion of DAC 0 input event
func (r *RegisterEvctrlType) SetInvei0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldInvei0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldInvei0Mask)
	}
}

const (
	RegisterEvctrlFieldInvei1Shift = 5
	RegisterEvctrlFieldInvei1Mask  = 0x20
)

// GetInvei1 Enable Invertion of DAC 1 input event
func (r *RegisterEvctrlType) GetInvei1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldInvei1Mask) != 0
}

// SetInvei1 Enable Invertion of DAC 1 input event
func (r *RegisterEvctrlType) SetInvei1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldInvei1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldInvei1Mask)
	}
}

const (
	RegisterEvctrlFieldResrdyeo0Shift = 6
	RegisterEvctrlFieldResrdyeo0Mask  = 0x40
)

// GetResrdyeo0 Result Ready Event Output 0
func (r *RegisterEvctrlType) GetResrdyeo0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldResrdyeo0Mask) != 0
}

// SetResrdyeo0 Result Ready Event Output 0
func (r *RegisterEvctrlType) SetResrdyeo0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldResrdyeo0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldResrdyeo0Mask)
	}
}

const (
	RegisterEvctrlFieldResrdyeo1Shift = 7
	RegisterEvctrlFieldResrdyeo1Mask  = 0x80
)

// GetResrdyeo1 Result Ready Event Output 1
func (r *RegisterEvctrlType) GetResrdyeo1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldResrdyeo1Mask) != 0
}

// SetResrdyeo1 Result Ready Event Output 1
func (r *RegisterEvctrlType) SetResrdyeo1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldResrdyeo1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldResrdyeo1Mask)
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
	RegisterIntenclrFieldUnderrun0Shift = 0
	RegisterIntenclrFieldUnderrun0Mask  = 0x1
)

// GetUnderrun0 Underrun 0 Interrupt Enable
func (r *RegisterIntenclrType) GetUnderrun0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldUnderrun0Mask) != 0
}

// ClearUnderrun0 Underrun 0 Interrupt Enable
//
// ClearUnderrun0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearUnderrun0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldUnderrun0Mask)
}

const (
	RegisterIntenclrFieldUnderrun1Shift = 1
	RegisterIntenclrFieldUnderrun1Mask  = 0x2
)

// GetUnderrun1 Underrun 1 Interrupt Enable
func (r *RegisterIntenclrType) GetUnderrun1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldUnderrun1Mask) != 0
}

// ClearUnderrun1 Underrun 1 Interrupt Enable
//
// ClearUnderrun1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearUnderrun1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldUnderrun1Mask)
}

const (
	RegisterIntenclrFieldEmpty0Shift = 2
	RegisterIntenclrFieldEmpty0Mask  = 0x4
)

// GetEmpty0 Data Buffer 0 Empty Interrupt Enable
func (r *RegisterIntenclrType) GetEmpty0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldEmpty0Mask) != 0
}

// ClearEmpty0 Data Buffer 0 Empty Interrupt Enable
//
// ClearEmpty0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEmpty0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldEmpty0Mask)
}

const (
	RegisterIntenclrFieldEmpty1Shift = 3
	RegisterIntenclrFieldEmpty1Mask  = 0x8
)

// GetEmpty1 Data Buffer 1 Empty Interrupt Enable
func (r *RegisterIntenclrType) GetEmpty1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldEmpty1Mask) != 0
}

// ClearEmpty1 Data Buffer 1 Empty Interrupt Enable
//
// ClearEmpty1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEmpty1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldEmpty1Mask)
}

const (
	RegisterIntenclrFieldResrdy0Shift = 4
	RegisterIntenclrFieldResrdy0Mask  = 0x10
)

// GetResrdy0 Result 0 Ready Interrupt Enable
func (r *RegisterIntenclrType) GetResrdy0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldResrdy0Mask) != 0
}

// ClearResrdy0 Result 0 Ready Interrupt Enable
//
// ClearResrdy0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearResrdy0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldResrdy0Mask)
}

const (
	RegisterIntenclrFieldResrdy1Shift = 5
	RegisterIntenclrFieldResrdy1Mask  = 0x20
)

// GetResrdy1 Result 1 Ready Interrupt Enable
func (r *RegisterIntenclrType) GetResrdy1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldResrdy1Mask) != 0
}

// ClearResrdy1 Result 1 Ready Interrupt Enable
//
// ClearResrdy1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearResrdy1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldResrdy1Mask)
}

const (
	RegisterIntenclrFieldOverrun0Shift = 6
	RegisterIntenclrFieldOverrun0Mask  = 0x40
)

// GetOverrun0 Overrun 0 Interrupt Enable
func (r *RegisterIntenclrType) GetOverrun0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldOverrun0Mask) != 0
}

// ClearOverrun0 Overrun 0 Interrupt Enable
//
// ClearOverrun0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOverrun0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldOverrun0Mask)
}

const (
	RegisterIntenclrFieldOverrun1Shift = 7
	RegisterIntenclrFieldOverrun1Mask  = 0x80
)

// GetOverrun1 Overrun 1 Interrupt Enable
func (r *RegisterIntenclrType) GetOverrun1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldOverrun1Mask) != 0
}

// ClearOverrun1 Overrun 1 Interrupt Enable
//
// ClearOverrun1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOverrun1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldOverrun1Mask)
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
	RegisterIntensetFieldUnderrun0Shift = 0
	RegisterIntensetFieldUnderrun0Mask  = 0x1
)

// GetUnderrun0 Underrun 0 Interrupt Enable
func (r *RegisterIntensetType) GetUnderrun0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldUnderrun0Mask) != 0
}

// SetUnderrun0 Underrun 0 Interrupt Enable
//
// SetUnderrun0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetUnderrun0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldUnderrun0Mask)
}

const (
	RegisterIntensetFieldUnderrun1Shift = 1
	RegisterIntensetFieldUnderrun1Mask  = 0x2
)

// GetUnderrun1 Underrun 1 Interrupt Enable
func (r *RegisterIntensetType) GetUnderrun1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldUnderrun1Mask) != 0
}

// SetUnderrun1 Underrun 1 Interrupt Enable
//
// SetUnderrun1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetUnderrun1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldUnderrun1Mask)
}

const (
	RegisterIntensetFieldEmpty0Shift = 2
	RegisterIntensetFieldEmpty0Mask  = 0x4
)

// GetEmpty0 Data Buffer 0 Empty Interrupt Enable
func (r *RegisterIntensetType) GetEmpty0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldEmpty0Mask) != 0
}

// SetEmpty0 Data Buffer 0 Empty Interrupt Enable
//
// SetEmpty0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEmpty0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldEmpty0Mask)
}

const (
	RegisterIntensetFieldEmpty1Shift = 3
	RegisterIntensetFieldEmpty1Mask  = 0x8
)

// GetEmpty1 Data Buffer 1 Empty Interrupt Enable
func (r *RegisterIntensetType) GetEmpty1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldEmpty1Mask) != 0
}

// SetEmpty1 Data Buffer 1 Empty Interrupt Enable
//
// SetEmpty1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEmpty1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldEmpty1Mask)
}

const (
	RegisterIntensetFieldResrdy0Shift = 4
	RegisterIntensetFieldResrdy0Mask  = 0x10
)

// GetResrdy0 Result 0 Ready Interrupt Enable
func (r *RegisterIntensetType) GetResrdy0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldResrdy0Mask) != 0
}

// SetResrdy0 Result 0 Ready Interrupt Enable
//
// SetResrdy0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetResrdy0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldResrdy0Mask)
}

const (
	RegisterIntensetFieldResrdy1Shift = 5
	RegisterIntensetFieldResrdy1Mask  = 0x20
)

// GetResrdy1 Result 1 Ready Interrupt Enable
func (r *RegisterIntensetType) GetResrdy1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldResrdy1Mask) != 0
}

// SetResrdy1 Result 1 Ready Interrupt Enable
//
// SetResrdy1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetResrdy1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldResrdy1Mask)
}

const (
	RegisterIntensetFieldOverrun0Shift = 6
	RegisterIntensetFieldOverrun0Mask  = 0x40
)

// GetOverrun0 Overrun 0 Interrupt Enable
func (r *RegisterIntensetType) GetOverrun0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldOverrun0Mask) != 0
}

// SetOverrun0 Overrun 0 Interrupt Enable
//
// SetOverrun0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetOverrun0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldOverrun0Mask)
}

const (
	RegisterIntensetFieldOverrun1Shift = 7
	RegisterIntensetFieldOverrun1Mask  = 0x80
)

// GetOverrun1 Overrun 1 Interrupt Enable
func (r *RegisterIntensetType) GetOverrun1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldOverrun1Mask) != 0
}

// SetOverrun1 Overrun 1 Interrupt Enable
//
// SetOverrun1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetOverrun1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldOverrun1Mask)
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
	RegisterIntflagFieldUnderrun0Shift = 0
	RegisterIntflagFieldUnderrun0Mask  = 0x1
)

// GetUnderrun0 Result 0 Underrun
func (r *RegisterIntflagType) GetUnderrun0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldUnderrun0Mask) != 0
}

// ClearUnderrun0 Result 0 Underrun
//
// ClearUnderrun0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearUnderrun0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldUnderrun0Mask)
}

const (
	RegisterIntflagFieldUnderrun1Shift = 1
	RegisterIntflagFieldUnderrun1Mask  = 0x2
)

// GetUnderrun1 Result 1 Underrun
func (r *RegisterIntflagType) GetUnderrun1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldUnderrun1Mask) != 0
}

// ClearUnderrun1 Result 1 Underrun
//
// ClearUnderrun1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearUnderrun1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldUnderrun1Mask)
}

const (
	RegisterIntflagFieldEmpty0Shift = 2
	RegisterIntflagFieldEmpty0Mask  = 0x4
)

// GetEmpty0 Data Buffer 0 Empty
func (r *RegisterIntflagType) GetEmpty0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldEmpty0Mask) != 0
}

// ClearEmpty0 Data Buffer 0 Empty
//
// ClearEmpty0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearEmpty0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldEmpty0Mask)
}

const (
	RegisterIntflagFieldEmpty1Shift = 3
	RegisterIntflagFieldEmpty1Mask  = 0x8
)

// GetEmpty1 Data Buffer 1 Empty
func (r *RegisterIntflagType) GetEmpty1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldEmpty1Mask) != 0
}

// ClearEmpty1 Data Buffer 1 Empty
//
// ClearEmpty1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearEmpty1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldEmpty1Mask)
}

const (
	RegisterIntflagFieldResrdy0Shift = 4
	RegisterIntflagFieldResrdy0Mask  = 0x10
)

// GetResrdy0 Result 0 Ready
func (r *RegisterIntflagType) GetResrdy0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldResrdy0Mask) != 0
}

// ClearResrdy0 Result 0 Ready
//
// ClearResrdy0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearResrdy0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldResrdy0Mask)
}

const (
	RegisterIntflagFieldResrdy1Shift = 5
	RegisterIntflagFieldResrdy1Mask  = 0x20
)

// GetResrdy1 Result 1 Ready
func (r *RegisterIntflagType) GetResrdy1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldResrdy1Mask) != 0
}

// ClearResrdy1 Result 1 Ready
//
// ClearResrdy1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearResrdy1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldResrdy1Mask)
}

const (
	RegisterIntflagFieldOverrun0Shift = 6
	RegisterIntflagFieldOverrun0Mask  = 0x40
)

// GetOverrun0 Result 0 Overrun
func (r *RegisterIntflagType) GetOverrun0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldOverrun0Mask) != 0
}

// ClearOverrun0 Result 0 Overrun
//
// ClearOverrun0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOverrun0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldOverrun0Mask)
}

const (
	RegisterIntflagFieldOverrun1Shift = 7
	RegisterIntflagFieldOverrun1Mask  = 0x80
)

// GetOverrun1 Result 1 Overrun
func (r *RegisterIntflagType) GetOverrun1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldOverrun1Mask) != 0
}

// ClearOverrun1 Result 1 Overrun
//
// ClearOverrun1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOverrun1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldOverrun1Mask)
}

// RegisterStatusType Status
type RegisterStatusType uint8

func (r *RegisterStatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldReady0Shift = 0
	RegisterStatusFieldReady0Mask  = 0x1
)

// GetReady0 DAC 0 Startup Ready
func (r *RegisterStatusType) GetReady0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldReady0Mask) != 0
}

const (
	RegisterStatusFieldReady1Shift = 1
	RegisterStatusFieldReady1Mask  = 0x2
)

// GetReady1 DAC 1 Startup Ready
func (r *RegisterStatusType) GetReady1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldReady1Mask) != 0
}

const (
	RegisterStatusFieldEoc0Shift = 2
	RegisterStatusFieldEoc0Mask  = 0x4
)

// GetEoc0 DAC 0 End of Conversion
func (r *RegisterStatusType) GetEoc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldEoc0Mask) != 0
}

const (
	RegisterStatusFieldEoc1Shift = 3
	RegisterStatusFieldEoc1Mask  = 0x8
)

// GetEoc1 DAC 1 End of Conversion
func (r *RegisterStatusType) GetEoc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldEoc1Mask) != 0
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

// GetSwrst Software Reset
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable DAC Enable Status
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldData0Shift = 2
	RegisterSyncbusyFieldData0Mask  = 0x4
)

// GetData0 Data DAC 0
func (r *RegisterSyncbusyType) GetData0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldData0Mask) != 0
}

const (
	RegisterSyncbusyFieldData1Shift = 3
	RegisterSyncbusyFieldData1Mask  = 0x8
)

// GetData1 Data DAC 1
func (r *RegisterSyncbusyType) GetData1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldData1Mask) != 0
}

const (
	RegisterSyncbusyFieldDatabuf0Shift = 4
	RegisterSyncbusyFieldDatabuf0Mask  = 0x10
)

// GetDatabuf0 Data Buffer DAC 0
func (r *RegisterSyncbusyType) GetDatabuf0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldDatabuf0Mask) != 0
}

const (
	RegisterSyncbusyFieldDatabuf1Shift = 5
	RegisterSyncbusyFieldDatabuf1Mask  = 0x20
)

// GetDatabuf1 Data Buffer DAC 1
func (r *RegisterSyncbusyType) GetDatabuf1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldDatabuf1Mask) != 0
}

// RegisterDacctrlType DAC n Control
type RegisterDacctrlType uint16

func (r *RegisterDacctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDacctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDacctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDacctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDacctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDacctrlFieldLeftadjShift = 0
	RegisterDacctrlFieldLeftadjMask  = 0x1
)

// GetLeftadj Left Adjusted Data
func (r *RegisterDacctrlType) GetLeftadj() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDacctrlFieldLeftadjMask) != 0
}

// SetLeftadj Left Adjusted Data
func (r *RegisterDacctrlType) SetLeftadj(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDacctrlFieldLeftadjMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDacctrlFieldLeftadjMask)
	}
}

const (
	RegisterDacctrlFieldEnableShift = 1
	RegisterDacctrlFieldEnableMask  = 0x2
)

// GetEnable Enable DAC0
func (r *RegisterDacctrlType) GetEnable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDacctrlFieldEnableMask) != 0
}

// SetEnable Enable DAC0
func (r *RegisterDacctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDacctrlFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDacctrlFieldEnableMask)
	}
}

type RegisterDacctrlFieldCctrlEnumType uint8

const (
	// RegisterDacctrlFieldCctrlEnumCc100k 100kSPS
	RegisterDacctrlFieldCctrlEnumCc100k RegisterDacctrlFieldCctrlEnumType = 0x0

	// RegisterDacctrlFieldCctrlEnumCc1m 500kSPS
	RegisterDacctrlFieldCctrlEnumCc1m RegisterDacctrlFieldCctrlEnumType = 0x1

	// RegisterDacctrlFieldCctrlEnumCc12m 1MSPS
	RegisterDacctrlFieldCctrlEnumCc12m RegisterDacctrlFieldCctrlEnumType = 0x2

	RegisterDacctrlFieldCctrlShift = 2
	RegisterDacctrlFieldCctrlMask  = 0xc
)

// GetCctrl Current Control
func (r *RegisterDacctrlType) GetCctrl() RegisterDacctrlFieldCctrlEnumType {
	return RegisterDacctrlFieldCctrlEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDacctrlFieldCctrlMask) >> RegisterDacctrlFieldCctrlShift)
}

// SetCctrl Current Control
func (r *RegisterDacctrlType) SetCctrl(value RegisterDacctrlFieldCctrlEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDacctrlFieldCctrlMask)|(uint16(value)<<RegisterDacctrlFieldCctrlShift))
}

const (
	RegisterDacctrlFieldFextShift = 5
	RegisterDacctrlFieldFextMask  = 0x20
)

// GetFext Standalone Filter
func (r *RegisterDacctrlType) GetFext() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDacctrlFieldFextMask) != 0
}

// SetFext Standalone Filter
func (r *RegisterDacctrlType) SetFext(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDacctrlFieldFextMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDacctrlFieldFextMask)
	}
}

const (
	RegisterDacctrlFieldRunstdbyShift = 6
	RegisterDacctrlFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterDacctrlType) GetRunstdby() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDacctrlFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterDacctrlType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDacctrlFieldRunstdbyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDacctrlFieldRunstdbyMask)
	}
}

const (
	RegisterDacctrlFieldDitherShift = 7
	RegisterDacctrlFieldDitherMask  = 0x80
)

// GetDither Dithering Mode
func (r *RegisterDacctrlType) GetDither() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDacctrlFieldDitherMask) != 0
}

// SetDither Dithering Mode
func (r *RegisterDacctrlType) SetDither(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDacctrlFieldDitherMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDacctrlFieldDitherMask)
	}
}

type RegisterDacctrlFieldRefreshEnumType uint8

const (
	// RegisterDacctrlFieldRefreshEnumRefresh_0 Do not Refresh
	RegisterDacctrlFieldRefreshEnumRefresh_0 RegisterDacctrlFieldRefreshEnumType = 0x0

	// RegisterDacctrlFieldRefreshEnumRefresh_1 Refresh every 30 us
	RegisterDacctrlFieldRefreshEnumRefresh_1 RegisterDacctrlFieldRefreshEnumType = 0x1

	// RegisterDacctrlFieldRefreshEnumRefresh_2 Refresh every 60 us
	RegisterDacctrlFieldRefreshEnumRefresh_2 RegisterDacctrlFieldRefreshEnumType = 0x2

	// RegisterDacctrlFieldRefreshEnumRefresh_3 Refresh every 90 us
	RegisterDacctrlFieldRefreshEnumRefresh_3 RegisterDacctrlFieldRefreshEnumType = 0x3

	// RegisterDacctrlFieldRefreshEnumRefresh_4 Refresh every 120 us
	RegisterDacctrlFieldRefreshEnumRefresh_4 RegisterDacctrlFieldRefreshEnumType = 0x4

	// RegisterDacctrlFieldRefreshEnumRefresh_5 Refresh every 150 us
	RegisterDacctrlFieldRefreshEnumRefresh_5 RegisterDacctrlFieldRefreshEnumType = 0x5

	// RegisterDacctrlFieldRefreshEnumRefresh_6 Refresh every 180 us
	RegisterDacctrlFieldRefreshEnumRefresh_6 RegisterDacctrlFieldRefreshEnumType = 0x6

	// RegisterDacctrlFieldRefreshEnumRefresh_7 Refresh every 210 us
	RegisterDacctrlFieldRefreshEnumRefresh_7 RegisterDacctrlFieldRefreshEnumType = 0x7

	// RegisterDacctrlFieldRefreshEnumRefresh_8 Refresh every 240 us
	RegisterDacctrlFieldRefreshEnumRefresh_8 RegisterDacctrlFieldRefreshEnumType = 0x8

	// RegisterDacctrlFieldRefreshEnumRefresh_9 Refresh every 270 us
	RegisterDacctrlFieldRefreshEnumRefresh_9 RegisterDacctrlFieldRefreshEnumType = 0x9

	// RegisterDacctrlFieldRefreshEnumRefresh_10 Refresh every 300 us
	RegisterDacctrlFieldRefreshEnumRefresh_10 RegisterDacctrlFieldRefreshEnumType = 0xa

	// RegisterDacctrlFieldRefreshEnumRefresh_11 Refresh every 330 us
	RegisterDacctrlFieldRefreshEnumRefresh_11 RegisterDacctrlFieldRefreshEnumType = 0xb

	// RegisterDacctrlFieldRefreshEnumRefresh_12 Refresh every 360 us
	RegisterDacctrlFieldRefreshEnumRefresh_12 RegisterDacctrlFieldRefreshEnumType = 0xc

	// RegisterDacctrlFieldRefreshEnumRefresh_13 Refresh every 390 us
	RegisterDacctrlFieldRefreshEnumRefresh_13 RegisterDacctrlFieldRefreshEnumType = 0xd

	// RegisterDacctrlFieldRefreshEnumRefresh_14 Refresh every 420 us
	RegisterDacctrlFieldRefreshEnumRefresh_14 RegisterDacctrlFieldRefreshEnumType = 0xe

	// RegisterDacctrlFieldRefreshEnumRefresh_15 Refresh every 450 us
	RegisterDacctrlFieldRefreshEnumRefresh_15 RegisterDacctrlFieldRefreshEnumType = 0xf

	RegisterDacctrlFieldRefreshShift = 8
	RegisterDacctrlFieldRefreshMask  = 0xf00
)

// GetRefresh Refresh period
func (r *RegisterDacctrlType) GetRefresh() RegisterDacctrlFieldRefreshEnumType {
	return RegisterDacctrlFieldRefreshEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDacctrlFieldRefreshMask) >> RegisterDacctrlFieldRefreshShift)
}

// SetRefresh Refresh period
func (r *RegisterDacctrlType) SetRefresh(value RegisterDacctrlFieldRefreshEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDacctrlFieldRefreshMask)|(uint16(value)<<RegisterDacctrlFieldRefreshShift))
}

type RegisterDacctrlFieldOsrEnumType uint8

const (
	// RegisterDacctrlFieldOsrEnumOsr_1 No Over Sampling
	RegisterDacctrlFieldOsrEnumOsr_1 RegisterDacctrlFieldOsrEnumType = 0x0

	// RegisterDacctrlFieldOsrEnumOsr_2 2x Over Sampling Ratio
	RegisterDacctrlFieldOsrEnumOsr_2 RegisterDacctrlFieldOsrEnumType = 0x1

	// RegisterDacctrlFieldOsrEnumOsr_4 4x Over Sampling Ratio
	RegisterDacctrlFieldOsrEnumOsr_4 RegisterDacctrlFieldOsrEnumType = 0x2

	// RegisterDacctrlFieldOsrEnumOsr_8 8x Over Sampling Ratio
	RegisterDacctrlFieldOsrEnumOsr_8 RegisterDacctrlFieldOsrEnumType = 0x3

	// RegisterDacctrlFieldOsrEnumOsr_16 16x Over Sampling Ratio
	RegisterDacctrlFieldOsrEnumOsr_16 RegisterDacctrlFieldOsrEnumType = 0x4

	// RegisterDacctrlFieldOsrEnumOsr_32 32x Over Sampling Ratio
	RegisterDacctrlFieldOsrEnumOsr_32 RegisterDacctrlFieldOsrEnumType = 0x5

	RegisterDacctrlFieldOsrShift = 13
	RegisterDacctrlFieldOsrMask  = 0xe000
)

// GetOsr Sampling Rate
func (r *RegisterDacctrlType) GetOsr() RegisterDacctrlFieldOsrEnumType {
	return RegisterDacctrlFieldOsrEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDacctrlFieldOsrMask) >> RegisterDacctrlFieldOsrShift)
}

// SetOsr Sampling Rate
func (r *RegisterDacctrlType) SetOsr(value RegisterDacctrlFieldOsrEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDacctrlFieldOsrMask)|(uint16(value)<<RegisterDacctrlFieldOsrShift))
}

// RegisterDataType DAC n Data
type RegisterDataType uint16

func (r *RegisterDataType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDataType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDataType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDataType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDataType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDataFieldDataShift = 0
	RegisterDataFieldDataMask  = 0xffff
)

// SetData DAC0 Data
func (r *RegisterDataType) SetData(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDataFieldDataMask)|(uint16(value)<<RegisterDataFieldDataShift))
}

// RegisterDatabufType DAC n Data Buffer
type RegisterDatabufType uint16

func (r *RegisterDatabufType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDatabufType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDatabufType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDatabufType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDatabufType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDatabufFieldDatabufShift = 0
	RegisterDatabufFieldDatabufMask  = 0xffff
)

// SetDatabuf DAC0 Data Buffer
func (r *RegisterDatabufType) SetDatabuf(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDatabufFieldDatabufMask)|(uint16(value)<<RegisterDatabufFieldDatabufShift))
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

// RegisterResultType Filter Result
type RegisterResultType uint16

func (r *RegisterResultType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterResultType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterResultType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterResultType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterResultType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterResultFieldResultShift = 0
	RegisterResultFieldResultMask  = 0xffff
)

// GetResult Filter Result
func (r *RegisterResultType) GetResult() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterResultFieldResultMask) >> RegisterResultFieldResultShift)
}
