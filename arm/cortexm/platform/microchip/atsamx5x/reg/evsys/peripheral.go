//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package evsys

import (
	"unsafe"
	"volatile"
)

var (
	Evsys = (*_evsys)(unsafe.Pointer(uintptr(0x4100e000)))
)

type _evsys struct {
	Ctrla     RegisterCtrlaType
	_         [3]byte
	Swevt     RegisterSwevtType
	Prictrl   RegisterPrictrlType
	_         [7]byte
	Intpend   RegisterIntpendType
	_         [2]byte
	Intstatus RegisterIntstatusType
	Busych    RegisterBusychType
	Readyusr  RegisterReadyusrType
	Channel   [32]_subChannel
	User      [67]RegisterUserType
}

type _subChannel struct {
	Channel    RegisterChannelType
	Chintenclr RegisterChintenclrType
	Chintenset RegisterChintensetType
	Chintflag  RegisterChintflagType
	Chstatus   RegisterChstatusType
}

// RegisterCtrlaType Control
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
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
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
	volatile.StoreUint8((*uint8)(r), RegisterCtrlaFieldSwrstMask)
}

// RegisterSwevtType Software Event
type RegisterSwevtType uint32

func (r *RegisterSwevtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwevtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwevtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwevtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwevtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwevtFieldChannel0Shift = 0
	RegisterSwevtFieldChannel0Mask  = 0x1
)

// SetChannel0 Channel 0 Software Selection
func (r *RegisterSwevtType) SetChannel0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel0Mask)
	}
}

const (
	RegisterSwevtFieldChannel1Shift = 1
	RegisterSwevtFieldChannel1Mask  = 0x2
)

// SetChannel1 Channel 1 Software Selection
func (r *RegisterSwevtType) SetChannel1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel1Mask)
	}
}

const (
	RegisterSwevtFieldChannel2Shift = 2
	RegisterSwevtFieldChannel2Mask  = 0x4
)

// SetChannel2 Channel 2 Software Selection
func (r *RegisterSwevtType) SetChannel2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel2Mask)
	}
}

const (
	RegisterSwevtFieldChannel3Shift = 3
	RegisterSwevtFieldChannel3Mask  = 0x8
)

// SetChannel3 Channel 3 Software Selection
func (r *RegisterSwevtType) SetChannel3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel3Mask)
	}
}

const (
	RegisterSwevtFieldChannel4Shift = 4
	RegisterSwevtFieldChannel4Mask  = 0x10
)

// SetChannel4 Channel 4 Software Selection
func (r *RegisterSwevtType) SetChannel4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel4Mask)
	}
}

const (
	RegisterSwevtFieldChannel5Shift = 5
	RegisterSwevtFieldChannel5Mask  = 0x20
)

// SetChannel5 Channel 5 Software Selection
func (r *RegisterSwevtType) SetChannel5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel5Mask)
	}
}

const (
	RegisterSwevtFieldChannel6Shift = 6
	RegisterSwevtFieldChannel6Mask  = 0x40
)

// SetChannel6 Channel 6 Software Selection
func (r *RegisterSwevtType) SetChannel6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel6Mask)
	}
}

const (
	RegisterSwevtFieldChannel7Shift = 7
	RegisterSwevtFieldChannel7Mask  = 0x80
)

// SetChannel7 Channel 7 Software Selection
func (r *RegisterSwevtType) SetChannel7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel7Mask)
	}
}

const (
	RegisterSwevtFieldChannel8Shift = 8
	RegisterSwevtFieldChannel8Mask  = 0x100
)

// SetChannel8 Channel 8 Software Selection
func (r *RegisterSwevtType) SetChannel8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel8Mask)
	}
}

const (
	RegisterSwevtFieldChannel9Shift = 9
	RegisterSwevtFieldChannel9Mask  = 0x200
)

// SetChannel9 Channel 9 Software Selection
func (r *RegisterSwevtType) SetChannel9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel9Mask)
	}
}

