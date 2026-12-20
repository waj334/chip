//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package eic

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Eic = (*_eic)(unsafe.Pointer(uintptr(0x40001800)))
)

type _eic struct {
	Ctrl     RegisterCtrlType
	Status   RegisterStatusType
	Nmictrl  RegisterNmictrlType
	Nmiflag  RegisterNmiflagType
	Evctrl   RegisterEvctrlType
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Wakeup   RegisterWakeupType
	Config   [2]RegisterConfigType
}

// RegisterCtrlType Control
type RegisterCtrlType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)&^mask)
	r.WaitWrite()
}

func (r *RegisterCtrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSwrstShift = 0
	RegisterCtrlFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetSwrst() {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|RegisterCtrlFieldSwrstMask)
	r.WaitWrite()
}

const (
	RegisterCtrlFieldEnableShift = 1
	RegisterCtrlFieldEnableMask  = 0x2
)

// GetEnable Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldEnableMask) != 0
}

// SetEnable Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), RegisterCtrlFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), 0)
		r.WaitWrite()
	}
}

// RegisterCtrlValue is a whole value of the CTRL register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlType) LoadValue() RegisterCtrlValue {
	return RegisterCtrlValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlType) StoreValue(v RegisterCtrlValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetSwrst returns the SWRST field of v.
func (v RegisterCtrlValue) GetSwrst() bool {
	return v&RegisterCtrlFieldSwrstMask != 0
}

// WithSwrst returns v with the SWRST field set to value.
func (v RegisterCtrlValue) WithSwrst(value bool) RegisterCtrlValue {
	if value {
		return v | RegisterCtrlFieldSwrstMask
	}
	return v &^ RegisterCtrlFieldSwrstMask
}

// GetEnable returns the ENABLE field of v.
func (v RegisterCtrlValue) GetEnable() bool {
	return v&RegisterCtrlFieldEnableMask != 0
}

// WithEnable returns v with the ENABLE field set to value.
func (v RegisterCtrlValue) WithEnable(value bool) RegisterCtrlValue {
	if value {
		return v | RegisterCtrlFieldEnableMask
	}
	return v &^ RegisterCtrlFieldEnableMask
}

// WriteComplete reports whether the last write to the register has
// completed: STATUS.SYNCBUSY is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlType) WriteComplete() bool {
	return volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), 1)))&0x80 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (STATUS.SYNCBUSY is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlType) WaitWrite() {
	for !(volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), 1)))&0x80 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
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
	RegisterStatusFieldSyncbusyShift = 7
	RegisterStatusFieldSyncbusyMask  = 0x80
)

// GetSyncbusy Synchronization Busy
func (r *RegisterStatusType) GetSyncbusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldSyncbusyMask) != 0
}

// RegisterNmictrlType Non-Maskable Interrupt Control
type RegisterNmictrlType uint8

func (r *RegisterNmictrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterNmictrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterNmictrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterNmictrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterNmictrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterNmictrlFieldNmisenseEnumType uint8

const (
	// RegisterNmictrlFieldNmisenseEnumNone No detection
	RegisterNmictrlFieldNmisenseEnumNone RegisterNmictrlFieldNmisenseEnumType = 0x0

	// RegisterNmictrlFieldNmisenseEnumRise Rising-edge detection
	RegisterNmictrlFieldNmisenseEnumRise RegisterNmictrlFieldNmisenseEnumType = 0x1

	// RegisterNmictrlFieldNmisenseEnumFall Falling-edge detection
	RegisterNmictrlFieldNmisenseEnumFall RegisterNmictrlFieldNmisenseEnumType = 0x2

	// RegisterNmictrlFieldNmisenseEnumBoth Both-edges detection
	RegisterNmictrlFieldNmisenseEnumBoth RegisterNmictrlFieldNmisenseEnumType = 0x3

	// RegisterNmictrlFieldNmisenseEnumHigh High-level detection
	RegisterNmictrlFieldNmisenseEnumHigh RegisterNmictrlFieldNmisenseEnumType = 0x4

	// RegisterNmictrlFieldNmisenseEnumLow Low-level detection
	RegisterNmictrlFieldNmisenseEnumLow RegisterNmictrlFieldNmisenseEnumType = 0x5

	RegisterNmictrlFieldNmisenseShift = 0
	RegisterNmictrlFieldNmisenseMask  = 0x7
)

// GetNmisense Non-Maskable Interrupt Sense
func (r *RegisterNmictrlType) GetNmisense() RegisterNmictrlFieldNmisenseEnumType {
	return RegisterNmictrlFieldNmisenseEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterNmictrlFieldNmisenseMask) >> RegisterNmictrlFieldNmisenseShift)
}

// SetNmisense Non-Maskable Interrupt Sense
func (r *RegisterNmictrlType) SetNmisense(value RegisterNmictrlFieldNmisenseEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterNmictrlFieldNmisenseMask)|(uint8(value)<<RegisterNmictrlFieldNmisenseShift))
}

const (
	RegisterNmictrlFieldNmifiltenShift = 3
	RegisterNmictrlFieldNmifiltenMask  = 0x8
)

// GetNmifilten Non-Maskable Interrupt Filter Enable
func (r *RegisterNmictrlType) GetNmifilten() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterNmictrlFieldNmifiltenMask) != 0
}

// SetNmifilten Non-Maskable Interrupt Filter Enable
func (r *RegisterNmictrlType) SetNmifilten(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterNmictrlFieldNmifiltenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterNmictrlFieldNmifiltenMask)
	}
}

// RegisterNmiflagType Non-Maskable Interrupt Flag Status and Clear
type RegisterNmiflagType uint8

func (r *RegisterNmiflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterNmiflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNmiflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNmiflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterNmiflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterNmiflagFieldNmiShift = 0
	RegisterNmiflagFieldNmiMask  = 0x1
)

// GetNmi Non-Maskable Interrupt
func (r *RegisterNmiflagType) GetNmi() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterNmiflagFieldNmiMask) != 0
}

