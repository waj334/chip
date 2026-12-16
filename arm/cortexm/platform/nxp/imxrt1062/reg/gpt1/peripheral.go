//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package gpt1

import (
	"unsafe"
	"volatile"
)

var (
	Gpt1 = (*_gpt1)(unsafe.Pointer(uintptr(0x401ec000)))
	Gpt2 = (*_gpt1)(unsafe.Pointer(uintptr(0x401f0000)))

	Instances = [2]*_gpt1{
		Gpt1,
		Gpt2,
	}
)

type _gpt1 struct {
	Cr   RegisterCrType
	Pr   RegisterPrType
	Sr   RegisterSrType
	Ir   RegisterIrType
	Ocr1 RegisterOcr1Type
	Ocr2 RegisterOcr2Type
	Ocr3 RegisterOcr3Type
	Icr1 RegisterIcr1Type
	Icr2 RegisterIcr2Type
	Cnt  RegisterCntType
}

// RegisterCrType GPT Control Register
type RegisterCrType uint32

func (r *RegisterCrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCrFieldEnEnumType bool

const (
	// RegisterCrFieldEnEnumEn_0 GPT is disabled.
	RegisterCrFieldEnEnumEn_0 RegisterCrFieldEnEnumType = false

	// RegisterCrFieldEnEnumEn_1 GPT is enabled.
	RegisterCrFieldEnEnumEn_1 RegisterCrFieldEnEnumType = true

	RegisterCrFieldEnShift = 0
	RegisterCrFieldEnMask  = 0x1
)

// GetEn GPT Enable
func (r *RegisterCrType) GetEn() RegisterCrFieldEnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldEnMask) != 0
}

// SetEn GPT Enable
func (r *RegisterCrType) SetEn(value RegisterCrFieldEnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldEnMask)
	}
}

type RegisterCrFieldEnmodEnumType bool

const (
	// RegisterCrFieldEnmodEnumEnmod_0 GPT counter will retain its value when it is disabled.
	RegisterCrFieldEnmodEnumEnmod_0 RegisterCrFieldEnmodEnumType = false

	// RegisterCrFieldEnmodEnumEnmod_1 GPT counter value is reset to 0 when it is disabled.
	RegisterCrFieldEnmodEnumEnmod_1 RegisterCrFieldEnmodEnumType = true

	RegisterCrFieldEnmodShift = 1
	RegisterCrFieldEnmodMask  = 0x2
)

// GetEnmod GPT Enable mode
func (r *RegisterCrType) GetEnmod() RegisterCrFieldEnmodEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldEnmodMask) != 0
}

// SetEnmod GPT Enable mode
func (r *RegisterCrType) SetEnmod(value RegisterCrFieldEnmodEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldEnmodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldEnmodMask)
	}
}

type RegisterCrFieldDbgenEnumType bool

const (
	// RegisterCrFieldDbgenEnumDbgen_0 GPT is disabled in debug mode.
	RegisterCrFieldDbgenEnumDbgen_0 RegisterCrFieldDbgenEnumType = false

	// RegisterCrFieldDbgenEnumDbgen_1 GPT is enabled in debug mode.
	RegisterCrFieldDbgenEnumDbgen_1 RegisterCrFieldDbgenEnumType = true

	RegisterCrFieldDbgenShift = 2
	RegisterCrFieldDbgenMask  = 0x4
)

// GetDbgen GPT debug mode enable
func (r *RegisterCrType) GetDbgen() RegisterCrFieldDbgenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldDbgenMask) != 0
}

// SetDbgen GPT debug mode enable
func (r *RegisterCrType) SetDbgen(value RegisterCrFieldDbgenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldDbgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldDbgenMask)
	}
}

type RegisterCrFieldWaitenEnumType bool

const (
	// RegisterCrFieldWaitenEnumWaiten_0 GPT is disabled in wait mode.
	RegisterCrFieldWaitenEnumWaiten_0 RegisterCrFieldWaitenEnumType = false

	// RegisterCrFieldWaitenEnumWaiten_1 GPT is enabled in wait mode.
	RegisterCrFieldWaitenEnumWaiten_1 RegisterCrFieldWaitenEnumType = true

	RegisterCrFieldWaitenShift = 3
	RegisterCrFieldWaitenMask  = 0x8
)

