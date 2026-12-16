//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package adc1

import (
	"unsafe"
	"volatile"
)

var (
	Adc1 = (*_adc1)(unsafe.Pointer(uintptr(0x400c4000)))
	Adc2 = (*_adc1)(unsafe.Pointer(uintptr(0x400c8000)))

	Instances = [2]*_adc1{
		Adc1,
		Adc2,
	}
)

type _adc1 struct {
	Hc0 RegisterHc0Type
	Hc  [7]RegisterHcType
	Hs  RegisterHsType
	R0  RegisterR0Type
	R   [7]RegisterRType
	Cfg RegisterCfgType
	Gc  RegisterGcType
	Gs  RegisterGsType
	Cv  RegisterCvType
	Ofs RegisterOfsType
	Cal RegisterCalType
}

// RegisterHc0Type Control register for hardware triggers
type RegisterHc0Type uint32

func (r *RegisterHc0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHc0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHc0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHc0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHc0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHc0FieldAdchEnumType uint8

const (
	// RegisterHc0FieldAdchEnumAdch_16 External channel selection from ADC_ETC
	RegisterHc0FieldAdchEnumAdch_16 RegisterHc0FieldAdchEnumType = 0x10

	// RegisterHc0FieldAdchEnumAdch_25 VREFSH = internal channel, for ADC self-test, hard connected to VRH internally
	RegisterHc0FieldAdchEnumAdch_25 RegisterHc0FieldAdchEnumType = 0x19

	// RegisterHc0FieldAdchEnumAdch_31 Conversion Disabled. Hardware Triggers will not initiate any conversion.
	RegisterHc0FieldAdchEnumAdch_31 RegisterHc0FieldAdchEnumType = 0x1f

	RegisterHc0FieldAdchShift = 0
	RegisterHc0FieldAdchMask  = 0x1f
)

// GetAdch Input Channel Select
func (r *RegisterHc0Type) GetAdch() RegisterHc0FieldAdchEnumType {
	return RegisterHc0FieldAdchEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHc0FieldAdchMask) >> RegisterHc0FieldAdchShift)
}

// SetAdch Input Channel Select
func (r *RegisterHc0Type) SetAdch(value RegisterHc0FieldAdchEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHc0FieldAdchMask)|(uint32(value)<<RegisterHc0FieldAdchShift))
}

type RegisterHc0FieldAienEnumType bool

const (
	// RegisterHc0FieldAienEnumAien_0 Conversion complete interrupt disabled
	RegisterHc0FieldAienEnumAien_0 RegisterHc0FieldAienEnumType = false

	// RegisterHc0FieldAienEnumAien_1 Conversion complete interrupt enabled
	RegisterHc0FieldAienEnumAien_1 RegisterHc0FieldAienEnumType = true

	RegisterHc0FieldAienShift = 7
	RegisterHc0FieldAienMask  = 0x80
)

// GetAien Conversion Complete Interrupt Enable/Disable Control
func (r *RegisterHc0Type) GetAien() RegisterHc0FieldAienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHc0FieldAienMask) != 0
}

// SetAien Conversion Complete Interrupt Enable/Disable Control
func (r *RegisterHc0Type) SetAien(value RegisterHc0FieldAienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHc0FieldAienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHc0FieldAienMask)
	}
}

// RegisterHcType Control register for hardware triggers
type RegisterHcType uint32

func (r *RegisterHcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHcFieldAdchEnumType uint8

const (
	// RegisterHcFieldAdchEnumAdch_16 External channel selection from ADC_ETC
	RegisterHcFieldAdchEnumAdch_16 RegisterHcFieldAdchEnumType = 0x10

	// RegisterHcFieldAdchEnumAdch_25 VREFSH = internal channel, for ADC self-test, hard connected to VRH internally
	RegisterHcFieldAdchEnumAdch_25 RegisterHcFieldAdchEnumType = 0x19

	// RegisterHcFieldAdchEnumAdch_31 Conversion Disabled. Hardware Triggers will not initiate any conversion.
	RegisterHcFieldAdchEnumAdch_31 RegisterHcFieldAdchEnumType = 0x1f

	RegisterHcFieldAdchShift = 0
	RegisterHcFieldAdchMask  = 0x1f
)

// GetAdch Input Channel Select
func (r *RegisterHcType) GetAdch() RegisterHcFieldAdchEnumType {
	return RegisterHcFieldAdchEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHcFieldAdchMask) >> RegisterHcFieldAdchShift)
}

