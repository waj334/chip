//go:build xtensa && lx7 && esp32s2

package systimer

import (
	"unsafe"
	"volatile"
)

var (
	Systimer = (*_systimer)(unsafe.Pointer(uintptr(0x3f423000)))
)

type _systimer struct {
	Conf         RegisterConfType
	Load         RegisterLoadType
	Loadhi       RegisterLoadhiType
	Loadlo       RegisterLoadloType
	Step         RegisterStepType
	Target0hi    RegisterTarget0hiType
	Target0lo    RegisterTarget0loType
	Target1hi    RegisterTarget1hiType
	Target1lo    RegisterTarget1loType
	Target2hi    RegisterTarget2hiType
	Target2lo    RegisterTarget2loType
	Target0conf  RegisterTarget0confType
	Target1conf  RegisterTarget1confType
	Target2conf  RegisterTarget2confType
	Unit0op      RegisterUnit0opType
	Unit0valuehi RegisterUnit0valuehiType
	Unit0valuelo RegisterUnit0valueloType
	Intena       RegisterIntenaType
	Intraw       RegisterIntrawType
	Intclr       RegisterIntclrType
	_            [172]byte
	Date         RegisterDateType
}

// RegisterConfType Configure system timer clock
type RegisterConfType uint32

func (r *RegisterConfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfFieldClkfoShift = 0
	RegisterConfFieldClkfoMask  = 0x1
)

// GetClkfo System timer clock force enable.
func (r *RegisterConfType) GetClkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldClkfoMask) != 0
}

// SetClkfo System timer clock force enable.
func (r *RegisterConfType) SetClkfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldClkfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldClkfoMask)
	}
}

const (
	RegisterConfFieldClkenShift = 31
	RegisterConfFieldClkenMask  = 0x80000000
)

// GetClken Register clock enable.
func (r *RegisterConfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldClkenMask) != 0
}

// SetClken Register clock enable.
func (r *RegisterConfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldClkenMask)
	}
}

// RegisterLoadType Load value to system timer
type RegisterLoadType uint32

func (r *RegisterLoadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLoadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLoadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLoadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLoadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLoadFieldTimerloadShift = 31
	RegisterLoadFieldTimerloadMask  = 0x80000000
)

// SetTimerload Set this bit to 1, the value stored in SYSTIMER_TIMER_LOAD_HI and in SYSTIMER_TIMER_LOAD_LO will be loaded to system timer
func (r *RegisterLoadType) SetTimerload(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLoadFieldTimerloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLoadFieldTimerloadMask)
	}
}

// RegisterLoadhiType High 32 bits to be loaded to system timer
type RegisterLoadhiType uint32

func (r *RegisterLoadhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLoadhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLoadhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLoadhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLoadhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLoadhiFieldTimerloadhiShift = 0
	RegisterLoadhiFieldTimerloadhiMask  = 0xffffffff
)

// GetTimerloadhi The value to be loaded into system timer, high 32 bits.
func (r *RegisterLoadhiType) GetTimerloadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLoadhiFieldTimerloadhiMask) >> RegisterLoadhiFieldTimerloadhiShift)
}

// SetTimerloadhi The value to be loaded into system timer, high 32 bits.
func (r *RegisterLoadhiType) SetTimerloadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLoadhiFieldTimerloadhiMask)|(uint32(value)<<RegisterLoadhiFieldTimerloadhiShift))
}

// RegisterLoadloType Low 32 bits to be loaded to system timer
type RegisterLoadloType uint32

func (r *RegisterLoadloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLoadloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLoadloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLoadloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLoadloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLoadloFieldTimerloadloShift = 0
	RegisterLoadloFieldTimerloadloMask  = 0xffffffff
)

// GetTimerloadlo The value to be loaded into system timer, low 32 bits.
func (r *RegisterLoadloType) GetTimerloadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLoadloFieldTimerloadloMask) >> RegisterLoadloFieldTimerloadloShift)
}

// SetTimerloadlo The value to be loaded into system timer, low 32 bits.
func (r *RegisterLoadloType) SetTimerloadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLoadloFieldTimerloadloMask)|(uint32(value)<<RegisterLoadloFieldTimerloadloShift))
}

// RegisterStepType System timer accumulation step
type RegisterStepType uint32

func (r *RegisterStepType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStepType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStepType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStepType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStepType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStepFieldTimerxtalstepShift = 0
	RegisterStepFieldTimerxtalstepMask  = 0x3ff
)

