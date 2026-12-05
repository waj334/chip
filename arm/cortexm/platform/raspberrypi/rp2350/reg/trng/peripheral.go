//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package trng

import (
	"unsafe"
	"volatile"
)

var (
	Trng = (*_trng)(unsafe.Pointer(uintptr(0x400f0000)))
)

type _trng struct {
	_                 [256]byte
	Rngimr            RegisterRngimrType
	Rngisr            RegisterRngisrType
	Rngicr            RegisterRngicrType
	Trngconfig        RegisterTrngconfigType
	Trngvalid         RegisterTrngvalidType
	Ehrdata0          RegisterEhrdata0Type
	Ehrdata1          RegisterEhrdata1Type
	Ehrdata2          RegisterEhrdata2Type
	Ehrdata3          RegisterEhrdata3Type
	Ehrdata4          RegisterEhrdata4Type
	Ehrdata5          RegisterEhrdata5Type
	Rndsourceenable   RegisterRndsourceenableType
	Samplecnt1        RegisterSamplecnt1Type
	Autocorrstatistic RegisterAutocorrstatisticType
	Trngdebugcontrol  RegisterTrngdebugcontrolType
	_                 [4]byte
	Trngswreset       RegisterTrngswresetType
	_                 [112]byte
	Rngdebugeninput   RegisterRngdebugeninputType
	Trngbusy          RegisterTrngbusyType
	Rstbitscounter    RegisterRstbitscounterType
	Rngversion        RegisterRngversionType
	_                 [28]byte
	Rngbistcntr0      RegisterRngbistcntr0Type
	Rngbistcntr1      RegisterRngbistcntr1Type
	Rngbistcntr2      RegisterRngbistcntr2Type
}

// RegisterRngimrType Interrupt masking.
type RegisterRngimrType uint32

func (r *RegisterRngimrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRngimrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRngimrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRngimrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRngimrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRngimrFieldEhrvalidintmaskShift = 0
	RegisterRngimrFieldEhrvalidintmaskMask  = 0x1
)

// GetEhrvalidintmask Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.
func (r *RegisterRngimrType) GetEhrvalidintmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngimrFieldEhrvalidintmaskMask) != 0
}

// SetEhrvalidintmask Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.
func (r *RegisterRngimrType) SetEhrvalidintmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRngimrFieldEhrvalidintmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRngimrFieldEhrvalidintmaskMask)
	}
}

const (
	RegisterRngimrFieldAutocorrerrintmaskShift = 1
	RegisterRngimrFieldAutocorrerrintmaskMask  = 0x2
)

// GetAutocorrerrintmask Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.
func (r *RegisterRngimrType) GetAutocorrerrintmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngimrFieldAutocorrerrintmaskMask) != 0
}

// SetAutocorrerrintmask Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.
func (r *RegisterRngimrType) SetAutocorrerrintmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRngimrFieldAutocorrerrintmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRngimrFieldAutocorrerrintmaskMask)
	}
}

const (
	RegisterRngimrFieldCrngterrintmaskShift = 2
	RegisterRngimrFieldCrngterrintmaskMask  = 0x4
)

// GetCrngterrintmask Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.
func (r *RegisterRngimrType) GetCrngterrintmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngimrFieldCrngterrintmaskMask) != 0
}

// SetCrngterrintmask Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.
func (r *RegisterRngimrType) SetCrngterrintmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRngimrFieldCrngterrintmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRngimrFieldCrngterrintmaskMask)
	}
}

const (
	RegisterRngimrFieldVnerrintmaskShift = 3
	RegisterRngimrFieldVnerrintmaskMask  = 0x8
)

// GetVnerrintmask Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.
func (r *RegisterRngimrType) GetVnerrintmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngimrFieldVnerrintmaskMask) != 0
}

// SetVnerrintmask Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.
func (r *RegisterRngimrType) SetVnerrintmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRngimrFieldVnerrintmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRngimrFieldVnerrintmaskMask)
	}
}

