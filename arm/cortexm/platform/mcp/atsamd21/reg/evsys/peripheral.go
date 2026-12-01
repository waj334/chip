//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package evsys

import (
	"unsafe"
	"volatile"
)

var (
	Evsys = (*_evsys)(unsafe.Pointer(uintptr(0x42000400)))
)

type _evsys struct {
	Ctrl     RegisterCtrlType
	_        [3]byte
	Channel  RegisterChannelType
	User     RegisterUserType
	_        [2]byte
	Chstatus RegisterChstatusType
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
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
	RegisterCtrlFieldSwrstShift = 0
	RegisterCtrlFieldSwrstMask  = 0x1
)

// SetSwrst Software Reset
func (r *RegisterCtrlType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldSwrstMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldSwrstMask)
	}
}

const (
	RegisterCtrlFieldGclkreqShift = 4
	RegisterCtrlFieldGclkreqMask  = 0x10
)

// SetGclkreq Generic Clock Requests
func (r *RegisterCtrlType) SetGclkreq(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldGclkreqMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldGclkreqMask)
	}
}

// RegisterChannelType Channel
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
	RegisterChannelFieldChannelShift = 0
	RegisterChannelFieldChannelMask  = 0xf
)

// GetChannel Channel Selection
func (r *RegisterChannelType) GetChannel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChannelFieldChannelMask) >> RegisterChannelFieldChannelShift)
}

// SetChannel Channel Selection
func (r *RegisterChannelType) SetChannel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelFieldChannelMask)|(uint32(value)<<RegisterChannelFieldChannelShift))
}

const (
	RegisterChannelFieldSwevtShift = 8
	RegisterChannelFieldSwevtMask  = 0x100
)

// GetSwevt Software Event
func (r *RegisterChannelType) GetSwevt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChannelFieldSwevtMask) != 0
}

// SetSwevt Software Event
func (r *RegisterChannelType) SetSwevt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChannelFieldSwevtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChannelFieldSwevtMask)
	}
}

const (
	RegisterChannelFieldEvgenShift = 16
	RegisterChannelFieldEvgenMask  = 0x7f0000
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

	RegisterChannelFieldPathShift = 24
	RegisterChannelFieldPathMask  = 0x3000000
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

	RegisterChannelFieldEdgselShift = 26
	RegisterChannelFieldEdgselMask  = 0xc000000
)

// GetEdgsel Edge Detection Selection
func (r *RegisterChannelType) GetEdgsel() RegisterChannelFieldEdgselEnumType {
	return RegisterChannelFieldEdgselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelFieldEdgselMask) >> RegisterChannelFieldEdgselShift)
}

// SetEdgsel Edge Detection Selection
func (r *RegisterChannelType) SetEdgsel(value RegisterChannelFieldEdgselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelFieldEdgselMask)|(uint32(value)<<RegisterChannelFieldEdgselShift))
}

// RegisterUserType User Multiplexer
type RegisterUserType uint16

func (r *RegisterUserType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterUserType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterUserType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterUserType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterUserType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterUserFieldUserShift = 0
	RegisterUserFieldUserMask  = 0x1f
)

// GetUser User Multiplexer Selection
func (r *RegisterUserType) GetUser() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterUserFieldUserMask) >> RegisterUserFieldUserShift)
}

// SetUser User Multiplexer Selection
func (r *RegisterUserType) SetUser(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterUserFieldUserMask)|(uint16(value)<<RegisterUserFieldUserShift))
}

type RegisterUserFieldChannelEnumType uint8

const (
	// RegisterUserFieldChannelEnumV_0 No Channel Output Selected
	RegisterUserFieldChannelEnumV_0 RegisterUserFieldChannelEnumType = 0x0

	RegisterUserFieldChannelShift = 8
	RegisterUserFieldChannelMask  = 0x1f00
)

// GetChannel Channel Event Selection
func (r *RegisterUserType) GetChannel() RegisterUserFieldChannelEnumType {
	return RegisterUserFieldChannelEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterUserFieldChannelMask) >> RegisterUserFieldChannelShift)
}

// SetChannel Channel Event Selection
func (r *RegisterUserType) SetChannel(value RegisterUserFieldChannelEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterUserFieldChannelMask)|(uint16(value)<<RegisterUserFieldChannelShift))
}