const (
	RegisterSwevtFieldChannel10Shift = 10
	RegisterSwevtFieldChannel10Mask  = 0x400
)

// SetChannel10 Channel 10 Software Selection
func (r *RegisterSwevtType) SetChannel10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel10Mask)
	}
}

const (
	RegisterSwevtFieldChannel11Shift = 11
	RegisterSwevtFieldChannel11Mask  = 0x800
)

// SetChannel11 Channel 11 Software Selection
func (r *RegisterSwevtType) SetChannel11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel11Mask)
	}
}

const (
	RegisterSwevtFieldChannel12Shift = 12
	RegisterSwevtFieldChannel12Mask  = 0x1000
)

// SetChannel12 Channel 12 Software Selection
func (r *RegisterSwevtType) SetChannel12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel12Mask)
	}
}

const (
	RegisterSwevtFieldChannel13Shift = 13
	RegisterSwevtFieldChannel13Mask  = 0x2000
)

// SetChannel13 Channel 13 Software Selection
func (r *RegisterSwevtType) SetChannel13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel13Mask)
	}
}

const (
	RegisterSwevtFieldChannel14Shift = 14
	RegisterSwevtFieldChannel14Mask  = 0x4000
)

// SetChannel14 Channel 14 Software Selection
func (r *RegisterSwevtType) SetChannel14(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel14Mask)
	}
}

const (
	RegisterSwevtFieldChannel15Shift = 15
	RegisterSwevtFieldChannel15Mask  = 0x8000
)

// SetChannel15 Channel 15 Software Selection
func (r *RegisterSwevtType) SetChannel15(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel15Mask)
	}
}

const (
	RegisterSwevtFieldChannel16Shift = 16
	RegisterSwevtFieldChannel16Mask  = 0x10000
)

// SetChannel16 Channel 16 Software Selection
func (r *RegisterSwevtType) SetChannel16(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel16Mask)
	}
}

const (
	RegisterSwevtFieldChannel17Shift = 17
	RegisterSwevtFieldChannel17Mask  = 0x20000
)

// SetChannel17 Channel 17 Software Selection
func (r *RegisterSwevtType) SetChannel17(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel17Mask)
	}
}

const (
	RegisterSwevtFieldChannel18Shift = 18
	RegisterSwevtFieldChannel18Mask  = 0x40000
)

// SetChannel18 Channel 18 Software Selection
func (r *RegisterSwevtType) SetChannel18(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel18Mask)
	}
}

const (
	RegisterSwevtFieldChannel19Shift = 19
	RegisterSwevtFieldChannel19Mask  = 0x80000
)

// SetChannel19 Channel 19 Software Selection
func (r *RegisterSwevtType) SetChannel19(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel19Mask)
	}
}

const (
	RegisterSwevtFieldChannel20Shift = 20
	RegisterSwevtFieldChannel20Mask  = 0x100000
)

// SetChannel20 Channel 20 Software Selection
func (r *RegisterSwevtType) SetChannel20(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel20Mask)
	}
}

const (
	RegisterSwevtFieldChannel21Shift = 21
	RegisterSwevtFieldChannel21Mask  = 0x200000
)

// SetChannel21 Channel 21 Software Selection
func (r *RegisterSwevtType) SetChannel21(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel21Mask)
	}
}

const (
	RegisterSwevtFieldChannel22Shift = 22
	RegisterSwevtFieldChannel22Mask  = 0x400000
)

// SetChannel22 Channel 22 Software Selection
func (r *RegisterSwevtType) SetChannel22(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel22Mask)
	}
}

const (
	RegisterSwevtFieldChannel23Shift = 23
	RegisterSwevtFieldChannel23Mask  = 0x800000
)

// SetChannel23 Channel 23 Software Selection
func (r *RegisterSwevtType) SetChannel23(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel23Mask)
	}
}

const (
	RegisterSwevtFieldChannel24Shift = 24
	RegisterSwevtFieldChannel24Mask  = 0x1000000
)