// SetAdch Input Channel Select
func (r *RegisterHcType) SetAdch(value RegisterHcFieldAdchEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcFieldAdchMask)|(uint32(value)<<RegisterHcFieldAdchShift))
}

type RegisterHcFieldAienEnumType bool

const (
	// RegisterHcFieldAienEnumAien_0 Conversion complete interrupt disabled
	RegisterHcFieldAienEnumAien_0 RegisterHcFieldAienEnumType = false

	// RegisterHcFieldAienEnumAien_1 Conversion complete interrupt enabled
	RegisterHcFieldAienEnumAien_1 RegisterHcFieldAienEnumType = true

	RegisterHcFieldAienShift = 7
	RegisterHcFieldAienMask  = 0x80
)

// GetAien Conversion Complete Interrupt Enable/Disable Control
func (r *RegisterHcType) GetAien() RegisterHcFieldAienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcFieldAienMask) != 0
}

// SetAien Conversion Complete Interrupt Enable/Disable Control
func (r *RegisterHcType) SetAien(value RegisterHcFieldAienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcFieldAienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcFieldAienMask)
	}
}

// RegisterHsType Status register for HW triggers
type RegisterHsType uint32

func (r *RegisterHsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsFieldCoco0Shift = 0
	RegisterHsFieldCoco0Mask  = 0x1
)

// GetCoco0 Conversion Complete Flag
func (r *RegisterHsType) GetCoco0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsFieldCoco0Mask) != 0
}

// RegisterR0Type Data result register for HW triggers
type RegisterR0Type uint32

func (r *RegisterR0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterR0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterR0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterR0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterR0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterR0FieldCdataShift = 0
	RegisterR0FieldCdataMask  = 0xfff
)

// GetCdata Data (result of an ADC conversion)
func (r *RegisterR0Type) GetCdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterR0FieldCdataMask) >> RegisterR0FieldCdataShift)
}

// RegisterRType Data result register for HW triggers
type RegisterRType uint32

func (r *RegisterRType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRFieldCdataShift = 0
	RegisterRFieldCdataMask  = 0xfff
)

// GetCdata Data (result of an ADC conversion)
func (r *RegisterRType) GetCdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRFieldCdataMask) >> RegisterRFieldCdataShift)
}

// RegisterCfgType Configuration register
type RegisterCfgType uint32

func (r *RegisterCfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCfgFieldAdiclkEnumType uint8

const (
	// RegisterCfgFieldAdiclkEnumAdiclk_0 IPG clock
	RegisterCfgFieldAdiclkEnumAdiclk_0 RegisterCfgFieldAdiclkEnumType = 0x0

	// RegisterCfgFieldAdiclkEnumAdiclk_1 IPG clock divided by 2
	RegisterCfgFieldAdiclkEnumAdiclk_1 RegisterCfgFieldAdiclkEnumType = 0x1

	// RegisterCfgFieldAdiclkEnumAdiclk_3 Asynchronous clock (ADACK)
	RegisterCfgFieldAdiclkEnumAdiclk_3 RegisterCfgFieldAdiclkEnumType = 0x3

	RegisterCfgFieldAdiclkShift = 0
	RegisterCfgFieldAdiclkMask  = 0x3
)

// GetAdiclk Input Clock Select
func (r *RegisterCfgType) GetAdiclk() RegisterCfgFieldAdiclkEnumType {
	return RegisterCfgFieldAdiclkEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldAdiclkMask) >> RegisterCfgFieldAdiclkShift)
}

// SetAdiclk Input Clock Select
func (r *RegisterCfgType) SetAdiclk(value RegisterCfgFieldAdiclkEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldAdiclkMask)|(uint32(value)<<RegisterCfgFieldAdiclkShift))
}

type RegisterCfgFieldModeEnumType uint8