// RegisterChstatusType Channel Status
type RegisterChstatusType uint32

func (r *RegisterChstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChstatusFieldUsrrdy0Shift = 0
	RegisterChstatusFieldUsrrdy0Mask  = 0x1
)

// GetUsrrdy0 Channel 0 User Ready
func (r *RegisterChstatusType) GetUsrrdy0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy0Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy1Shift = 1
	RegisterChstatusFieldUsrrdy1Mask  = 0x2
)

// GetUsrrdy1 Channel 1 User Ready
func (r *RegisterChstatusType) GetUsrrdy1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy1Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy2Shift = 2
	RegisterChstatusFieldUsrrdy2Mask  = 0x4
)

// GetUsrrdy2 Channel 2 User Ready
func (r *RegisterChstatusType) GetUsrrdy2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy2Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy3Shift = 3
	RegisterChstatusFieldUsrrdy3Mask  = 0x8
)

// GetUsrrdy3 Channel 3 User Ready
func (r *RegisterChstatusType) GetUsrrdy3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy3Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy4Shift = 4
	RegisterChstatusFieldUsrrdy4Mask  = 0x10
)

// GetUsrrdy4 Channel 4 User Ready
func (r *RegisterChstatusType) GetUsrrdy4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy4Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy5Shift = 5
	RegisterChstatusFieldUsrrdy5Mask  = 0x20
)

// GetUsrrdy5 Channel 5 User Ready
func (r *RegisterChstatusType) GetUsrrdy5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy5Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy6Shift = 6
	RegisterChstatusFieldUsrrdy6Mask  = 0x40
)

// GetUsrrdy6 Channel 6 User Ready
func (r *RegisterChstatusType) GetUsrrdy6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy6Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy7Shift = 7
	RegisterChstatusFieldUsrrdy7Mask  = 0x80
)

// GetUsrrdy7 Channel 7 User Ready
func (r *RegisterChstatusType) GetUsrrdy7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy7Mask) != 0
}

const (
	RegisterChstatusFieldChbusy0Shift = 8
	RegisterChstatusFieldChbusy0Mask  = 0x100
)

// GetChbusy0 Channel 0 Busy
func (r *RegisterChstatusType) GetChbusy0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy0Mask) != 0
}

const (
	RegisterChstatusFieldChbusy1Shift = 9
	RegisterChstatusFieldChbusy1Mask  = 0x200
)

// GetChbusy1 Channel 1 Busy
func (r *RegisterChstatusType) GetChbusy1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy1Mask) != 0
}

const (
	RegisterChstatusFieldChbusy2Shift = 10
	RegisterChstatusFieldChbusy2Mask  = 0x400
)

// GetChbusy2 Channel 2 Busy
func (r *RegisterChstatusType) GetChbusy2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy2Mask) != 0
}

const (
	RegisterChstatusFieldChbusy3Shift = 11
	RegisterChstatusFieldChbusy3Mask  = 0x800
)

// GetChbusy3 Channel 3 Busy
func (r *RegisterChstatusType) GetChbusy3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy3Mask) != 0
}

const (
	RegisterChstatusFieldChbusy4Shift = 12
	RegisterChstatusFieldChbusy4Mask  = 0x1000
)

// GetChbusy4 Channel 4 Busy
func (r *RegisterChstatusType) GetChbusy4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy4Mask) != 0
}

const (
	RegisterChstatusFieldChbusy5Shift = 13
	RegisterChstatusFieldChbusy5Mask  = 0x2000
)

// GetChbusy5 Channel 5 Busy
func (r *RegisterChstatusType) GetChbusy5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy5Mask) != 0
}

const (
	RegisterChstatusFieldChbusy6Shift = 14
	RegisterChstatusFieldChbusy6Mask  = 0x4000
)

// GetChbusy6 Channel 6 Busy
func (r *RegisterChstatusType) GetChbusy6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy6Mask) != 0
}

const (
	RegisterChstatusFieldChbusy7Shift = 15
	RegisterChstatusFieldChbusy7Mask  = 0x8000
)

// GetChbusy7 Channel 7 Busy
func (r *RegisterChstatusType) GetChbusy7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy7Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy8Shift = 16
	RegisterChstatusFieldUsrrdy8Mask  = 0x10000
)

