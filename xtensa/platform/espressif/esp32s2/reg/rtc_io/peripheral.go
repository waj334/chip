//go:build xtensa && lx7 && esp32s2

package rtc_io

import (
	"unsafe"
	"volatile"
)

var (
	RtcIo = (*_rtcIo)(unsafe.Pointer(uintptr(0x3f408400)))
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
	Touchpad          [15]RegisterTouchpadType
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
	Rtciotouchctrl    RegisterRtciotouchctrlType
	_                 [272]byte
	Rtciodate         RegisterRtciodateType
}

// RegisterRtcgpiooutType RTC GPIO output register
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
	RegisterRtcgpiooutFieldGpiooutdataShift = 10
	RegisterRtcgpiooutFieldGpiooutdataMask  = 0xfffffc00
)

// GetGpiooutdata GPIO0 ~ 21 output register. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc.
func (r *RegisterRtcgpiooutType) GetGpiooutdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcgpiooutFieldGpiooutdataMask) >> RegisterRtcgpiooutFieldGpiooutdataShift)
}

// SetGpiooutdata GPIO0 ~ 21 output register. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc.
func (r *RegisterRtcgpiooutType) SetGpiooutdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiooutFieldGpiooutdataMask)|(uint32(value)<<RegisterRtcgpiooutFieldGpiooutdataShift))
}

// RegisterRtcgpiooutw1tsType RTC GPIO output bit set register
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
	RegisterRtcgpiooutw1tsFieldGpiooutdataw1tsShift = 10
	RegisterRtcgpiooutw1tsFieldGpiooutdataw1tsMask  = 0xfffffc00
)

// SetGpiooutdataw1ts GPIO0 ~ 21 output set register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_RTC_GPIO_OUT_REG will be set to 1. Recommended operation: use this register to set RTCIO_RTC_GPIO_OUT_REG.
func (r *RegisterRtcgpiooutw1tsType) SetGpiooutdataw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiooutw1tsFieldGpiooutdataw1tsMask)|(uint32(value)<<RegisterRtcgpiooutw1tsFieldGpiooutdataw1tsShift))
}

// RegisterRtcgpiooutw1tcType RTC GPIO output bit clear register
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
	RegisterRtcgpiooutw1tcFieldGpiooutdataw1tcShift = 10
	RegisterRtcgpiooutw1tcFieldGpiooutdataw1tcMask  = 0xfffffc00
)

// SetGpiooutdataw1tc GPIO0 ~ 21 output clear register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_RTC_GPIO_OUT_REG will be cleared. Recommended operation: use this register to clear RTCIO_RTC_GPIO_OUT_REG.
func (r *RegisterRtcgpiooutw1tcType) SetGpiooutdataw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiooutw1tcFieldGpiooutdataw1tcMask)|(uint32(value)<<RegisterRtcgpiooutw1tcFieldGpiooutdataw1tcShift))
}

// RegisterRtcgpioenableType RTC GPIO output enable register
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
	RegisterRtcgpioenableFieldRegrtcioreggpioenableShift = 10
	RegisterRtcgpioenableFieldRegrtcioreggpioenableMask  = 0xfffffc00
)

// GetRegrtcioreggpioenable GPIO0 ~ 21 output enable. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc. If the bit is set to 1, it means this GPIO pad is output.
func (r *RegisterRtcgpioenableType) GetRegrtcioreggpioenable() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcgpioenableFieldRegrtcioreggpioenableMask) >> RegisterRtcgpioenableFieldRegrtcioreggpioenableShift)
}

// SetRegrtcioreggpioenable GPIO0 ~ 21 output enable. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc. If the bit is set to 1, it means this GPIO pad is output.
func (r *RegisterRtcgpioenableType) SetRegrtcioreggpioenable(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpioenableFieldRegrtcioreggpioenableMask)|(uint32(value)<<RegisterRtcgpioenableFieldRegrtcioreggpioenableShift))
}

// RegisterRtcgpioenablew1tsType RTC GPIO output enable bit set register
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
	RegisterRtcgpioenablew1tsFieldRegrtcioreggpioenablew1tsShift = 10
	RegisterRtcgpioenablew1tsFieldRegrtcioreggpioenablew1tsMask  = 0xfffffc00
)

// SetRegrtcioreggpioenablew1ts GPIO0 ~ 21 output enable set register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_RTC_GPIO_ENABLE_REG will be set to 1. Recommended operation: use this register to set RTCIO_RTC_GPIO_ENABLE_REG.
func (r *RegisterRtcgpioenablew1tsType) SetRegrtcioreggpioenablew1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpioenablew1tsFieldRegrtcioreggpioenablew1tsMask)|(uint32(value)<<RegisterRtcgpioenablew1tsFieldRegrtcioreggpioenablew1tsShift))
}

// RegisterEnablew1tcType RTC GPIO output enable bit clear register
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

// SetEnablew1tc GPIO0 ~ 21 output enable clear register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_RTC_GPIO_ENABLE_REG will be cleared. Recommended operation: use this register to clear RTCIO_RTC_GPIO_ENABLE_REG.
func (r *RegisterEnablew1tcType) SetEnablew1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tcFieldEnablew1tcMask)|(uint32(value)<<RegisterEnablew1tcFieldEnablew1tcShift))
}

