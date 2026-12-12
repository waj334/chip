//go:build rp2350 || rp2350_riscv

package rosc

import (
	"unsafe"
	"volatile"
)

var (
	Rosc = (*_rosc)(unsafe.Pointer(uintptr(0x400e8000)))
)

type _rosc struct {
	Ctrl      RegisterCtrlType
	Freqa     RegisterFreqaType
	Freqb     RegisterFreqbType
	Random    RegisterRandomType
	Dormant   RegisterDormantType
	Div       RegisterDivType
	Phase     RegisterPhaseType
	Status    RegisterStatusType
	Randombit RegisterRandombitType
	Count     RegisterCountType
}

// RegisterCtrlType Ring Oscillator control
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrlFieldFreq_rangeEnumType uint16

const (
	RegisterCtrlFieldFreqrangeEnumLow     RegisterCtrlFieldFreq_rangeEnumType = 0xfa4
	RegisterCtrlFieldFreqrangeEnumMedium  RegisterCtrlFieldFreq_rangeEnumType = 0xfa5
	RegisterCtrlFieldFreqrangeEnumHigh    RegisterCtrlFieldFreq_rangeEnumType = 0xfa7
	RegisterCtrlFieldFreqrangeEnumToohigh RegisterCtrlFieldFreq_rangeEnumType = 0xfa6

	RegisterCtrlFieldFreqrangeShift = 0
	RegisterCtrlFieldFreqrangeMask  = 0xfff
)

// GetFreqrange Controls the number of delay stages in the ROSC ring LOW uses stages 0 to 7 MEDIUM uses stages 0 to 5 HIGH uses stages 0 to 3 TOOHIGH uses stages 0 to 1 and should not be used because its frequency exceeds design specifications The clock output will not glitch when changing the range up one step at a time The clock output will glitch when changing the range down Note: the values here are gray coded which is why HIGH comes before TOOHIGH
func (r *RegisterCtrlType) GetFreqrange() RegisterCtrlFieldFreq_rangeEnumType {
	return RegisterCtrlFieldFreq_rangeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreqrangeMask) >> RegisterCtrlFieldFreqrangeShift)
}

// SetFreqrange Controls the number of delay stages in the ROSC ring LOW uses stages 0 to 7 MEDIUM uses stages 0 to 5 HIGH uses stages 0 to 3 TOOHIGH uses stages 0 to 1 and should not be used because its frequency exceeds design specifications The clock output will not glitch when changing the range up one step at a time The clock output will glitch when changing the range down Note: the values here are gray coded which is why HIGH comes before TOOHIGH
func (r *RegisterCtrlType) SetFreqrange(value RegisterCtrlFieldFreq_rangeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreqrangeMask)|(uint32(value)<<RegisterCtrlFieldFreqrangeShift))
}

type RegisterCtrlFieldEnableEnumType uint16

const (
	RegisterCtrlFieldEnableEnumDisable RegisterCtrlFieldEnableEnumType = 0xd1e
	RegisterCtrlFieldEnableEnumEnable  RegisterCtrlFieldEnableEnumType = 0xfab

	RegisterCtrlFieldEnableShift = 12
	RegisterCtrlFieldEnableMask  = 0xfff000
)

// GetEnable On power-up this field is initialised to ENABLE The system clock must be switched to another source before setting this field to DISABLE otherwise the chip will lock up The 12-bit code is intended to give some protection against accidental writes. An invalid setting will enable the oscillator.
func (r *RegisterCtrlType) GetEnable() RegisterCtrlFieldEnableEnumType {
	return RegisterCtrlFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnableMask) >> RegisterCtrlFieldEnableShift)
}

// SetEnable On power-up this field is initialised to ENABLE The system clock must be switched to another source before setting this field to DISABLE otherwise the chip will lock up The 12-bit code is intended to give some protection against accidental writes. An invalid setting will enable the oscillator.
func (r *RegisterCtrlType) SetEnable(value RegisterCtrlFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnableMask)|(uint32(value)<<RegisterCtrlFieldEnableShift))
}