// GetUsrrdy8 Channel 8 User Ready
func (r *RegisterChstatusType) GetUsrrdy8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy8Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy9Shift = 17
	RegisterChstatusFieldUsrrdy9Mask  = 0x20000
)

// GetUsrrdy9 Channel 9 User Ready
func (r *RegisterChstatusType) GetUsrrdy9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy9Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy10Shift = 18
	RegisterChstatusFieldUsrrdy10Mask  = 0x40000
)

// GetUsrrdy10 Channel 10 User Ready
func (r *RegisterChstatusType) GetUsrrdy10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy10Mask) != 0
}

const (
	RegisterChstatusFieldUsrrdy11Shift = 19
	RegisterChstatusFieldUsrrdy11Mask  = 0x80000
)

// GetUsrrdy11 Channel 11 User Ready
func (r *RegisterChstatusType) GetUsrrdy11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldUsrrdy11Mask) != 0
}

const (
	RegisterChstatusFieldChbusy8Shift = 24
	RegisterChstatusFieldChbusy8Mask  = 0x1000000
)

// GetChbusy8 Channel 8 Busy
func (r *RegisterChstatusType) GetChbusy8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy8Mask) != 0
}

const (
	RegisterChstatusFieldChbusy9Shift = 25
	RegisterChstatusFieldChbusy9Mask  = 0x2000000
)

// GetChbusy9 Channel 9 Busy
func (r *RegisterChstatusType) GetChbusy9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy9Mask) != 0
}

const (
	RegisterChstatusFieldChbusy10Shift = 26
	RegisterChstatusFieldChbusy10Mask  = 0x4000000
)

// GetChbusy10 Channel 10 Busy
func (r *RegisterChstatusType) GetChbusy10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy10Mask) != 0
}

const (
	RegisterChstatusFieldChbusy11Shift = 27
	RegisterChstatusFieldChbusy11Mask  = 0x8000000
)

// GetChbusy11 Channel 11 Busy
func (r *RegisterChstatusType) GetChbusy11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldChbusy11Mask) != 0
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldOvr0Shift = 0
	RegisterIntenclrFieldOvr0Mask  = 0x1
)

// GetOvr0 Channel 0 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr0Mask) != 0
}

// SetOvr0 Channel 0 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr0Mask)
	}
}

const (
	RegisterIntenclrFieldOvr1Shift = 1
	RegisterIntenclrFieldOvr1Mask  = 0x2
)

// GetOvr1 Channel 1 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr1Mask) != 0
}

// SetOvr1 Channel 1 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr1Mask)
	}
}

const (
	RegisterIntenclrFieldOvr2Shift = 2
	RegisterIntenclrFieldOvr2Mask  = 0x4
)

// GetOvr2 Channel 2 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr2Mask) != 0
}

// SetOvr2 Channel 2 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr2Mask)
	}
}

const (
	RegisterIntenclrFieldOvr3Shift = 3
	RegisterIntenclrFieldOvr3Mask  = 0x8
)

// GetOvr3 Channel 3 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr3Mask) != 0
}

// SetOvr3 Channel 3 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr3Mask)
	}
}

const (
	RegisterIntenclrFieldOvr4Shift = 4
	RegisterIntenclrFieldOvr4Mask  = 0x10
)

// GetOvr4 Channel 4 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr4Mask) != 0
}

// SetOvr4 Channel 4 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr4Mask)
	}
}

const (
	RegisterIntenclrFieldOvr5Shift = 5
	RegisterIntenclrFieldOvr5Mask  = 0x20
)

// GetOvr5 Channel 5 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr5Mask) != 0
}

// SetOvr5 Channel 5 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr5Mask)
	}
}

const (
	RegisterIntenclrFieldOvr6Shift = 6
	RegisterIntenclrFieldOvr6Mask  = 0x40
)

// GetOvr6 Channel 6 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr6Mask) != 0
}

// SetOvr6 Channel 6 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr6Mask)
	}
}

const (
	RegisterIntenclrFieldOvr7Shift = 7
	RegisterIntenclrFieldOvr7Mask  = 0x80
)

// GetOvr7 Channel 7 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr7Mask) != 0
}

// SetOvr7 Channel 7 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr7Mask)
	}
}

