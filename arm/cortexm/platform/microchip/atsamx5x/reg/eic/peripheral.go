//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package eic

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Eic = (*_eic)(unsafe.Pointer(uintptr(0x40002800)))
)

type _eic struct {
	Ctrla      RegisterCtrlaType
	Nmictrl    RegisterNmictrlType
	Nmiflag    RegisterNmiflagType
	Syncbusy   RegisterSyncbusyType
	Evctrl     RegisterEvctrlType
	Intenclr   RegisterIntenclrType
	Intenset   RegisterIntensetType
	Intflag    RegisterIntflagType
	Asynch     RegisterAsynchType
	Config     [2]RegisterConfigType
	_          [12]byte
	Debouncen  RegisterDebouncenType
	Dprescaler RegisterDprescalerType
	Pinstate   RegisterPinstateType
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x12)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x12)&^mask)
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x12)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x10)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x10)&^RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldCkselEnumType bool

const (
	// RegisterCtrlaFieldCkselEnumClk_gclk Clocked by GCLK
	RegisterCtrlaFieldCkselEnumClk_gclk RegisterCtrlaFieldCkselEnumType = false

	// RegisterCtrlaFieldCkselEnumClk_ulp32k Clocked by ULP32K
	RegisterCtrlaFieldCkselEnumClk_ulp32k RegisterCtrlaFieldCkselEnumType = true

	RegisterCtrlaFieldCkselShift = 4
	RegisterCtrlaFieldCkselMask  = 0x10
)

// GetCksel Clock Selection
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCksel() RegisterCtrlaFieldCkselEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldCkselMask) != 0
}

// SetCksel Clock Selection
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCksel(value RegisterCtrlaFieldCkselEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|RegisterCtrlaFieldCkselMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)&^RegisterCtrlaFieldCkselMask)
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

// GetCksel returns the CKSEL field of v.
func (v RegisterCtrlaValue) GetCksel() RegisterCtrlaFieldCkselEnumType {
	return RegisterCtrlaFieldCkselEnumType(v&RegisterCtrlaFieldCkselMask != 0)
}

// WithCksel returns v with the CKSEL field set to value.
func (v RegisterCtrlaValue) WithCksel(value RegisterCtrlaFieldCkselEnumType) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCkselMask
	}
	return v &^ RegisterCtrlaFieldCkselMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{SWRST, ENABLE} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x3 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{SWRST, ENABLE} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 4)))&0x3 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlaType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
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

// GetNmisense Non-Maskable Interrupt Sense Configuration
func (r *RegisterNmictrlType) GetNmisense() RegisterNmictrlFieldNmisenseEnumType {
	return RegisterNmictrlFieldNmisenseEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterNmictrlFieldNmisenseMask) >> RegisterNmictrlFieldNmisenseShift)
}

// SetNmisense Non-Maskable Interrupt Sense Configuration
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

type RegisterNmictrlFieldNmiasynchEnumType bool

const (
	// RegisterNmictrlFieldNmiasynchEnumSync Edge detection is clock synchronously operated
	RegisterNmictrlFieldNmiasynchEnumSync RegisterNmictrlFieldNmiasynchEnumType = false

	// RegisterNmictrlFieldNmiasynchEnumAsync Edge detection is clock asynchronously operated
	RegisterNmictrlFieldNmiasynchEnumAsync RegisterNmictrlFieldNmiasynchEnumType = true

	RegisterNmictrlFieldNmiasynchShift = 4
	RegisterNmictrlFieldNmiasynchMask  = 0x10
)

// GetNmiasynch Asynchronous Edge Detection Mode
func (r *RegisterNmictrlType) GetNmiasynch() RegisterNmictrlFieldNmiasynchEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterNmictrlFieldNmiasynchMask) != 0
}

// SetNmiasynch Asynchronous Edge Detection Mode
func (r *RegisterNmictrlType) SetNmiasynch(value RegisterNmictrlFieldNmiasynchEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterNmictrlFieldNmiasynchMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterNmictrlFieldNmiasynchMask)
	}
}

// RegisterNmiflagType Non-Maskable Interrupt Flag Status and Clear
type RegisterNmiflagType uint16

func (r *RegisterNmiflagType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterNmiflagType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNmiflagType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNmiflagType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterNmiflagType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterNmiflagFieldNmiShift = 0
	RegisterNmiflagFieldNmiMask  = 0x1
)