const (
	// RegisterCfgFieldModeEnumMode_0 8-bit conversion
	RegisterCfgFieldModeEnumMode_0 RegisterCfgFieldModeEnumType = 0x0

	// RegisterCfgFieldModeEnumMode_1 10-bit conversion
	RegisterCfgFieldModeEnumMode_1 RegisterCfgFieldModeEnumType = 0x1

	// RegisterCfgFieldModeEnumMode_2 12-bit conversion
	RegisterCfgFieldModeEnumMode_2 RegisterCfgFieldModeEnumType = 0x2

	RegisterCfgFieldModeShift = 2
	RegisterCfgFieldModeMask  = 0xc
)

// GetMode Conversion Mode Selection
func (r *RegisterCfgType) GetMode() RegisterCfgFieldModeEnumType {
	return RegisterCfgFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldModeMask) >> RegisterCfgFieldModeShift)
}

// SetMode Conversion Mode Selection
func (r *RegisterCfgType) SetMode(value RegisterCfgFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldModeMask)|(uint32(value)<<RegisterCfgFieldModeShift))
}

type RegisterCfgFieldAdlsmpEnumType bool

const (
	// RegisterCfgFieldAdlsmpEnumAdlsmp_0 Short sample mode.
	RegisterCfgFieldAdlsmpEnumAdlsmp_0 RegisterCfgFieldAdlsmpEnumType = false

	// RegisterCfgFieldAdlsmpEnumAdlsmp_1 Long sample mode.
	RegisterCfgFieldAdlsmpEnumAdlsmp_1 RegisterCfgFieldAdlsmpEnumType = true

	RegisterCfgFieldAdlsmpShift = 4
	RegisterCfgFieldAdlsmpMask  = 0x10
)

// GetAdlsmp Long Sample Time Configuration
func (r *RegisterCfgType) GetAdlsmp() RegisterCfgFieldAdlsmpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldAdlsmpMask) != 0
}

// SetAdlsmp Long Sample Time Configuration
func (r *RegisterCfgType) SetAdlsmp(value RegisterCfgFieldAdlsmpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldAdlsmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldAdlsmpMask)
	}
}

type RegisterCfgFieldAdivEnumType uint8

const (
	// RegisterCfgFieldAdivEnumAdiv_0 Input clock
	RegisterCfgFieldAdivEnumAdiv_0 RegisterCfgFieldAdivEnumType = 0x0

	// RegisterCfgFieldAdivEnumAdiv_1 Input clock / 2
	RegisterCfgFieldAdivEnumAdiv_1 RegisterCfgFieldAdivEnumType = 0x1

	// RegisterCfgFieldAdivEnumAdiv_2 Input clock / 4
	RegisterCfgFieldAdivEnumAdiv_2 RegisterCfgFieldAdivEnumType = 0x2

	// RegisterCfgFieldAdivEnumAdiv_3 Input clock / 8
	RegisterCfgFieldAdivEnumAdiv_3 RegisterCfgFieldAdivEnumType = 0x3

	RegisterCfgFieldAdivShift = 5
	RegisterCfgFieldAdivMask  = 0x60
)

// GetAdiv Clock Divide Select
func (r *RegisterCfgType) GetAdiv() RegisterCfgFieldAdivEnumType {
	return RegisterCfgFieldAdivEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldAdivMask) >> RegisterCfgFieldAdivShift)
}

// SetAdiv Clock Divide Select
func (r *RegisterCfgType) SetAdiv(value RegisterCfgFieldAdivEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldAdivMask)|(uint32(value)<<RegisterCfgFieldAdivShift))
}

type RegisterCfgFieldAdlpcEnumType bool

const (
	// RegisterCfgFieldAdlpcEnumAdlpc_0 ADC hard block not in low power mode.
	RegisterCfgFieldAdlpcEnumAdlpc_0 RegisterCfgFieldAdlpcEnumType = false

	// RegisterCfgFieldAdlpcEnumAdlpc_1 ADC hard block in low power mode.
	RegisterCfgFieldAdlpcEnumAdlpc_1 RegisterCfgFieldAdlpcEnumType = true

	RegisterCfgFieldAdlpcShift = 7
	RegisterCfgFieldAdlpcMask  = 0x80
)

// GetAdlpc Low-Power Configuration
func (r *RegisterCfgType) GetAdlpc() RegisterCfgFieldAdlpcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldAdlpcMask) != 0
}