const (
	RegisterIntenclrFieldEvd0Shift = 8
	RegisterIntenclrFieldEvd0Mask  = 0x100
)

// GetEvd0 Channel 0 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd0Mask) != 0
}

// SetEvd0 Channel 0 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd0Mask)
	}
}

const (
	RegisterIntenclrFieldEvd1Shift = 9
	RegisterIntenclrFieldEvd1Mask  = 0x200
)

// GetEvd1 Channel 1 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd1Mask) != 0
}

// SetEvd1 Channel 1 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd1Mask)
	}
}

const (
	RegisterIntenclrFieldEvd2Shift = 10
	RegisterIntenclrFieldEvd2Mask  = 0x400
)

// GetEvd2 Channel 2 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd2Mask) != 0
}

// SetEvd2 Channel 2 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd2Mask)
	}
}

const (
	RegisterIntenclrFieldEvd3Shift = 11
	RegisterIntenclrFieldEvd3Mask  = 0x800
)

// GetEvd3 Channel 3 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd3Mask) != 0
}

// SetEvd3 Channel 3 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd3Mask)
	}
}

const (
	RegisterIntenclrFieldEvd4Shift = 12
	RegisterIntenclrFieldEvd4Mask  = 0x1000
)

// GetEvd4 Channel 4 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd4Mask) != 0
}

// SetEvd4 Channel 4 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd4Mask)
	}
}

const (
	RegisterIntenclrFieldEvd5Shift = 13
	RegisterIntenclrFieldEvd5Mask  = 0x2000
)

// GetEvd5 Channel 5 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd5Mask) != 0
}

// SetEvd5 Channel 5 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd5Mask)
	}
}

const (
	RegisterIntenclrFieldEvd6Shift = 14
	RegisterIntenclrFieldEvd6Mask  = 0x4000
)

// GetEvd6 Channel 6 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd6Mask) != 0
}

// SetEvd6 Channel 6 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd6Mask)
	}
}

const (
	RegisterIntenclrFieldEvd7Shift = 15
	RegisterIntenclrFieldEvd7Mask  = 0x8000
)

// GetEvd7 Channel 7 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd7Mask) != 0
}

// SetEvd7 Channel 7 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd7Mask)
	}
}

const (
	RegisterIntenclrFieldOvr8Shift = 16
	RegisterIntenclrFieldOvr8Mask  = 0x10000
)

// GetOvr8 Channel 8 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr8Mask) != 0
}

// SetOvr8 Channel 8 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr8Mask)
	}
}

const (
	RegisterIntenclrFieldOvr9Shift = 17
	RegisterIntenclrFieldOvr9Mask  = 0x20000
)

// GetOvr9 Channel 9 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr9Mask) != 0
}

// SetOvr9 Channel 9 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr9Mask)
	}
}

const (
	RegisterIntenclrFieldOvr10Shift = 18
	RegisterIntenclrFieldOvr10Mask  = 0x40000
)

// GetOvr10 Channel 10 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr10Mask) != 0
}

// SetOvr10 Channel 10 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr10Mask)
	}
}

const (
	RegisterIntenclrFieldOvr11Shift = 19
	RegisterIntenclrFieldOvr11Mask  = 0x80000
)

// GetOvr11 Channel 11 Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOvr11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvr11Mask) != 0
}

// SetOvr11 Channel 11 Overrun Interrupt Enable
func (r *RegisterIntenclrType) SetOvr11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvr11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvr11Mask)
	}
}

const (
	RegisterIntenclrFieldEvd8Shift = 24
	RegisterIntenclrFieldEvd8Mask  = 0x1000000
)

// GetEvd8 Channel 8 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd8Mask) != 0
}

// SetEvd8 Channel 8 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd8Mask)
	}
}

const (
	RegisterIntenclrFieldEvd9Shift = 25
	RegisterIntenclrFieldEvd9Mask  = 0x2000000
)

// GetEvd9 Channel 9 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd9Mask) != 0
}

// SetEvd9 Channel 9 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd9Mask)
	}
}

const (
	RegisterIntenclrFieldEvd10Shift = 26
	RegisterIntenclrFieldEvd10Mask  = 0x4000000
)

// GetEvd10 Channel 10 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd10Mask) != 0
}