// RegisterRtcgpiostatusType RTC GPIO interrupt status register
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
	RegisterRtcgpiostatusFieldGpiostatusintShift = 10
	RegisterRtcgpiostatusFieldGpiostatusintMask  = 0xfffffc00
)

// GetGpiostatusint GPIO0 ~ 21 interrupt status register. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc. This register should be used together with RTCIO_RTC_GPIO_PINn_INT_TYPE in RTCIO_RTC_GPIO_PINn_REG. 0: no interrupt; 1: corresponding interrupt.
func (r *RegisterRtcgpiostatusType) GetGpiostatusint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcgpiostatusFieldGpiostatusintMask) >> RegisterRtcgpiostatusFieldGpiostatusintShift)
}

// SetGpiostatusint GPIO0 ~ 21 interrupt status register. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc. This register should be used together with RTCIO_RTC_GPIO_PINn_INT_TYPE in RTCIO_RTC_GPIO_PINn_REG. 0: no interrupt; 1: corresponding interrupt.
func (r *RegisterRtcgpiostatusType) SetGpiostatusint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiostatusFieldGpiostatusintMask)|(uint32(value)<<RegisterRtcgpiostatusFieldGpiostatusintShift))
}

// RegisterRtcgpiostatusw1tsType RTC GPIO interrupt status bit set register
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
	RegisterRtcgpiostatusw1tsFieldGpiostatusintw1tsShift = 10
	RegisterRtcgpiostatusw1tsFieldGpiostatusintw1tsMask  = 0xfffffc00
)

// SetGpiostatusintw1ts GPIO0 ~ 21 interrupt set register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_GPIO_STATUS_INT will be set to 1. Recommended operation: use this register to set RTCIO_GPIO_STATUS_INT.
func (r *RegisterRtcgpiostatusw1tsType) SetGpiostatusintw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiostatusw1tsFieldGpiostatusintw1tsMask)|(uint32(value)<<RegisterRtcgpiostatusw1tsFieldGpiostatusintw1tsShift))
}

// RegisterRtcgpiostatusw1tcType RTC GPIO interrupt status bit clear register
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
	RegisterRtcgpiostatusw1tcFieldGpiostatusintw1tcShift = 10
	RegisterRtcgpiostatusw1tcFieldGpiostatusintw1tcMask  = 0xfffffc00
)

// SetGpiostatusintw1tc GPIO0 ~ 21 interrupt clear register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_GPIO_STATUS_INT will be cleared. Recommended operation: use this register to clear RTCIO_GPIO_STATUS_INT.
func (r *RegisterRtcgpiostatusw1tcType) SetGpiostatusintw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcgpiostatusw1tcFieldGpiostatusintw1tcMask)|(uint32(value)<<RegisterRtcgpiostatusw1tcFieldGpiostatusintw1tcShift))
}

// RegisterRtcgpioinType RTC GPIO input register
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
	RegisterRtcgpioinFieldGpioinnextShift = 10
	RegisterRtcgpioinFieldGpioinnextMask  = 0xfffffc00
)

// GetGpioinnext GPIO0 ~ 21 input value. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc. Each bit represents a pad input value, 1 for high level, and 0 for low level.
func (r *RegisterRtcgpioinType) GetGpioinnext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcgpioinFieldGpioinnextMask) >> RegisterRtcgpioinFieldGpioinnextShift)
}

// RegisterPinType RTC configuration for pin %s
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

// GetPaddriver Pad driver selection. 0: normal output. 1: open drain.
func (r *RegisterPinType) GetPaddriver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldPaddriverMask) != 0
}

// SetPaddriver Pad driver selection. 0: normal output. 1: open drain.
func (r *RegisterPinType) SetPaddriver(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldPaddriverMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldPaddriverMask)
	}
}

const (
	RegisterPinFieldGpiopininttypeShift = 7
	RegisterPinFieldGpiopininttypeMask  = 0x380
)

// GetGpiopininttype GPIO interrupt type selection. 0: GPIO interrupt disabled. 1: rising edge trigger. 2: falling edge trigger. 3: any edge trigger. 4: low level trigger. 5: high level trigger.
func (r *RegisterPinType) GetGpiopininttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldGpiopininttypeMask) >> RegisterPinFieldGpiopininttypeShift)
}

// SetGpiopininttype GPIO interrupt type selection. 0: GPIO interrupt disabled. 1: rising edge trigger. 2: falling edge trigger. 3: any edge trigger. 4: low level trigger. 5: high level trigger.
func (r *RegisterPinType) SetGpiopininttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldGpiopininttypeMask)|(uint32(value)<<RegisterPinFieldGpiopininttypeShift))
}

const (
	RegisterPinFieldGpiopinwakeupenableShift = 10
	RegisterPinFieldGpiopinwakeupenableMask  = 0x400
)

// GetGpiopinwakeupenable GPIO wake-up enable. This will only wake up ESP32-S2 from Light-sleep.
func (r *RegisterPinType) GetGpiopinwakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldGpiopinwakeupenableMask) != 0
}

// SetGpiopinwakeupenable GPIO wake-up enable. This will only wake up ESP32-S2 from Light-sleep.
func (r *RegisterPinType) SetGpiopinwakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldGpiopinwakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldGpiopinwakeupenableMask)
	}
}

// RegisterRtcdebugselType RTC debug select register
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

