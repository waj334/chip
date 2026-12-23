//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package rtc_io

import (
	"unsafe"
	"volatile"
)

var (
	RtcIo = (*_rtcIo)(unsafe.Pointer(uintptr(0x3ff48400)))
)

type _rtcIo struct {
	Out         RegisterOutType
	Outw1ts     RegisterOutw1tsType
	Outw1tc     RegisterOutw1tcType
	Enable      RegisterEnableType
	Enablew1ts  RegisterEnablew1tsType
	Enablew1tc  RegisterEnablew1tcType
	Status      RegisterStatusType
	Statusw1ts  RegisterStatusw1tsType
	Statusw1tc  RegisterStatusw1tcType
	In          RegisterInType
	Pin         [18]RegisterPinType
	Rtcdebugsel RegisterRtcdebugselType
	Digpadhold  RegisterDigpadholdType
	Hallsens    RegisterHallsensType
	Sensorpads  RegisterSensorpadsType
	Adcpad      RegisterAdcpadType
	Paddac1     RegisterPaddac1Type
	Paddac2     RegisterPaddac2Type
	Xtal32kpad  RegisterXtal32kpadType
	Touchcfg    RegisterTouchcfgType
	Touchpad0   RegisterTouchpad0Type
	Touchpad1   RegisterTouchpad1Type
	Touchpad2   RegisterTouchpad2Type
	Touchpad3   RegisterTouchpad3Type
	Touchpad4   RegisterTouchpad4Type
	Touchpad5   RegisterTouchpad5Type
	Touchpad6   RegisterTouchpad6Type
	Touchpad7   RegisterTouchpad7Type
	Touchpad8   RegisterTouchpad8Type
	Touchpad9   RegisterTouchpad9Type
	Extwakeup0  RegisterExtwakeup0Type
	Xtlextctr   RegisterXtlextctrType
	Sari2cio    RegisterSari2cioType
	Date        RegisterDateType
}

type RegisterOutType uint32

func (r *RegisterOutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutFieldDataShift = 14
	RegisterOutFieldDataMask  = 0xffffc000
)

// GetData GPIO0~17 output value
func (r *RegisterOutType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldDataMask) >> RegisterOutFieldDataShift)
}

// SetData GPIO0~17 output value
func (r *RegisterOutType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldDataMask)|(uint32(value)<<RegisterOutFieldDataShift))
}

type RegisterOutw1tsType uint32

func (r *RegisterOutw1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutw1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutw1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutw1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutw1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutw1tsFieldOutdataw1tsShift = 14
	RegisterOutw1tsFieldOutdataw1tsMask  = 0xffffc000
)

// SetOutdataw1ts GPIO0~17 output value write 1 to set
func (r *RegisterOutw1tsType) SetOutdataw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tsFieldOutdataw1tsMask)|(uint32(value)<<RegisterOutw1tsFieldOutdataw1tsShift))
}

type RegisterOutw1tcType uint32

func (r *RegisterOutw1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutw1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutw1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutw1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutw1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutw1tcFieldOutdataw1tcShift = 14
	RegisterOutw1tcFieldOutdataw1tcMask  = 0xffffc000
)

// SetOutdataw1tc GPIO0~17 output value write 1 to clear
func (r *RegisterOutw1tcType) SetOutdataw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tcFieldOutdataw1tcMask)|(uint32(value)<<RegisterOutw1tcFieldOutdataw1tcShift))
}

type RegisterEnableType uint32

func (r *RegisterEnableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnableFieldEnableShift = 14
	RegisterEnableFieldEnableMask  = 0xffffc000
)

// GetEnable GPIO0~17 output enable
func (r *RegisterEnableType) GetEnable() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable GPIO0~17 output enable
func (r *RegisterEnableType) SetEnable(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
}

type RegisterEnablew1tsType uint32

func (r *RegisterEnablew1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnablew1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnablew1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnablew1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnablew1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnablew1tsFieldEnablew1tsShift = 14
	RegisterEnablew1tsFieldEnablew1tsMask  = 0xffffc000
)

// SetEnablew1ts GPIO0~17 output enable write 1 to set
func (r *RegisterEnablew1tsType) SetEnablew1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tsFieldEnablew1tsMask)|(uint32(value)<<RegisterEnablew1tsFieldEnablew1tsShift))
}

type RegisterEnablew1tcType uint32

func (r *RegisterEnablew1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnablew1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnablew1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnablew1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnablew1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnablew1tcFieldEnablew1tcShift = 14
	RegisterEnablew1tcFieldEnablew1tcMask  = 0xffffc000
)

// SetEnablew1tc GPIO0~17 output enable write 1 to clear
func (r *RegisterEnablew1tcType) SetEnablew1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tcFieldEnablew1tcMask)|(uint32(value)<<RegisterEnablew1tcFieldEnablew1tcShift))
}

type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldIntShift = 14
	RegisterStatusFieldIntMask  = 0xffffc000
)

// GetInt GPIO0~17 interrupt status
func (r *RegisterStatusType) GetInt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldIntMask) >> RegisterStatusFieldIntShift)
}

// SetInt GPIO0~17 interrupt status
func (r *RegisterStatusType) SetInt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusFieldIntMask)|(uint32(value)<<RegisterStatusFieldIntShift))
}

type RegisterStatusw1tsType uint32

func (r *RegisterStatusw1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusw1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusw1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusw1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusw1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusw1tsFieldStatusintw1tsShift = 14
	RegisterStatusw1tsFieldStatusintw1tsMask  = 0xffffc000
)

// SetStatusintw1ts GPIO0~17 interrupt status write 1 to set
func (r *RegisterStatusw1tsType) SetStatusintw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tsFieldStatusintw1tsMask)|(uint32(value)<<RegisterStatusw1tsFieldStatusintw1tsShift))
}

type RegisterStatusw1tcType uint32

func (r *RegisterStatusw1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusw1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusw1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusw1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusw1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusw1tcFieldStatusintw1tcShift = 14
	RegisterStatusw1tcFieldStatusintw1tcMask  = 0xffffc000
)

// SetStatusintw1tc GPIO0~17 interrupt status write 1 to clear
func (r *RegisterStatusw1tcType) SetStatusintw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tcFieldStatusintw1tcMask)|(uint32(value)<<RegisterStatusw1tcFieldStatusintw1tcShift))
}

type RegisterInType uint32

func (r *RegisterInType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInFieldNextShift = 14
	RegisterInFieldNextMask  = 0xffffc000
)

// GetNext GPIO0~17 input value
func (r *RegisterInType) GetNext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInFieldNextMask) >> RegisterInFieldNextShift)
}

type RegisterPinType uint32

func (r *RegisterPinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPinFieldPaddriverShift = 2
	RegisterPinFieldPaddriverMask  = 0x4
)

// GetPaddriver if set to 0: normal output if set to 1: open drain
func (r *RegisterPinType) GetPaddriver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldPaddriverMask) != 0
}

// SetPaddriver if set to 0: normal output if set to 1: open drain
func (r *RegisterPinType) SetPaddriver(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldPaddriverMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldPaddriverMask)
	}
}

const (
	RegisterPinFieldInttypeShift = 7
	RegisterPinFieldInttypeMask  = 0x380
)

// GetInttype if set to 0: GPIO interrupt disable if set to 1: rising edge trigger if set to 2: falling edge trigger if set to 3: any edge trigger if set to 4: low level trigger if set to 5: high level trigger
func (r *RegisterPinType) GetInttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldInttypeMask) >> RegisterPinFieldInttypeShift)
}

// SetInttype if set to 0: GPIO interrupt disable if set to 1: rising edge trigger if set to 2: falling edge trigger if set to 3: any edge trigger if set to 4: low level trigger if set to 5: high level trigger
func (r *RegisterPinType) SetInttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldInttypeMask)|(uint32(value)<<RegisterPinFieldInttypeShift))
}

const (
	RegisterPinFieldWakeupenableShift = 10
	RegisterPinFieldWakeupenableMask  = 0x400
)

// GetWakeupenable GPIO wake up enable only available in light sleep
func (r *RegisterPinType) GetWakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldWakeupenableMask) != 0
}

// SetWakeupenable GPIO wake up enable only available in light sleep
func (r *RegisterPinType) SetWakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldWakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldWakeupenableMask)
	}
}

type RegisterRtcdebugselType uint32

func (r *RegisterRtcdebugselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcdebugselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcdebugselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcdebugselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcdebugselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcdebugselFieldDebugsel0Shift = 0
	RegisterRtcdebugselFieldDebugsel0Mask  = 0x1f
)

func (r *RegisterRtcdebugselType) GetDebugsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldDebugsel0Mask) >> RegisterRtcdebugselFieldDebugsel0Shift)
}

func (r *RegisterRtcdebugselType) SetDebugsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldDebugsel0Mask)|(uint32(value)<<RegisterRtcdebugselFieldDebugsel0Shift))
}

const (
	RegisterRtcdebugselFieldDebugsel1Shift = 5
	RegisterRtcdebugselFieldDebugsel1Mask  = 0x3e0
)

func (r *RegisterRtcdebugselType) GetDebugsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldDebugsel1Mask) >> RegisterRtcdebugselFieldDebugsel1Shift)
}

func (r *RegisterRtcdebugselType) SetDebugsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldDebugsel1Mask)|(uint32(value)<<RegisterRtcdebugselFieldDebugsel1Shift))
}

const (
	RegisterRtcdebugselFieldDebugsel2Shift = 10
	RegisterRtcdebugselFieldDebugsel2Mask  = 0x7c00
)

func (r *RegisterRtcdebugselType) GetDebugsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldDebugsel2Mask) >> RegisterRtcdebugselFieldDebugsel2Shift)
}

func (r *RegisterRtcdebugselType) SetDebugsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldDebugsel2Mask)|(uint32(value)<<RegisterRtcdebugselFieldDebugsel2Shift))
}

const (
	RegisterRtcdebugselFieldDebugsel3Shift = 15
	RegisterRtcdebugselFieldDebugsel3Mask  = 0xf8000
)

func (r *RegisterRtcdebugselType) GetDebugsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldDebugsel3Mask) >> RegisterRtcdebugselFieldDebugsel3Shift)
}

func (r *RegisterRtcdebugselType) SetDebugsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldDebugsel3Mask)|(uint32(value)<<RegisterRtcdebugselFieldDebugsel3Shift))
}

const (
	RegisterRtcdebugselFieldDebugsel4Shift = 20
	RegisterRtcdebugselFieldDebugsel4Mask  = 0x1f00000
)

func (r *RegisterRtcdebugselType) GetDebugsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldDebugsel4Mask) >> RegisterRtcdebugselFieldDebugsel4Shift)
}

func (r *RegisterRtcdebugselType) SetDebugsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldDebugsel4Mask)|(uint32(value)<<RegisterRtcdebugselFieldDebugsel4Shift))
}

const (
	RegisterRtcdebugselFieldDebug12mnogatingShift = 25
	RegisterRtcdebugselFieldDebug12mnogatingMask  = 0x2000000
)

func (r *RegisterRtcdebugselType) GetDebug12mnogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldDebug12mnogatingMask) != 0
}

func (r *RegisterRtcdebugselType) SetDebug12mnogating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcdebugselFieldDebug12mnogatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldDebug12mnogatingMask)
	}
}

type RegisterDigpadholdType uint32

func (r *RegisterDigpadholdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDigpadholdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDigpadholdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDigpadholdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDigpadholdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDigpadholdFieldDigpadholdShift = 0
	RegisterDigpadholdFieldDigpadholdMask  = 0xffffffff
)

// GetDigpadhold select the digital pad hold value.
func (r *RegisterDigpadholdType) GetDigpadhold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDigpadholdFieldDigpadholdMask) >> RegisterDigpadholdFieldDigpadholdShift)
}

// SetDigpadhold select the digital pad hold value.
func (r *RegisterDigpadholdType) SetDigpadhold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDigpadholdFieldDigpadholdMask)|(uint32(value)<<RegisterDigpadholdFieldDigpadholdShift))
}

type RegisterHallsensType uint32

func (r *RegisterHallsensType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHallsensType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHallsensType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHallsensType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHallsensType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHallsensFieldHallphaseShift = 30
	RegisterHallsensFieldHallphaseMask  = 0x40000000
)

