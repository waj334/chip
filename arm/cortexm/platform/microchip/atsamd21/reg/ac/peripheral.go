//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package ac

import (
	"unsafe"
	"volatile"
)

var (
	Ac = (*_ac)(unsafe.Pointer(uintptr(0x42004400)))
)

type _ac struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	Evctrl   RegisterEvctrlType
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	_        [1]byte
	Statusa  RegisterStatusaType
	Statusb  RegisterStatusbType
	Statusc  RegisterStatuscType
	_        [1]byte
	Winctrl  RegisterWinctrlType
	_        [3]byte
	Compctrl [2]RegisterCompctrlType
	_        [8]byte
	Scaler   [2]RegisterScalerType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint8

func (r *RegisterCtrlaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlaType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x86)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x86)&^mask)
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
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x86)|RegisterCtrlaFieldSwrstMask)
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x84)|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x84)&^RegisterCtrlaFieldEnableMask)
	}
}

const (
	RegisterCtrlaFieldRunstdbyShift = 2
	RegisterCtrlaFieldRunstdbyMask  = 0x4
)

// GetRunstdby Run in Standby
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x82)|RegisterCtrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x82)&^RegisterCtrlaFieldRunstdbyMask)
	}
}

const (
	RegisterCtrlaFieldLpmuxShift = 7
	RegisterCtrlaFieldLpmuxMask  = 0x80
)

// GetLpmux Low-Power Mux
func (r *RegisterCtrlaType) GetLpmux() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldLpmuxMask) != 0
}

// SetLpmux Low-Power Mux
func (r *RegisterCtrlaType) SetLpmux(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)|RegisterCtrlaFieldLpmuxMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)&^RegisterCtrlaFieldLpmuxMask)
	}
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

// GetCompei0 Comparator 0 Event Input
func (r *RegisterEvctrlType) GetCompei0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldCompei0Mask) != 0
}

// SetCompei0 Comparator 0 Event Input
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

// GetCompei1 Comparator 1 Event Input
func (r *RegisterEvctrlType) GetCompei1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldCompei1Mask) != 0
}

// SetCompei1 Comparator 1 Event Input
func (r *RegisterEvctrlType) SetCompei1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldCompei1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldCompei1Mask)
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

const (
	RegisterStatusbFieldSyncbusyShift = 7
	RegisterStatusbFieldSyncbusyMask  = 0x80
)

// GetSyncbusy Synchronization Busy
func (r *RegisterStatusbType) GetSyncbusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldSyncbusyMask) != 0
}

// RegisterStatuscType Status C
type RegisterStatuscType uint8

func (r *RegisterStatuscType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatuscType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStatuscType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStatuscType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStatuscType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatuscFieldState0Shift = 0
	RegisterStatuscFieldState0Mask  = 0x1
)

// GetState0 Comparator 0 Current State
func (r *RegisterStatuscType) GetState0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatuscFieldState0Mask) != 0
}

const (
	RegisterStatuscFieldState1Shift = 1
	RegisterStatuscFieldState1Mask  = 0x2
)

// GetState1 Comparator 1 Current State
func (r *RegisterStatuscType) GetState1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatuscFieldState1Mask) != 0
}

type RegisterStatuscFieldWstate0EnumType uint8

const (
	// RegisterStatuscFieldWstate0EnumAbove Signal is above window
	RegisterStatuscFieldWstate0EnumAbove RegisterStatuscFieldWstate0EnumType = 0x0

	// RegisterStatuscFieldWstate0EnumInside Signal is inside window
	RegisterStatuscFieldWstate0EnumInside RegisterStatuscFieldWstate0EnumType = 0x1

	// RegisterStatuscFieldWstate0EnumBelow Signal is below window
	RegisterStatuscFieldWstate0EnumBelow RegisterStatuscFieldWstate0EnumType = 0x2

	RegisterStatuscFieldWstate0Shift = 4
	RegisterStatuscFieldWstate0Mask  = 0x30
)

// GetWstate0 Window 0 Current State
func (r *RegisterStatuscType) GetWstate0() RegisterStatuscFieldWstate0EnumType {
	return RegisterStatuscFieldWstate0EnumType((volatile.LoadUint8((*uint8)(r)) & RegisterStatuscFieldWstate0Mask) >> RegisterStatuscFieldWstate0Shift)
}

// RegisterWinctrlType Window Control
type RegisterWinctrlType uint8

func (r *RegisterWinctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterWinctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterWinctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterWinctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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
func (r *RegisterWinctrlType) GetWen0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterWinctrlFieldWen0Mask) != 0
}

