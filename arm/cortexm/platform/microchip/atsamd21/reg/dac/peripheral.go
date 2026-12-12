//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package dac

import (
	"unsafe"
	"volatile"
)

var (
	Dac = (*_dac)(unsafe.Pointer(uintptr(0x42004800)))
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
	Data     RegisterDataType
	_        [2]byte
	Databuf  RegisterDatabufType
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)&^mask)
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x4)|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x4)&^RegisterCtrlaFieldEnableMask)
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
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|RegisterCtrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)&^RegisterCtrlaFieldRunstdbyMask)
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
	RegisterCtrlbFieldEoenShift = 0
	RegisterCtrlbFieldEoenMask  = 0x1
)

// GetEoen External Output Enable
func (r *RegisterCtrlbType) GetEoen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldEoenMask) != 0
}

// SetEoen External Output Enable
func (r *RegisterCtrlbType) SetEoen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldEoenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldEoenMask)
	}
}

const (
	RegisterCtrlbFieldIoenShift = 1
	RegisterCtrlbFieldIoenMask  = 0x2
)

// GetIoen Internal Output Enable
func (r *RegisterCtrlbType) GetIoen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldIoenMask) != 0
}

// SetIoen Internal Output Enable
func (r *RegisterCtrlbType) SetIoen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldIoenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldIoenMask)
	}
}

const (
	RegisterCtrlbFieldLeftadjShift = 2
	RegisterCtrlbFieldLeftadjMask  = 0x4
)

// GetLeftadj Left Adjusted Data
func (r *RegisterCtrlbType) GetLeftadj() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldLeftadjMask) != 0
}

// SetLeftadj Left Adjusted Data
func (r *RegisterCtrlbType) SetLeftadj(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldLeftadjMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldLeftadjMask)
	}
}

const (
	RegisterCtrlbFieldVpdShift = 3
	RegisterCtrlbFieldVpdMask  = 0x8
)

// GetVpd Voltage Pump Disable
func (r *RegisterCtrlbType) GetVpd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldVpdMask) != 0
}

// SetVpd Voltage Pump Disable
func (r *RegisterCtrlbType) SetVpd(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldVpdMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldVpdMask)
	}
}

const (
	RegisterCtrlbFieldBdwpShift = 4
	RegisterCtrlbFieldBdwpMask  = 0x10
)

// GetBdwp Bypass DATABUF Write Protection
func (r *RegisterCtrlbType) GetBdwp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldBdwpMask) != 0
}

// SetBdwp Bypass DATABUF Write Protection
func (r *RegisterCtrlbType) SetBdwp(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldBdwpMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldBdwpMask)
	}
}

type RegisterCtrlbFieldRefselEnumType uint8

const (
	// RegisterCtrlbFieldRefselEnumInt1v Internal 1.0V reference
	RegisterCtrlbFieldRefselEnumInt1v RegisterCtrlbFieldRefselEnumType = 0x0

	// RegisterCtrlbFieldRefselEnumAvcc AVCC
	RegisterCtrlbFieldRefselEnumAvcc RegisterCtrlbFieldRefselEnumType = 0x1

	// RegisterCtrlbFieldRefselEnumVrefp External reference
	RegisterCtrlbFieldRefselEnumVrefp RegisterCtrlbFieldRefselEnumType = 0x2

	RegisterCtrlbFieldRefselShift = 6
	RegisterCtrlbFieldRefselMask  = 0xc0
)

// GetRefsel Reference Selection
func (r *RegisterCtrlbType) GetRefsel() RegisterCtrlbFieldRefselEnumType {
	return RegisterCtrlbFieldRefselEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbFieldRefselMask) >> RegisterCtrlbFieldRefselShift)
}

// SetRefsel Reference Selection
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
	RegisterEvctrlFieldStarteiShift = 0
	RegisterEvctrlFieldStarteiMask  = 0x1
)

// GetStartei Start Conversion Event Input
func (r *RegisterEvctrlType) GetStartei() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldStarteiMask) != 0
}

// SetStartei Start Conversion Event Input
func (r *RegisterEvctrlType) SetStartei(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldStarteiMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldStarteiMask)
	}
}

const (
	RegisterEvctrlFieldEmptyeoShift = 1
	RegisterEvctrlFieldEmptyeoMask  = 0x2
)

// GetEmptyeo Data Buffer Empty Event Output
func (r *RegisterEvctrlType) GetEmptyeo() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldEmptyeoMask) != 0
}

