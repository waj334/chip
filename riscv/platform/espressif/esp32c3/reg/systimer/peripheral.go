//go:build riscv && rv32 && rv32imc && esp32c3

package systimer

import (
	"unsafe"
	"volatile"
)

var (
	Systimer = (*_systimer)(unsafe.Pointer(uintptr(0x60023000)))
)

type _systimer struct {
	Conf         RegisterConfType
	Unit0op      RegisterUnit0opType
	Unit1op      RegisterUnit1opType
	Unit0loadhi  RegisterUnit0loadhiType
	Unit0loadlo  RegisterUnit0loadloType
	Unit1loadhi  RegisterUnit1loadhiType
	Unit1loadlo  RegisterUnit1loadloType
	Target0hi    RegisterTarget0hiType
	Target0lo    RegisterTarget0loType
	Target1hi    RegisterTarget1hiType
	Target1lo    RegisterTarget1loType
	Target2hi    RegisterTarget2hiType
	Target2lo    RegisterTarget2loType
	Target0conf  RegisterTarget0confType
	Target1conf  RegisterTarget1confType
	Target2conf  RegisterTarget2confType
	Unit0valuehi RegisterUnit0valuehiType
	Unit0valuelo RegisterUnit0valueloType
	Unit1valuehi RegisterUnit1valuehiType
	Unit1valuelo RegisterUnit1valueloType
	Comp0load    RegisterComp0loadType
	Comp1load    RegisterComp1loadType
	Comp2load    RegisterComp2loadType
	Unit0load    RegisterUnit0loadType
	Unit1load    RegisterUnit1loadType
	Intena       RegisterIntenaType
	Intraw       RegisterIntrawType
	Intclr       RegisterIntclrType
	Intst        RegisterIntstType
	_            [136]byte
	Date         RegisterDateType
}

// RegisterConfType SYSTIMER_CONF.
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
	RegisterConfFieldSystimerclkfoShift = 0
	RegisterConfFieldSystimerclkfoMask  = 0x1
)

// GetSystimerclkfo systimer clock force on
func (r *RegisterConfType) GetSystimerclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldSystimerclkfoMask) != 0
}

// SetSystimerclkfo systimer clock force on
func (r *RegisterConfType) SetSystimerclkfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldSystimerclkfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldSystimerclkfoMask)
	}
}

const (
	RegisterConfFieldTarget2workenShift = 22
	RegisterConfFieldTarget2workenMask  = 0x400000
)

// GetTarget2worken target2 work enable
func (r *RegisterConfType) GetTarget2worken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTarget2workenMask) != 0
}

// SetTarget2worken target2 work enable
func (r *RegisterConfType) SetTarget2worken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTarget2workenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTarget2workenMask)
	}
}

const (
	RegisterConfFieldTarget1workenShift = 23
	RegisterConfFieldTarget1workenMask  = 0x800000
)

// GetTarget1worken target1 work enable
func (r *RegisterConfType) GetTarget1worken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTarget1workenMask) != 0
}

// SetTarget1worken target1 work enable
func (r *RegisterConfType) SetTarget1worken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTarget1workenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTarget1workenMask)
	}
}

const (
	RegisterConfFieldTarget0workenShift = 24
	RegisterConfFieldTarget0workenMask  = 0x1000000
)

// GetTarget0worken target0 work enable
func (r *RegisterConfType) GetTarget0worken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTarget0workenMask) != 0
}

// SetTarget0worken target0 work enable
func (r *RegisterConfType) SetTarget0worken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTarget0workenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTarget0workenMask)
	}
}

const (
	RegisterConfFieldTimerunit1core1stallenShift = 25
	RegisterConfFieldTimerunit1core1stallenMask  = 0x2000000
)

// GetTimerunit1core1stallen If timer unit1 is stalled when core1 stalled
func (r *RegisterConfType) GetTimerunit1core1stallen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTimerunit1core1stallenMask) != 0
}

// SetTimerunit1core1stallen If timer unit1 is stalled when core1 stalled
func (r *RegisterConfType) SetTimerunit1core1stallen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTimerunit1core1stallenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTimerunit1core1stallenMask)
	}
}