// SetWen0 Window 0 Mode Enable
func (r *RegisterWinctrlType) SetWen0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterWinctrlFieldWen0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterWinctrlFieldWen0Mask)
	}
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
func (r *RegisterWinctrlType) GetWintsel0() RegisterWinctrlFieldWintsel0EnumType {
	return RegisterWinctrlFieldWintsel0EnumType((volatile.LoadUint8((*uint8)(r)) & RegisterWinctrlFieldWintsel0Mask) >> RegisterWinctrlFieldWintsel0Shift)
}

// SetWintsel0 Window 0 Interrupt Selection
func (r *RegisterWinctrlType) SetWintsel0(value RegisterWinctrlFieldWintsel0EnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterWinctrlFieldWintsel0Mask)|(uint8(value)<<RegisterWinctrlFieldWintsel0Shift))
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
	RegisterCompctrlFieldEnableShift = 0
	RegisterCompctrlFieldEnableMask  = 0x1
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
	RegisterCompctrlFieldSingleShift = 1
	RegisterCompctrlFieldSingleMask  = 0x2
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

type RegisterCompctrlFieldSpeedEnumType uint8

const (
	// RegisterCompctrlFieldSpeedEnumLow Low speed
	RegisterCompctrlFieldSpeedEnumLow RegisterCompctrlFieldSpeedEnumType = 0x0

	// RegisterCompctrlFieldSpeedEnumHigh High speed
	RegisterCompctrlFieldSpeedEnumHigh RegisterCompctrlFieldSpeedEnumType = 0x1

	RegisterCompctrlFieldSpeedShift = 2
	RegisterCompctrlFieldSpeedMask  = 0xc
)

// GetSpeed Speed Selection
func (r *RegisterCompctrlType) GetSpeed() RegisterCompctrlFieldSpeedEnumType {
	return RegisterCompctrlFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldSpeedMask) >> RegisterCompctrlFieldSpeedShift)
}

// SetSpeed Speed Selection
func (r *RegisterCompctrlType) SetSpeed(value RegisterCompctrlFieldSpeedEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldSpeedMask)|(uint32(value)<<RegisterCompctrlFieldSpeedShift))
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

	RegisterCompctrlFieldIntselShift = 5
	RegisterCompctrlFieldIntselMask  = 0x60
)

// GetIntsel Interrupt Selection
func (r *RegisterCompctrlType) GetIntsel() RegisterCompctrlFieldIntselEnumType {
	return RegisterCompctrlFieldIntselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldIntselMask) >> RegisterCompctrlFieldIntselShift)
}

// SetIntsel Interrupt Selection
func (r *RegisterCompctrlType) SetIntsel(value RegisterCompctrlFieldIntselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldIntselMask)|(uint32(value)<<RegisterCompctrlFieldIntselShift))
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

	RegisterCompctrlFieldMuxposShift = 12
	RegisterCompctrlFieldMuxposMask  = 0x3000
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

type RegisterCompctrlFieldOutEnumType uint8

const (
	// RegisterCompctrlFieldOutEnumOff The output of COMPn is not routed to the COMPn I/O port
	RegisterCompctrlFieldOutEnumOff RegisterCompctrlFieldOutEnumType = 0x0

	// RegisterCompctrlFieldOutEnumAsync The asynchronous output of COMPn is routed to the COMPn I/O port
	RegisterCompctrlFieldOutEnumAsync RegisterCompctrlFieldOutEnumType = 0x1

	// RegisterCompctrlFieldOutEnumSync The synchronous output (including filtering) of COMPn is routed to the COMPn I/O port
	RegisterCompctrlFieldOutEnumSync RegisterCompctrlFieldOutEnumType = 0x2

	RegisterCompctrlFieldOutShift = 16
	RegisterCompctrlFieldOutMask  = 0x30000
)

// GetOut Output
func (r *RegisterCompctrlType) GetOut() RegisterCompctrlFieldOutEnumType {
	return RegisterCompctrlFieldOutEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldOutMask) >> RegisterCompctrlFieldOutShift)
}

// SetOut Output
func (r *RegisterCompctrlType) SetOut(value RegisterCompctrlFieldOutEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldOutMask)|(uint32(value)<<RegisterCompctrlFieldOutShift))
}

const (
	RegisterCompctrlFieldHystShift = 19
	RegisterCompctrlFieldHystMask  = 0x80000
)

// GetHyst Hysteresis Enable
func (r *RegisterCompctrlType) GetHyst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCompctrlFieldHystMask) != 0
}

// SetHyst Hysteresis Enable
func (r *RegisterCompctrlType) SetHyst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCompctrlFieldHystMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCompctrlFieldHystMask)
	}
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
