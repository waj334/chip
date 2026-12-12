//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package wdt

import (
	"unsafe"
	"volatile"
)

var (
	Wdt = (*_wdt)(unsafe.Pointer(uintptr(0x40001000)))
)

type _wdt struct {
	Ctrl     RegisterCtrlType
	Config   RegisterConfigType
	Ewctrl   RegisterEwctrlType
	_        [1]byte
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Status   RegisterStatusType
	Clear    RegisterClearType
}

// RegisterCtrlType Control
type RegisterCtrlType uint8

func (r *RegisterCtrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldEnableShift = 1
	RegisterCtrlFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldEnableMask)
	}
}

const (
	RegisterCtrlFieldWenShift = 2
	RegisterCtrlFieldWenMask  = 0x4
)

// GetWen Watchdog Timer Window Mode Enable
func (r *RegisterCtrlType) GetWen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldWenMask) != 0
}

// SetWen Watchdog Timer Window Mode Enable
func (r *RegisterCtrlType) SetWen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldWenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldWenMask)
	}
}

const (
	RegisterCtrlFieldAlwaysonShift = 7
	RegisterCtrlFieldAlwaysonMask  = 0x80
)

// GetAlwayson Always-On
func (r *RegisterCtrlType) GetAlwayson() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldAlwaysonMask) != 0
}