// RegisterRngisrType RNG status register. If corresponding RNG_IMR bit is unmasked, an interrupt will be generated.
type RegisterRngisrType uint32

func (r *RegisterRngisrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRngisrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRngisrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRngisrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRngisrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRngisrFieldEhrvalidShift = 0
	RegisterRngisrFieldEhrvalidMask  = 0x1
)

// GetEhrvalid 1 indicates that 192 bits have been collected in the RNG, and are ready to be read.
func (r *RegisterRngisrType) GetEhrvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngisrFieldEhrvalidMask) != 0
}

const (
	RegisterRngisrFieldAutocorrerrShift = 1
	RegisterRngisrFieldAutocorrerrMask  = 0x2
)

// GetAutocorrerr 1 indicates Autocorrelation test failed four times in a row. When set, RNG ceases functioning until next reset.
func (r *RegisterRngisrType) GetAutocorrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngisrFieldAutocorrerrMask) != 0
}

const (
	RegisterRngisrFieldCrngterrShift = 2
	RegisterRngisrFieldCrngterrMask  = 0x4
)

// GetCrngterr 1 indicates CRNGT in the RNG test failed. Failure occurs when two consecutive blocks of 16 collected bits are equal.
func (r *RegisterRngisrType) GetCrngterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngisrFieldCrngterrMask) != 0
}

const (
	RegisterRngisrFieldVnerrShift = 3
	RegisterRngisrFieldVnerrMask  = 0x8
)

// GetVnerr 1 indicates von Neumann error. Error in von Neumann occurs if 32 consecutive collected bits are identical, ZERO or ONE.
func (r *RegisterRngisrType) GetVnerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngisrFieldVnerrMask) != 0
}

// RegisterRngicrType Interrupt/status bit clear Register.
type RegisterRngicrType uint32

func (r *RegisterRngicrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRngicrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRngicrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRngicrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRngicrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRngicrFieldEhrvalidShift = 0
	RegisterRngicrFieldEhrvalidMask  = 0x1
)

// GetEhrvalid Write 1 - clear corresponding bit in RNG_ISR.
func (r *RegisterRngicrType) GetEhrvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngicrFieldEhrvalidMask) != 0
}

// SetEhrvalid Write 1 - clear corresponding bit in RNG_ISR.
func (r *RegisterRngicrType) SetEhrvalid(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRngicrFieldEhrvalidMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRngicrFieldEhrvalidMask)
	}
}

const (
	RegisterRngicrFieldAutocorrerrShift = 1
	RegisterRngicrFieldAutocorrerrMask  = 0x2
)

// GetAutocorrerr Cannot be cleared by SW! Only RNG reset clears this bit.
func (r *RegisterRngicrType) GetAutocorrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngicrFieldAutocorrerrMask) != 0
}

// SetAutocorrerr Cannot be cleared by SW! Only RNG reset clears this bit.
func (r *RegisterRngicrType) SetAutocorrerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRngicrFieldAutocorrerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRngicrFieldAutocorrerrMask)
	}
}

const (
	RegisterRngicrFieldCrngterrShift = 2
	RegisterRngicrFieldCrngterrMask  = 0x4
)

// GetCrngterr Write 1 to clear corresponding bit in RNG_ISR.
func (r *RegisterRngicrType) GetCrngterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngicrFieldCrngterrMask) != 0
}

// SetCrngterr Write 1 to clear corresponding bit in RNG_ISR.
func (r *RegisterRngicrType) SetCrngterr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRngicrFieldCrngterrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRngicrFieldCrngterrMask)
	}
}

const (
	RegisterRngicrFieldVnerrShift = 3
	RegisterRngicrFieldVnerrMask  = 0x8
)

// GetVnerr Write 1 to clear corresponding bit in RNG_ISR.
func (r *RegisterRngicrType) GetVnerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngicrFieldVnerrMask) != 0
}

// SetVnerr Write 1 to clear corresponding bit in RNG_ISR.
func (r *RegisterRngicrType) SetVnerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRngicrFieldVnerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRngicrFieldVnerrMask)
	}
}