const (
	RegisterConfFieldTimerunit1core0stallenShift = 26
	RegisterConfFieldTimerunit1core0stallenMask  = 0x4000000
)

// GetTimerunit1core0stallen If timer unit1 is stalled when core0 stalled
func (r *RegisterConfType) GetTimerunit1core0stallen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTimerunit1core0stallenMask) != 0
}

// SetTimerunit1core0stallen If timer unit1 is stalled when core0 stalled
func (r *RegisterConfType) SetTimerunit1core0stallen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTimerunit1core0stallenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTimerunit1core0stallenMask)
	}
}

const (
	RegisterConfFieldTimerunit0core1stallenShift = 27
	RegisterConfFieldTimerunit0core1stallenMask  = 0x8000000
)

// GetTimerunit0core1stallen If timer unit0 is stalled when core1 stalled
func (r *RegisterConfType) GetTimerunit0core1stallen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTimerunit0core1stallenMask) != 0
}

// SetTimerunit0core1stallen If timer unit0 is stalled when core1 stalled
func (r *RegisterConfType) SetTimerunit0core1stallen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTimerunit0core1stallenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTimerunit0core1stallenMask)
	}
}

const (
	RegisterConfFieldTimerunit0core0stallenShift = 28
	RegisterConfFieldTimerunit0core0stallenMask  = 0x10000000
)

// GetTimerunit0core0stallen If timer unit0 is stalled when core0 stalled
func (r *RegisterConfType) GetTimerunit0core0stallen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTimerunit0core0stallenMask) != 0
}

// SetTimerunit0core0stallen If timer unit0 is stalled when core0 stalled
func (r *RegisterConfType) SetTimerunit0core0stallen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTimerunit0core0stallenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTimerunit0core0stallenMask)
	}
}

const (
	RegisterConfFieldTimerunit1workenShift = 29
	RegisterConfFieldTimerunit1workenMask  = 0x20000000
)

// GetTimerunit1worken timer unit1 work enable
func (r *RegisterConfType) GetTimerunit1worken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTimerunit1workenMask) != 0
}

// SetTimerunit1worken timer unit1 work enable
func (r *RegisterConfType) SetTimerunit1worken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTimerunit1workenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTimerunit1workenMask)
	}
}

const (
	RegisterConfFieldTimerunit0workenShift = 30
	RegisterConfFieldTimerunit0workenMask  = 0x40000000
)

// GetTimerunit0worken timer unit0 work enable
func (r *RegisterConfType) GetTimerunit0worken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTimerunit0workenMask) != 0
}

// SetTimerunit0worken timer unit0 work enable
func (r *RegisterConfType) SetTimerunit0worken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTimerunit0workenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTimerunit0workenMask)
	}
}

const (
	RegisterConfFieldClkenShift = 31
	RegisterConfFieldClkenMask  = 0x80000000
)

// GetClken register file clk gating
func (r *RegisterConfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldClkenMask) != 0
}

// SetClken register file clk gating
func (r *RegisterConfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldClkenMask)
	}
}

// RegisterUnit0opType SYSTIMER_UNIT0_OP.
type RegisterUnit0opType uint32

func (r *RegisterUnit0opType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit0opType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterUnit0opType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterUnit0opType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterUnit0opType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit0opFieldTimerunit0valuevalidShift = 29
	RegisterUnit0opFieldTimerunit0valuevalidMask  = 0x20000000
)

// GetTimerunit0valuevalid reg_timer_unit0_value_valid
func (r *RegisterUnit0opType) GetTimerunit0valuevalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUnit0opFieldTimerunit0valuevalidMask) != 0
}

// ClearTimerunit0valuevalid reg_timer_unit0_value_valid
//
// ClearTimerunit0valuevalid clears the field, leaving the other action fields of the register as they are.
func (r *RegisterUnit0opType) ClearTimerunit0valuevalid() {
	volatile.StoreUint32((*uint32)(r), RegisterUnit0opFieldTimerunit0valuevalidMask)
}