// ClearNmi Non-Maskable Interrupt
//
// ClearNmi clears the field, leaving the other action fields of the register as they are.
func (r *RegisterNmiflagType) ClearNmi() {
	volatile.StoreUint8((*uint8)(r), RegisterNmiflagFieldNmiMask)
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

const (
	RegisterEvctrlFieldExtinteo0Shift = 0
	RegisterEvctrlFieldExtinteo0Mask  = 0x1
)

// GetExtinteo0 External Interrupt 0 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo0Mask) != 0
}

// SetExtinteo0 External Interrupt 0 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo0Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo1Shift = 1
	RegisterEvctrlFieldExtinteo1Mask  = 0x2
)

// GetExtinteo1 External Interrupt 1 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo1Mask) != 0
}

// SetExtinteo1 External Interrupt 1 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo1Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo2Shift = 2
	RegisterEvctrlFieldExtinteo2Mask  = 0x4
)

// GetExtinteo2 External Interrupt 2 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo2Mask) != 0
}

// SetExtinteo2 External Interrupt 2 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo2Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo3Shift = 3
	RegisterEvctrlFieldExtinteo3Mask  = 0x8
)

// GetExtinteo3 External Interrupt 3 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo3Mask) != 0
}

// SetExtinteo3 External Interrupt 3 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo3Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo4Shift = 4
	RegisterEvctrlFieldExtinteo4Mask  = 0x10
)

// GetExtinteo4 External Interrupt 4 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo4Mask) != 0
}

// SetExtinteo4 External Interrupt 4 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo4Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo5Shift = 5
	RegisterEvctrlFieldExtinteo5Mask  = 0x20
)

// GetExtinteo5 External Interrupt 5 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo5Mask) != 0
}

// SetExtinteo5 External Interrupt 5 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo5Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo6Shift = 6
	RegisterEvctrlFieldExtinteo6Mask  = 0x40
)

// GetExtinteo6 External Interrupt 6 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo6Mask) != 0
}

// SetExtinteo6 External Interrupt 6 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo6Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo7Shift = 7
	RegisterEvctrlFieldExtinteo7Mask  = 0x80
)

// GetExtinteo7 External Interrupt 7 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo7Mask) != 0
}

// SetExtinteo7 External Interrupt 7 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo7Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo8Shift = 8
	RegisterEvctrlFieldExtinteo8Mask  = 0x100
)

// GetExtinteo8 External Interrupt 8 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo8Mask) != 0
}

// SetExtinteo8 External Interrupt 8 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo8Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo9Shift = 9
	RegisterEvctrlFieldExtinteo9Mask  = 0x200
)

// GetExtinteo9 External Interrupt 9 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo9Mask) != 0
}

// SetExtinteo9 External Interrupt 9 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo9Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo10Shift = 10
	RegisterEvctrlFieldExtinteo10Mask  = 0x400
)

// GetExtinteo10 External Interrupt 10 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo10Mask) != 0
}

// SetExtinteo10 External Interrupt 10 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo10Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo11Shift = 11
	RegisterEvctrlFieldExtinteo11Mask  = 0x800
)

// GetExtinteo11 External Interrupt 11 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo11Mask) != 0
}

// SetExtinteo11 External Interrupt 11 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo11Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo12Shift = 12
	RegisterEvctrlFieldExtinteo12Mask  = 0x1000
)

// GetExtinteo12 External Interrupt 12 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo12Mask) != 0
}

// SetExtinteo12 External Interrupt 12 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo12Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo13Shift = 13
	RegisterEvctrlFieldExtinteo13Mask  = 0x2000
)

// GetExtinteo13 External Interrupt 13 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo13Mask) != 0
}

// SetExtinteo13 External Interrupt 13 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo13Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo14Shift = 14
	RegisterEvctrlFieldExtinteo14Mask  = 0x4000
)

// GetExtinteo14 External Interrupt 14 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo14Mask) != 0
}

// SetExtinteo14 External Interrupt 14 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo14(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo14Mask)
	}
}

const (
	RegisterEvctrlFieldExtinteo15Shift = 15
	RegisterEvctrlFieldExtinteo15Mask  = 0x8000
)

// GetExtinteo15 External Interrupt 15 Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteo15Mask) != 0
}

// SetExtinteo15 External Interrupt 15 Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo15(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldExtinteo15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteo15Mask)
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
	RegisterIntenclrFieldExtint0Shift = 0
	RegisterIntenclrFieldExtint0Mask  = 0x1
)

// GetExtint0 External Interrupt 0 Enable
func (r *RegisterIntenclrType) GetExtint0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint0Mask) != 0
}

// ClearExtint0 External Interrupt 0 Enable
//
// ClearExtint0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint0Mask)
}

const (
	RegisterIntenclrFieldExtint1Shift = 1
	RegisterIntenclrFieldExtint1Mask  = 0x2
)

// GetExtint1 External Interrupt 1 Enable
func (r *RegisterIntenclrType) GetExtint1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint1Mask) != 0
}

// ClearExtint1 External Interrupt 1 Enable
//
// ClearExtint1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint1Mask)
}

const (
	RegisterIntenclrFieldExtint2Shift = 2
	RegisterIntenclrFieldExtint2Mask  = 0x4
)

// GetExtint2 External Interrupt 2 Enable
func (r *RegisterIntenclrType) GetExtint2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint2Mask) != 0
}

// ClearExtint2 External Interrupt 2 Enable
//
// ClearExtint2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint2Mask)
}

const (
	RegisterIntenclrFieldExtint3Shift = 3
	RegisterIntenclrFieldExtint3Mask  = 0x8
)

// GetExtint3 External Interrupt 3 Enable
func (r *RegisterIntenclrType) GetExtint3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint3Mask) != 0
}

// ClearExtint3 External Interrupt 3 Enable
//
// ClearExtint3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint3Mask)
}

const (
	RegisterIntenclrFieldExtint4Shift = 4
	RegisterIntenclrFieldExtint4Mask  = 0x10
)

// GetExtint4 External Interrupt 4 Enable
func (r *RegisterIntenclrType) GetExtint4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint4Mask) != 0
}

// ClearExtint4 External Interrupt 4 Enable
//
// ClearExtint4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint4Mask)
}

const (
	RegisterIntenclrFieldExtint5Shift = 5
	RegisterIntenclrFieldExtint5Mask  = 0x20
)

// GetExtint5 External Interrupt 5 Enable
func (r *RegisterIntenclrType) GetExtint5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint5Mask) != 0
}