// RegisterTrngconfigType Selecting the inverter-chain length.
type RegisterTrngconfigType uint32

func (r *RegisterTrngconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrngconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrngconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrngconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrngconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrngconfigFieldRndsrcselShift = 0
	RegisterTrngconfigFieldRndsrcselMask  = 0x3
)

// GetRndsrcsel Selects the number of inverters (out of four possible selections) in the ring oscillator (the entropy source). Higher values select longer inverter chain lengths.
func (r *RegisterTrngconfigType) GetRndsrcsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrngconfigFieldRndsrcselMask) >> RegisterTrngconfigFieldRndsrcselShift)
}

// SetRndsrcsel Selects the number of inverters (out of four possible selections) in the ring oscillator (the entropy source). Higher values select longer inverter chain lengths.
func (r *RegisterTrngconfigType) SetRndsrcsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrngconfigFieldRndsrcselMask)|(uint32(value)<<RegisterTrngconfigFieldRndsrcselShift))
}

// RegisterTrngvalidType 192 bit collection indication.
type RegisterTrngvalidType uint32

func (r *RegisterTrngvalidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrngvalidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrngvalidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrngvalidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrngvalidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrngvalidFieldEhrvalidShift = 0
	RegisterTrngvalidFieldEhrvalidMask  = 0x1
)

// GetEhrvalid 1 indicates that collection of bits in the RNG is completed, and data can be read from EHR_DATA register.
func (r *RegisterTrngvalidType) GetEhrvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngvalidFieldEhrvalidMask) != 0
}

// RegisterEhrdata0Type RNG collected bits.
type RegisterEhrdata0Type uint32

func (r *RegisterEhrdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEhrdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEhrdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEhrdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEhrdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEhrdata0FieldEhrdata0Shift = 0
	RegisterEhrdata0FieldEhrdata0Mask  = 0xffffffff
)

// GetEhrdata0 Bits [31:0] of Entropy Holding Register (EHR) - RNG output register
func (r *RegisterEhrdata0Type) GetEhrdata0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEhrdata0FieldEhrdata0Mask) >> RegisterEhrdata0FieldEhrdata0Shift)
}

// RegisterEhrdata1Type RNG collected bits.
type RegisterEhrdata1Type uint32

func (r *RegisterEhrdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEhrdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEhrdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEhrdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEhrdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEhrdata1FieldEhrdata1Shift = 0
	RegisterEhrdata1FieldEhrdata1Mask  = 0xffffffff
)

// GetEhrdata1 Bits [63:32] of Entropy Holding Register (EHR) - RNG output register
func (r *RegisterEhrdata1Type) GetEhrdata1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEhrdata1FieldEhrdata1Mask) >> RegisterEhrdata1FieldEhrdata1Shift)
}

// RegisterEhrdata2Type RNG collected bits.
type RegisterEhrdata2Type uint32

func (r *RegisterEhrdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEhrdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEhrdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEhrdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEhrdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEhrdata2FieldEhrdata2Shift = 0
	RegisterEhrdata2FieldEhrdata2Mask  = 0xffffffff
)

// GetEhrdata2 Bits [95:64] of Entropy Holding Register (EHR) - RNG output register
func (r *RegisterEhrdata2Type) GetEhrdata2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEhrdata2FieldEhrdata2Mask) >> RegisterEhrdata2FieldEhrdata2Shift)
}

// RegisterEhrdata3Type RNG collected bits.
type RegisterEhrdata3Type uint32

func (r *RegisterEhrdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEhrdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEhrdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEhrdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEhrdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEhrdata3FieldEhrdata3Shift = 0
	RegisterEhrdata3FieldEhrdata3Mask  = 0xffffffff
)

// GetEhrdata3 Bits [127:96] of Entropy Holding Register (EHR) - RNG output register
func (r *RegisterEhrdata3Type) GetEhrdata3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEhrdata3FieldEhrdata3Mask) >> RegisterEhrdata3FieldEhrdata3Shift)
}