func (r *RegisterRtcdebugselType) GetRtcdebugsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel0Mask) >> RegisterRtcdebugselFieldRtcdebugsel0Shift)
}

func (r *RegisterRtcdebugselType) SetRtcdebugsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel0Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel0Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebugsel1Shift = 5
	RegisterRtcdebugselFieldRtcdebugsel1Mask  = 0x3e0
)

func (r *RegisterRtcdebugselType) GetRtcdebugsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel1Mask) >> RegisterRtcdebugselFieldRtcdebugsel1Shift)
}

func (r *RegisterRtcdebugselType) SetRtcdebugsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel1Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel1Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebugsel2Shift = 10
	RegisterRtcdebugselFieldRtcdebugsel2Mask  = 0x7c00
)

func (r *RegisterRtcdebugselType) GetRtcdebugsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel2Mask) >> RegisterRtcdebugselFieldRtcdebugsel2Shift)
}

func (r *RegisterRtcdebugselType) SetRtcdebugsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel2Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel2Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebugsel3Shift = 15
	RegisterRtcdebugselFieldRtcdebugsel3Mask  = 0xf8000
)

func (r *RegisterRtcdebugselType) GetRtcdebugsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel3Mask) >> RegisterRtcdebugselFieldRtcdebugsel3Shift)
}

func (r *RegisterRtcdebugselType) SetRtcdebugsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel3Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel3Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebugsel4Shift = 20
	RegisterRtcdebugselFieldRtcdebugsel4Mask  = 0x1f00000
)

func (r *RegisterRtcdebugselType) GetRtcdebugsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebugsel4Mask) >> RegisterRtcdebugselFieldRtcdebugsel4Shift)
}

func (r *RegisterRtcdebugselType) SetRtcdebugsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebugsel4Mask)|(uint32(value)<<RegisterRtcdebugselFieldRtcdebugsel4Shift))
}

const (
	RegisterRtcdebugselFieldRtcdebug12mnogatingShift = 25
	RegisterRtcdebugselFieldRtcdebug12mnogatingMask  = 0x2000000
)

func (r *RegisterRtcdebugselType) GetRtcdebug12mnogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcdebugselFieldRtcdebug12mnogatingMask) != 0
}

func (r *RegisterRtcdebugselType) SetRtcdebug12mnogating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcdebugselFieldRtcdebug12mnogatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcdebugselFieldRtcdebug12mnogatingMask)
	}
}

// RegisterTouchpadType Touch pad %s configuration register
type RegisterTouchpadType uint32

func (r *RegisterTouchpadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchpadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchpadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchpadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchpadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchpadFieldFunieShift = 13
	RegisterTouchpadFieldFunieMask  = 0x2000
)

// GetFunie Input enable in normal execution.
func (r *RegisterTouchpadType) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldFunieMask) != 0
}

// SetFunie Input enable in normal execution.
func (r *RegisterTouchpadType) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldFunieMask)
	}
}

const (
	RegisterTouchpadFieldSlpoeShift = 14
	RegisterTouchpadFieldSlpoeMask  = 0x4000
)

// GetSlpoe Output enable in sleep mode.
func (r *RegisterTouchpadType) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldSlpoeMask) != 0
}

// SetSlpoe Output enable in sleep mode.
func (r *RegisterTouchpadType) SetSlpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldSlpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldSlpoeMask)
	}
}

const (
	RegisterTouchpadFieldSlpieShift = 15
	RegisterTouchpadFieldSlpieMask  = 0x8000
)

// GetSlpie Input enable in sleep mode.
func (r *RegisterTouchpadType) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldSlpieMask) != 0
}

// SetSlpie Input enable in sleep mode.
func (r *RegisterTouchpadType) SetSlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldSlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldSlpieMask)
	}
}

const (
	RegisterTouchpadFieldSlpselShift = 16
	RegisterTouchpadFieldSlpselMask  = 0x10000
)

// GetSlpsel 0: no sleep mode. 1: enable sleep mode.
func (r *RegisterTouchpadType) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldSlpselMask) != 0
}

// SetSlpsel 0: no sleep mode. 1: enable sleep mode.
func (r *RegisterTouchpadType) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldSlpselMask)
	}
}

const (
	RegisterTouchpadFieldFunselShift = 17
	RegisterTouchpadFieldFunselMask  = 0x60000
)

// GetFunsel Function selection.
func (r *RegisterTouchpadType) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldFunselMask) >> RegisterTouchpadFieldFunselShift)
}

// SetFunsel Function selection.
func (r *RegisterTouchpadType) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldFunselMask)|(uint32(value)<<RegisterTouchpadFieldFunselShift))
}

const (
	RegisterTouchpadFieldMuxselShift = 19
	RegisterTouchpadFieldMuxselMask  = 0x80000
)

// GetMuxsel Connect the RTC pad input to digital pad input. 0 is available.
func (r *RegisterTouchpadType) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldMuxselMask) != 0
}

// SetMuxsel Connect the RTC pad input to digital pad input. 0 is available.
func (r *RegisterTouchpadType) SetMuxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldMuxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldMuxselMask)
	}
}

const (
	RegisterTouchpadFieldXpdShift = 20
	RegisterTouchpadFieldXpdMask  = 0x100000
)

// GetXpd Touch sensor power on.
func (r *RegisterTouchpadType) GetXpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldXpdMask) != 0
}