// ClearExtint5 External Interrupt 5 Enable
//
// ClearExtint5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint5() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint5Mask)
}

const (
	RegisterIntenclrFieldExtint6Shift = 6
	RegisterIntenclrFieldExtint6Mask  = 0x40
)

// GetExtint6 External Interrupt 6 Enable
func (r *RegisterIntenclrType) GetExtint6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint6Mask) != 0
}

// ClearExtint6 External Interrupt 6 Enable
//
// ClearExtint6 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint6() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint6Mask)
}

const (
	RegisterIntenclrFieldExtint7Shift = 7
	RegisterIntenclrFieldExtint7Mask  = 0x80
)

// GetExtint7 External Interrupt 7 Enable
func (r *RegisterIntenclrType) GetExtint7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint7Mask) != 0
}

// ClearExtint7 External Interrupt 7 Enable
//
// ClearExtint7 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint7() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint7Mask)
}

const (
	RegisterIntenclrFieldExtint8Shift = 8
	RegisterIntenclrFieldExtint8Mask  = 0x100
)

// GetExtint8 External Interrupt 8 Enable
func (r *RegisterIntenclrType) GetExtint8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint8Mask) != 0
}

// ClearExtint8 External Interrupt 8 Enable
//
// ClearExtint8 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint8() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint8Mask)
}

const (
	RegisterIntenclrFieldExtint9Shift = 9
	RegisterIntenclrFieldExtint9Mask  = 0x200
)

// GetExtint9 External Interrupt 9 Enable
func (r *RegisterIntenclrType) GetExtint9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint9Mask) != 0
}

// ClearExtint9 External Interrupt 9 Enable
//
// ClearExtint9 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint9() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint9Mask)
}

const (
	RegisterIntenclrFieldExtint10Shift = 10
	RegisterIntenclrFieldExtint10Mask  = 0x400
)

// GetExtint10 External Interrupt 10 Enable
func (r *RegisterIntenclrType) GetExtint10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint10Mask) != 0
}

// ClearExtint10 External Interrupt 10 Enable
//
// ClearExtint10 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint10() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint10Mask)
}

const (
	RegisterIntenclrFieldExtint11Shift = 11
	RegisterIntenclrFieldExtint11Mask  = 0x800
)

// GetExtint11 External Interrupt 11 Enable
func (r *RegisterIntenclrType) GetExtint11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint11Mask) != 0
}

// ClearExtint11 External Interrupt 11 Enable
//
// ClearExtint11 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint11() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint11Mask)
}

const (
	RegisterIntenclrFieldExtint12Shift = 12
	RegisterIntenclrFieldExtint12Mask  = 0x1000
)

// GetExtint12 External Interrupt 12 Enable
func (r *RegisterIntenclrType) GetExtint12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint12Mask) != 0
}

// ClearExtint12 External Interrupt 12 Enable
//
// ClearExtint12 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint12() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint12Mask)
}

const (
	RegisterIntenclrFieldExtint13Shift = 13
	RegisterIntenclrFieldExtint13Mask  = 0x2000
)

// GetExtint13 External Interrupt 13 Enable
func (r *RegisterIntenclrType) GetExtint13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint13Mask) != 0
}

// ClearExtint13 External Interrupt 13 Enable
//
// ClearExtint13 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint13() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint13Mask)
}

const (
	RegisterIntenclrFieldExtint14Shift = 14
	RegisterIntenclrFieldExtint14Mask  = 0x4000
)

// GetExtint14 External Interrupt 14 Enable
func (r *RegisterIntenclrType) GetExtint14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint14Mask) != 0
}

// ClearExtint14 External Interrupt 14 Enable
//
// ClearExtint14 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint14() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint14Mask)
}

const (
	RegisterIntenclrFieldExtint15Shift = 15
	RegisterIntenclrFieldExtint15Mask  = 0x8000
)

// GetExtint15 External Interrupt 15 Enable
func (r *RegisterIntenclrType) GetExtint15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtint15Mask) != 0
}

// ClearExtint15 External Interrupt 15 Enable
//
// ClearExtint15 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint15() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldExtint15Mask)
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
	RegisterIntensetFieldExtint0Shift = 0
	RegisterIntensetFieldExtint0Mask  = 0x1
)

// GetExtint0 External Interrupt 0 Enable
func (r *RegisterIntensetType) GetExtint0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint0Mask) != 0
}

// SetExtint0 External Interrupt 0 Enable
//
// SetExtint0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint0Mask)
}

const (
	RegisterIntensetFieldExtint1Shift = 1
	RegisterIntensetFieldExtint1Mask  = 0x2
)

// GetExtint1 External Interrupt 1 Enable
func (r *RegisterIntensetType) GetExtint1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint1Mask) != 0
}

// SetExtint1 External Interrupt 1 Enable
//
// SetExtint1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint1Mask)
}

const (
	RegisterIntensetFieldExtint2Shift = 2
	RegisterIntensetFieldExtint2Mask  = 0x4
)

// GetExtint2 External Interrupt 2 Enable
func (r *RegisterIntensetType) GetExtint2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint2Mask) != 0
}

// SetExtint2 External Interrupt 2 Enable
//
// SetExtint2 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint2Mask)
}

const (
	RegisterIntensetFieldExtint3Shift = 3
	RegisterIntensetFieldExtint3Mask  = 0x8
)

// GetExtint3 External Interrupt 3 Enable
func (r *RegisterIntensetType) GetExtint3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint3Mask) != 0
}

// SetExtint3 External Interrupt 3 Enable
//
// SetExtint3 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint3Mask)
}

const (
	RegisterIntensetFieldExtint4Shift = 4
	RegisterIntensetFieldExtint4Mask  = 0x10
)

// GetExtint4 External Interrupt 4 Enable
func (r *RegisterIntensetType) GetExtint4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint4Mask) != 0
}

// SetExtint4 External Interrupt 4 Enable
//
// SetExtint4 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint4Mask)
}

const (
	RegisterIntensetFieldExtint5Shift = 5
	RegisterIntensetFieldExtint5Mask  = 0x20
)

// GetExtint5 External Interrupt 5 Enable
func (r *RegisterIntensetType) GetExtint5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint5Mask) != 0
}