// GetHallphase Reverse phase of hall sensor
func (r *RegisterHallsensType) GetHallphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHallsensFieldHallphaseMask) != 0
}

// SetHallphase Reverse phase of hall sensor
func (r *RegisterHallsensType) SetHallphase(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHallsensFieldHallphaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHallsensFieldHallphaseMask)
	}
}

const (
	RegisterHallsensFieldXpdhallShift = 31
	RegisterHallsensFieldXpdhallMask  = 0x80000000
)

// GetXpdhall Power on hall sensor and connect to VP and VN
func (r *RegisterHallsensType) GetXpdhall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHallsensFieldXpdhallMask) != 0
}

// SetXpdhall Power on hall sensor and connect to VP and VN
func (r *RegisterHallsensType) SetXpdhall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHallsensFieldXpdhallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHallsensFieldXpdhallMask)
	}
}

type RegisterSensorpadsType uint32

func (r *RegisterSensorpadsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSensorpadsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSensorpadsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSensorpadsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSensorpadsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSensorpadsFieldSense4funieShift = 4
	RegisterSensorpadsFieldSense4funieMask  = 0x10
)

// GetSense4funie the input enable of the pad
func (r *RegisterSensorpadsType) GetSense4funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense4funieMask) != 0
}

// SetSense4funie the input enable of the pad
func (r *RegisterSensorpadsType) SetSense4funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense4funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense4funieMask)
	}
}

const (
	RegisterSensorpadsFieldSense4slpieShift = 5
	RegisterSensorpadsFieldSense4slpieMask  = 0x20
)

// GetSense4slpie the input enable of the pad in sleep status
func (r *RegisterSensorpadsType) GetSense4slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense4slpieMask) != 0
}

// SetSense4slpie the input enable of the pad in sleep status
func (r *RegisterSensorpadsType) SetSense4slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense4slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense4slpieMask)
	}
}

const (
	RegisterSensorpadsFieldSense4slpselShift = 6
	RegisterSensorpadsFieldSense4slpselMask  = 0x40
)

// GetSense4slpsel the sleep status selection signal of the pad
func (r *RegisterSensorpadsType) GetSense4slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense4slpselMask) != 0
}

// SetSense4slpsel the sleep status selection signal of the pad
func (r *RegisterSensorpadsType) SetSense4slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense4slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense4slpselMask)
	}
}

const (
	RegisterSensorpadsFieldSense4funselShift = 7
	RegisterSensorpadsFieldSense4funselMask  = 0x180
)

// GetSense4funsel the functional selection signal of the pad
func (r *RegisterSensorpadsType) GetSense4funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense4funselMask) >> RegisterSensorpadsFieldSense4funselShift)
}

// SetSense4funsel the functional selection signal of the pad
func (r *RegisterSensorpadsType) SetSense4funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense4funselMask)|(uint32(value)<<RegisterSensorpadsFieldSense4funselShift))
}

const (
	RegisterSensorpadsFieldSense3funieShift = 9
	RegisterSensorpadsFieldSense3funieMask  = 0x200
)

// GetSense3funie the input enable of the pad
func (r *RegisterSensorpadsType) GetSense3funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense3funieMask) != 0
}

// SetSense3funie the input enable of the pad
func (r *RegisterSensorpadsType) SetSense3funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense3funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense3funieMask)
	}
}

const (
	RegisterSensorpadsFieldSense3slpieShift = 10
	RegisterSensorpadsFieldSense3slpieMask  = 0x400
)

// GetSense3slpie the input enable of the pad in sleep status
func (r *RegisterSensorpadsType) GetSense3slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense3slpieMask) != 0
}

// SetSense3slpie the input enable of the pad in sleep status
func (r *RegisterSensorpadsType) SetSense3slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense3slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense3slpieMask)
	}
}

const (
	RegisterSensorpadsFieldSense3slpselShift = 11
	RegisterSensorpadsFieldSense3slpselMask  = 0x800
)

// GetSense3slpsel the sleep status selection signal of the pad
func (r *RegisterSensorpadsType) GetSense3slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense3slpselMask) != 0
}

// SetSense3slpsel the sleep status selection signal of the pad
func (r *RegisterSensorpadsType) SetSense3slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense3slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense3slpselMask)
	}
}

const (
	RegisterSensorpadsFieldSense3funselShift = 12
	RegisterSensorpadsFieldSense3funselMask  = 0x3000
)

// GetSense3funsel the functional selection signal of the pad
func (r *RegisterSensorpadsType) GetSense3funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense3funselMask) >> RegisterSensorpadsFieldSense3funselShift)
}

// SetSense3funsel the functional selection signal of the pad
func (r *RegisterSensorpadsType) SetSense3funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense3funselMask)|(uint32(value)<<RegisterSensorpadsFieldSense3funselShift))
}

const (
	RegisterSensorpadsFieldSense2funieShift = 14
	RegisterSensorpadsFieldSense2funieMask  = 0x4000
)

// GetSense2funie the input enable of the pad
func (r *RegisterSensorpadsType) GetSense2funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense2funieMask) != 0
}

// SetSense2funie the input enable of the pad
func (r *RegisterSensorpadsType) SetSense2funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense2funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense2funieMask)
	}
}

const (
	RegisterSensorpadsFieldSense2slpieShift = 15
	RegisterSensorpadsFieldSense2slpieMask  = 0x8000
)

// GetSense2slpie the input enable of the pad in sleep status
func (r *RegisterSensorpadsType) GetSense2slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense2slpieMask) != 0
}

// SetSense2slpie the input enable of the pad in sleep status
func (r *RegisterSensorpadsType) SetSense2slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense2slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense2slpieMask)
	}
}

const (
	RegisterSensorpadsFieldSense2slpselShift = 16
	RegisterSensorpadsFieldSense2slpselMask  = 0x10000
)

// GetSense2slpsel the sleep status selection signal of the pad
func (r *RegisterSensorpadsType) GetSense2slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense2slpselMask) != 0
}

// SetSense2slpsel the sleep status selection signal of the pad
func (r *RegisterSensorpadsType) SetSense2slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense2slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense2slpselMask)
	}
}

const (
	RegisterSensorpadsFieldSense2funselShift = 17
	RegisterSensorpadsFieldSense2funselMask  = 0x60000
)

// GetSense2funsel the functional selection signal of the pad
func (r *RegisterSensorpadsType) GetSense2funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense2funselMask) >> RegisterSensorpadsFieldSense2funselShift)
}

// SetSense2funsel the functional selection signal of the pad
func (r *RegisterSensorpadsType) SetSense2funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense2funselMask)|(uint32(value)<<RegisterSensorpadsFieldSense2funselShift))
}

const (
	RegisterSensorpadsFieldSense1funieShift = 19
	RegisterSensorpadsFieldSense1funieMask  = 0x80000
)

// GetSense1funie the input enable of the pad
func (r *RegisterSensorpadsType) GetSense1funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense1funieMask) != 0
}

// SetSense1funie the input enable of the pad
func (r *RegisterSensorpadsType) SetSense1funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense1funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense1funieMask)
	}
}

const (
	RegisterSensorpadsFieldSense1slpieShift = 20
	RegisterSensorpadsFieldSense1slpieMask  = 0x100000
)

// GetSense1slpie the input enable of the pad in sleep status
func (r *RegisterSensorpadsType) GetSense1slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense1slpieMask) != 0
}

// SetSense1slpie the input enable of the pad in sleep status
func (r *RegisterSensorpadsType) SetSense1slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense1slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense1slpieMask)
	}
}

const (
	RegisterSensorpadsFieldSense1slpselShift = 21
	RegisterSensorpadsFieldSense1slpselMask  = 0x200000
)

// GetSense1slpsel the sleep status selection signal of the pad
func (r *RegisterSensorpadsType) GetSense1slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense1slpselMask) != 0
}

// SetSense1slpsel the sleep status selection signal of the pad
func (r *RegisterSensorpadsType) SetSense1slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense1slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense1slpselMask)
	}
}

const (
	RegisterSensorpadsFieldSense1funselShift = 22
	RegisterSensorpadsFieldSense1funselMask  = 0xc00000
)

// GetSense1funsel the functional selection signal of the pad
func (r *RegisterSensorpadsType) GetSense1funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense1funselMask) >> RegisterSensorpadsFieldSense1funselShift)
}

// SetSense1funsel the functional selection signal of the pad
func (r *RegisterSensorpadsType) SetSense1funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense1funselMask)|(uint32(value)<<RegisterSensorpadsFieldSense1funselShift))
}

const (
	RegisterSensorpadsFieldSense4muxselShift = 24
	RegisterSensorpadsFieldSense4muxselMask  = 0x1000000
)

// GetSense4muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterSensorpadsType) GetSense4muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense4muxselMask) != 0
}

// SetSense4muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterSensorpadsType) SetSense4muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense4muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense4muxselMask)
	}
}

const (
	RegisterSensorpadsFieldSense3muxselShift = 25
	RegisterSensorpadsFieldSense3muxselMask  = 0x2000000
)

// GetSense3muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterSensorpadsType) GetSense3muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense3muxselMask) != 0
}

// SetSense3muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterSensorpadsType) SetSense3muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense3muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense3muxselMask)
	}
}

const (
	RegisterSensorpadsFieldSense2muxselShift = 26
	RegisterSensorpadsFieldSense2muxselMask  = 0x4000000
)

// GetSense2muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterSensorpadsType) GetSense2muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense2muxselMask) != 0
}

// SetSense2muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterSensorpadsType) SetSense2muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense2muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense2muxselMask)
	}
}

const (
	RegisterSensorpadsFieldSense1muxselShift = 27
	RegisterSensorpadsFieldSense1muxselMask  = 0x8000000
)

// GetSense1muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterSensorpadsType) GetSense1muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense1muxselMask) != 0
}

// SetSense1muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterSensorpadsType) SetSense1muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense1muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense1muxselMask)
	}
}

const (
	RegisterSensorpadsFieldSense4holdShift = 28
	RegisterSensorpadsFieldSense4holdMask  = 0x10000000
)

// GetSense4hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterSensorpadsType) GetSense4hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense4holdMask) != 0
}

// SetSense4hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterSensorpadsType) SetSense4hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense4holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense4holdMask)
	}
}

const (
	RegisterSensorpadsFieldSense3holdShift = 29
	RegisterSensorpadsFieldSense3holdMask  = 0x20000000
)

// GetSense3hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterSensorpadsType) GetSense3hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense3holdMask) != 0
}

// SetSense3hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterSensorpadsType) SetSense3hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense3holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense3holdMask)
	}
}

const (
	RegisterSensorpadsFieldSense2holdShift = 30
	RegisterSensorpadsFieldSense2holdMask  = 0x40000000
)

// GetSense2hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterSensorpadsType) GetSense2hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense2holdMask) != 0
}

// SetSense2hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterSensorpadsType) SetSense2hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense2holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense2holdMask)
	}
}

const (
	RegisterSensorpadsFieldSense1holdShift = 31
	RegisterSensorpadsFieldSense1holdMask  = 0x80000000
)

// GetSense1hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterSensorpadsType) GetSense1hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensorpadsFieldSense1holdMask) != 0
}

// SetSense1hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterSensorpadsType) SetSense1hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensorpadsFieldSense1holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensorpadsFieldSense1holdMask)
	}
}

type RegisterAdcpadType uint32

func (r *RegisterAdcpadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAdcpadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAdcpadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAdcpadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAdcpadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAdcpadFieldAdc2funieShift = 18
	RegisterAdcpadFieldAdc2funieMask  = 0x40000
)

// GetAdc2funie the input enable of the pad
func (r *RegisterAdcpadType) GetAdc2funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc2funieMask) != 0
}

// SetAdc2funie the input enable of the pad
func (r *RegisterAdcpadType) SetAdc2funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc2funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc2funieMask)
	}
}

const (
	RegisterAdcpadFieldAdc2slpieShift = 19
	RegisterAdcpadFieldAdc2slpieMask  = 0x80000
)

// GetAdc2slpie the input enable of the pad in sleep status
func (r *RegisterAdcpadType) GetAdc2slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc2slpieMask) != 0
}

