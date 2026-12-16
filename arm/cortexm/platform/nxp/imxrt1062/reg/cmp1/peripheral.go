//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package cmp1

import (
	"unsafe"
	"volatile"
)

var (
	Cmp1 = (*_cmp1)(unsafe.Pointer(uintptr(0x40094000)))
	Cmp2 = (*_cmp1)(unsafe.Pointer(uintptr(0x40094008)))
	Cmp3 = (*_cmp1)(unsafe.Pointer(uintptr(0x40094010)))
	Cmp4 = (*_cmp1)(unsafe.Pointer(uintptr(0x40094018)))
)

type _cmp1 struct {
	Cr0   RegisterCr0Type
	Cr1   RegisterCr1Type
	Fpr   RegisterFprType
	Scr   RegisterScrType
	Daccr RegisterDaccrType
	Muxcr RegisterMuxcrType
}

// RegisterCr0Type CMP Control Register 0
type RegisterCr0Type uint8

func (r *RegisterCr0Type) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCr0Type) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCr0Type) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCr0Type) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCr0Type) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterCr0FieldHystctrEnumType uint8

const (
	// RegisterCr0FieldHystctrEnumHystctr_0 Level 0
	RegisterCr0FieldHystctrEnumHystctr_0 RegisterCr0FieldHystctrEnumType = 0x0

	// RegisterCr0FieldHystctrEnumHystctr_1 Level 1
	RegisterCr0FieldHystctrEnumHystctr_1 RegisterCr0FieldHystctrEnumType = 0x1

	// RegisterCr0FieldHystctrEnumHystctr_2 Level 2
	RegisterCr0FieldHystctrEnumHystctr_2 RegisterCr0FieldHystctrEnumType = 0x2

	// RegisterCr0FieldHystctrEnumHystctr_3 Level 3
	RegisterCr0FieldHystctrEnumHystctr_3 RegisterCr0FieldHystctrEnumType = 0x3

	RegisterCr0FieldHystctrShift = 0
	RegisterCr0FieldHystctrMask  = 0x3
)

// GetHystctr Comparator hard block hysteresis control
func (r *RegisterCr0Type) GetHystctr() RegisterCr0FieldHystctrEnumType {
	return RegisterCr0FieldHystctrEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCr0FieldHystctrMask) >> RegisterCr0FieldHystctrShift)
}

// SetHystctr Comparator hard block hysteresis control
func (r *RegisterCr0Type) SetHystctr(value RegisterCr0FieldHystctrEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCr0FieldHystctrMask)|(uint8(value)<<RegisterCr0FieldHystctrShift))
}

type RegisterCr0FieldFilter_cntEnumType uint8

const (
	// RegisterCr0FieldFiltercntEnumFilter_cnt_0 Filter is disabled. If SE = 1, then COUT is a logic 0. This is not a legal state, and is not recommended. If SE = 0, COUT = COUTA.
	RegisterCr0FieldFiltercntEnumFilter_cnt_0 RegisterCr0FieldFilter_cntEnumType = 0x0

	// RegisterCr0FieldFiltercntEnumFilter_cnt_1 One sample must agree. The comparator output is simply sampled.
	RegisterCr0FieldFiltercntEnumFilter_cnt_1 RegisterCr0FieldFilter_cntEnumType = 0x1

	// RegisterCr0FieldFiltercntEnumFilter_cnt_2 2 consecutive samples must agree.
	RegisterCr0FieldFiltercntEnumFilter_cnt_2 RegisterCr0FieldFilter_cntEnumType = 0x2

	// RegisterCr0FieldFiltercntEnumFilter_cnt_3 3 consecutive samples must agree.
	RegisterCr0FieldFiltercntEnumFilter_cnt_3 RegisterCr0FieldFilter_cntEnumType = 0x3

	// RegisterCr0FieldFiltercntEnumFilter_cnt_4 4 consecutive samples must agree.
	RegisterCr0FieldFiltercntEnumFilter_cnt_4 RegisterCr0FieldFilter_cntEnumType = 0x4

	// RegisterCr0FieldFiltercntEnumFilter_cnt_5 5 consecutive samples must agree.
	RegisterCr0FieldFiltercntEnumFilter_cnt_5 RegisterCr0FieldFilter_cntEnumType = 0x5

	// RegisterCr0FieldFiltercntEnumFilter_cnt_6 6 consecutive samples must agree.
	RegisterCr0FieldFiltercntEnumFilter_cnt_6 RegisterCr0FieldFilter_cntEnumType = 0x6

	// RegisterCr0FieldFiltercntEnumFilter_cnt_7 7 consecutive samples must agree.
	RegisterCr0FieldFiltercntEnumFilter_cnt_7 RegisterCr0FieldFilter_cntEnumType = 0x7

	RegisterCr0FieldFiltercntShift = 4
	RegisterCr0FieldFiltercntMask  = 0x70
)

