//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package usb

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Usb = (*_usb)(unsafe.Pointer(uintptr(0x41005000)))
)

type _usb struct {
	Ctrla          RegisterCtrlaType
	_              [1]byte
	Syncbusy       RegisterSyncbusyType
	Qosctrl        RegisterQosctrlType
	_              [4]byte
	Ctrlb          RegisterCtrlbType
	Dadd           RegisterDaddType
	_              [1]byte
	Status         RegisterStatusType
	Fsmstatus      RegisterFsmstatusType
	_              [2]byte
	Fnum           RegisterFnumType
	_              [2]byte
	Intenclr       RegisterIntenclrType
	_              [2]byte
	Intenset       RegisterIntensetType
	_              [2]byte
	Intflag        RegisterIntflagType
	_              [2]byte
	Epintsmry      RegisterEpintsmryType
	_              [2]byte
	Descadd        RegisterDescaddType
	Padcal         RegisterPadcalType
	_              [214]byte
	Deviceendpoint [8]_subDeviceendpoint
}

type _subDeviceendpoint struct {
	Epcfg       RegisterEpcfgType
	_           [3]byte
	Epstatusclr RegisterEpstatusclrType
	Epstatusset RegisterEpstatussetType
	Epstatus    RegisterEpstatusType
	Epintflag   RegisterEpintflagType
	Epintenclr  RegisterEpintenclrType
	Epintenset  RegisterEpintensetType
	_           [22]byte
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x86)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x86)&^mask)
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x86)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x84)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x84)&^RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldRunstdbyShift = 2
	RegisterCtrlaFieldRunstdbyMask  = 0x4
)

// GetRunstdby Run in Standby Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x82)|RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x82)&^RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldModeEnumType bool

const (
	// RegisterCtrlaFieldModeEnumDevice USB Device mode
	RegisterCtrlaFieldModeEnumDevice RegisterCtrlaFieldModeEnumType = false

	// RegisterCtrlaFieldModeEnumHost USB Host mode
	RegisterCtrlaFieldModeEnumHost RegisterCtrlaFieldModeEnumType = true

	RegisterCtrlaFieldModeShift = 7
	RegisterCtrlaFieldModeMask  = 0x80
)

// GetMode Operating Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetMode() RegisterCtrlaFieldModeEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldModeMask) != 0
}

// SetMode Operating Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetMode(value RegisterCtrlaFieldModeEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)|RegisterCtrlaFieldModeMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)&^RegisterCtrlaFieldModeMask)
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

// GetMode returns the MODE field of v.
func (v RegisterCtrlaValue) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType(v&RegisterCtrlaFieldModeMask != 0)
}

// WithMode returns v with the MODE field set to value.
func (v RegisterCtrlaValue) WithMode(value RegisterCtrlaFieldModeEnumType) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldModeMask
	}
	return v &^ RegisterCtrlaFieldModeMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{SWRST, ENABLE} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), 2)))&0x3 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{SWRST, ENABLE} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), 2)))&0x3 == 0) {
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
type RegisterSyncbusyType uint8

func (r *RegisterSyncbusyType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterSyncbusyType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterSyncbusyType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterSyncbusyType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterSyncbusyType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterSyncbusyFieldSwrstShift = 0
	RegisterSyncbusyFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset Synchronization Busy
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable Enable Synchronization Busy
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

// RegisterQosctrlType USB Quality Of Service
type RegisterQosctrlType uint8

func (r *RegisterQosctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterQosctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterQosctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterQosctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterQosctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterQosctrlFieldCqosShift = 0
	RegisterQosctrlFieldCqosMask  = 0x3
)

// GetCqos Configuration Quality of Service
func (r *RegisterQosctrlType) GetCqos() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterQosctrlFieldCqosMask) >> RegisterQosctrlFieldCqosShift)
}

// SetCqos Configuration Quality of Service
func (r *RegisterQosctrlType) SetCqos(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterQosctrlFieldCqosMask)|(uint8(value)<<RegisterQosctrlFieldCqosShift))
}

const (
	RegisterQosctrlFieldDqosShift = 2
	RegisterQosctrlFieldDqosMask  = 0xc
)

// GetDqos Data Quality of Service
func (r *RegisterQosctrlType) GetDqos() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterQosctrlFieldDqosMask) >> RegisterQosctrlFieldDqosShift)
}

// SetDqos Data Quality of Service
func (r *RegisterQosctrlType) SetDqos(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterQosctrlFieldDqosMask)|(uint8(value)<<RegisterQosctrlFieldDqosShift))
}

// RegisterCtrlbType DEVICE Control B
type RegisterCtrlbType uint16

func (r *RegisterCtrlbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrlbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCtrlbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCtrlbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCtrlbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbFieldDetachShift = 0
	RegisterCtrlbFieldDetachMask  = 0x1
)

// GetDetach Detach
func (r *RegisterCtrlbType) GetDetach() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDetachMask) != 0
}

// SetDetach Detach
func (r *RegisterCtrlbType) SetDetach(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldDetachMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDetachMask)
	}
}

const (
	RegisterCtrlbFieldUprsmShift = 1
	RegisterCtrlbFieldUprsmMask  = 0x2
)

// GetUprsm Upstream Resume
func (r *RegisterCtrlbType) GetUprsm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldUprsmMask) != 0
}

// SetUprsm Upstream Resume
func (r *RegisterCtrlbType) SetUprsm(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldUprsmMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldUprsmMask)
	}
}

type RegisterCtrlbFieldSpdconfEnumType uint8