// SetAdc2slpie the input enable of the pad in sleep status
func (r *RegisterAdcpadType) SetAdc2slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc2slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc2slpieMask)
	}
}

const (
	RegisterAdcpadFieldAdc2slpselShift = 20
	RegisterAdcpadFieldAdc2slpselMask  = 0x100000
)

// GetAdc2slpsel the sleep status selection signal of the pad
func (r *RegisterAdcpadType) GetAdc2slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc2slpselMask) != 0
}

// SetAdc2slpsel the sleep status selection signal of the pad
func (r *RegisterAdcpadType) SetAdc2slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc2slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc2slpselMask)
	}
}

const (
	RegisterAdcpadFieldAdc2funselShift = 21
	RegisterAdcpadFieldAdc2funselMask  = 0x600000
)

// GetAdc2funsel the functional selection signal of the pad
func (r *RegisterAdcpadType) GetAdc2funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc2funselMask) >> RegisterAdcpadFieldAdc2funselShift)
}

// SetAdc2funsel the functional selection signal of the pad
func (r *RegisterAdcpadType) SetAdc2funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc2funselMask)|(uint32(value)<<RegisterAdcpadFieldAdc2funselShift))
}

const (
	RegisterAdcpadFieldAdc1funieShift = 23
	RegisterAdcpadFieldAdc1funieMask  = 0x800000
)

// GetAdc1funie the input enable of the pad
func (r *RegisterAdcpadType) GetAdc1funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc1funieMask) != 0
}

// SetAdc1funie the input enable of the pad
func (r *RegisterAdcpadType) SetAdc1funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc1funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc1funieMask)
	}
}

const (
	RegisterAdcpadFieldAdc1slpieShift = 24
	RegisterAdcpadFieldAdc1slpieMask  = 0x1000000
)

// GetAdc1slpie the input enable of the pad in sleep status
func (r *RegisterAdcpadType) GetAdc1slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc1slpieMask) != 0
}

// SetAdc1slpie the input enable of the pad in sleep status
func (r *RegisterAdcpadType) SetAdc1slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc1slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc1slpieMask)
	}
}

const (
	RegisterAdcpadFieldAdc1slpselShift = 25
	RegisterAdcpadFieldAdc1slpselMask  = 0x2000000
)

// GetAdc1slpsel the sleep status selection signal of the pad
func (r *RegisterAdcpadType) GetAdc1slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc1slpselMask) != 0
}

// SetAdc1slpsel the sleep status selection signal of the pad
func (r *RegisterAdcpadType) SetAdc1slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc1slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc1slpselMask)
	}
}

const (
	RegisterAdcpadFieldAdc1funselShift = 26
	RegisterAdcpadFieldAdc1funselMask  = 0xc000000
)

// GetAdc1funsel the functional selection signal of the pad
func (r *RegisterAdcpadType) GetAdc1funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc1funselMask) >> RegisterAdcpadFieldAdc1funselShift)
}

// SetAdc1funsel the functional selection signal of the pad
func (r *RegisterAdcpadType) SetAdc1funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc1funselMask)|(uint32(value)<<RegisterAdcpadFieldAdc1funselShift))
}

const (
	RegisterAdcpadFieldAdc2muxselShift = 28
	RegisterAdcpadFieldAdc2muxselMask  = 0x10000000
)

// GetAdc2muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterAdcpadType) GetAdc2muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc2muxselMask) != 0
}

// SetAdc2muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterAdcpadType) SetAdc2muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc2muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc2muxselMask)
	}
}

const (
	RegisterAdcpadFieldAdc1muxselShift = 29
	RegisterAdcpadFieldAdc1muxselMask  = 0x20000000
)

// GetAdc1muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterAdcpadType) GetAdc1muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc1muxselMask) != 0
}

// SetAdc1muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterAdcpadType) SetAdc1muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc1muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc1muxselMask)
	}
}

const (
	RegisterAdcpadFieldAdc2holdShift = 30
	RegisterAdcpadFieldAdc2holdMask  = 0x40000000
)

// GetAdc2hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterAdcpadType) GetAdc2hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc2holdMask) != 0
}

// SetAdc2hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterAdcpadType) SetAdc2hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc2holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc2holdMask)
	}
}

const (
	RegisterAdcpadFieldAdc1holdShift = 31
	RegisterAdcpadFieldAdc1holdMask  = 0x80000000
)

// GetAdc1hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterAdcpadType) GetAdc1hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcpadFieldAdc1holdMask) != 0
}

// SetAdc1hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterAdcpadType) SetAdc1hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcpadFieldAdc1holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcpadFieldAdc1holdMask)
	}
}

type RegisterPaddac1Type uint32

func (r *RegisterPaddac1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPaddac1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPaddac1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPaddac1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPaddac1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPaddac1FieldPdac1dacxpdforceShift = 10
	RegisterPaddac1FieldPdac1dacxpdforceMask  = 0x400
)

// GetPdac1dacxpdforce Power on DAC1. Usually we need to tristate PDAC1 if we power on the DAC i.e. IE=0 OE=0 RDE=0 RUE=0
func (r *RegisterPaddac1Type) GetPdac1dacxpdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1dacxpdforceMask) != 0
}

// SetPdac1dacxpdforce Power on DAC1. Usually we need to tristate PDAC1 if we power on the DAC i.e. IE=0 OE=0 RDE=0 RUE=0
func (r *RegisterPaddac1Type) SetPdac1dacxpdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1dacxpdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1dacxpdforceMask)
	}
}

const (
	RegisterPaddac1FieldPdac1funieShift = 11
	RegisterPaddac1FieldPdac1funieMask  = 0x800
)

// GetPdac1funie the input enable of the pad
func (r *RegisterPaddac1Type) GetPdac1funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1funieMask) != 0
}

// SetPdac1funie the input enable of the pad
func (r *RegisterPaddac1Type) SetPdac1funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1funieMask)
	}
}

const (
	RegisterPaddac1FieldPdac1slpoeShift = 12
	RegisterPaddac1FieldPdac1slpoeMask  = 0x1000
)

// GetPdac1slpoe the output enable of the pad in sleep status
func (r *RegisterPaddac1Type) GetPdac1slpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1slpoeMask) != 0
}

// SetPdac1slpoe the output enable of the pad in sleep status
func (r *RegisterPaddac1Type) SetPdac1slpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1slpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1slpoeMask)
	}
}

const (
	RegisterPaddac1FieldPdac1slpieShift = 13
	RegisterPaddac1FieldPdac1slpieMask  = 0x2000
)

// GetPdac1slpie the input enable of the pad in sleep status
func (r *RegisterPaddac1Type) GetPdac1slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1slpieMask) != 0
}

// SetPdac1slpie the input enable of the pad in sleep status
func (r *RegisterPaddac1Type) SetPdac1slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1slpieMask)
	}
}

const (
	RegisterPaddac1FieldPdac1slpselShift = 14
	RegisterPaddac1FieldPdac1slpselMask  = 0x4000
)

// GetPdac1slpsel the sleep status selection signal of the pad
func (r *RegisterPaddac1Type) GetPdac1slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1slpselMask) != 0
}

// SetPdac1slpsel the sleep status selection signal of the pad
func (r *RegisterPaddac1Type) SetPdac1slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1slpselMask)
	}
}

const (
	RegisterPaddac1FieldPdac1funselShift = 15
	RegisterPaddac1FieldPdac1funselMask  = 0x18000
)

// GetPdac1funsel the functional selection signal of the pad
func (r *RegisterPaddac1Type) GetPdac1funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1funselMask) >> RegisterPaddac1FieldPdac1funselShift)
}

// SetPdac1funsel the functional selection signal of the pad
func (r *RegisterPaddac1Type) SetPdac1funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1funselMask)|(uint32(value)<<RegisterPaddac1FieldPdac1funselShift))
}

const (
	RegisterPaddac1FieldPdac1muxselShift = 17
	RegisterPaddac1FieldPdac1muxselMask  = 0x20000
)

// GetPdac1muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterPaddac1Type) GetPdac1muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1muxselMask) != 0
}

// SetPdac1muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterPaddac1Type) SetPdac1muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1muxselMask)
	}
}

const (
	RegisterPaddac1FieldPdac1xpddacShift = 18
	RegisterPaddac1FieldPdac1xpddacMask  = 0x40000
)

// GetPdac1xpddac Power on DAC1. Usually we need to tristate PDAC1 if we power on the DAC i.e. IE=0 OE=0 RDE=0 RUE=0
func (r *RegisterPaddac1Type) GetPdac1xpddac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1xpddacMask) != 0
}

// SetPdac1xpddac Power on DAC1. Usually we need to tristate PDAC1 if we power on the DAC i.e. IE=0 OE=0 RDE=0 RUE=0
func (r *RegisterPaddac1Type) SetPdac1xpddac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1xpddacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1xpddacMask)
	}
}

const (
	RegisterPaddac1FieldPdac1dacShift = 19
	RegisterPaddac1FieldPdac1dacMask  = 0x7f80000
)

// GetPdac1dac PAD DAC1 control code.
func (r *RegisterPaddac1Type) GetPdac1dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1dacMask) >> RegisterPaddac1FieldPdac1dacShift)
}

// SetPdac1dac PAD DAC1 control code.
func (r *RegisterPaddac1Type) SetPdac1dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1dacMask)|(uint32(value)<<RegisterPaddac1FieldPdac1dacShift))
}

const (
	RegisterPaddac1FieldPdac1rueShift = 27
	RegisterPaddac1FieldPdac1rueMask  = 0x8000000
)

// GetPdac1rue the pull up enable of the pad
func (r *RegisterPaddac1Type) GetPdac1rue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1rueMask) != 0
}

// SetPdac1rue the pull up enable of the pad
func (r *RegisterPaddac1Type) SetPdac1rue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1rueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1rueMask)
	}
}

const (
	RegisterPaddac1FieldPdac1rdeShift = 28
	RegisterPaddac1FieldPdac1rdeMask  = 0x10000000
)

// GetPdac1rde the pull down enable of the pad
func (r *RegisterPaddac1Type) GetPdac1rde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1rdeMask) != 0
}

// SetPdac1rde the pull down enable of the pad
func (r *RegisterPaddac1Type) SetPdac1rde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1rdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1rdeMask)
	}
}

const (
	RegisterPaddac1FieldPdac1holdShift = 29
	RegisterPaddac1FieldPdac1holdMask  = 0x20000000
)

// GetPdac1hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterPaddac1Type) GetPdac1hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1holdMask) != 0
}

// SetPdac1hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterPaddac1Type) SetPdac1hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1holdMask)
	}
}

const (
	RegisterPaddac1FieldPdac1drvShift = 30
	RegisterPaddac1FieldPdac1drvMask  = 0xc0000000
)

// GetPdac1drv the driver strength of the pad
func (r *RegisterPaddac1Type) GetPdac1drv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1drvMask) >> RegisterPaddac1FieldPdac1drvShift)
}

// SetPdac1drv the driver strength of the pad
func (r *RegisterPaddac1Type) SetPdac1drv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1drvMask)|(uint32(value)<<RegisterPaddac1FieldPdac1drvShift))
}

type RegisterPaddac2Type uint32

func (r *RegisterPaddac2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPaddac2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPaddac2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPaddac2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPaddac2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPaddac2FieldPdac2dacxpdforceShift = 10
	RegisterPaddac2FieldPdac2dacxpdforceMask  = 0x400
)

// GetPdac2dacxpdforce Power on DAC2. Usually we need to tristate PDAC2 if we power on the DAC i.e. IE=0 OE=0 RDE=0 RUE=0
func (r *RegisterPaddac2Type) GetPdac2dacxpdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2dacxpdforceMask) != 0
}

// SetPdac2dacxpdforce Power on DAC2. Usually we need to tristate PDAC2 if we power on the DAC i.e. IE=0 OE=0 RDE=0 RUE=0
func (r *RegisterPaddac2Type) SetPdac2dacxpdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2dacxpdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2dacxpdforceMask)
	}
}

const (
	RegisterPaddac2FieldPdac2funieShift = 11
	RegisterPaddac2FieldPdac2funieMask  = 0x800
)

// GetPdac2funie the input enable of the pad
func (r *RegisterPaddac2Type) GetPdac2funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2funieMask) != 0
}