// GetWaiten GPT Wait Mode enable
func (r *RegisterCrType) GetWaiten() RegisterCrFieldWaitenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldWaitenMask) != 0
}

// SetWaiten GPT Wait Mode enable
func (r *RegisterCrType) SetWaiten(value RegisterCrFieldWaitenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldWaitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldWaitenMask)
	}
}

type RegisterCrFieldDozeenEnumType bool

const (
	// RegisterCrFieldDozeenEnumDozeen_0 GPT is disabled in doze mode.
	RegisterCrFieldDozeenEnumDozeen_0 RegisterCrFieldDozeenEnumType = false

	// RegisterCrFieldDozeenEnumDozeen_1 GPT is enabled in doze mode.
	RegisterCrFieldDozeenEnumDozeen_1 RegisterCrFieldDozeenEnumType = true

	RegisterCrFieldDozeenShift = 4
	RegisterCrFieldDozeenMask  = 0x10
)

// GetDozeen GPT Doze Mode Enable
func (r *RegisterCrType) GetDozeen() RegisterCrFieldDozeenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldDozeenMask) != 0
}

// SetDozeen GPT Doze Mode Enable
func (r *RegisterCrType) SetDozeen(value RegisterCrFieldDozeenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldDozeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldDozeenMask)
	}
}

type RegisterCrFieldStopenEnumType bool

const (
	// RegisterCrFieldStopenEnumStopen_0 GPT is disabled in Stop mode.
	RegisterCrFieldStopenEnumStopen_0 RegisterCrFieldStopenEnumType = false

	// RegisterCrFieldStopenEnumStopen_1 GPT is enabled in Stop mode.
	RegisterCrFieldStopenEnumStopen_1 RegisterCrFieldStopenEnumType = true

	RegisterCrFieldStopenShift = 5
	RegisterCrFieldStopenMask  = 0x20
)

// GetStopen GPT Stop Mode enable
func (r *RegisterCrType) GetStopen() RegisterCrFieldStopenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldStopenMask) != 0
}

// SetStopen GPT Stop Mode enable
func (r *RegisterCrType) SetStopen(value RegisterCrFieldStopenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldStopenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldStopenMask)
	}
}

type RegisterCrFieldClksrcEnumType uint8

const (
	// RegisterCrFieldClksrcEnumClksrc_0 No clock
	RegisterCrFieldClksrcEnumClksrc_0 RegisterCrFieldClksrcEnumType = 0x0

	// RegisterCrFieldClksrcEnumClksrc_1 Peripheral Clock (ipg_clk)
	RegisterCrFieldClksrcEnumClksrc_1 RegisterCrFieldClksrcEnumType = 0x1

	// RegisterCrFieldClksrcEnumClksrc_2 High Frequency Reference Clock (ipg_clk_highfreq)
	RegisterCrFieldClksrcEnumClksrc_2 RegisterCrFieldClksrcEnumType = 0x2

	// RegisterCrFieldClksrcEnumClksrc_3 External Clock
	RegisterCrFieldClksrcEnumClksrc_3 RegisterCrFieldClksrcEnumType = 0x3

	// RegisterCrFieldClksrcEnumClksrc_4 Low Frequency Reference Clock (ipg_clk_32k)
	RegisterCrFieldClksrcEnumClksrc_4 RegisterCrFieldClksrcEnumType = 0x4

	// RegisterCrFieldClksrcEnumClksrc_5 Crystal oscillator as Reference Clock (ipg_clk_24M)
	RegisterCrFieldClksrcEnumClksrc_5 RegisterCrFieldClksrcEnumType = 0x5

	RegisterCrFieldClksrcShift = 6
	RegisterCrFieldClksrcMask  = 0x1c0
)

// GetClksrc Clock Source select
func (r *RegisterCrType) GetClksrc() RegisterCrFieldClksrcEnumType {
	return RegisterCrFieldClksrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldClksrcMask) >> RegisterCrFieldClksrcShift)
}