const (
	// RegisterCtrlbFieldSpdconfEnumFs Full-speed
	RegisterCtrlbFieldSpdconfEnumFs RegisterCtrlbFieldSpdconfEnumType = 0x0

	// RegisterCtrlbFieldSpdconfEnumLs Low-speed
	RegisterCtrlbFieldSpdconfEnumLs RegisterCtrlbFieldSpdconfEnumType = 0x1

	RegisterCtrlbFieldSpdconfShift = 2
	RegisterCtrlbFieldSpdconfMask  = 0xc
)

// GetSpdconf Speed Configuration
func (r *RegisterCtrlbType) GetSpdconf() RegisterCtrlbFieldSpdconfEnumType {
	return RegisterCtrlbFieldSpdconfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldSpdconfMask) >> RegisterCtrlbFieldSpdconfShift)
}

// SetSpdconf Speed Configuration
func (r *RegisterCtrlbType) SetSpdconf(value RegisterCtrlbFieldSpdconfEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldSpdconfMask)|(uint16(value)<<RegisterCtrlbFieldSpdconfShift))
}

const (
	RegisterCtrlbFieldNreplyShift = 4
	RegisterCtrlbFieldNreplyMask  = 0x10
)

// GetNreply No Reply
func (r *RegisterCtrlbType) GetNreply() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldNreplyMask) != 0
}

// SetNreply No Reply
func (r *RegisterCtrlbType) SetNreply(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldNreplyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldNreplyMask)
	}
}

const (
	RegisterCtrlbFieldTstjShift = 5
	RegisterCtrlbFieldTstjMask  = 0x20
)

// GetTstj Test mode J
func (r *RegisterCtrlbType) GetTstj() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldTstjMask) != 0
}

// SetTstj Test mode J
func (r *RegisterCtrlbType) SetTstj(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldTstjMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldTstjMask)
	}
}

const (
	RegisterCtrlbFieldTstkShift = 6
	RegisterCtrlbFieldTstkMask  = 0x40
)

// GetTstk Test mode K
func (r *RegisterCtrlbType) GetTstk() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldTstkMask) != 0
}

// SetTstk Test mode K
func (r *RegisterCtrlbType) SetTstk(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldTstkMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldTstkMask)
	}
}

const (
	RegisterCtrlbFieldTstpcktShift = 7
	RegisterCtrlbFieldTstpcktMask  = 0x80
)

// GetTstpckt Test packet mode
func (r *RegisterCtrlbType) GetTstpckt() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldTstpcktMask) != 0
}

// SetTstpckt Test packet mode
func (r *RegisterCtrlbType) SetTstpckt(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldTstpcktMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldTstpcktMask)
	}
}

const (
	RegisterCtrlbFieldOpmode2Shift = 8
	RegisterCtrlbFieldOpmode2Mask  = 0x100
)

// GetOpmode2 Specific Operational Mode
func (r *RegisterCtrlbType) GetOpmode2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldOpmode2Mask) != 0
}

// SetOpmode2 Specific Operational Mode
func (r *RegisterCtrlbType) SetOpmode2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldOpmode2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldOpmode2Mask)
	}
}

const (
	RegisterCtrlbFieldGnakShift = 9
	RegisterCtrlbFieldGnakMask  = 0x200
)

// GetGnak Global NAK
func (r *RegisterCtrlbType) GetGnak() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldGnakMask) != 0
}

// SetGnak Global NAK
func (r *RegisterCtrlbType) SetGnak(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldGnakMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldGnakMask)
	}
}

const (
	RegisterCtrlbFieldLpmhdskShift = 10
	RegisterCtrlbFieldLpmhdskMask  = 0xc00
)

// GetLpmhdsk Link Power Management Handshake
func (r *RegisterCtrlbType) GetLpmhdsk() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldLpmhdskMask) >> RegisterCtrlbFieldLpmhdskShift)
}

// SetLpmhdsk Link Power Management Handshake
func (r *RegisterCtrlbType) SetLpmhdsk(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldLpmhdskMask)|(uint16(value)<<RegisterCtrlbFieldLpmhdskShift))
}

// RegisterDaddType DEVICE Device Address
type RegisterDaddType uint8

func (r *RegisterDaddType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDaddType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDaddType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDaddType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDaddType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDaddFieldDaddShift = 0
	RegisterDaddFieldDaddMask  = 0x7f
)

// GetDadd Device Address
func (r *RegisterDaddType) GetDadd() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterDaddFieldDaddMask) >> RegisterDaddFieldDaddShift)
}

// SetDadd Device Address
func (r *RegisterDaddType) SetDadd(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterDaddFieldDaddMask)|(uint8(value)<<RegisterDaddFieldDaddShift))
}

const (
	RegisterDaddFieldAddenShift = 7
	RegisterDaddFieldAddenMask  = 0x80
)

// GetAdden Device Address Enable
func (r *RegisterDaddType) GetAdden() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDaddFieldAddenMask) != 0
}

// SetAdden Device Address Enable
func (r *RegisterDaddType) SetAdden(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDaddFieldAddenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDaddFieldAddenMask)
	}
}

// RegisterStatusType DEVICE Status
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
	RegisterStatusFieldSpeedShift = 2
	RegisterStatusFieldSpeedMask  = 0xc
)

// GetSpeed Speed Status
func (r *RegisterStatusType) GetSpeed() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldSpeedMask) >> RegisterStatusFieldSpeedShift)
}

const (
	RegisterStatusFieldLinestateShift = 6
	RegisterStatusFieldLinestateMask  = 0xc0
)

// GetLinestate USB Line State Status
func (r *RegisterStatusType) GetLinestate() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldLinestateMask) >> RegisterStatusFieldLinestateShift)
}

// RegisterFsmstatusType Finite State Machine Status
type RegisterFsmstatusType uint8