// RegisterEhrdata4Type RNG collected bits.
type RegisterEhrdata4Type uint32

func (r *RegisterEhrdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEhrdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEhrdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEhrdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEhrdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEhrdata4FieldEhrdata4Shift = 0
	RegisterEhrdata4FieldEhrdata4Mask  = 0xffffffff
)

// GetEhrdata4 Bits [159:128] of Entropy Holding Register (EHR) - RNG output register
func (r *RegisterEhrdata4Type) GetEhrdata4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEhrdata4FieldEhrdata4Mask) >> RegisterEhrdata4FieldEhrdata4Shift)
}

// RegisterEhrdata5Type RNG collected bits.
type RegisterEhrdata5Type uint32

func (r *RegisterEhrdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEhrdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEhrdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEhrdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEhrdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEhrdata5FieldEhrdata5Shift = 0
	RegisterEhrdata5FieldEhrdata5Mask  = 0xffffffff
)

// GetEhrdata5 Bits [191:160] of Entropy Holding Register (EHR) - RNG output register
func (r *RegisterEhrdata5Type) GetEhrdata5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEhrdata5FieldEhrdata5Mask) >> RegisterEhrdata5FieldEhrdata5Shift)
}

// RegisterRndsourceenableType Enable signal for the random source.
type RegisterRndsourceenableType uint32

func (r *RegisterRndsourceenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRndsourceenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRndsourceenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRndsourceenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRndsourceenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRndsourceenableFieldRndsrcenShift = 0
	RegisterRndsourceenableFieldRndsrcenMask  = 0x1
)

// GetRndsrcen * 1 - entropy source is enabled. * 0 - entropy source is disabled
func (r *RegisterRndsourceenableType) GetRndsrcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRndsourceenableFieldRndsrcenMask) != 0
}

// SetRndsrcen * 1 - entropy source is enabled. * 0 - entropy source is disabled
func (r *RegisterRndsourceenableType) SetRndsrcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRndsourceenableFieldRndsrcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRndsourceenableFieldRndsrcenMask)
	}
}

// RegisterSamplecnt1Type Counts clocks between sampling of random bit.
type RegisterSamplecnt1Type uint32

func (r *RegisterSamplecnt1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSamplecnt1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSamplecnt1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSamplecnt1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSamplecnt1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSamplecnt1FieldSamplecntr1Shift = 0
	RegisterSamplecnt1FieldSamplecntr1Mask  = 0xffffffff
)

// GetSamplecntr1 Sets the number of rng_clk cycles between two consecutive ring oscillator samples. Note: If the von Neumann decorrelator is bypassed, the minimum value for sample counter must not be less than seventeen
func (r *RegisterSamplecnt1Type) GetSamplecntr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSamplecnt1FieldSamplecntr1Mask) >> RegisterSamplecnt1FieldSamplecntr1Shift)
}

// SetSamplecntr1 Sets the number of rng_clk cycles between two consecutive ring oscillator samples. Note: If the von Neumann decorrelator is bypassed, the minimum value for sample counter must not be less than seventeen
func (r *RegisterSamplecnt1Type) SetSamplecntr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplecnt1FieldSamplecntr1Mask)|(uint32(value)<<RegisterSamplecnt1FieldSamplecntr1Shift))
}

// RegisterAutocorrstatisticType Statistics about autocorrelation test activations.
type RegisterAutocorrstatisticType uint32

func (r *RegisterAutocorrstatisticType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAutocorrstatisticType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAutocorrstatisticType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAutocorrstatisticType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAutocorrstatisticType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAutocorrstatisticFieldAutocorrtrysShift = 0
	RegisterAutocorrstatisticFieldAutocorrtrysMask  = 0x3fff
)

// GetAutocorrtrys Count each time an autocorrelation test starts. Any write to the register reset the counter. Stop collecting statistic if one of the counters reached the limit.
func (r *RegisterAutocorrstatisticType) GetAutocorrtrys() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAutocorrstatisticFieldAutocorrtrysMask) >> RegisterAutocorrstatisticFieldAutocorrtrysShift)
}