// SetExtint5 External Interrupt 5 Enable
//
// SetExtint5 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint5() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint5Mask)
}

const (
	RegisterIntensetFieldExtint6Shift = 6
	RegisterIntensetFieldExtint6Mask  = 0x40
)

// GetExtint6 External Interrupt 6 Enable
func (r *RegisterIntensetType) GetExtint6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint6Mask) != 0
}

// SetExtint6 External Interrupt 6 Enable
//
// SetExtint6 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint6() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint6Mask)
}

const (
	RegisterIntensetFieldExtint7Shift = 7
	RegisterIntensetFieldExtint7Mask  = 0x80
)

// GetExtint7 External Interrupt 7 Enable
func (r *RegisterIntensetType) GetExtint7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint7Mask) != 0
}

// SetExtint7 External Interrupt 7 Enable
//
// SetExtint7 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint7() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint7Mask)
}

const (
	RegisterIntensetFieldExtint8Shift = 8
	RegisterIntensetFieldExtint8Mask  = 0x100
)

// GetExtint8 External Interrupt 8 Enable
func (r *RegisterIntensetType) GetExtint8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint8Mask) != 0
}

// SetExtint8 External Interrupt 8 Enable
//
// SetExtint8 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint8() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint8Mask)
}

const (
	RegisterIntensetFieldExtint9Shift = 9
	RegisterIntensetFieldExtint9Mask  = 0x200
)

// GetExtint9 External Interrupt 9 Enable
func (r *RegisterIntensetType) GetExtint9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint9Mask) != 0
}

// SetExtint9 External Interrupt 9 Enable
//
// SetExtint9 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint9() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint9Mask)
}

const (
	RegisterIntensetFieldExtint10Shift = 10
	RegisterIntensetFieldExtint10Mask  = 0x400
)

// GetExtint10 External Interrupt 10 Enable
func (r *RegisterIntensetType) GetExtint10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint10Mask) != 0
}

// SetExtint10 External Interrupt 10 Enable
//
// SetExtint10 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint10() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint10Mask)
}

const (
	RegisterIntensetFieldExtint11Shift = 11
	RegisterIntensetFieldExtint11Mask  = 0x800
)

// GetExtint11 External Interrupt 11 Enable
func (r *RegisterIntensetType) GetExtint11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint11Mask) != 0
}

// SetExtint11 External Interrupt 11 Enable
//
// SetExtint11 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint11() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint11Mask)
}

const (
	RegisterIntensetFieldExtint12Shift = 12
	RegisterIntensetFieldExtint12Mask  = 0x1000
)

// GetExtint12 External Interrupt 12 Enable
func (r *RegisterIntensetType) GetExtint12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint12Mask) != 0
}

// SetExtint12 External Interrupt 12 Enable
//
// SetExtint12 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint12() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint12Mask)
}

const (
	RegisterIntensetFieldExtint13Shift = 13
	RegisterIntensetFieldExtint13Mask  = 0x2000
)

// GetExtint13 External Interrupt 13 Enable
func (r *RegisterIntensetType) GetExtint13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint13Mask) != 0
}

// SetExtint13 External Interrupt 13 Enable
//
// SetExtint13 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint13() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint13Mask)
}

const (
	RegisterIntensetFieldExtint14Shift = 14
	RegisterIntensetFieldExtint14Mask  = 0x4000
)

// GetExtint14 External Interrupt 14 Enable
func (r *RegisterIntensetType) GetExtint14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint14Mask) != 0
}

// SetExtint14 External Interrupt 14 Enable
//
// SetExtint14 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint14() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint14Mask)
}

const (
	RegisterIntensetFieldExtint15Shift = 15
	RegisterIntensetFieldExtint15Mask  = 0x8000
)

// GetExtint15 External Interrupt 15 Enable
func (r *RegisterIntensetType) GetExtint15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtint15Mask) != 0
}

// SetExtint15 External Interrupt 15 Enable
//
// SetExtint15 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint15() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldExtint15Mask)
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
	RegisterIntflagFieldExtint0Shift = 0
	RegisterIntflagFieldExtint0Mask  = 0x1
)

// GetExtint0 External Interrupt 0
func (r *RegisterIntflagType) GetExtint0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint0Mask) != 0
}

// ClearExtint0 External Interrupt 0
//
// ClearExtint0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint0Mask)
}

const (
	RegisterIntflagFieldExtint1Shift = 1
	RegisterIntflagFieldExtint1Mask  = 0x2
)

// GetExtint1 External Interrupt 1
func (r *RegisterIntflagType) GetExtint1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint1Mask) != 0
}

// ClearExtint1 External Interrupt 1
//
// ClearExtint1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint1Mask)
}

const (
	RegisterIntflagFieldExtint2Shift = 2
	RegisterIntflagFieldExtint2Mask  = 0x4
)

// GetExtint2 External Interrupt 2
func (r *RegisterIntflagType) GetExtint2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint2Mask) != 0
}

// ClearExtint2 External Interrupt 2
//
// ClearExtint2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint2Mask)
}

const (
	RegisterIntflagFieldExtint3Shift = 3
	RegisterIntflagFieldExtint3Mask  = 0x8
)

// GetExtint3 External Interrupt 3
func (r *RegisterIntflagType) GetExtint3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint3Mask) != 0
}

// ClearExtint3 External Interrupt 3
//
// ClearExtint3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint3Mask)
}

const (
	RegisterIntflagFieldExtint4Shift = 4
	RegisterIntflagFieldExtint4Mask  = 0x10
)

// GetExtint4 External Interrupt 4
func (r *RegisterIntflagType) GetExtint4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint4Mask) != 0
}

// ClearExtint4 External Interrupt 4
//
// ClearExtint4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint4Mask)
}

const (
	RegisterIntflagFieldExtint5Shift = 5
	RegisterIntflagFieldExtint5Mask  = 0x20
)

// GetExtint5 External Interrupt 5
func (r *RegisterIntflagType) GetExtint5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint5Mask) != 0
}

// ClearExtint5 External Interrupt 5
//
// ClearExtint5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint5() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint5Mask)
}

const (
	RegisterIntflagFieldExtint6Shift = 6
	RegisterIntflagFieldExtint6Mask  = 0x40
)