// SetClksrc Clock Source select
func (r *RegisterCrType) SetClksrc(value RegisterCrFieldClksrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldClksrcMask)|(uint32(value)<<RegisterCrFieldClksrcShift))
}

type RegisterCrFieldFrrEnumType bool

const (
	// RegisterCrFieldFrrEnumFrr_0 Restart mode
	RegisterCrFieldFrrEnumFrr_0 RegisterCrFieldFrrEnumType = false

	// RegisterCrFieldFrrEnumFrr_1 Free-Run mode
	RegisterCrFieldFrrEnumFrr_1 RegisterCrFieldFrrEnumType = true

	RegisterCrFieldFrrShift = 9
	RegisterCrFieldFrrMask  = 0x200
)

// GetFrr Free-Run or Restart mode
func (r *RegisterCrType) GetFrr() RegisterCrFieldFrrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldFrrMask) != 0
}

// SetFrr Free-Run or Restart mode
func (r *RegisterCrType) SetFrr(value RegisterCrFieldFrrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldFrrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldFrrMask)
	}
}

type RegisterCrFieldEn_24mEnumType bool

const (
	// RegisterCrFieldEn24mEnumEn_24m_0 24M clock disabled
	RegisterCrFieldEn24mEnumEn_24m_0 RegisterCrFieldEn_24mEnumType = false

	// RegisterCrFieldEn24mEnumEn_24m_1 24M clock enabled
	RegisterCrFieldEn24mEnumEn_24m_1 RegisterCrFieldEn_24mEnumType = true

	RegisterCrFieldEn24mShift = 10
	RegisterCrFieldEn24mMask  = 0x400
)

// GetEn24m Enable 24 MHz clock input from crystal
func (r *RegisterCrType) GetEn24m() RegisterCrFieldEn_24mEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldEn24mMask) != 0
}

// SetEn24m Enable 24 MHz clock input from crystal
func (r *RegisterCrType) SetEn24m(value RegisterCrFieldEn_24mEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldEn24mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldEn24mMask)
	}
}

type RegisterCrFieldSwrEnumType bool

const (
	// RegisterCrFieldSwrEnumSwr_0 GPT is not in reset state
	RegisterCrFieldSwrEnumSwr_0 RegisterCrFieldSwrEnumType = false

	// RegisterCrFieldSwrEnumSwr_1 GPT is in reset state
	RegisterCrFieldSwrEnumSwr_1 RegisterCrFieldSwrEnumType = true

	RegisterCrFieldSwrShift = 15
	RegisterCrFieldSwrMask  = 0x8000
)

// GetSwr Software reset
func (r *RegisterCrType) GetSwr() RegisterCrFieldSwrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldSwrMask) != 0
}

// SetSwr Software reset
func (r *RegisterCrType) SetSwr(value RegisterCrFieldSwrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldSwrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldSwrMask)
	}
}

const (
	RegisterCrFieldIm1Shift = 16
	RegisterCrFieldIm1Mask  = 0x30000
)

// GetIm1 See IM2
func (r *RegisterCrType) GetIm1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldIm1Mask) >> RegisterCrFieldIm1Shift)
}

// SetIm1 See IM2
func (r *RegisterCrType) SetIm1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldIm1Mask)|(uint32(value)<<RegisterCrFieldIm1Shift))
}

type RegisterCrFieldIm2EnumType uint8

const (
	// RegisterCrFieldIm2EnumIm2_0 capture disabled
	RegisterCrFieldIm2EnumIm2_0 RegisterCrFieldIm2EnumType = 0x0

	// RegisterCrFieldIm2EnumIm2_1 capture on rising edge only
	RegisterCrFieldIm2EnumIm2_1 RegisterCrFieldIm2EnumType = 0x1

	// RegisterCrFieldIm2EnumIm2_2 capture on falling edge only
	RegisterCrFieldIm2EnumIm2_2 RegisterCrFieldIm2EnumType = 0x2

	// RegisterCrFieldIm2EnumIm2_3 capture on both edges
	RegisterCrFieldIm2EnumIm2_3 RegisterCrFieldIm2EnumType = 0x3

	RegisterCrFieldIm2Shift = 18
	RegisterCrFieldIm2Mask  = 0xc0000
)