// GetFiltercnt Filter Sample Count
func (r *RegisterCr0Type) GetFiltercnt() RegisterCr0FieldFilter_cntEnumType {
	return RegisterCr0FieldFilter_cntEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCr0FieldFiltercntMask) >> RegisterCr0FieldFiltercntShift)
}

// SetFiltercnt Filter Sample Count
func (r *RegisterCr0Type) SetFiltercnt(value RegisterCr0FieldFilter_cntEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCr0FieldFiltercntMask)|(uint8(value)<<RegisterCr0FieldFiltercntShift))
}

// RegisterCr1Type CMP Control Register 1
type RegisterCr1Type uint8

func (r *RegisterCr1Type) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCr1Type) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCr1Type) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCr1Type) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCr1Type) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterCr1FieldEnEnumType bool

const (
	// RegisterCr1FieldEnEnumEn_0 Analog Comparator is disabled.
	RegisterCr1FieldEnEnumEn_0 RegisterCr1FieldEnEnumType = false

	// RegisterCr1FieldEnEnumEn_1 Analog Comparator is enabled.
	RegisterCr1FieldEnEnumEn_1 RegisterCr1FieldEnEnumType = true

	RegisterCr1FieldEnShift = 0
	RegisterCr1FieldEnMask  = 0x1
)

// GetEn Comparator Module Enable
func (r *RegisterCr1Type) GetEn() RegisterCr1FieldEnEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCr1FieldEnMask) != 0
}

// SetEn Comparator Module Enable
func (r *RegisterCr1Type) SetEn(value RegisterCr1FieldEnEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCr1FieldEnMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCr1FieldEnMask)
	}
}

type RegisterCr1FieldOpeEnumType bool

const (
	// RegisterCr1FieldOpeEnumOpe_0 CMPO is not available on the associated CMPO output pin. If the comparator does not own the pin, this field has no effect.
	RegisterCr1FieldOpeEnumOpe_0 RegisterCr1FieldOpeEnumType = false

	// RegisterCr1FieldOpeEnumOpe_1 CMPO is available on the associated CMPO output pin. The comparator output (CMPO) is driven out on the associated CMPO output pin if the comparator owns the pin. If the comparator does not own the field, this bit has no effect.
	RegisterCr1FieldOpeEnumOpe_1 RegisterCr1FieldOpeEnumType = true

	RegisterCr1FieldOpeShift = 1
	RegisterCr1FieldOpeMask  = 0x2
)

// GetOpe Comparator Output Pin Enable
func (r *RegisterCr1Type) GetOpe() RegisterCr1FieldOpeEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCr1FieldOpeMask) != 0
}

// SetOpe Comparator Output Pin Enable
func (r *RegisterCr1Type) SetOpe(value RegisterCr1FieldOpeEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCr1FieldOpeMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCr1FieldOpeMask)
	}
}

type RegisterCr1FieldCosEnumType bool

const (
	// RegisterCr1FieldCosEnumCos_0 Set the filtered comparator output (CMPO) to equal COUT.
	RegisterCr1FieldCosEnumCos_0 RegisterCr1FieldCosEnumType = false

	// RegisterCr1FieldCosEnumCos_1 Set the unfiltered comparator output (CMPO) to equal COUTA.
	RegisterCr1FieldCosEnumCos_1 RegisterCr1FieldCosEnumType = true

	RegisterCr1FieldCosShift = 2
	RegisterCr1FieldCosMask  = 0x4
)

// GetCos Comparator Output Select
func (r *RegisterCr1Type) GetCos() RegisterCr1FieldCosEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCr1FieldCosMask) != 0
}