// GetExtint6 External Interrupt 6
func (r *RegisterIntflagType) GetExtint6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint6Mask) != 0
}

// ClearExtint6 External Interrupt 6
//
// ClearExtint6 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint6() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint6Mask)
}

const (
	RegisterIntflagFieldExtint7Shift = 7
	RegisterIntflagFieldExtint7Mask  = 0x80
)

// GetExtint7 External Interrupt 7
func (r *RegisterIntflagType) GetExtint7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint7Mask) != 0
}

// ClearExtint7 External Interrupt 7
//
// ClearExtint7 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint7() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint7Mask)
}

const (
	RegisterIntflagFieldExtint8Shift = 8
	RegisterIntflagFieldExtint8Mask  = 0x100
)

// GetExtint8 External Interrupt 8
func (r *RegisterIntflagType) GetExtint8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint8Mask) != 0
}

// ClearExtint8 External Interrupt 8
//
// ClearExtint8 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint8() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint8Mask)
}

const (
	RegisterIntflagFieldExtint9Shift = 9
	RegisterIntflagFieldExtint9Mask  = 0x200
)

// GetExtint9 External Interrupt 9
func (r *RegisterIntflagType) GetExtint9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint9Mask) != 0
}

// ClearExtint9 External Interrupt 9
//
// ClearExtint9 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint9() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint9Mask)
}

const (
	RegisterIntflagFieldExtint10Shift = 10
	RegisterIntflagFieldExtint10Mask  = 0x400
)

// GetExtint10 External Interrupt 10
func (r *RegisterIntflagType) GetExtint10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint10Mask) != 0
}

// ClearExtint10 External Interrupt 10
//
// ClearExtint10 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint10() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint10Mask)
}

const (
	RegisterIntflagFieldExtint11Shift = 11
	RegisterIntflagFieldExtint11Mask  = 0x800
)

// GetExtint11 External Interrupt 11
func (r *RegisterIntflagType) GetExtint11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint11Mask) != 0
}

// ClearExtint11 External Interrupt 11
//
// ClearExtint11 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint11() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint11Mask)
}

const (
	RegisterIntflagFieldExtint12Shift = 12
	RegisterIntflagFieldExtint12Mask  = 0x1000
)

// GetExtint12 External Interrupt 12
func (r *RegisterIntflagType) GetExtint12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint12Mask) != 0
}

// ClearExtint12 External Interrupt 12
//
// ClearExtint12 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint12() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint12Mask)
}

const (
	RegisterIntflagFieldExtint13Shift = 13
	RegisterIntflagFieldExtint13Mask  = 0x2000
)

// GetExtint13 External Interrupt 13
func (r *RegisterIntflagType) GetExtint13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint13Mask) != 0
}

// ClearExtint13 External Interrupt 13
//
// ClearExtint13 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint13() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint13Mask)
}

const (
	RegisterIntflagFieldExtint14Shift = 14
	RegisterIntflagFieldExtint14Mask  = 0x4000
)

// GetExtint14 External Interrupt 14
func (r *RegisterIntflagType) GetExtint14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint14Mask) != 0
}

// ClearExtint14 External Interrupt 14
//
// ClearExtint14 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint14() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint14Mask)
}

const (
	RegisterIntflagFieldExtint15Shift = 15
	RegisterIntflagFieldExtint15Mask  = 0x8000
)

// GetExtint15 External Interrupt 15
func (r *RegisterIntflagType) GetExtint15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtint15Mask) != 0
}

// ClearExtint15 External Interrupt 15
//
// ClearExtint15 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint15() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldExtint15Mask)
}

// RegisterWakeupType Wake-Up Enable
type RegisterWakeupType uint32

func (r *RegisterWakeupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWakeupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWakeupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWakeupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWakeupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWakeupFieldWakeupen0Shift = 0
	RegisterWakeupFieldWakeupen0Mask  = 0x1
)

// GetWakeupen0 External Interrupt 0 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen0Mask) != 0
}

// SetWakeupen0 External Interrupt 0 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen0Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen1Shift = 1
	RegisterWakeupFieldWakeupen1Mask  = 0x2
)

// GetWakeupen1 External Interrupt 1 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen1Mask) != 0
}

// SetWakeupen1 External Interrupt 1 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen1Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen2Shift = 2
	RegisterWakeupFieldWakeupen2Mask  = 0x4
)

// GetWakeupen2 External Interrupt 2 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen2Mask) != 0
}

// SetWakeupen2 External Interrupt 2 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen2Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen3Shift = 3
	RegisterWakeupFieldWakeupen3Mask  = 0x8
)

// GetWakeupen3 External Interrupt 3 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen3Mask) != 0
}

// SetWakeupen3 External Interrupt 3 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen3Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen4Shift = 4
	RegisterWakeupFieldWakeupen4Mask  = 0x10
)

// GetWakeupen4 External Interrupt 4 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen4Mask) != 0
}

// SetWakeupen4 External Interrupt 4 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen4Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen5Shift = 5
	RegisterWakeupFieldWakeupen5Mask  = 0x20
)

// GetWakeupen5 External Interrupt 5 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen5Mask) != 0
}

// SetWakeupen5 External Interrupt 5 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen5Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen6Shift = 6
	RegisterWakeupFieldWakeupen6Mask  = 0x40
)

// GetWakeupen6 External Interrupt 6 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen6Mask) != 0
}

// SetWakeupen6 External Interrupt 6 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen6Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen7Shift = 7
	RegisterWakeupFieldWakeupen7Mask  = 0x80
)

// GetWakeupen7 External Interrupt 7 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen7Mask) != 0
}

// SetWakeupen7 External Interrupt 7 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen7Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen8Shift = 8
	RegisterWakeupFieldWakeupen8Mask  = 0x100
)

// GetWakeupen8 External Interrupt 8 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen8Mask) != 0
}

// SetWakeupen8 External Interrupt 8 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen8Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen9Shift = 9
	RegisterWakeupFieldWakeupen9Mask  = 0x200
)

// GetWakeupen9 External Interrupt 9 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen9Mask) != 0
}

// SetWakeupen9 External Interrupt 9 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen9Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen10Shift = 10
	RegisterWakeupFieldWakeupen10Mask  = 0x400
)