func (r *RegisterFsmstatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterFsmstatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterFsmstatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterFsmstatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterFsmstatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterFsmstatusFieldFsmstateShift = 0
	RegisterFsmstatusFieldFsmstateMask  = 0x7f
)

// GetFsmstate Fine State Machine Status
func (r *RegisterFsmstatusType) GetFsmstate() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterFsmstatusFieldFsmstateMask) >> RegisterFsmstatusFieldFsmstateShift)
}

// RegisterFnumType DEVICE Device Frame Number
type RegisterFnumType uint16

func (r *RegisterFnumType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFnumType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFnumType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFnumType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFnumType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterFnumFieldMfnumShift = 0
	RegisterFnumFieldMfnumMask  = 0x7
)

// GetMfnum Micro Frame Number
func (r *RegisterFnumType) GetMfnum() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFnumFieldMfnumMask) >> RegisterFnumFieldMfnumShift)
}

const (
	RegisterFnumFieldFnumShift = 3
	RegisterFnumFieldFnumMask  = 0x3ff8
)

// GetFnum Frame Number
func (r *RegisterFnumType) GetFnum() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterFnumFieldFnumMask) >> RegisterFnumFieldFnumShift)
}

const (
	RegisterFnumFieldFncerrShift = 15
	RegisterFnumFieldFncerrMask  = 0x8000
)

// GetFncerr Frame Number CRC Error
func (r *RegisterFnumType) GetFncerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterFnumFieldFncerrMask) != 0
}

// RegisterIntenclrType DEVICE Device Interrupt Enable Clear
type RegisterIntenclrType uint16

func (r *RegisterIntenclrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntenclrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldSuspendShift = 0
	RegisterIntenclrFieldSuspendMask  = 0x1
)

// GetSuspend Suspend Interrupt Disable
func (r *RegisterIntenclrType) GetSuspend() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldSuspendMask) != 0
}

// ClearSuspend Suspend Interrupt Disable
//
// ClearSuspend clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSuspend() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldSuspendMask)
}

const (
	RegisterIntenclrFieldSofShift = 2
	RegisterIntenclrFieldSofMask  = 0x4
)

// GetSof Start Of Frame Interrupt Disable
func (r *RegisterIntenclrType) GetSof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldSofMask) != 0
}

// ClearSof Start Of Frame Interrupt Disable
//
// ClearSof clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSof() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldSofMask)
}

const (
	RegisterIntenclrFieldEorstShift = 3
	RegisterIntenclrFieldEorstMask  = 0x8
)

// GetEorst End of Reset Interrupt Disable
func (r *RegisterIntenclrType) GetEorst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldEorstMask) != 0
}

// ClearEorst End of Reset Interrupt Disable
//
// ClearEorst clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEorst() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldEorstMask)
}

const (
	RegisterIntenclrFieldWakeupShift = 4
	RegisterIntenclrFieldWakeupMask  = 0x10
)

// GetWakeup Wake Up Interrupt Disable
func (r *RegisterIntenclrType) GetWakeup() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldWakeupMask) != 0
}

// ClearWakeup Wake Up Interrupt Disable
//
// ClearWakeup clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearWakeup() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldWakeupMask)
}

const (
	RegisterIntenclrFieldEorsmShift = 5
	RegisterIntenclrFieldEorsmMask  = 0x20
)

// GetEorsm End Of Resume Interrupt Disable
func (r *RegisterIntenclrType) GetEorsm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldEorsmMask) != 0
}

// ClearEorsm End Of Resume Interrupt Disable
//
// ClearEorsm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEorsm() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldEorsmMask)
}

const (
	RegisterIntenclrFieldUprsmShift = 6
	RegisterIntenclrFieldUprsmMask  = 0x40
)

// GetUprsm Upstream Resume Interrupt Disable
func (r *RegisterIntenclrType) GetUprsm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldUprsmMask) != 0
}

// ClearUprsm Upstream Resume Interrupt Disable
//
// ClearUprsm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearUprsm() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldUprsmMask)
}

const (
	RegisterIntenclrFieldRamacerShift = 7
	RegisterIntenclrFieldRamacerMask  = 0x80
)

// GetRamacer Ram Access Interrupt Disable
func (r *RegisterIntenclrType) GetRamacer() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldRamacerMask) != 0
}

// ClearRamacer Ram Access Interrupt Disable
//
// ClearRamacer clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearRamacer() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldRamacerMask)
}

const (
	RegisterIntenclrFieldLpmnyetShift = 8
	RegisterIntenclrFieldLpmnyetMask  = 0x100
)

// GetLpmnyet Link Power Management Not Yet Interrupt Disable
func (r *RegisterIntenclrType) GetLpmnyet() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldLpmnyetMask) != 0
}

// ClearLpmnyet Link Power Management Not Yet Interrupt Disable
//
// ClearLpmnyet clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearLpmnyet() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldLpmnyetMask)
}

const (
	RegisterIntenclrFieldLpmsuspShift = 9
	RegisterIntenclrFieldLpmsuspMask  = 0x200
)

// GetLpmsusp Link Power Management Suspend Interrupt Disable
func (r *RegisterIntenclrType) GetLpmsusp() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldLpmsuspMask) != 0
}

// ClearLpmsusp Link Power Management Suspend Interrupt Disable
//
// ClearLpmsusp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearLpmsusp() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldLpmsuspMask)
}

// RegisterIntensetType DEVICE Device Interrupt Enable Set
type RegisterIntensetType uint16

func (r *RegisterIntensetType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntensetType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldSuspendShift = 0
	RegisterIntensetFieldSuspendMask  = 0x1
)

