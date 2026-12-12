//go:build rp2350 || rp2350_riscv

package xosc

import (
	"unsafe"
	"volatile"
)

var (
	Xosc = (*_xosc)(unsafe.Pointer(uintptr(0x40048000)))
)

type _xosc struct {
	Ctrl    RegisterCtrlType
	Status  RegisterStatusType
	Dormant RegisterDormantType
	Startup RegisterStartupType
	Count   RegisterCountType
}

// RegisterCtrlType Crystal Oscillator Control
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
	RegisterCtrlFieldFreqrangeEnum1_15mhz   RegisterCtrlFieldFreq_rangeEnumType = 0xaa0
	RegisterCtrlFieldFreqrangeEnum10_30mhz  RegisterCtrlFieldFreq_rangeEnumType = 0xaa1
	RegisterCtrlFieldFreqrangeEnum25_60mhz  RegisterCtrlFieldFreq_rangeEnumType = 0xaa2
	RegisterCtrlFieldFreqrangeEnum40_100mhz RegisterCtrlFieldFreq_rangeEnumType = 0xaa3

	RegisterCtrlFieldFreqrangeShift = 0
	RegisterCtrlFieldFreqrangeMask  = 0xfff
)

// GetFreqrange The 12-bit code is intended to give some protection against accidental writes. An invalid setting will retain the previous value. The actual value being used can be read from STATUS_FREQ_RANGE
func (r *RegisterCtrlType) GetFreqrange() RegisterCtrlFieldFreq_rangeEnumType {
	return RegisterCtrlFieldFreq_rangeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreqrangeMask) >> RegisterCtrlFieldFreqrangeShift)
}

// SetFreqrange The 12-bit code is intended to give some protection against accidental writes. An invalid setting will retain the previous value. The actual value being used can be read from STATUS_FREQ_RANGE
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

// GetEnable On power-up this field is initialised to DISABLE and the chip runs from the ROSC. If the chip has subsequently been programmed to run from the XOSC then setting this field to DISABLE may lock-up the chip. If this is a concern then run the clk_ref from the ROSC and enable the clk_sys RESUS feature. The 12-bit code is intended to give some protection against accidental writes. An invalid setting will retain the previous value. The actual value being used can be read from STATUS_ENABLED
func (r *RegisterCtrlType) GetEnable() RegisterCtrlFieldEnableEnumType {
	return RegisterCtrlFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnableMask) >> RegisterCtrlFieldEnableShift)
}

// SetEnable On power-up this field is initialised to DISABLE and the chip runs from the ROSC. If the chip has subsequently been programmed to run from the XOSC then setting this field to DISABLE may lock-up the chip. If this is a concern then run the clk_ref from the ROSC and enable the clk_sys RESUS feature. The 12-bit code is intended to give some protection against accidental writes. An invalid setting will retain the previous value. The actual value being used can be read from STATUS_ENABLED
func (r *RegisterCtrlType) SetEnable(value RegisterCtrlFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnableMask)|(uint32(value)<<RegisterCtrlFieldEnableShift))
}

// RegisterStatusType Crystal Oscillator Status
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

type RegisterStatusFieldFreq_rangeEnumType uint8

const (
	RegisterStatusFieldFreqrangeEnum1_15mhz   RegisterStatusFieldFreq_rangeEnumType = 0x0
	RegisterStatusFieldFreqrangeEnum10_30mhz  RegisterStatusFieldFreq_rangeEnumType = 0x1
	RegisterStatusFieldFreqrangeEnum25_60mhz  RegisterStatusFieldFreq_rangeEnumType = 0x2
	RegisterStatusFieldFreqrangeEnum40_100mhz RegisterStatusFieldFreq_rangeEnumType = 0x3

	RegisterStatusFieldFreqrangeShift = 0
	RegisterStatusFieldFreqrangeMask  = 0x3
)

// GetFreqrange The current frequency range setting
func (r *RegisterStatusType) GetFreqrange() RegisterStatusFieldFreq_rangeEnumType {
	return RegisterStatusFieldFreq_rangeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldFreqrangeMask) >> RegisterStatusFieldFreqrangeShift)
}

const (
	RegisterStatusFieldEnabledShift = 12
	RegisterStatusFieldEnabledMask  = 0x1000
)

// GetEnabled Oscillator is enabled but not necessarily running and stable, resets to 0
func (r *RegisterStatusType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldEnabledMask) != 0
}

const (
	RegisterStatusFieldBadwriteShift = 24
	RegisterStatusFieldBadwriteMask  = 0x1000000
)

// GetBadwrite An invalid value has been written to CTRL_ENABLE or CTRL_FREQ_RANGE or DORMANT
func (r *RegisterStatusType) GetBadwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBadwriteMask) != 0
}

// ClearBadwrite An invalid value has been written to CTRL_ENABLE or CTRL_FREQ_RANGE or DORMANT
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

// RegisterDormantType Crystal Oscillator pause control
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

// GetDormant This is used to save power by pausing the XOSC On power-up this field is initialised to WAKE An invalid write will also select WAKE WARNING: stop the PLLs before selecting dormant mode WARNING: setup the irq before selecting dormant mode
func (r *RegisterDormantType) GetDormant() RegisterDormantFieldDormantEnumType {
	return RegisterDormantFieldDormantEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDormantFieldDormantMask) >> RegisterDormantFieldDormantShift)
}

// SetDormant This is used to save power by pausing the XOSC On power-up this field is initialised to WAKE An invalid write will also select WAKE WARNING: stop the PLLs before selecting dormant mode WARNING: setup the irq before selecting dormant mode
func (r *RegisterDormantType) SetDormant(value RegisterDormantFieldDormantEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDormantFieldDormantMask)|(uint32(value)<<RegisterDormantFieldDormantShift))
}

// RegisterStartupType Controls the startup delay
type RegisterStartupType uint32

func (r *RegisterStartupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStartupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStartupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStartupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStartupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStartupFieldDelayShift = 0
	RegisterStartupFieldDelayMask  = 0x3fff
)

// GetDelay in multiples of 256*xtal_period. The reset value of 0xc4 corresponds to approx 50 000 cycles.
func (r *RegisterStartupType) GetDelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterStartupFieldDelayMask) >> RegisterStartupFieldDelayShift)
}

// SetDelay in multiples of 256*xtal_period. The reset value of 0xc4 corresponds to approx 50 000 cycles.
func (r *RegisterStartupType) SetDelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStartupFieldDelayMask)|(uint32(value)<<RegisterStartupFieldDelayShift))
}

const (
	RegisterStartupFieldX4Shift = 20
	RegisterStartupFieldX4Mask  = 0x100000
)

// GetX4 Multiplies the startup_delay by 4, just in case. The reset value is controlled by a mask-programmable tiecell and is provided in case we are booting from XOSC and the default startup delay is insufficient
func (r *RegisterStartupType) GetX4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStartupFieldX4Mask) != 0
}

// SetX4 Multiplies the startup_delay by 4, just in case. The reset value is controlled by a mask-programmable tiecell and is provided in case we are booting from XOSC and the default startup delay is insufficient
func (r *RegisterStartupType) SetX4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStartupFieldX4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStartupFieldX4Mask)
	}
}

// RegisterCountType A down counter running at the xosc frequency which counts to zero and stops. Can be used for short software pauses when setting up time sensitive hardware. To start the counter, write a non-zero value. Reads will return 1 while the count is running and 0 when it has finished. Minimum count value is 4. Count values <4 will be treated as count value =4. Note that synchronisation to the register clock domain costs 2 register clock cycles and the counter cannot compensate for that.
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