// GetWakeupen10 External Interrupt 10 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen10Mask) != 0
}

// SetWakeupen10 External Interrupt 10 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen10Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen11Shift = 11
	RegisterWakeupFieldWakeupen11Mask  = 0x800
)

// GetWakeupen11 External Interrupt 11 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen11Mask) != 0
}

// SetWakeupen11 External Interrupt 11 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen11Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen12Shift = 12
	RegisterWakeupFieldWakeupen12Mask  = 0x1000
)

// GetWakeupen12 External Interrupt 12 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen12Mask) != 0
}

// SetWakeupen12 External Interrupt 12 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen12Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen13Shift = 13
	RegisterWakeupFieldWakeupen13Mask  = 0x2000
)

// GetWakeupen13 External Interrupt 13 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen13Mask) != 0
}

// SetWakeupen13 External Interrupt 13 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen13Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen14Shift = 14
	RegisterWakeupFieldWakeupen14Mask  = 0x4000
)

// GetWakeupen14 External Interrupt 14 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen14Mask) != 0
}

// SetWakeupen14 External Interrupt 14 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen14(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen14Mask)
	}
}

const (
	RegisterWakeupFieldWakeupen15Shift = 15
	RegisterWakeupFieldWakeupen15Mask  = 0x8000
)

// GetWakeupen15 External Interrupt 15 Wake-up Enable
func (r *RegisterWakeupType) GetWakeupen15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupFieldWakeupen15Mask) != 0
}

// SetWakeupen15 External Interrupt 15 Wake-up Enable
func (r *RegisterWakeupType) SetWakeupen15(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupFieldWakeupen15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupFieldWakeupen15Mask)
	}
}

// RegisterConfigType Configuration n
type RegisterConfigType uint32

func (r *RegisterConfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterConfigFieldSense0EnumType uint8

const (
	// RegisterConfigFieldSense0EnumNone No detection
	RegisterConfigFieldSense0EnumNone RegisterConfigFieldSense0EnumType = 0x0

	// RegisterConfigFieldSense0EnumRise Rising-edge detection
	RegisterConfigFieldSense0EnumRise RegisterConfigFieldSense0EnumType = 0x1

	// RegisterConfigFieldSense0EnumFall Falling-edge detection
	RegisterConfigFieldSense0EnumFall RegisterConfigFieldSense0EnumType = 0x2

	// RegisterConfigFieldSense0EnumBoth Both-edges detection
	RegisterConfigFieldSense0EnumBoth RegisterConfigFieldSense0EnumType = 0x3

	// RegisterConfigFieldSense0EnumHigh High-level detection
	RegisterConfigFieldSense0EnumHigh RegisterConfigFieldSense0EnumType = 0x4

	// RegisterConfigFieldSense0EnumLow Low-level detection
	RegisterConfigFieldSense0EnumLow RegisterConfigFieldSense0EnumType = 0x5

	RegisterConfigFieldSense0Shift = 0
	RegisterConfigFieldSense0Mask  = 0x7
)

// GetSense0 Input Sense 0 Configuration
func (r *RegisterConfigType) GetSense0() RegisterConfigFieldSense0EnumType {
	return RegisterConfigFieldSense0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense0Mask) >> RegisterConfigFieldSense0Shift)
}

// SetSense0 Input Sense 0 Configuration
func (r *RegisterConfigType) SetSense0(value RegisterConfigFieldSense0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense0Mask)|(uint32(value)<<RegisterConfigFieldSense0Shift))
}

const (
	RegisterConfigFieldFilten0Shift = 3
	RegisterConfigFieldFilten0Mask  = 0x8
)

// GetFilten0 Filter 0 Enable
func (r *RegisterConfigType) GetFilten0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten0Mask) != 0
}

// SetFilten0 Filter 0 Enable
func (r *RegisterConfigType) SetFilten0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldFilten0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldFilten0Mask)
	}
}

type RegisterConfigFieldSense1EnumType uint8

const (
	// RegisterConfigFieldSense1EnumNone No detection
	RegisterConfigFieldSense1EnumNone RegisterConfigFieldSense1EnumType = 0x0

	// RegisterConfigFieldSense1EnumRise Rising edge detection
	RegisterConfigFieldSense1EnumRise RegisterConfigFieldSense1EnumType = 0x1

	// RegisterConfigFieldSense1EnumFall Falling edge detection
	RegisterConfigFieldSense1EnumFall RegisterConfigFieldSense1EnumType = 0x2

	// RegisterConfigFieldSense1EnumBoth Both edges detection
	RegisterConfigFieldSense1EnumBoth RegisterConfigFieldSense1EnumType = 0x3

	// RegisterConfigFieldSense1EnumHigh High level detection
	RegisterConfigFieldSense1EnumHigh RegisterConfigFieldSense1EnumType = 0x4

	// RegisterConfigFieldSense1EnumLow Low level detection
	RegisterConfigFieldSense1EnumLow RegisterConfigFieldSense1EnumType = 0x5

	RegisterConfigFieldSense1Shift = 4
	RegisterConfigFieldSense1Mask  = 0x70
)

// GetSense1 Input Sense 1 Configuration
func (r *RegisterConfigType) GetSense1() RegisterConfigFieldSense1EnumType {
	return RegisterConfigFieldSense1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense1Mask) >> RegisterConfigFieldSense1Shift)
}

// SetSense1 Input Sense 1 Configuration
func (r *RegisterConfigType) SetSense1(value RegisterConfigFieldSense1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense1Mask)|(uint32(value)<<RegisterConfigFieldSense1Shift))
}

const (
	RegisterConfigFieldFilten1Shift = 7
	RegisterConfigFieldFilten1Mask  = 0x80
)

// GetFilten1 Filter 1 Enable
func (r *RegisterConfigType) GetFilten1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten1Mask) != 0
}

// SetFilten1 Filter 1 Enable
func (r *RegisterConfigType) SetFilten1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldFilten1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldFilten1Mask)
	}
}

type RegisterConfigFieldSense2EnumType uint8