// SetEvd10 Channel 10 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd10Mask)
	}
}

const (
	RegisterIntenclrFieldEvd11Shift = 27
	RegisterIntenclrFieldEvd11Mask  = 0x8000000
)

// GetEvd11 Channel 11 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) GetEvd11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEvd11Mask) != 0
}

// SetEvd11 Channel 11 Event Detection Interrupt Enable
func (r *RegisterIntenclrType) SetEvd11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEvd11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEvd11Mask)
	}
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint32

func (r *RegisterIntensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldOvr0Shift = 0
	RegisterIntensetFieldOvr0Mask  = 0x1
)

// GetOvr0 Channel 0 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr0Mask) != 0
}

// SetOvr0 Channel 0 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr0Mask)
	}
}

const (
	RegisterIntensetFieldOvr1Shift = 1
	RegisterIntensetFieldOvr1Mask  = 0x2
)

// GetOvr1 Channel 1 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr1Mask) != 0
}

// SetOvr1 Channel 1 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr1Mask)
	}
}

const (
	RegisterIntensetFieldOvr2Shift = 2
	RegisterIntensetFieldOvr2Mask  = 0x4
)

// GetOvr2 Channel 2 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr2Mask) != 0
}

// SetOvr2 Channel 2 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr2Mask)
	}
}

const (
	RegisterIntensetFieldOvr3Shift = 3
	RegisterIntensetFieldOvr3Mask  = 0x8
)

// GetOvr3 Channel 3 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr3Mask) != 0
}

// SetOvr3 Channel 3 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr3Mask)
	}
}

const (
	RegisterIntensetFieldOvr4Shift = 4
	RegisterIntensetFieldOvr4Mask  = 0x10
)

// GetOvr4 Channel 4 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr4Mask) != 0
}

// SetOvr4 Channel 4 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr4Mask)
	}
}

const (
	RegisterIntensetFieldOvr5Shift = 5
	RegisterIntensetFieldOvr5Mask  = 0x20
)

// GetOvr5 Channel 5 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr5Mask) != 0
}

// SetOvr5 Channel 5 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr5Mask)
	}
}

const (
	RegisterIntensetFieldOvr6Shift = 6
	RegisterIntensetFieldOvr6Mask  = 0x40
)

// GetOvr6 Channel 6 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr6Mask) != 0
}

// SetOvr6 Channel 6 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr6Mask)
	}
}

const (
	RegisterIntensetFieldOvr7Shift = 7
	RegisterIntensetFieldOvr7Mask  = 0x80
)

// GetOvr7 Channel 7 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr7Mask) != 0
}

// SetOvr7 Channel 7 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr7Mask)
	}
}

const (
	RegisterIntensetFieldEvd0Shift = 8
	RegisterIntensetFieldEvd0Mask  = 0x100
)

// GetEvd0 Channel 0 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd0Mask) != 0
}

// SetEvd0 Channel 0 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd0Mask)
	}
}

const (
	RegisterIntensetFieldEvd1Shift = 9
	RegisterIntensetFieldEvd1Mask  = 0x200
)

// GetEvd1 Channel 1 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd1Mask) != 0
}

// SetEvd1 Channel 1 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd1Mask)
	}
}

const (
	RegisterIntensetFieldEvd2Shift = 10
	RegisterIntensetFieldEvd2Mask  = 0x400
)

// GetEvd2 Channel 2 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd2Mask) != 0
}

// SetEvd2 Channel 2 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd2Mask)
	}
}

const (
	RegisterIntensetFieldEvd3Shift = 11
	RegisterIntensetFieldEvd3Mask  = 0x800
)

// GetEvd3 Channel 3 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd3Mask) != 0
}

// SetEvd3 Channel 3 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd3Mask)
	}
}

const (
	RegisterIntensetFieldEvd4Shift = 12
	RegisterIntensetFieldEvd4Mask  = 0x1000
)

// GetEvd4 Channel 4 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd4Mask) != 0
}

// SetEvd4 Channel 4 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd4Mask)
	}
}

const (
	RegisterIntensetFieldEvd5Shift = 13
	RegisterIntensetFieldEvd5Mask  = 0x2000
)

// GetEvd5 Channel 5 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd5Mask) != 0
}

// SetEvd5 Channel 5 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd5Mask)
	}
}