// GetNmi Non-Maskable Interrupt
func (r *RegisterNmiflagType) GetNmi() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNmiflagFieldNmiMask) != 0
}

// ClearNmi Non-Maskable Interrupt
//
// ClearNmi clears the field, leaving the other action fields of the register as they are.
func (r *RegisterNmiflagType) ClearNmi() {
	volatile.StoreUint16((*uint16)(r), RegisterNmiflagFieldNmiMask)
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

// GetSwrst Software Reset Synchronization Busy Status
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable Enable Synchronization Busy Status
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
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
	RegisterEvctrlFieldExtinteoShift = 0
	RegisterEvctrlFieldExtinteoMask  = 0xffff
)

// GetExtinteo External Interrupt Event Output Enable
func (r *RegisterEvctrlType) GetExtinteo() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldExtinteoMask) >> RegisterEvctrlFieldExtinteoShift)
}

// SetExtinteo External Interrupt Event Output Enable
func (r *RegisterEvctrlType) SetExtinteo(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldExtinteoMask)|(uint32(value)<<RegisterEvctrlFieldExtinteoShift))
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
	RegisterIntenclrFieldExtintShift = 0
	RegisterIntenclrFieldExtintMask  = 0xffff
)

// GetExtint External Interrupt Enable
func (r *RegisterIntenclrType) GetExtint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldExtintMask) >> RegisterIntenclrFieldExtintShift)
}

// ClearExtint External Interrupt Enable
//
// ClearExtint clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearExtint(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterIntenclrFieldExtintShift) & RegisterIntenclrFieldExtintMask))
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
	RegisterIntensetFieldExtintShift = 0
	RegisterIntensetFieldExtintMask  = 0xffff
)

// GetExtint External Interrupt Enable
func (r *RegisterIntensetType) GetExtint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldExtintMask) >> RegisterIntensetFieldExtintShift)
}

// SetExtint External Interrupt Enable
//
// SetExtint sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterIntensetType) SetExtint(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterIntensetFieldExtintShift) & RegisterIntensetFieldExtintMask))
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
	RegisterIntflagFieldExtintShift = 0
	RegisterIntflagFieldExtintMask  = 0xffff
)

// GetExtint External Interrupt
func (r *RegisterIntflagType) GetExtint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldExtintMask) >> RegisterIntflagFieldExtintShift)
}

// ClearExtint External Interrupt
//
// ClearExtint clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearExtint(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterIntflagFieldExtintShift) & RegisterIntflagFieldExtintMask))
}

// RegisterAsynchType External Interrupt Asynchronous Mode
type RegisterAsynchType uint32

func (r *RegisterAsynchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAsynchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAsynchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAsynchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAsynchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterAsynchFieldAsynchEnumType uint16

const (
	// RegisterAsynchFieldAsynchEnumSync Edge detection is clock synchronously operated
	RegisterAsynchFieldAsynchEnumSync RegisterAsynchFieldAsynchEnumType = 0x0

	// RegisterAsynchFieldAsynchEnumAsync Edge detection is clock asynchronously operated
	RegisterAsynchFieldAsynchEnumAsync RegisterAsynchFieldAsynchEnumType = 0x1

	RegisterAsynchFieldAsynchShift = 0
	RegisterAsynchFieldAsynchMask  = 0xffff
)

// GetAsynch Asynchronous Edge Detection Mode
func (r *RegisterAsynchType) GetAsynch() RegisterAsynchFieldAsynchEnumType {
	return RegisterAsynchFieldAsynchEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAsynchFieldAsynchMask) >> RegisterAsynchFieldAsynchShift)
}

// SetAsynch Asynchronous Edge Detection Mode
func (r *RegisterAsynchType) SetAsynch(value RegisterAsynchFieldAsynchEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsynchFieldAsynchMask)|(uint32(value)<<RegisterAsynchFieldAsynchShift))
}