const (
	// RegisterConfigFieldSense2EnumNone No detection
	RegisterConfigFieldSense2EnumNone RegisterConfigFieldSense2EnumType = 0x0

	// RegisterConfigFieldSense2EnumRise Rising edge detection
	RegisterConfigFieldSense2EnumRise RegisterConfigFieldSense2EnumType = 0x1

	// RegisterConfigFieldSense2EnumFall Falling edge detection
	RegisterConfigFieldSense2EnumFall RegisterConfigFieldSense2EnumType = 0x2

	// RegisterConfigFieldSense2EnumBoth Both edges detection
	RegisterConfigFieldSense2EnumBoth RegisterConfigFieldSense2EnumType = 0x3

	// RegisterConfigFieldSense2EnumHigh High level detection
	RegisterConfigFieldSense2EnumHigh RegisterConfigFieldSense2EnumType = 0x4

	// RegisterConfigFieldSense2EnumLow Low level detection
	RegisterConfigFieldSense2EnumLow RegisterConfigFieldSense2EnumType = 0x5

	RegisterConfigFieldSense2Shift = 8
	RegisterConfigFieldSense2Mask  = 0x700
)

// GetSense2 Input Sense 2 Configuration
func (r *RegisterConfigType) GetSense2() RegisterConfigFieldSense2EnumType {
	return RegisterConfigFieldSense2EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense2Mask) >> RegisterConfigFieldSense2Shift)
}

// SetSense2 Input Sense 2 Configuration
func (r *RegisterConfigType) SetSense2(value RegisterConfigFieldSense2EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense2Mask)|(uint32(value)<<RegisterConfigFieldSense2Shift))
}

const (
	RegisterConfigFieldFilten2Shift = 11
	RegisterConfigFieldFilten2Mask  = 0x800
)

// GetFilten2 Filter 2 Enable
func (r *RegisterConfigType) GetFilten2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten2Mask) != 0
}

// SetFilten2 Filter 2 Enable
func (r *RegisterConfigType) SetFilten2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldFilten2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldFilten2Mask)
	}
}

type RegisterConfigFieldSense3EnumType uint8

const (
	// RegisterConfigFieldSense3EnumNone No detection
	RegisterConfigFieldSense3EnumNone RegisterConfigFieldSense3EnumType = 0x0

	// RegisterConfigFieldSense3EnumRise Rising edge detection
	RegisterConfigFieldSense3EnumRise RegisterConfigFieldSense3EnumType = 0x1

	// RegisterConfigFieldSense3EnumFall Falling edge detection
	RegisterConfigFieldSense3EnumFall RegisterConfigFieldSense3EnumType = 0x2

	// RegisterConfigFieldSense3EnumBoth Both edges detection
	RegisterConfigFieldSense3EnumBoth RegisterConfigFieldSense3EnumType = 0x3

	// RegisterConfigFieldSense3EnumHigh High level detection
	RegisterConfigFieldSense3EnumHigh RegisterConfigFieldSense3EnumType = 0x4

	// RegisterConfigFieldSense3EnumLow Low level detection
	RegisterConfigFieldSense3EnumLow RegisterConfigFieldSense3EnumType = 0x5

	RegisterConfigFieldSense3Shift = 12
	RegisterConfigFieldSense3Mask  = 0x7000
)

// GetSense3 Input Sense 3 Configuration
func (r *RegisterConfigType) GetSense3() RegisterConfigFieldSense3EnumType {
	return RegisterConfigFieldSense3EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense3Mask) >> RegisterConfigFieldSense3Shift)
}

// SetSense3 Input Sense 3 Configuration
func (r *RegisterConfigType) SetSense3(value RegisterConfigFieldSense3EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense3Mask)|(uint32(value)<<RegisterConfigFieldSense3Shift))
}

const (
	RegisterConfigFieldFilten3Shift = 15
	RegisterConfigFieldFilten3Mask  = 0x8000
)

// GetFilten3 Filter 3 Enable
func (r *RegisterConfigType) GetFilten3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten3Mask) != 0
}

// SetFilten3 Filter 3 Enable
func (r *RegisterConfigType) SetFilten3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldFilten3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldFilten3Mask)
	}
}

type RegisterConfigFieldSense4EnumType uint8

const (
	// RegisterConfigFieldSense4EnumNone No detection
	RegisterConfigFieldSense4EnumNone RegisterConfigFieldSense4EnumType = 0x0

	// RegisterConfigFieldSense4EnumRise Rising edge detection
	RegisterConfigFieldSense4EnumRise RegisterConfigFieldSense4EnumType = 0x1

	// RegisterConfigFieldSense4EnumFall Falling edge detection
	RegisterConfigFieldSense4EnumFall RegisterConfigFieldSense4EnumType = 0x2

	// RegisterConfigFieldSense4EnumBoth Both edges detection
	RegisterConfigFieldSense4EnumBoth RegisterConfigFieldSense4EnumType = 0x3

	// RegisterConfigFieldSense4EnumHigh High level detection
	RegisterConfigFieldSense4EnumHigh RegisterConfigFieldSense4EnumType = 0x4

	// RegisterConfigFieldSense4EnumLow Low level detection
	RegisterConfigFieldSense4EnumLow RegisterConfigFieldSense4EnumType = 0x5

	RegisterConfigFieldSense4Shift = 16
	RegisterConfigFieldSense4Mask  = 0x70000
)

// GetSense4 Input Sense 4 Configuration
func (r *RegisterConfigType) GetSense4() RegisterConfigFieldSense4EnumType {
	return RegisterConfigFieldSense4EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense4Mask) >> RegisterConfigFieldSense4Shift)
}

// SetSense4 Input Sense 4 Configuration
func (r *RegisterConfigType) SetSense4(value RegisterConfigFieldSense4EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense4Mask)|(uint32(value)<<RegisterConfigFieldSense4Shift))
}

const (
	RegisterConfigFieldFilten4Shift = 19
	RegisterConfigFieldFilten4Mask  = 0x80000
)

// GetFilten4 Filter 4 Enable
func (r *RegisterConfigType) GetFilten4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten4Mask) != 0
}

// SetFilten4 Filter 4 Enable
func (r *RegisterConfigType) SetFilten4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldFilten4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldFilten4Mask)
	}
}

type RegisterConfigFieldSense5EnumType uint8