// GetSuspend Suspend Interrupt Enable
func (r *RegisterIntensetType) GetSuspend() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldSuspendMask) != 0
}

// SetSuspend Suspend Interrupt Enable
//
// SetSuspend sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSuspend() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldSuspendMask)
}

const (
	RegisterIntensetFieldSofShift = 2
	RegisterIntensetFieldSofMask  = 0x4
)

// GetSof Start Of Frame Interrupt Enable
func (r *RegisterIntensetType) GetSof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldSofMask) != 0
}

// SetSof Start Of Frame Interrupt Enable
//
// SetSof sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSof() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldSofMask)
}

const (
	RegisterIntensetFieldEorstShift = 3
	RegisterIntensetFieldEorstMask  = 0x8
)

// GetEorst End of Reset Interrupt Enable
func (r *RegisterIntensetType) GetEorst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldEorstMask) != 0
}

// SetEorst End of Reset Interrupt Enable
//
// SetEorst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEorst() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldEorstMask)
}

const (
	RegisterIntensetFieldWakeupShift = 4
	RegisterIntensetFieldWakeupMask  = 0x10
)

// GetWakeup Wake Up Interrupt Enable
func (r *RegisterIntensetType) GetWakeup() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldWakeupMask) != 0
}

// SetWakeup Wake Up Interrupt Enable
//
// SetWakeup sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetWakeup() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldWakeupMask)
}

const (
	RegisterIntensetFieldEorsmShift = 5
	RegisterIntensetFieldEorsmMask  = 0x20
)

// GetEorsm End Of Resume Interrupt Enable
func (r *RegisterIntensetType) GetEorsm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldEorsmMask) != 0
}

// SetEorsm End Of Resume Interrupt Enable
//
// SetEorsm sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEorsm() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldEorsmMask)
}

const (
	RegisterIntensetFieldUprsmShift = 6
	RegisterIntensetFieldUprsmMask  = 0x40
)

// GetUprsm Upstream Resume Interrupt Enable
func (r *RegisterIntensetType) GetUprsm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldUprsmMask) != 0
}

// SetUprsm Upstream Resume Interrupt Enable
//
// SetUprsm sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetUprsm() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldUprsmMask)
}

const (
	RegisterIntensetFieldRamacerShift = 7
	RegisterIntensetFieldRamacerMask  = 0x80
)

// GetRamacer Ram Access Interrupt Enable
func (r *RegisterIntensetType) GetRamacer() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldRamacerMask) != 0
}

// SetRamacer Ram Access Interrupt Enable
//
// SetRamacer sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetRamacer() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldRamacerMask)
}

const (
	RegisterIntensetFieldLpmnyetShift = 8
	RegisterIntensetFieldLpmnyetMask  = 0x100
)

// GetLpmnyet Link Power Management Not Yet Interrupt Enable
func (r *RegisterIntensetType) GetLpmnyet() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldLpmnyetMask) != 0
}

// SetLpmnyet Link Power Management Not Yet Interrupt Enable
//
// SetLpmnyet sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetLpmnyet() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldLpmnyetMask)
}

const (
	RegisterIntensetFieldLpmsuspShift = 9
	RegisterIntensetFieldLpmsuspMask  = 0x200
)

// GetLpmsusp Link Power Management Suspend Interrupt Enable
func (r *RegisterIntensetType) GetLpmsusp() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldLpmsuspMask) != 0
}

// SetLpmsusp Link Power Management Suspend Interrupt Enable
//
// SetLpmsusp sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetLpmsusp() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldLpmsuspMask)
}

// RegisterIntflagType DEVICE Device Interrupt Flag
type RegisterIntflagType uint16

func (r *RegisterIntflagType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntflagType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldSuspendShift = 0
	RegisterIntflagFieldSuspendMask  = 0x1
)

// GetSuspend Suspend
func (r *RegisterIntflagType) GetSuspend() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldSuspendMask) != 0
}

// ClearSuspend Suspend
//
// ClearSuspend clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSuspend() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldSuspendMask)
}

const (
	RegisterIntflagFieldSofShift = 2
	RegisterIntflagFieldSofMask  = 0x4
)

// GetSof Start Of Frame
func (r *RegisterIntflagType) GetSof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldSofMask) != 0
}

// ClearSof Start Of Frame
//
// ClearSof clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSof() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldSofMask)
}

const (
	RegisterIntflagFieldEorstShift = 3
	RegisterIntflagFieldEorstMask  = 0x8
)

// GetEorst End of Reset
func (r *RegisterIntflagType) GetEorst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldEorstMask) != 0
}

// ClearEorst End of Reset
//
// ClearEorst clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearEorst() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldEorstMask)
}

const (
	RegisterIntflagFieldWakeupShift = 4
	RegisterIntflagFieldWakeupMask  = 0x10
)

// GetWakeup Wake Up
func (r *RegisterIntflagType) GetWakeup() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldWakeupMask) != 0
}

// ClearWakeup Wake Up
//
// ClearWakeup clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearWakeup() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldWakeupMask)
}

const (
	RegisterIntflagFieldEorsmShift = 5
	RegisterIntflagFieldEorsmMask  = 0x20
)

// GetEorsm End Of Resume
func (r *RegisterIntflagType) GetEorsm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldEorsmMask) != 0
}

// ClearEorsm End Of Resume
//
// ClearEorsm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearEorsm() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldEorsmMask)
}

const (
	RegisterIntflagFieldUprsmShift = 6
	RegisterIntflagFieldUprsmMask  = 0x40
)