// GetTimerxtalstep Set system timer increment step when using XTAL_CLK.
func (r *RegisterStepType) GetTimerxtalstep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterStepFieldTimerxtalstepMask) >> RegisterStepFieldTimerxtalstepShift)
}

// SetTimerxtalstep Set system timer increment step when using XTAL_CLK.
func (r *RegisterStepType) SetTimerxtalstep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStepFieldTimerxtalstepMask)|(uint32(value)<<RegisterStepFieldTimerxtalstepShift))
}

const (
	RegisterStepFieldTimerpllstepShift = 10
	RegisterStepFieldTimerpllstepMask  = 0xffc00
)

// GetTimerpllstep Set system timer increment step when using PLL_CLK
func (r *RegisterStepType) GetTimerpllstep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterStepFieldTimerpllstepMask) >> RegisterStepFieldTimerpllstepShift)
}

// SetTimerpllstep Set system timer increment step when using PLL_CLK
func (r *RegisterStepType) SetTimerpllstep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStepFieldTimerpllstepMask)|(uint32(value)<<RegisterStepFieldTimerpllstepShift))
}

// RegisterTarget0hiType System timer target 0, high 32 bits
type RegisterTarget0hiType uint32

func (r *RegisterTarget0hiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTarget0hiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTarget0hiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTarget0hiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTarget0hiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTarget0hiFieldTimertarget0hiShift = 0
	RegisterTarget0hiFieldTimertarget0hiMask  = 0xffffffff
)

// GetTimertarget0hi System timer target 0, high 32 bits.
func (r *RegisterTarget0hiType) GetTimertarget0hi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget0hiFieldTimertarget0hiMask) >> RegisterTarget0hiFieldTimertarget0hiShift)
}

// SetTimertarget0hi System timer target 0, high 32 bits.
func (r *RegisterTarget0hiType) SetTimertarget0hi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget0hiFieldTimertarget0hiMask)|(uint32(value)<<RegisterTarget0hiFieldTimertarget0hiShift))
}

// RegisterTarget0loType System timer target 0, low 32 bits
type RegisterTarget0loType uint32

func (r *RegisterTarget0loType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTarget0loType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTarget0loType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTarget0loType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTarget0loType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTarget0loFieldTimertarget0loShift = 0
	RegisterTarget0loFieldTimertarget0loMask  = 0xffffffff
)

// GetTimertarget0lo System timer target 0, low 32 bits.
func (r *RegisterTarget0loType) GetTimertarget0lo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget0loFieldTimertarget0loMask) >> RegisterTarget0loFieldTimertarget0loShift)
}

// SetTimertarget0lo System timer target 0, low 32 bits.
func (r *RegisterTarget0loType) SetTimertarget0lo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget0loFieldTimertarget0loMask)|(uint32(value)<<RegisterTarget0loFieldTimertarget0loShift))
}

// RegisterTarget1hiType System timer target 1, high 32 bits
type RegisterTarget1hiType uint32

func (r *RegisterTarget1hiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTarget1hiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTarget1hiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTarget1hiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTarget1hiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTarget1hiFieldTimertarget1hiShift = 0
	RegisterTarget1hiFieldTimertarget1hiMask  = 0xffffffff
)

// GetTimertarget1hi System timer target 1, high 32 bits.
func (r *RegisterTarget1hiType) GetTimertarget1hi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget1hiFieldTimertarget1hiMask) >> RegisterTarget1hiFieldTimertarget1hiShift)
}

// SetTimertarget1hi System timer target 1, high 32 bits.
func (r *RegisterTarget1hiType) SetTimertarget1hi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget1hiFieldTimertarget1hiMask)|(uint32(value)<<RegisterTarget1hiFieldTimertarget1hiShift))
}

// RegisterTarget1loType System timer target 1, low 32 bits
type RegisterTarget1loType uint32

func (r *RegisterTarget1loType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTarget1loType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTarget1loType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTarget1loType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTarget1loType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTarget1loFieldTimertarget1loShift = 0
	RegisterTarget1loFieldTimertarget1loMask  = 0xffffffff
)

// GetTimertarget1lo System timer target 1, low 32 bits.
func (r *RegisterTarget1loType) GetTimertarget1lo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget1loFieldTimertarget1loMask) >> RegisterTarget1loFieldTimertarget1loShift)
}

// SetTimertarget1lo System timer target 1, low 32 bits.
func (r *RegisterTarget1loType) SetTimertarget1lo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget1loFieldTimertarget1loMask)|(uint32(value)<<RegisterTarget1loFieldTimertarget1loShift))
}

// RegisterTarget2hiType System timer target 2, high 32 bits
type RegisterTarget2hiType uint32