// GetIm2 IM2 (bits 19-18, Input Capture Channel 2 operating mode) IM1 (bits 17-16, Input Capture Channel 1 operating mode) The IMn bit field determines the transition on the input pin (for Input capture channel n), which will trigger a capture event
func (r *RegisterCrType) GetIm2() RegisterCrFieldIm2EnumType {
	return RegisterCrFieldIm2EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldIm2Mask) >> RegisterCrFieldIm2Shift)
}

// SetIm2 IM2 (bits 19-18, Input Capture Channel 2 operating mode) IM1 (bits 17-16, Input Capture Channel 1 operating mode) The IMn bit field determines the transition on the input pin (for Input capture channel n), which will trigger a capture event
func (r *RegisterCrType) SetIm2(value RegisterCrFieldIm2EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldIm2Mask)|(uint32(value)<<RegisterCrFieldIm2Shift))
}

const (
	RegisterCrFieldOm1Shift = 20
	RegisterCrFieldOm1Mask  = 0x700000
)

// GetOm1 See OM3
func (r *RegisterCrType) GetOm1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldOm1Mask) >> RegisterCrFieldOm1Shift)
}

// SetOm1 See OM3
func (r *RegisterCrType) SetOm1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldOm1Mask)|(uint32(value)<<RegisterCrFieldOm1Shift))
}

const (
	RegisterCrFieldOm2Shift = 23
	RegisterCrFieldOm2Mask  = 0x3800000
)

// GetOm2 See OM3
func (r *RegisterCrType) GetOm2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldOm2Mask) >> RegisterCrFieldOm2Shift)
}

// SetOm2 See OM3
func (r *RegisterCrType) SetOm2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldOm2Mask)|(uint32(value)<<RegisterCrFieldOm2Shift))
}

type RegisterCrFieldOm3EnumType uint8

const (
	// RegisterCrFieldOm3EnumOm3_0 Output disconnected. No response on pin.
	RegisterCrFieldOm3EnumOm3_0 RegisterCrFieldOm3EnumType = 0x0

	// RegisterCrFieldOm3EnumOm3_1 Toggle output pin
	RegisterCrFieldOm3EnumOm3_1 RegisterCrFieldOm3EnumType = 0x1

	// RegisterCrFieldOm3EnumOm3_2 Clear output pin
	RegisterCrFieldOm3EnumOm3_2 RegisterCrFieldOm3EnumType = 0x2

	// RegisterCrFieldOm3EnumOm3_3 Set output pin
	RegisterCrFieldOm3EnumOm3_3 RegisterCrFieldOm3EnumType = 0x3

	RegisterCrFieldOm3Shift = 26
	RegisterCrFieldOm3Mask  = 0x1c000000
)

// GetOm3 OM3 (bits 28-26) controls the Output Compare Channel 3 operating mode
func (r *RegisterCrType) GetOm3() RegisterCrFieldOm3EnumType {
	return RegisterCrFieldOm3EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldOm3Mask) >> RegisterCrFieldOm3Shift)
}

// SetOm3 OM3 (bits 28-26) controls the Output Compare Channel 3 operating mode
func (r *RegisterCrType) SetOm3(value RegisterCrFieldOm3EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldOm3Mask)|(uint32(value)<<RegisterCrFieldOm3Shift))
}

const (
	RegisterCrFieldFo1Shift = 29
	RegisterCrFieldFo1Mask  = 0x20000000
)

// GetFo1 See F03
func (r *RegisterCrType) GetFo1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldFo1Mask) != 0
}

// SetFo1 See F03
func (r *RegisterCrType) SetFo1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldFo1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldFo1Mask)
	}
}

const (
	RegisterCrFieldFo2Shift = 30
	RegisterCrFieldFo2Mask  = 0x40000000
)

// GetFo2 See F03
func (r *RegisterCrType) GetFo2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldFo2Mask) != 0
}