// SetAlwayson Always-On
func (r *RegisterCtrlType) SetAlwayson(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldAlwaysonMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldAlwaysonMask)
	}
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
	// RegisterConfigFieldPerEnumV_8 8 clock cycles
	RegisterConfigFieldPerEnumV_8 RegisterConfigFieldPerEnumType = 0x0

	// RegisterConfigFieldPerEnumV_16 16 clock cycles
	RegisterConfigFieldPerEnumV_16 RegisterConfigFieldPerEnumType = 0x1

	// RegisterConfigFieldPerEnumV_32 32 clock cycles
	RegisterConfigFieldPerEnumV_32 RegisterConfigFieldPerEnumType = 0x2

	// RegisterConfigFieldPerEnumV_64 64 clock cycles
	RegisterConfigFieldPerEnumV_64 RegisterConfigFieldPerEnumType = 0x3

	// RegisterConfigFieldPerEnumV_128 128 clock cycles
	RegisterConfigFieldPerEnumV_128 RegisterConfigFieldPerEnumType = 0x4

	// RegisterConfigFieldPerEnumV_256 256 clock cycles
	RegisterConfigFieldPerEnumV_256 RegisterConfigFieldPerEnumType = 0x5

	// RegisterConfigFieldPerEnumV_512 512 clock cycles
	RegisterConfigFieldPerEnumV_512 RegisterConfigFieldPerEnumType = 0x6

	// RegisterConfigFieldPerEnumV_1k 1024 clock cycles
	RegisterConfigFieldPerEnumV_1k RegisterConfigFieldPerEnumType = 0x7

	// RegisterConfigFieldPerEnumV_2k 2048 clock cycles
	RegisterConfigFieldPerEnumV_2k RegisterConfigFieldPerEnumType = 0x8

	// RegisterConfigFieldPerEnumV_4k 4096 clock cycles
	RegisterConfigFieldPerEnumV_4k RegisterConfigFieldPerEnumType = 0x9

	// RegisterConfigFieldPerEnumV_8k 8192 clock cycles
	RegisterConfigFieldPerEnumV_8k RegisterConfigFieldPerEnumType = 0xa

	// RegisterConfigFieldPerEnumV_16k 16384 clock cycles
	RegisterConfigFieldPerEnumV_16k RegisterConfigFieldPerEnumType = 0xb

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
	// RegisterConfigFieldWindowEnumV_8 8 clock cycles
	RegisterConfigFieldWindowEnumV_8 RegisterConfigFieldWindowEnumType = 0x0

	// RegisterConfigFieldWindowEnumV_16 16 clock cycles
	RegisterConfigFieldWindowEnumV_16 RegisterConfigFieldWindowEnumType = 0x1

	// RegisterConfigFieldWindowEnumV_32 32 clock cycles
	RegisterConfigFieldWindowEnumV_32 RegisterConfigFieldWindowEnumType = 0x2

	// RegisterConfigFieldWindowEnumV_64 64 clock cycles
	RegisterConfigFieldWindowEnumV_64 RegisterConfigFieldWindowEnumType = 0x3

	// RegisterConfigFieldWindowEnumV_128 128 clock cycles
	RegisterConfigFieldWindowEnumV_128 RegisterConfigFieldWindowEnumType = 0x4

	// RegisterConfigFieldWindowEnumV_256 256 clock cycles
	RegisterConfigFieldWindowEnumV_256 RegisterConfigFieldWindowEnumType = 0x5

	// RegisterConfigFieldWindowEnumV_512 512 clock cycles
	RegisterConfigFieldWindowEnumV_512 RegisterConfigFieldWindowEnumType = 0x6

	// RegisterConfigFieldWindowEnumV_1k 1024 clock cycles
	RegisterConfigFieldWindowEnumV_1k RegisterConfigFieldWindowEnumType = 0x7

	// RegisterConfigFieldWindowEnumV_2k 2048 clock cycles
	RegisterConfigFieldWindowEnumV_2k RegisterConfigFieldWindowEnumType = 0x8

	// RegisterConfigFieldWindowEnumV_4k 4096 clock cycles
	RegisterConfigFieldWindowEnumV_4k RegisterConfigFieldWindowEnumType = 0x9

	// RegisterConfigFieldWindowEnumV_8k 8192 clock cycles
	RegisterConfigFieldWindowEnumV_8k RegisterConfigFieldWindowEnumType = 0xa

	// RegisterConfigFieldWindowEnumV_16k 16384 clock cycles
	RegisterConfigFieldWindowEnumV_16k RegisterConfigFieldWindowEnumType = 0xb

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
	// RegisterEwctrlFieldEwoffsetEnumV_8 8 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_8 RegisterEwctrlFieldEwoffsetEnumType = 0x0

	// RegisterEwctrlFieldEwoffsetEnumV_16 16 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_16 RegisterEwctrlFieldEwoffsetEnumType = 0x1

	// RegisterEwctrlFieldEwoffsetEnumV_32 32 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_32 RegisterEwctrlFieldEwoffsetEnumType = 0x2

	// RegisterEwctrlFieldEwoffsetEnumV_64 64 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_64 RegisterEwctrlFieldEwoffsetEnumType = 0x3

	// RegisterEwctrlFieldEwoffsetEnumV_128 128 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_128 RegisterEwctrlFieldEwoffsetEnumType = 0x4

	// RegisterEwctrlFieldEwoffsetEnumV_256 256 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_256 RegisterEwctrlFieldEwoffsetEnumType = 0x5

	// RegisterEwctrlFieldEwoffsetEnumV_512 512 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_512 RegisterEwctrlFieldEwoffsetEnumType = 0x6

	// RegisterEwctrlFieldEwoffsetEnumV_1k 1024 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_1k RegisterEwctrlFieldEwoffsetEnumType = 0x7

	// RegisterEwctrlFieldEwoffsetEnumV_2k 2048 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_2k RegisterEwctrlFieldEwoffsetEnumType = 0x8

	// RegisterEwctrlFieldEwoffsetEnumV_4k 4096 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_4k RegisterEwctrlFieldEwoffsetEnumType = 0x9

	// RegisterEwctrlFieldEwoffsetEnumV_8k 8192 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_8k RegisterEwctrlFieldEwoffsetEnumType = 0xa

	// RegisterEwctrlFieldEwoffsetEnumV_16k 16384 clock cycles
	RegisterEwctrlFieldEwoffsetEnumV_16k RegisterEwctrlFieldEwoffsetEnumType = 0xb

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

// RegisterClearType Clear
type RegisterClearType uint8

func (r *RegisterClearType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterClearType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterClearType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterClearType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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
func (r *RegisterClearType) SetClear(value RegisterClearFieldClearEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterClearFieldClearMask)|(uint8(value)<<RegisterClearFieldClearShift))
}