// SetAdlpc Low-Power Configuration
func (r *RegisterCfgType) SetAdlpc(value RegisterCfgFieldAdlpcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldAdlpcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldAdlpcMask)
	}
}

type RegisterCfgFieldAdstsEnumType uint8

const (
	// RegisterCfgFieldAdstsEnumAdsts_0 Sample period (ADC clocks) = 2 if ADLSMP=0b Sample period (ADC clocks) = 12 if ADLSMP=1b
	RegisterCfgFieldAdstsEnumAdsts_0 RegisterCfgFieldAdstsEnumType = 0x0

	// RegisterCfgFieldAdstsEnumAdsts_1 Sample period (ADC clocks) = 4 if ADLSMP=0b Sample period (ADC clocks) = 16 if ADLSMP=1b
	RegisterCfgFieldAdstsEnumAdsts_1 RegisterCfgFieldAdstsEnumType = 0x1

	// RegisterCfgFieldAdstsEnumAdsts_2 Sample period (ADC clocks) = 6 if ADLSMP=0b Sample period (ADC clocks) = 20 if ADLSMP=1b
	RegisterCfgFieldAdstsEnumAdsts_2 RegisterCfgFieldAdstsEnumType = 0x2

	// RegisterCfgFieldAdstsEnumAdsts_3 Sample period (ADC clocks) = 8 if ADLSMP=0b Sample period (ADC clocks) = 24 if ADLSMP=1b
	RegisterCfgFieldAdstsEnumAdsts_3 RegisterCfgFieldAdstsEnumType = 0x3

	RegisterCfgFieldAdstsShift = 8
	RegisterCfgFieldAdstsMask  = 0x300
)

// GetAdsts Defines the sample time duration
func (r *RegisterCfgType) GetAdsts() RegisterCfgFieldAdstsEnumType {
	return RegisterCfgFieldAdstsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldAdstsMask) >> RegisterCfgFieldAdstsShift)
}

// SetAdsts Defines the sample time duration
func (r *RegisterCfgType) SetAdsts(value RegisterCfgFieldAdstsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldAdstsMask)|(uint32(value)<<RegisterCfgFieldAdstsShift))
}

type RegisterCfgFieldAdhscEnumType bool

const (
	// RegisterCfgFieldAdhscEnumAdhsc_0 Normal conversion selected.
	RegisterCfgFieldAdhscEnumAdhsc_0 RegisterCfgFieldAdhscEnumType = false

	// RegisterCfgFieldAdhscEnumAdhsc_1 High speed conversion selected.
	RegisterCfgFieldAdhscEnumAdhsc_1 RegisterCfgFieldAdhscEnumType = true

	RegisterCfgFieldAdhscShift = 10
	RegisterCfgFieldAdhscMask  = 0x400
)

// GetAdhsc High Speed Configuration
func (r *RegisterCfgType) GetAdhsc() RegisterCfgFieldAdhscEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldAdhscMask) != 0
}

// SetAdhsc High Speed Configuration
func (r *RegisterCfgType) SetAdhsc(value RegisterCfgFieldAdhscEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldAdhscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldAdhscMask)
	}
}

type RegisterCfgFieldRefselEnumType uint8

const (
	// RegisterCfgFieldRefselEnumRefsel_0 Selects VREFH/VREFL as reference voltage.
	RegisterCfgFieldRefselEnumRefsel_0 RegisterCfgFieldRefselEnumType = 0x0

	RegisterCfgFieldRefselShift = 11
	RegisterCfgFieldRefselMask  = 0x1800
)

// GetRefsel Voltage Reference Selection
func (r *RegisterCfgType) GetRefsel() RegisterCfgFieldRefselEnumType {
	return RegisterCfgFieldRefselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldRefselMask) >> RegisterCfgFieldRefselShift)
}

// SetRefsel Voltage Reference Selection
func (r *RegisterCfgType) SetRefsel(value RegisterCfgFieldRefselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldRefselMask)|(uint32(value)<<RegisterCfgFieldRefselShift))
}

type RegisterCfgFieldAdtrgEnumType bool