// SetXpd Touch sensor power on.
func (r *RegisterTouchpadType) SetXpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldXpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldXpdMask)
	}
}

const (
	RegisterTouchpadFieldTieoptShift = 21
	RegisterTouchpadFieldTieoptMask  = 0x200000
)

// GetTieopt The tie option of touch sensor. 0: tie low. 1: tie high.
func (r *RegisterTouchpadType) GetTieopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldTieoptMask) != 0
}

// SetTieopt The tie option of touch sensor. 0: tie low. 1: tie high.
func (r *RegisterTouchpadType) SetTieopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldTieoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldTieoptMask)
	}
}

const (
	RegisterTouchpadFieldStartShift = 22
	RegisterTouchpadFieldStartMask  = 0x400000
)

// GetStart Start touch sensor.
func (r *RegisterTouchpadType) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldStartMask) != 0
}

// SetStart Start touch sensor.
func (r *RegisterTouchpadType) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldStartMask)
	}
}

const (
	RegisterTouchpadFieldDacShift = 23
	RegisterTouchpadFieldDacMask  = 0x3800000
)

// GetDac Touch sensor slope control. 3-bit for each touch pad, defaults to 0x4.
func (r *RegisterTouchpadType) GetDac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldDacMask) >> RegisterTouchpadFieldDacShift)
}

// SetDac Touch sensor slope control. 3-bit for each touch pad, defaults to 0x4.
func (r *RegisterTouchpadType) SetDac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldDacMask)|(uint32(value)<<RegisterTouchpadFieldDacShift))
}

const (
	RegisterTouchpadFieldRueShift = 27
	RegisterTouchpadFieldRueMask  = 0x8000000
)

// GetRue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterTouchpadType) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldRueMask) != 0
}

// SetRue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterTouchpadType) SetRue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldRueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldRueMask)
	}
}

const (
	RegisterTouchpadFieldRdeShift = 28
	RegisterTouchpadFieldRdeMask  = 0x10000000
)

// GetRde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
func (r *RegisterTouchpadType) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldRdeMask) != 0
}

// SetRde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
func (r *RegisterTouchpadType) SetRde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchpadFieldRdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldRdeMask)
	}
}

const (
	RegisterTouchpadFieldDrvShift = 29
	RegisterTouchpadFieldDrvMask  = 0x60000000
)

// GetDrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterTouchpadType) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchpadFieldDrvMask) >> RegisterTouchpadFieldDrvShift)
}

// SetDrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterTouchpadType) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchpadFieldDrvMask)|(uint32(value)<<RegisterTouchpadFieldDrvShift))
}

// RegisterXtal32ppadType 32KHz crystal P-pad configuration register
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

// GetX32pfunie Input enable in normal execution.
func (r *RegisterXtal32ppadType) GetX32pfunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pfunieMask) != 0
}

// SetX32pfunie Input enable in normal execution.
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

// GetX32pslpoe output enable in sleep mode.
func (r *RegisterXtal32ppadType) GetX32pslpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pslpoeMask) != 0
}

// SetX32pslpoe output enable in sleep mode.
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

// GetX32pslpie input enable in sleep mode.
func (r *RegisterXtal32ppadType) GetX32pslpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pslpieMask) != 0
}

// SetX32pslpie input enable in sleep mode.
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

// GetX32pslpsel 1: enable sleep mode. 0: no sleep mode.
func (r *RegisterXtal32ppadType) GetX32pslpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pslpselMask) != 0
}

// SetX32pslpsel 1: enable sleep mode. 0: no sleep mode.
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

// GetX32pfunsel Function selection.
func (r *RegisterXtal32ppadType) GetX32pfunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pfunselMask) >> RegisterXtal32ppadFieldX32pfunselShift)
}

// SetX32pfunsel Function selection.
func (r *RegisterXtal32ppadType) SetX32pfunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32pfunselMask)|(uint32(value)<<RegisterXtal32ppadFieldX32pfunselShift))
}

const (
	RegisterXtal32ppadFieldX32pmuxselShift = 19
	RegisterXtal32ppadFieldX32pmuxselMask  = 0x80000
)

// GetX32pmuxsel 1: use RTC GPIO. 0: use digital GPIO.
func (r *RegisterXtal32ppadType) GetX32pmuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pmuxselMask) != 0
}

// SetX32pmuxsel 1: use RTC GPIO. 0: use digital GPIO.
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

// GetX32prue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterXtal32ppadType) GetX32prue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32prueMask) != 0
}

// SetX32prue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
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

// GetX32prde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
func (r *RegisterXtal32ppadType) GetX32prde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32prdeMask) != 0
}

// SetX32prde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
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

// GetX32pdrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterXtal32ppadType) GetX32pdrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32ppadFieldX32pdrvMask) >> RegisterXtal32ppadFieldX32pdrvShift)
}

// SetX32pdrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterXtal32ppadType) SetX32pdrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32ppadFieldX32pdrvMask)|(uint32(value)<<RegisterXtal32ppadFieldX32pdrvShift))
}

// RegisterXtal32npadType 32KHz crystal N-pad configuration register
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

// GetX32nfunie Input enable in normal execution.
func (r *RegisterXtal32npadType) GetX32nfunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nfunieMask) != 0
}