// SetChannel24 Channel 24 Software Selection
func (r *RegisterSwevtType) SetChannel24(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel24Mask)
	}
}

const (
	RegisterSwevtFieldChannel25Shift = 25
	RegisterSwevtFieldChannel25Mask  = 0x2000000
)

// SetChannel25 Channel 25 Software Selection
func (r *RegisterSwevtType) SetChannel25(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel25Mask)
	}
}

const (
	RegisterSwevtFieldChannel26Shift = 26
	RegisterSwevtFieldChannel26Mask  = 0x4000000
)

// SetChannel26 Channel 26 Software Selection
func (r *RegisterSwevtType) SetChannel26(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel26Mask)
	}
}

const (
	RegisterSwevtFieldChannel27Shift = 27
	RegisterSwevtFieldChannel27Mask  = 0x8000000
)

// SetChannel27 Channel 27 Software Selection
func (r *RegisterSwevtType) SetChannel27(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel27Mask)
	}
}

const (
	RegisterSwevtFieldChannel28Shift = 28
	RegisterSwevtFieldChannel28Mask  = 0x10000000
)

// SetChannel28 Channel 28 Software Selection
func (r *RegisterSwevtType) SetChannel28(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel28Mask)
	}
}

const (
	RegisterSwevtFieldChannel29Shift = 29
	RegisterSwevtFieldChannel29Mask  = 0x20000000
)

// SetChannel29 Channel 29 Software Selection
func (r *RegisterSwevtType) SetChannel29(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel29Mask)
	}
}

const (
	RegisterSwevtFieldChannel30Shift = 30
	RegisterSwevtFieldChannel30Mask  = 0x40000000
)

// SetChannel30 Channel 30 Software Selection
func (r *RegisterSwevtType) SetChannel30(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel30Mask)
	}
}

const (
	RegisterSwevtFieldChannel31Shift = 31
	RegisterSwevtFieldChannel31Mask  = 0x80000000
)

// SetChannel31 Channel 31 Software Selection
func (r *RegisterSwevtType) SetChannel31(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwevtFieldChannel31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwevtFieldChannel31Mask)
	}
}

// RegisterPrictrlType Priority Control
type RegisterPrictrlType uint8

func (r *RegisterPrictrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPrictrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPrictrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPrictrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPrictrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterPrictrlFieldPriShift = 0
	RegisterPrictrlFieldPriMask  = 0xf
)

// GetPri Channel Priority Number
func (r *RegisterPrictrlType) GetPri() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterPrictrlFieldPriMask) >> RegisterPrictrlFieldPriShift)
}

// SetPri Channel Priority Number
func (r *RegisterPrictrlType) SetPri(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPrictrlFieldPriMask)|(uint8(value)<<RegisterPrictrlFieldPriShift))
}

const (
	RegisterPrictrlFieldRrenShift = 7
	RegisterPrictrlFieldRrenMask  = 0x80
)

// GetRren Round-Robin Scheduling Enable
func (r *RegisterPrictrlType) GetRren() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPrictrlFieldRrenMask) != 0
}

// SetRren Round-Robin Scheduling Enable
func (r *RegisterPrictrlType) SetRren(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPrictrlFieldRrenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPrictrlFieldRrenMask)
	}
}

// RegisterIntpendType Channel Pending Interrupt
type RegisterIntpendType uint16

func (r *RegisterIntpendType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntpendType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntpendType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntpendType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf)&^mask)
}

func (r *RegisterIntpendType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntpendFieldIdShift = 0
	RegisterIntpendFieldIdMask  = 0xf
)

// GetId Channel ID
func (r *RegisterIntpendType) GetId() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldIdMask) >> RegisterIntpendFieldIdShift)
}

// SetId Channel ID
func (r *RegisterIntpendType) SetId(value uint8) {
	volatile.StoreUint16((*uint16)(r), (uint16(value) << RegisterIntpendFieldIdShift))
}

const (
	RegisterIntpendFieldOvrShift = 8
	RegisterIntpendFieldOvrMask  = 0x100
)