const (
	RegisterUnit0opFieldTimerunit0updateShift = 30
	RegisterUnit0opFieldTimerunit0updateMask  = 0x40000000
)

// SetTimerunit0update update timer_unit0
//
// SetTimerunit0update sets the field, leaving the other action fields of the register as they are.
func (r *RegisterUnit0opType) SetTimerunit0update() {
	volatile.StoreUint32((*uint32)(r), RegisterUnit0opFieldTimerunit0updateMask)
}

// RegisterUnit1opType SYSTIMER_UNIT1_OP.
type RegisterUnit1opType uint32

func (r *RegisterUnit1opType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit1opType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterUnit1opType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterUnit1opType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterUnit1opType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit1opFieldTimerunit1valuevalidShift = 29
	RegisterUnit1opFieldTimerunit1valuevalidMask  = 0x20000000
)

// GetTimerunit1valuevalid timer value is sync and valid
func (r *RegisterUnit1opType) GetTimerunit1valuevalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUnit1opFieldTimerunit1valuevalidMask) != 0
}

// ClearTimerunit1valuevalid timer value is sync and valid
//
// ClearTimerunit1valuevalid clears the field, leaving the other action fields of the register as they are.
func (r *RegisterUnit1opType) ClearTimerunit1valuevalid() {
	volatile.StoreUint32((*uint32)(r), RegisterUnit1opFieldTimerunit1valuevalidMask)
}

const (
	RegisterUnit1opFieldTimerunit1updateShift = 30
	RegisterUnit1opFieldTimerunit1updateMask  = 0x40000000
)

// SetTimerunit1update update timer unit1
//
// SetTimerunit1update sets the field, leaving the other action fields of the register as they are.
func (r *RegisterUnit1opType) SetTimerunit1update() {
	volatile.StoreUint32((*uint32)(r), RegisterUnit1opFieldTimerunit1updateMask)
}

// RegisterUnit0loadhiType SYSTIMER_UNIT0_LOAD_HI.
type RegisterUnit0loadhiType uint32

func (r *RegisterUnit0loadhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit0loadhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnit0loadhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnit0loadhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnit0loadhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit0loadhiFieldTimerunit0loadhiShift = 0
	RegisterUnit0loadhiFieldTimerunit0loadhiMask  = 0xfffff
)

// GetTimerunit0loadhi timer unit0 load high 32 bit
func (r *RegisterUnit0loadhiType) GetTimerunit0loadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit0loadhiFieldTimerunit0loadhiMask) >> RegisterUnit0loadhiFieldTimerunit0loadhiShift)
}

// SetTimerunit0loadhi timer unit0 load high 32 bit
func (r *RegisterUnit0loadhiType) SetTimerunit0loadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUnit0loadhiFieldTimerunit0loadhiMask)|(uint32(value)<<RegisterUnit0loadhiFieldTimerunit0loadhiShift))
}

// RegisterUnit0loadloType SYSTIMER_UNIT0_LOAD_LO.
type RegisterUnit0loadloType uint32

func (r *RegisterUnit0loadloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit0loadloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnit0loadloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnit0loadloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnit0loadloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit0loadloFieldTimerunit0loadloShift = 0
	RegisterUnit0loadloFieldTimerunit0loadloMask  = 0xffffffff
)

// GetTimerunit0loadlo timer unit0 load low 32 bit
func (r *RegisterUnit0loadloType) GetTimerunit0loadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit0loadloFieldTimerunit0loadloMask) >> RegisterUnit0loadloFieldTimerunit0loadloShift)
}

// SetTimerunit0loadlo timer unit0 load low 32 bit
func (r *RegisterUnit0loadloType) SetTimerunit0loadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUnit0loadloFieldTimerunit0loadloMask)|(uint32(value)<<RegisterUnit0loadloFieldTimerunit0loadloShift))
}

// RegisterUnit1loadhiType SYSTIMER_UNIT1_LOAD_HI.
type RegisterUnit1loadhiType uint32