// SetX32nfunie Input enable in normal execution.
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

// GetX32nslpoe Output enable in sleep mode.
func (r *RegisterXtal32npadType) GetX32nslpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nslpoeMask) != 0
}

// SetX32nslpoe Output enable in sleep mode.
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

// GetX32nslpie Input enable in sleep mode.
func (r *RegisterXtal32npadType) GetX32nslpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nslpieMask) != 0
}

// SetX32nslpie Input enable in sleep mode.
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

// GetX32nslpsel 1: enable sleep mode. 0: no sleep mode.
func (r *RegisterXtal32npadType) GetX32nslpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nslpselMask) != 0
}

// SetX32nslpsel 1: enable sleep mode. 0: no sleep mode.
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

// GetX32nfunsel Function selection.
func (r *RegisterXtal32npadType) GetX32nfunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nfunselMask) >> RegisterXtal32npadFieldX32nfunselShift)
}

// SetX32nfunsel Function selection.
func (r *RegisterXtal32npadType) SetX32nfunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32nfunselMask)|(uint32(value)<<RegisterXtal32npadFieldX32nfunselShift))
}

const (
	RegisterXtal32npadFieldX32nmuxselShift = 19
	RegisterXtal32npadFieldX32nmuxselMask  = 0x80000
)

// GetX32nmuxsel 1: use RTC GPIO. 0: use digital GPIO.
func (r *RegisterXtal32npadType) GetX32nmuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nmuxselMask) != 0
}

// SetX32nmuxsel 1: use RTC GPIO. 0: use digital GPIO.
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

// GetX32nrue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterXtal32npadType) GetX32nrue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nrueMask) != 0
}

// SetX32nrue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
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

// GetX32nrde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
func (r *RegisterXtal32npadType) GetX32nrde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32nrdeMask) != 0
}

// SetX32nrde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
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

// GetX32ndrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterXtal32npadType) GetX32ndrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32npadFieldX32ndrvMask) >> RegisterXtal32npadFieldX32ndrvShift)
}

// SetX32ndrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterXtal32npadType) SetX32ndrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32npadFieldX32ndrvMask)|(uint32(value)<<RegisterXtal32npadFieldX32ndrvShift))
}

// RegisterPaddac1Type DAC1 configuration register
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

// GetPdac1dac Configure DAC_1 output when RTCIO_PDAC1_DAC_XPD_FORCE is set to 1.
func (r *RegisterPaddac1Type) GetPdac1dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1dacMask) >> RegisterPaddac1FieldPdac1dacShift)
}

// SetPdac1dac Configure DAC_1 output when RTCIO_PDAC1_DAC_XPD_FORCE is set to 1.
func (r *RegisterPaddac1Type) SetPdac1dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1dacMask)|(uint32(value)<<RegisterPaddac1FieldPdac1dacShift))
}

const (
	RegisterPaddac1FieldPdac1xpddacShift = 11
	RegisterPaddac1FieldPdac1xpddacMask  = 0x800
)

// GetPdac1xpddac When RTCIO_PDAC1_DAC_XPD_FORCE is set to 1, 1: enable DAC_1 output. 0: disable DAC_1 output.
func (r *RegisterPaddac1Type) GetPdac1xpddac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1xpddacMask) != 0
}

// SetPdac1xpddac When RTCIO_PDAC1_DAC_XPD_FORCE is set to 1, 1: enable DAC_1 output. 0: disable DAC_1 output.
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

// GetPdac1dacxpdforce 1: use RTCIO_PDAC1_XPD_DAC to control DAC_1 output. 0: use SAR ADC FSM to control DAC_1 output.
func (r *RegisterPaddac1Type) GetPdac1dacxpdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1dacxpdforceMask) != 0
}

// SetPdac1dacxpdforce 1: use RTCIO_PDAC1_XPD_DAC to control DAC_1 output. 0: use SAR ADC FSM to control DAC_1 output.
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

// GetPdac1funie Input enable in normal execution.
func (r *RegisterPaddac1Type) GetPdac1funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1funieMask) != 0
}

// SetPdac1funie Input enable in normal execution.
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

// GetPdac1slpoe Output enable in sleep mode
func (r *RegisterPaddac1Type) GetPdac1slpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1slpoeMask) != 0
}

// SetPdac1slpoe Output enable in sleep mode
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

// GetPdac1slpie Input enable in sleep mode
func (r *RegisterPaddac1Type) GetPdac1slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1slpieMask) != 0
}

// SetPdac1slpie Input enable in sleep mode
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

// GetPdac1slpsel 1: enable sleep mode. 0: no sleep mode
func (r *RegisterPaddac1Type) GetPdac1slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1slpselMask) != 0
}

// SetPdac1slpsel 1: enable sleep mode. 0: no sleep mode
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

// GetPdac1funsel DAC_1 function selection.
func (r *RegisterPaddac1Type) GetPdac1funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1funselMask) >> RegisterPaddac1FieldPdac1funselShift)
}

// SetPdac1funsel DAC_1 function selection.
func (r *RegisterPaddac1Type) SetPdac1funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1funselMask)|(uint32(value)<<RegisterPaddac1FieldPdac1funselShift))
}

const (
	RegisterPaddac1FieldPdac1muxselShift = 19
	RegisterPaddac1FieldPdac1muxselMask  = 0x80000
)