func (r *RegisterTarget2hiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTarget2hiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTarget2hiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTarget2hiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTarget2hiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTarget2hiFieldTimertarget2hiShift = 0
	RegisterTarget2hiFieldTimertarget2hiMask  = 0xffffffff
)

// GetTimertarget2hi System timer target 2, high 32 bits.
func (r *RegisterTarget2hiType) GetTimertarget2hi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget2hiFieldTimertarget2hiMask) >> RegisterTarget2hiFieldTimertarget2hiShift)
}

// SetTimertarget2hi System timer target 2, high 32 bits.
func (r *RegisterTarget2hiType) SetTimertarget2hi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget2hiFieldTimertarget2hiMask)|(uint32(value)<<RegisterTarget2hiFieldTimertarget2hiShift))
}

// RegisterTarget2loType System timer target 2, low 32 bits
type RegisterTarget2loType uint32

func (r *RegisterTarget2loType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTarget2loType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTarget2loType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTarget2loType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTarget2loType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTarget2loFieldTimertarget2loShift = 0
	RegisterTarget2loFieldTimertarget2loMask  = 0xffffffff
)

// GetTimertarget2lo System timer target 2, low 32 bits.
func (r *RegisterTarget2loType) GetTimertarget2lo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget2loFieldTimertarget2loMask) >> RegisterTarget2loFieldTimertarget2loShift)
}

// SetTimertarget2lo System timer target 2, low 32 bits.
func (r *RegisterTarget2loType) SetTimertarget2lo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget2loFieldTimertarget2loMask)|(uint32(value)<<RegisterTarget2loFieldTimertarget2loShift))
}

// RegisterTarget0confType Configure work mode for system timer target 0
type RegisterTarget0confType uint32

func (r *RegisterTarget0confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTarget0confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTarget0confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTarget0confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTarget0confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTarget0confFieldTarget0periodShift = 0
	RegisterTarget0confFieldTarget0periodMask  = 0x3fffffff
)

// GetTarget0period Set alarm period for system timer target 0, only valid in periodic alarms mode.
func (r *RegisterTarget0confType) GetTarget0period() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget0confFieldTarget0periodMask) >> RegisterTarget0confFieldTarget0periodShift)
}

// SetTarget0period Set alarm period for system timer target 0, only valid in periodic alarms mode.
func (r *RegisterTarget0confType) SetTarget0period(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget0confFieldTarget0periodMask)|(uint32(value)<<RegisterTarget0confFieldTarget0periodShift))
}

const (
	RegisterTarget0confFieldTarget0periodmodeShift = 30
	RegisterTarget0confFieldTarget0periodmodeMask  = 0x40000000
)

// GetTarget0periodmode Set work mode for system timer target 0. 0: work in a timedelay alarm mode; 1: work in periodic alarms mode.
func (r *RegisterTarget0confType) GetTarget0periodmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget0confFieldTarget0periodmodeMask) != 0
}

// SetTarget0periodmode Set work mode for system timer target 0. 0: work in a timedelay alarm mode; 1: work in periodic alarms mode.
func (r *RegisterTarget0confType) SetTarget0periodmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget0confFieldTarget0periodmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget0confFieldTarget0periodmodeMask)
	}
}

const (
	RegisterTarget0confFieldTarget0workenShift = 31
	RegisterTarget0confFieldTarget0workenMask  = 0x80000000
)

// GetTarget0worken System timer target 0 work enable.
func (r *RegisterTarget0confType) GetTarget0worken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget0confFieldTarget0workenMask) != 0
}

// SetTarget0worken System timer target 0 work enable.
func (r *RegisterTarget0confType) SetTarget0worken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget0confFieldTarget0workenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget0confFieldTarget0workenMask)
	}
}

// RegisterTarget1confType Configure work mode for system timer target 1
type RegisterTarget1confType uint32

func (r *RegisterTarget1confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTarget1confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTarget1confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTarget1confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTarget1confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTarget1confFieldTarget1periodShift = 0
	RegisterTarget1confFieldTarget1periodMask  = 0x3fffffff
)

// GetTarget1period Set alarm period for system timer target 1, only valid in periodic alarms mode.
func (r *RegisterTarget1confType) GetTarget1period() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget1confFieldTarget1periodMask) >> RegisterTarget1confFieldTarget1periodShift)
}

// SetTarget1period Set alarm period for system timer target 1, only valid in periodic alarms mode.
func (r *RegisterTarget1confType) SetTarget1period(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget1confFieldTarget1periodMask)|(uint32(value)<<RegisterTarget1confFieldTarget1periodShift))
}

