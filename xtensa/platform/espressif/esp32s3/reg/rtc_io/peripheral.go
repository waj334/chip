//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package rtc_io

import (
	"unsafe"
	"volatile"
)

var (
	RtcIo = (*_rtcIo)(unsafe.Pointer(uintptr(0x60008400)))
)

type _rtcIo struct {
	Rtcgpioout        RegisterRtcgpiooutType
	Rtcgpiooutw1ts    RegisterRtcgpiooutw1tsType
	Rtcgpiooutw1tc    RegisterRtcgpiooutw1tcType
	Rtcgpioenable     RegisterRtcgpioenableType
	Rtcgpioenablew1ts RegisterRtcgpioenablew1tsType
	Enablew1tc        RegisterEnablew1tcType
	Rtcgpiostatus     RegisterRtcgpiostatusType
	Rtcgpiostatusw1ts RegisterRtcgpiostatusw1tsType
	Rtcgpiostatusw1tc RegisterRtcgpiostatusw1tcType
	Rtcgpioin         RegisterRtcgpioinType
	Pin               [22]RegisterPinType
	Rtcdebugsel       RegisterRtcdebugselType
	Touchpad0         RegisterTouchpad0Type
	Touchpad1         RegisterTouchpad1Type
	Touchpad2         RegisterTouchpad2Type
	Touchpad3         RegisterTouchpad3Type
	Touchpad4         RegisterTouchpad4Type
	Touchpad5         RegisterTouchpad5Type
	Touchpad6         RegisterTouchpad6Type
	Touchpad7         RegisterTouchpad7Type
	Touchpad8         RegisterTouchpad8Type
	Touchpad9         RegisterTouchpad9Type
	Touchpad10        RegisterTouchpad10Type
	Touchpad11        RegisterTouchpad11Type
	Touchpad12        RegisterTouchpad12Type
	Touchpad13        RegisterTouchpad13Type
	Touchpad14        RegisterTouchpad14Type
	Xtal32ppad        RegisterXtal32ppadType
	Xtal32npad        RegisterXtal32npadType
	Paddac1           RegisterPaddac1Type
	Paddac2           RegisterPaddac2Type
	Rtcpad19          RegisterRtcpad19Type
	Rtcpad20          RegisterRtcpad20Type
	Rtcpad21          RegisterRtcpad21Type
	Extwakeup0        RegisterExtwakeup0Type
	Xtlextctr         RegisterXtlextctrType
	Sari2cio          RegisterSari2cioType
	Touchctrl         RegisterTouchctrlType
	_                 [272]byte
	Date              RegisterDateType
}

// RegisterRtcgpiooutType RTC GPIO 0 ~ 21 output data register
type RegisterRtcgpiooutType uint32

func (r *RegisterRtcgpiooutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcgpiooutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcgpiooutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcgpiooutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcgpiooutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcgpiooutFieldDataShift = 10
	RegisterRtcgpiooutFieldDataMask  = 0xfffffc00
)

// GetData RTC GPIO 0 ~ 21 output data
func (r *RegisterRtcgpiooutType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcgpiooutFieldDataMask) >> RegisterRtcgpiooutFieldDataShift)
}

// SetData RTC GPIO 0 ~ 21 output data
func (r *RegisterRtcgpiooutType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiooutFieldDataMask)|(uint32(value)<<RegisterRtcgpiooutFieldDataShift))
}

// RegisterRtcgpiooutw1tsType one set RTC GPIO output data
type RegisterRtcgpiooutw1tsType uint32

func (r *RegisterRtcgpiooutw1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcgpiooutw1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcgpiooutw1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcgpiooutw1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcgpiooutw1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcgpiooutw1tsFieldRtcgpiooutdataw1tsShift = 10
	RegisterRtcgpiooutw1tsFieldRtcgpiooutdataw1tsMask  = 0xfffffc00
)

// SetRtcgpiooutdataw1ts RTC GPIO 0 ~ 21 output data write 1 to set
func (r *RegisterRtcgpiooutw1tsType) SetRtcgpiooutdataw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiooutw1tsFieldRtcgpiooutdataw1tsMask)|(uint32(value)<<RegisterRtcgpiooutw1tsFieldRtcgpiooutdataw1tsShift))
}

// RegisterRtcgpiooutw1tcType one clear RTC GPIO output data
type RegisterRtcgpiooutw1tcType uint32

func (r *RegisterRtcgpiooutw1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcgpiooutw1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcgpiooutw1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcgpiooutw1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcgpiooutw1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcgpiooutw1tcFieldRtcgpiooutdataw1tcShift = 10
	RegisterRtcgpiooutw1tcFieldRtcgpiooutdataw1tcMask  = 0xfffffc00
)

// SetRtcgpiooutdataw1tc RTC GPIO 0 ~ 21 output data write 1 to clear
func (r *RegisterRtcgpiooutw1tcType) SetRtcgpiooutdataw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiooutw1tcFieldRtcgpiooutdataw1tcMask)|(uint32(value)<<RegisterRtcgpiooutw1tcFieldRtcgpiooutdataw1tcShift))
}

// RegisterRtcgpioenableType Configure RTC GPIO output enable
type RegisterRtcgpioenableType uint32

func (r *RegisterRtcgpioenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcgpioenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcgpioenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcgpioenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcgpioenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcgpioenableFieldRtcgpioenableShift = 10
	RegisterRtcgpioenableFieldRtcgpioenableMask  = 0xfffffc00
)

// GetRtcgpioenable RTC GPIO 0 ~ 21 enable
func (r *RegisterRtcgpioenableType) GetRtcgpioenable() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcgpioenableFieldRtcgpioenableMask) >> RegisterRtcgpioenableFieldRtcgpioenableShift)
}

// SetRtcgpioenable RTC GPIO 0 ~ 21 enable
func (r *RegisterRtcgpioenableType) SetRtcgpioenable(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpioenableFieldRtcgpioenableMask)|(uint32(value)<<RegisterRtcgpioenableFieldRtcgpioenableShift))
}

// RegisterRtcgpioenablew1tsType one set RTC GPIO output enable
type RegisterRtcgpioenablew1tsType uint32

func (r *RegisterRtcgpioenablew1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcgpioenablew1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcgpioenablew1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcgpioenablew1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcgpioenablew1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcgpioenablew1tsFieldRtcgpioenablew1tsShift = 10
	RegisterRtcgpioenablew1tsFieldRtcgpioenablew1tsMask  = 0xfffffc00
)

// SetRtcgpioenablew1ts RTC GPIO 0 ~ 21 enable write 1 to set
func (r *RegisterRtcgpioenablew1tsType) SetRtcgpioenablew1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpioenablew1tsFieldRtcgpioenablew1tsMask)|(uint32(value)<<RegisterRtcgpioenablew1tsFieldRtcgpioenablew1tsShift))
}

// RegisterEnablew1tcType one clear RTC GPIO output enable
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
	RegisterEnablew1tcFieldEnablew1tcShift = 10
	RegisterEnablew1tcFieldEnablew1tcMask  = 0xfffffc00
)

// SetEnablew1tc RTC GPIO 0 ~ 21 enable write 1 to clear
func (r *RegisterEnablew1tcType) SetEnablew1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tcFieldEnablew1tcMask)|(uint32(value)<<RegisterEnablew1tcFieldEnablew1tcShift))
}

// RegisterRtcgpiostatusType RTC GPIO 0 ~ 21 interrupt status
type RegisterRtcgpiostatusType uint32

func (r *RegisterRtcgpiostatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcgpiostatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcgpiostatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcgpiostatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcgpiostatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcgpiostatusFieldIntShift = 10
	RegisterRtcgpiostatusFieldIntMask  = 0xfffffc00
)

// GetInt RTC GPIO 0 ~ 21 interrupt status
func (r *RegisterRtcgpiostatusType) GetInt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcgpiostatusFieldIntMask) >> RegisterRtcgpiostatusFieldIntShift)
}

// SetInt RTC GPIO 0 ~ 21 interrupt status
func (r *RegisterRtcgpiostatusType) SetInt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiostatusFieldIntMask)|(uint32(value)<<RegisterRtcgpiostatusFieldIntShift))
}

// RegisterRtcgpiostatusw1tsType One set RTC GPIO 0 ~ 21 interrupt status
type RegisterRtcgpiostatusw1tsType uint32

func (r *RegisterRtcgpiostatusw1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcgpiostatusw1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcgpiostatusw1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcgpiostatusw1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcgpiostatusw1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcgpiostatusw1tsFieldRtcgpiostatusintw1tsShift = 10
	RegisterRtcgpiostatusw1tsFieldRtcgpiostatusintw1tsMask  = 0xfffffc00
)

// SetRtcgpiostatusintw1ts RTC GPIO 0 ~ 21 interrupt status write 1 to set
func (r *RegisterRtcgpiostatusw1tsType) SetRtcgpiostatusintw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiostatusw1tsFieldRtcgpiostatusintw1tsMask)|(uint32(value)<<RegisterRtcgpiostatusw1tsFieldRtcgpiostatusintw1tsShift))
}

// RegisterRtcgpiostatusw1tcType One clear RTC GPIO 0 ~ 21 interrupt status
type RegisterRtcgpiostatusw1tcType uint32

