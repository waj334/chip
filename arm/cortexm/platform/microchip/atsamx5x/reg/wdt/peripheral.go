//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package wdt

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Wdt = (*_wdt)(unsafe.Pointer(uintptr(0x40002000)))
)

type _wdt struct {
	Ctrla    RegisterCtrlaType
	Config   RegisterConfigType
	Ewctrl   RegisterEwctrlType
	_        [1]byte
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	_        [1]byte
	Syncbusy RegisterSyncbusyType
	Clear    RegisterClearType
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

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterCtrlaType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterCtrlaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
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
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlaFieldEnableMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldWenShift = 2
	RegisterCtrlaFieldWenMask  = 0x4
)

// GetWen Watchdog Timer Window Mode Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetWen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldWenMask) != 0
}

// SetWen Watchdog Timer Window Mode Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetWen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlaFieldWenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlaFieldWenMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldAlwaysonShift = 7
	RegisterCtrlaFieldAlwaysonMask  = 0x80
)

// GetAlwayson Always-On
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetAlwayson() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldAlwaysonMask) != 0
}

// SetAlwayson Always-On
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetAlwayson(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlaFieldAlwaysonMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlaFieldAlwaysonMask)
	}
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

// GetWen returns the WEN field of v.
func (v RegisterCtrlaValue) GetWen() bool {
	return v&RegisterCtrlaFieldWenMask != 0
}

// WithWen returns v with the WEN field set to value.
func (v RegisterCtrlaValue) WithWen(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldWenMask
	}
	return v &^ RegisterCtrlaFieldWenMask
}

// GetAlwayson returns the ALWAYSON field of v.
func (v RegisterCtrlaValue) GetAlwayson() bool {
	return v&RegisterCtrlaFieldAlwaysonMask != 0
}

// WithAlwayson returns v with the ALWAYSON field set to value.
func (v RegisterCtrlaValue) WithAlwayson(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldAlwaysonMask
	}
	return v &^ RegisterCtrlaFieldAlwaysonMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{ENABLE, WEN, ALWAYSON} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 8)))&0xe == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{ENABLE, WEN, ALWAYSON} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 8)))&0xe == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlaType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterConfigType Configuration
type RegisterConfigType uint8

func (r *RegisterConfigType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterConfigType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterConfigType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterConfigType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterConfigType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterConfigFieldPerEnumType uint8

const (
	// RegisterConfigFieldPerEnumCyc8 8 clock cycles
	RegisterConfigFieldPerEnumCyc8 RegisterConfigFieldPerEnumType = 0x0

	// RegisterConfigFieldPerEnumCyc16 16 clock cycles
	RegisterConfigFieldPerEnumCyc16 RegisterConfigFieldPerEnumType = 0x1

	// RegisterConfigFieldPerEnumCyc32 32 clock cycles
	RegisterConfigFieldPerEnumCyc32 RegisterConfigFieldPerEnumType = 0x2

	// RegisterConfigFieldPerEnumCyc64 64 clock cycles
	RegisterConfigFieldPerEnumCyc64 RegisterConfigFieldPerEnumType = 0x3

	// RegisterConfigFieldPerEnumCyc128 128 clock cycles
	RegisterConfigFieldPerEnumCyc128 RegisterConfigFieldPerEnumType = 0x4

	// RegisterConfigFieldPerEnumCyc256 256 clock cycles
	RegisterConfigFieldPerEnumCyc256 RegisterConfigFieldPerEnumType = 0x5

	// RegisterConfigFieldPerEnumCyc512 512 clock cycles
	RegisterConfigFieldPerEnumCyc512 RegisterConfigFieldPerEnumType = 0x6

	// RegisterConfigFieldPerEnumCyc1024 1024 clock cycles
	RegisterConfigFieldPerEnumCyc1024 RegisterConfigFieldPerEnumType = 0x7

	// RegisterConfigFieldPerEnumCyc2048 2048 clock cycles
	RegisterConfigFieldPerEnumCyc2048 RegisterConfigFieldPerEnumType = 0x8

	// RegisterConfigFieldPerEnumCyc4096 4096 clock cycles
	RegisterConfigFieldPerEnumCyc4096 RegisterConfigFieldPerEnumType = 0x9

	// RegisterConfigFieldPerEnumCyc8192 8192 clock cycles
	RegisterConfigFieldPerEnumCyc8192 RegisterConfigFieldPerEnumType = 0xa

	// RegisterConfigFieldPerEnumCyc16384 16384 clock cycles
	RegisterConfigFieldPerEnumCyc16384 RegisterConfigFieldPerEnumType = 0xb

	RegisterConfigFieldPerShift = 0
	RegisterConfigFieldPerMask  = 0xf
)

// GetPer Time-Out Period
func (r *RegisterConfigType) GetPer() RegisterConfigFieldPerEnumType {
	return RegisterConfigFieldPerEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterConfigFieldPerMask) >> RegisterConfigFieldPerShift)
}