// GetUprsm Upstream Resume
func (r *RegisterIntflagType) GetUprsm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldUprsmMask) != 0
}

// ClearUprsm Upstream Resume
//
// ClearUprsm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearUprsm() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldUprsmMask)
}

const (
	RegisterIntflagFieldRamacerShift = 7
	RegisterIntflagFieldRamacerMask  = 0x80
)

// GetRamacer Ram Access
func (r *RegisterIntflagType) GetRamacer() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldRamacerMask) != 0
}

// ClearRamacer Ram Access
//
// ClearRamacer clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearRamacer() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldRamacerMask)
}

const (
	RegisterIntflagFieldLpmnyetShift = 8
	RegisterIntflagFieldLpmnyetMask  = 0x100
)

// GetLpmnyet Link Power Management Not Yet
func (r *RegisterIntflagType) GetLpmnyet() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldLpmnyetMask) != 0
}

// ClearLpmnyet Link Power Management Not Yet
//
// ClearLpmnyet clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearLpmnyet() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldLpmnyetMask)
}

const (
	RegisterIntflagFieldLpmsuspShift = 9
	RegisterIntflagFieldLpmsuspMask  = 0x200
)

// GetLpmsusp Link Power Management Suspend
func (r *RegisterIntflagType) GetLpmsusp() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldLpmsuspMask) != 0
}

// ClearLpmsusp Link Power Management Suspend
//
// ClearLpmsusp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearLpmsusp() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldLpmsuspMask)
}

// RegisterEpintsmryType DEVICE End Point Interrupt Summary
type RegisterEpintsmryType uint16

func (r *RegisterEpintsmryType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterEpintsmryType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterEpintsmryType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterEpintsmryType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterEpintsmryType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterEpintsmryFieldEpintShift = 0
	RegisterEpintsmryFieldEpintMask  = 0xff
)

// GetEpint End Point Interrupt
func (r *RegisterEpintsmryType) GetEpint() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterEpintsmryFieldEpintMask) >> RegisterEpintsmryFieldEpintShift)
}

// RegisterDescaddType Descriptor Address
type RegisterDescaddType uint32

func (r *RegisterDescaddType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDescaddType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDescaddType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDescaddType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDescaddType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDescaddFieldDescaddShift = 0
	RegisterDescaddFieldDescaddMask  = 0xffffffff
)

// GetDescadd Descriptor Address Value
func (r *RegisterDescaddType) GetDescadd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDescaddFieldDescaddMask) >> RegisterDescaddFieldDescaddShift)
}

// SetDescadd Descriptor Address Value
func (r *RegisterDescaddType) SetDescadd(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDescaddFieldDescaddMask)|(uint32(value)<<RegisterDescaddFieldDescaddShift))
}

// RegisterPadcalType USB PAD Calibration
type RegisterPadcalType uint16

func (r *RegisterPadcalType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterPadcalType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterPadcalType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterPadcalType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterPadcalType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterPadcalFieldTranspShift = 0
	RegisterPadcalFieldTranspMask  = 0x1f
)

// GetTransp USB Pad Transp calibration
func (r *RegisterPadcalType) GetTransp() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterPadcalFieldTranspMask) >> RegisterPadcalFieldTranspShift)
}

// SetTransp USB Pad Transp calibration
func (r *RegisterPadcalType) SetTransp(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterPadcalFieldTranspMask)|(uint16(value)<<RegisterPadcalFieldTranspShift))
}

const (
	RegisterPadcalFieldTransnShift = 6
	RegisterPadcalFieldTransnMask  = 0x7c0
)

// GetTransn USB Pad Transn calibration
func (r *RegisterPadcalType) GetTransn() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterPadcalFieldTransnMask) >> RegisterPadcalFieldTransnShift)
}

// SetTransn USB Pad Transn calibration
func (r *RegisterPadcalType) SetTransn(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterPadcalFieldTransnMask)|(uint16(value)<<RegisterPadcalFieldTransnShift))
}

const (
	RegisterPadcalFieldTrimShift = 12
	RegisterPadcalFieldTrimMask  = 0x7000
)

// GetTrim USB Pad Trim calibration
func (r *RegisterPadcalType) GetTrim() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterPadcalFieldTrimMask) >> RegisterPadcalFieldTrimShift)
}

// SetTrim USB Pad Trim calibration
func (r *RegisterPadcalType) SetTrim(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterPadcalFieldTrimMask)|(uint16(value)<<RegisterPadcalFieldTrimShift))
}

// RegisterEpcfgType Device End Point Configuration
type RegisterEpcfgType uint8

func (r *RegisterEpcfgType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpcfgType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterEpcfgType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterEpcfgType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterEpcfgType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpcfgFieldEptype0Shift = 0
	RegisterEpcfgFieldEptype0Mask  = 0x7
)

// GetEptype0 End Point Type 0
func (r *RegisterEpcfgType) GetEptype0() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterEpcfgFieldEptype0Mask) >> RegisterEpcfgFieldEptype0Shift)
}

// SetEptype0 End Point Type 0
func (r *RegisterEpcfgType) SetEptype0(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterEpcfgFieldEptype0Mask)|(uint8(value)<<RegisterEpcfgFieldEptype0Shift))
}

const (
	RegisterEpcfgFieldEptype1Shift = 4
	RegisterEpcfgFieldEptype1Mask  = 0x70
)

// GetEptype1 End Point Type 1
func (r *RegisterEpcfgType) GetEptype1() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterEpcfgFieldEptype1Mask) >> RegisterEpcfgFieldEptype1Shift)
}

// SetEptype1 End Point Type 1
func (r *RegisterEpcfgType) SetEptype1(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterEpcfgFieldEptype1Mask)|(uint8(value)<<RegisterEpcfgFieldEptype1Shift))
}