func (r *RegisterRtcgpiostatusw1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcgpiostatusw1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcgpiostatusw1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcgpiostatusw1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcgpiostatusw1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcgpiostatusw1tcFieldRtcgpiostatusintw1tcShift = 10
	RegisterRtcgpiostatusw1tcFieldRtcgpiostatusintw1tcMask  = 0xfffffc00
)

// SetRtcgpiostatusintw1tc RTC GPIO 0 ~ 21 interrupt status write 1 to clear
func (r *RegisterRtcgpiostatusw1tcType) SetRtcgpiostatusintw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiostatusw1tcFieldRtcgpiostatusintw1tcMask)|(uint32(value)<<RegisterRtcgpiostatusw1tcFieldRtcgpiostatusintw1tcShift))
}

// RegisterRtcgpioinType RTC GPIO input data
type RegisterRtcgpioinType uint32

func (r *RegisterRtcgpioinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcgpioinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcgpioinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcgpioinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcgpioinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcgpioinFieldNextShift = 10
	RegisterRtcgpioinFieldNextMask  = 0xfffffc00
)

// GetNext RTC GPIO input data
func (r *RegisterRtcgpioinType) GetNext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcgpioinFieldNextMask) >> RegisterRtcgpioinFieldNextShift)
}

// RegisterPinType configure RTC GPIO%s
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

// GetPaddriver if set to 0: normal output, if set to 1: open drain
func (r *RegisterPinType) GetPaddriver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldPaddriverMask) != 0
}

// SetPaddriver if set to 0: normal output, if set to 1: open drain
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

// GetInttype if set to 0: GPIO interrupt disable, if set to 1: rising edge trigger, if set to 2: falling edge trigger, if set to 3: any edge trigger, if set to 4: low level trigger, if set to 5: high level trigger
func (r *RegisterPinType) GetInttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldInttypeMask) >> RegisterPinFieldInttypeShift)
}

// SetInttype if set to 0: GPIO interrupt disable, if set to 1: rising edge trigger, if set to 2: falling edge trigger, if set to 3: any edge trigger, if set to 4: low level trigger, if set to 5: high level trigger
func (r *RegisterPinType) SetInttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldInttypeMask)|(uint32(value)<<RegisterPinFieldInttypeShift))
}

const (
	RegisterPinFieldWakeupenableShift = 10
	RegisterPinFieldWakeupenableMask  = 0x400
)

// GetWakeupenable RTC GPIO wakeup enable bit
func (r *RegisterPinType) GetWakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldWakeupenableMask) != 0
}

// SetWakeupenable RTC GPIO wakeup enable bit
func (r *RegisterPinType) SetWakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldWakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldWakeupenableMask)
	}
}

// RegisterRtcdebugselType configure rtc debug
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
	RegisterRtcdebugselFieldRtcdebugsel0Shift = 0
	RegisterRtcdebugselFieldRtcdebugsel0Mask  = 0x1f
)

// GetRtcdebugsel0 configure rtc debug
func (r *RegisterRtcdebugselType) GetRtcdebugsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel0Mask) >> RegisterRtcdebugselFieldRtcdebugsel0Shift)
}

// SetRtcdebugsel0 configure rtc debug
func (r *RegisterRtcdebugselType) SetRtcdebugsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel0Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel0Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebugsel1Shift = 5
	RegisterRtcdebugselFieldRtcdebugsel1Mask  = 0x3e0
)

// GetRtcdebugsel1 configure rtc debug
func (r *RegisterRtcdebugselType) GetRtcdebugsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel1Mask) >> RegisterRtcdebugselFieldRtcdebugsel1Shift)
}

// SetRtcdebugsel1 configure rtc debug
func (r *RegisterRtcdebugselType) SetRtcdebugsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel1Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel1Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebugsel2Shift = 10
	RegisterRtcdebugselFieldRtcdebugsel2Mask  = 0x7c00
)

// GetRtcdebugsel2 configure rtc debug
func (r *RegisterRtcdebugselType) GetRtcdebugsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel2Mask) >> RegisterRtcdebugselFieldRtcdebugsel2Shift)
}

// SetRtcdebugsel2 configure rtc debug
func (r *RegisterRtcdebugselType) SetRtcdebugsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel2Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel2Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebugsel3Shift = 15
	RegisterRtcdebugselFieldRtcdebugsel3Mask  = 0xf8000
)

// GetRtcdebugsel3 configure rtc debug
func (r *RegisterRtcdebugselType) GetRtcdebugsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel3Mask) >> RegisterRtcdebugselFieldRtcdebugsel3Shift)
}

// SetRtcdebugsel3 configure rtc debug
func (r *RegisterRtcdebugselType) SetRtcdebugsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel3Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel3Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebugsel4Shift = 20
	RegisterRtcdebugselFieldRtcdebugsel4Mask  = 0x1f00000
)

// GetRtcdebugsel4 configure rtc debug
func (r *RegisterRtcdebugselType) GetRtcdebugsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel4Mask) >> RegisterRtcdebugselFieldRtcdebugsel4Shift)
}

// SetRtcdebugsel4 configure rtc debug
func (r *RegisterRtcdebugselType) SetRtcdebugsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel4Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel4Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebug12mnogatingShift = 25
	RegisterRtcdebugselFieldRtcdebug12mnogatingMask  = 0x2000000
)

// GetRtcdebug12mnogating configure rtc debug
func (r *RegisterRtcdebugselType) GetRtcdebug12mnogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebug12mnogatingMask) != 0
}

// SetRtcdebug12mnogating configure rtc debug
func (r *RegisterRtcdebugselType) SetRtcdebug12mnogating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcdebugselFieldRtcdebug12mnogatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebug12mnogatingMask)
	}
}

// RegisterTouchpad0Type configure RTC PAD0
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
	RegisterTouchpad0FieldFunieShift = 13
	RegisterTouchpad0FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad0Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldFunieMask) != 0
}

// SetFunie input enable in work mode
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

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad0Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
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

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad0Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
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

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad0Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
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

// GetFunsel function sel
func (r *RegisterTouchpad0Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldFunselMask) >> RegisterTouchpad0FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad0Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldFunselMask)|(uint32(value)<<RegisterTouchpad0FieldFunselShift))
}

const (
	RegisterTouchpad0FieldMuxselShift = 19
	RegisterTouchpad0FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad0Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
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

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad0Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad0Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad0Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad0Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad0FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldStartMask)
	}
}

const (
	RegisterTouchpad0FieldRueShift = 27
	RegisterTouchpad0FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad0Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldRueMask) != 0
}

// SetRue RUE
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

// GetRde RDE
func (r *RegisterTouchpad0Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldRdeMask) != 0
}

// SetRde RDE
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

// GetDrv DRV
func (r *RegisterTouchpad0Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad0FieldDrvMask) >> RegisterTouchpad0FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad0Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad0FieldDrvMask)|(uint32(value)<<RegisterTouchpad0FieldDrvShift))
}

// RegisterTouchpad1Type configure RTC PAD1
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
	RegisterTouchpad1FieldFunieShift = 13
	RegisterTouchpad1FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad1Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldFunieMask) != 0
}

// SetFunie input enable in work mode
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

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad1Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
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

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad1Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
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

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad1Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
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

// GetFunsel function sel
func (r *RegisterTouchpad1Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldFunselMask) >> RegisterTouchpad1FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad1Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldFunselMask)|(uint32(value)<<RegisterTouchpad1FieldFunselShift))
}

const (
	RegisterTouchpad1FieldMuxselShift = 19
	RegisterTouchpad1FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad1Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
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

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad1Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad1Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad1Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad1Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad1FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldStartMask)
	}
}

const (
	RegisterTouchpad1FieldRueShift = 27
	RegisterTouchpad1FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad1Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldRueMask) != 0
}

// SetRue RUE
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

// GetRde RDE
func (r *RegisterTouchpad1Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldRdeMask) != 0
}

// SetRde RDE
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

// GetDrv DRV
func (r *RegisterTouchpad1Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad1FieldDrvMask) >> RegisterTouchpad1FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad1Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad1FieldDrvMask)|(uint32(value)<<RegisterTouchpad1FieldDrvShift))
}

// RegisterTouchpad2Type configure RTC PAD2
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
	RegisterTouchpad2FieldFunieShift = 13
	RegisterTouchpad2FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad2Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldFunieMask) != 0
}

// SetFunie input enable in work mode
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

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad2Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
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

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad2Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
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

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad2Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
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

// GetFunsel function sel
func (r *RegisterTouchpad2Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldFunselMask) >> RegisterTouchpad2FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad2Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldFunselMask)|(uint32(value)<<RegisterTouchpad2FieldFunselShift))
}

const (
	RegisterTouchpad2FieldMuxselShift = 19
	RegisterTouchpad2FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad2Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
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

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad2Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad2Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad2Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad2Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad2FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldStartMask)
	}
}

const (
	RegisterTouchpad2FieldRueShift = 27
	RegisterTouchpad2FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad2Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldRueMask) != 0
}

// SetRue RUE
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