func (r *RegisterUnit1loadhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit1loadhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnit1loadhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnit1loadhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnit1loadhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit1loadhiFieldTimerunit1loadhiShift = 0
	RegisterUnit1loadhiFieldTimerunit1loadhiMask  = 0xfffff
)

// GetTimerunit1loadhi timer unit1 load high 32 bit
func (r *RegisterUnit1loadhiType) GetTimerunit1loadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit1loadhiFieldTimerunit1loadhiMask) >> RegisterUnit1loadhiFieldTimerunit1loadhiShift)
}

// SetTimerunit1loadhi timer unit1 load high 32 bit
func (r *RegisterUnit1loadhiType) SetTimerunit1loadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUnit1loadhiFieldTimerunit1loadhiMask)|(uint32(value)<<RegisterUnit1loadhiFieldTimerunit1loadhiShift))
}

// RegisterUnit1loadloType SYSTIMER_UNIT1_LOAD_LO.
type RegisterUnit1loadloType uint32

func (r *RegisterUnit1loadloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit1loadloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnit1loadloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnit1loadloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnit1loadloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit1loadloFieldTimerunit1loadloShift = 0
	RegisterUnit1loadloFieldTimerunit1loadloMask  = 0xffffffff
)

// GetTimerunit1loadlo timer unit1 load low 32 bit
func (r *RegisterUnit1loadloType) GetTimerunit1loadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit1loadloFieldTimerunit1loadloMask) >> RegisterUnit1loadloFieldTimerunit1loadloShift)
}

// SetTimerunit1loadlo timer unit1 load low 32 bit
func (r *RegisterUnit1loadloType) SetTimerunit1loadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUnit1loadloFieldTimerunit1loadloMask)|(uint32(value)<<RegisterUnit1loadloFieldTimerunit1loadloShift))
}

// RegisterTarget0hiType SYSTIMER_TARGET0_HI.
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
	RegisterTarget0hiFieldTimertarget0hiMask  = 0xfffff
)

// GetTimertarget0hi timer taget0 high 32 bit
func (r *RegisterTarget0hiType) GetTimertarget0hi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget0hiFieldTimertarget0hiMask) >> RegisterTarget0hiFieldTimertarget0hiShift)
}

// SetTimertarget0hi timer taget0 high 32 bit
func (r *RegisterTarget0hiType) SetTimertarget0hi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget0hiFieldTimertarget0hiMask)|(uint32(value)<<RegisterTarget0hiFieldTimertarget0hiShift))
}

// RegisterTarget0loType SYSTIMER_TARGET0_LO.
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

// GetTimertarget0lo timer taget0 low 32 bit
func (r *RegisterTarget0loType) GetTimertarget0lo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget0loFieldTimertarget0loMask) >> RegisterTarget0loFieldTimertarget0loShift)
}

// SetTimertarget0lo timer taget0 low 32 bit
func (r *RegisterTarget0loType) SetTimertarget0lo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget0loFieldTimertarget0loMask)|(uint32(value)<<RegisterTarget0loFieldTimertarget0loShift))
}

// RegisterTarget1hiType SYSTIMER_TARGET1_HI.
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
	RegisterTarget1hiFieldTimertarget1hiMask  = 0xfffff
)

// GetTimertarget1hi timer taget1 high 32 bit
func (r *RegisterTarget1hiType) GetTimertarget1hi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget1hiFieldTimertarget1hiMask) >> RegisterTarget1hiFieldTimertarget1hiShift)
}

// SetTimertarget1hi timer taget1 high 32 bit
func (r *RegisterTarget1hiType) SetTimertarget1hi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget1hiFieldTimertarget1hiMask)|(uint32(value)<<RegisterTarget1hiFieldTimertarget1hiShift))
}

// RegisterTarget1loType SYSTIMER_TARGET1_LO.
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

// GetTimertarget1lo timer taget1 low 32 bit
func (r *RegisterTarget1loType) GetTimertarget1lo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget1loFieldTimertarget1loMask) >> RegisterTarget1loFieldTimertarget1loShift)
}