const (
	RegisterEpcfgFieldNyetdisShift = 7
	RegisterEpcfgFieldNyetdisMask  = 0x80
)

// GetNyetdis NYET Token Disable
func (r *RegisterEpcfgType) GetNyetdis() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpcfgFieldNyetdisMask) != 0
}

// SetNyetdis NYET Token Disable
func (r *RegisterEpcfgType) SetNyetdis(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEpcfgFieldNyetdisMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEpcfgFieldNyetdisMask)
	}
}

// RegisterEpstatusclrType Device End Point Pipe Status Clear
type RegisterEpstatusclrType uint8

func (r *RegisterEpstatusclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpstatusclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpstatusclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpstatusclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpstatusclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpstatusclrFieldDtgloutShift = 0
	RegisterEpstatusclrFieldDtgloutMask  = 0x1
)

// ClearDtglout Data Toggle OUT Clear
//
// ClearDtglout clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearDtglout() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldDtgloutMask)
}

const (
	RegisterEpstatusclrFieldDtglinShift = 1
	RegisterEpstatusclrFieldDtglinMask  = 0x2
)

// ClearDtglin Data Toggle IN Clear
//
// ClearDtglin clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearDtglin() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldDtglinMask)
}

const (
	RegisterEpstatusclrFieldCurbkShift = 2
	RegisterEpstatusclrFieldCurbkMask  = 0x4
)

// ClearCurbk Current Bank Clear
//
// ClearCurbk clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearCurbk() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldCurbkMask)
}

const (
	RegisterEpstatusclrFieldStallrq0Shift = 4
	RegisterEpstatusclrFieldStallrq0Mask  = 0x10
)

// ClearStallrq0 Stall 0 Request Clear
//
// ClearStallrq0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearStallrq0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldStallrq0Mask)
}

const (
	RegisterEpstatusclrFieldStallrq1Shift = 5
	RegisterEpstatusclrFieldStallrq1Mask  = 0x20
)

// ClearStallrq1 Stall 1 Request Clear
//
// ClearStallrq1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearStallrq1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldStallrq1Mask)
}

const (
	RegisterEpstatusclrFieldBk0rdyShift = 6
	RegisterEpstatusclrFieldBk0rdyMask  = 0x40
)

// ClearBk0rdy Bank 0 Ready Clear
//
// ClearBk0rdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearBk0rdy() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldBk0rdyMask)
}

const (
	RegisterEpstatusclrFieldBk1rdyShift = 7
	RegisterEpstatusclrFieldBk1rdyMask  = 0x80
)

// ClearBk1rdy Bank 1 Ready Clear
//
// ClearBk1rdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatusclrType) ClearBk1rdy() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatusclrFieldBk1rdyMask)
}

// RegisterEpstatussetType Device End Point Pipe Status Set
type RegisterEpstatussetType uint8

func (r *RegisterEpstatussetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpstatussetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpstatussetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpstatussetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpstatussetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpstatussetFieldDtgloutShift = 0
	RegisterEpstatussetFieldDtgloutMask  = 0x1
)

// SetDtglout Data Toggle OUT Set
//
// SetDtglout sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetDtglout() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldDtgloutMask)
}

const (
	RegisterEpstatussetFieldDtglinShift = 1
	RegisterEpstatussetFieldDtglinMask  = 0x2
)

// SetDtglin Data Toggle IN Set
//
// SetDtglin sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetDtglin() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldDtglinMask)
}

const (
	RegisterEpstatussetFieldCurbkShift = 2
	RegisterEpstatussetFieldCurbkMask  = 0x4
)

// SetCurbk Current Bank Set
//
// SetCurbk sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetCurbk() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldCurbkMask)
}

const (
	RegisterEpstatussetFieldStallrq0Shift = 4
	RegisterEpstatussetFieldStallrq0Mask  = 0x10
)

// SetStallrq0 Stall 0 Request Set
//
// SetStallrq0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetStallrq0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldStallrq0Mask)
}

const (
	RegisterEpstatussetFieldStallrq1Shift = 5
	RegisterEpstatussetFieldStallrq1Mask  = 0x20
)

// SetStallrq1 Stall 1 Request Set
//
// SetStallrq1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetStallrq1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldStallrq1Mask)
}

const (
	RegisterEpstatussetFieldBk0rdyShift = 6
	RegisterEpstatussetFieldBk0rdyMask  = 0x40
)

// SetBk0rdy Bank 0 Ready Set
//
// SetBk0rdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetBk0rdy() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldBk0rdyMask)
}

const (
	RegisterEpstatussetFieldBk1rdyShift = 7
	RegisterEpstatussetFieldBk1rdyMask  = 0x80
)

// SetBk1rdy Bank 1 Ready Set
//
// SetBk1rdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpstatussetType) SetBk1rdy() {
	volatile.StoreUint8((*uint8)(r), RegisterEpstatussetFieldBk1rdyMask)
}

// RegisterEpstatusType Device End Point Pipe Status
type RegisterEpstatusType uint8

func (r *RegisterEpstatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpstatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterEpstatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterEpstatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterEpstatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpstatusFieldDtgloutShift = 0
	RegisterEpstatusFieldDtgloutMask  = 0x1
)

// GetDtglout Data Toggle Out
func (r *RegisterEpstatusType) GetDtglout() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldDtgloutMask) != 0
}

const (
	RegisterEpstatusFieldDtglinShift = 1
	RegisterEpstatusFieldDtglinMask  = 0x2
)