const (
	// RegisterCfgFieldAdtrgEnumAdtrg_0 Software trigger selected
	RegisterCfgFieldAdtrgEnumAdtrg_0 RegisterCfgFieldAdtrgEnumType = false

	// RegisterCfgFieldAdtrgEnumAdtrg_1 Hardware trigger selected
	RegisterCfgFieldAdtrgEnumAdtrg_1 RegisterCfgFieldAdtrgEnumType = true

	RegisterCfgFieldAdtrgShift = 13
	RegisterCfgFieldAdtrgMask  = 0x2000
)

// GetAdtrg Conversion Trigger Select
func (r *RegisterCfgType) GetAdtrg() RegisterCfgFieldAdtrgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldAdtrgMask) != 0
}

// SetAdtrg Conversion Trigger Select
func (r *RegisterCfgType) SetAdtrg(value RegisterCfgFieldAdtrgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldAdtrgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldAdtrgMask)
	}
}

type RegisterCfgFieldAvgsEnumType uint8

const (
	// RegisterCfgFieldAvgsEnumAvgs_0 4 samples averaged
	RegisterCfgFieldAvgsEnumAvgs_0 RegisterCfgFieldAvgsEnumType = 0x0

	// RegisterCfgFieldAvgsEnumAvgs_1 8 samples averaged
	RegisterCfgFieldAvgsEnumAvgs_1 RegisterCfgFieldAvgsEnumType = 0x1

	// RegisterCfgFieldAvgsEnumAvgs_2 16 samples averaged
	RegisterCfgFieldAvgsEnumAvgs_2 RegisterCfgFieldAvgsEnumType = 0x2

	// RegisterCfgFieldAvgsEnumAvgs_3 32 samples averaged
	RegisterCfgFieldAvgsEnumAvgs_3 RegisterCfgFieldAvgsEnumType = 0x3

	RegisterCfgFieldAvgsShift = 14
	RegisterCfgFieldAvgsMask  = 0xc000
)

// GetAvgs Hardware Average select
func (r *RegisterCfgType) GetAvgs() RegisterCfgFieldAvgsEnumType {
	return RegisterCfgFieldAvgsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldAvgsMask) >> RegisterCfgFieldAvgsShift)
}

// SetAvgs Hardware Average select
func (r *RegisterCfgType) SetAvgs(value RegisterCfgFieldAvgsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldAvgsMask)|(uint32(value)<<RegisterCfgFieldAvgsShift))
}

type RegisterCfgFieldOvwrenEnumType bool

const (
	// RegisterCfgFieldOvwrenEnumOvwren_0 Disable the overwriting. Existing Data in Data result register will not be overwritten by subsequent converted data.
	RegisterCfgFieldOvwrenEnumOvwren_0 RegisterCfgFieldOvwrenEnumType = false

	// RegisterCfgFieldOvwrenEnumOvwren_1 Enable the overwriting.
	RegisterCfgFieldOvwrenEnumOvwren_1 RegisterCfgFieldOvwrenEnumType = true

	RegisterCfgFieldOvwrenShift = 16
	RegisterCfgFieldOvwrenMask  = 0x10000
)

// GetOvwren Data Overwrite Enable
func (r *RegisterCfgType) GetOvwren() RegisterCfgFieldOvwrenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldOvwrenMask) != 0
}

// SetOvwren Data Overwrite Enable
func (r *RegisterCfgType) SetOvwren(value RegisterCfgFieldOvwrenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldOvwrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldOvwrenMask)
	}
}

// RegisterGcType General control register
type RegisterGcType uint32

func (r *RegisterGcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGcFieldAdackenEnumType bool

const (
	// RegisterGcFieldAdackenEnumAdacken_0 Asynchronous clock output disabled; Asynchronous clock only enabled if selected by ADICLK and a conversion is active.
	RegisterGcFieldAdackenEnumAdacken_0 RegisterGcFieldAdackenEnumType = false

	// RegisterGcFieldAdackenEnumAdacken_1 Asynchronous clock and clock output enabled regardless of the state of the ADC
	RegisterGcFieldAdackenEnumAdacken_1 RegisterGcFieldAdackenEnumType = true

	RegisterGcFieldAdackenShift = 0
	RegisterGcFieldAdackenMask  = 0x1
)

// GetAdacken Asynchronous clock output enable
func (r *RegisterGcType) GetAdacken() RegisterGcFieldAdackenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcFieldAdackenMask) != 0
}