// SetTimertarget1lo timer taget1 low 32 bit
func (r *RegisterTarget1loType) SetTimertarget1lo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget1loFieldTimertarget1loMask)|(uint32(value)<<RegisterTarget1loFieldTimertarget1loShift))
}

// RegisterTarget2hiType SYSTIMER_TARGET2_HI.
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
	RegisterTarget2hiFieldTimertarget2hiMask  = 0xfffff
)

// GetTimertarget2hi timer taget2 high 32 bit
func (r *RegisterTarget2hiType) GetTimertarget2hi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget2hiFieldTimertarget2hiMask) >> RegisterTarget2hiFieldTimertarget2hiShift)
}

// SetTimertarget2hi timer taget2 high 32 bit
func (r *RegisterTarget2hiType) SetTimertarget2hi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget2hiFieldTimertarget2hiMask)|(uint32(value)<<RegisterTarget2hiFieldTimertarget2hiShift))
}

// RegisterTarget2loType SYSTIMER_TARGET2_LO.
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

// GetTimertarget2lo timer taget2 low 32 bit
func (r *RegisterTarget2loType) GetTimertarget2lo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget2loFieldTimertarget2loMask) >> RegisterTarget2loFieldTimertarget2loShift)
}

// SetTimertarget2lo timer taget2 low 32 bit
func (r *RegisterTarget2loType) SetTimertarget2lo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget2loFieldTimertarget2loMask)|(uint32(value)<<RegisterTarget2loFieldTimertarget2loShift))
}

// RegisterTarget0confType SYSTIMER_TARGET0_CONF.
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
	RegisterTarget0confFieldTarget0periodMask  = 0x3ffffff
)

// GetTarget0period target0 period
func (r *RegisterTarget0confType) GetTarget0period() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget0confFieldTarget0periodMask) >> RegisterTarget0confFieldTarget0periodShift)
}

// SetTarget0period target0 period
func (r *RegisterTarget0confType) SetTarget0period(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget0confFieldTarget0periodMask)|(uint32(value)<<RegisterTarget0confFieldTarget0periodShift))
}

const (
	RegisterTarget0confFieldTarget0periodmodeShift = 30
	RegisterTarget0confFieldTarget0periodmodeMask  = 0x40000000
)

// GetTarget0periodmode Set target0 to period mode
func (r *RegisterTarget0confType) GetTarget0periodmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget0confFieldTarget0periodmodeMask) != 0
}

// SetTarget0periodmode Set target0 to period mode
func (r *RegisterTarget0confType) SetTarget0periodmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget0confFieldTarget0periodmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget0confFieldTarget0periodmodeMask)
	}
}

const (
	RegisterTarget0confFieldTarget0timerunitselShift = 31
	RegisterTarget0confFieldTarget0timerunitselMask  = 0x80000000
)

// GetTarget0timerunitsel select which unit to compare
func (r *RegisterTarget0confType) GetTarget0timerunitsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget0confFieldTarget0timerunitselMask) != 0
}

// SetTarget0timerunitsel select which unit to compare
func (r *RegisterTarget0confType) SetTarget0timerunitsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget0confFieldTarget0timerunitselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget0confFieldTarget0timerunitselMask)
	}
}

// RegisterTarget1confType SYSTIMER_TARGET1_CONF.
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
	RegisterTarget1confFieldTarget1periodMask  = 0x3ffffff
)

// GetTarget1period target1 period
func (r *RegisterTarget1confType) GetTarget1period() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget1confFieldTarget1periodMask) >> RegisterTarget1confFieldTarget1periodShift)
}

// SetTarget1period target1 period
func (r *RegisterTarget1confType) SetTarget1period(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget1confFieldTarget1periodMask)|(uint32(value)<<RegisterTarget1confFieldTarget1periodShift))
}

const (
	RegisterTarget1confFieldTarget1periodmodeShift = 30
	RegisterTarget1confFieldTarget1periodmodeMask  = 0x40000000
)

// GetTarget1periodmode Set target1 to period mode
func (r *RegisterTarget1confType) GetTarget1periodmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget1confFieldTarget1periodmodeMask) != 0
}