// RegisterConfigType External Interrupt Sense Configuration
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

	// RegisterConfigFieldSense0EnumRise Rising edge detection
	RegisterConfigFieldSense0EnumRise RegisterConfigFieldSense0EnumType = 0x1

	// RegisterConfigFieldSense0EnumFall Falling edge detection
	RegisterConfigFieldSense0EnumFall RegisterConfigFieldSense0EnumType = 0x2

	// RegisterConfigFieldSense0EnumBoth Both edges detection
	RegisterConfigFieldSense0EnumBoth RegisterConfigFieldSense0EnumType = 0x3

	// RegisterConfigFieldSense0EnumHigh High level detection
	RegisterConfigFieldSense0EnumHigh RegisterConfigFieldSense0EnumType = 0x4

	// RegisterConfigFieldSense0EnumLow Low level detection
	RegisterConfigFieldSense0EnumLow RegisterConfigFieldSense0EnumType = 0x5

	RegisterConfigFieldSense0Shift = 0
	RegisterConfigFieldSense0Mask  = 0x7
)

// GetSense0 Input Sense Configuration 0
func (r *RegisterConfigType) GetSense0() RegisterConfigFieldSense0EnumType {
	return RegisterConfigFieldSense0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense0Mask) >> RegisterConfigFieldSense0Shift)
}

// SetSense0 Input Sense Configuration 0
func (r *RegisterConfigType) SetSense0(value RegisterConfigFieldSense0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense0Mask)|(uint32(value)<<RegisterConfigFieldSense0Shift))
}

const (
	RegisterConfigFieldFilten0Shift = 3
	RegisterConfigFieldFilten0Mask  = 0x8
)

// GetFilten0 Filter Enable 0
func (r *RegisterConfigType) GetFilten0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten0Mask) != 0
}

// SetFilten0 Filter Enable 0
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

// GetSense1 Input Sense Configuration 1
func (r *RegisterConfigType) GetSense1() RegisterConfigFieldSense1EnumType {
	return RegisterConfigFieldSense1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense1Mask) >> RegisterConfigFieldSense1Shift)
}

// SetSense1 Input Sense Configuration 1
func (r *RegisterConfigType) SetSense1(value RegisterConfigFieldSense1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense1Mask)|(uint32(value)<<RegisterConfigFieldSense1Shift))
}

const (
	RegisterConfigFieldFilten1Shift = 7
	RegisterConfigFieldFilten1Mask  = 0x80
)

// GetFilten1 Filter Enable 1
func (r *RegisterConfigType) GetFilten1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten1Mask) != 0
}

// SetFilten1 Filter Enable 1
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

// GetSense2 Input Sense Configuration 2
func (r *RegisterConfigType) GetSense2() RegisterConfigFieldSense2EnumType {
	return RegisterConfigFieldSense2EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense2Mask) >> RegisterConfigFieldSense2Shift)
}

// SetSense2 Input Sense Configuration 2
func (r *RegisterConfigType) SetSense2(value RegisterConfigFieldSense2EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense2Mask)|(uint32(value)<<RegisterConfigFieldSense2Shift))
}

const (
	RegisterConfigFieldFilten2Shift = 11
	RegisterConfigFieldFilten2Mask  = 0x800
)

// GetFilten2 Filter Enable 2
func (r *RegisterConfigType) GetFilten2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten2Mask) != 0
}

// SetFilten2 Filter Enable 2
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

// GetSense3 Input Sense Configuration 3
func (r *RegisterConfigType) GetSense3() RegisterConfigFieldSense3EnumType {
	return RegisterConfigFieldSense3EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense3Mask) >> RegisterConfigFieldSense3Shift)
}

// SetSense3 Input Sense Configuration 3
func (r *RegisterConfigType) SetSense3(value RegisterConfigFieldSense3EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense3Mask)|(uint32(value)<<RegisterConfigFieldSense3Shift))
}

const (
	RegisterConfigFieldFilten3Shift = 15
	RegisterConfigFieldFilten3Mask  = 0x8000
)

// GetFilten3 Filter Enable 3
func (r *RegisterConfigType) GetFilten3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten3Mask) != 0
}

// SetFilten3 Filter Enable 3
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

// GetSense4 Input Sense Configuration 4
func (r *RegisterConfigType) GetSense4() RegisterConfigFieldSense4EnumType {
	return RegisterConfigFieldSense4EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense4Mask) >> RegisterConfigFieldSense4Shift)
}

// SetSense4 Input Sense Configuration 4
func (r *RegisterConfigType) SetSense4(value RegisterConfigFieldSense4EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense4Mask)|(uint32(value)<<RegisterConfigFieldSense4Shift))
}