const (
	RegisterIntensetFieldEvd6Shift = 14
	RegisterIntensetFieldEvd6Mask  = 0x4000
)

// GetEvd6 Channel 6 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd6Mask) != 0
}

// SetEvd6 Channel 6 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd6Mask)
	}
}

const (
	RegisterIntensetFieldEvd7Shift = 15
	RegisterIntensetFieldEvd7Mask  = 0x8000
)

// GetEvd7 Channel 7 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd7Mask) != 0
}

// SetEvd7 Channel 7 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd7Mask)
	}
}

const (
	RegisterIntensetFieldOvr8Shift = 16
	RegisterIntensetFieldOvr8Mask  = 0x10000
)

// GetOvr8 Channel 8 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr8Mask) != 0
}

// SetOvr8 Channel 8 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr8Mask)
	}
}

const (
	RegisterIntensetFieldOvr9Shift = 17
	RegisterIntensetFieldOvr9Mask  = 0x20000
)

// GetOvr9 Channel 9 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr9Mask) != 0
}

// SetOvr9 Channel 9 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr9Mask)
	}
}

const (
	RegisterIntensetFieldOvr10Shift = 18
	RegisterIntensetFieldOvr10Mask  = 0x40000
)

// GetOvr10 Channel 10 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr10Mask) != 0
}

// SetOvr10 Channel 10 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr10Mask)
	}
}

const (
	RegisterIntensetFieldOvr11Shift = 19
	RegisterIntensetFieldOvr11Mask  = 0x80000
)

// GetOvr11 Channel 11 Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOvr11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvr11Mask) != 0
}

// SetOvr11 Channel 11 Overrun Interrupt Enable
func (r *RegisterIntensetType) SetOvr11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvr11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvr11Mask)
	}
}

const (
	RegisterIntensetFieldEvd8Shift = 24
	RegisterIntensetFieldEvd8Mask  = 0x1000000
)

// GetEvd8 Channel 8 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd8Mask) != 0
}

// SetEvd8 Channel 8 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd8Mask)
	}
}

const (
	RegisterIntensetFieldEvd9Shift = 25
	RegisterIntensetFieldEvd9Mask  = 0x2000000
)

// GetEvd9 Channel 9 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd9Mask) != 0
}

// SetEvd9 Channel 9 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd9Mask)
	}
}

const (
	RegisterIntensetFieldEvd10Shift = 26
	RegisterIntensetFieldEvd10Mask  = 0x4000000
)

// GetEvd10 Channel 10 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd10Mask) != 0
}

// SetEvd10 Channel 10 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd10Mask)
	}
}

const (
	RegisterIntensetFieldEvd11Shift = 27
	RegisterIntensetFieldEvd11Mask  = 0x8000000
)

// GetEvd11 Channel 11 Event Detection Interrupt Enable
func (r *RegisterIntensetType) GetEvd11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEvd11Mask) != 0
}

// SetEvd11 Channel 11 Event Detection Interrupt Enable
func (r *RegisterIntensetType) SetEvd11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEvd11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEvd11Mask)
	}
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint32

func (r *RegisterIntflagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntflagType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntflagType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntflagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldOvr0Shift = 0
	RegisterIntflagFieldOvr0Mask  = 0x1
)

// GetOvr0 Channel 0 Overrun
func (r *RegisterIntflagType) GetOvr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr0Mask) != 0
}

// SetOvr0 Channel 0 Overrun
func (r *RegisterIntflagType) SetOvr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr0Mask)
	}
}

const (
	RegisterIntflagFieldOvr1Shift = 1
	RegisterIntflagFieldOvr1Mask  = 0x2
)

// GetOvr1 Channel 1 Overrun
func (r *RegisterIntflagType) GetOvr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr1Mask) != 0
}

// SetOvr1 Channel 1 Overrun
func (r *RegisterIntflagType) SetOvr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr1Mask)
	}
}

const (
	RegisterIntflagFieldOvr2Shift = 2
	RegisterIntflagFieldOvr2Mask  = 0x4
)

// GetOvr2 Channel 2 Overrun
func (r *RegisterIntflagType) GetOvr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr2Mask) != 0
}

// SetOvr2 Channel 2 Overrun
func (r *RegisterIntflagType) SetOvr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr2Mask)
	}
}