// SetAutocorrtrys Count each time an autocorrelation test starts. Any write to the register reset the counter. Stop collecting statistic if one of the counters reached the limit.
func (r *RegisterAutocorrstatisticType) SetAutocorrtrys(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAutocorrstatisticFieldAutocorrtrysMask)|(uint32(value)<<RegisterAutocorrstatisticFieldAutocorrtrysShift))
}

const (
	RegisterAutocorrstatisticFieldAutocorrfailsShift = 14
	RegisterAutocorrstatisticFieldAutocorrfailsMask  = 0x3fc000
)

// GetAutocorrfails Count each time an autocorrelation test fails. Any write to the register reset the counter. Stop collecting statistic if one of the counters reached the limit.
func (r *RegisterAutocorrstatisticType) GetAutocorrfails() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAutocorrstatisticFieldAutocorrfailsMask) >> RegisterAutocorrstatisticFieldAutocorrfailsShift)
}

// SetAutocorrfails Count each time an autocorrelation test fails. Any write to the register reset the counter. Stop collecting statistic if one of the counters reached the limit.
func (r *RegisterAutocorrstatisticType) SetAutocorrfails(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAutocorrstatisticFieldAutocorrfailsMask)|(uint32(value)<<RegisterAutocorrstatisticFieldAutocorrfailsShift))
}

// RegisterTrngdebugcontrolType Debug register.
type RegisterTrngdebugcontrolType uint32

func (r *RegisterTrngdebugcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrngdebugcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrngdebugcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrngdebugcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrngdebugcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrngdebugcontrolFieldVncbypassShift = 1
	RegisterTrngdebugcontrolFieldVncbypassMask  = 0x2
)

// GetVncbypass When set, the Von-Neuman balancer is bypassed (including the 32 consecutive bits test). N/A
func (r *RegisterTrngdebugcontrolType) GetVncbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngdebugcontrolFieldVncbypassMask) != 0
}

// SetVncbypass When set, the Von-Neuman balancer is bypassed (including the 32 consecutive bits test). N/A
func (r *RegisterTrngdebugcontrolType) SetVncbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngdebugcontrolFieldVncbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngdebugcontrolFieldVncbypassMask)
	}
}

const (
	RegisterTrngdebugcontrolFieldTrngcrngtbypassShift = 2
	RegisterTrngdebugcontrolFieldTrngcrngtbypassMask  = 0x4
)

// GetTrngcrngtbypass When set, the CRNGT test in the RNG is bypassed.
func (r *RegisterTrngdebugcontrolType) GetTrngcrngtbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngdebugcontrolFieldTrngcrngtbypassMask) != 0
}

// SetTrngcrngtbypass When set, the CRNGT test in the RNG is bypassed.
func (r *RegisterTrngdebugcontrolType) SetTrngcrngtbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngdebugcontrolFieldTrngcrngtbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngdebugcontrolFieldTrngcrngtbypassMask)
	}
}

const (
	RegisterTrngdebugcontrolFieldAutocorrelatebypassShift = 3
	RegisterTrngdebugcontrolFieldAutocorrelatebypassMask  = 0x8
)

// GetAutocorrelatebypass When set, the autocorrelation test in the TRNG module is bypassed.
func (r *RegisterTrngdebugcontrolType) GetAutocorrelatebypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngdebugcontrolFieldAutocorrelatebypassMask) != 0
}

// SetAutocorrelatebypass When set, the autocorrelation test in the TRNG module is bypassed.
func (r *RegisterTrngdebugcontrolType) SetAutocorrelatebypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngdebugcontrolFieldAutocorrelatebypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngdebugcontrolFieldAutocorrelatebypassMask)
	}
}

// RegisterTrngswresetType Generate internal SW reset within the RNG block.
type RegisterTrngswresetType uint32