// SetCos Comparator Output Select
func (r *RegisterCr1Type) SetCos(value RegisterCr1FieldCosEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCr1FieldCosMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCr1FieldCosMask)
	}
}

type RegisterCr1FieldInvEnumType bool

const (
	// RegisterCr1FieldInvEnumInv_0 Does not invert the comparator output.
	RegisterCr1FieldInvEnumInv_0 RegisterCr1FieldInvEnumType = false

	// RegisterCr1FieldInvEnumInv_1 Inverts the comparator output.
	RegisterCr1FieldInvEnumInv_1 RegisterCr1FieldInvEnumType = true

	RegisterCr1FieldInvShift = 3
	RegisterCr1FieldInvMask  = 0x8
)

// GetInv Comparator INVERT
func (r *RegisterCr1Type) GetInv() RegisterCr1FieldInvEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCr1FieldInvMask) != 0
}

// SetInv Comparator INVERT
func (r *RegisterCr1Type) SetInv(value RegisterCr1FieldInvEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCr1FieldInvMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCr1FieldInvMask)
	}
}

type RegisterCr1FieldPmodeEnumType bool

const (
	// RegisterCr1FieldPmodeEnumPmode_0 Low-Speed (LS) Comparison mode selected. In this mode, CMP has slower output propagation delay and lower current consumption.
	RegisterCr1FieldPmodeEnumPmode_0 RegisterCr1FieldPmodeEnumType = false

	// RegisterCr1FieldPmodeEnumPmode_1 High-Speed (HS) Comparison mode selected. In this mode, CMP has faster output propagation delay and higher current consumption.
	RegisterCr1FieldPmodeEnumPmode_1 RegisterCr1FieldPmodeEnumType = true

	RegisterCr1FieldPmodeShift = 4
	RegisterCr1FieldPmodeMask  = 0x10
)

// GetPmode Power Mode Select
func (r *RegisterCr1Type) GetPmode() RegisterCr1FieldPmodeEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCr1FieldPmodeMask) != 0
}

// SetPmode Power Mode Select
func (r *RegisterCr1Type) SetPmode(value RegisterCr1FieldPmodeEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCr1FieldPmodeMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCr1FieldPmodeMask)
	}
}

type RegisterCr1FieldWeEnumType bool

const (
	// RegisterCr1FieldWeEnumWe_0 Windowing mode is not selected.
	RegisterCr1FieldWeEnumWe_0 RegisterCr1FieldWeEnumType = false

	// RegisterCr1FieldWeEnumWe_1 Windowing mode is selected.
	RegisterCr1FieldWeEnumWe_1 RegisterCr1FieldWeEnumType = true

	RegisterCr1FieldWeShift = 6
	RegisterCr1FieldWeMask  = 0x40
)

// GetWe Windowing Enable
func (r *RegisterCr1Type) GetWe() RegisterCr1FieldWeEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCr1FieldWeMask) != 0
}

// SetWe Windowing Enable
func (r *RegisterCr1Type) SetWe(value RegisterCr1FieldWeEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCr1FieldWeMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCr1FieldWeMask)
	}
}

type RegisterCr1FieldSeEnumType bool

const (
	// RegisterCr1FieldSeEnumSe_0 Sampling mode is not selected.
	RegisterCr1FieldSeEnumSe_0 RegisterCr1FieldSeEnumType = false

	// RegisterCr1FieldSeEnumSe_1 Sampling mode is selected.
	RegisterCr1FieldSeEnumSe_1 RegisterCr1FieldSeEnumType = true

	RegisterCr1FieldSeShift = 7
	RegisterCr1FieldSeMask  = 0x80
)

// GetSe Sample Enable
func (r *RegisterCr1Type) GetSe() RegisterCr1FieldSeEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCr1FieldSeMask) != 0
}

// SetSe Sample Enable
func (r *RegisterCr1Type) SetSe(value RegisterCr1FieldSeEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCr1FieldSeMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCr1FieldSeMask)
	}
}

// RegisterFprType CMP Filter Period Register
type RegisterFprType uint8

func (r *RegisterFprType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterFprType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterFprType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterFprType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterFprType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterFprFieldFiltperShift = 0
	RegisterFprFieldFiltperMask  = 0xff
)