// SetAdacken Asynchronous clock output enable
func (r *RegisterGcType) SetAdacken(value RegisterGcFieldAdackenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcFieldAdackenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcFieldAdackenMask)
	}
}

type RegisterGcFieldDmaenEnumType bool

const (
	// RegisterGcFieldDmaenEnumDmaen_0 DMA disabled (default)
	RegisterGcFieldDmaenEnumDmaen_0 RegisterGcFieldDmaenEnumType = false

	// RegisterGcFieldDmaenEnumDmaen_1 DMA enabled
	RegisterGcFieldDmaenEnumDmaen_1 RegisterGcFieldDmaenEnumType = true

	RegisterGcFieldDmaenShift = 1
	RegisterGcFieldDmaenMask  = 0x2
)

// GetDmaen DMA Enable
func (r *RegisterGcType) GetDmaen() RegisterGcFieldDmaenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcFieldDmaenMask) != 0
}

// SetDmaen DMA Enable
func (r *RegisterGcType) SetDmaen(value RegisterGcFieldDmaenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcFieldDmaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcFieldDmaenMask)
	}
}

type RegisterGcFieldAcrenEnumType bool

const (
	// RegisterGcFieldAcrenEnumAcren_0 Range function disabled. Only the compare value 1 of ADC_CV register (CV1) is compared.
	RegisterGcFieldAcrenEnumAcren_0 RegisterGcFieldAcrenEnumType = false

	// RegisterGcFieldAcrenEnumAcren_1 Range function enabled. Both compare values of ADC_CV registers (CV1 and CV2) are compared.
	RegisterGcFieldAcrenEnumAcren_1 RegisterGcFieldAcrenEnumType = true

	RegisterGcFieldAcrenShift = 2
	RegisterGcFieldAcrenMask  = 0x4
)

// GetAcren Compare Function Range Enable
func (r *RegisterGcType) GetAcren() RegisterGcFieldAcrenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcFieldAcrenMask) != 0
}

// SetAcren Compare Function Range Enable
func (r *RegisterGcType) SetAcren(value RegisterGcFieldAcrenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcFieldAcrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcFieldAcrenMask)
	}
}

type RegisterGcFieldAcfgtEnumType bool

const (
	// RegisterGcFieldAcfgtEnumAcfgt_0 Configures "Less Than Threshold, Outside Range Not Inclusive and Inside Range Not Inclusive" functionality based on the values placed in the ADC_CV register.
	RegisterGcFieldAcfgtEnumAcfgt_0 RegisterGcFieldAcfgtEnumType = false

	// RegisterGcFieldAcfgtEnumAcfgt_1 Configures "Greater Than Or Equal To Threshold, Outside Range Inclusive and Inside Range Inclusive" functionality based on the values placed in the ADC_CV registers.
	RegisterGcFieldAcfgtEnumAcfgt_1 RegisterGcFieldAcfgtEnumType = true

	RegisterGcFieldAcfgtShift = 3
	RegisterGcFieldAcfgtMask  = 0x8
)

// GetAcfgt Compare Function Greater Than Enable
func (r *RegisterGcType) GetAcfgt() RegisterGcFieldAcfgtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcFieldAcfgtMask) != 0
}

// SetAcfgt Compare Function Greater Than Enable
func (r *RegisterGcType) SetAcfgt(value RegisterGcFieldAcfgtEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcFieldAcfgtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcFieldAcfgtMask)
	}
}

type RegisterGcFieldAcfeEnumType bool

const (
	// RegisterGcFieldAcfeEnumAcfe_0 Compare function disabled
	RegisterGcFieldAcfeEnumAcfe_0 RegisterGcFieldAcfeEnumType = false

	// RegisterGcFieldAcfeEnumAcfe_1 Compare function enabled
	RegisterGcFieldAcfeEnumAcfe_1 RegisterGcFieldAcfeEnumType = true

	RegisterGcFieldAcfeShift = 4
	RegisterGcFieldAcfeMask  = 0x10
)

// GetAcfe Compare Function Enable
func (r *RegisterGcType) GetAcfe() RegisterGcFieldAcfeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcFieldAcfeMask) != 0
}