// RegisterFreqaType The FREQA & FREQB registers control the frequency by controlling the drive strength of each stage The drive strength has 4 levels determined by the number of bits set Increasing the number of bits set increases the drive strength and increases the oscillation frequency 0 bits set is the default drive strength 1 bit set doubles the drive strength 2 bits set triples drive strength 3 bits set quadruples drive strength For frequency randomisation set both DS0_RANDOM=1 & DS1_RANDOM=1
type RegisterFreqaType uint32

func (r *RegisterFreqaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFreqaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFreqaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFreqaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFreqaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFreqaFieldDs0Shift = 0
	RegisterFreqaFieldDs0Mask  = 0x7
)

// GetDs0 Stage 0 drive strength
func (r *RegisterFreqaType) GetDs0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFreqaFieldDs0Mask) >> RegisterFreqaFieldDs0Shift)
}

// SetDs0 Stage 0 drive strength
func (r *RegisterFreqaType) SetDs0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqaFieldDs0Mask)|(uint32(value)<<RegisterFreqaFieldDs0Shift))
}

const (
	RegisterFreqaFieldDs0randomShift = 3
	RegisterFreqaFieldDs0randomMask  = 0x8
)

// GetDs0random Randomises the stage 0 drive strength
func (r *RegisterFreqaType) GetDs0random() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFreqaFieldDs0randomMask) != 0
}

// SetDs0random Randomises the stage 0 drive strength
func (r *RegisterFreqaType) SetDs0random(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFreqaFieldDs0randomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFreqaFieldDs0randomMask)
	}
}

const (
	RegisterFreqaFieldDs1Shift = 4
	RegisterFreqaFieldDs1Mask  = 0x70
)

// GetDs1 Stage 1 drive strength
func (r *RegisterFreqaType) GetDs1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFreqaFieldDs1Mask) >> RegisterFreqaFieldDs1Shift)
}

// SetDs1 Stage 1 drive strength
func (r *RegisterFreqaType) SetDs1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqaFieldDs1Mask)|(uint32(value)<<RegisterFreqaFieldDs1Shift))
}

const (
	RegisterFreqaFieldDs1randomShift = 7
	RegisterFreqaFieldDs1randomMask  = 0x80
)

// GetDs1random Randomises the stage 1 drive strength
func (r *RegisterFreqaType) GetDs1random() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFreqaFieldDs1randomMask) != 0
}

// SetDs1random Randomises the stage 1 drive strength
func (r *RegisterFreqaType) SetDs1random(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFreqaFieldDs1randomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFreqaFieldDs1randomMask)
	}
}

const (
	RegisterFreqaFieldDs2Shift = 8
	RegisterFreqaFieldDs2Mask  = 0x700
)

// GetDs2 Stage 2 drive strength
func (r *RegisterFreqaType) GetDs2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFreqaFieldDs2Mask) >> RegisterFreqaFieldDs2Shift)
}

// SetDs2 Stage 2 drive strength
func (r *RegisterFreqaType) SetDs2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqaFieldDs2Mask)|(uint32(value)<<RegisterFreqaFieldDs2Shift))
}

const (
	RegisterFreqaFieldDs3Shift = 12
	RegisterFreqaFieldDs3Mask  = 0x7000
)

// GetDs3 Stage 3 drive strength
func (r *RegisterFreqaType) GetDs3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFreqaFieldDs3Mask) >> RegisterFreqaFieldDs3Shift)
}

// SetDs3 Stage 3 drive strength
func (r *RegisterFreqaType) SetDs3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqaFieldDs3Mask)|(uint32(value)<<RegisterFreqaFieldDs3Shift))
}

type RegisterFreqaFieldPasswdEnumType uint16

const (
	RegisterFreqaFieldPasswdEnumPass RegisterFreqaFieldPasswdEnumType = 0x9696

	RegisterFreqaFieldPasswdShift = 16
	RegisterFreqaFieldPasswdMask  = 0xffff0000
)