// GetFiltper Filter Sample Period
func (r *RegisterFprType) GetFiltper() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterFprFieldFiltperMask) >> RegisterFprFieldFiltperShift)
}

// SetFiltper Filter Sample Period
func (r *RegisterFprType) SetFiltper(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterFprFieldFiltperMask)|(uint8(value)<<RegisterFprFieldFiltperShift))
}

// RegisterScrType CMP Status and Control Register
type RegisterScrType uint8

func (r *RegisterScrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterScrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterScrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x58)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterScrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x58)&^mask)
}

func (r *RegisterScrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterScrFieldCoutShift = 0
	RegisterScrFieldCoutMask  = 0x1
)

// GetCout Analog Comparator Output
func (r *RegisterScrType) GetCout() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterScrFieldCoutMask) != 0
}

type RegisterScrFieldCffEnumType bool

const (
	// RegisterScrFieldCffEnumCff_0 Falling-edge on COUT has not been detected.
	RegisterScrFieldCffEnumCff_0 RegisterScrFieldCffEnumType = false

	// RegisterScrFieldCffEnumCff_1 Falling-edge on COUT has occurred.
	RegisterScrFieldCffEnumCff_1 RegisterScrFieldCffEnumType = true

	RegisterScrFieldCffShift = 1
	RegisterScrFieldCffMask  = 0x2
)

// GetCff Analog Comparator Flag Falling
func (r *RegisterScrType) GetCff() RegisterScrFieldCffEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterScrFieldCffMask) != 0
}

// ClearCff Analog Comparator Flag Falling
//
// ClearCff clears the field, leaving the other action fields of the register as they are.
func (r *RegisterScrType) ClearCff() {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x58)|RegisterScrFieldCffMask)
}

type RegisterScrFieldCfrEnumType bool

const (
	// RegisterScrFieldCfrEnumCfr_0 Rising-edge on COUT has not been detected.
	RegisterScrFieldCfrEnumCfr_0 RegisterScrFieldCfrEnumType = false

	// RegisterScrFieldCfrEnumCfr_1 Rising-edge on COUT has occurred.
	RegisterScrFieldCfrEnumCfr_1 RegisterScrFieldCfrEnumType = true

	RegisterScrFieldCfrShift = 2
	RegisterScrFieldCfrMask  = 0x4
)

// GetCfr Analog Comparator Flag Rising
func (r *RegisterScrType) GetCfr() RegisterScrFieldCfrEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterScrFieldCfrMask) != 0
}

// ClearCfr Analog Comparator Flag Rising
//
// ClearCfr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterScrType) ClearCfr() {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x58)|RegisterScrFieldCfrMask)
}

type RegisterScrFieldIefEnumType bool

const (
	// RegisterScrFieldIefEnumIef_0 Interrupt is disabled.
	RegisterScrFieldIefEnumIef_0 RegisterScrFieldIefEnumType = false

	// RegisterScrFieldIefEnumIef_1 Interrupt is enabled.
	RegisterScrFieldIefEnumIef_1 RegisterScrFieldIefEnumType = true

	RegisterScrFieldIefShift = 3
	RegisterScrFieldIefMask  = 0x8
)

// GetIef Comparator Interrupt Enable Falling
func (r *RegisterScrType) GetIef() RegisterScrFieldIefEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterScrFieldIefMask) != 0
}

// SetIef Comparator Interrupt Enable Falling
func (r *RegisterScrType) SetIef(value RegisterScrFieldIefEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x50)|RegisterScrFieldIefMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x50)&^RegisterScrFieldIefMask)
	}
}

type RegisterScrFieldIerEnumType bool

const (
	// RegisterScrFieldIerEnumIer_0 Interrupt is disabled.
	RegisterScrFieldIerEnumIer_0 RegisterScrFieldIerEnumType = false

	// RegisterScrFieldIerEnumIer_1 Interrupt is enabled.
	RegisterScrFieldIerEnumIer_1 RegisterScrFieldIerEnumType = true

	RegisterScrFieldIerShift = 4
	RegisterScrFieldIerMask  = 0x10
)

// GetIer Comparator Interrupt Enable Rising
func (r *RegisterScrType) GetIer() RegisterScrFieldIerEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterScrFieldIerMask) != 0
}