const (
	RegisterConfigFieldFilten4Shift = 19
	RegisterConfigFieldFilten4Mask  = 0x80000
)

// GetFilten4 Filter Enable 4
func (r *RegisterConfigType) GetFilten4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten4Mask) != 0
}

// SetFilten4 Filter Enable 4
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

// GetSense5 Input Sense Configuration 5
func (r *RegisterConfigType) GetSense5() RegisterConfigFieldSense5EnumType {
	return RegisterConfigFieldSense5EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense5Mask) >> RegisterConfigFieldSense5Shift)
}

// SetSense5 Input Sense Configuration 5
func (r *RegisterConfigType) SetSense5(value RegisterConfigFieldSense5EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense5Mask)|(uint32(value)<<RegisterConfigFieldSense5Shift))
}

const (
	RegisterConfigFieldFilten5Shift = 23
	RegisterConfigFieldFilten5Mask  = 0x800000
)

// GetFilten5 Filter Enable 5
func (r *RegisterConfigType) GetFilten5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten5Mask) != 0
}

// SetFilten5 Filter Enable 5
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

// GetSense6 Input Sense Configuration 6
func (r *RegisterConfigType) GetSense6() RegisterConfigFieldSense6EnumType {
	return RegisterConfigFieldSense6EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense6Mask) >> RegisterConfigFieldSense6Shift)
}

// SetSense6 Input Sense Configuration 6
func (r *RegisterConfigType) SetSense6(value RegisterConfigFieldSense6EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense6Mask)|(uint32(value)<<RegisterConfigFieldSense6Shift))
}

const (
	RegisterConfigFieldFilten6Shift = 27
	RegisterConfigFieldFilten6Mask  = 0x8000000
)

// GetFilten6 Filter Enable 6
func (r *RegisterConfigType) GetFilten6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten6Mask) != 0
}

// SetFilten6 Filter Enable 6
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

// GetSense7 Input Sense Configuration 7
func (r *RegisterConfigType) GetSense7() RegisterConfigFieldSense7EnumType {
	return RegisterConfigFieldSense7EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSense7Mask) >> RegisterConfigFieldSense7Shift)
}

// SetSense7 Input Sense Configuration 7
func (r *RegisterConfigType) SetSense7(value RegisterConfigFieldSense7EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSense7Mask)|(uint32(value)<<RegisterConfigFieldSense7Shift))
}

const (
	RegisterConfigFieldFilten7Shift = 31
	RegisterConfigFieldFilten7Mask  = 0x80000000
)

// GetFilten7 Filter Enable 7
func (r *RegisterConfigType) GetFilten7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFilten7Mask) != 0
}

// SetFilten7 Filter Enable 7
func (r *RegisterConfigType) SetFilten7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldFilten7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldFilten7Mask)
	}
}

// RegisterDebouncenType Debouncer Enable
type RegisterDebouncenType uint32

func (r *RegisterDebouncenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebouncenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebouncenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebouncenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebouncenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebouncenFieldDebouncenShift = 0
	RegisterDebouncenFieldDebouncenMask  = 0xffff
)

// GetDebouncen Debouncer Enable
func (r *RegisterDebouncenType) GetDebouncen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDebouncenFieldDebouncenMask) >> RegisterDebouncenFieldDebouncenShift)
}

// SetDebouncen Debouncer Enable
func (r *RegisterDebouncenType) SetDebouncen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebouncenFieldDebouncenMask)|(uint32(value)<<RegisterDebouncenFieldDebouncenShift))
}

// RegisterDprescalerType Debouncer Prescaler
type RegisterDprescalerType uint32