// GetDtglin Data Toggle In
func (r *RegisterEpstatusType) GetDtglin() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldDtglinMask) != 0
}

const (
	RegisterEpstatusFieldCurbkShift = 2
	RegisterEpstatusFieldCurbkMask  = 0x4
)

// GetCurbk Current Bank
func (r *RegisterEpstatusType) GetCurbk() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldCurbkMask) != 0
}

const (
	RegisterEpstatusFieldStallrq0Shift = 4
	RegisterEpstatusFieldStallrq0Mask  = 0x10
)

// GetStallrq0 Stall 0 Request
func (r *RegisterEpstatusType) GetStallrq0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldStallrq0Mask) != 0
}

const (
	RegisterEpstatusFieldStallrq1Shift = 5
	RegisterEpstatusFieldStallrq1Mask  = 0x20
)

// GetStallrq1 Stall 1 Request
func (r *RegisterEpstatusType) GetStallrq1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldStallrq1Mask) != 0
}

const (
	RegisterEpstatusFieldBk0rdyShift = 6
	RegisterEpstatusFieldBk0rdyMask  = 0x40
)

// GetBk0rdy Bank 0 Ready
func (r *RegisterEpstatusType) GetBk0rdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldBk0rdyMask) != 0
}

const (
	RegisterEpstatusFieldBk1rdyShift = 7
	RegisterEpstatusFieldBk1rdyMask  = 0x80
)

// GetBk1rdy Bank 1 Ready
func (r *RegisterEpstatusType) GetBk1rdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpstatusFieldBk1rdyMask) != 0
}

// RegisterEpintflagType Device End Point Interrupt Flag
type RegisterEpintflagType uint8

func (r *RegisterEpintflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpintflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpintflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpintflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpintflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpintflagFieldTrcpt0Shift = 0
	RegisterEpintflagFieldTrcpt0Mask  = 0x1
)

// GetTrcpt0 Transfer Complete 0
func (r *RegisterEpintflagType) GetTrcpt0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldTrcpt0Mask) != 0
}

// ClearTrcpt0 Transfer Complete 0
//
// ClearTrcpt0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearTrcpt0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldTrcpt0Mask)
}

const (
	RegisterEpintflagFieldTrcpt1Shift = 1
	RegisterEpintflagFieldTrcpt1Mask  = 0x2
)

// GetTrcpt1 Transfer Complete 1
func (r *RegisterEpintflagType) GetTrcpt1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldTrcpt1Mask) != 0
}

// ClearTrcpt1 Transfer Complete 1
//
// ClearTrcpt1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearTrcpt1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldTrcpt1Mask)
}

const (
	RegisterEpintflagFieldTrfail0Shift = 2
	RegisterEpintflagFieldTrfail0Mask  = 0x4
)

// GetTrfail0 Error Flow 0
func (r *RegisterEpintflagType) GetTrfail0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldTrfail0Mask) != 0
}

// ClearTrfail0 Error Flow 0
//
// ClearTrfail0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearTrfail0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldTrfail0Mask)
}

const (
	RegisterEpintflagFieldTrfail1Shift = 3
	RegisterEpintflagFieldTrfail1Mask  = 0x8
)

// GetTrfail1 Error Flow 1
func (r *RegisterEpintflagType) GetTrfail1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldTrfail1Mask) != 0
}

// ClearTrfail1 Error Flow 1
//
// ClearTrfail1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearTrfail1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldTrfail1Mask)
}

const (
	RegisterEpintflagFieldRxstpShift = 4
	RegisterEpintflagFieldRxstpMask  = 0x10
)

// GetRxstp Received Setup
func (r *RegisterEpintflagType) GetRxstp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldRxstpMask) != 0
}

// ClearRxstp Received Setup
//
// ClearRxstp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearRxstp() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldRxstpMask)
}

const (
	RegisterEpintflagFieldStall0Shift = 5
	RegisterEpintflagFieldStall0Mask  = 0x20
)

// GetStall0 Stall 0 In/Out
func (r *RegisterEpintflagType) GetStall0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldStall0Mask) != 0
}

// ClearStall0 Stall 0 In/Out
//
// ClearStall0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearStall0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldStall0Mask)
}

const (
	RegisterEpintflagFieldStall1Shift = 6
	RegisterEpintflagFieldStall1Mask  = 0x40
)

// GetStall1 Stall 1 In/Out
func (r *RegisterEpintflagType) GetStall1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintflagFieldStall1Mask) != 0
}

// ClearStall1 Stall 1 In/Out
//
// ClearStall1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintflagType) ClearStall1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintflagFieldStall1Mask)
}

// RegisterEpintenclrType Device End Point Interrupt Clear Enable
type RegisterEpintenclrType uint8

func (r *RegisterEpintenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpintenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpintenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpintenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpintenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpintenclrFieldTrcpt0Shift = 0
	RegisterEpintenclrFieldTrcpt0Mask  = 0x1
)

// GetTrcpt0 Transfer Complete 0 Interrupt Disable
func (r *RegisterEpintenclrType) GetTrcpt0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldTrcpt0Mask) != 0
}

// ClearTrcpt0 Transfer Complete 0 Interrupt Disable
//
// ClearTrcpt0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearTrcpt0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldTrcpt0Mask)
}

const (
	RegisterEpintenclrFieldTrcpt1Shift = 1
	RegisterEpintenclrFieldTrcpt1Mask  = 0x2
)

// GetTrcpt1 Transfer Complete 1 Interrupt Disable
func (r *RegisterEpintenclrType) GetTrcpt1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldTrcpt1Mask) != 0
}

// ClearTrcpt1 Transfer Complete 1 Interrupt Disable
//
// ClearTrcpt1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearTrcpt1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldTrcpt1Mask)
}