// SetEmptyeo Data Buffer Empty Event Output
func (r *RegisterEvctrlType) SetEmptyeo(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldEmptyeoMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldEmptyeoMask)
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
	RegisterIntenclrFieldUnderrunShift = 0
	RegisterIntenclrFieldUnderrunMask  = 0x1
)

// GetUnderrun Underrun Interrupt Enable
func (r *RegisterIntenclrType) GetUnderrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldUnderrunMask) != 0
}

// ClearUnderrun Underrun Interrupt Enable
//
// ClearUnderrun clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearUnderrun() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldUnderrunMask)
}

const (
	RegisterIntenclrFieldEmptyShift = 1
	RegisterIntenclrFieldEmptyMask  = 0x2
)

// GetEmpty Data Buffer Empty Interrupt Enable
func (r *RegisterIntenclrType) GetEmpty() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldEmptyMask) != 0
}

// ClearEmpty Data Buffer Empty Interrupt Enable
//
// ClearEmpty clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEmpty() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldEmptyMask)
}

const (
	RegisterIntenclrFieldSyncrdyShift = 2
	RegisterIntenclrFieldSyncrdyMask  = 0x4
)

// GetSyncrdy Synchronization Ready Interrupt Enable
func (r *RegisterIntenclrType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldSyncrdyMask) != 0
}

// ClearSyncrdy Synchronization Ready Interrupt Enable
//
// ClearSyncrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldSyncrdyMask)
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
	RegisterIntensetFieldUnderrunShift = 0
	RegisterIntensetFieldUnderrunMask  = 0x1
)

// GetUnderrun Underrun Interrupt Enable
func (r *RegisterIntensetType) GetUnderrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldUnderrunMask) != 0
}

// SetUnderrun Underrun Interrupt Enable
//
// SetUnderrun sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetUnderrun() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldUnderrunMask)
}

const (
	RegisterIntensetFieldEmptyShift = 1
	RegisterIntensetFieldEmptyMask  = 0x2
)

// GetEmpty Data Buffer Empty Interrupt Enable
func (r *RegisterIntensetType) GetEmpty() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldEmptyMask) != 0
}

// SetEmpty Data Buffer Empty Interrupt Enable
//
// SetEmpty sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEmpty() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldEmptyMask)
}

const (
	RegisterIntensetFieldSyncrdyShift = 2
	RegisterIntensetFieldSyncrdyMask  = 0x4
)

// GetSyncrdy Synchronization Ready Interrupt Enable
func (r *RegisterIntensetType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldSyncrdyMask) != 0
}

// SetSyncrdy Synchronization Ready Interrupt Enable
//
// SetSyncrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldSyncrdyMask)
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
	RegisterIntflagFieldUnderrunShift = 0
	RegisterIntflagFieldUnderrunMask  = 0x1
)

// GetUnderrun Underrun
func (r *RegisterIntflagType) GetUnderrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldUnderrunMask) != 0
}

// ClearUnderrun Underrun
//
// ClearUnderrun clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearUnderrun() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldUnderrunMask)
}

const (
	RegisterIntflagFieldEmptyShift = 1
	RegisterIntflagFieldEmptyMask  = 0x2
)

// GetEmpty Data Buffer Empty
func (r *RegisterIntflagType) GetEmpty() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldEmptyMask) != 0
}

// ClearEmpty Data Buffer Empty
//
// ClearEmpty clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearEmpty() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldEmptyMask)
}

const (
	RegisterIntflagFieldSyncrdyShift = 2
	RegisterIntflagFieldSyncrdyMask  = 0x4
)

// GetSyncrdy Synchronization Ready
func (r *RegisterIntflagType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldSyncrdyMask) != 0
}

// ClearSyncrdy Synchronization Ready
//
// ClearSyncrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldSyncrdyMask)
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

// GetSyncbusy Synchronization Busy Status
func (r *RegisterStatusType) GetSyncbusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldSyncbusyMask) != 0
}

// RegisterDataType Data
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

// GetData Data value to be converted
func (r *RegisterDataType) GetData() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterDataFieldDataMask) >> RegisterDataFieldDataShift)
}

// SetData Data value to be converted
func (r *RegisterDataType) SetData(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDataFieldDataMask)|(uint16(value)<<RegisterDataFieldDataShift))
}

// RegisterDatabufType Data Buffer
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

// GetDatabuf Data Buffer
func (r *RegisterDatabufType) GetDatabuf() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterDatabufFieldDatabufMask) >> RegisterDatabufFieldDatabufShift)
}

// SetDatabuf Data Buffer
func (r *RegisterDatabufType) SetDatabuf(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDatabufFieldDatabufMask)|(uint16(value)<<RegisterDatabufFieldDatabufShift))
}