// GetOvr Channel Overrun
func (r *RegisterIntpendType) GetOvr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldOvrMask) != 0
}

// ClearOvr Channel Overrun
//
// ClearOvr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntpendType) ClearOvr() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf)|RegisterIntpendFieldOvrMask)
}

const (
	RegisterIntpendFieldEvdShift = 9
	RegisterIntpendFieldEvdMask  = 0x200
)

// GetEvd Channel Event Detected
func (r *RegisterIntpendType) GetEvd() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldEvdMask) != 0
}

// ClearEvd Channel Event Detected
//
// ClearEvd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntpendType) ClearEvd() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf)|RegisterIntpendFieldEvdMask)
}

const (
	RegisterIntpendFieldReadyShift = 14
	RegisterIntpendFieldReadyMask  = 0x4000
)

// GetReady Ready
func (r *RegisterIntpendType) GetReady() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldReadyMask) != 0
}

const (
	RegisterIntpendFieldBusyShift = 15
	RegisterIntpendFieldBusyMask  = 0x8000
)

// GetBusy Busy
func (r *RegisterIntpendType) GetBusy() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldBusyMask) != 0
}

// RegisterIntstatusType Interrupt Status
type RegisterIntstatusType uint32

func (r *RegisterIntstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstatusFieldChint0Shift = 0
	RegisterIntstatusFieldChint0Mask  = 0x1
)

// GetChint0 Channel 0 Pending Interrupt
func (r *RegisterIntstatusType) GetChint0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint0Mask) != 0
}

const (
	RegisterIntstatusFieldChint1Shift = 1
	RegisterIntstatusFieldChint1Mask  = 0x2
)

// GetChint1 Channel 1 Pending Interrupt
func (r *RegisterIntstatusType) GetChint1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint1Mask) != 0
}

const (
	RegisterIntstatusFieldChint2Shift = 2
	RegisterIntstatusFieldChint2Mask  = 0x4
)

// GetChint2 Channel 2 Pending Interrupt
func (r *RegisterIntstatusType) GetChint2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint2Mask) != 0
}

const (
	RegisterIntstatusFieldChint3Shift = 3
	RegisterIntstatusFieldChint3Mask  = 0x8
)

// GetChint3 Channel 3 Pending Interrupt
func (r *RegisterIntstatusType) GetChint3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint3Mask) != 0
}

const (
	RegisterIntstatusFieldChint4Shift = 4
	RegisterIntstatusFieldChint4Mask  = 0x10
)

// GetChint4 Channel 4 Pending Interrupt
func (r *RegisterIntstatusType) GetChint4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint4Mask) != 0
}

const (
	RegisterIntstatusFieldChint5Shift = 5
	RegisterIntstatusFieldChint5Mask  = 0x20
)

// GetChint5 Channel 5 Pending Interrupt
func (r *RegisterIntstatusType) GetChint5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint5Mask) != 0
}

const (
	RegisterIntstatusFieldChint6Shift = 6
	RegisterIntstatusFieldChint6Mask  = 0x40
)

// GetChint6 Channel 6 Pending Interrupt
func (r *RegisterIntstatusType) GetChint6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint6Mask) != 0
}

const (
	RegisterIntstatusFieldChint7Shift = 7
	RegisterIntstatusFieldChint7Mask  = 0x80
)

// GetChint7 Channel 7 Pending Interrupt
func (r *RegisterIntstatusType) GetChint7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint7Mask) != 0
}

const (
	RegisterIntstatusFieldChint8Shift = 8
	RegisterIntstatusFieldChint8Mask  = 0x100
)

// GetChint8 Channel 8 Pending Interrupt
func (r *RegisterIntstatusType) GetChint8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint8Mask) != 0
}

const (
	RegisterIntstatusFieldChint9Shift = 9
	RegisterIntstatusFieldChint9Mask  = 0x200
)

// GetChint9 Channel 9 Pending Interrupt
func (r *RegisterIntstatusType) GetChint9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint9Mask) != 0
}