const (
	RegisterTarget1confFieldTarget1periodmodeShift = 30
	RegisterTarget1confFieldTarget1periodmodeMask  = 0x40000000
)

// GetTarget1periodmode Set work mode for system timer target 1. 0: work in a timedelay alarm mode; 1: work in periodic alarms mode.
func (r *RegisterTarget1confType) GetTarget1periodmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget1confFieldTarget1periodmodeMask) != 0
}

// SetTarget1periodmode Set work mode for system timer target 1. 0: work in a timedelay alarm mode; 1: work in periodic alarms mode.
func (r *RegisterTarget1confType) SetTarget1periodmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget1confFieldTarget1periodmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget1confFieldTarget1periodmodeMask)
	}
}

const (
	RegisterTarget1confFieldTarget1workenShift = 31
	RegisterTarget1confFieldTarget1workenMask  = 0x80000000
)

// GetTarget1worken System timer target 1 work enable.
func (r *RegisterTarget1confType) GetTarget1worken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget1confFieldTarget1workenMask) != 0
}

// SetTarget1worken System timer target 1 work enable.
func (r *RegisterTarget1confType) SetTarget1worken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget1confFieldTarget1workenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget1confFieldTarget1workenMask)
	}
}

// RegisterTarget2confType Configure work mode for system timer target 2
type RegisterTarget2confType uint32

func (r *RegisterTarget2confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTarget2confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTarget2confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTarget2confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTarget2confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTarget2confFieldTarget2periodShift = 0
	RegisterTarget2confFieldTarget2periodMask  = 0x3fffffff
)

// GetTarget2period Set alarm period for system timer target 2, only valid in periodic alarms mode.
func (r *RegisterTarget2confType) GetTarget2period() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget2confFieldTarget2periodMask) >> RegisterTarget2confFieldTarget2periodShift)
}

// SetTarget2period Set alarm period for system timer target 2, only valid in periodic alarms mode.
func (r *RegisterTarget2confType) SetTarget2period(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget2confFieldTarget2periodMask)|(uint32(value)<<RegisterTarget2confFieldTarget2periodShift))
}

const (
	RegisterTarget2confFieldTarget2periodmodeShift = 30
	RegisterTarget2confFieldTarget2periodmodeMask  = 0x40000000
)

// GetTarget2periodmode Set work mode for system timer target 2. 0: work in a timedelay alarm mode; 1: work in periodic alarms mode.
func (r *RegisterTarget2confType) GetTarget2periodmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget2confFieldTarget2periodmodeMask) != 0
}

// SetTarget2periodmode Set work mode for system timer target 2. 0: work in a timedelay alarm mode; 1: work in periodic alarms mode.
func (r *RegisterTarget2confType) SetTarget2periodmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget2confFieldTarget2periodmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget2confFieldTarget2periodmodeMask)
	}
}

const (
	RegisterTarget2confFieldTarget2workenShift = 31
	RegisterTarget2confFieldTarget2workenMask  = 0x80000000
)

// GetTarget2worken System timer target 2 work enable.
func (r *RegisterTarget2confType) GetTarget2worken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget2confFieldTarget2workenMask) != 0
}

// SetTarget2worken System timer target 2 work enable.
func (r *RegisterTarget2confType) SetTarget2worken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget2confFieldTarget2workenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget2confFieldTarget2workenMask)
	}
}

// RegisterUnit0opType Read out system timer value
type RegisterUnit0opType uint32

func (r *RegisterUnit0opType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit0opType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnit0opType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnit0opType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnit0opType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit0opFieldTimerunit0valuevalidShift = 30
	RegisterUnit0opFieldTimerunit0valuevalidMask  = 0x40000000
)

// GetTimerunit0valuevalid Check if it is valid to read out timer value from registers. 0: Not ready to read timer value from registers; 1: Ready to read timer value from registers
func (r *RegisterUnit0opType) GetTimerunit0valuevalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUnit0opFieldTimerunit0valuevalidMask) != 0
}

const (
	RegisterUnit0opFieldTimerunit0updateShift = 31
	RegisterUnit0opFieldTimerunit0updateMask  = 0x80000000
)

// SetTimerunit0update Update system timer value to registers.
func (r *RegisterUnit0opType) SetTimerunit0update(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUnit0opFieldTimerunit0updateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUnit0opFieldTimerunit0updateMask)
	}
}

// RegisterUnit0valuehiType System timer value, high 32 bits
type RegisterUnit0valuehiType uint32