// SetIer Comparator Interrupt Enable Rising
func (r *RegisterScrType) SetIer(value RegisterScrFieldIerEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x48)|RegisterScrFieldIerMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x48)&^RegisterScrFieldIerMask)
	}
}

type RegisterScrFieldDmaenEnumType bool

const (
	// RegisterScrFieldDmaenEnumDmaen_0 DMA is disabled.
	RegisterScrFieldDmaenEnumDmaen_0 RegisterScrFieldDmaenEnumType = false

	// RegisterScrFieldDmaenEnumDmaen_1 DMA is enabled.
	RegisterScrFieldDmaenEnumDmaen_1 RegisterScrFieldDmaenEnumType = true

	RegisterScrFieldDmaenShift = 6
	RegisterScrFieldDmaenMask  = 0x40
)

// GetDmaen DMA Enable Control
func (r *RegisterScrType) GetDmaen() RegisterScrFieldDmaenEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterScrFieldDmaenMask) != 0
}

// SetDmaen DMA Enable Control
func (r *RegisterScrType) SetDmaen(value RegisterScrFieldDmaenEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x18)|RegisterScrFieldDmaenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x18)&^RegisterScrFieldDmaenMask)
	}
}

// RegisterDaccrType DAC Control Register
type RegisterDaccrType uint8

func (r *RegisterDaccrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDaccrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDaccrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDaccrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDaccrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDaccrFieldVoselShift = 0
	RegisterDaccrFieldVoselMask  = 0x3f
)

// GetVosel DAC Output Voltage Select
func (r *RegisterDaccrType) GetVosel() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterDaccrFieldVoselMask) >> RegisterDaccrFieldVoselShift)
}

// SetVosel DAC Output Voltage Select
func (r *RegisterDaccrType) SetVosel(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterDaccrFieldVoselMask)|(uint8(value)<<RegisterDaccrFieldVoselShift))
}

type RegisterDaccrFieldVrselEnumType bool

const (
	// RegisterDaccrFieldVrselEnumVrsel_0 Vin1 is selected as resistor ladder network supply reference.
	RegisterDaccrFieldVrselEnumVrsel_0 RegisterDaccrFieldVrselEnumType = false

	// RegisterDaccrFieldVrselEnumVrsel_1 Vin2 is selected as resistor ladder network supply reference.
	RegisterDaccrFieldVrselEnumVrsel_1 RegisterDaccrFieldVrselEnumType = true

	RegisterDaccrFieldVrselShift = 6
	RegisterDaccrFieldVrselMask  = 0x40
)

// GetVrsel Supply Voltage Reference Source Select
func (r *RegisterDaccrType) GetVrsel() RegisterDaccrFieldVrselEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDaccrFieldVrselMask) != 0
}

// SetVrsel Supply Voltage Reference Source Select
func (r *RegisterDaccrType) SetVrsel(value RegisterDaccrFieldVrselEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDaccrFieldVrselMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDaccrFieldVrselMask)
	}
}

type RegisterDaccrFieldDacenEnumType bool

const (
	// RegisterDaccrFieldDacenEnumDacen_0 DAC is disabled.
	RegisterDaccrFieldDacenEnumDacen_0 RegisterDaccrFieldDacenEnumType = false

	// RegisterDaccrFieldDacenEnumDacen_1 DAC is enabled.
	RegisterDaccrFieldDacenEnumDacen_1 RegisterDaccrFieldDacenEnumType = true

	RegisterDaccrFieldDacenShift = 7
	RegisterDaccrFieldDacenMask  = 0x80
)

// GetDacen DAC Enable
func (r *RegisterDaccrType) GetDacen() RegisterDaccrFieldDacenEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDaccrFieldDacenMask) != 0
}

// SetDacen DAC Enable
func (r *RegisterDaccrType) SetDacen(value RegisterDaccrFieldDacenEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDaccrFieldDacenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDaccrFieldDacenMask)
	}
}

// RegisterMuxcrType MUX Control Register
type RegisterMuxcrType uint8