const (
	RegisterIntstatusFieldChint10Shift = 10
	RegisterIntstatusFieldChint10Mask  = 0x400
)

// GetChint10 Channel 10 Pending Interrupt
func (r *RegisterIntstatusType) GetChint10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint10Mask) != 0
}

const (
	RegisterIntstatusFieldChint11Shift = 11
	RegisterIntstatusFieldChint11Mask  = 0x800
)

// GetChint11 Channel 11 Pending Interrupt
func (r *RegisterIntstatusType) GetChint11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint11Mask) != 0
}

// RegisterBusychType Busy Channels
type RegisterBusychType uint32

func (r *RegisterBusychType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBusychType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBusychType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBusychType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBusychType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBusychFieldBusych0Shift = 0
	RegisterBusychFieldBusych0Mask  = 0x1
)

// GetBusych0 Busy Channel 0
func (r *RegisterBusychType) GetBusych0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych0Mask) != 0
}

const (
	RegisterBusychFieldBusych1Shift = 1
	RegisterBusychFieldBusych1Mask  = 0x2
)

// GetBusych1 Busy Channel 1
func (r *RegisterBusychType) GetBusych1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych1Mask) != 0
}

const (
	RegisterBusychFieldBusych2Shift = 2
	RegisterBusychFieldBusych2Mask  = 0x4
)

// GetBusych2 Busy Channel 2
func (r *RegisterBusychType) GetBusych2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych2Mask) != 0
}

const (
	RegisterBusychFieldBusych3Shift = 3
	RegisterBusychFieldBusych3Mask  = 0x8
)

// GetBusych3 Busy Channel 3
func (r *RegisterBusychType) GetBusych3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych3Mask) != 0
}

const (
	RegisterBusychFieldBusych4Shift = 4
	RegisterBusychFieldBusych4Mask  = 0x10
)

// GetBusych4 Busy Channel 4
func (r *RegisterBusychType) GetBusych4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych4Mask) != 0
}

const (
	RegisterBusychFieldBusych5Shift = 5
	RegisterBusychFieldBusych5Mask  = 0x20
)

// GetBusych5 Busy Channel 5
func (r *RegisterBusychType) GetBusych5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych5Mask) != 0
}

const (
	RegisterBusychFieldBusych6Shift = 6
	RegisterBusychFieldBusych6Mask  = 0x40
)

// GetBusych6 Busy Channel 6
func (r *RegisterBusychType) GetBusych6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych6Mask) != 0
}

const (
	RegisterBusychFieldBusych7Shift = 7
	RegisterBusychFieldBusych7Mask  = 0x80
)

// GetBusych7 Busy Channel 7
func (r *RegisterBusychType) GetBusych7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych7Mask) != 0
}

const (
	RegisterBusychFieldBusych8Shift = 8
	RegisterBusychFieldBusych8Mask  = 0x100
)

// GetBusych8 Busy Channel 8
func (r *RegisterBusychType) GetBusych8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych8Mask) != 0
}

const (
	RegisterBusychFieldBusych9Shift = 9
	RegisterBusychFieldBusych9Mask  = 0x200
)

// GetBusych9 Busy Channel 9
func (r *RegisterBusychType) GetBusych9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych9Mask) != 0
}

const (
	RegisterBusychFieldBusych10Shift = 10
	RegisterBusychFieldBusych10Mask  = 0x400
)

// GetBusych10 Busy Channel 10
func (r *RegisterBusychType) GetBusych10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych10Mask) != 0
}

const (
	RegisterBusychFieldBusych11Shift = 11
	RegisterBusychFieldBusych11Mask  = 0x800
)

// GetBusych11 Busy Channel 11
func (r *RegisterBusychType) GetBusych11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych11Mask) != 0
}

// RegisterReadyusrType Ready Users
type RegisterReadyusrType uint32