func (r *RegisterDprescalerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDprescalerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDprescalerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDprescalerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDprescalerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDprescalerFieldPrescaler0EnumType uint8

const (
	// RegisterDprescalerFieldPrescaler0EnumDiv2 EIC clock divided by 2
	RegisterDprescalerFieldPrescaler0EnumDiv2 RegisterDprescalerFieldPrescaler0EnumType = 0x0

	// RegisterDprescalerFieldPrescaler0EnumDiv4 EIC clock divided by 4
	RegisterDprescalerFieldPrescaler0EnumDiv4 RegisterDprescalerFieldPrescaler0EnumType = 0x1

	// RegisterDprescalerFieldPrescaler0EnumDiv8 EIC clock divided by 8
	RegisterDprescalerFieldPrescaler0EnumDiv8 RegisterDprescalerFieldPrescaler0EnumType = 0x2

	// RegisterDprescalerFieldPrescaler0EnumDiv16 EIC clock divided by 16
	RegisterDprescalerFieldPrescaler0EnumDiv16 RegisterDprescalerFieldPrescaler0EnumType = 0x3

	// RegisterDprescalerFieldPrescaler0EnumDiv32 EIC clock divided by 32
	RegisterDprescalerFieldPrescaler0EnumDiv32 RegisterDprescalerFieldPrescaler0EnumType = 0x4

	// RegisterDprescalerFieldPrescaler0EnumDiv64 EIC clock divided by 64
	RegisterDprescalerFieldPrescaler0EnumDiv64 RegisterDprescalerFieldPrescaler0EnumType = 0x5

	// RegisterDprescalerFieldPrescaler0EnumDiv128 EIC clock divided by 128
	RegisterDprescalerFieldPrescaler0EnumDiv128 RegisterDprescalerFieldPrescaler0EnumType = 0x6

	// RegisterDprescalerFieldPrescaler0EnumDiv256 EIC clock divided by 256
	RegisterDprescalerFieldPrescaler0EnumDiv256 RegisterDprescalerFieldPrescaler0EnumType = 0x7

	RegisterDprescalerFieldPrescaler0Shift = 0
	RegisterDprescalerFieldPrescaler0Mask  = 0x7
)

// GetPrescaler0 Debouncer Prescaler
func (r *RegisterDprescalerType) GetPrescaler0() RegisterDprescalerFieldPrescaler0EnumType {
	return RegisterDprescalerFieldPrescaler0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDprescalerFieldPrescaler0Mask) >> RegisterDprescalerFieldPrescaler0Shift)
}

// SetPrescaler0 Debouncer Prescaler
func (r *RegisterDprescalerType) SetPrescaler0(value RegisterDprescalerFieldPrescaler0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDprescalerFieldPrescaler0Mask)|(uint32(value)<<RegisterDprescalerFieldPrescaler0Shift))
}

type RegisterDprescalerFieldStates0EnumType bool

const (
	// RegisterDprescalerFieldStates0EnumLfreq3 3 low frequency samples
	RegisterDprescalerFieldStates0EnumLfreq3 RegisterDprescalerFieldStates0EnumType = false

	// RegisterDprescalerFieldStates0EnumLfreq7 7 low frequency samples
	RegisterDprescalerFieldStates0EnumLfreq7 RegisterDprescalerFieldStates0EnumType = true

	RegisterDprescalerFieldStates0Shift = 3
	RegisterDprescalerFieldStates0Mask  = 0x8
)

// GetStates0 Debouncer number of states
func (r *RegisterDprescalerType) GetStates0() RegisterDprescalerFieldStates0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDprescalerFieldStates0Mask) != 0
}

// SetStates0 Debouncer number of states
func (r *RegisterDprescalerType) SetStates0(value RegisterDprescalerFieldStates0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDprescalerFieldStates0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDprescalerFieldStates0Mask)
	}
}

type RegisterDprescalerFieldPrescaler1EnumType uint8