// SetTarget1periodmode Set target1 to period mode
func (r *RegisterTarget1confType) SetTarget1periodmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget1confFieldTarget1periodmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget1confFieldTarget1periodmodeMask)
	}
}

const (
	RegisterTarget1confFieldTarget1timerunitselShift = 31
	RegisterTarget1confFieldTarget1timerunitselMask  = 0x80000000
)

// GetTarget1timerunitsel select which unit to compare
func (r *RegisterTarget1confType) GetTarget1timerunitsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget1confFieldTarget1timerunitselMask) != 0
}

// SetTarget1timerunitsel select which unit to compare
func (r *RegisterTarget1confType) SetTarget1timerunitsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget1confFieldTarget1timerunitselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget1confFieldTarget1timerunitselMask)
	}
}

// RegisterTarget2confType SYSTIMER_TARGET2_CONF.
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
	RegisterTarget2confFieldTarget2periodMask  = 0x3ffffff
)

// GetTarget2period target2 period
func (r *RegisterTarget2confType) GetTarget2period() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTarget2confFieldTarget2periodMask) >> RegisterTarget2confFieldTarget2periodShift)
}

// SetTarget2period target2 period
func (r *RegisterTarget2confType) SetTarget2period(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTarget2confFieldTarget2periodMask)|(uint32(value)<<RegisterTarget2confFieldTarget2periodShift))
}

const (
	RegisterTarget2confFieldTarget2periodmodeShift = 30
	RegisterTarget2confFieldTarget2periodmodeMask  = 0x40000000
)

// GetTarget2periodmode Set target2 to period mode
func (r *RegisterTarget2confType) GetTarget2periodmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget2confFieldTarget2periodmodeMask) != 0
}

// SetTarget2periodmode Set target2 to period mode
func (r *RegisterTarget2confType) SetTarget2periodmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget2confFieldTarget2periodmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget2confFieldTarget2periodmodeMask)
	}
}

const (
	RegisterTarget2confFieldTarget2timerunitselShift = 31
	RegisterTarget2confFieldTarget2timerunitselMask  = 0x80000000
)

// GetTarget2timerunitsel select which unit to compare
func (r *RegisterTarget2confType) GetTarget2timerunitsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTarget2confFieldTarget2timerunitselMask) != 0
}

// SetTarget2timerunitsel select which unit to compare
func (r *RegisterTarget2confType) SetTarget2timerunitsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTarget2confFieldTarget2timerunitselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTarget2confFieldTarget2timerunitselMask)
	}
}

// RegisterUnit0valuehiType SYSTIMER_UNIT0_VALUE_HI.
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
	RegisterUnit0valuehiFieldTimerunit0valuehiShift = 0
	RegisterUnit0valuehiFieldTimerunit0valuehiMask  = 0xfffff
)

// GetTimerunit0valuehi timer read value high 32bit
func (r *RegisterUnit0valuehiType) GetTimerunit0valuehi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit0valuehiFieldTimerunit0valuehiMask) >> RegisterUnit0valuehiFieldTimerunit0valuehiShift)
}

// RegisterUnit0valueloType SYSTIMER_UNIT0_VALUE_LO.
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
	RegisterUnit0valueloFieldTimerunit0valueloShift = 0
	RegisterUnit0valueloFieldTimerunit0valueloMask  = 0xffffffff
)

// GetTimerunit0valuelo timer read value low 32bit
func (r *RegisterUnit0valueloType) GetTimerunit0valuelo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit0valueloFieldTimerunit0valueloMask) >> RegisterUnit0valueloFieldTimerunit0valueloShift)
}

// RegisterUnit1valuehiType SYSTIMER_UNIT1_VALUE_HI.
type RegisterUnit1valuehiType uint32

func (r *RegisterUnit1valuehiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit1valuehiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnit1valuehiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnit1valuehiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnit1valuehiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit1valuehiFieldTimerunit1valuehiShift = 0
	RegisterUnit1valuehiFieldTimerunit1valuehiMask  = 0xfffff
)