const (
	RegisterIntflagFieldOvr3Shift = 3
	RegisterIntflagFieldOvr3Mask  = 0x8
)

// GetOvr3 Channel 3 Overrun
func (r *RegisterIntflagType) GetOvr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr3Mask) != 0
}

// SetOvr3 Channel 3 Overrun
func (r *RegisterIntflagType) SetOvr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr3Mask)
	}
}

const (
	RegisterIntflagFieldOvr4Shift = 4
	RegisterIntflagFieldOvr4Mask  = 0x10
)

// GetOvr4 Channel 4 Overrun
func (r *RegisterIntflagType) GetOvr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr4Mask) != 0
}

// SetOvr4 Channel 4 Overrun
func (r *RegisterIntflagType) SetOvr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr4Mask)
	}
}

const (
	RegisterIntflagFieldOvr5Shift = 5
	RegisterIntflagFieldOvr5Mask  = 0x20
)

// GetOvr5 Channel 5 Overrun
func (r *RegisterIntflagType) GetOvr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr5Mask) != 0
}

// SetOvr5 Channel 5 Overrun
func (r *RegisterIntflagType) SetOvr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr5Mask)
	}
}

const (
	RegisterIntflagFieldOvr6Shift = 6
	RegisterIntflagFieldOvr6Mask  = 0x40
)

// GetOvr6 Channel 6 Overrun
func (r *RegisterIntflagType) GetOvr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr6Mask) != 0
}

// SetOvr6 Channel 6 Overrun
func (r *RegisterIntflagType) SetOvr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr6Mask)
	}
}

const (
	RegisterIntflagFieldOvr7Shift = 7
	RegisterIntflagFieldOvr7Mask  = 0x80
)

// GetOvr7 Channel 7 Overrun
func (r *RegisterIntflagType) GetOvr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr7Mask) != 0
}

// SetOvr7 Channel 7 Overrun
func (r *RegisterIntflagType) SetOvr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr7Mask)
	}
}

const (
	RegisterIntflagFieldEvd0Shift = 8
	RegisterIntflagFieldEvd0Mask  = 0x100
)

// GetEvd0 Channel 0 Event Detection
func (r *RegisterIntflagType) GetEvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd0Mask) != 0
}

// SetEvd0 Channel 0 Event Detection
func (r *RegisterIntflagType) SetEvd0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd0Mask)
	}
}

const (
	RegisterIntflagFieldEvd1Shift = 9
	RegisterIntflagFieldEvd1Mask  = 0x200
)

// GetEvd1 Channel 1 Event Detection
func (r *RegisterIntflagType) GetEvd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd1Mask) != 0
}

// SetEvd1 Channel 1 Event Detection
func (r *RegisterIntflagType) SetEvd1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd1Mask)
	}
}

const (
	RegisterIntflagFieldEvd2Shift = 10
	RegisterIntflagFieldEvd2Mask  = 0x400
)

// GetEvd2 Channel 2 Event Detection
func (r *RegisterIntflagType) GetEvd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd2Mask) != 0
}

// SetEvd2 Channel 2 Event Detection
func (r *RegisterIntflagType) SetEvd2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd2Mask)
	}
}

const (
	RegisterIntflagFieldEvd3Shift = 11
	RegisterIntflagFieldEvd3Mask  = 0x800
)

// GetEvd3 Channel 3 Event Detection
func (r *RegisterIntflagType) GetEvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd3Mask) != 0
}

// SetEvd3 Channel 3 Event Detection
func (r *RegisterIntflagType) SetEvd3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd3Mask)
	}
}

const (
	RegisterIntflagFieldEvd4Shift = 12
	RegisterIntflagFieldEvd4Mask  = 0x1000
)

// GetEvd4 Channel 4 Event Detection
func (r *RegisterIntflagType) GetEvd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd4Mask) != 0
}

// SetEvd4 Channel 4 Event Detection
func (r *RegisterIntflagType) SetEvd4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd4Mask)
	}
}

const (
	RegisterIntflagFieldEvd5Shift = 13
	RegisterIntflagFieldEvd5Mask  = 0x2000
)

// GetEvd5 Channel 5 Event Detection
func (r *RegisterIntflagType) GetEvd5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd5Mask) != 0
}