// SetFo2 See F03
func (r *RegisterCrType) SetFo2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldFo2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldFo2Mask)
	}
}

type RegisterCrFieldFo3EnumType bool

const (
	// RegisterCrFieldFo3EnumFo3_0 Writing a 0 has no effect.
	RegisterCrFieldFo3EnumFo3_0 RegisterCrFieldFo3EnumType = false

	// RegisterCrFieldFo3EnumFo3_1 Causes the programmed pin action on the timer Output Compare n pin; the OFn flag is not set.
	RegisterCrFieldFo3EnumFo3_1 RegisterCrFieldFo3EnumType = true

	RegisterCrFieldFo3Shift = 31
	RegisterCrFieldFo3Mask  = 0x80000000
)

// GetFo3 FO3 Force Output Compare Channel 3 FO2 Force Output Compare Channel 2 FO1 Force Output Compare Channel 1 The FOn bit causes the pin action programmed for the timer Output Compare n pin (according to the OMn bits in this register)
func (r *RegisterCrType) GetFo3() RegisterCrFieldFo3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldFo3Mask) != 0
}

// SetFo3 FO3 Force Output Compare Channel 3 FO2 Force Output Compare Channel 2 FO1 Force Output Compare Channel 1 The FOn bit causes the pin action programmed for the timer Output Compare n pin (according to the OMn bits in this register)
func (r *RegisterCrType) SetFo3(value RegisterCrFieldFo3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldFo3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldFo3Mask)
	}
}

// RegisterPrType GPT Prescaler Register
type RegisterPrType uint32

func (r *RegisterPrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPrFieldPrescalerEnumType uint16

const (
	// RegisterPrFieldPrescalerEnumPrescaler_0 Divide by 1
	RegisterPrFieldPrescalerEnumPrescaler_0 RegisterPrFieldPrescalerEnumType = 0x0

	// RegisterPrFieldPrescalerEnumPrescaler_1 Divide by 2
	RegisterPrFieldPrescalerEnumPrescaler_1 RegisterPrFieldPrescalerEnumType = 0x1

	// RegisterPrFieldPrescalerEnumPrescaler_4095 Divide by 4096
	RegisterPrFieldPrescalerEnumPrescaler_4095 RegisterPrFieldPrescalerEnumType = 0xfff

	RegisterPrFieldPrescalerShift = 0
	RegisterPrFieldPrescalerMask  = 0xfff
)

// GetPrescaler Prescaler bits
func (r *RegisterPrType) GetPrescaler() RegisterPrFieldPrescalerEnumType {
	return RegisterPrFieldPrescalerEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPrFieldPrescalerMask) >> RegisterPrFieldPrescalerShift)
}

// SetPrescaler Prescaler bits
func (r *RegisterPrType) SetPrescaler(value RegisterPrFieldPrescalerEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrFieldPrescalerMask)|(uint32(value)<<RegisterPrFieldPrescalerShift))
}

type RegisterPrFieldPrescaler24mEnumType uint8

const (
	// RegisterPrFieldPrescaler24mEnumPrescaler24m_0 Divide by 1
	RegisterPrFieldPrescaler24mEnumPrescaler24m_0 RegisterPrFieldPrescaler24mEnumType = 0x0

	// RegisterPrFieldPrescaler24mEnumPrescaler24m_1 Divide by 2
	RegisterPrFieldPrescaler24mEnumPrescaler24m_1 RegisterPrFieldPrescaler24mEnumType = 0x1

	// RegisterPrFieldPrescaler24mEnumPrescaler24m_15 Divide by 16
	RegisterPrFieldPrescaler24mEnumPrescaler24m_15 RegisterPrFieldPrescaler24mEnumType = 0xf

	RegisterPrFieldPrescaler24mShift = 12
	RegisterPrFieldPrescaler24mMask  = 0xf000
)

// GetPrescaler24m Prescaler bits
func (r *RegisterPrType) GetPrescaler24m() RegisterPrFieldPrescaler24mEnumType {
	return RegisterPrFieldPrescaler24mEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPrFieldPrescaler24mMask) >> RegisterPrFieldPrescaler24mShift)
}