func (r *RegisterUnit0valuehiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit0valuehiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnit0valuehiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnit0valuehiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnit0valuehiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit0valuehiFieldTimervaluehiShift = 0
	RegisterUnit0valuehiFieldTimervaluehiMask  = 0xffffffff
)

// GetTimervaluehi System timer value, high 32 bits.
func (r *RegisterUnit0valuehiType) GetTimervaluehi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit0valuehiFieldTimervaluehiMask) >> RegisterUnit0valuehiFieldTimervaluehiShift)
}

// RegisterUnit0valueloType System timer value, low 32 bits
type RegisterUnit0valueloType uint32

func (r *RegisterUnit0valueloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit0valueloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnit0valueloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnit0valueloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnit0valueloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit0valueloFieldTimervalueloShift = 0
	RegisterUnit0valueloFieldTimervalueloMask  = 0xffffffff
)

// GetTimervaluelo System timer value, low 32 bits.
func (r *RegisterUnit0valueloType) GetTimervaluelo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit0valueloFieldTimervalueloMask) >> RegisterUnit0valueloFieldTimervalueloShift)
}

// RegisterIntenaType System timer interrupt enable
type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldTarget0intenaShift = 0
	RegisterIntenaFieldTarget0intenaMask  = 0x1
)

// GetTarget0intena Interrupt enable bit of system timer target 0.
func (r *RegisterIntenaType) GetTarget0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTarget0intenaMask) != 0
}

// SetTarget0intena Interrupt enable bit of system timer target 0.
func (r *RegisterIntenaType) SetTarget0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTarget0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTarget0intenaMask)
	}
}

const (
	RegisterIntenaFieldTarget1intenaShift = 1
	RegisterIntenaFieldTarget1intenaMask  = 0x2
)

// GetTarget1intena Interrupt enable bit of system timer target 1.
func (r *RegisterIntenaType) GetTarget1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTarget1intenaMask) != 0
}

// SetTarget1intena Interrupt enable bit of system timer target 1.
func (r *RegisterIntenaType) SetTarget1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTarget1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTarget1intenaMask)
	}
}

const (
	RegisterIntenaFieldTarget2intenaShift = 2
	RegisterIntenaFieldTarget2intenaMask  = 0x4
)

// GetTarget2intena Interrupt enable bit of system timer target 2.
func (r *RegisterIntenaType) GetTarget2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTarget2intenaMask) != 0
}

// SetTarget2intena Interrupt enable bit of system timer target 2.
func (r *RegisterIntenaType) SetTarget2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTarget2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTarget2intenaMask)
	}
}

// RegisterIntrawType System timer interrupt raw
type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldInt0rawShift = 0
	RegisterIntrawFieldInt0rawMask  = 0x1
)

// GetInt0raw Interrupt raw bit of system timer target 0.
func (r *RegisterIntrawType) GetInt0raw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldInt0rawMask) != 0
}

const (
	RegisterIntrawFieldInt1rawShift = 1
	RegisterIntrawFieldInt1rawMask  = 0x2
)

// GetInt1raw Interrupt raw bit of system timer target 1.
func (r *RegisterIntrawType) GetInt1raw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldInt1rawMask) != 0
}

const (
	RegisterIntrawFieldInt2rawShift = 2
	RegisterIntrawFieldInt2rawMask  = 0x4
)

// GetInt2raw Interrupt raw bit of system timer target 2.
func (r *RegisterIntrawType) GetInt2raw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldInt2rawMask) != 0
}

// RegisterIntclrType System timer interrupt clear
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldTarget0intclrShift = 0
	RegisterIntclrFieldTarget0intclrMask  = 0x1
)

// SetTarget0intclr Interrupt clear bit of system timer target 0.
func (r *RegisterIntclrType) SetTarget0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTarget0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTarget0intclrMask)
	}
}

const (
	RegisterIntclrFieldTarget1intclrShift = 1
	RegisterIntclrFieldTarget1intclrMask  = 0x2
)

// SetTarget1intclr Interrupt clear bit of system timer target 1.
func (r *RegisterIntclrType) SetTarget1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTarget1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTarget1intclrMask)
	}
}

const (
	RegisterIntclrFieldTarget2intclrShift = 2
	RegisterIntclrFieldTarget2intclrMask  = 0x4
)

// SetTarget2intclr Interrupt clear bit of system timer target 2.
func (r *RegisterIntclrType) SetTarget2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTarget2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTarget2intclrMask)
	}
}

// RegisterDateType Version control register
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
	RegisterDateFieldDateMask  = 0xffffffff
)

// GetDate Version control register
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Version control register
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