// GetRde RDE
func (r *RegisterTouchpad2Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldRdeMask) != 0
}

// SetRde RDE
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

// GetDrv DRV
func (r *RegisterTouchpad2Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad2FieldDrvMask) >> RegisterTouchpad2FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad2Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad2FieldDrvMask)|(uint32(value)<<RegisterTouchpad2FieldDrvShift))
}

// RegisterTouchpad3Type configure RTC PAD3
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
	RegisterTouchpad3FieldFunieShift = 13
	RegisterTouchpad3FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad3Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldFunieMask) != 0
}

// SetFunie input enable in work mode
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

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad3Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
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

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad3Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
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

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad3Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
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

// GetFunsel function sel
func (r *RegisterTouchpad3Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldFunselMask) >> RegisterTouchpad3FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad3Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldFunselMask)|(uint32(value)<<RegisterTouchpad3FieldFunselShift))
}

const (
	RegisterTouchpad3FieldMuxselShift = 19
	RegisterTouchpad3FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad3Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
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

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad3Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad3Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad3Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad3Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad3FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldStartMask)
	}
}

const (
	RegisterTouchpad3FieldRueShift = 27
	RegisterTouchpad3FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad3Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldRueMask) != 0
}

// SetRue RUE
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

// GetRde RDE
func (r *RegisterTouchpad3Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldRdeMask) != 0
}

// SetRde RDE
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

// GetDrv DRV
func (r *RegisterTouchpad3Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad3FieldDrvMask) >> RegisterTouchpad3FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad3Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad3FieldDrvMask)|(uint32(value)<<RegisterTouchpad3FieldDrvShift))
}

// RegisterTouchpad4Type configure RTC PAD4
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
	RegisterTouchpad4FieldFunieShift = 13
	RegisterTouchpad4FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad4Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldFunieMask) != 0
}

// SetFunie input enable in work mode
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

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad4Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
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

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad4Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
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

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad4Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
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

// GetFunsel function sel
func (r *RegisterTouchpad4Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldFunselMask) >> RegisterTouchpad4FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad4Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldFunselMask)|(uint32(value)<<RegisterTouchpad4FieldFunselShift))
}

const (
	RegisterTouchpad4FieldMuxselShift = 19
	RegisterTouchpad4FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad4Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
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

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad4Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad4Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad4Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad4Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad4FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldStartMask)
	}
}

const (
	RegisterTouchpad4FieldRueShift = 27
	RegisterTouchpad4FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad4Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldRueMask) != 0
}

// SetRue RUE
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

// GetRde RDE
func (r *RegisterTouchpad4Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldRdeMask) != 0
}

// SetRde RDE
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

// GetDrv DRV
func (r *RegisterTouchpad4Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad4FieldDrvMask) >> RegisterTouchpad4FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad4Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad4FieldDrvMask)|(uint32(value)<<RegisterTouchpad4FieldDrvShift))
}

// RegisterTouchpad5Type configure RTC PAD5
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
	RegisterTouchpad5FieldFunieShift = 13
	RegisterTouchpad5FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad5Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldFunieMask) != 0
}

// SetFunie input enable in work mode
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

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad5Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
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

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad5Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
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

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad5Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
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

// GetFunsel function sel
func (r *RegisterTouchpad5Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldFunselMask) >> RegisterTouchpad5FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad5Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldFunselMask)|(uint32(value)<<RegisterTouchpad5FieldFunselShift))
}

const (
	RegisterTouchpad5FieldMuxselShift = 19
	RegisterTouchpad5FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad5Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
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

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad5Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad5Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad5Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad5Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad5FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldStartMask)
	}
}

const (
	RegisterTouchpad5FieldRueShift = 27
	RegisterTouchpad5FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad5Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldRueMask) != 0
}

// SetRue RUE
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

// GetRde RDE
func (r *RegisterTouchpad5Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldRdeMask) != 0
}

// SetRde RDE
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

// GetDrv DRV
func (r *RegisterTouchpad5Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad5FieldDrvMask) >> RegisterTouchpad5FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad5Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad5FieldDrvMask)|(uint32(value)<<RegisterTouchpad5FieldDrvShift))
}

// RegisterTouchpad6Type configure RTC PAD6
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
	RegisterTouchpad6FieldFunieShift = 13
	RegisterTouchpad6FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad6Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldFunieMask) != 0
}

// SetFunie input enable in work mode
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

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad6Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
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

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad6Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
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

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad6Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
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

// GetFunsel function sel
func (r *RegisterTouchpad6Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldFunselMask) >> RegisterTouchpad6FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad6Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldFunselMask)|(uint32(value)<<RegisterTouchpad6FieldFunselShift))
}

const (
	RegisterTouchpad6FieldMuxselShift = 19
	RegisterTouchpad6FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad6Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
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

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad6Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad6Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad6Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad6Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad6FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldStartMask)
	}
}

const (
	RegisterTouchpad6FieldRueShift = 27
	RegisterTouchpad6FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad6Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldRueMask) != 0
}

// SetRue RUE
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

// GetRde RDE
func (r *RegisterTouchpad6Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldRdeMask) != 0
}

// SetRde RDE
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

// GetDrv DRV
func (r *RegisterTouchpad6Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad6FieldDrvMask) >> RegisterTouchpad6FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad6Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad6FieldDrvMask)|(uint32(value)<<RegisterTouchpad6FieldDrvShift))
}

// RegisterTouchpad7Type configure RTC PAD7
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
	RegisterTouchpad7FieldFunieShift = 13
	RegisterTouchpad7FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad7Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldFunieMask) != 0
}

// SetFunie input enable in work mode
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

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad7Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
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

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad7Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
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

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad7Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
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

// GetFunsel function sel
func (r *RegisterTouchpad7Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldFunselMask) >> RegisterTouchpad7FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad7Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldFunselMask)|(uint32(value)<<RegisterTouchpad7FieldFunselShift))
}

const (
	RegisterTouchpad7FieldMuxselShift = 19
	RegisterTouchpad7FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad7Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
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

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad7Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad7Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad7Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad7Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad7FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldStartMask)
	}
}

const (
	RegisterTouchpad7FieldRueShift = 27
	RegisterTouchpad7FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad7Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldRueMask) != 0
}

// SetRue RUE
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

// GetRde RDE
func (r *RegisterTouchpad7Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldRdeMask) != 0
}

// SetRde RDE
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

// GetDrv DRV
func (r *RegisterTouchpad7Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad7FieldDrvMask) >> RegisterTouchpad7FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad7Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad7FieldDrvMask)|(uint32(value)<<RegisterTouchpad7FieldDrvShift))
}

// RegisterTouchpad8Type configure RTC PAD8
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
	RegisterTouchpad8FieldFunieShift = 13
	RegisterTouchpad8FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad8Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterTouchpad8Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldFunieMask)
	}
}

const (
	RegisterTouchpad8FieldSlpoeShift = 14
	RegisterTouchpad8FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad8Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterTouchpad8Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad8FieldSlpieShift = 15
	RegisterTouchpad8FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad8Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterTouchpad8Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldSlpieMask)
	}
}

const (
	RegisterTouchpad8FieldSlpselShift = 16
	RegisterTouchpad8FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad8Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad8Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldSlpselMask)
	}
}

const (
	RegisterTouchpad8FieldFunselShift = 17
	RegisterTouchpad8FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterTouchpad8Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldFunselMask) >> RegisterTouchpad8FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad8Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldFunselMask)|(uint32(value)<<RegisterTouchpad8FieldFunselShift))
}

const (
	RegisterTouchpad8FieldMuxselShift = 19
	RegisterTouchpad8FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad8Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad8Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldMuxselMask)
	}
}

const (
	RegisterTouchpad8FieldXpdShift = 20
	RegisterTouchpad8FieldXpdMask  = 0x100000
)

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad8Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad8Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad8Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad8Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldStartMask)
	}
}

const (
	RegisterTouchpad8FieldRueShift = 27
	RegisterTouchpad8FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad8Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterTouchpad8Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldRueMask)
	}
}

const (
	RegisterTouchpad8FieldRdeShift = 28
	RegisterTouchpad8FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterTouchpad8Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterTouchpad8Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad8FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldRdeMask)
	}
}

const (
	RegisterTouchpad8FieldDrvShift = 29
	RegisterTouchpad8FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterTouchpad8Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad8FieldDrvMask) >> RegisterTouchpad8FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad8Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad8FieldDrvMask)|(uint32(value)<<RegisterTouchpad8FieldDrvShift))
}

// RegisterTouchpad9Type configure RTC PAD9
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
	RegisterTouchpad9FieldFunieShift = 13
	RegisterTouchpad9FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad9Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterTouchpad9Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldFunieMask)
	}
}

const (
	RegisterTouchpad9FieldSlpoeShift = 14
	RegisterTouchpad9FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad9Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterTouchpad9Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad9FieldSlpieShift = 15
	RegisterTouchpad9FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad9Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterTouchpad9Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldSlpieMask)
	}
}