const (
	// RegisterConfigFieldSense5EnumNone No detection
	RegisterConfigFieldSense5EnumNone RegisterConfigFieldSense5EnumType = 0x0

	// RegisterConfigFieldSense5EnumRise Rising edge detection
	RegisterConfigFieldSense5EnumRise RegisterConfigFieldSense5EnumType = 0x1

	// RegisterConfigFieldSense5EnumFall Falling edge detection
	RegisterConfigFieldSense5EnumFall RegisterConfigFieldSense5EnumType = 0x2

	// RegisterConfigFieldSense5EnumBoth Both edges detection
	RegisterConfigFieldSense5EnumBoth RegisterConfigFieldSense5EnumType = 0x3

	// RegisterConfigFieldSense5EnumHigh High level detection
	RegisterConfigFieldSense5EnumHigh RegisterConfigFieldSense5EnumType = 0x4

	// RegisterConfigFieldSense5EnumLow Low level detection
	RegisterConfigFieldSense5EnumLow RegisterConfigFieldSense5EnumType = 0x5

	RegisterConfigFieldSense5Shift = 20
	RegisterConfigFieldSense5Mask  = 0x700000
)

// GetSense5 Input Sense 5 Configuration
func (r *RegisterConfigType) GetSense5() RegisterConfigFieldSense5EnumType {
	return RegisterConfigFieldSense5EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense5Mask) >> RegisterConfigFieldSense5Shift)
}

// SetSense5 Input Sense 5 Configuration
func (r *RegisterConfigType) SetSense5(value RegisterConfigFieldSense5EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense5Mask)|(uint32(value)<<RegisterConfigFieldSense5Shift))
}

const (
	RegisterConfigFieldFilten5Shift = 23
	RegisterConfigFieldFilten5Mask  = 0x800000
)

// GetFilten5 Filter 5 Enable
func (r *RegisterConfigType) GetFilten5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten5Mask) != 0
}

// SetFilten5 Filter 5 Enable
func (r *RegisterConfigType) SetFilten5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldFilten5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldFilten5Mask)
	}
}

type RegisterConfigFieldSense6EnumType uint8

const (
	// RegisterConfigFieldSense6EnumNone No detection
	RegisterConfigFieldSense6EnumNone RegisterConfigFieldSense6EnumType = 0x0

	// RegisterConfigFieldSense6EnumRise Rising edge detection
	RegisterConfigFieldSense6EnumRise RegisterConfigFieldSense6EnumType = 0x1

	// RegisterConfigFieldSense6EnumFall Falling edge detection
	RegisterConfigFieldSense6EnumFall RegisterConfigFieldSense6EnumType = 0x2

	// RegisterConfigFieldSense6EnumBoth Both edges detection
	RegisterConfigFieldSense6EnumBoth RegisterConfigFieldSense6EnumType = 0x3

	// RegisterConfigFieldSense6EnumHigh High level detection
	RegisterConfigFieldSense6EnumHigh RegisterConfigFieldSense6EnumType = 0x4

	// RegisterConfigFieldSense6EnumLow Low level detection
	RegisterConfigFieldSense6EnumLow RegisterConfigFieldSense6EnumType = 0x5

	RegisterConfigFieldSense6Shift = 24
	RegisterConfigFieldSense6Mask  = 0x7000000
)

// GetSense6 Input Sense 6 Configuration
func (r *RegisterConfigType) GetSense6() RegisterConfigFieldSense6EnumType {
	return RegisterConfigFieldSense6EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense6Mask) >> RegisterConfigFieldSense6Shift)
}

// SetSense6 Input Sense 6 Configuration
func (r *RegisterConfigType) SetSense6(value RegisterConfigFieldSense6EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense6Mask)|(uint32(value)<<RegisterConfigFieldSense6Shift))
}

const (
	RegisterConfigFieldFilten6Shift = 27
	RegisterConfigFieldFilten6Mask  = 0x8000000
)

// GetFilten6 Filter 6 Enable
func (r *RegisterConfigType) GetFilten6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten6Mask) != 0
}

// SetFilten6 Filter 6 Enable
func (r *RegisterConfigType) SetFilten6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldFilten6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldFilten6Mask)
	}
}

type RegisterConfigFieldSense7EnumType uint8

const (
	// RegisterConfigFieldSense7EnumNone No detection
	RegisterConfigFieldSense7EnumNone RegisterConfigFieldSense7EnumType = 0x0

	// RegisterConfigFieldSense7EnumRise Rising edge detection
	RegisterConfigFieldSense7EnumRise RegisterConfigFieldSense7EnumType = 0x1

	// RegisterConfigFieldSense7EnumFall Falling edge detection
	RegisterConfigFieldSense7EnumFall RegisterConfigFieldSense7EnumType = 0x2

	// RegisterConfigFieldSense7EnumBoth Both edges detection
	RegisterConfigFieldSense7EnumBoth RegisterConfigFieldSense7EnumType = 0x3

	// RegisterConfigFieldSense7EnumHigh High level detection
	RegisterConfigFieldSense7EnumHigh RegisterConfigFieldSense7EnumType = 0x4

	// RegisterConfigFieldSense7EnumLow Low level detection
	RegisterConfigFieldSense7EnumLow RegisterConfigFieldSense7EnumType = 0x5

	RegisterConfigFieldSense7Shift = 28
	RegisterConfigFieldSense7Mask  = 0x70000000
)

// GetSense7 Input Sense 7 Configuration
func (r *RegisterConfigType) GetSense7() RegisterConfigFieldSense7EnumType {
	return RegisterConfigFieldSense7EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense7Mask) >> RegisterConfigFieldSense7Shift)
}

// SetSense7 Input Sense 7 Configuration
func (r *RegisterConfigType) SetSense7(value RegisterConfigFieldSense7EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense7Mask)|(uint32(value)<<RegisterConfigFieldSense7Shift))
}

const (
	RegisterConfigFieldFilten7Shift = 31
	RegisterConfigFieldFilten7Mask  = 0x80000000
)

// GetFilten7 Filter 7 Enable
func (r *RegisterConfigType) GetFilten7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten7Mask) != 0
}

// SetFilten7 Filter 7 Enable
func (r *RegisterConfigType) SetFilten7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldFilten7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldFilten7Mask)
	}
}
