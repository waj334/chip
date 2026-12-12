//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package freqm

import (
	"unsafe"
	"volatile"
)

var (
	Freqm = (*_freqm)(unsafe.Pointer(uintptr(0x40002c00)))
)

type _freqm struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	Cfga     RegisterCfgaType
	_        [4]byte
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Status   RegisterStatusType
	Syncbusy RegisterSyncbusyType
	Value    RegisterValueType
}

// RegisterCtrlaType Control A Register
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)&^mask)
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
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint8((*uint8)(r), RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), 0)
	}
}

// RegisterCtrlbType Control B Register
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
	RegisterCtrlbFieldStartShift = 0
	RegisterCtrlbFieldStartMask  = 0x1
)

// SetStart Start Measurement
func (r *RegisterCtrlbType) SetStart(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbFieldStartMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbFieldStartMask)
	}
}

// RegisterCfgaType Config A register
type RegisterCfgaType uint16

func (r *RegisterCfgaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCfgaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCfgaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCfgaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCfgaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCfgaFieldRefnumShift = 0
	RegisterCfgaFieldRefnumMask  = 0xff
)

// GetRefnum Number of Reference Clock Cycles
func (r *RegisterCfgaType) GetRefnum() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCfgaFieldRefnumMask) >> RegisterCfgaFieldRefnumShift)
}

// SetRefnum Number of Reference Clock Cycles
func (r *RegisterCfgaType) SetRefnum(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCfgaFieldRefnumMask)|(uint16(value)<<RegisterCfgaFieldRefnumShift))
}

// RegisterIntenclrType Interrupt Enable Clear Register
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
	RegisterIntenclrFieldDoneShift = 0
	RegisterIntenclrFieldDoneMask  = 0x1
)

// GetDone Measurement Done Interrupt Enable
func (r *RegisterIntenclrType) GetDone() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldDoneMask) != 0
}

// ClearDone Measurement Done Interrupt Enable
//
// ClearDone clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDone() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldDoneMask)
}

// RegisterIntensetType Interrupt Enable Set Register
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
	RegisterIntensetFieldDoneShift = 0
	RegisterIntensetFieldDoneMask  = 0x1
)

// GetDone Measurement Done Interrupt Enable
func (r *RegisterIntensetType) GetDone() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldDoneMask) != 0
}

// SetDone Measurement Done Interrupt Enable
//
// SetDone sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDone() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldDoneMask)
}

// RegisterIntflagType Interrupt Flag Register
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
	RegisterIntflagFieldDoneShift = 0
	RegisterIntflagFieldDoneMask  = 0x1
)

// GetDone Measurement Done
func (r *RegisterIntflagType) GetDone() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldDoneMask) != 0
}

// ClearDone Measurement Done
//
// ClearDone clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDone() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldDoneMask)
}

// RegisterStatusType Status Register
type RegisterStatusType uint8

func (r *RegisterStatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterStatusType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterStatusType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterStatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldBusyShift = 0
	RegisterStatusFieldBusyMask  = 0x1
)

// GetBusy FREQM Status
func (r *RegisterStatusType) GetBusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldBusyMask) != 0
}

const (
	RegisterStatusFieldOvfShift = 1
	RegisterStatusFieldOvfMask  = 0x2
)

// GetOvf Sticky Count Value Overflow
func (r *RegisterStatusType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldOvfMask) != 0
}

// ClearOvf Sticky Count Value Overflow
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterStatusFieldOvfMask)
}

// RegisterSyncbusyType Synchronization Busy Register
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

// GetEnable Enable
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

// RegisterValueType Count Value Register
type RegisterValueType uint32

func (r *RegisterValueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterValueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterValueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterValueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterValueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterValueFieldValueShift = 0
	RegisterValueFieldValueMask  = 0xffffff
)

// GetValue Measurement Value
func (r *RegisterValueType) GetValue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterValueFieldValueMask) >> RegisterValueFieldValueShift)
}