// SetPer Time-Out Period
func (r *RegisterConfigType) SetPer(value RegisterConfigFieldPerEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterConfigFieldPerMask)|(uint8(value)<<RegisterConfigFieldPerShift))
}

type RegisterConfigFieldWindowEnumType uint8

const (
	// RegisterConfigFieldWindowEnumCyc8 8 clock cycles
	RegisterConfigFieldWindowEnumCyc8 RegisterConfigFieldWindowEnumType = 0x0

	// RegisterConfigFieldWindowEnumCyc16 16 clock cycles
	RegisterConfigFieldWindowEnumCyc16 RegisterConfigFieldWindowEnumType = 0x1

	// RegisterConfigFieldWindowEnumCyc32 32 clock cycles
	RegisterConfigFieldWindowEnumCyc32 RegisterConfigFieldWindowEnumType = 0x2

	// RegisterConfigFieldWindowEnumCyc64 64 clock cycles
	RegisterConfigFieldWindowEnumCyc64 RegisterConfigFieldWindowEnumType = 0x3

	// RegisterConfigFieldWindowEnumCyc128 128 clock cycles
	RegisterConfigFieldWindowEnumCyc128 RegisterConfigFieldWindowEnumType = 0x4

	// RegisterConfigFieldWindowEnumCyc256 256 clock cycles
	RegisterConfigFieldWindowEnumCyc256 RegisterConfigFieldWindowEnumType = 0x5

	// RegisterConfigFieldWindowEnumCyc512 512 clock cycles
	RegisterConfigFieldWindowEnumCyc512 RegisterConfigFieldWindowEnumType = 0x6

	// RegisterConfigFieldWindowEnumCyc1024 1024 clock cycles
	RegisterConfigFieldWindowEnumCyc1024 RegisterConfigFieldWindowEnumType = 0x7

	// RegisterConfigFieldWindowEnumCyc2048 2048 clock cycles
	RegisterConfigFieldWindowEnumCyc2048 RegisterConfigFieldWindowEnumType = 0x8

	// RegisterConfigFieldWindowEnumCyc4096 4096 clock cycles
	RegisterConfigFieldWindowEnumCyc4096 RegisterConfigFieldWindowEnumType = 0x9

	// RegisterConfigFieldWindowEnumCyc8192 8192 clock cycles
	RegisterConfigFieldWindowEnumCyc8192 RegisterConfigFieldWindowEnumType = 0xa

	// RegisterConfigFieldWindowEnumCyc16384 16384 clock cycles
	RegisterConfigFieldWindowEnumCyc16384 RegisterConfigFieldWindowEnumType = 0xb

	RegisterConfigFieldWindowShift = 4
	RegisterConfigFieldWindowMask  = 0xf0
)

// GetWindow Window Mode Time-Out Period
func (r *RegisterConfigType) GetWindow() RegisterConfigFieldWindowEnumType {
	return RegisterConfigFieldWindowEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterConfigFieldWindowMask) >> RegisterConfigFieldWindowShift)
}

// SetWindow Window Mode Time-Out Period
func (r *RegisterConfigType) SetWindow(value RegisterConfigFieldWindowEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterConfigFieldWindowMask)|(uint8(value)<<RegisterConfigFieldWindowShift))
}

// RegisterEwctrlType Early Warning Interrupt Control
type RegisterEwctrlType uint8

func (r *RegisterEwctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEwctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterEwctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterEwctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterEwctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterEwctrlFieldEwoffsetEnumType uint8

const (
	// RegisterEwctrlFieldEwoffsetEnumCyc8 8 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc8 RegisterEwctrlFieldEwoffsetEnumType = 0x0

	// RegisterEwctrlFieldEwoffsetEnumCyc16 16 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc16 RegisterEwctrlFieldEwoffsetEnumType = 0x1

	// RegisterEwctrlFieldEwoffsetEnumCyc32 32 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc32 RegisterEwctrlFieldEwoffsetEnumType = 0x2

	// RegisterEwctrlFieldEwoffsetEnumCyc64 64 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc64 RegisterEwctrlFieldEwoffsetEnumType = 0x3

	// RegisterEwctrlFieldEwoffsetEnumCyc128 128 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc128 RegisterEwctrlFieldEwoffsetEnumType = 0x4

	// RegisterEwctrlFieldEwoffsetEnumCyc256 256 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc256 RegisterEwctrlFieldEwoffsetEnumType = 0x5

	// RegisterEwctrlFieldEwoffsetEnumCyc512 512 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc512 RegisterEwctrlFieldEwoffsetEnumType = 0x6

	// RegisterEwctrlFieldEwoffsetEnumCyc1024 1024 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc1024 RegisterEwctrlFieldEwoffsetEnumType = 0x7

	// RegisterEwctrlFieldEwoffsetEnumCyc2048 2048 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc2048 RegisterEwctrlFieldEwoffsetEnumType = 0x8

	// RegisterEwctrlFieldEwoffsetEnumCyc4096 4096 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc4096 RegisterEwctrlFieldEwoffsetEnumType = 0x9

	// RegisterEwctrlFieldEwoffsetEnumCyc8192 8192 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc8192 RegisterEwctrlFieldEwoffsetEnumType = 0xa

	// RegisterEwctrlFieldEwoffsetEnumCyc16384 16384 clock cycles
	RegisterEwctrlFieldEwoffsetEnumCyc16384 RegisterEwctrlFieldEwoffsetEnumType = 0xb

	RegisterEwctrlFieldEwoffsetShift = 0
	RegisterEwctrlFieldEwoffsetMask  = 0xf
)

// GetEwoffset Early Warning Interrupt Time Offset
func (r *RegisterEwctrlType) GetEwoffset() RegisterEwctrlFieldEwoffsetEnumType {
	return RegisterEwctrlFieldEwoffsetEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterEwctrlFieldEwoffsetMask) >> RegisterEwctrlFieldEwoffsetShift)
}