// SetAcfe Compare Function Enable
func (r *RegisterGcType) SetAcfe(value RegisterGcFieldAcfeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcFieldAcfeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcFieldAcfeMask)
	}
}

type RegisterGcFieldAvgeEnumType bool

const (
	// RegisterGcFieldAvgeEnumAvge_0 Hardware average function disabled
	RegisterGcFieldAvgeEnumAvge_0 RegisterGcFieldAvgeEnumType = false

	// RegisterGcFieldAvgeEnumAvge_1 Hardware average function enabled
	RegisterGcFieldAvgeEnumAvge_1 RegisterGcFieldAvgeEnumType = true

	RegisterGcFieldAvgeShift = 5
	RegisterGcFieldAvgeMask  = 0x20
)

// GetAvge Hardware average enable
func (r *RegisterGcType) GetAvge() RegisterGcFieldAvgeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcFieldAvgeMask) != 0
}

// SetAvge Hardware average enable
func (r *RegisterGcType) SetAvge(value RegisterGcFieldAvgeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcFieldAvgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcFieldAvgeMask)
	}
}

type RegisterGcFieldAdcoEnumType bool

const (
	// RegisterGcFieldAdcoEnumAdco_0 One conversion or one set of conversions if the hardware average function is enabled (AVGE=1) after initiating a conversion.
	RegisterGcFieldAdcoEnumAdco_0 RegisterGcFieldAdcoEnumType = false

	// RegisterGcFieldAdcoEnumAdco_1 Continuous conversions or sets of conversions if the hardware average function is enabled (AVGE=1) after initiating a conversion.
	RegisterGcFieldAdcoEnumAdco_1 RegisterGcFieldAdcoEnumType = true

	RegisterGcFieldAdcoShift = 6
	RegisterGcFieldAdcoMask  = 0x40
)

// GetAdco Continuous Conversion Enable
func (r *RegisterGcType) GetAdco() RegisterGcFieldAdcoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcFieldAdcoMask) != 0
}

// SetAdco Continuous Conversion Enable
func (r *RegisterGcType) SetAdco(value RegisterGcFieldAdcoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcFieldAdcoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcFieldAdcoMask)
	}
}

const (
	RegisterGcFieldCalShift = 7
	RegisterGcFieldCalMask  = 0x80
)

// GetCal Calibration
func (r *RegisterGcType) GetCal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcFieldCalMask) != 0
}

// SetCal Calibration
func (r *RegisterGcType) SetCal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcFieldCalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcFieldCalMask)
	}
}

// RegisterGsType General status register
type RegisterGsType uint32

func (r *RegisterGsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGsType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGsType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGsFieldAdactEnumType bool

const (
	// RegisterGsFieldAdactEnumAdact_0 Conversion not in progress.
	RegisterGsFieldAdactEnumAdact_0 RegisterGsFieldAdactEnumType = false

	// RegisterGsFieldAdactEnumAdact_1 Conversion in progress.
	RegisterGsFieldAdactEnumAdact_1 RegisterGsFieldAdactEnumType = true

	RegisterGsFieldAdactShift = 0
	RegisterGsFieldAdactMask  = 0x1
)

// GetAdact Conversion Active
func (r *RegisterGsType) GetAdact() RegisterGsFieldAdactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGsFieldAdactMask) != 0
}

type RegisterGsFieldCalfEnumType bool

const (
	// RegisterGsFieldCalfEnumCalf_0 Calibration completed normally.
	RegisterGsFieldCalfEnumCalf_0 RegisterGsFieldCalfEnumType = false

	// RegisterGsFieldCalfEnumCalf_1 Calibration failed. ADC accuracy specifications are not guaranteed.
	RegisterGsFieldCalfEnumCalf_1 RegisterGsFieldCalfEnumType = true

	RegisterGsFieldCalfShift = 1
	RegisterGsFieldCalfMask  = 0x2
)

// GetCalf Calibration Failed Flag
func (r *RegisterGsType) GetCalf() RegisterGsFieldCalfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGsFieldCalfMask) != 0
}

// ClearCalf Calibration Failed Flag
//
// ClearCalf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterGsType) ClearCalf() {
	volatile.StoreUint32((*uint32)(r), RegisterGsFieldCalfMask)
}