// GetPasswd Set to 0x9696 to apply the settings Any other value in this field will set all drive strengths to 0
func (r *RegisterFreqaType) GetPasswd() RegisterFreqaFieldPasswdEnumType {
	return RegisterFreqaFieldPasswdEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFreqaFieldPasswdMask) >> RegisterFreqaFieldPasswdShift)
}

// SetPasswd Set to 0x9696 to apply the settings Any other value in this field will set all drive strengths to 0
func (r *RegisterFreqaType) SetPasswd(value RegisterFreqaFieldPasswdEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqaFieldPasswdMask)|(uint32(value)<<RegisterFreqaFieldPasswdShift))
}

// RegisterFreqbType For a detailed description see freqa register
type RegisterFreqbType uint32

func (r *RegisterFreqbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFreqbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFreqbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFreqbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFreqbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFreqbFieldDs4Shift = 0
	RegisterFreqbFieldDs4Mask  = 0x7
)

// GetDs4 Stage 4 drive strength
func (r *RegisterFreqbType) GetDs4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFreqbFieldDs4Mask) >> RegisterFreqbFieldDs4Shift)
}

// SetDs4 Stage 4 drive strength
func (r *RegisterFreqbType) SetDs4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqbFieldDs4Mask)|(uint32(value)<<RegisterFreqbFieldDs4Shift))
}

const (
	RegisterFreqbFieldDs5Shift = 4
	RegisterFreqbFieldDs5Mask  = 0x70
)

// GetDs5 Stage 5 drive strength
func (r *RegisterFreqbType) GetDs5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFreqbFieldDs5Mask) >> RegisterFreqbFieldDs5Shift)
}

// SetDs5 Stage 5 drive strength
func (r *RegisterFreqbType) SetDs5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqbFieldDs5Mask)|(uint32(value)<<RegisterFreqbFieldDs5Shift))
}

const (
	RegisterFreqbFieldDs6Shift = 8
	RegisterFreqbFieldDs6Mask  = 0x700
)

// GetDs6 Stage 6 drive strength
func (r *RegisterFreqbType) GetDs6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFreqbFieldDs6Mask) >> RegisterFreqbFieldDs6Shift)
}

// SetDs6 Stage 6 drive strength
func (r *RegisterFreqbType) SetDs6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqbFieldDs6Mask)|(uint32(value)<<RegisterFreqbFieldDs6Shift))
}

const (
	RegisterFreqbFieldDs7Shift = 12
	RegisterFreqbFieldDs7Mask  = 0x7000
)

// GetDs7 Stage 7 drive strength
func (r *RegisterFreqbType) GetDs7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFreqbFieldDs7Mask) >> RegisterFreqbFieldDs7Shift)
}

// SetDs7 Stage 7 drive strength
func (r *RegisterFreqbType) SetDs7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqbFieldDs7Mask)|(uint32(value)<<RegisterFreqbFieldDs7Shift))
}

type RegisterFreqbFieldPasswdEnumType uint16

const (
	RegisterFreqbFieldPasswdEnumPass RegisterFreqbFieldPasswdEnumType = 0x9696

	RegisterFreqbFieldPasswdShift = 16
	RegisterFreqbFieldPasswdMask  = 0xffff0000
)

// GetPasswd Set to 0x9696 to apply the settings Any other value in this field will set all drive strengths to 0
func (r *RegisterFreqbType) GetPasswd() RegisterFreqbFieldPasswdEnumType {
	return RegisterFreqbFieldPasswdEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFreqbFieldPasswdMask) >> RegisterFreqbFieldPasswdShift)
}

// SetPasswd Set to 0x9696 to apply the settings Any other value in this field will set all drive strengths to 0
func (r *RegisterFreqbType) SetPasswd(value RegisterFreqbFieldPasswdEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFreqbFieldPasswdMask)|(uint32(value)<<RegisterFreqbFieldPasswdShift))
}