// SetPdac2funie the input enable of the pad
func (r *RegisterPaddac2Type) SetPdac2funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2funieMask)
	}
}

const (
	RegisterPaddac2FieldPdac2slpoeShift = 12
	RegisterPaddac2FieldPdac2slpoeMask  = 0x1000
)

// GetPdac2slpoe the output enable of the pad in sleep status
func (r *RegisterPaddac2Type) GetPdac2slpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2slpoeMask) != 0
}

// SetPdac2slpoe the output enable of the pad in sleep status
func (r *RegisterPaddac2Type) SetPdac2slpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2slpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2slpoeMask)
	}
}

const (
	RegisterPaddac2FieldPdac2slpieShift = 13
	RegisterPaddac2FieldPdac2slpieMask  = 0x2000
)

// GetPdac2slpie the input enable of the pad in sleep status
func (r *RegisterPaddac2Type) GetPdac2slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2slpieMask) != 0
}

// SetPdac2slpie the input enable of the pad in sleep status
func (r *RegisterPaddac2Type) SetPdac2slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2slpieMask)
	}
}

const (
	RegisterPaddac2FieldPdac2slpselShift = 14
	RegisterPaddac2FieldPdac2slpselMask  = 0x4000
)

// GetPdac2slpsel the sleep status selection signal of the pad
func (r *RegisterPaddac2Type) GetPdac2slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2slpselMask) != 0
}

// SetPdac2slpsel the sleep status selection signal of the pad
func (r *RegisterPaddac2Type) SetPdac2slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2slpselMask)
	}
}

const (
	RegisterPaddac2FieldPdac2funselShift = 15
	RegisterPaddac2FieldPdac2funselMask  = 0x18000
)

// GetPdac2funsel the functional selection signal of the pad
func (r *RegisterPaddac2Type) GetPdac2funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2funselMask) >> RegisterPaddac2FieldPdac2funselShift)
}

// SetPdac2funsel the functional selection signal of the pad
func (r *RegisterPaddac2Type) SetPdac2funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2funselMask)|(uint32(value)<<RegisterPaddac2FieldPdac2funselShift))
}

const (
	RegisterPaddac2FieldPdac2muxselShift = 17
	RegisterPaddac2FieldPdac2muxselMask  = 0x20000
)

// GetPdac2muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterPaddac2Type) GetPdac2muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2muxselMask) != 0
}

// SetPdac2muxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterPaddac2Type) SetPdac2muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2muxselMask)
	}
}

const (
	RegisterPaddac2FieldPdac2xpddacShift = 18
	RegisterPaddac2FieldPdac2xpddacMask  = 0x40000
)

// GetPdac2xpddac Power on DAC2. Usually we need to tristate PDAC1 if we power on the DAC i.e. IE=0 OE=0 RDE=0 RUE=0
func (r *RegisterPaddac2Type) GetPdac2xpddac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2xpddacMask) != 0
}

// SetPdac2xpddac Power on DAC2. Usually we need to tristate PDAC1 if we power on the DAC i.e. IE=0 OE=0 RDE=0 RUE=0
func (r *RegisterPaddac2Type) SetPdac2xpddac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2xpddacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2xpddacMask)
	}
}

const (
	RegisterPaddac2FieldPdac2dacShift = 19
	RegisterPaddac2FieldPdac2dacMask  = 0x7f80000
)

// GetPdac2dac PAD DAC2 control code.
func (r *RegisterPaddac2Type) GetPdac2dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2dacMask) >> RegisterPaddac2FieldPdac2dacShift)
}

// SetPdac2dac PAD DAC2 control code.
func (r *RegisterPaddac2Type) SetPdac2dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2dacMask)|(uint32(value)<<RegisterPaddac2FieldPdac2dacShift))
}

const (
	RegisterPaddac2FieldPdac2rueShift = 27
	RegisterPaddac2FieldPdac2rueMask  = 0x8000000
)

// GetPdac2rue the pull up enable of the pad
func (r *RegisterPaddac2Type) GetPdac2rue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2rueMask) != 0
}

// SetPdac2rue the pull up enable of the pad
func (r *RegisterPaddac2Type) SetPdac2rue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2rueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2rueMask)
	}
}

const (
	RegisterPaddac2FieldPdac2rdeShift = 28
	RegisterPaddac2FieldPdac2rdeMask  = 0x10000000
)

// GetPdac2rde the pull down enable of the pad
func (r *RegisterPaddac2Type) GetPdac2rde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2rdeMask) != 0
}

// SetPdac2rde the pull down enable of the pad
func (r *RegisterPaddac2Type) SetPdac2rde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2rdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2rdeMask)
	}
}

const (
	RegisterPaddac2FieldPdac2holdShift = 29
	RegisterPaddac2FieldPdac2holdMask  = 0x20000000
)

// GetPdac2hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterPaddac2Type) GetPdac2hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2holdMask) != 0
}

// SetPdac2hold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterPaddac2Type) SetPdac2hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2holdMask)
	}
}

const (
	RegisterPaddac2FieldPdac2drvShift = 30
	RegisterPaddac2FieldPdac2drvMask  = 0xc0000000
)

// GetPdac2drv the driver strength of the pad
func (r *RegisterPaddac2Type) GetPdac2drv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2drvMask) >> RegisterPaddac2FieldPdac2drvShift)
}

// SetPdac2drv the driver strength of the pad
func (r *RegisterPaddac2Type) SetPdac2drv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2drvMask)|(uint32(value)<<RegisterPaddac2FieldPdac2drvShift))
}

type RegisterXtal32kpadType uint32

func (r *RegisterXtal32kpadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXtal32kpadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXtal32kpadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXtal32kpadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXtal32kpadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXtal32kpadFieldDbiasxtal32kShift = 1
	RegisterXtal32kpadFieldDbiasxtal32kMask  = 0x6
)

// GetDbiasxtal32k 32K XTAL self-bias reference control.
func (r *RegisterXtal32kpadType) GetDbiasxtal32k() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldDbiasxtal32kMask) >> RegisterXtal32kpadFieldDbiasxtal32kShift)
}

// SetDbiasxtal32k 32K XTAL self-bias reference control.
func (r *RegisterXtal32kpadType) SetDbiasxtal32k(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldDbiasxtal32kMask)|(uint32(value)<<RegisterXtal32kpadFieldDbiasxtal32kShift))
}

const (
	RegisterXtal32kpadFieldDresxtal32kShift = 3
	RegisterXtal32kpadFieldDresxtal32kMask  = 0x18
)

// GetDresxtal32k 32K XTAL resistor bias control.
func (r *RegisterXtal32kpadType) GetDresxtal32k() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldDresxtal32kMask) >> RegisterXtal32kpadFieldDresxtal32kShift)
}

// SetDresxtal32k 32K XTAL resistor bias control.
func (r *RegisterXtal32kpadType) SetDresxtal32k(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldDresxtal32kMask)|(uint32(value)<<RegisterXtal32kpadFieldDresxtal32kShift))
}

const (
	RegisterXtal32kpadFieldX32pfunieShift = 5
	RegisterXtal32kpadFieldX32pfunieMask  = 0x20
)

// GetX32pfunie the input enable of the pad
func (r *RegisterXtal32kpadType) GetX32pfunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32pfunieMask) != 0
}

// SetX32pfunie the input enable of the pad
func (r *RegisterXtal32kpadType) SetX32pfunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32pfunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32pfunieMask)
	}
}

const (
	RegisterXtal32kpadFieldX32pslpoeShift = 6
	RegisterXtal32kpadFieldX32pslpoeMask  = 0x40
)

// GetX32pslpoe the output enable of the pad in sleep status
func (r *RegisterXtal32kpadType) GetX32pslpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32pslpoeMask) != 0
}

// SetX32pslpoe the output enable of the pad in sleep status
func (r *RegisterXtal32kpadType) SetX32pslpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32pslpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32pslpoeMask)
	}
}

const (
	RegisterXtal32kpadFieldX32pslpieShift = 7
	RegisterXtal32kpadFieldX32pslpieMask  = 0x80
)

// GetX32pslpie the input enable of the pad in sleep status
func (r *RegisterXtal32kpadType) GetX32pslpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32pslpieMask) != 0
}

// SetX32pslpie the input enable of the pad in sleep status
func (r *RegisterXtal32kpadType) SetX32pslpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32pslpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32pslpieMask)
	}
}

const (
	RegisterXtal32kpadFieldX32pslpselShift = 8
	RegisterXtal32kpadFieldX32pslpselMask  = 0x100
)

// GetX32pslpsel the sleep status selection signal of the pad
func (r *RegisterXtal32kpadType) GetX32pslpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32pslpselMask) != 0
}

// SetX32pslpsel the sleep status selection signal of the pad
func (r *RegisterXtal32kpadType) SetX32pslpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32pslpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32pslpselMask)
	}
}

const (
	RegisterXtal32kpadFieldX32pfunselShift = 9
	RegisterXtal32kpadFieldX32pfunselMask  = 0x600
)

// GetX32pfunsel the functional selection signal of the pad
func (r *RegisterXtal32kpadType) GetX32pfunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32pfunselMask) >> RegisterXtal32kpadFieldX32pfunselShift)
}

// SetX32pfunsel the functional selection signal of the pad
func (r *RegisterXtal32kpadType) SetX32pfunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32pfunselMask)|(uint32(value)<<RegisterXtal32kpadFieldX32pfunselShift))
}

const (
	RegisterXtal32kpadFieldX32nfunieShift = 11
	RegisterXtal32kpadFieldX32nfunieMask  = 0x800
)

// GetX32nfunie the input enable of the pad
func (r *RegisterXtal32kpadType) GetX32nfunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32nfunieMask) != 0
}

// SetX32nfunie the input enable of the pad
func (r *RegisterXtal32kpadType) SetX32nfunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32nfunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32nfunieMask)
	}
}

const (
	RegisterXtal32kpadFieldX32nslpoeShift = 12
	RegisterXtal32kpadFieldX32nslpoeMask  = 0x1000
)

// GetX32nslpoe the output enable of the pad in sleep status
func (r *RegisterXtal32kpadType) GetX32nslpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32nslpoeMask) != 0
}

// SetX32nslpoe the output enable of the pad in sleep status
func (r *RegisterXtal32kpadType) SetX32nslpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32nslpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32nslpoeMask)
	}
}

const (
	RegisterXtal32kpadFieldX32nslpieShift = 13
	RegisterXtal32kpadFieldX32nslpieMask  = 0x2000
)

// GetX32nslpie the input enable of the pad in sleep status
func (r *RegisterXtal32kpadType) GetX32nslpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32nslpieMask) != 0
}

// SetX32nslpie the input enable of the pad in sleep status
func (r *RegisterXtal32kpadType) SetX32nslpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32nslpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32nslpieMask)
	}
}

const (
	RegisterXtal32kpadFieldX32nslpselShift = 14
	RegisterXtal32kpadFieldX32nslpselMask  = 0x4000
)

// GetX32nslpsel the sleep status selection signal of the pad
func (r *RegisterXtal32kpadType) GetX32nslpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32nslpselMask) != 0
}

// SetX32nslpsel the sleep status selection signal of the pad
func (r *RegisterXtal32kpadType) SetX32nslpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32nslpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32nslpselMask)
	}
}

const (
	RegisterXtal32kpadFieldX32nfunselShift = 15
	RegisterXtal32kpadFieldX32nfunselMask  = 0x18000
)

// GetX32nfunsel the functional selection signal of the pad
func (r *RegisterXtal32kpadType) GetX32nfunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32nfunselMask) >> RegisterXtal32kpadFieldX32nfunselShift)
}

// SetX32nfunsel the functional selection signal of the pad
func (r *RegisterXtal32kpadType) SetX32nfunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32nfunselMask)|(uint32(value)<<RegisterXtal32kpadFieldX32nfunselShift))
}

const (
	RegisterXtal32kpadFieldX32pmuxselShift = 17
	RegisterXtal32kpadFieldX32pmuxselMask  = 0x20000
)

// GetX32pmuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterXtal32kpadType) GetX32pmuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32pmuxselMask) != 0
}

// SetX32pmuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterXtal32kpadType) SetX32pmuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32pmuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32pmuxselMask)
	}
}

const (
	RegisterXtal32kpadFieldX32nmuxselShift = 18
	RegisterXtal32kpadFieldX32nmuxselMask  = 0x40000
)