const (
	RegisterTouchpad9FieldSlpselShift = 16
	RegisterTouchpad9FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad9Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad9Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldSlpselMask)
	}
}

const (
	RegisterTouchpad9FieldFunselShift = 17
	RegisterTouchpad9FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterTouchpad9Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldFunselMask) >> RegisterTouchpad9FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad9Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldFunselMask)|(uint32(value)<<RegisterTouchpad9FieldFunselShift))
}

const (
	RegisterTouchpad9FieldMuxselShift = 19
	RegisterTouchpad9FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad9Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad9Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldMuxselMask)
	}
}

const (
	RegisterTouchpad9FieldXpdShift = 20
	RegisterTouchpad9FieldXpdMask  = 0x100000
)

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad9Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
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

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad9Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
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

// GetStart TOUCH_START
func (r *RegisterTouchpad9Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad9Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldStartMask)
	}
}

const (
	RegisterTouchpad9FieldRueShift = 27
	RegisterTouchpad9FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad9Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterTouchpad9Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldRueMask)
	}
}

const (
	RegisterTouchpad9FieldRdeShift = 28
	RegisterTouchpad9FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterTouchpad9Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterTouchpad9Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad9FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldRdeMask)
	}
}

const (
	RegisterTouchpad9FieldDrvShift = 29
	RegisterTouchpad9FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterTouchpad9Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad9FieldDrvMask) >> RegisterTouchpad9FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad9Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad9FieldDrvMask)|(uint32(value)<<RegisterTouchpad9FieldDrvShift))
}

// RegisterTouchpad10Type configure RTC PAD10
type RegisterTouchpad10Type uint32

func (r *RegisterTouchpad10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad10FieldFunieShift = 13
	RegisterTouchpad10FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad10Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterTouchpad10Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldFunieMask)
	}
}

const (
	RegisterTouchpad10FieldSlpoeShift = 14
	RegisterTouchpad10FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad10Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterTouchpad10Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad10FieldSlpieShift = 15
	RegisterTouchpad10FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad10Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterTouchpad10Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldSlpieMask)
	}
}

const (
	RegisterTouchpad10FieldSlpselShift = 16
	RegisterTouchpad10FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad10Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad10Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldSlpselMask)
	}
}

const (
	RegisterTouchpad10FieldFunselShift = 17
	RegisterTouchpad10FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterTouchpad10Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldFunselMask) >> RegisterTouchpad10FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad10Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldFunselMask)|(uint32(value)<<RegisterTouchpad10FieldFunselShift))
}

const (
	RegisterTouchpad10FieldMuxselShift = 19
	RegisterTouchpad10FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad10Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad10Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldMuxselMask)
	}
}

const (
	RegisterTouchpad10FieldXpdShift = 20
	RegisterTouchpad10FieldXpdMask  = 0x100000
)

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad10Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
func (r *RegisterTouchpad10Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldXpdMask)
	}
}

const (
	RegisterTouchpad10FieldTieoptShift = 21
	RegisterTouchpad10FieldTieoptMask  = 0x200000
)

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad10Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad10Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldTieoptMask)
	}
}

const (
	RegisterTouchpad10FieldStartShift = 22
	RegisterTouchpad10FieldStartMask  = 0x400000
)

// GetStart TOUCH_START
func (r *RegisterTouchpad10Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad10Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldStartMask)
	}
}

const (
	RegisterTouchpad10FieldRueShift = 27
	RegisterTouchpad10FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad10Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterTouchpad10Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldRueMask)
	}
}

const (
	RegisterTouchpad10FieldRdeShift = 28
	RegisterTouchpad10FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterTouchpad10Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterTouchpad10Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad10FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldRdeMask)
	}
}

const (
	RegisterTouchpad10FieldDrvShift = 29
	RegisterTouchpad10FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterTouchpad10Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad10FieldDrvMask) >> RegisterTouchpad10FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad10Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad10FieldDrvMask)|(uint32(value)<<RegisterTouchpad10FieldDrvShift))
}

// RegisterTouchpad11Type configure RTC PAD11
type RegisterTouchpad11Type uint32

func (r *RegisterTouchpad11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad11FieldFunieShift = 13
	RegisterTouchpad11FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad11Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterTouchpad11Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldFunieMask)
	}
}

const (
	RegisterTouchpad11FieldSlpoeShift = 14
	RegisterTouchpad11FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad11Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterTouchpad11Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad11FieldSlpieShift = 15
	RegisterTouchpad11FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad11Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterTouchpad11Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldSlpieMask)
	}
}

const (
	RegisterTouchpad11FieldSlpselShift = 16
	RegisterTouchpad11FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad11Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad11Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldSlpselMask)
	}
}

const (
	RegisterTouchpad11FieldFunselShift = 17
	RegisterTouchpad11FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterTouchpad11Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldFunselMask) >> RegisterTouchpad11FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad11Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldFunselMask)|(uint32(value)<<RegisterTouchpad11FieldFunselShift))
}

const (
	RegisterTouchpad11FieldMuxselShift = 19
	RegisterTouchpad11FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad11Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad11Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldMuxselMask)
	}
}

const (
	RegisterTouchpad11FieldXpdShift = 20
	RegisterTouchpad11FieldXpdMask  = 0x100000
)

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad11Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
func (r *RegisterTouchpad11Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldXpdMask)
	}
}

const (
	RegisterTouchpad11FieldTieoptShift = 21
	RegisterTouchpad11FieldTieoptMask  = 0x200000
)

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad11Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad11Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldTieoptMask)
	}
}

const (
	RegisterTouchpad11FieldStartShift = 22
	RegisterTouchpad11FieldStartMask  = 0x400000
)

// GetStart TOUCH_START
func (r *RegisterTouchpad11Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad11Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldStartMask)
	}
}

const (
	RegisterTouchpad11FieldRueShift = 27
	RegisterTouchpad11FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad11Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterTouchpad11Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldRueMask)
	}
}

const (
	RegisterTouchpad11FieldRdeShift = 28
	RegisterTouchpad11FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterTouchpad11Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterTouchpad11Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad11FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldRdeMask)
	}
}

const (
	RegisterTouchpad11FieldDrvShift = 29
	RegisterTouchpad11FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterTouchpad11Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad11FieldDrvMask) >> RegisterTouchpad11FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad11Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad11FieldDrvMask)|(uint32(value)<<RegisterTouchpad11FieldDrvShift))
}

// RegisterTouchpad12Type configure RTC PAD12
type RegisterTouchpad12Type uint32

func (r *RegisterTouchpad12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad12FieldFunieShift = 13
	RegisterTouchpad12FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad12Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterTouchpad12Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldFunieMask)
	}
}

const (
	RegisterTouchpad12FieldSlpoeShift = 14
	RegisterTouchpad12FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad12Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterTouchpad12Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad12FieldSlpieShift = 15
	RegisterTouchpad12FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad12Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterTouchpad12Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldSlpieMask)
	}
}

const (
	RegisterTouchpad12FieldSlpselShift = 16
	RegisterTouchpad12FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad12Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad12Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldSlpselMask)
	}
}

const (
	RegisterTouchpad12FieldFunselShift = 17
	RegisterTouchpad12FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterTouchpad12Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldFunselMask) >> RegisterTouchpad12FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad12Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldFunselMask)|(uint32(value)<<RegisterTouchpad12FieldFunselShift))
}

const (
	RegisterTouchpad12FieldMuxselShift = 19
	RegisterTouchpad12FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad12Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad12Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldMuxselMask)
	}
}

const (
	RegisterTouchpad12FieldXpdShift = 20
	RegisterTouchpad12FieldXpdMask  = 0x100000
)

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad12Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
func (r *RegisterTouchpad12Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldXpdMask)
	}
}

const (
	RegisterTouchpad12FieldTieoptShift = 21
	RegisterTouchpad12FieldTieoptMask  = 0x200000
)

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad12Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad12Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldTieoptMask)
	}
}

const (
	RegisterTouchpad12FieldStartShift = 22
	RegisterTouchpad12FieldStartMask  = 0x400000
)

// GetStart TOUCH_START
func (r *RegisterTouchpad12Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad12Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldStartMask)
	}
}

const (
	RegisterTouchpad12FieldRueShift = 27
	RegisterTouchpad12FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad12Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterTouchpad12Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldRueMask)
	}
}

const (
	RegisterTouchpad12FieldRdeShift = 28
	RegisterTouchpad12FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterTouchpad12Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterTouchpad12Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad12FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldRdeMask)
	}
}

const (
	RegisterTouchpad12FieldDrvShift = 29
	RegisterTouchpad12FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterTouchpad12Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad12FieldDrvMask) >> RegisterTouchpad12FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad12Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad12FieldDrvMask)|(uint32(value)<<RegisterTouchpad12FieldDrvShift))
}

// RegisterTouchpad13Type configure RTC PAD13
type RegisterTouchpad13Type uint32

func (r *RegisterTouchpad13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad13FieldFunieShift = 13
	RegisterTouchpad13FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad13Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterTouchpad13Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldFunieMask)
	}
}