// SetEvd5 Channel 5 Event Detection
func (r *RegisterIntflagType) SetEvd5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd5Mask)
	}
}

const (
	RegisterIntflagFieldEvd6Shift = 14
	RegisterIntflagFieldEvd6Mask  = 0x4000
)

// GetEvd6 Channel 6 Event Detection
func (r *RegisterIntflagType) GetEvd6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd6Mask) != 0
}

// SetEvd6 Channel 6 Event Detection
func (r *RegisterIntflagType) SetEvd6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd6Mask)
	}
}

const (
	RegisterIntflagFieldEvd7Shift = 15
	RegisterIntflagFieldEvd7Mask  = 0x8000
)

// GetEvd7 Channel 7 Event Detection
func (r *RegisterIntflagType) GetEvd7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd7Mask) != 0
}

// SetEvd7 Channel 7 Event Detection
func (r *RegisterIntflagType) SetEvd7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd7Mask)
	}
}

const (
	RegisterIntflagFieldOvr8Shift = 16
	RegisterIntflagFieldOvr8Mask  = 0x10000
)

// GetOvr8 Channel 8 Overrun
func (r *RegisterIntflagType) GetOvr8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr8Mask) != 0
}

// SetOvr8 Channel 8 Overrun
func (r *RegisterIntflagType) SetOvr8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr8Mask)
	}
}

const (
	RegisterIntflagFieldOvr9Shift = 17
	RegisterIntflagFieldOvr9Mask  = 0x20000
)

// GetOvr9 Channel 9 Overrun
func (r *RegisterIntflagType) GetOvr9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr9Mask) != 0
}

// SetOvr9 Channel 9 Overrun
func (r *RegisterIntflagType) SetOvr9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr9Mask)
	}
}

const (
	RegisterIntflagFieldOvr10Shift = 18
	RegisterIntflagFieldOvr10Mask  = 0x40000
)

// GetOvr10 Channel 10 Overrun
func (r *RegisterIntflagType) GetOvr10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr10Mask) != 0
}

// SetOvr10 Channel 10 Overrun
func (r *RegisterIntflagType) SetOvr10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr10Mask)
	}
}

const (
	RegisterIntflagFieldOvr11Shift = 19
	RegisterIntflagFieldOvr11Mask  = 0x80000
)

// GetOvr11 Channel 11 Overrun
func (r *RegisterIntflagType) GetOvr11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOvr11Mask) != 0
}

// SetOvr11 Channel 11 Overrun
func (r *RegisterIntflagType) SetOvr11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOvr11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOvr11Mask)
	}
}

const (
	RegisterIntflagFieldEvd8Shift = 24
	RegisterIntflagFieldEvd8Mask  = 0x1000000
)

// GetEvd8 Channel 8 Event Detection
func (r *RegisterIntflagType) GetEvd8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd8Mask) != 0
}

// SetEvd8 Channel 8 Event Detection
func (r *RegisterIntflagType) SetEvd8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd8Mask)
	}
}

const (
	RegisterIntflagFieldEvd9Shift = 25
	RegisterIntflagFieldEvd9Mask  = 0x2000000
)

// GetEvd9 Channel 9 Event Detection
func (r *RegisterIntflagType) GetEvd9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd9Mask) != 0
}

// SetEvd9 Channel 9 Event Detection
func (r *RegisterIntflagType) SetEvd9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd9Mask)
	}
}

const (
	RegisterIntflagFieldEvd10Shift = 26
	RegisterIntflagFieldEvd10Mask  = 0x4000000
)

// GetEvd10 Channel 10 Event Detection
func (r *RegisterIntflagType) GetEvd10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd10Mask) != 0
}

// SetEvd10 Channel 10 Event Detection
func (r *RegisterIntflagType) SetEvd10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd10Mask)
	}
}

const (
	RegisterIntflagFieldEvd11Shift = 27
	RegisterIntflagFieldEvd11Mask  = 0x8000000
)

// GetEvd11 Channel 11 Event Detection
func (r *RegisterIntflagType) GetEvd11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldEvd11Mask) != 0
}

// SetEvd11 Channel 11 Event Detection
func (r *RegisterIntflagType) SetEvd11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldEvd11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldEvd11Mask)
	}
}