// SetPrescaler24m Prescaler bits
func (r *RegisterPrType) SetPrescaler24m(value RegisterPrFieldPrescaler24mEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrFieldPrescaler24mMask)|(uint32(value)<<RegisterPrFieldPrescaler24mShift))
}

// RegisterSrType GPT Status Register
type RegisterSrType uint32

func (r *RegisterSrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrFieldOf1Shift = 0
	RegisterSrFieldOf1Mask  = 0x1
)

// GetOf1 See OF3
func (r *RegisterSrType) GetOf1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldOf1Mask) != 0
}

// ClearOf1 See OF3
//
// ClearOf1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearOf1() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldOf1Mask)
}

const (
	RegisterSrFieldOf2Shift = 1
	RegisterSrFieldOf2Mask  = 0x2
)

// GetOf2 See OF3
func (r *RegisterSrType) GetOf2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldOf2Mask) != 0
}

// ClearOf2 See OF3
//
// ClearOf2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearOf2() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldOf2Mask)
}

type RegisterSrFieldOf3EnumType bool

const (
	// RegisterSrFieldOf3EnumOf3_0 Compare event has not occurred.
	RegisterSrFieldOf3EnumOf3_0 RegisterSrFieldOf3EnumType = false

	// RegisterSrFieldOf3EnumOf3_1 Compare event has occurred.
	RegisterSrFieldOf3EnumOf3_1 RegisterSrFieldOf3EnumType = true

	RegisterSrFieldOf3Shift = 2
	RegisterSrFieldOf3Mask  = 0x4
)

// GetOf3 OF3 Output Compare 3 Flag OF2 Output Compare 2 Flag OF1 Output Compare 1 Flag The OFn bit indicates that a compare event has occurred on Output Compare channel n
func (r *RegisterSrType) GetOf3() RegisterSrFieldOf3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldOf3Mask) != 0
}

// ClearOf3 OF3 Output Compare 3 Flag OF2 Output Compare 2 Flag OF1 Output Compare 1 Flag The OFn bit indicates that a compare event has occurred on Output Compare channel n
//
// ClearOf3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearOf3() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldOf3Mask)
}

const (
	RegisterSrFieldIf1Shift = 3
	RegisterSrFieldIf1Mask  = 0x8
)

// GetIf1 See IF2
func (r *RegisterSrType) GetIf1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldIf1Mask) != 0
}

// ClearIf1 See IF2
//
// ClearIf1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearIf1() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldIf1Mask)
}

type RegisterSrFieldIf2EnumType bool

const (
	// RegisterSrFieldIf2EnumIf2_0 Capture event has not occurred.
	RegisterSrFieldIf2EnumIf2_0 RegisterSrFieldIf2EnumType = false

	// RegisterSrFieldIf2EnumIf2_1 Capture event has occurred.
	RegisterSrFieldIf2EnumIf2_1 RegisterSrFieldIf2EnumType = true

	RegisterSrFieldIf2Shift = 4
	RegisterSrFieldIf2Mask  = 0x10
)

// GetIf2 IF2 Input capture 2 Flag IF1 Input capture 1 Flag The IFn bit indicates that a capture event has occurred on Input Capture channel n
func (r *RegisterSrType) GetIf2() RegisterSrFieldIf2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldIf2Mask) != 0
}

// ClearIf2 IF2 Input capture 2 Flag IF1 Input capture 1 Flag The IFn bit indicates that a capture event has occurred on Input Capture channel n
//
// ClearIf2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearIf2() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldIf2Mask)
}

type RegisterSrFieldRovEnumType bool

const (
	// RegisterSrFieldRovEnumRov_0 Rollover has not occurred.
	RegisterSrFieldRovEnumRov_0 RegisterSrFieldRovEnumType = false

	// RegisterSrFieldRovEnumRov_1 Rollover has occurred.
	RegisterSrFieldRovEnumRov_1 RegisterSrFieldRovEnumType = true

	RegisterSrFieldRovShift = 5
	RegisterSrFieldRovMask  = 0x20
)