const (
	RegisterTouchpad13FieldSlpoeShift = 14
	RegisterTouchpad13FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad13Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterTouchpad13Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad13FieldSlpieShift = 15
	RegisterTouchpad13FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad13Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterTouchpad13Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldSlpieMask)
	}
}

const (
	RegisterTouchpad13FieldSlpselShift = 16
	RegisterTouchpad13FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad13Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad13Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldSlpselMask)
	}
}

const (
	RegisterTouchpad13FieldFunselShift = 17
	RegisterTouchpad13FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterTouchpad13Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldFunselMask) >> RegisterTouchpad13FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad13Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldFunselMask)|(uint32(value)<<RegisterTouchpad13FieldFunselShift))
}

const (
	RegisterTouchpad13FieldMuxselShift = 19
	RegisterTouchpad13FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad13Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad13Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldMuxselMask)
	}
}

const (
	RegisterTouchpad13FieldXpdShift = 20
	RegisterTouchpad13FieldXpdMask  = 0x100000
)

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad13Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
func (r *RegisterTouchpad13Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldXpdMask)
	}
}

const (
	RegisterTouchpad13FieldTieoptShift = 21
	RegisterTouchpad13FieldTieoptMask  = 0x200000
)

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad13Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad13Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldTieoptMask)
	}
}

const (
	RegisterTouchpad13FieldStartShift = 22
	RegisterTouchpad13FieldStartMask  = 0x400000
)

// GetStart TOUCH_START
func (r *RegisterTouchpad13Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad13Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldStartMask)
	}
}

const (
	RegisterTouchpad13FieldRueShift = 27
	RegisterTouchpad13FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad13Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterTouchpad13Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldRueMask)
	}
}

const (
	RegisterTouchpad13FieldRdeShift = 28
	RegisterTouchpad13FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterTouchpad13Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterTouchpad13Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad13FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldRdeMask)
	}
}

const (
	RegisterTouchpad13FieldDrvShift = 29
	RegisterTouchpad13FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterTouchpad13Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad13FieldDrvMask) >> RegisterTouchpad13FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad13Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad13FieldDrvMask)|(uint32(value)<<RegisterTouchpad13FieldDrvShift))
}

// RegisterTouchpad14Type configure RTC PAD14
type RegisterTouchpad14Type uint32

func (r *RegisterTouchpad14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpad14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpad14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpad14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpad14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpad14FieldFunieShift = 13
	RegisterTouchpad14FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterTouchpad14Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterTouchpad14Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldFunieMask)
	}
}

const (
	RegisterTouchpad14FieldSlpoeShift = 14
	RegisterTouchpad14FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterTouchpad14Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterTouchpad14Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldSlpoeMask)
	}
}

const (
	RegisterTouchpad14FieldSlpieShift = 15
	RegisterTouchpad14FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterTouchpad14Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterTouchpad14Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldSlpieMask)
	}
}

const (
	RegisterTouchpad14FieldSlpselShift = 16
	RegisterTouchpad14FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad14Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterTouchpad14Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldSlpselMask)
	}
}

const (
	RegisterTouchpad14FieldFunselShift = 17
	RegisterTouchpad14FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterTouchpad14Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldFunselMask) >> RegisterTouchpad14FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterTouchpad14Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldFunselMask)|(uint32(value)<<RegisterTouchpad14FieldFunselShift))
}

const (
	RegisterTouchpad14FieldMuxselShift = 19
	RegisterTouchpad14FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad14Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterTouchpad14Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldMuxselMask)
	}
}

const (
	RegisterTouchpad14FieldXpdShift = 20
	RegisterTouchpad14FieldXpdMask  = 0x100000
)

// GetXpd TOUCH_XPD
func (r *RegisterTouchpad14Type) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldXpdMask) != 0
}

// SetXpd TOUCH_XPD
func (r *RegisterTouchpad14Type) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldXpdMask)
	}
}

const (
	RegisterTouchpad14FieldTieoptShift = 21
	RegisterTouchpad14FieldTieoptMask  = 0x200000
)

// GetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad14Type) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldTieoptMask) != 0
}

// SetTieopt TOUCH_TIE_OPT
func (r *RegisterTouchpad14Type) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldTieoptMask)
	}
}

const (
	RegisterTouchpad14FieldStartShift = 22
	RegisterTouchpad14FieldStartMask  = 0x400000
)

// GetStart TOUCH_START
func (r *RegisterTouchpad14Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldStartMask) != 0
}

// SetStart TOUCH_START
func (r *RegisterTouchpad14Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldStartMask)
	}
}

const (
	RegisterTouchpad14FieldRueShift = 27
	RegisterTouchpad14FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterTouchpad14Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterTouchpad14Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldRueMask)
	}
}

const (
	RegisterTouchpad14FieldRdeShift = 28
	RegisterTouchpad14FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterTouchpad14Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterTouchpad14Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpad14FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldRdeMask)
	}
}

const (
	RegisterTouchpad14FieldDrvShift = 29
	RegisterTouchpad14FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterTouchpad14Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpad14FieldDrvMask) >> RegisterTouchpad14FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterTouchpad14Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpad14FieldDrvMask)|(uint32(value)<<RegisterTouchpad14FieldDrvShift))
}

// RegisterXtal32ppadType configure RTC PAD15
type RegisterXtal32ppadType uint32

func (r *RegisterXtal32ppadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXtal32ppadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXtal32ppadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXtal32ppadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXtal32ppadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXtal32ppadFieldX32pfunieShift = 13
	RegisterXtal32ppadFieldX32pfunieMask  = 0x2000
)

// GetX32pfunie input enable in work mode
func (r *RegisterXtal32ppadType) GetX32pfunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pfunieMask) != 0
}

// SetX32pfunie input enable in work mode
func (r *RegisterXtal32ppadType) SetX32pfunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32ppadFieldX32pfunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32pfunieMask)
	}
}

const (
	RegisterXtal32ppadFieldX32pslpoeShift = 14
	RegisterXtal32ppadFieldX32pslpoeMask  = 0x4000
)

// GetX32pslpoe output enable in sleep mode
func (r *RegisterXtal32ppadType) GetX32pslpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pslpoeMask) != 0
}

// SetX32pslpoe output enable in sleep mode
func (r *RegisterXtal32ppadType) SetX32pslpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32ppadFieldX32pslpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32pslpoeMask)
	}
}

const (
	RegisterXtal32ppadFieldX32pslpieShift = 15
	RegisterXtal32ppadFieldX32pslpieMask  = 0x8000
)

// GetX32pslpie input enable in sleep mode
func (r *RegisterXtal32ppadType) GetX32pslpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pslpieMask) != 0
}

// SetX32pslpie input enable in sleep mode
func (r *RegisterXtal32ppadType) SetX32pslpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32ppadFieldX32pslpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32pslpieMask)
	}
}

const (
	RegisterXtal32ppadFieldX32pslpselShift = 16
	RegisterXtal32ppadFieldX32pslpselMask  = 0x10000
)

// GetX32pslpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterXtal32ppadType) GetX32pslpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pslpselMask) != 0
}

// SetX32pslpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterXtal32ppadType) SetX32pslpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32ppadFieldX32pslpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32pslpselMask)
	}
}

const (
	RegisterXtal32ppadFieldX32pfunselShift = 17
	RegisterXtal32ppadFieldX32pfunselMask  = 0x60000
)

// GetX32pfunsel function sel
func (r *RegisterXtal32ppadType) GetX32pfunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pfunselMask) >> RegisterXtal32ppadFieldX32pfunselShift)
}

// SetX32pfunsel function sel
func (r *RegisterXtal32ppadType) SetX32pfunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32pfunselMask)|(uint32(value)<<RegisterXtal32ppadFieldX32pfunselShift))
}

const (
	RegisterXtal32ppadFieldX32pmuxselShift = 19
	RegisterXtal32ppadFieldX32pmuxselMask  = 0x80000
)

// GetX32pmuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterXtal32ppadType) GetX32pmuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pmuxselMask) != 0
}

// SetX32pmuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterXtal32ppadType) SetX32pmuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32ppadFieldX32pmuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32pmuxselMask)
	}
}

const (
	RegisterXtal32ppadFieldX32prueShift = 27
	RegisterXtal32ppadFieldX32prueMask  = 0x8000000
)

// GetX32prue RUE
func (r *RegisterXtal32ppadType) GetX32prue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32prueMask) != 0
}

// SetX32prue RUE
func (r *RegisterXtal32ppadType) SetX32prue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32ppadFieldX32prueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32prueMask)
	}
}

const (
	RegisterXtal32ppadFieldX32prdeShift = 28
	RegisterXtal32ppadFieldX32prdeMask  = 0x10000000
)

// GetX32prde RDE
func (r *RegisterXtal32ppadType) GetX32prde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32prdeMask) != 0
}

// SetX32prde RDE
func (r *RegisterXtal32ppadType) SetX32prde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32ppadFieldX32prdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32prdeMask)
	}
}

const (
	RegisterXtal32ppadFieldX32pdrvShift = 29
	RegisterXtal32ppadFieldX32pdrvMask  = 0x60000000
)

// GetX32pdrv DRV
func (r *RegisterXtal32ppadType) GetX32pdrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pdrvMask) >> RegisterXtal32ppadFieldX32pdrvShift)
}