// GetX32nmuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterXtal32kpadType) GetX32nmuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32nmuxselMask) != 0
}

// SetX32nmuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterXtal32kpadType) SetX32nmuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32nmuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32nmuxselMask)
	}
}

const (
	RegisterXtal32kpadFieldXpdxtal32kShift = 19
	RegisterXtal32kpadFieldXpdxtal32kMask  = 0x80000
)

// GetXpdxtal32k Power up 32kHz crystal oscillator
func (r *RegisterXtal32kpadType) GetXpdxtal32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldXpdxtal32kMask) != 0
}

// SetXpdxtal32k Power up 32kHz crystal oscillator
func (r *RegisterXtal32kpadType) SetXpdxtal32k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldXpdxtal32kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldXpdxtal32kMask)
	}
}

const (
	RegisterXtal32kpadFieldDacxtal32kShift = 20
	RegisterXtal32kpadFieldDacxtal32kMask  = 0x300000
)

// GetDacxtal32k 32K XTAL bias current DAC.
func (r *RegisterXtal32kpadType) GetDacxtal32k() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldDacxtal32kMask) >> RegisterXtal32kpadFieldDacxtal32kShift)
}

// SetDacxtal32k 32K XTAL bias current DAC.
func (r *RegisterXtal32kpadType) SetDacxtal32k(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldDacxtal32kMask)|(uint32(value)<<RegisterXtal32kpadFieldDacxtal32kShift))
}

const (
	RegisterXtal32kpadFieldX32prueShift = 22
	RegisterXtal32kpadFieldX32prueMask  = 0x400000
)

// GetX32prue the pull up enable of the pad
func (r *RegisterXtal32kpadType) GetX32prue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32prueMask) != 0
}

// SetX32prue the pull up enable of the pad
func (r *RegisterXtal32kpadType) SetX32prue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32prueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32prueMask)
	}
}

const (
	RegisterXtal32kpadFieldX32prdeShift = 23
	RegisterXtal32kpadFieldX32prdeMask  = 0x800000
)

// GetX32prde the pull down enable of the pad
func (r *RegisterXtal32kpadType) GetX32prde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32prdeMask) != 0
}

// SetX32prde the pull down enable of the pad
func (r *RegisterXtal32kpadType) SetX32prde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32prdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32prdeMask)
	}
}

const (
	RegisterXtal32kpadFieldX32pholdShift = 24
	RegisterXtal32kpadFieldX32pholdMask  = 0x1000000
)

// GetX32phold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterXtal32kpadType) GetX32phold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32pholdMask) != 0
}

// SetX32phold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterXtal32kpadType) SetX32phold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32pholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32pholdMask)
	}
}

const (
	RegisterXtal32kpadFieldX32pdrvShift = 25
	RegisterXtal32kpadFieldX32pdrvMask  = 0x6000000
)

// GetX32pdrv the driver strength of the pad
func (r *RegisterXtal32kpadType) GetX32pdrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32pdrvMask) >> RegisterXtal32kpadFieldX32pdrvShift)
}

// SetX32pdrv the driver strength of the pad
func (r *RegisterXtal32kpadType) SetX32pdrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32pdrvMask)|(uint32(value)<<RegisterXtal32kpadFieldX32pdrvShift))
}

const (
	RegisterXtal32kpadFieldX32nrueShift = 27
	RegisterXtal32kpadFieldX32nrueMask  = 0x8000000
)

// GetX32nrue the pull up enable of the pad
func (r *RegisterXtal32kpadType) GetX32nrue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32nrueMask) != 0
}

// SetX32nrue the pull up enable of the pad
func (r *RegisterXtal32kpadType) SetX32nrue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32nrueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32nrueMask)
	}
}

const (
	RegisterXtal32kpadFieldX32nrdeShift = 28
	RegisterXtal32kpadFieldX32nrdeMask  = 0x10000000
)

// GetX32nrde the pull down enable of the pad
func (r *RegisterXtal32kpadType) GetX32nrde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32nrdeMask) != 0
}

// SetX32nrde the pull down enable of the pad
func (r *RegisterXtal32kpadType) SetX32nrde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32nrdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32nrdeMask)
	}
}

const (
	RegisterXtal32kpadFieldX32nholdShift = 29
	RegisterXtal32kpadFieldX32nholdMask  = 0x20000000
)

// GetX32nhold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterXtal32kpadType) GetX32nhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32nholdMask) != 0
}

// SetX32nhold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterXtal32kpadType) SetX32nhold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32kpadFieldX32nholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32nholdMask)
	}
}

const (
	RegisterXtal32kpadFieldX32ndrvShift = 30
	RegisterXtal32kpadFieldX32ndrvMask  = 0xc0000000
)

// GetX32ndrv the driver strength of the pad
func (r *RegisterXtal32kpadType) GetX32ndrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kpadFieldX32ndrvMask) >> RegisterXtal32kpadFieldX32ndrvShift)
}

// SetX32ndrv the driver strength of the pad
func (r *RegisterXtal32kpadType) SetX32ndrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kpadFieldX32ndrvMask)|(uint32(value)<<RegisterXtal32kpadFieldX32ndrvShift))
}

type RegisterTouchcfgType uint32

func (r *RegisterTouchcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchcfgFieldTouchdcurShift = 23
	RegisterTouchcfgFieldTouchdcurMask  = 0x1800000
)

// GetTouchdcur touch sensor bias current. Should have option to tie with BIAS_SLEEP(When BIAS_SLEEP this setting is available
func (r *RegisterTouchcfgType) GetTouchdcur() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchcfgFieldTouchdcurMask) >> RegisterTouchcfgFieldTouchdcurShift)
}

// SetTouchdcur touch sensor bias current. Should have option to tie with BIAS_SLEEP(When BIAS_SLEEP this setting is available
func (r *RegisterTouchcfgType) SetTouchdcur(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchcfgFieldTouchdcurMask)|(uint32(value)<<RegisterTouchcfgFieldTouchdcurShift))
}

const (
	RegisterTouchcfgFieldTouchdrangeShift = 25
	RegisterTouchcfgFieldTouchdrangeMask  = 0x6000000
)

// GetTouchdrange touch sensor saw wave voltage range.
func (r *RegisterTouchcfgType) GetTouchdrange() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchcfgFieldTouchdrangeMask) >> RegisterTouchcfgFieldTouchdrangeShift)
}

// SetTouchdrange touch sensor saw wave voltage range.
func (r *RegisterTouchcfgType) SetTouchdrange(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchcfgFieldTouchdrangeMask)|(uint32(value)<<RegisterTouchcfgFieldTouchdrangeShift))
}

const (
	RegisterTouchcfgFieldTouchdreflShift = 27
	RegisterTouchcfgFieldTouchdreflMask  = 0x18000000
)

// GetTouchdrefl touch sensor saw wave bottom voltage.
func (r *RegisterTouchcfgType) GetTouchdrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchcfgFieldTouchdreflMask) >> RegisterTouchcfgFieldTouchdreflShift)
}

// SetTouchdrefl touch sensor saw wave bottom voltage.
func (r *RegisterTouchcfgType) SetTouchdrefl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchcfgFieldTouchdreflMask)|(uint32(value)<<RegisterTouchcfgFieldTouchdreflShift))
}

const (
	RegisterTouchcfgFieldTouchdrefhShift = 29
	RegisterTouchcfgFieldTouchdrefhMask  = 0x60000000
)

// GetTouchdrefh touch sensor saw wave top voltage.
func (r *RegisterTouchcfgType) GetTouchdrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchcfgFieldTouchdrefhMask) >> RegisterTouchcfgFieldTouchdrefhShift)
}

// SetTouchdrefh touch sensor saw wave top voltage.
func (r *RegisterTouchcfgType) SetTouchdrefh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchcfgFieldTouchdrefhMask)|(uint32(value)<<RegisterTouchcfgFieldTouchdrefhShift))
}

const (
	RegisterTouchcfgFieldTouchxpdbiasShift = 31
	RegisterTouchcfgFieldTouchxpdbiasMask  = 0x80000000
)

// GetTouchxpdbias touch sensor bias power on.
func (r *RegisterTouchcfgType) GetTouchxpdbias() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchcfgFieldTouchxpdbiasMask) != 0
}

// SetTouchxpdbias touch sensor bias power on.
func (r *RegisterTouchcfgType) SetTouchxpdbias(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchcfgFieldTouchxpdbiasMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchcfgFieldTouchxpdbiasMask)
	}
}

type RegisterTouchpad0Type uint32

func (r *RegisterTouchpad0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad0FieldTogpioShift = 12
	RegisterTouchpad0FieldTogpioMask  = 0x1000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale GPIO4
func (r *RegisterTouchpad0Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale GPIO4
func (r *RegisterTouchpad0Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldTogpioMask)
	}
}

const (
	RegisterTouchpad0FieldFunieShift = 13
	RegisterTouchpad0FieldFunieMask  = 0x2000
)

// GetFunie the input enable of the pad
func (r *RegisterTouchpad0Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldFunieMask) != 0
}

// SetFunie the input enable of the pad
func (r *RegisterTouchpad0Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldFunieMask)
	}
}

const (
	RegisterTouchpad0FieldSlpoeShift = 14
	RegisterTouchpad0FieldSlpoeMask  = 0x4000
)

// GetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad0Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldSlpoeMask) != 0
}

// SetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad0Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad0FieldSlpieShift = 15
	RegisterTouchpad0FieldSlpieMask  = 0x8000
)

// GetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad0Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldSlpieMask) != 0
}

// SetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad0Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldSlpieMask)
	}
}

const (
	RegisterTouchpad0FieldSlpselShift = 16
	RegisterTouchpad0FieldSlpselMask  = 0x10000
)

// GetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad0Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldSlpselMask) != 0
}

// SetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad0Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldSlpselMask)
	}
}

const (
	RegisterTouchpad0FieldFunselShift = 17
	RegisterTouchpad0FieldFunselMask  = 0x60000
)

// GetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad0Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldFunselMask) >> RegisterTouchpad0FieldFunselShift)
}

// SetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad0Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldFunselMask)|(uint32(value)<<RegisterTouchpad0FieldFunselShift))
}

const (
	RegisterTouchpad0FieldMuxselShift = 19
	RegisterTouchpad0FieldMuxselMask  = 0x80000
)

// GetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad0Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldMuxselMask) != 0
}

// SetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad0Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldMuxselMask)
	}
}

const (
	RegisterTouchpad0FieldXpdShift = 20
	RegisterTouchpad0FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad0Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad0Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldXpdMask)
	}
}

const (
	RegisterTouchpad0FieldTieoptShift = 21
	RegisterTouchpad0FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad0Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad0Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldTieoptMask)
	}
}

const (
	RegisterTouchpad0FieldStartShift = 22
	RegisterTouchpad0FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad0Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad0Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldStartMask)
	}
}

const (
	RegisterTouchpad0FieldDacShift = 23
	RegisterTouchpad0FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad0Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldDacMask) >> RegisterTouchpad0FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad0Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldDacMask)|(uint32(value)<<RegisterTouchpad0FieldDacShift))
}

const (
	RegisterTouchpad0FieldRueShift = 27
	RegisterTouchpad0FieldRueMask  = 0x8000000
)

// GetRue the pull up enable of the pad
func (r *RegisterTouchpad0Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldRueMask) != 0
}

// SetRue the pull up enable of the pad
func (r *RegisterTouchpad0Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldRueMask)
	}
}

const (
	RegisterTouchpad0FieldRdeShift = 28
	RegisterTouchpad0FieldRdeMask  = 0x10000000
)

// GetRde the pull down enable of the pad
func (r *RegisterTouchpad0Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldRdeMask) != 0
}

// SetRde the pull down enable of the pad
func (r *RegisterTouchpad0Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldRdeMask)
	}
}

const (
	RegisterTouchpad0FieldDrvShift = 29
	RegisterTouchpad0FieldDrvMask  = 0x60000000
)

// GetDrv the driver strength of the pad
func (r *RegisterTouchpad0Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldDrvMask) >> RegisterTouchpad0FieldDrvShift)
}

// SetDrv the driver strength of the pad
func (r *RegisterTouchpad0Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldDrvMask)|(uint32(value)<<RegisterTouchpad0FieldDrvShift))
}

const (
	RegisterTouchpad0FieldHoldShift = 31
	RegisterTouchpad0FieldHoldMask  = 0x80000000
)

// GetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad0Type) GetHold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldHoldMask) != 0
}

// SetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad0Type) SetHold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldHoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldHoldMask)
	}
}

type RegisterTouchpad1Type uint32

func (r *RegisterTouchpad1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad1FieldTogpioShift = 12
	RegisterTouchpad1FieldTogpioMask  = 0x1000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.GPIO0
func (r *RegisterTouchpad1Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.GPIO0
func (r *RegisterTouchpad1Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldTogpioMask)
	}
}

const (
	RegisterTouchpad1FieldFunieShift = 13
	RegisterTouchpad1FieldFunieMask  = 0x2000
)

// GetFunie the input enable of the pad
func (r *RegisterTouchpad1Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldFunieMask) != 0
}

// SetFunie the input enable of the pad
func (r *RegisterTouchpad1Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldFunieMask)
	}
}

const (
	RegisterTouchpad1FieldSlpoeShift = 14
	RegisterTouchpad1FieldSlpoeMask  = 0x4000
)

// GetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad1Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldSlpoeMask) != 0
}

// SetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad1Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad1FieldSlpieShift = 15
	RegisterTouchpad1FieldSlpieMask  = 0x8000
)

// GetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad1Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldSlpieMask) != 0
}

// SetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad1Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldSlpieMask)
	}
}

const (
	RegisterTouchpad1FieldSlpselShift = 16
	RegisterTouchpad1FieldSlpselMask  = 0x10000
)

// GetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad1Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldSlpselMask) != 0
}

// SetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad1Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldSlpselMask)
	}
}

const (
	RegisterTouchpad1FieldFunselShift = 17
	RegisterTouchpad1FieldFunselMask  = 0x60000
)

// GetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad1Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldFunselMask) >> RegisterTouchpad1FieldFunselShift)
}

// SetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad1Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldFunselMask)|(uint32(value)<<RegisterTouchpad1FieldFunselShift))
}

const (
	RegisterTouchpad1FieldMuxselShift = 19
	RegisterTouchpad1FieldMuxselMask  = 0x80000
)

// GetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad1Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldMuxselMask) != 0
}

// SetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad1Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldMuxselMask)
	}
}

const (
	RegisterTouchpad1FieldXpdShift = 20
	RegisterTouchpad1FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad1Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad1Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldXpdMask)
	}
}

const (
	RegisterTouchpad1FieldTieoptShift = 21
	RegisterTouchpad1FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad1Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad1Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldTieoptMask)
	}
}

const (
	RegisterTouchpad1FieldStartShift = 22
	RegisterTouchpad1FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad1Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad1Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldStartMask)
	}
}

const (
	RegisterTouchpad1FieldDacShift = 23
	RegisterTouchpad1FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad1Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldDacMask) >> RegisterTouchpad1FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad1Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldDacMask)|(uint32(value)<<RegisterTouchpad1FieldDacShift))
}

const (
	RegisterTouchpad1FieldRueShift = 27
	RegisterTouchpad1FieldRueMask  = 0x8000000
)

// GetRue the pull up enable of the pad
func (r *RegisterTouchpad1Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldRueMask) != 0
}

// SetRue the pull up enable of the pad
func (r *RegisterTouchpad1Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldRueMask)
	}
}

const (
	RegisterTouchpad1FieldRdeShift = 28
	RegisterTouchpad1FieldRdeMask  = 0x10000000
)

// GetRde the pull down enable of the pad
func (r *RegisterTouchpad1Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldRdeMask) != 0
}

// SetRde the pull down enable of the pad
func (r *RegisterTouchpad1Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldRdeMask)
	}
}

const (
	RegisterTouchpad1FieldDrvShift = 29
	RegisterTouchpad1FieldDrvMask  = 0x60000000
)

// GetDrv the driver strength of the pad
func (r *RegisterTouchpad1Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldDrvMask) >> RegisterTouchpad1FieldDrvShift)
}

// SetDrv the driver strength of the pad
func (r *RegisterTouchpad1Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldDrvMask)|(uint32(value)<<RegisterTouchpad1FieldDrvShift))
}

const (
	RegisterTouchpad1FieldHoldShift = 31
	RegisterTouchpad1FieldHoldMask  = 0x80000000
)

func (r *RegisterTouchpad1Type) GetHold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldHoldMask) != 0
}

func (r *RegisterTouchpad1Type) SetHold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldHoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldHoldMask)
	}
}

type RegisterTouchpad2Type uint32

func (r *RegisterTouchpad2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad2FieldTogpioShift = 12
	RegisterTouchpad2FieldTogpioMask  = 0x1000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.GPIO2
func (r *RegisterTouchpad2Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.GPIO2
func (r *RegisterTouchpad2Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldTogpioMask)
	}
}

const (
	RegisterTouchpad2FieldFunieShift = 13
	RegisterTouchpad2FieldFunieMask  = 0x2000
)

// GetFunie the input enable of the pad
func (r *RegisterTouchpad2Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldFunieMask) != 0
}

// SetFunie the input enable of the pad
func (r *RegisterTouchpad2Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldFunieMask)
	}
}

const (
	RegisterTouchpad2FieldSlpoeShift = 14
	RegisterTouchpad2FieldSlpoeMask  = 0x4000
)

// GetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad2Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldSlpoeMask) != 0
}

// SetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad2Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad2FieldSlpieShift = 15
	RegisterTouchpad2FieldSlpieMask  = 0x8000
)

// GetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad2Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldSlpieMask) != 0
}

// SetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad2Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldSlpieMask)
	}
}

const (
	RegisterTouchpad2FieldSlpselShift = 16
	RegisterTouchpad2FieldSlpselMask  = 0x10000
)

// GetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad2Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldSlpselMask) != 0
}

// SetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad2Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldSlpselMask)
	}
}

const (
	RegisterTouchpad2FieldFunselShift = 17
	RegisterTouchpad2FieldFunselMask  = 0x60000
)

// GetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad2Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldFunselMask) >> RegisterTouchpad2FieldFunselShift)
}

// SetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad2Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldFunselMask)|(uint32(value)<<RegisterTouchpad2FieldFunselShift))
}

const (
	RegisterTouchpad2FieldMuxselShift = 19
	RegisterTouchpad2FieldMuxselMask  = 0x80000
)

// GetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad2Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldMuxselMask) != 0
}

// SetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad2Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldMuxselMask)
	}
}

const (
	RegisterTouchpad2FieldXpdShift = 20
	RegisterTouchpad2FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad2Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad2Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldXpdMask)
	}
}

const (
	RegisterTouchpad2FieldTieoptShift = 21
	RegisterTouchpad2FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad2Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad2Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldTieoptMask)
	}
}

const (
	RegisterTouchpad2FieldStartShift = 22
	RegisterTouchpad2FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad2Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad2Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldStartMask)
	}
}

const (
	RegisterTouchpad2FieldDacShift = 23
	RegisterTouchpad2FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad2Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldDacMask) >> RegisterTouchpad2FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad2Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldDacMask)|(uint32(value)<<RegisterTouchpad2FieldDacShift))
}

const (
	RegisterTouchpad2FieldRueShift = 27
	RegisterTouchpad2FieldRueMask  = 0x8000000
)

// GetRue the pull up enable of the pad
func (r *RegisterTouchpad2Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldRueMask) != 0
}

// SetRue the pull up enable of the pad
func (r *RegisterTouchpad2Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldRueMask)
	}
}

const (
	RegisterTouchpad2FieldRdeShift = 28
	RegisterTouchpad2FieldRdeMask  = 0x10000000
)

// GetRde the pull down enable of the pad
func (r *RegisterTouchpad2Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldRdeMask) != 0
}

// SetRde the pull down enable of the pad
func (r *RegisterTouchpad2Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldRdeMask)
	}
}

const (
	RegisterTouchpad2FieldDrvShift = 29
	RegisterTouchpad2FieldDrvMask  = 0x60000000
)

// GetDrv the driver strength of the pad
func (r *RegisterTouchpad2Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldDrvMask) >> RegisterTouchpad2FieldDrvShift)
}

// SetDrv the driver strength of the pad
func (r *RegisterTouchpad2Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldDrvMask)|(uint32(value)<<RegisterTouchpad2FieldDrvShift))
}

const (
	RegisterTouchpad2FieldHoldShift = 31
	RegisterTouchpad2FieldHoldMask  = 0x80000000
)

// GetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad2Type) GetHold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldHoldMask) != 0
}

// SetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad2Type) SetHold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldHoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldHoldMask)
	}
}

type RegisterTouchpad3Type uint32

func (r *RegisterTouchpad3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad3FieldTogpioShift = 12
	RegisterTouchpad3FieldTogpioMask  = 0x1000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.MTDO
func (r *RegisterTouchpad3Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.MTDO
func (r *RegisterTouchpad3Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldTogpioMask)
	}
}

const (
	RegisterTouchpad3FieldFunieShift = 13
	RegisterTouchpad3FieldFunieMask  = 0x2000
)

// GetFunie the input enable of the pad
func (r *RegisterTouchpad3Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldFunieMask) != 0
}

// SetFunie the input enable of the pad
func (r *RegisterTouchpad3Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldFunieMask)
	}
}

const (
	RegisterTouchpad3FieldSlpoeShift = 14
	RegisterTouchpad3FieldSlpoeMask  = 0x4000
)

// GetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad3Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldSlpoeMask) != 0
}

// SetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad3Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad3FieldSlpieShift = 15
	RegisterTouchpad3FieldSlpieMask  = 0x8000
)

// GetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad3Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldSlpieMask) != 0
}

// SetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad3Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldSlpieMask)
	}
}

const (
	RegisterTouchpad3FieldSlpselShift = 16
	RegisterTouchpad3FieldSlpselMask  = 0x10000
)

// GetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad3Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldSlpselMask) != 0
}

// SetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad3Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldSlpselMask)
	}
}

const (
	RegisterTouchpad3FieldFunselShift = 17
	RegisterTouchpad3FieldFunselMask  = 0x60000
)

// GetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad3Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldFunselMask) >> RegisterTouchpad3FieldFunselShift)
}

// SetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad3Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldFunselMask)|(uint32(value)<<RegisterTouchpad3FieldFunselShift))
}

const (
	RegisterTouchpad3FieldMuxselShift = 19
	RegisterTouchpad3FieldMuxselMask  = 0x80000
)

// GetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad3Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldMuxselMask) != 0
}

// SetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad3Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldMuxselMask)
	}
}

const (
	RegisterTouchpad3FieldXpdShift = 20
	RegisterTouchpad3FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad3Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad3Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldXpdMask)
	}
}

const (
	RegisterTouchpad3FieldTieoptShift = 21
	RegisterTouchpad3FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad3Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad3Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldTieoptMask)
	}
}

const (
	RegisterTouchpad3FieldStartShift = 22
	RegisterTouchpad3FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad3Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad3Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldStartMask)
	}
}

const (
	RegisterTouchpad3FieldDacShift = 23
	RegisterTouchpad3FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad3Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldDacMask) >> RegisterTouchpad3FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad3Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldDacMask)|(uint32(value)<<RegisterTouchpad3FieldDacShift))
}

const (
	RegisterTouchpad3FieldRueShift = 27
	RegisterTouchpad3FieldRueMask  = 0x8000000
)

// GetRue the pull up enable of the pad
func (r *RegisterTouchpad3Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldRueMask) != 0
}

// SetRue the pull up enable of the pad
func (r *RegisterTouchpad3Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldRueMask)
	}
}

const (
	RegisterTouchpad3FieldRdeShift = 28
	RegisterTouchpad3FieldRdeMask  = 0x10000000
)

// GetRde the pull down enable of the pad
func (r *RegisterTouchpad3Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldRdeMask) != 0
}

// SetRde the pull down enable of the pad
func (r *RegisterTouchpad3Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldRdeMask)
	}
}

const (
	RegisterTouchpad3FieldDrvShift = 29
	RegisterTouchpad3FieldDrvMask  = 0x60000000
)

// GetDrv the driver strength of the pad
func (r *RegisterTouchpad3Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldDrvMask) >> RegisterTouchpad3FieldDrvShift)
}

// SetDrv the driver strength of the pad
func (r *RegisterTouchpad3Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldDrvMask)|(uint32(value)<<RegisterTouchpad3FieldDrvShift))
}