// GetPdac1muxsel 1: use RTC GPIO. 0: use digital GPIO
func (r *RegisterPaddac1Type) GetPdac1muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1muxselMask) != 0
}

// SetPdac1muxsel 1: use RTC GPIO. 0: use digital GPIO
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

// GetPdac1rue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterPaddac1Type) GetPdac1rue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1rueMask) != 0
}

// SetPdac1rue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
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

// GetPdac1rde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
func (r *RegisterPaddac1Type) GetPdac1rde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1rdeMask) != 0
}

// SetPdac1rde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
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

// GetPdac1drv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterPaddac1Type) GetPdac1drv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac1FieldPdac1drvMask) >> RegisterPaddac1FieldPdac1drvShift)
}

// SetPdac1drv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterPaddac1Type) SetPdac1drv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac1FieldPdac1drvMask)|(uint32(value)<<RegisterPaddac1FieldPdac1drvShift))
}

// RegisterPaddac2Type DAC2 configuration register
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

// GetPdac2dac Configure DAC_2 output when RTCIO_PDAC2_DAC_XPD_FORCE is set to 1.
func (r *RegisterPaddac2Type) GetPdac2dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2dacMask) >> RegisterPaddac2FieldPdac2dacShift)
}

// SetPdac2dac Configure DAC_2 output when RTCIO_PDAC2_DAC_XPD_FORCE is set to 1.
func (r *RegisterPaddac2Type) SetPdac2dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2dacMask)|(uint32(value)<<RegisterPaddac2FieldPdac2dacShift))
}

const (
	RegisterPaddac2FieldPdac2xpddacShift = 11
	RegisterPaddac2FieldPdac2xpddacMask  = 0x800
)

// GetPdac2xpddac When RTCIO_PDAC2_DAC_XPD_FORCE is set to 1, 1: enable DAC_2 output. 0: disable DAC_2 output.
func (r *RegisterPaddac2Type) GetPdac2xpddac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2xpddacMask) != 0
}

// SetPdac2xpddac When RTCIO_PDAC2_DAC_XPD_FORCE is set to 1, 1: enable DAC_2 output. 0: disable DAC_2 output.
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

// GetPdac2dacxpdforce 1: use RTCIO_PDAC2_XPD_DAC to control DAC_2 output. 0: use SAR ADC FSM to control DAC_2 output.
func (r *RegisterPaddac2Type) GetPdac2dacxpdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2dacxpdforceMask) != 0
}

// SetPdac2dacxpdforce 1: use RTCIO_PDAC2_XPD_DAC to control DAC_2 output. 0: use SAR ADC FSM to control DAC_2 output.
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

// GetPdac2funie Input enable in normal execution.
func (r *RegisterPaddac2Type) GetPdac2funie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2funieMask) != 0
}

// SetPdac2funie Input enable in normal execution.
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

// GetPdac2slpoe Output enable in sleep mode.
func (r *RegisterPaddac2Type) GetPdac2slpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2slpoeMask) != 0
}

// SetPdac2slpoe Output enable in sleep mode.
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

// GetPdac2slpie Input enable in sleep mode.
func (r *RegisterPaddac2Type) GetPdac2slpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2slpieMask) != 0
}

// SetPdac2slpie Input enable in sleep mode.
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

// GetPdac2slpsel 1: enable sleep mode. 0: no sleep mode.
func (r *RegisterPaddac2Type) GetPdac2slpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2slpselMask) != 0
}

// SetPdac2slpsel 1: enable sleep mode. 0: no sleep mode.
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

// GetPdac2funsel DAC_2 function selection.
func (r *RegisterPaddac2Type) GetPdac2funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2funselMask) >> RegisterPaddac2FieldPdac2funselShift)
}

// SetPdac2funsel DAC_2 function selection.
func (r *RegisterPaddac2Type) SetPdac2funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2funselMask)|(uint32(value)<<RegisterPaddac2FieldPdac2funselShift))
}

const (
	RegisterPaddac2FieldPdac2muxselShift = 19
	RegisterPaddac2FieldPdac2muxselMask  = 0x80000
)

// GetPdac2muxsel 1: use RTC GPIO. 0: use digital GPIO.
func (r *RegisterPaddac2Type) GetPdac2muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2muxselMask) != 0
}

// SetPdac2muxsel 1: use RTC GPIO. 0: use digital GPIO.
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

// GetPdac2rue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterPaddac2Type) GetPdac2rue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2rueMask) != 0
}

// SetPdac2rue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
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

// GetPdac2rde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
func (r *RegisterPaddac2Type) GetPdac2rde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2rdeMask) != 0
}

// SetPdac2rde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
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

// GetPdac2drv Select the drive strength of the pad. 0: ~5 mA: 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterPaddac2Type) GetPdac2drv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPaddac2FieldPdac2drvMask) >> RegisterPaddac2FieldPdac2drvShift)
}

// SetPdac2drv Select the drive strength of the pad. 0: ~5 mA: 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterPaddac2Type) SetPdac2drv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaddac2FieldPdac2drvMask)|(uint32(value)<<RegisterPaddac2FieldPdac2drvShift))
}

// RegisterRtcpad19Type Touch pad 19 configuration register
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

// GetFunie Input enable in normal execution.
func (r *RegisterRtcpad19Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldFunieMask) != 0
}