// SetX32pdrv DRV
func (r *RegisterXtal32ppadType) SetX32pdrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32pdrvMask)|(uint32(value)<<RegisterXtal32ppadFieldX32pdrvShift))
}

// RegisterXtal32npadType configure RTC PAD16
type RegisterXtal32npadType uint32

func (r *RegisterXtal32npadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXtal32npadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXtal32npadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXtal32npadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXtal32npadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXtal32npadFieldX32nfunieShift = 13
	RegisterXtal32npadFieldX32nfunieMask  = 0x2000
)

// GetX32nfunie input enable in work mode
func (r *RegisterXtal32npadType) GetX32nfunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nfunieMask) != 0
}

// SetX32nfunie input enable in work mode
func (r *RegisterXtal32npadType) SetX32nfunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32npadFieldX32nfunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32nfunieMask)
	}
}

const (
	RegisterXtal32npadFieldX32nslpoeShift = 14
	RegisterXtal32npadFieldX32nslpoeMask  = 0x4000
)

// GetX32nslpoe output enable in sleep mode
func (r *RegisterXtal32npadType) GetX32nslpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nslpoeMask) != 0
}

// SetX32nslpoe output enable in sleep mode
func (r *RegisterXtal32npadType) SetX32nslpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32npadFieldX32nslpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32nslpoeMask)
	}
}

const (
	RegisterXtal32npadFieldX32nslpieShift = 15
	RegisterXtal32npadFieldX32nslpieMask  = 0x8000
)

// GetX32nslpie input enable in sleep mode
func (r *RegisterXtal32npadType) GetX32nslpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nslpieMask) != 0
}

// SetX32nslpie input enable in sleep mode
func (r *RegisterXtal32npadType) SetX32nslpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32npadFieldX32nslpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32nslpieMask)
	}
}

const (
	RegisterXtal32npadFieldX32nslpselShift = 16
	RegisterXtal32npadFieldX32nslpselMask  = 0x10000
)

// GetX32nslpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterXtal32npadType) GetX32nslpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nslpselMask) != 0
}

// SetX32nslpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterXtal32npadType) SetX32nslpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32npadFieldX32nslpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32nslpselMask)
	}
}

const (
	RegisterXtal32npadFieldX32nfunselShift = 17
	RegisterXtal32npadFieldX32nfunselMask  = 0x60000
)

// GetX32nfunsel function sel
func (r *RegisterXtal32npadType) GetX32nfunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nfunselMask) >> RegisterXtal32npadFieldX32nfunselShift)
}

// SetX32nfunsel function sel
func (r *RegisterXtal32npadType) SetX32nfunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32nfunselMask)|(uint32(value)<<RegisterXtal32npadFieldX32nfunselShift))
}

const (
	RegisterXtal32npadFieldX32nmuxselShift = 19
	RegisterXtal32npadFieldX32nmuxselMask  = 0x80000
)

// GetX32nmuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterXtal32npadType) GetX32nmuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nmuxselMask) != 0
}

// SetX32nmuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterXtal32npadType) SetX32nmuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32npadFieldX32nmuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32nmuxselMask)
	}
}

const (
	RegisterXtal32npadFieldX32nrueShift = 27
	RegisterXtal32npadFieldX32nrueMask  = 0x8000000
)

// GetX32nrue RUE
func (r *RegisterXtal32npadType) GetX32nrue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nrueMask) != 0
}

// SetX32nrue RUE
func (r *RegisterXtal32npadType) SetX32nrue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32npadFieldX32nrueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32nrueMask)
	}
}

const (
	RegisterXtal32npadFieldX32nrdeShift = 28
	RegisterXtal32npadFieldX32nrdeMask  = 0x10000000
)

// GetX32nrde RDE
func (r *RegisterXtal32npadType) GetX32nrde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nrdeMask) != 0
}

// SetX32nrde RDE
func (r *RegisterXtal32npadType) SetX32nrde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXtal32npadFieldX32nrdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32nrdeMask)
	}
}

const (
	RegisterXtal32npadFieldX32ndrvShift = 29
	RegisterXtal32npadFieldX32ndrvMask  = 0x60000000
)

// GetX32ndrv DRV
func (r *RegisterXtal32npadType) GetX32ndrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32ndrvMask) >> RegisterXtal32npadFieldX32ndrvShift)
}

// SetX32ndrv DRV
func (r *RegisterXtal32npadType) SetX32ndrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32ndrvMask)|(uint32(value)<<RegisterXtal32npadFieldX32ndrvShift))
}

// RegisterPaddac1Type configure RTC PAD17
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
	RegisterPaddac1FieldPdac1dacShift = 3
	RegisterPaddac1FieldPdac1dacMask  = 0x7f8
)

// GetPdac1dac PDAC1_DAC
func (r *RegisterPaddac1Type) GetPdac1dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1dacMask) >> RegisterPaddac1FieldPdac1dacShift)
}

// SetPdac1dac PDAC1_DAC
func (r *RegisterPaddac1Type) SetPdac1dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1dacMask)|(uint32(value)<<RegisterPaddac1FieldPdac1dacShift))
}

const (
	RegisterPaddac1FieldPdac1xpddacShift = 11
	RegisterPaddac1FieldPdac1xpddacMask  = 0x800
)

// GetPdac1xpddac PDAC1_XPD_DAC
func (r *RegisterPaddac1Type) GetPdac1xpddac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1xpddacMask) != 0
}

// SetPdac1xpddac PDAC1_XPD_DAC
func (r *RegisterPaddac1Type) SetPdac1xpddac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1xpddacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1xpddacMask)
	}
}

const (
	RegisterPaddac1FieldPdac1dacxpdforceShift = 12
	RegisterPaddac1FieldPdac1dacxpdforceMask  = 0x1000
)

// GetPdac1dacxpdforce 1: use reg_pdac1_xpd_dac to control PDAC1_XPD_DAC,0: use SAR ADC FSM to control PDAC1_XPD_DAC
func (r *RegisterPaddac1Type) GetPdac1dacxpdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1dacxpdforceMask) != 0
}

// SetPdac1dacxpdforce 1: use reg_pdac1_xpd_dac to control PDAC1_XPD_DAC,0: use SAR ADC FSM to control PDAC1_XPD_DAC
func (r *RegisterPaddac1Type) SetPdac1dacxpdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1dacxpdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1dacxpdforceMask)
	}
}

const (
	RegisterPaddac1FieldPdac1funieShift = 13
	RegisterPaddac1FieldPdac1funieMask  = 0x2000
)

// GetPdac1funie input enable in work mode
func (r *RegisterPaddac1Type) GetPdac1funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1funieMask) != 0
}

// SetPdac1funie input enable in work mode
func (r *RegisterPaddac1Type) SetPdac1funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1funieMask)
	}
}

const (
	RegisterPaddac1FieldPdac1slpoeShift = 14
	RegisterPaddac1FieldPdac1slpoeMask  = 0x4000
)

// GetPdac1slpoe output enable in sleep mode
func (r *RegisterPaddac1Type) GetPdac1slpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1slpoeMask) != 0
}

// SetPdac1slpoe output enable in sleep mode
func (r *RegisterPaddac1Type) SetPdac1slpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1slpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1slpoeMask)
	}
}

const (
	RegisterPaddac1FieldPdac1slpieShift = 15
	RegisterPaddac1FieldPdac1slpieMask  = 0x8000
)

// GetPdac1slpie input enable in sleep mode
func (r *RegisterPaddac1Type) GetPdac1slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1slpieMask) != 0
}

// SetPdac1slpie input enable in sleep mode
func (r *RegisterPaddac1Type) SetPdac1slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1slpieMask)
	}
}

const (
	RegisterPaddac1FieldPdac1slpselShift = 16
	RegisterPaddac1FieldPdac1slpselMask  = 0x10000
)

// GetPdac1slpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterPaddac1Type) GetPdac1slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1slpselMask) != 0
}

// SetPdac1slpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterPaddac1Type) SetPdac1slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1slpselMask)
	}
}

const (
	RegisterPaddac1FieldPdac1funselShift = 17
	RegisterPaddac1FieldPdac1funselMask  = 0x60000
)

// GetPdac1funsel PDAC1 function sel
func (r *RegisterPaddac1Type) GetPdac1funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1funselMask) >> RegisterPaddac1FieldPdac1funselShift)
}

// SetPdac1funsel PDAC1 function sel
func (r *RegisterPaddac1Type) SetPdac1funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1funselMask)|(uint32(value)<<RegisterPaddac1FieldPdac1funselShift))
}

const (
	RegisterPaddac1FieldPdac1muxselShift = 19
	RegisterPaddac1FieldPdac1muxselMask  = 0x80000
)

// GetPdac1muxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterPaddac1Type) GetPdac1muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1muxselMask) != 0
}

// SetPdac1muxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterPaddac1Type) SetPdac1muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1muxselMask)
	}
}

const (
	RegisterPaddac1FieldPdac1rueShift = 27
	RegisterPaddac1FieldPdac1rueMask  = 0x8000000
)