func (r *RegisterReadyusrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReadyusrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReadyusrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReadyusrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReadyusrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReadyusrFieldReadyusr0Shift = 0
	RegisterReadyusrFieldReadyusr0Mask  = 0x1
)

// GetReadyusr0 Ready User for Channel 0
func (r *RegisterReadyusrType) GetReadyusr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr0Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr1Shift = 1
	RegisterReadyusrFieldReadyusr1Mask  = 0x2
)

// GetReadyusr1 Ready User for Channel 1
func (r *RegisterReadyusrType) GetReadyusr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr1Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr2Shift = 2
	RegisterReadyusrFieldReadyusr2Mask  = 0x4
)

// GetReadyusr2 Ready User for Channel 2
func (r *RegisterReadyusrType) GetReadyusr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr2Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr3Shift = 3
	RegisterReadyusrFieldReadyusr3Mask  = 0x8
)

// GetReadyusr3 Ready User for Channel 3
func (r *RegisterReadyusrType) GetReadyusr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr3Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr4Shift = 4
	RegisterReadyusrFieldReadyusr4Mask  = 0x10
)

// GetReadyusr4 Ready User for Channel 4
func (r *RegisterReadyusrType) GetReadyusr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr4Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr5Shift = 5
	RegisterReadyusrFieldReadyusr5Mask  = 0x20
)

// GetReadyusr5 Ready User for Channel 5
func (r *RegisterReadyusrType) GetReadyusr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr5Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr6Shift = 6
	RegisterReadyusrFieldReadyusr6Mask  = 0x40
)

// GetReadyusr6 Ready User for Channel 6
func (r *RegisterReadyusrType) GetReadyusr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr6Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr7Shift = 7
	RegisterReadyusrFieldReadyusr7Mask  = 0x80
)

// GetReadyusr7 Ready User for Channel 7
func (r *RegisterReadyusrType) GetReadyusr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr7Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr8Shift = 8
	RegisterReadyusrFieldReadyusr8Mask  = 0x100
)

// GetReadyusr8 Ready User for Channel 8
func (r *RegisterReadyusrType) GetReadyusr8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr8Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr9Shift = 9
	RegisterReadyusrFieldReadyusr9Mask  = 0x200
)

// GetReadyusr9 Ready User for Channel 9
func (r *RegisterReadyusrType) GetReadyusr9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr9Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr10Shift = 10
	RegisterReadyusrFieldReadyusr10Mask  = 0x400
)

// GetReadyusr10 Ready User for Channel 10
func (r *RegisterReadyusrType) GetReadyusr10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr10Mask) != 0
}

const (
	RegisterReadyusrFieldReadyusr11Shift = 11
	RegisterReadyusrFieldReadyusr11Mask  = 0x800
)

// GetReadyusr11 Ready User for Channel 11
func (r *RegisterReadyusrType) GetReadyusr11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyusrFieldReadyusr11Mask) != 0
}

// RegisterUserType User Multiplexer n
type RegisterUserType uint32

func (r *RegisterUserType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUserType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUserType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUserType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUserType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUserFieldChannelShift = 0
	RegisterUserFieldChannelMask  = 0x3f
)

// GetChannel Channel Event Selection
func (r *RegisterUserType) GetChannel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldChannelMask) >> RegisterUserFieldChannelShift)
}

// SetChannel Channel Event Selection
func (r *RegisterUserType) SetChannel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldChannelMask)|(uint32(value)<<RegisterUserFieldChannelShift))
}

// RegisterChannelType Channel n Control
type RegisterChannelType uint32

func (r *RegisterChannelType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChannelType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChannelType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChannelType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChannelType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChannelFieldEvgenShift = 0
	RegisterChannelFieldEvgenMask  = 0x7f
)

// GetEvgen Event Generator Selection
func (r *RegisterChannelType) GetEvgen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChannelFieldEvgenMask) >> RegisterChannelFieldEvgenShift)
}

// SetEvgen Event Generator Selection
func (r *RegisterChannelType) SetEvgen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelFieldEvgenMask)|(uint32(value)<<RegisterChannelFieldEvgenShift))
}