// GetRov Rollover Flag
func (r *RegisterSrType) GetRov() RegisterSrFieldRovEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRovMask) != 0
}

// ClearRov Rollover Flag
//
// ClearRov clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearRov() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldRovMask)
}

// RegisterIrType GPT Interrupt Register
type RegisterIrType uint32

func (r *RegisterIrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrFieldOf1ieShift = 0
	RegisterIrFieldOf1ieMask  = 0x1
)

// GetOf1ie See OF3IE
func (r *RegisterIrType) GetOf1ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldOf1ieMask) != 0
}

// SetOf1ie See OF3IE
func (r *RegisterIrType) SetOf1ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldOf1ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldOf1ieMask)
	}
}

const (
	RegisterIrFieldOf2ieShift = 1
	RegisterIrFieldOf2ieMask  = 0x2
)

// GetOf2ie See OF3IE
func (r *RegisterIrType) GetOf2ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldOf2ieMask) != 0
}

// SetOf2ie See OF3IE
func (r *RegisterIrType) SetOf2ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldOf2ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldOf2ieMask)
	}
}

type RegisterIrFieldOf3ieEnumType bool

const (
	// RegisterIrFieldOf3ieEnumOf3ie_0 Output Compare Channel n interrupt is disabled.
	RegisterIrFieldOf3ieEnumOf3ie_0 RegisterIrFieldOf3ieEnumType = false

	// RegisterIrFieldOf3ieEnumOf3ie_1 Output Compare Channel n interrupt is enabled.
	RegisterIrFieldOf3ieEnumOf3ie_1 RegisterIrFieldOf3ieEnumType = true

	RegisterIrFieldOf3ieShift = 2
	RegisterIrFieldOf3ieMask  = 0x4
)

// GetOf3ie OF3IE Output Compare 3 Interrupt Enable OF2IE Output Compare 2 Interrupt Enable OF1IE Output Compare 1 Interrupt Enable The OFnIE bit controls the Output Compare Channel n interrupt
func (r *RegisterIrType) GetOf3ie() RegisterIrFieldOf3ieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldOf3ieMask) != 0
}

// SetOf3ie OF3IE Output Compare 3 Interrupt Enable OF2IE Output Compare 2 Interrupt Enable OF1IE Output Compare 1 Interrupt Enable The OFnIE bit controls the Output Compare Channel n interrupt
func (r *RegisterIrType) SetOf3ie(value RegisterIrFieldOf3ieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldOf3ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldOf3ieMask)
	}
}

const (
	RegisterIrFieldIf1ieShift = 3
	RegisterIrFieldIf1ieMask  = 0x8
)

// GetIf1ie See IF2IE
func (r *RegisterIrType) GetIf1ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldIf1ieMask) != 0
}

// SetIf1ie See IF2IE
func (r *RegisterIrType) SetIf1ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldIf1ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldIf1ieMask)
	}
}

type RegisterIrFieldIf2ieEnumType bool

const (
	// RegisterIrFieldIf2ieEnumIf2ie_0 IF2IE Input Capture n Interrupt Enable is disabled.
	RegisterIrFieldIf2ieEnumIf2ie_0 RegisterIrFieldIf2ieEnumType = false

	// RegisterIrFieldIf2ieEnumIf2ie_1 IF2IE Input Capture n Interrupt Enable is enabled.
	RegisterIrFieldIf2ieEnumIf2ie_1 RegisterIrFieldIf2ieEnumType = true

	RegisterIrFieldIf2ieShift = 4
	RegisterIrFieldIf2ieMask  = 0x10
)

// GetIf2ie IF2IE Input capture 2 Interrupt Enable IF1IE Input capture 1 Interrupt Enable The IFnIE bit controls the IFnIE Input Capture n Interrupt Enable
func (r *RegisterIrType) GetIf2ie() RegisterIrFieldIf2ieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldIf2ieMask) != 0
}

// SetIf2ie IF2IE Input capture 2 Interrupt Enable IF1IE Input capture 1 Interrupt Enable The IFnIE bit controls the IFnIE Input Capture n Interrupt Enable
func (r *RegisterIrType) SetIf2ie(value RegisterIrFieldIf2ieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldIf2ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldIf2ieMask)
	}
}