// GetPdac1rue PDAC1_RUE
func (r *RegisterPaddac1Type) GetPdac1rue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1rueMask) != 0
}

// SetPdac1rue PDAC1_RUE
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

// GetPdac1rde PDAC1_RDE
func (r *RegisterPaddac1Type) GetPdac1rde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1rdeMask) != 0
}

// SetPdac1rde PDAC1_RDE
func (r *RegisterPaddac1Type) SetPdac1rde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac1FieldPdac1rdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1rdeMask)
	}
}

const (
	RegisterPaddac1FieldPdac1drvShift = 29
	RegisterPaddac1FieldPdac1drvMask  = 0x60000000
)

// GetPdac1drv PDAC1_DRV
func (r *RegisterPaddac1Type) GetPdac1drv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1drvMask) >> RegisterPaddac1FieldPdac1drvShift)
}

// SetPdac1drv PDAC1_DRV
func (r *RegisterPaddac1Type) SetPdac1drv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1drvMask)|(uint32(value)<<RegisterPaddac1FieldPdac1drvShift))
}

// RegisterPaddac2Type configure RTC PAD18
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
	RegisterPaddac2FieldPdac2dacShift = 3
	RegisterPaddac2FieldPdac2dacMask  = 0x7f8
)

// GetPdac2dac PDAC2_DAC
func (r *RegisterPaddac2Type) GetPdac2dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2dacMask) >> RegisterPaddac2FieldPdac2dacShift)
}

// SetPdac2dac PDAC2_DAC
func (r *RegisterPaddac2Type) SetPdac2dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2dacMask)|(uint32(value)<<RegisterPaddac2FieldPdac2dacShift))
}

const (
	RegisterPaddac2FieldPdac2xpddacShift = 11
	RegisterPaddac2FieldPdac2xpddacMask  = 0x800
)

// GetPdac2xpddac PDAC2_XPD_DAC
func (r *RegisterPaddac2Type) GetPdac2xpddac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2xpddacMask) != 0
}

// SetPdac2xpddac PDAC2_XPD_DAC
func (r *RegisterPaddac2Type) SetPdac2xpddac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2xpddacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2xpddacMask)
	}
}

const (
	RegisterPaddac2FieldPdac2dacxpdforceShift = 12
	RegisterPaddac2FieldPdac2dacxpdforceMask  = 0x1000
)

// GetPdac2dacxpdforce 1: use reg_pdac2_xpd_dac to control PDAC2_XPD_DAC,0: use SAR ADC FSM to control PDAC2_XPD_DAC
func (r *RegisterPaddac2Type) GetPdac2dacxpdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2dacxpdforceMask) != 0
}

// SetPdac2dacxpdforce 1: use reg_pdac2_xpd_dac to control PDAC2_XPD_DAC,0: use SAR ADC FSM to control PDAC2_XPD_DAC
func (r *RegisterPaddac2Type) SetPdac2dacxpdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2dacxpdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2dacxpdforceMask)
	}
}

const (
	RegisterPaddac2FieldPdac2funieShift = 13
	RegisterPaddac2FieldPdac2funieMask  = 0x2000
)

// GetPdac2funie input enable in work mode
func (r *RegisterPaddac2Type) GetPdac2funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2funieMask) != 0
}

// SetPdac2funie input enable in work mode
func (r *RegisterPaddac2Type) SetPdac2funie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2funieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2funieMask)
	}
}

const (
	RegisterPaddac2FieldPdac2slpoeShift = 14
	RegisterPaddac2FieldPdac2slpoeMask  = 0x4000
)

// GetPdac2slpoe output enable in sleep mode
func (r *RegisterPaddac2Type) GetPdac2slpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2slpoeMask) != 0
}

// SetPdac2slpoe output enable in sleep mode
func (r *RegisterPaddac2Type) SetPdac2slpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2slpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2slpoeMask)
	}
}

const (
	RegisterPaddac2FieldPdac2slpieShift = 15
	RegisterPaddac2FieldPdac2slpieMask  = 0x8000
)

// GetPdac2slpie input enable in sleep mode
func (r *RegisterPaddac2Type) GetPdac2slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2slpieMask) != 0
}

// SetPdac2slpie input enable in sleep mode
func (r *RegisterPaddac2Type) SetPdac2slpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2slpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2slpieMask)
	}
}

const (
	RegisterPaddac2FieldPdac2slpselShift = 16
	RegisterPaddac2FieldPdac2slpselMask  = 0x10000
)

// GetPdac2slpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterPaddac2Type) GetPdac2slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2slpselMask) != 0
}

// SetPdac2slpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterPaddac2Type) SetPdac2slpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2slpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2slpselMask)
	}
}

const (
	RegisterPaddac2FieldPdac2funselShift = 17
	RegisterPaddac2FieldPdac2funselMask  = 0x60000
)

// GetPdac2funsel PDAC1 function sel
func (r *RegisterPaddac2Type) GetPdac2funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2funselMask) >> RegisterPaddac2FieldPdac2funselShift)
}

// SetPdac2funsel PDAC1 function sel
func (r *RegisterPaddac2Type) SetPdac2funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2funselMask)|(uint32(value)<<RegisterPaddac2FieldPdac2funselShift))
}

const (
	RegisterPaddac2FieldPdac2muxselShift = 19
	RegisterPaddac2FieldPdac2muxselMask  = 0x80000
)

// GetPdac2muxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterPaddac2Type) GetPdac2muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2muxselMask) != 0
}

// SetPdac2muxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterPaddac2Type) SetPdac2muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2muxselMask)
	}
}

const (
	RegisterPaddac2FieldPdac2rueShift = 27
	RegisterPaddac2FieldPdac2rueMask  = 0x8000000
)

// GetPdac2rue PDAC2_RUE
func (r *RegisterPaddac2Type) GetPdac2rue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2rueMask) != 0
}

// SetPdac2rue PDAC2_RUE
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

// GetPdac2rde PDAC2_RDE
func (r *RegisterPaddac2Type) GetPdac2rde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2rdeMask) != 0
}

// SetPdac2rde PDAC2_RDE
func (r *RegisterPaddac2Type) SetPdac2rde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPaddac2FieldPdac2rdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2rdeMask)
	}
}

const (
	RegisterPaddac2FieldPdac2drvShift = 29
	RegisterPaddac2FieldPdac2drvMask  = 0x60000000
)

// GetPdac2drv PDAC2_DRV
func (r *RegisterPaddac2Type) GetPdac2drv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2drvMask) >> RegisterPaddac2FieldPdac2drvShift)
}

// SetPdac2drv PDAC2_DRV
func (r *RegisterPaddac2Type) SetPdac2drv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2drvMask)|(uint32(value)<<RegisterPaddac2FieldPdac2drvShift))
}

// RegisterRtcpad19Type configure RTC PAD19
type RegisterRtcpad19Type uint32

func (r *RegisterRtcpad19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcpad19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcpad19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcpad19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcpad19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcpad19FieldFunieShift = 13
	RegisterRtcpad19FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterRtcpad19Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterRtcpad19Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad19FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldFunieMask)
	}
}

const (
	RegisterRtcpad19FieldSlpoeShift = 14
	RegisterRtcpad19FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterRtcpad19Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterRtcpad19Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad19FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldSlpoeMask)
	}
}

const (
	RegisterRtcpad19FieldSlpieShift = 15
	RegisterRtcpad19FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterRtcpad19Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterRtcpad19Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad19FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldSlpieMask)
	}
}

const (
	RegisterRtcpad19FieldSlpselShift = 16
	RegisterRtcpad19FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterRtcpad19Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterRtcpad19Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad19FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldSlpselMask)
	}
}

const (
	RegisterRtcpad19FieldFunselShift = 17
	RegisterRtcpad19FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterRtcpad19Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldFunselMask) >> RegisterRtcpad19FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterRtcpad19Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldFunselMask)|(uint32(value)<<RegisterRtcpad19FieldFunselShift))
}

const (
	RegisterRtcpad19FieldMuxselShift = 19
	RegisterRtcpad19FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterRtcpad19Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterRtcpad19Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad19FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldMuxselMask)
	}
}

const (
	RegisterRtcpad19FieldRueShift = 27
	RegisterRtcpad19FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterRtcpad19Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterRtcpad19Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad19FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldRueMask)
	}
}

const (
	RegisterRtcpad19FieldRdeShift = 28
	RegisterRtcpad19FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterRtcpad19Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterRtcpad19Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad19FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldRdeMask)
	}
}

const (
	RegisterRtcpad19FieldDrvShift = 29
	RegisterRtcpad19FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterRtcpad19Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldDrvMask) >> RegisterRtcpad19FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterRtcpad19Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldDrvMask)|(uint32(value)<<RegisterRtcpad19FieldDrvShift))
}

// RegisterRtcpad20Type configure RTC PAD20
type RegisterRtcpad20Type uint32

func (r *RegisterRtcpad20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcpad20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcpad20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcpad20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcpad20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcpad20FieldFunieShift = 13
	RegisterRtcpad20FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterRtcpad20Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterRtcpad20Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad20FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldFunieMask)
	}
}