const (
	RegisterEpintenclrFieldTrfail0Shift = 2
	RegisterEpintenclrFieldTrfail0Mask  = 0x4
)

// GetTrfail0 Error Flow 0 Interrupt Disable
func (r *RegisterEpintenclrType) GetTrfail0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldTrfail0Mask) != 0
}

// ClearTrfail0 Error Flow 0 Interrupt Disable
//
// ClearTrfail0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearTrfail0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldTrfail0Mask)
}

const (
	RegisterEpintenclrFieldTrfail1Shift = 3
	RegisterEpintenclrFieldTrfail1Mask  = 0x8
)

// GetTrfail1 Error Flow 1 Interrupt Disable
func (r *RegisterEpintenclrType) GetTrfail1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldTrfail1Mask) != 0
}

// ClearTrfail1 Error Flow 1 Interrupt Disable
//
// ClearTrfail1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearTrfail1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldTrfail1Mask)
}

const (
	RegisterEpintenclrFieldRxstpShift = 4
	RegisterEpintenclrFieldRxstpMask  = 0x10
)

// GetRxstp Received Setup Interrupt Disable
func (r *RegisterEpintenclrType) GetRxstp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldRxstpMask) != 0
}

// ClearRxstp Received Setup Interrupt Disable
//
// ClearRxstp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearRxstp() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldRxstpMask)
}

const (
	RegisterEpintenclrFieldStall0Shift = 5
	RegisterEpintenclrFieldStall0Mask  = 0x20
)

// GetStall0 Stall 0 Interrupt Disable
func (r *RegisterEpintenclrType) GetStall0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldStall0Mask) != 0
}

// ClearStall0 Stall 0 Interrupt Disable
//
// ClearStall0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearStall0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldStall0Mask)
}

const (
	RegisterEpintenclrFieldStall1Shift = 6
	RegisterEpintenclrFieldStall1Mask  = 0x40
)

// GetStall1 Stall 1 Interrupt Disable
func (r *RegisterEpintenclrType) GetStall1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintenclrFieldStall1Mask) != 0
}

// ClearStall1 Stall 1 Interrupt Disable
//
// ClearStall1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintenclrType) ClearStall1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintenclrFieldStall1Mask)
}

// RegisterEpintensetType Device End Point Interrupt Set Enable
type RegisterEpintensetType uint8

func (r *RegisterEpintensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEpintensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEpintensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEpintensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterEpintensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEpintensetFieldTrcpt0Shift = 0
	RegisterEpintensetFieldTrcpt0Mask  = 0x1
)

// GetTrcpt0 Transfer Complete 0 Interrupt Enable
func (r *RegisterEpintensetType) GetTrcpt0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldTrcpt0Mask) != 0
}

// SetTrcpt0 Transfer Complete 0 Interrupt Enable
//
// SetTrcpt0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetTrcpt0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldTrcpt0Mask)
}

const (
	RegisterEpintensetFieldTrcpt1Shift = 1
	RegisterEpintensetFieldTrcpt1Mask  = 0x2
)

// GetTrcpt1 Transfer Complete 1 Interrupt Enable
func (r *RegisterEpintensetType) GetTrcpt1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldTrcpt1Mask) != 0
}

// SetTrcpt1 Transfer Complete 1 Interrupt Enable
//
// SetTrcpt1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetTrcpt1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldTrcpt1Mask)
}

const (
	RegisterEpintensetFieldTrfail0Shift = 2
	RegisterEpintensetFieldTrfail0Mask  = 0x4
)

// GetTrfail0 Error Flow 0 Interrupt Enable
func (r *RegisterEpintensetType) GetTrfail0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldTrfail0Mask) != 0
}

// SetTrfail0 Error Flow 0 Interrupt Enable
//
// SetTrfail0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetTrfail0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldTrfail0Mask)
}

const (
	RegisterEpintensetFieldTrfail1Shift = 3
	RegisterEpintensetFieldTrfail1Mask  = 0x8
)

// GetTrfail1 Error Flow 1 Interrupt Enable
func (r *RegisterEpintensetType) GetTrfail1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldTrfail1Mask) != 0
}

// SetTrfail1 Error Flow 1 Interrupt Enable
//
// SetTrfail1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetTrfail1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldTrfail1Mask)
}

const (
	RegisterEpintensetFieldRxstpShift = 4
	RegisterEpintensetFieldRxstpMask  = 0x10
)

// GetRxstp Received Setup Interrupt Enable
func (r *RegisterEpintensetType) GetRxstp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldRxstpMask) != 0
}

// SetRxstp Received Setup Interrupt Enable
//
// SetRxstp sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetRxstp() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldRxstpMask)
}

const (
	RegisterEpintensetFieldStall0Shift = 5
	RegisterEpintensetFieldStall0Mask  = 0x20
)

// GetStall0 Stall 0 Interrupt Enable
func (r *RegisterEpintensetType) GetStall0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldStall0Mask) != 0
}

// SetStall0 Stall 0 Interrupt Enable
//
// SetStall0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetStall0() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldStall0Mask)
}

const (
	RegisterEpintensetFieldStall1Shift = 6
	RegisterEpintensetFieldStall1Mask  = 0x40
)

// GetStall1 Stall 1 Interrupt Enable
func (r *RegisterEpintensetType) GetStall1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEpintensetFieldStall1Mask) != 0
}

// SetStall1 Stall 1 Interrupt Enable
//
// SetStall1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterEpintensetType) SetStall1() {
	volatile.StoreUint8((*uint8)(r), RegisterEpintensetFieldStall1Mask)
}