const (
	RegisterTouchpad3FieldHoldShift = 31
	RegisterTouchpad3FieldHoldMask  = 0x80000000
)

// GetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad3Type) GetHold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldHoldMask) != 0
}

// SetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad3Type) SetHold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldHoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldHoldMask)
	}
}

type RegisterTouchpad4Type uint32

func (r *RegisterTouchpad4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad4FieldTogpioShift = 12
	RegisterTouchpad4FieldTogpioMask  = 0x1000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.MTCK
func (r *RegisterTouchpad4Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.MTCK
func (r *RegisterTouchpad4Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldTogpioMask)
	}
}

const (
	RegisterTouchpad4FieldFunieShift = 13
	RegisterTouchpad4FieldFunieMask  = 0x2000
)

// GetFunie the input enable of the pad
func (r *RegisterTouchpad4Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldFunieMask) != 0
}

// SetFunie the input enable of the pad
func (r *RegisterTouchpad4Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldFunieMask)
	}
}

const (
	RegisterTouchpad4FieldSlpoeShift = 14
	RegisterTouchpad4FieldSlpoeMask  = 0x4000
)

// GetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad4Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldSlpoeMask) != 0
}

// SetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad4Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad4FieldSlpieShift = 15
	RegisterTouchpad4FieldSlpieMask  = 0x8000
)

// GetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad4Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldSlpieMask) != 0
}

// SetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad4Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldSlpieMask)
	}
}

const (
	RegisterTouchpad4FieldSlpselShift = 16
	RegisterTouchpad4FieldSlpselMask  = 0x10000
)

// GetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad4Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldSlpselMask) != 0
}

// SetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad4Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldSlpselMask)
	}
}

const (
	RegisterTouchpad4FieldFunselShift = 17
	RegisterTouchpad4FieldFunselMask  = 0x60000
)

// GetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad4Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldFunselMask) >> RegisterTouchpad4FieldFunselShift)
}

// SetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad4Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldFunselMask)|(uint32(value)<<RegisterTouchpad4FieldFunselShift))
}

const (
	RegisterTouchpad4FieldMuxselShift = 19
	RegisterTouchpad4FieldMuxselMask  = 0x80000
)

// GetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad4Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldMuxselMask) != 0
}

// SetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad4Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldMuxselMask)
	}
}

const (
	RegisterTouchpad4FieldXpdShift = 20
	RegisterTouchpad4FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad4Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad4Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldXpdMask)
	}
}

const (
	RegisterTouchpad4FieldTieoptShift = 21
	RegisterTouchpad4FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad4Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad4Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldTieoptMask)
	}
}

const (
	RegisterTouchpad4FieldStartShift = 22
	RegisterTouchpad4FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad4Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad4Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldStartMask)
	}
}

const (
	RegisterTouchpad4FieldDacShift = 23
	RegisterTouchpad4FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad4Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldDacMask) >> RegisterTouchpad4FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad4Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldDacMask)|(uint32(value)<<RegisterTouchpad4FieldDacShift))
}

const (
	RegisterTouchpad4FieldRueShift = 27
	RegisterTouchpad4FieldRueMask  = 0x8000000
)

// GetRue the pull up enable of the pad
func (r *RegisterTouchpad4Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldRueMask) != 0
}

// SetRue the pull up enable of the pad
func (r *RegisterTouchpad4Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldRueMask)
	}
}

const (
	RegisterTouchpad4FieldRdeShift = 28
	RegisterTouchpad4FieldRdeMask  = 0x10000000
)

// GetRde the pull down enable of the pad
func (r *RegisterTouchpad4Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldRdeMask) != 0
}

// SetRde the pull down enable of the pad
func (r *RegisterTouchpad4Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldRdeMask)
	}
}

const (
	RegisterTouchpad4FieldDrvShift = 29
	RegisterTouchpad4FieldDrvMask  = 0x60000000
)

// GetDrv the driver strength of the pad
func (r *RegisterTouchpad4Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldDrvMask) >> RegisterTouchpad4FieldDrvShift)
}

// SetDrv the driver strength of the pad
func (r *RegisterTouchpad4Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldDrvMask)|(uint32(value)<<RegisterTouchpad4FieldDrvShift))
}

const (
	RegisterTouchpad4FieldHoldShift = 31
	RegisterTouchpad4FieldHoldMask  = 0x80000000
)

// GetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad4Type) GetHold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldHoldMask) != 0
}

// SetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad4Type) SetHold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldHoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldHoldMask)
	}
}

type RegisterTouchpad5Type uint32

func (r *RegisterTouchpad5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad5FieldTogpioShift = 12
	RegisterTouchpad5FieldTogpioMask  = 0x1000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.MTDI
func (r *RegisterTouchpad5Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.MTDI
func (r *RegisterTouchpad5Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldTogpioMask)
	}
}

const (
	RegisterTouchpad5FieldFunieShift = 13
	RegisterTouchpad5FieldFunieMask  = 0x2000
)

// GetFunie the input enable of the pad
func (r *RegisterTouchpad5Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldFunieMask) != 0
}

// SetFunie the input enable of the pad
func (r *RegisterTouchpad5Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldFunieMask)
	}
}

const (
	RegisterTouchpad5FieldSlpoeShift = 14
	RegisterTouchpad5FieldSlpoeMask  = 0x4000
)

// GetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad5Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldSlpoeMask) != 0
}

// SetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad5Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad5FieldSlpieShift = 15
	RegisterTouchpad5FieldSlpieMask  = 0x8000
)

// GetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad5Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldSlpieMask) != 0
}

// SetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad5Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldSlpieMask)
	}
}

const (
	RegisterTouchpad5FieldSlpselShift = 16
	RegisterTouchpad5FieldSlpselMask  = 0x10000
)

// GetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad5Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldSlpselMask) != 0
}

// SetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad5Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldSlpselMask)
	}
}

const (
	RegisterTouchpad5FieldFunselShift = 17
	RegisterTouchpad5FieldFunselMask  = 0x60000
)

// GetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad5Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldFunselMask) >> RegisterTouchpad5FieldFunselShift)
}

// SetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad5Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldFunselMask)|(uint32(value)<<RegisterTouchpad5FieldFunselShift))
}

const (
	RegisterTouchpad5FieldMuxselShift = 19
	RegisterTouchpad5FieldMuxselMask  = 0x80000
)

// GetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad5Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldMuxselMask) != 0
}

// SetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad5Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldMuxselMask)
	}
}

const (
	RegisterTouchpad5FieldXpdShift = 20
	RegisterTouchpad5FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad5Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad5Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldXpdMask)
	}
}

const (
	RegisterTouchpad5FieldTieoptShift = 21
	RegisterTouchpad5FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad5Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad5Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldTieoptMask)
	}
}

const (
	RegisterTouchpad5FieldStartShift = 22
	RegisterTouchpad5FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad5Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad5Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldStartMask)
	}
}

const (
	RegisterTouchpad5FieldDacShift = 23
	RegisterTouchpad5FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad5Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldDacMask) >> RegisterTouchpad5FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad5Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldDacMask)|(uint32(value)<<RegisterTouchpad5FieldDacShift))
}

const (
	RegisterTouchpad5FieldRueShift = 27
	RegisterTouchpad5FieldRueMask  = 0x8000000
)

// GetRue the pull up enable of the pad
func (r *RegisterTouchpad5Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldRueMask) != 0
}

// SetRue the pull up enable of the pad
func (r *RegisterTouchpad5Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldRueMask)
	}
}

const (
	RegisterTouchpad5FieldRdeShift = 28
	RegisterTouchpad5FieldRdeMask  = 0x10000000
)

// GetRde the pull down enable of the pad
func (r *RegisterTouchpad5Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldRdeMask) != 0
}

// SetRde the pull down enable of the pad
func (r *RegisterTouchpad5Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldRdeMask)
	}
}

const (
	RegisterTouchpad5FieldDrvShift = 29
	RegisterTouchpad5FieldDrvMask  = 0x60000000
)

// GetDrv the driver strength of the pad
func (r *RegisterTouchpad5Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldDrvMask) >> RegisterTouchpad5FieldDrvShift)
}

// SetDrv the driver strength of the pad
func (r *RegisterTouchpad5Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldDrvMask)|(uint32(value)<<RegisterTouchpad5FieldDrvShift))
}

const (
	RegisterTouchpad5FieldHoldShift = 31
	RegisterTouchpad5FieldHoldMask  = 0x80000000
)

// GetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad5Type) GetHold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldHoldMask) != 0
}

// SetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad5Type) SetHold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldHoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldHoldMask)
	}
}

type RegisterTouchpad6Type uint32

func (r *RegisterTouchpad6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad6FieldTogpioShift = 12
	RegisterTouchpad6FieldTogpioMask  = 0x1000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.MTMS
func (r *RegisterTouchpad6Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.MTMS
func (r *RegisterTouchpad6Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldTogpioMask)
	}
}

const (
	RegisterTouchpad6FieldFunieShift = 13
	RegisterTouchpad6FieldFunieMask  = 0x2000
)

// GetFunie the input enable of the pad
func (r *RegisterTouchpad6Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldFunieMask) != 0
}

// SetFunie the input enable of the pad
func (r *RegisterTouchpad6Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldFunieMask)
	}
}

const (
	RegisterTouchpad6FieldSlpoeShift = 14
	RegisterTouchpad6FieldSlpoeMask  = 0x4000
)

// GetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad6Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldSlpoeMask) != 0
}

// SetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad6Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad6FieldSlpieShift = 15
	RegisterTouchpad6FieldSlpieMask  = 0x8000
)

// GetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad6Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldSlpieMask) != 0
}

// SetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad6Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldSlpieMask)
	}
}

const (
	RegisterTouchpad6FieldSlpselShift = 16
	RegisterTouchpad6FieldSlpselMask  = 0x10000
)

// GetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad6Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldSlpselMask) != 0
}

// SetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad6Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldSlpselMask)
	}
}

const (
	RegisterTouchpad6FieldFunselShift = 17
	RegisterTouchpad6FieldFunselMask  = 0x60000
)

// GetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad6Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldFunselMask) >> RegisterTouchpad6FieldFunselShift)
}

// SetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad6Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldFunselMask)|(uint32(value)<<RegisterTouchpad6FieldFunselShift))
}

const (
	RegisterTouchpad6FieldMuxselShift = 19
	RegisterTouchpad6FieldMuxselMask  = 0x80000
)

// GetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad6Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldMuxselMask) != 0
}

// SetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad6Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldMuxselMask)
	}
}

const (
	RegisterTouchpad6FieldXpdShift = 20
	RegisterTouchpad6FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad6Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad6Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldXpdMask)
	}
}

const (
	RegisterTouchpad6FieldTieoptShift = 21
	RegisterTouchpad6FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad6Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad6Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldTieoptMask)
	}
}

const (
	RegisterTouchpad6FieldStartShift = 22
	RegisterTouchpad6FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad6Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad6Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldStartMask)
	}
}

const (
	RegisterTouchpad6FieldDacShift = 23
	RegisterTouchpad6FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad6Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldDacMask) >> RegisterTouchpad6FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad6Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldDacMask)|(uint32(value)<<RegisterTouchpad6FieldDacShift))
}

const (
	RegisterTouchpad6FieldRueShift = 27
	RegisterTouchpad6FieldRueMask  = 0x8000000
)

// GetRue the pull up enable of the pad
func (r *RegisterTouchpad6Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldRueMask) != 0
}

// SetRue the pull up enable of the pad
func (r *RegisterTouchpad6Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldRueMask)
	}
}

const (
	RegisterTouchpad6FieldRdeShift = 28
	RegisterTouchpad6FieldRdeMask  = 0x10000000
)

// GetRde the pull down enable of the pad
func (r *RegisterTouchpad6Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldRdeMask) != 0
}

// SetRde the pull down enable of the pad
func (r *RegisterTouchpad6Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldRdeMask)
	}
}

const (
	RegisterTouchpad6FieldDrvShift = 29
	RegisterTouchpad6FieldDrvMask  = 0x60000000
)

// GetDrv the driver strength of the pad
func (r *RegisterTouchpad6Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldDrvMask) >> RegisterTouchpad6FieldDrvShift)
}