const (
	RegisterRtcpad20FieldSlpoeShift = 14
	RegisterRtcpad20FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterRtcpad20Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterRtcpad20Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad20FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldSlpoeMask)
	}
}

const (
	RegisterRtcpad20FieldSlpieShift = 15
	RegisterRtcpad20FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterRtcpad20Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterRtcpad20Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad20FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldSlpieMask)
	}
}

const (
	RegisterRtcpad20FieldSlpselShift = 16
	RegisterRtcpad20FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterRtcpad20Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterRtcpad20Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad20FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldSlpselMask)
	}
}

const (
	RegisterRtcpad20FieldFunselShift = 17
	RegisterRtcpad20FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterRtcpad20Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldFunselMask) >> RegisterRtcpad20FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterRtcpad20Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldFunselMask)|(uint32(value)<<RegisterRtcpad20FieldFunselShift))
}

const (
	RegisterRtcpad20FieldMuxselShift = 19
	RegisterRtcpad20FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterRtcpad20Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterRtcpad20Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad20FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldMuxselMask)
	}
}

const (
	RegisterRtcpad20FieldRueShift = 27
	RegisterRtcpad20FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterRtcpad20Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterRtcpad20Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad20FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldRueMask)
	}
}

const (
	RegisterRtcpad20FieldRdeShift = 28
	RegisterRtcpad20FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterRtcpad20Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterRtcpad20Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad20FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldRdeMask)
	}
}

const (
	RegisterRtcpad20FieldDrvShift = 29
	RegisterRtcpad20FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterRtcpad20Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldDrvMask) >> RegisterRtcpad20FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterRtcpad20Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldDrvMask)|(uint32(value)<<RegisterRtcpad20FieldDrvShift))
}

// RegisterRtcpad21Type configure RTC PAD21
type RegisterRtcpad21Type uint32

func (r *RegisterRtcpad21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcpad21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcpad21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcpad21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcpad21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcpad21FieldFunieShift = 13
	RegisterRtcpad21FieldFunieMask  = 0x2000
)

// GetFunie input enable in work mode
func (r *RegisterRtcpad21Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldFunieMask) != 0
}

// SetFunie input enable in work mode
func (r *RegisterRtcpad21Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad21FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldFunieMask)
	}
}

const (
	RegisterRtcpad21FieldSlpoeShift = 14
	RegisterRtcpad21FieldSlpoeMask  = 0x4000
)

// GetSlpoe output enable in sleep mode
func (r *RegisterRtcpad21Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldSlpoeMask) != 0
}

// SetSlpoe output enable in sleep mode
func (r *RegisterRtcpad21Type) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad21FieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldSlpoeMask)
	}
}

const (
	RegisterRtcpad21FieldSlpieShift = 15
	RegisterRtcpad21FieldSlpieMask  = 0x8000
)

// GetSlpie input enable in sleep mode
func (r *RegisterRtcpad21Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldSlpieMask) != 0
}

// SetSlpie input enable in sleep mode
func (r *RegisterRtcpad21Type) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad21FieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldSlpieMask)
	}
}

const (
	RegisterRtcpad21FieldSlpselShift = 16
	RegisterRtcpad21FieldSlpselMask  = 0x10000
)

// GetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterRtcpad21Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode during sleep,0: no sleep mode
func (r *RegisterRtcpad21Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad21FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldSlpselMask)
	}
}

const (
	RegisterRtcpad21FieldFunselShift = 17
	RegisterRtcpad21FieldFunselMask  = 0x60000
)

// GetFunsel function sel
func (r *RegisterRtcpad21Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldFunselMask) >> RegisterRtcpad21FieldFunselShift)
}

// SetFunsel function sel
func (r *RegisterRtcpad21Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldFunselMask)|(uint32(value)<<RegisterRtcpad21FieldFunselShift))
}

const (
	RegisterRtcpad21FieldMuxselShift = 19
	RegisterRtcpad21FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterRtcpad21Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO,0: use digital GPIO
func (r *RegisterRtcpad21Type) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad21FieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldMuxselMask)
	}
}

const (
	RegisterRtcpad21FieldRueShift = 27
	RegisterRtcpad21FieldRueMask  = 0x8000000
)

// GetRue RUE
func (r *RegisterRtcpad21Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldRueMask) != 0
}

// SetRue RUE
func (r *RegisterRtcpad21Type) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad21FieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldRueMask)
	}
}

const (
	RegisterRtcpad21FieldRdeShift = 28
	RegisterRtcpad21FieldRdeMask  = 0x10000000
)

// GetRde RDE
func (r *RegisterRtcpad21Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldRdeMask) != 0
}

// SetRde RDE
func (r *RegisterRtcpad21Type) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpad21FieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldRdeMask)
	}
}

const (
	RegisterRtcpad21FieldDrvShift = 29
	RegisterRtcpad21FieldDrvMask  = 0x60000000
)

// GetDrv DRV
func (r *RegisterRtcpad21Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldDrvMask) >> RegisterRtcpad21FieldDrvShift)
}

// SetDrv DRV
func (r *RegisterRtcpad21Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldDrvMask)|(uint32(value)<<RegisterRtcpad21FieldDrvShift))
}

// RegisterExtwakeup0Type configure EXT0 wakeup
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

// GetSel ******* Description configure***
func (r *RegisterExtwakeup0Type) GetSel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeup0FieldSelMask) >> RegisterExtwakeup0FieldSelShift)
}

// SetSel ******* Description configure***
func (r *RegisterExtwakeup0Type) SetSel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeup0FieldSelMask)|(uint32(value)<<RegisterExtwakeup0FieldSelShift))
}

// RegisterXtlextctrType configure gpio pd XTAL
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

// GetSel select RTC GPIO 0 ~ 17 to control XTAL
func (r *RegisterXtlextctrType) GetSel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtlextctrFieldSelMask) >> RegisterXtlextctrFieldSelShift)
}

// SetSel select RTC GPIO 0 ~ 17 to control XTAL
func (r *RegisterXtlextctrType) SetSel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtlextctrFieldSelMask)|(uint32(value)<<RegisterXtlextctrFieldSelShift))
}

// RegisterSari2cioType configure rtc i2c mux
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

// GetSardebugbitsel ******* Description configure***
func (r *RegisterSari2cioType) GetSardebugbitsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cioFieldSardebugbitselMask) >> RegisterSari2cioFieldSardebugbitselShift)
}

// SetSardebugbitsel ******* Description configure***
func (r *RegisterSari2cioType) SetSardebugbitsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cioFieldSardebugbitselMask)|(uint32(value)<<RegisterSari2cioFieldSardebugbitselShift))
}

const (
	RegisterSari2cioFieldSari2csclselShift = 28
	RegisterSari2cioFieldSari2csclselMask  = 0x30000000
)

// GetSari2csclsel ******* Description configure***
func (r *RegisterSari2cioType) GetSari2csclsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cioFieldSari2csclselMask) >> RegisterSari2cioFieldSari2csclselShift)
}

// SetSari2csclsel ******* Description configure***
func (r *RegisterSari2cioType) SetSari2csclsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cioFieldSari2csclselMask)|(uint32(value)<<RegisterSari2cioFieldSari2csclselShift))
}

const (
	RegisterSari2cioFieldSari2csdaselShift = 30
	RegisterSari2cioFieldSari2csdaselMask  = 0xc0000000
)

// GetSari2csdasel ******* Description configure***
func (r *RegisterSari2cioType) GetSari2csdasel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cioFieldSari2csdaselMask) >> RegisterSari2cioFieldSari2csdaselShift)
}

// SetSari2csdasel ******* Description configure***
func (r *RegisterSari2cioType) SetSari2csdasel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cioFieldSari2csdaselMask)|(uint32(value)<<RegisterSari2cioFieldSari2csdaselShift))
}

// RegisterTouchctrlType configure touch pad bufmode
type RegisterTouchctrlType uint32

func (r *RegisterTouchctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchctrlFieldIotouchbufselShift = 0
	RegisterTouchctrlFieldIotouchbufselMask  = 0xf
)

// GetIotouchbufsel BUF_SEL when touch work without fsm
func (r *RegisterTouchctrlType) GetIotouchbufsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrlFieldIotouchbufselMask) >> RegisterTouchctrlFieldIotouchbufselShift)
}

// SetIotouchbufsel BUF_SEL when touch work without fsm
func (r *RegisterTouchctrlType) SetIotouchbufsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrlFieldIotouchbufselMask)|(uint32(value)<<RegisterTouchctrlFieldIotouchbufselShift))
}

const (
	RegisterTouchctrlFieldIotouchbufmodeShift = 4
	RegisterTouchctrlFieldIotouchbufmodeMask  = 0x10
)

// GetIotouchbufmode BUF_MODE when touch work without fsm
func (r *RegisterTouchctrlType) GetIotouchbufmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrlFieldIotouchbufmodeMask) != 0
}

// SetIotouchbufmode BUF_MODE when touch work without fsm
func (r *RegisterTouchctrlType) SetIotouchbufmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrlFieldIotouchbufmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrlFieldIotouchbufmodeMask)
	}
}

// RegisterDateType version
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
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate version
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate version
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