type RegisterChannelFieldPathEnumType uint8

const (
	// RegisterChannelFieldPathEnumSynchronous Synchronous path
	RegisterChannelFieldPathEnumSynchronous RegisterChannelFieldPathEnumType = 0x0

	// RegisterChannelFieldPathEnumResynchronized Resynchronized path
	RegisterChannelFieldPathEnumResynchronized RegisterChannelFieldPathEnumType = 0x1

	// RegisterChannelFieldPathEnumAsynchronous Asynchronous path
	RegisterChannelFieldPathEnumAsynchronous RegisterChannelFieldPathEnumType = 0x2

	RegisterChannelFieldPathShift = 8
	RegisterChannelFieldPathMask  = 0x300
)

// GetPath Path Selection
func (r *RegisterChannelType) GetPath() RegisterChannelFieldPathEnumType {
	return RegisterChannelFieldPathEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelFieldPathMask) >> RegisterChannelFieldPathShift)
}

// SetPath Path Selection
func (r *RegisterChannelType) SetPath(value RegisterChannelFieldPathEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelFieldPathMask)|(uint32(value)<<RegisterChannelFieldPathShift))
}

type RegisterChannelFieldEdgselEnumType uint8

const (
	// RegisterChannelFieldEdgselEnumNo_evt_output No event output when using the resynchronized or synchronous path
	RegisterChannelFieldEdgselEnumNo_evt_output RegisterChannelFieldEdgselEnumType = 0x0

	// RegisterChannelFieldEdgselEnumRising_edge Event detection only on the rising edge of the signal from the event generator when using the resynchronized or synchronous path
	RegisterChannelFieldEdgselEnumRising_edge RegisterChannelFieldEdgselEnumType = 0x1

	// RegisterChannelFieldEdgselEnumFalling_edge Event detection only on the falling edge of the signal from the event generator when using the resynchronized or synchronous path
	RegisterChannelFieldEdgselEnumFalling_edge RegisterChannelFieldEdgselEnumType = 0x2

	// RegisterChannelFieldEdgselEnumBoth_edges Event detection on rising and falling edges of the signal from the event generator when using the resynchronized or synchronous path
	RegisterChannelFieldEdgselEnumBoth_edges RegisterChannelFieldEdgselEnumType = 0x3

	RegisterChannelFieldEdgselShift = 10
	RegisterChannelFieldEdgselMask  = 0xc00
)

// GetEdgsel Edge Detection Selection
func (r *RegisterChannelType) GetEdgsel() RegisterChannelFieldEdgselEnumType {
	return RegisterChannelFieldEdgselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelFieldEdgselMask) >> RegisterChannelFieldEdgselShift)
}

// SetEdgsel Edge Detection Selection
func (r *RegisterChannelType) SetEdgsel(value RegisterChannelFieldEdgselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelFieldEdgselMask)|(uint32(value)<<RegisterChannelFieldEdgselShift))
}

const (
	RegisterChannelFieldRunstdbyShift = 14
	RegisterChannelFieldRunstdbyMask  = 0x4000
)

// GetRunstdby Run in standby
func (r *RegisterChannelType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChannelFieldRunstdbyMask) != 0
}

// SetRunstdby Run in standby
func (r *RegisterChannelType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChannelFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChannelFieldRunstdbyMask)
	}
}

const (
	RegisterChannelFieldOndemandShift = 15
	RegisterChannelFieldOndemandMask  = 0x8000
)

// GetOndemand Generic Clock On Demand
func (r *RegisterChannelType) GetOndemand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChannelFieldOndemandMask) != 0
}

// SetOndemand Generic Clock On Demand
func (r *RegisterChannelType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChannelFieldOndemandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChannelFieldOndemandMask)
	}
}

// RegisterChintenclrType Channel n Interrupt Enable Clear
type RegisterChintenclrType uint8