type RegisterGsFieldAwkstEnumType bool

const (
	// RegisterGsFieldAwkstEnumAwkst_0 No asynchronous interrupt.
	RegisterGsFieldAwkstEnumAwkst_0 RegisterGsFieldAwkstEnumType = false

	// RegisterGsFieldAwkstEnumAwkst_1 Asynchronous wake up interrupt occurred in stop mode.
	RegisterGsFieldAwkstEnumAwkst_1 RegisterGsFieldAwkstEnumType = true

	RegisterGsFieldAwkstShift = 2
	RegisterGsFieldAwkstMask  = 0x4
)

// GetAwkst Asynchronous wakeup interrupt status
func (r *RegisterGsType) GetAwkst() RegisterGsFieldAwkstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGsFieldAwkstMask) != 0
}

// ClearAwkst Asynchronous wakeup interrupt status
//
// ClearAwkst clears the field, leaving the other action fields of the register as they are.
func (r *RegisterGsType) ClearAwkst() {
	volatile.StoreUint32((*uint32)(r), RegisterGsFieldAwkstMask)
}

// RegisterCvType Compare value register
type RegisterCvType uint32

func (r *RegisterCvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCvFieldCv1Shift = 0
	RegisterCvFieldCv1Mask  = 0xfff
)

// GetCv1 Compare Value 1
func (r *RegisterCvType) GetCv1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCvFieldCv1Mask) >> RegisterCvFieldCv1Shift)
}

// SetCv1 Compare Value 1
func (r *RegisterCvType) SetCv1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvFieldCv1Mask)|(uint32(value)<<RegisterCvFieldCv1Shift))
}

const (
	RegisterCvFieldCv2Shift = 16
	RegisterCvFieldCv2Mask  = 0xfff0000
)

// GetCv2 Compare Value 2
func (r *RegisterCvType) GetCv2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCvFieldCv2Mask) >> RegisterCvFieldCv2Shift)
}

// SetCv2 Compare Value 2
func (r *RegisterCvType) SetCv2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvFieldCv2Mask)|(uint32(value)<<RegisterCvFieldCv2Shift))
}

// RegisterOfsType Offset correction value register
type RegisterOfsType uint32

func (r *RegisterOfsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOfsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOfsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOfsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOfsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOfsFieldOfsShift = 0
	RegisterOfsFieldOfsMask  = 0xfff
)

// GetOfs Offset value
func (r *RegisterOfsType) GetOfs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOfsFieldOfsMask) >> RegisterOfsFieldOfsShift)
}

// SetOfs Offset value
func (r *RegisterOfsType) SetOfs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOfsFieldOfsMask)|(uint32(value)<<RegisterOfsFieldOfsShift))
}

type RegisterOfsFieldSignEnumType bool

const (
	// RegisterOfsFieldSignEnumSign_0 The offset value is added with the raw result
	RegisterOfsFieldSignEnumSign_0 RegisterOfsFieldSignEnumType = false

	// RegisterOfsFieldSignEnumSign_1 The offset value is subtracted from the raw converted value
	RegisterOfsFieldSignEnumSign_1 RegisterOfsFieldSignEnumType = true

	RegisterOfsFieldSignShift = 12
	RegisterOfsFieldSignMask  = 0x1000
)

// GetSign Sign bit
func (r *RegisterOfsType) GetSign() RegisterOfsFieldSignEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOfsFieldSignMask) != 0
}

// SetSign Sign bit
func (r *RegisterOfsType) SetSign(value RegisterOfsFieldSignEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOfsFieldSignMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOfsFieldSignMask)
	}
}

// RegisterCalType Calibration value register
type RegisterCalType uint32

func (r *RegisterCalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCalFieldCalcodeShift = 0
	RegisterCalFieldCalcodeMask  = 0xf
)

// GetCalcode Calibration Result Value
func (r *RegisterCalType) GetCalcode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCalFieldCalcodeMask) >> RegisterCalFieldCalcodeShift)
}

// SetCalcode Calibration Result Value
func (r *RegisterCalType) SetCalcode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCalFieldCalcodeMask)|(uint32(value)<<RegisterCalFieldCalcodeShift))
}