// RegisterRandomType Loads a value to the LFSR randomiser
type RegisterRandomType uint32

func (r *RegisterRandomType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandomType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandomType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandomType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandomType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandomFieldSeedShift = 0
	RegisterRandomFieldSeedMask  = 0xffffffff
)

func (r *RegisterRandomType) GetSeed() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRandomFieldSeedMask) >> RegisterRandomFieldSeedShift)
}

func (r *RegisterRandomType) SetSeed(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRandomFieldSeedMask)|(uint32(value)<<RegisterRandomFieldSeedShift))
}

// RegisterDormantType Ring Oscillator pause control
type RegisterDormantType uint32

func (r *RegisterDormantType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDormantFieldDormantEnumType uint32

const (
	RegisterDormantFieldDormantEnumDormant RegisterDormantFieldDormantEnumType = 0x636f6d61
	RegisterDormantFieldDormantEnumWake    RegisterDormantFieldDormantEnumType = 0x77616b65

	RegisterDormantFieldDormantShift = 0
	RegisterDormantFieldDormantMask  = 0xffffffff
)

// GetDormant This is used to save power by pausing the ROSC On power-up this field is initialised to WAKE An invalid write will also select WAKE Warning: setup the irq before selecting dormant mode
func (r *RegisterDormantType) GetDormant() RegisterDormantFieldDormantEnumType {
	return RegisterDormantFieldDormantEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDormantFieldDormantMask) >> RegisterDormantFieldDormantShift)
}

// SetDormant This is used to save power by pausing the ROSC On power-up this field is initialised to WAKE An invalid write will also select WAKE Warning: setup the irq before selecting dormant mode
func (r *RegisterDormantType) SetDormant(value RegisterDormantFieldDormantEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDormantFieldDormantMask)|(uint32(value)<<RegisterDormantFieldDormantShift))
}

// RegisterDivType Controls the output divider
type RegisterDivType uint32

func (r *RegisterDivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDivFieldDivEnumType uint16

const (
	RegisterDivFieldDivEnumPass RegisterDivFieldDivEnumType = 0xaa00

	RegisterDivFieldDivShift = 0
	RegisterDivFieldDivMask  = 0xffff
)

// GetDiv set to 0xaa00 + div where div = 0 divides by 256 div = 1-255 divides by div any other value sets div=256 this register resets to div=32
func (r *RegisterDivType) GetDiv() RegisterDivFieldDivEnumType {
	return RegisterDivFieldDivEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDivFieldDivMask) >> RegisterDivFieldDivShift)
}

// SetDiv set to 0xaa00 + div where div = 0 divides by 256 div = 1-255 divides by div any other value sets div=256 this register resets to div=32
func (r *RegisterDivType) SetDiv(value RegisterDivFieldDivEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDivFieldDivMask)|(uint32(value)<<RegisterDivFieldDivShift))
}

// RegisterPhaseType Controls the phase shifted output
type RegisterPhaseType uint32

func (r *RegisterPhaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPhaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPhaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPhaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPhaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPhaseFieldShiftShift = 0
	RegisterPhaseFieldShiftMask  = 0x3
)

// GetShift phase shift the phase-shifted output by SHIFT input clocks this can be changed on-the-fly must be set to 0 before setting div=1
func (r *RegisterPhaseType) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPhaseFieldShiftMask) >> RegisterPhaseFieldShiftShift)
}

// SetShift phase shift the phase-shifted output by SHIFT input clocks this can be changed on-the-fly must be set to 0 before setting div=1
func (r *RegisterPhaseType) SetShift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPhaseFieldShiftMask)|(uint32(value)<<RegisterPhaseFieldShiftShift))
}

const (
	RegisterPhaseFieldFlipShift = 2
	RegisterPhaseFieldFlipMask  = 0x4
)