type RegisterIrFieldRovieEnumType bool

const (
	// RegisterIrFieldRovieEnumRovie_0 Rollover interrupt is disabled.
	RegisterIrFieldRovieEnumRovie_0 RegisterIrFieldRovieEnumType = false

	// RegisterIrFieldRovieEnumRovie_1 Rollover interrupt enabled.
	RegisterIrFieldRovieEnumRovie_1 RegisterIrFieldRovieEnumType = true

	RegisterIrFieldRovieShift = 5
	RegisterIrFieldRovieMask  = 0x20
)

// GetRovie Rollover Interrupt Enable. The ROVIE bit controls the Rollover interrupt.
func (r *RegisterIrType) GetRovie() RegisterIrFieldRovieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldRovieMask) != 0
}

// SetRovie Rollover Interrupt Enable. The ROVIE bit controls the Rollover interrupt.
func (r *RegisterIrType) SetRovie(value RegisterIrFieldRovieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldRovieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldRovieMask)
	}
}

// RegisterOcr1Type GPT Output Compare Register 1
type RegisterOcr1Type uint32

func (r *RegisterOcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOcr1FieldCompShift = 0
	RegisterOcr1FieldCompMask  = 0xffffffff
)

// GetComp Compare Value
func (r *RegisterOcr1Type) GetComp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOcr1FieldCompMask) >> RegisterOcr1FieldCompShift)
}

// SetComp Compare Value
func (r *RegisterOcr1Type) SetComp(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOcr1FieldCompMask)|(uint32(value)<<RegisterOcr1FieldCompShift))
}

// RegisterOcr2Type GPT Output Compare Register 2
type RegisterOcr2Type uint32

func (r *RegisterOcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOcr2FieldCompShift = 0
	RegisterOcr2FieldCompMask  = 0xffffffff
)

// GetComp Compare Value
func (r *RegisterOcr2Type) GetComp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOcr2FieldCompMask) >> RegisterOcr2FieldCompShift)
}

// SetComp Compare Value
func (r *RegisterOcr2Type) SetComp(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOcr2FieldCompMask)|(uint32(value)<<RegisterOcr2FieldCompShift))
}

// RegisterOcr3Type GPT Output Compare Register 3
type RegisterOcr3Type uint32

func (r *RegisterOcr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOcr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOcr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOcr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOcr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOcr3FieldCompShift = 0
	RegisterOcr3FieldCompMask  = 0xffffffff
)

// GetComp Compare Value
func (r *RegisterOcr3Type) GetComp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOcr3FieldCompMask) >> RegisterOcr3FieldCompShift)
}

// SetComp Compare Value
func (r *RegisterOcr3Type) SetComp(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOcr3FieldCompMask)|(uint32(value)<<RegisterOcr3FieldCompShift))
}

// RegisterIcr1Type GPT Input Capture Register 1
type RegisterIcr1Type uint32

func (r *RegisterIcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcr1FieldCaptShift = 0
	RegisterIcr1FieldCaptMask  = 0xffffffff
)

// GetCapt Capture Value
func (r *RegisterIcr1Type) GetCapt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcr1FieldCaptMask) >> RegisterIcr1FieldCaptShift)
}

// RegisterIcr2Type GPT Input Capture Register 2
type RegisterIcr2Type uint32

func (r *RegisterIcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcr2FieldCaptShift = 0
	RegisterIcr2FieldCaptMask  = 0xffffffff
)

// GetCapt Capture Value
func (r *RegisterIcr2Type) GetCapt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcr2FieldCaptMask) >> RegisterIcr2FieldCaptShift)
}

// RegisterCntType GPT Counter Register
type RegisterCntType uint32

func (r *RegisterCntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCntFieldCountShift = 0
	RegisterCntFieldCountMask  = 0xffffffff
)

// GetCount Counter Value. The COUNT bits show the current count value of the GPT counter.
func (r *RegisterCntType) GetCount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCntFieldCountMask) >> RegisterCntFieldCountShift)
}