const (
	// RegisterDprescalerFieldPrescaler1EnumDiv2 EIC clock divided by 2
	RegisterDprescalerFieldPrescaler1EnumDiv2 RegisterDprescalerFieldPrescaler1EnumType = 0x0

	// RegisterDprescalerFieldPrescaler1EnumDiv4 EIC clock divided by 4
	RegisterDprescalerFieldPrescaler1EnumDiv4 RegisterDprescalerFieldPrescaler1EnumType = 0x1

	// RegisterDprescalerFieldPrescaler1EnumDiv8 EIC clock divided by 8
	RegisterDprescalerFieldPrescaler1EnumDiv8 RegisterDprescalerFieldPrescaler1EnumType = 0x2

	// RegisterDprescalerFieldPrescaler1EnumDiv16 EIC clock divided by 16
	RegisterDprescalerFieldPrescaler1EnumDiv16 RegisterDprescalerFieldPrescaler1EnumType = 0x3

	// RegisterDprescalerFieldPrescaler1EnumDiv32 EIC clock divided by 32
	RegisterDprescalerFieldPrescaler1EnumDiv32 RegisterDprescalerFieldPrescaler1EnumType = 0x4

	// RegisterDprescalerFieldPrescaler1EnumDiv64 EIC clock divided by 64
	RegisterDprescalerFieldPrescaler1EnumDiv64 RegisterDprescalerFieldPrescaler1EnumType = 0x5

	// RegisterDprescalerFieldPrescaler1EnumDiv128 EIC clock divided by 128
	RegisterDprescalerFieldPrescaler1EnumDiv128 RegisterDprescalerFieldPrescaler1EnumType = 0x6

	// RegisterDprescalerFieldPrescaler1EnumDiv256 EIC clock divided by 256
	RegisterDprescalerFieldPrescaler1EnumDiv256 RegisterDprescalerFieldPrescaler1EnumType = 0x7

	RegisterDprescalerFieldPrescaler1Shift = 4
	RegisterDprescalerFieldPrescaler1Mask  = 0x70
)

// GetPrescaler1 Debouncer Prescaler
func (r *RegisterDprescalerType) GetPrescaler1() RegisterDprescalerFieldPrescaler1EnumType {
	return RegisterDprescalerFieldPrescaler1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDprescalerFieldPrescaler1Mask) >> RegisterDprescalerFieldPrescaler1Shift)
}

// SetPrescaler1 Debouncer Prescaler
func (r *RegisterDprescalerType) SetPrescaler1(value RegisterDprescalerFieldPrescaler1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDprescalerFieldPrescaler1Mask)|(uint32(value)<<RegisterDprescalerFieldPrescaler1Shift))
}

type RegisterDprescalerFieldStates1EnumType bool

const (
	// RegisterDprescalerFieldStates1EnumLfreq3 3 low frequency samples
	RegisterDprescalerFieldStates1EnumLfreq3 RegisterDprescalerFieldStates1EnumType = false

	// RegisterDprescalerFieldStates1EnumLfreq7 7 low frequency samples
	RegisterDprescalerFieldStates1EnumLfreq7 RegisterDprescalerFieldStates1EnumType = true

	RegisterDprescalerFieldStates1Shift = 7
	RegisterDprescalerFieldStates1Mask  = 0x80
)

// GetStates1 Debouncer number of states
func (r *RegisterDprescalerType) GetStates1() RegisterDprescalerFieldStates1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDprescalerFieldStates1Mask) != 0
}

// SetStates1 Debouncer number of states
func (r *RegisterDprescalerType) SetStates1(value RegisterDprescalerFieldStates1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDprescalerFieldStates1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDprescalerFieldStates1Mask)
	}
}

type RegisterDprescalerFieldTickonEnumType bool

const (
	// RegisterDprescalerFieldTickonEnumClk_gclk_eic Clocked by GCLK
	RegisterDprescalerFieldTickonEnumClk_gclk_eic RegisterDprescalerFieldTickonEnumType = false

	// RegisterDprescalerFieldTickonEnumClk_lfreq Clocked by Low Frequency Clock
	RegisterDprescalerFieldTickonEnumClk_lfreq RegisterDprescalerFieldTickonEnumType = true

	RegisterDprescalerFieldTickonShift = 16
	RegisterDprescalerFieldTickonMask  = 0x10000
)

// GetTickon Pin Sampler frequency selection
func (r *RegisterDprescalerType) GetTickon() RegisterDprescalerFieldTickonEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDprescalerFieldTickonMask) != 0
}

// SetTickon Pin Sampler frequency selection
func (r *RegisterDprescalerType) SetTickon(value RegisterDprescalerFieldTickonEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDprescalerFieldTickonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDprescalerFieldTickonMask)
	}
}

// RegisterPinstateType Pin State
type RegisterPinstateType uint32

func (r *RegisterPinstateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPinstateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPinstateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPinstateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPinstateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPinstateFieldPinstateShift = 0
	RegisterPinstateFieldPinstateMask  = 0xffff
)

// GetPinstate Pin State
func (r *RegisterPinstateType) GetPinstate() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPinstateFieldPinstateMask) >> RegisterPinstateFieldPinstateShift)
}