func (r *RegisterTrngswresetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrngswresetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrngswresetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrngswresetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrngswresetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrngswresetFieldTrngswresetShift = 0
	RegisterTrngswresetFieldTrngswresetMask  = 0x1
)

// GetTrngswreset Writing 1 to this register causes an internal RNG reset.
func (r *RegisterTrngswresetType) GetTrngswreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngswresetFieldTrngswresetMask) != 0
}

// SetTrngswreset Writing 1 to this register causes an internal RNG reset.
func (r *RegisterTrngswresetType) SetTrngswreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngswresetFieldTrngswresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngswresetFieldTrngswresetMask)
	}
}

// RegisterRngdebugeninputType Enable the RNG debug mode
type RegisterRngdebugeninputType uint32

func (r *RegisterRngdebugeninputType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRngdebugeninputType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRngdebugeninputType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRngdebugeninputType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRngdebugeninputType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRngdebugeninputFieldRngdebugenShift = 0
	RegisterRngdebugeninputFieldRngdebugenMask  = 0x1
)

// GetRngdebugen * 1 - debug mode is enabled. * 0 - debug mode is disabled
func (r *RegisterRngdebugeninputType) GetRngdebugen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngdebugeninputFieldRngdebugenMask) != 0
}

// SetRngdebugen * 1 - debug mode is enabled. * 0 - debug mode is disabled
func (r *RegisterRngdebugeninputType) SetRngdebugen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRngdebugeninputFieldRngdebugenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRngdebugeninputFieldRngdebugenMask)
	}
}

// RegisterTrngbusyType RNG Busy indication.
type RegisterTrngbusyType uint32

func (r *RegisterTrngbusyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrngbusyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrngbusyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrngbusyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrngbusyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrngbusyFieldTrngbusyShift = 0
	RegisterTrngbusyFieldTrngbusyMask  = 0x1
)

// GetTrngbusy Reflects rng_busy status.
func (r *RegisterTrngbusyType) GetTrngbusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngbusyFieldTrngbusyMask) != 0
}

// RegisterRstbitscounterType Reset the counter of collected bits in the RNG.
type RegisterRstbitscounterType uint32

func (r *RegisterRstbitscounterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRstbitscounterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRstbitscounterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRstbitscounterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRstbitscounterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRstbitscounterFieldRstbitscounterShift = 0
	RegisterRstbitscounterFieldRstbitscounterMask  = 0x1
)

// GetRstbitscounter Writing any value to this address will reset the bits counter and RNG valid registers. RND_SORCE_ENABLE register must be unset in order for the reset to take place.
func (r *RegisterRstbitscounterType) GetRstbitscounter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstbitscounterFieldRstbitscounterMask) != 0
}

// SetRstbitscounter Writing any value to this address will reset the bits counter and RNG valid registers. RND_SORCE_ENABLE register must be unset in order for the reset to take place.
func (r *RegisterRstbitscounterType) SetRstbitscounter(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstbitscounterFieldRstbitscounterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstbitscounterFieldRstbitscounterMask)
	}
}

// RegisterRngversionType Displays the version settings of the TRNG.
type RegisterRngversionType uint32

func (r *RegisterRngversionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRngversionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRngversionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRngversionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRngversionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRngversionFieldEhrwidth192Shift = 0
	RegisterRngversionFieldEhrwidth192Mask  = 0x1
)

// GetEhrwidth192 * 1 - 192-bit EHR. * 0 - 128-bit EHR
func (r *RegisterRngversionType) GetEhrwidth192() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngversionFieldEhrwidth192Mask) != 0
}

const (
	RegisterRngversionFieldCrngtexistsShift = 1
	RegisterRngversionFieldCrngtexistsMask  = 0x2
)

// GetCrngtexists * 1 - Exists. * 0 - Does not exist
func (r *RegisterRngversionType) GetCrngtexists() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngversionFieldCrngtexistsMask) != 0
}

const (
	RegisterRngversionFieldAutocorrexistsShift = 2
	RegisterRngversionFieldAutocorrexistsMask  = 0x4
)