// GetFlip invert the phase-shifted output this is ignored when div=1
func (r *RegisterPhaseType) GetFlip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPhaseFieldFlipMask) != 0
}

// SetFlip invert the phase-shifted output this is ignored when div=1
func (r *RegisterPhaseType) SetFlip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPhaseFieldFlipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPhaseFieldFlipMask)
	}
}

const (
	RegisterPhaseFieldEnableShift = 3
	RegisterPhaseFieldEnableMask  = 0x8
)

// GetEnable enable the phase-shifted output this can be changed on-the-fly
func (r *RegisterPhaseType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPhaseFieldEnableMask) != 0
}

// SetEnable enable the phase-shifted output this can be changed on-the-fly
func (r *RegisterPhaseType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPhaseFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPhaseFieldEnableMask)
	}
}

const (
	RegisterPhaseFieldPasswdShift = 4
	RegisterPhaseFieldPasswdMask  = 0xff0
)

// GetPasswd set to 0xaa any other value enables the output with shift=0
func (r *RegisterPhaseType) GetPasswd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPhaseFieldPasswdMask) >> RegisterPhaseFieldPasswdShift)
}

// SetPasswd set to 0xaa any other value enables the output with shift=0
func (r *RegisterPhaseType) SetPasswd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPhaseFieldPasswdMask)|(uint32(value)<<RegisterPhaseFieldPasswdShift))
}

// RegisterStatusType Ring Oscillator Status
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterStatusType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterStatusType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldEnabledShift = 12
	RegisterStatusFieldEnabledMask  = 0x1000
)

// GetEnabled Oscillator is enabled but not necessarily running and stable this resets to 0 but transitions to 1 during chip startup
func (r *RegisterStatusType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldEnabledMask) != 0
}

const (
	RegisterStatusFieldDivrunningShift = 16
	RegisterStatusFieldDivrunningMask  = 0x10000
)

// GetDivrunning post-divider is running this resets to 0 but transitions to 1 during chip startup
func (r *RegisterStatusType) GetDivrunning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDivrunningMask) != 0
}

const (
	RegisterStatusFieldBadwriteShift = 24
	RegisterStatusFieldBadwriteMask  = 0x1000000
)

// GetBadwrite An invalid value has been written to CTRL_ENABLE or CTRL_FREQ_RANGE or FREQA or FREQB or DIV or PHASE or DORMANT
func (r *RegisterStatusType) GetBadwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBadwriteMask) != 0
}

// ClearBadwrite An invalid value has been written to CTRL_ENABLE or CTRL_FREQ_RANGE or FREQA or FREQB or DIV or PHASE or DORMANT
//
// ClearBadwrite clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearBadwrite() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldBadwriteMask)
}

const (
	RegisterStatusFieldStableShift = 31
	RegisterStatusFieldStableMask  = 0x80000000
)

// GetStable Oscillator is running and stable
func (r *RegisterStatusType) GetStable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldStableMask) != 0
}

// RegisterRandombitType This just reads the state of the oscillator output so randomness is compromised if the ring oscillator is stopped or run at a harmonic of the bus frequency
type RegisterRandombitType uint32

func (r *RegisterRandombitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandombitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandombitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandombitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandombitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandombitFieldRandombitShift = 0
	RegisterRandombitFieldRandombitMask  = 0x1
)

func (r *RegisterRandombitType) GetRandombit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRandombitFieldRandombitMask) != 0
}

// RegisterCountType A down counter running at the ROSC frequency which counts to zero and stops. To start the counter write a non-zero value. Can be used for short software pauses when setting up time sensitive hardware.
type RegisterCountType uint32

func (r *RegisterCountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCountFieldCountShift = 0
	RegisterCountFieldCountMask  = 0xffff
)

func (r *RegisterCountType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCountFieldCountMask) >> RegisterCountFieldCountShift)
}

func (r *RegisterCountType) SetCount(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCountFieldCountMask)|(uint32(value)<<RegisterCountFieldCountShift))
}