// SetFunie Input enable in normal execution.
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

// GetSlpoe Output enable in sleep mode.
func (r *RegisterRtcpad19Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldSlpoeMask) != 0
}

// SetSlpoe Output enable in sleep mode.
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

// GetSlpie Input enable in sleep mode.
func (r *RegisterRtcpad19Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldSlpieMask) != 0
}

// SetSlpie Input enable in sleep mode.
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

// GetSlpsel 1: enable sleep mode. 0: no sleep mode
func (r *RegisterRtcpad19Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode. 0: no sleep mode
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

// GetFunsel Function selection.
func (r *RegisterRtcpad19Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldFunselMask) >> RegisterRtcpad19FieldFunselShift)
}

// SetFunsel Function selection.
func (r *RegisterRtcpad19Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldFunselMask)|(uint32(value)<<RegisterRtcpad19FieldFunselShift))
}

const (
	RegisterRtcpad19FieldMuxselShift = 19
	RegisterRtcpad19FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO. 0: use digital GPIO.
func (r *RegisterRtcpad19Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO. 0: use digital GPIO.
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

// GetRue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterRtcpad19Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldRueMask) != 0
}

// SetRue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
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

// GetRde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
func (r *RegisterRtcpad19Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldRdeMask) != 0
}

// SetRde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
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

// GetDrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterRtcpad19Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad19FieldDrvMask) >> RegisterRtcpad19FieldDrvShift)
}

// SetDrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterRtcpad19Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad19FieldDrvMask)|(uint32(value)<<RegisterRtcpad19FieldDrvShift))
}

// RegisterRtcpad20Type Touch pad 20 configuration register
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

// GetFunie Input enable in normal execution.
func (r *RegisterRtcpad20Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldFunieMask) != 0
}

// SetFunie Input enable in normal execution.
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

// GetSlpoe Output enable in sleep mode.
func (r *RegisterRtcpad20Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldSlpoeMask) != 0
}

// SetSlpoe Output enable in sleep mode.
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

// GetSlpie Input enable in sleep mode.
func (r *RegisterRtcpad20Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldSlpieMask) != 0
}

// SetSlpie Input enable in sleep mode.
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

// GetSlpsel 1: enable sleep mode. 0: no sleep mode.
func (r *RegisterRtcpad20Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode. 0: no sleep mode.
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

// GetFunsel Function selection.
func (r *RegisterRtcpad20Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldFunselMask) >> RegisterRtcpad20FieldFunselShift)
}

// SetFunsel Function selection.
func (r *RegisterRtcpad20Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldFunselMask)|(uint32(value)<<RegisterRtcpad20FieldFunselShift))
}

const (
	RegisterRtcpad20FieldMuxselShift = 19
	RegisterRtcpad20FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO. 0: use digital GPIO.
func (r *RegisterRtcpad20Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO. 0: use digital GPIO.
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

// GetRue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterRtcpad20Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldRueMask) != 0
}

// SetRue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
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

// GetRde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
func (r *RegisterRtcpad20Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldRdeMask) != 0
}

// SetRde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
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

// GetDrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterRtcpad20Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad20FieldDrvMask) >> RegisterRtcpad20FieldDrvShift)
}

// SetDrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterRtcpad20Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad20FieldDrvMask)|(uint32(value)<<RegisterRtcpad20FieldDrvShift))
}

// RegisterRtcpad21Type Touch pad 21 configuration register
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

// GetFunie Input enable in normal execution.
func (r *RegisterRtcpad21Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldFunieMask) != 0
}

// SetFunie Input enable in normal execution.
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

// GetSlpoe Output enable in sleep mode.
func (r *RegisterRtcpad21Type) GetSlpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldSlpoeMask) != 0
}

// SetSlpoe Output enable in sleep mode.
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

// GetSlpie Input enable in sleep mode.
func (r *RegisterRtcpad21Type) GetSlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldSlpieMask) != 0
}

// SetSlpie Input enable in sleep mode.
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

// GetSlpsel 1: enable sleep mode. 0: no sleep mode.
func (r *RegisterRtcpad21Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldSlpselMask) != 0
}

// SetSlpsel 1: enable sleep mode. 0: no sleep mode.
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

// GetFunsel Function selection.
func (r *RegisterRtcpad21Type) GetFunsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldFunselMask) >> RegisterRtcpad21FieldFunselShift)
}

// SetFunsel Function selection.
func (r *RegisterRtcpad21Type) SetFunsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldFunselMask)|(uint32(value)<<RegisterRtcpad21FieldFunselShift))
}

const (
	RegisterRtcpad21FieldMuxselShift = 19
	RegisterRtcpad21FieldMuxselMask  = 0x80000
)

// GetMuxsel 1: use RTC GPIO. 0: use digital GPIO.
func (r *RegisterRtcpad21Type) GetMuxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldMuxselMask) != 0
}

// SetMuxsel 1: use RTC GPIO. 0: use digital GPIO.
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

// GetRue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterRtcpad21Type) GetRue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldRueMask) != 0
}

// SetRue Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.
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

// GetRde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
func (r *RegisterRtcpad21Type) GetRde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldRdeMask) != 0
}

// SetRde Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.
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

// GetDrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterRtcpad21Type) GetDrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcpad21FieldDrvMask) >> RegisterRtcpad21FieldDrvShift)
}