// GetAutocorrexists * 1 - Exists. * 0 - Does not exist
func (r *RegisterRngversionType) GetAutocorrexists() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngversionFieldAutocorrexistsMask) != 0
}

const (
	RegisterRngversionFieldTrngtestsbypassenShift = 3
	RegisterRngversionFieldTrngtestsbypassenMask  = 0x8
)

// GetTrngtestsbypassen * 1 - Exists. * 0 - Does not exist
func (r *RegisterRngversionType) GetTrngtestsbypassen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngversionFieldTrngtestsbypassenMask) != 0
}

const (
	RegisterRngversionFieldPrngexistsShift = 4
	RegisterRngversionFieldPrngexistsMask  = 0x10
)

// GetPrngexists * 1 - Exists. * 0 - Does not exist
func (r *RegisterRngversionType) GetPrngexists() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngversionFieldPrngexistsMask) != 0
}

const (
	RegisterRngversionFieldKatexistsShift = 5
	RegisterRngversionFieldKatexistsMask  = 0x20
)

// GetKatexists * 1 - Exists. * 0 - Does not exist
func (r *RegisterRngversionType) GetKatexists() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngversionFieldKatexistsMask) != 0
}

const (
	RegisterRngversionFieldReseedingexistsShift = 6
	RegisterRngversionFieldReseedingexistsMask  = 0x40
)

// GetReseedingexists * 1 - Exists. * 0 - Does not exist
func (r *RegisterRngversionType) GetReseedingexists() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngversionFieldReseedingexistsMask) != 0
}

const (
	RegisterRngversionFieldRnguse5sboxesShift = 7
	RegisterRngversionFieldRnguse5sboxesMask  = 0x80
)

// GetRnguse5sboxes * 1 - 5 SBOX AES. * 0 - 20 SBOX AES
func (r *RegisterRngversionType) GetRnguse5sboxes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRngversionFieldRnguse5sboxesMask) != 0
}

// RegisterRngbistcntr0Type Collected BIST results.
type RegisterRngbistcntr0Type uint32

func (r *RegisterRngbistcntr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRngbistcntr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRngbistcntr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRngbistcntr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRngbistcntr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRngbistcntr0FieldRosccntrvalShift = 0
	RegisterRngbistcntr0FieldRosccntrvalMask  = 0x3fffff
)

// GetRosccntrval Reflects the results of RNG BIST counter.
func (r *RegisterRngbistcntr0Type) GetRosccntrval() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRngbistcntr0FieldRosccntrvalMask) >> RegisterRngbistcntr0FieldRosccntrvalShift)
}

// RegisterRngbistcntr1Type Collected BIST results.
type RegisterRngbistcntr1Type uint32

func (r *RegisterRngbistcntr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRngbistcntr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRngbistcntr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRngbistcntr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRngbistcntr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRngbistcntr1FieldRosccntrvalShift = 0
	RegisterRngbistcntr1FieldRosccntrvalMask  = 0x3fffff
)

// GetRosccntrval Reflects the results of RNG BIST counter.
func (r *RegisterRngbistcntr1Type) GetRosccntrval() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRngbistcntr1FieldRosccntrvalMask) >> RegisterRngbistcntr1FieldRosccntrvalShift)
}

// RegisterRngbistcntr2Type Collected BIST results.
type RegisterRngbistcntr2Type uint32

func (r *RegisterRngbistcntr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRngbistcntr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRngbistcntr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRngbistcntr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRngbistcntr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRngbistcntr2FieldRosccntrvalShift = 0
	RegisterRngbistcntr2FieldRosccntrvalMask  = 0x3fffff
)

// GetRosccntrval Reflects the results of RNG BIST counter.
func (r *RegisterRngbistcntr2Type) GetRosccntrval() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRngbistcntr2FieldRosccntrvalMask) >> RegisterRngbistcntr2FieldRosccntrvalShift)
}