func (r *RegisterMuxcrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterMuxcrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterMuxcrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterMuxcrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterMuxcrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterMuxcrFieldMselEnumType uint8

const (
	// RegisterMuxcrFieldMselEnumMsel_0 IN0
	RegisterMuxcrFieldMselEnumMsel_0 RegisterMuxcrFieldMselEnumType = 0x0

	// RegisterMuxcrFieldMselEnumMsel_1 IN1
	RegisterMuxcrFieldMselEnumMsel_1 RegisterMuxcrFieldMselEnumType = 0x1

	// RegisterMuxcrFieldMselEnumMsel_2 IN2
	RegisterMuxcrFieldMselEnumMsel_2 RegisterMuxcrFieldMselEnumType = 0x2

	// RegisterMuxcrFieldMselEnumMsel_3 IN3
	RegisterMuxcrFieldMselEnumMsel_3 RegisterMuxcrFieldMselEnumType = 0x3

	// RegisterMuxcrFieldMselEnumMsel_4 IN4
	RegisterMuxcrFieldMselEnumMsel_4 RegisterMuxcrFieldMselEnumType = 0x4

	// RegisterMuxcrFieldMselEnumMsel_5 IN5
	RegisterMuxcrFieldMselEnumMsel_5 RegisterMuxcrFieldMselEnumType = 0x5

	// RegisterMuxcrFieldMselEnumMsel_6 IN6
	RegisterMuxcrFieldMselEnumMsel_6 RegisterMuxcrFieldMselEnumType = 0x6

	// RegisterMuxcrFieldMselEnumMsel_7 IN7
	RegisterMuxcrFieldMselEnumMsel_7 RegisterMuxcrFieldMselEnumType = 0x7

	RegisterMuxcrFieldMselShift = 0
	RegisterMuxcrFieldMselMask  = 0x7
)

// GetMsel Minus Input Mux Control
func (r *RegisterMuxcrType) GetMsel() RegisterMuxcrFieldMselEnumType {
	return RegisterMuxcrFieldMselEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterMuxcrFieldMselMask) >> RegisterMuxcrFieldMselShift)
}

// SetMsel Minus Input Mux Control
func (r *RegisterMuxcrType) SetMsel(value RegisterMuxcrFieldMselEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterMuxcrFieldMselMask)|(uint8(value)<<RegisterMuxcrFieldMselShift))
}

type RegisterMuxcrFieldPselEnumType uint8

const (
	// RegisterMuxcrFieldPselEnumPsel_0 IN0
	RegisterMuxcrFieldPselEnumPsel_0 RegisterMuxcrFieldPselEnumType = 0x0

	// RegisterMuxcrFieldPselEnumPsel_1 IN1
	RegisterMuxcrFieldPselEnumPsel_1 RegisterMuxcrFieldPselEnumType = 0x1

	// RegisterMuxcrFieldPselEnumPsel_2 IN2
	RegisterMuxcrFieldPselEnumPsel_2 RegisterMuxcrFieldPselEnumType = 0x2

	// RegisterMuxcrFieldPselEnumPsel_3 IN3
	RegisterMuxcrFieldPselEnumPsel_3 RegisterMuxcrFieldPselEnumType = 0x3

	// RegisterMuxcrFieldPselEnumPsel_4 IN4
	RegisterMuxcrFieldPselEnumPsel_4 RegisterMuxcrFieldPselEnumType = 0x4

	// RegisterMuxcrFieldPselEnumPsel_5 IN5
	RegisterMuxcrFieldPselEnumPsel_5 RegisterMuxcrFieldPselEnumType = 0x5

	// RegisterMuxcrFieldPselEnumPsel_6 IN6
	RegisterMuxcrFieldPselEnumPsel_6 RegisterMuxcrFieldPselEnumType = 0x6

	// RegisterMuxcrFieldPselEnumPsel_7 IN7
	RegisterMuxcrFieldPselEnumPsel_7 RegisterMuxcrFieldPselEnumType = 0x7

	RegisterMuxcrFieldPselShift = 3
	RegisterMuxcrFieldPselMask  = 0x38
)

// GetPsel Plus Input Mux Control
func (r *RegisterMuxcrType) GetPsel() RegisterMuxcrFieldPselEnumType {
	return RegisterMuxcrFieldPselEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterMuxcrFieldPselMask) >> RegisterMuxcrFieldPselShift)
}

// SetPsel Plus Input Mux Control
func (r *RegisterMuxcrType) SetPsel(value RegisterMuxcrFieldPselEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterMuxcrFieldPselMask)|(uint8(value)<<RegisterMuxcrFieldPselShift))
}