// GetTimerunit1valuehi timer read value high 32bit
func (r *RegisterUnit1valuehiType) GetTimerunit1valuehi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit1valuehiFieldTimerunit1valuehiMask) >> RegisterUnit1valuehiFieldTimerunit1valuehiShift)
}

// RegisterUnit1valueloType SYSTIMER_UNIT1_VALUE_LO.
type RegisterUnit1valueloType uint32

func (r *RegisterUnit1valueloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit1valueloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnit1valueloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnit1valueloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnit1valueloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit1valueloFieldTimerunit1valueloShift = 0
	RegisterUnit1valueloFieldTimerunit1valueloMask  = 0xffffffff
)

// GetTimerunit1valuelo timer read value low 32bit
func (r *RegisterUnit1valueloType) GetTimerunit1valuelo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUnit1valueloFieldTimerunit1valueloMask) >> RegisterUnit1valueloFieldTimerunit1valueloShift)
}

// RegisterComp0loadType SYSTIMER_COMP0_LOAD.
type RegisterComp0loadType uint32

func (r *RegisterComp0loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterComp0loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterComp0loadType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterComp0loadType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterComp0loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterComp0loadFieldTimercomp0loadShift = 0
	RegisterComp0loadFieldTimercomp0loadMask  = 0x1
)

// SetTimercomp0load timer comp0 load value
//
// SetTimercomp0load sets the field, leaving the other action fields of the register as they are.
func (r *RegisterComp0loadType) SetTimercomp0load() {
	volatile.StoreUint32((*uint32)(r), RegisterComp0loadFieldTimercomp0loadMask)
}

// RegisterComp1loadType SYSTIMER_COMP1_LOAD.
type RegisterComp1loadType uint32

func (r *RegisterComp1loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterComp1loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterComp1loadType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterComp1loadType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterComp1loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterComp1loadFieldTimercomp1loadShift = 0
	RegisterComp1loadFieldTimercomp1loadMask  = 0x1
)

// SetTimercomp1load timer comp1 load value
//
// SetTimercomp1load sets the field, leaving the other action fields of the register as they are.
func (r *RegisterComp1loadType) SetTimercomp1load() {
	volatile.StoreUint32((*uint32)(r), RegisterComp1loadFieldTimercomp1loadMask)
}

// RegisterComp2loadType SYSTIMER_COMP2_LOAD.
type RegisterComp2loadType uint32

func (r *RegisterComp2loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterComp2loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterComp2loadType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterComp2loadType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterComp2loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterComp2loadFieldTimercomp2loadShift = 0
	RegisterComp2loadFieldTimercomp2loadMask  = 0x1
)

// SetTimercomp2load timer comp2 load value
//
// SetTimercomp2load sets the field, leaving the other action fields of the register as they are.
func (r *RegisterComp2loadType) SetTimercomp2load() {
	volatile.StoreUint32((*uint32)(r), RegisterComp2loadFieldTimercomp2loadMask)
}

// RegisterUnit0loadType SYSTIMER_UNIT0_LOAD.
type RegisterUnit0loadType uint32

func (r *RegisterUnit0loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit0loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterUnit0loadType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterUnit0loadType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterUnit0loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit0loadFieldTimerunit0loadShift = 0
	RegisterUnit0loadFieldTimerunit0loadMask  = 0x1
)

// SetTimerunit0load timer unit0 load value
//
// SetTimerunit0load sets the field, leaving the other action fields of the register as they are.
func (r *RegisterUnit0loadType) SetTimerunit0load() {
	volatile.StoreUint32((*uint32)(r), RegisterUnit0loadFieldTimerunit0loadMask)
}

// RegisterUnit1loadType SYSTIMER_UNIT1_LOAD.
type RegisterUnit1loadType uint32

func (r *RegisterUnit1loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnit1loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterUnit1loadType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterUnit1loadType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterUnit1loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUnit1loadFieldTimerunit1loadShift = 0
	RegisterUnit1loadFieldTimerunit1loadMask  = 0x1
)