// SetDrv Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterRtcpad21Type) SetDrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcpad21FieldDrvMask)|(uint32(value)<<RegisterRtcpad21FieldDrvShift))
}

// RegisterExtwakeup0Type External wake up configuration register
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

// GetSel GPIO[0-17] can be used to wake up the chip when the chip is in the sleep mode. This register prompts the pad source to wake up the chip when the latter is indeep/light sleep mode. 0: select GPIO0; 1: select GPIO2, etc
func (r *RegisterExtwakeup0Type) GetSel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeup0FieldSelMask) >> RegisterExtwakeup0FieldSelShift)
}

// SetSel GPIO[0-17] can be used to wake up the chip when the chip is in the sleep mode. This register prompts the pad source to wake up the chip when the latter is indeep/light sleep mode. 0: select GPIO0; 1: select GPIO2, etc
func (r *RegisterExtwakeup0Type) SetSel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeup0FieldSelMask)|(uint32(value)<<RegisterExtwakeup0FieldSelShift))
}

// RegisterXtlextctrType Crystal power down enable GPIO source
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

// GetSel Select the external crystal power down enable source to get into sleep mode. 0: select GPIO0. 1: select GPIO1, etc. The input value on this pin XOR RTC_CNTL_EXT_XTL_CONF_REG[30] is the crystal power down enable signal.
func (r *RegisterXtlextctrType) GetSel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtlextctrFieldSelMask) >> RegisterXtlextctrFieldSelShift)
}

// SetSel Select the external crystal power down enable source to get into sleep mode. 0: select GPIO0. 1: select GPIO1, etc. The input value on this pin XOR RTC_CNTL_EXT_XTL_CONF_REG[30] is the crystal power down enable signal.
func (r *RegisterXtlextctrType) SetSel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtlextctrFieldSelMask)|(uint32(value)<<RegisterXtlextctrFieldSelShift))
}

// RegisterSari2cioType RTC I2C pad selection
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

// GetSari2csclsel Selects a pad the RTC I2C SCL signal connects to. 0: use TOUCH PAD0. 1: use TOUCH PAD2.
func (r *RegisterSari2cioType) GetSari2csclsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cioFieldSari2csclselMask) >> RegisterSari2cioFieldSari2csclselShift)
}

// SetSari2csclsel Selects a pad the RTC I2C SCL signal connects to. 0: use TOUCH PAD0. 1: use TOUCH PAD2.
func (r *RegisterSari2cioType) SetSari2csclsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cioFieldSari2csclselMask)|(uint32(value)<<RegisterSari2cioFieldSari2csclselShift))
}

const (
	RegisterSari2cioFieldSari2csdaselShift = 30
	RegisterSari2cioFieldSari2csdaselMask  = 0xc0000000
)

// GetSari2csdasel Selects a pad the RTC I2C SDA signal connects to. 0: use TOUCH PAD1. 1: use TOUCH PAD3.
func (r *RegisterSari2cioType) GetSari2csdasel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cioFieldSari2csdaselMask) >> RegisterSari2cioFieldSari2csdaselShift)
}

// SetSari2csdasel Selects a pad the RTC I2C SDA signal connects to. 0: use TOUCH PAD1. 1: use TOUCH PAD3.
func (r *RegisterSari2cioType) SetSari2csdasel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cioFieldSari2csdaselMask)|(uint32(value)<<RegisterSari2cioFieldSari2csdaselShift))
}

// RegisterRtciotouchctrlType Touch control register
type RegisterRtciotouchctrlType uint32

func (r *RegisterRtciotouchctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtciotouchctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtciotouchctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtciotouchctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtciotouchctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtciotouchctrlFieldIotouchbufselShift = 0
	RegisterRtciotouchctrlFieldIotouchbufselMask  = 0xf
)

func (r *RegisterRtciotouchctrlType) GetIotouchbufsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtciotouchctrlFieldIotouchbufselMask) >> RegisterRtciotouchctrlFieldIotouchbufselShift)
}

func (r *RegisterRtciotouchctrlType) SetIotouchbufsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtciotouchctrlFieldIotouchbufselMask)|(uint32(value)<<RegisterRtciotouchctrlFieldIotouchbufselShift))
}

const (
	RegisterRtciotouchctrlFieldIotouchbufmodeShift = 4
	RegisterRtciotouchctrlFieldIotouchbufmodeMask  = 0x10
)

func (r *RegisterRtciotouchctrlType) GetIotouchbufmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtciotouchctrlFieldIotouchbufmodeMask) != 0
}

func (r *RegisterRtciotouchctrlType) SetIotouchbufmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtciotouchctrlFieldIotouchbufmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtciotouchctrlFieldIotouchbufmodeMask)
	}
}

// RegisterRtciodateType Version control register
type RegisterRtciodateType uint32

func (r *RegisterRtciodateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtciodateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtciodateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtciodateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtciodateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtciodateFieldIodateShift = 0
	RegisterRtciodateFieldIodateMask  = 0xfffffff
)

// GetIodate Version control register
func (r *RegisterRtciodateType) GetIodate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtciodateFieldIodateMask) >> RegisterRtciodateFieldIodateShift)
}

// SetIodate Version control register
func (r *RegisterRtciodateType) SetIodate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtciodateFieldIodateMask)|(uint32(value)<<RegisterRtciodateFieldIodateShift))
}