// SetEwoffset Early Warning Interrupt Time Offset
func (r *RegisterEwctrlType) SetEwoffset(value RegisterEwctrlFieldEwoffsetEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterEwctrlFieldEwoffsetMask)|(uint8(value)<<RegisterEwctrlFieldEwoffsetShift))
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
	RegisterIntenclrFieldEwShift = 0
	RegisterIntenclrFieldEwMask  = 0x1
)

// GetEw Early Warning Interrupt Enable
func (r *RegisterIntenclrType) GetEw() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldEwMask) != 0
}

// ClearEw Early Warning Interrupt Enable
//
// ClearEw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEw() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldEwMask)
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
	RegisterIntensetFieldEwShift = 0
	RegisterIntensetFieldEwMask  = 0x1
)

// GetEw Early Warning Interrupt Enable
func (r *RegisterIntensetType) GetEw() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldEwMask) != 0
}

// SetEw Early Warning Interrupt Enable
//
// SetEw sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEw() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldEwMask)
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
	RegisterIntflagFieldEwShift = 0
	RegisterIntflagFieldEwMask  = 0x1
)

// GetEw Early Warning
func (r *RegisterIntflagType) GetEw() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldEwMask) != 0
}

// ClearEw Early Warning
//
// ClearEw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearEw() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldEwMask)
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
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable Enable Synchronization Busy
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldWenShift = 2
	RegisterSyncbusyFieldWenMask  = 0x4
)

// GetWen Window Enable Synchronization Busy
func (r *RegisterSyncbusyType) GetWen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldWenMask) != 0
}

const (
	RegisterSyncbusyFieldAlwaysonShift = 3
	RegisterSyncbusyFieldAlwaysonMask  = 0x8
)

// GetAlwayson Always-On Synchronization Busy
func (r *RegisterSyncbusyType) GetAlwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldAlwaysonMask) != 0
}

const (
	RegisterSyncbusyFieldClearShift = 4
	RegisterSyncbusyFieldClearMask  = 0x10
)

// GetClear Clear Synchronization Busy
func (r *RegisterSyncbusyType) GetClear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldClearMask) != 0
}

// RegisterClearType Clear
type RegisterClearType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterClearType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterClearType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterClearType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterClearType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterClearType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterClearFieldClearEnumType uint8

const (
	// RegisterClearFieldClearEnumKey Clear Key
	RegisterClearFieldClearEnumKey RegisterClearFieldClearEnumType = 0xa5

	RegisterClearFieldClearShift = 0
	RegisterClearFieldClearMask  = 0xff
)

// SetClear Watchdog Clear
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterClearType) SetClear(value RegisterClearFieldClearEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterClearFieldClearMask)|(uint8(value)<<RegisterClearFieldClearShift))
	r.WaitWrite()
}

// RegisterClearValue is a whole value of the CLEAR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterClearValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterClearType) LoadValue() RegisterClearValue {
	return RegisterClearValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterClearType) StoreValue(v RegisterClearValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetClear returns the CLEAR field of v.
func (v RegisterClearValue) GetClear() RegisterClearFieldClearEnumType {
	return RegisterClearFieldClearEnumType((v & RegisterClearFieldClearMask) >> RegisterClearFieldClearShift)
}

// WithClear returns v with the CLEAR field set to value.
func (v RegisterClearValue) WithClear(value RegisterClearFieldClearEnumType) RegisterClearValue {
	return (v &^ RegisterClearFieldClearMask) | ((RegisterClearValue(value) << RegisterClearFieldClearShift) & RegisterClearFieldClearMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.CLEAR is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterClearType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -4)))&0x10 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.CLEAR is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterClearType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -4)))&0x10 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterClearType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}