// SetDrv the driver strength of the pad
func (r *RegisterTouchpad6Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldDrvMask)|(uint32(value)<<RegisterTouchpad6FieldDrvShift))
}

const (
	RegisterTouchpad6FieldHoldShift = 31
	RegisterTouchpad6FieldHoldMask  = 0x80000000
)

// GetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad6Type) GetHold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldHoldMask) != 0
}

// SetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad6Type) SetHold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldHoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldHoldMask)
	}
}

type RegisterTouchpad7Type uint32

func (r *RegisterTouchpad7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad7FieldTogpioShift = 12
	RegisterTouchpad7FieldTogpioMask  = 0x1000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.GPIO27
func (r *RegisterTouchpad7Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale.GPIO27
func (r *RegisterTouchpad7Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldTogpioMask)
	}
}

const (
	RegisterTouchpad7FieldFunieShift = 13
	RegisterTouchpad7FieldFunieMask  = 0x2000
)

// GetFunie the input enable of the pad
func (r *RegisterTouchpad7Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldFunieMask) != 0
}

// SetFunie the input enable of the pad
func (r *RegisterTouchpad7Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldFunieMask)
	}
}

const (
	RegisterTouchpad7FieldSlpoeShift = 14
	RegisterTouchpad7FieldSlpoeMask  = 0x4000
)

// GetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad7Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldSlpoeMask) != 0
}

// SetSlpoe the output enable of the pad in sleep status
func (r *RegisterTouchpad7Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad7FieldSlpieShift = 15
	RegisterTouchpad7FieldSlpieMask  = 0x8000
)

// GetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad7Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldSlpieMask) != 0
}

// SetSlpie the input enable of the pad in sleep status
func (r *RegisterTouchpad7Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldSlpieMask)
	}
}

const (
	RegisterTouchpad7FieldSlpselShift = 16
	RegisterTouchpad7FieldSlpselMask  = 0x10000
)

// GetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad7Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldSlpselMask) != 0
}

// SetSlpsel the sleep status selection signal of the pad
func (r *RegisterTouchpad7Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldSlpselMask)
	}
}

const (
	RegisterTouchpad7FieldFunselShift = 17
	RegisterTouchpad7FieldFunselMask  = 0x60000
)

// GetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad7Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldFunselMask) >> RegisterTouchpad7FieldFunselShift)
}

// SetFunsel the functional selection signal of the pad
func (r *RegisterTouchpad7Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldFunselMask)|(uint32(value)<<RegisterTouchpad7FieldFunselShift))
}

const (
	RegisterTouchpad7FieldMuxselShift = 19
	RegisterTouchpad7FieldMuxselMask  = 0x80000
)

// GetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad7Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldMuxselMask) != 0
}

// SetMuxsel Ò1Ó select the digital function Ó0Óslection the rtc function
func (r *RegisterTouchpad7Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldMuxselMask)
	}
}

const (
	RegisterTouchpad7FieldXpdShift = 20
	RegisterTouchpad7FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad7Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad7Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldXpdMask)
	}
}

const (
	RegisterTouchpad7FieldTieoptShift = 21
	RegisterTouchpad7FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad7Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad7Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldTieoptMask)
	}
}

const (
	RegisterTouchpad7FieldStartShift = 22
	RegisterTouchpad7FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad7Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad7Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldStartMask)
	}
}

const (
	RegisterTouchpad7FieldDacShift = 23
	RegisterTouchpad7FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad7Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldDacMask) >> RegisterTouchpad7FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad7Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldDacMask)|(uint32(value)<<RegisterTouchpad7FieldDacShift))
}

const (
	RegisterTouchpad7FieldRueShift = 27
	RegisterTouchpad7FieldRueMask  = 0x8000000
)

// GetRue the pull up enable of the pad
func (r *RegisterTouchpad7Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldRueMask) != 0
}

// SetRue the pull up enable of the pad
func (r *RegisterTouchpad7Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldRueMask)
	}
}

const (
	RegisterTouchpad7FieldRdeShift = 28
	RegisterTouchpad7FieldRdeMask  = 0x10000000
)

// GetRde the pull down enable of the pad
func (r *RegisterTouchpad7Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldRdeMask) != 0
}

// SetRde the pull down enable of the pad
func (r *RegisterTouchpad7Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldRdeMask)
	}
}

const (
	RegisterTouchpad7FieldDrvShift = 29
	RegisterTouchpad7FieldDrvMask  = 0x60000000
)

// GetDrv the driver strength of the pad
func (r *RegisterTouchpad7Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldDrvMask) >> RegisterTouchpad7FieldDrvShift)
}

// SetDrv the driver strength of the pad
func (r *RegisterTouchpad7Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldDrvMask)|(uint32(value)<<RegisterTouchpad7FieldDrvShift))
}

const (
	RegisterTouchpad7FieldHoldShift = 31
	RegisterTouchpad7FieldHoldMask  = 0x80000000
)

// GetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad7Type) GetHold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldHoldMask) != 0
}

// SetHold hold the current value of the output when setting the hold to Ò1Ó
func (r *RegisterTouchpad7Type) SetHold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldHoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldHoldMask)
	}
}

type RegisterTouchpad8Type uint32

func (r *RegisterTouchpad8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad8FieldTogpioShift = 19
	RegisterTouchpad8FieldTogpioMask  = 0x80000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale
func (r *RegisterTouchpad8Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale
func (r *RegisterTouchpad8Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldTogpioMask)
	}
}

const (
	RegisterTouchpad8FieldXpdShift = 20
	RegisterTouchpad8FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad8Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad8Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldXpdMask)
	}
}

const (
	RegisterTouchpad8FieldTieoptShift = 21
	RegisterTouchpad8FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad8Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad8Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldTieoptMask)
	}
}

const (
	RegisterTouchpad8FieldStartShift = 22
	RegisterTouchpad8FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad8Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad8Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldStartMask)
	}
}

const (
	RegisterTouchpad8FieldDacShift = 23
	RegisterTouchpad8FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad8Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldDacMask) >> RegisterTouchpad8FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad8Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldDacMask)|(uint32(value)<<RegisterTouchpad8FieldDacShift))
}

type RegisterTouchpad9Type uint32

func (r *RegisterTouchpad9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad9FieldTogpioShift = 19
	RegisterTouchpad9FieldTogpioMask  = 0x80000
)

// GetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale
func (r *RegisterTouchpad9Type) GetTogpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldTogpioMask) != 0
}

// SetTogpio connect the rtc pad input to digital pad input Ó0Ó is availbale
func (r *RegisterTouchpad9Type) SetTogpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldTogpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldTogpioMask)
	}
}

const (
	RegisterTouchpad9FieldXpdShift = 20
	RegisterTouchpad9FieldXpdMask  = 0x100000
)

// GetXpd touch sensor power on.
func (r *RegisterTouchpad9Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldXpdMask) != 0
}

// SetXpd touch sensor power on.
func (r *RegisterTouchpad9Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldXpdMask)
	}
}

const (
	RegisterTouchpad9FieldTieoptShift = 21
	RegisterTouchpad9FieldTieoptMask  = 0x200000
)

// GetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad9Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldTieoptMask) != 0
}

// SetTieopt default touch sensor tie option. 0: tie low 1: tie high.
func (r *RegisterTouchpad9Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldTieoptMask)
	}
}

const (
	RegisterTouchpad9FieldStartShift = 22
	RegisterTouchpad9FieldStartMask  = 0x400000
)

// GetStart start touch sensor.
func (r *RegisterTouchpad9Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldStartMask) != 0
}

// SetStart start touch sensor.
func (r *RegisterTouchpad9Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldStartMask)
	}
}

const (
	RegisterTouchpad9FieldDacShift = 23
	RegisterTouchpad9FieldDacMask  = 0x3800000
)

// GetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad9Type) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldDacMask) >> RegisterTouchpad9FieldDacShift)
}

// SetDac touch sensor slope control. 3-bit for each touch panel default 100.
func (r *RegisterTouchpad9Type) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldDacMask)|(uint32(value)<<RegisterTouchpad9FieldDacShift))
}

type RegisterExtwakeup0Type uint32

func (r *RegisterExtwakeup0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtwakeup0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtwakeup0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtwakeup0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtwakeup0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtwakeup0FieldSelShift = 27
	RegisterExtwakeup0FieldSelMask  = 0xf8000000
)

// GetSel select the wakeup source Ó0Ó select GPIO0 Ó1Ó select GPIO2 ...Ò17Ó select GPIO17
func (r *RegisterExtwakeup0Type) GetSel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeup0FieldSelMask) >> RegisterExtwakeup0FieldSelShift)
}

// SetSel select the wakeup source Ó0Ó select GPIO0 Ó1Ó select GPIO2 ...Ò17Ó select GPIO17
func (r *RegisterExtwakeup0Type) SetSel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeup0FieldSelMask)|(uint32(value)<<RegisterExtwakeup0FieldSelShift))
}

type RegisterXtlextctrType uint32

func (r *RegisterXtlextctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXtlextctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXtlextctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXtlextctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXtlextctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXtlextctrFieldSelShift = 27
	RegisterXtlextctrFieldSelMask  = 0xf8000000
)

// GetSel select the external xtl power source Ó0Ó select GPIO0 Ó1Ó select GPIO2 ...Ò17Ó select GPIO17
func (r *RegisterXtlextctrType) GetSel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtlextctrFieldSelMask) >> RegisterXtlextctrFieldSelShift)
}

// SetSel select the external xtl power source Ó0Ó select GPIO0 Ó1Ó select GPIO2 ...Ò17Ó select GPIO17
func (r *RegisterXtlextctrType) SetSel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtlextctrFieldSelMask)|(uint32(value)<<RegisterXtlextctrFieldSelShift))
}

type RegisterSari2cioType uint32

func (r *RegisterSari2cioType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSari2cioType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSari2cioType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSari2cioType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSari2cioType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSari2cioFieldSardebugbitselShift = 23
	RegisterSari2cioFieldSardebugbitselMask  = 0xf800000
)

func (r *RegisterSari2cioType) GetSardebugbitsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cioFieldSardebugbitselMask) >> RegisterSari2cioFieldSardebugbitselShift)
}

func (r *RegisterSari2cioType) SetSardebugbitsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cioFieldSardebugbitselMask)|(uint32(value)<<RegisterSari2cioFieldSardebugbitselShift))
}

const (
	RegisterSari2cioFieldSari2csclselShift = 28
	RegisterSari2cioFieldSari2csclselMask  = 0x30000000
)

// GetSari2csclsel Ò0Ó using TOUCH_PAD[0] as i2c clk Ò1Ó using TOUCH_PAD[2] as i2c clk
func (r *RegisterSari2cioType) GetSari2csclsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cioFieldSari2csclselMask) >> RegisterSari2cioFieldSari2csclselShift)
}

// SetSari2csclsel Ò0Ó using TOUCH_PAD[0] as i2c clk Ò1Ó using TOUCH_PAD[2] as i2c clk
func (r *RegisterSari2cioType) SetSari2csclsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cioFieldSari2csclselMask)|(uint32(value)<<RegisterSari2cioFieldSari2csclselShift))
}

const (
	RegisterSari2cioFieldSari2csdaselShift = 30
	RegisterSari2cioFieldSari2csdaselMask  = 0xc0000000
)

// GetSari2csdasel Ò0Ó using TOUCH_PAD[1] as i2c sda Ò1Ó using TOUCH_PAD[3] as i2c sda
func (r *RegisterSari2cioType) GetSari2csdasel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cioFieldSari2csdaselMask) >> RegisterSari2cioFieldSari2csdaselShift)
}

// SetSari2csdasel Ò0Ó using TOUCH_PAD[1] as i2c sda Ò1Ó using TOUCH_PAD[3] as i2c sda
func (r *RegisterSari2cioType) SetSari2csdasel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cioFieldSari2csdaselMask)|(uint32(value)<<RegisterSari2cioFieldSari2csdaselShift))
}

type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldIodateShift = 0
	RegisterDateFieldIodateMask  = 0xfffffff
)

// GetIodate date
func (r *RegisterDateType) GetIodate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldIodateMask) >> RegisterDateFieldIodateShift)
}

// SetIodate date
func (r *RegisterDateType) SetIodate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldIodateMask)|(uint32(value)<<RegisterDateFieldIodateShift))
}