func (r *RegisterChintenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChintenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChintenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChintenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterChintenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChintenclrFieldOvrShift = 0
	RegisterChintenclrFieldOvrMask  = 0x1
)

// GetOvr Channel Overrun Interrupt Disable
func (r *RegisterChintenclrType) GetOvr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintenclrFieldOvrMask) != 0
}

// ClearOvr Channel Overrun Interrupt Disable
//
// ClearOvr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintenclrType) ClearOvr() {
	volatile.StoreUint8((*uint8)(r), RegisterChintenclrFieldOvrMask)
}

const (
	RegisterChintenclrFieldEvdShift = 1
	RegisterChintenclrFieldEvdMask  = 0x2
)

// GetEvd Channel Event Detected Interrupt Disable
func (r *RegisterChintenclrType) GetEvd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintenclrFieldEvdMask) != 0
}

// ClearEvd Channel Event Detected Interrupt Disable
//
// ClearEvd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintenclrType) ClearEvd() {
	volatile.StoreUint8((*uint8)(r), RegisterChintenclrFieldEvdMask)
}

// RegisterChintensetType Channel n Interrupt Enable Set
type RegisterChintensetType uint8

func (r *RegisterChintensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChintensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChintensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChintensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterChintensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChintensetFieldOvrShift = 0
	RegisterChintensetFieldOvrMask  = 0x1
)

// GetOvr Channel Overrun Interrupt Enable
func (r *RegisterChintensetType) GetOvr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintensetFieldOvrMask) != 0
}

// SetOvr Channel Overrun Interrupt Enable
//
// SetOvr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChintensetType) SetOvr() {
	volatile.StoreUint8((*uint8)(r), RegisterChintensetFieldOvrMask)
}

const (
	RegisterChintensetFieldEvdShift = 1
	RegisterChintensetFieldEvdMask  = 0x2
)

// GetEvd Channel Event Detected Interrupt Enable
func (r *RegisterChintensetType) GetEvd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintensetFieldEvdMask) != 0
}

// SetEvd Channel Event Detected Interrupt Enable
//
// SetEvd sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChintensetType) SetEvd() {
	volatile.StoreUint8((*uint8)(r), RegisterChintensetFieldEvdMask)
}

// RegisterChintflagType Channel n Interrupt Flag Status and Clear
type RegisterChintflagType uint8

func (r *RegisterChintflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChintflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChintflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChintflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterChintflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChintflagFieldOvrShift = 0
	RegisterChintflagFieldOvrMask  = 0x1
)

// GetOvr Channel Overrun
func (r *RegisterChintflagType) GetOvr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintflagFieldOvrMask) != 0
}

// ClearOvr Channel Overrun
//
// ClearOvr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintflagType) ClearOvr() {
	volatile.StoreUint8((*uint8)(r), RegisterChintflagFieldOvrMask)
}

const (
	RegisterChintflagFieldEvdShift = 1
	RegisterChintflagFieldEvdMask  = 0x2
)

// GetEvd Channel Event Detected
func (r *RegisterChintflagType) GetEvd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintflagFieldEvdMask) != 0
}

// ClearEvd Channel Event Detected
//
// ClearEvd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintflagType) ClearEvd() {
	volatile.StoreUint8((*uint8)(r), RegisterChintflagFieldEvdMask)
}

// RegisterChstatusType Channel n Status
type RegisterChstatusType uint8

func (r *RegisterChstatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChstatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterChstatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterChstatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterChstatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChstatusFieldRdyusrShift = 0
	RegisterChstatusFieldRdyusrMask  = 0x1
)

// GetRdyusr Ready User
func (r *RegisterChstatusType) GetRdyusr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChstatusFieldRdyusrMask) != 0
}

const (
	RegisterChstatusFieldBusychShift = 1
	RegisterChstatusFieldBusychMask  = 0x2
)

// GetBusych Busy Channel
func (r *RegisterChstatusType) GetBusych() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChstatusFieldBusychMask) != 0
}