// SetTimerunit1load timer unit1 load value
//
// SetTimerunit1load sets the field, leaving the other action fields of the register as they are.
func (r *RegisterUnit1loadType) SetTimerunit1load() {
	volatile.StoreUint32((*uint32)(r), RegisterUnit1loadFieldTimerunit1loadMask)
}

// RegisterIntenaType SYSTIMER_INT_ENA.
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

// GetTarget0intena interupt0 enable
func (r *RegisterIntenaType) GetTarget0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTarget0intenaMask) != 0
}

// SetTarget0intena interupt0 enable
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

// GetTarget1intena interupt1 enable
func (r *RegisterIntenaType) GetTarget1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTarget1intenaMask) != 0
}

// SetTarget1intena interupt1 enable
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

// GetTarget2intena interupt2 enable
func (r *RegisterIntenaType) GetTarget2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTarget2intenaMask) != 0
}

// SetTarget2intena interupt2 enable
func (r *RegisterIntenaType) SetTarget2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTarget2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTarget2intenaMask)
	}
}

// RegisterIntrawType SYSTIMER_INT_RAW.
type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrawType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrawType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldTarget0intrawShift = 0
	RegisterIntrawFieldTarget0intrawMask  = 0x1
)

// GetTarget0intraw interupt0 raw
func (r *RegisterIntrawType) GetTarget0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTarget0intrawMask) != 0
}

// ClearTarget0intraw interupt0 raw
//
// ClearTarget0intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTarget0intraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTarget0intrawMask)
}

const (
	RegisterIntrawFieldTarget1intrawShift = 1
	RegisterIntrawFieldTarget1intrawMask  = 0x2
)

// GetTarget1intraw interupt1 raw
func (r *RegisterIntrawType) GetTarget1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTarget1intrawMask) != 0
}

// ClearTarget1intraw interupt1 raw
//
// ClearTarget1intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTarget1intraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTarget1intrawMask)
}

const (
	RegisterIntrawFieldTarget2intrawShift = 2
	RegisterIntrawFieldTarget2intrawMask  = 0x4
)

// GetTarget2intraw interupt2 raw
func (r *RegisterIntrawType) GetTarget2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTarget2intrawMask) != 0
}

// ClearTarget2intraw interupt2 raw
//
// ClearTarget2intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTarget2intraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTarget2intrawMask)
}

// RegisterIntclrType SYSTIMER_INT_CLR.
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldTarget0intclrShift = 0
	RegisterIntclrFieldTarget0intclrMask  = 0x1
)

// ClearTarget0intclr interupt0 clear
//
// ClearTarget0intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTarget0intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTarget0intclrMask)
}

const (
	RegisterIntclrFieldTarget1intclrShift = 1
	RegisterIntclrFieldTarget1intclrMask  = 0x2
)

// ClearTarget1intclr interupt1 clear
//
// ClearTarget1intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTarget1intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTarget1intclrMask)
}

const (
	RegisterIntclrFieldTarget2intclrShift = 2
	RegisterIntclrFieldTarget2intclrMask  = 0x4
)

// ClearTarget2intclr interupt2 clear
//
// ClearTarget2intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTarget2intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTarget2intclrMask)
}

// RegisterIntstType SYSTIMER_INT_ST.
type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstFieldTarget0intstShift = 0
	RegisterIntstFieldTarget0intstMask  = 0x1
)

// GetTarget0intst reg_target0_int_st
func (r *RegisterIntstType) GetTarget0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTarget0intstMask) != 0
}

const (
	RegisterIntstFieldTarget1intstShift = 1
	RegisterIntstFieldTarget1intstMask  = 0x2
)

// GetTarget1intst reg_target1_int_st
func (r *RegisterIntstType) GetTarget1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTarget1intstMask) != 0
}

const (
	RegisterIntstFieldTarget2intstShift = 2
	RegisterIntstFieldTarget2intstMask  = 0x4
)

// GetTarget2intst reg_target2_int_st
func (r *RegisterIntstType) GetTarget2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTarget2intstMask) != 0
}

// RegisterDateType SYSTIMER_DATE.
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

// GetDate reg_date
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate reg_date
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
