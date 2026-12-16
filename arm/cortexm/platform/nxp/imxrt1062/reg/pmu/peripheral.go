//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package pmu

import (
	"unsafe"
	"volatile"
)

var (
	Pmu = (*_pmu)(unsafe.Pointer(uintptr(0x400d8000)))
)

type _pmu struct {
	_          [272]byte
	Reg1p1     RegisterReg1p1Type
	Reg1p1set  RegisterReg1p1setType
	Reg1p1clr  RegisterReg1p1clrType
	Reg1p1tog  RegisterReg1p1togType
	Reg3p0     RegisterReg3p0Type
	Reg3p0set  RegisterReg3p0setType
	Reg3p0clr  RegisterReg3p0clrType
	Reg3p0tog  RegisterReg3p0togType
	Reg2p5     RegisterReg2p5Type
	Reg2p5set  RegisterReg2p5setType
	Reg2p5clr  RegisterReg2p5clrType
	Reg2p5tog  RegisterReg2p5togType
	Regcore    RegisterRegcoreType
	Regcoreset RegisterRegcoresetType
	Regcoreclr RegisterRegcoreclrType
	Regcoretog RegisterRegcoretogType
	Misc0      RegisterMisc0Type
	Misc0set   RegisterMisc0setType
	Misc0clr   RegisterMisc0clrType
	Misc0tog   RegisterMisc0togType
	Misc1      RegisterMisc1Type
	Misc1set   RegisterMisc1setType
	Misc1clr   RegisterMisc1clrType
	Misc1tog   RegisterMisc1togType
	Misc2      RegisterMisc2Type
	Misc2set   RegisterMisc2setType
	Misc2clr   RegisterMisc2clrType
	Misc2tog   RegisterMisc2togType
}

// RegisterReg1p1Type Regulator 1P1 Register
type RegisterReg1p1Type uint32

func (r *RegisterReg1p1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg1p1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg1p1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg1p1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg1p1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg1p1FieldEnablelinregShift = 0
	RegisterReg1p1FieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg1p1Type) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg1p1Type) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1FieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1FieldEnablelinregMask)
	}
}

const (
	RegisterReg1p1FieldEnableboShift = 1
	RegisterReg1p1FieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg1p1Type) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg1p1Type) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1FieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1FieldEnableboMask)
	}
}

const (
	RegisterReg1p1FieldEnableilimitShift = 2
	RegisterReg1p1FieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg1p1Type) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg1p1Type) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1FieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1FieldEnableilimitMask)
	}
}

const (
	RegisterReg1p1FieldEnablepulldownShift = 3
	RegisterReg1p1FieldEnablepulldownMask  = 0x8
)

// GetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg1p1Type) GetEnablepulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldEnablepulldownMask) != 0
}

// SetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg1p1Type) SetEnablepulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1FieldEnablepulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1FieldEnablepulldownMask)
	}
}

const (
	RegisterReg1p1FieldBooffsetShift = 4
	RegisterReg1p1FieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg1p1Type) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldBooffsetMask) >> RegisterReg1p1FieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg1p1Type) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1FieldBooffsetMask)|(uint32(value)<<RegisterReg1p1FieldBooffsetShift))
}

type RegisterReg1p1FieldOutput_trgEnumType uint8

const (
	// RegisterReg1p1FieldOutputtrgEnumOutput_trg_4 0.8V
	RegisterReg1p1FieldOutputtrgEnumOutput_trg_4 RegisterReg1p1FieldOutput_trgEnumType = 0x4

	// RegisterReg1p1FieldOutputtrgEnumOutput_trg_16 1.1V
	RegisterReg1p1FieldOutputtrgEnumOutput_trg_16 RegisterReg1p1FieldOutput_trgEnumType = 0x10

	RegisterReg1p1FieldOutputtrgShift = 8
	RegisterReg1p1FieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg1p1Type) GetOutputtrg() RegisterReg1p1FieldOutput_trgEnumType {
	return RegisterReg1p1FieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldOutputtrgMask) >> RegisterReg1p1FieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg1p1Type) SetOutputtrg(value RegisterReg1p1FieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1FieldOutputtrgMask)|(uint32(value)<<RegisterReg1p1FieldOutputtrgShift))
}

const (
	RegisterReg1p1FieldBovdd1p1Shift = 16
	RegisterReg1p1FieldBovdd1p1Mask  = 0x10000
)

// GetBovdd1p1 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg1p1Type) GetBovdd1p1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldBovdd1p1Mask) != 0
}

const (
	RegisterReg1p1FieldOkvdd1p1Shift = 17
	RegisterReg1p1FieldOkvdd1p1Mask  = 0x20000
)

// GetOkvdd1p1 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg1p1Type) GetOkvdd1p1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldOkvdd1p1Mask) != 0
}

const (
	RegisterReg1p1FieldEnableweaklinregShift = 18
	RegisterReg1p1FieldEnableweaklinregMask  = 0x40000
)

// GetEnableweaklinreg Enables the weak 1p1 regulator
func (r *RegisterReg1p1Type) GetEnableweaklinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldEnableweaklinregMask) != 0
}

// SetEnableweaklinreg Enables the weak 1p1 regulator
func (r *RegisterReg1p1Type) SetEnableweaklinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1FieldEnableweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1FieldEnableweaklinregMask)
	}
}

type RegisterReg1p1FieldSelref_weak_linregEnumType bool

const (
	// RegisterReg1p1FieldSelrefweaklinregEnumSelref_weak_linreg_0 Weak-linreg output tracks low-power-bandgap voltage
	RegisterReg1p1FieldSelrefweaklinregEnumSelref_weak_linreg_0 RegisterReg1p1FieldSelref_weak_linregEnumType = false

	// RegisterReg1p1FieldSelrefweaklinregEnumSelref_weak_linreg_1 Weak-linreg output tracks VDD_SOC_IN voltage
	RegisterReg1p1FieldSelrefweaklinregEnumSelref_weak_linreg_1 RegisterReg1p1FieldSelref_weak_linregEnumType = true

	RegisterReg1p1FieldSelrefweaklinregShift = 19
	RegisterReg1p1FieldSelrefweaklinregMask  = 0x80000
)

// GetSelrefweaklinreg Selects the source for the reference voltage of the weak 1p1 regulator.
func (r *RegisterReg1p1Type) GetSelrefweaklinreg() RegisterReg1p1FieldSelref_weak_linregEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1FieldSelrefweaklinregMask) != 0
}

// SetSelrefweaklinreg Selects the source for the reference voltage of the weak 1p1 regulator.
func (r *RegisterReg1p1Type) SetSelrefweaklinreg(value RegisterReg1p1FieldSelref_weak_linregEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1FieldSelrefweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1FieldSelrefweaklinregMask)
	}
}

// RegisterReg1p1setType Regulator 1P1 Register
type RegisterReg1p1setType uint32

func (r *RegisterReg1p1setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg1p1setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg1p1setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg1p1setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg1p1setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg1p1setFieldEnablelinregShift = 0
	RegisterReg1p1setFieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg1p1setType) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg1p1setType) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1setFieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1setFieldEnablelinregMask)
	}
}

const (
	RegisterReg1p1setFieldEnableboShift = 1
	RegisterReg1p1setFieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg1p1setType) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg1p1setType) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1setFieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1setFieldEnableboMask)
	}
}

const (
	RegisterReg1p1setFieldEnableilimitShift = 2
	RegisterReg1p1setFieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg1p1setType) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg1p1setType) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1setFieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1setFieldEnableilimitMask)
	}
}

const (
	RegisterReg1p1setFieldEnablepulldownShift = 3
	RegisterReg1p1setFieldEnablepulldownMask  = 0x8
)

// GetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg1p1setType) GetEnablepulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldEnablepulldownMask) != 0
}

// SetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg1p1setType) SetEnablepulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1setFieldEnablepulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1setFieldEnablepulldownMask)
	}
}

const (
	RegisterReg1p1setFieldBooffsetShift = 4
	RegisterReg1p1setFieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg1p1setType) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldBooffsetMask) >> RegisterReg1p1setFieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg1p1setType) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1setFieldBooffsetMask)|(uint32(value)<<RegisterReg1p1setFieldBooffsetShift))
}

type RegisterReg1p1setFieldOutput_trgEnumType uint8

const (
	// RegisterReg1p1setFieldOutputtrgEnumOutput_trg_4 0.8V
	RegisterReg1p1setFieldOutputtrgEnumOutput_trg_4 RegisterReg1p1setFieldOutput_trgEnumType = 0x4

	// RegisterReg1p1setFieldOutputtrgEnumOutput_trg_16 1.1V
	RegisterReg1p1setFieldOutputtrgEnumOutput_trg_16 RegisterReg1p1setFieldOutput_trgEnumType = 0x10

	RegisterReg1p1setFieldOutputtrgShift = 8
	RegisterReg1p1setFieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg1p1setType) GetOutputtrg() RegisterReg1p1setFieldOutput_trgEnumType {
	return RegisterReg1p1setFieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldOutputtrgMask) >> RegisterReg1p1setFieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg1p1setType) SetOutputtrg(value RegisterReg1p1setFieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1setFieldOutputtrgMask)|(uint32(value)<<RegisterReg1p1setFieldOutputtrgShift))
}

const (
	RegisterReg1p1setFieldBovdd1p1Shift = 16
	RegisterReg1p1setFieldBovdd1p1Mask  = 0x10000
)

// GetBovdd1p1 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg1p1setType) GetBovdd1p1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldBovdd1p1Mask) != 0
}

const (
	RegisterReg1p1setFieldOkvdd1p1Shift = 17
	RegisterReg1p1setFieldOkvdd1p1Mask  = 0x20000
)

// GetOkvdd1p1 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg1p1setType) GetOkvdd1p1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldOkvdd1p1Mask) != 0
}

const (
	RegisterReg1p1setFieldEnableweaklinregShift = 18
	RegisterReg1p1setFieldEnableweaklinregMask  = 0x40000
)

// GetEnableweaklinreg Enables the weak 1p1 regulator
func (r *RegisterReg1p1setType) GetEnableweaklinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldEnableweaklinregMask) != 0
}

// SetEnableweaklinreg Enables the weak 1p1 regulator
func (r *RegisterReg1p1setType) SetEnableweaklinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1setFieldEnableweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1setFieldEnableweaklinregMask)
	}
}

type RegisterReg1p1setFieldSelref_weak_linregEnumType bool

const (
	// RegisterReg1p1setFieldSelrefweaklinregEnumSelref_weak_linreg_0 Weak-linreg output tracks low-power-bandgap voltage
	RegisterReg1p1setFieldSelrefweaklinregEnumSelref_weak_linreg_0 RegisterReg1p1setFieldSelref_weak_linregEnumType = false

	// RegisterReg1p1setFieldSelrefweaklinregEnumSelref_weak_linreg_1 Weak-linreg output tracks VDD_SOC_IN voltage
	RegisterReg1p1setFieldSelrefweaklinregEnumSelref_weak_linreg_1 RegisterReg1p1setFieldSelref_weak_linregEnumType = true

	RegisterReg1p1setFieldSelrefweaklinregShift = 19
	RegisterReg1p1setFieldSelrefweaklinregMask  = 0x80000
)

// GetSelrefweaklinreg Selects the source for the reference voltage of the weak 1p1 regulator.
func (r *RegisterReg1p1setType) GetSelrefweaklinreg() RegisterReg1p1setFieldSelref_weak_linregEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1setFieldSelrefweaklinregMask) != 0
}

// SetSelrefweaklinreg Selects the source for the reference voltage of the weak 1p1 regulator.
func (r *RegisterReg1p1setType) SetSelrefweaklinreg(value RegisterReg1p1setFieldSelref_weak_linregEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1setFieldSelrefweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1setFieldSelrefweaklinregMask)
	}
}

// RegisterReg1p1clrType Regulator 1P1 Register
type RegisterReg1p1clrType uint32

func (r *RegisterReg1p1clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg1p1clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg1p1clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg1p1clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg1p1clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg1p1clrFieldEnablelinregShift = 0
	RegisterReg1p1clrFieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg1p1clrType) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg1p1clrType) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1clrFieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1clrFieldEnablelinregMask)
	}
}

const (
	RegisterReg1p1clrFieldEnableboShift = 1
	RegisterReg1p1clrFieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg1p1clrType) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg1p1clrType) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1clrFieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1clrFieldEnableboMask)
	}
}

const (
	RegisterReg1p1clrFieldEnableilimitShift = 2
	RegisterReg1p1clrFieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg1p1clrType) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg1p1clrType) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1clrFieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1clrFieldEnableilimitMask)
	}
}

const (
	RegisterReg1p1clrFieldEnablepulldownShift = 3
	RegisterReg1p1clrFieldEnablepulldownMask  = 0x8
)

// GetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg1p1clrType) GetEnablepulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldEnablepulldownMask) != 0
}

// SetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg1p1clrType) SetEnablepulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1clrFieldEnablepulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1clrFieldEnablepulldownMask)
	}
}

const (
	RegisterReg1p1clrFieldBooffsetShift = 4
	RegisterReg1p1clrFieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg1p1clrType) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldBooffsetMask) >> RegisterReg1p1clrFieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg1p1clrType) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1clrFieldBooffsetMask)|(uint32(value)<<RegisterReg1p1clrFieldBooffsetShift))
}

type RegisterReg1p1clrFieldOutput_trgEnumType uint8

const (
	// RegisterReg1p1clrFieldOutputtrgEnumOutput_trg_4 0.8V
	RegisterReg1p1clrFieldOutputtrgEnumOutput_trg_4 RegisterReg1p1clrFieldOutput_trgEnumType = 0x4

	// RegisterReg1p1clrFieldOutputtrgEnumOutput_trg_16 1.1V
	RegisterReg1p1clrFieldOutputtrgEnumOutput_trg_16 RegisterReg1p1clrFieldOutput_trgEnumType = 0x10

	RegisterReg1p1clrFieldOutputtrgShift = 8
	RegisterReg1p1clrFieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg1p1clrType) GetOutputtrg() RegisterReg1p1clrFieldOutput_trgEnumType {
	return RegisterReg1p1clrFieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldOutputtrgMask) >> RegisterReg1p1clrFieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg1p1clrType) SetOutputtrg(value RegisterReg1p1clrFieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1clrFieldOutputtrgMask)|(uint32(value)<<RegisterReg1p1clrFieldOutputtrgShift))
}

const (
	RegisterReg1p1clrFieldBovdd1p1Shift = 16
	RegisterReg1p1clrFieldBovdd1p1Mask  = 0x10000
)

// GetBovdd1p1 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg1p1clrType) GetBovdd1p1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldBovdd1p1Mask) != 0
}

const (
	RegisterReg1p1clrFieldOkvdd1p1Shift = 17
	RegisterReg1p1clrFieldOkvdd1p1Mask  = 0x20000
)

// GetOkvdd1p1 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg1p1clrType) GetOkvdd1p1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldOkvdd1p1Mask) != 0
}

const (
	RegisterReg1p1clrFieldEnableweaklinregShift = 18
	RegisterReg1p1clrFieldEnableweaklinregMask  = 0x40000
)

// GetEnableweaklinreg Enables the weak 1p1 regulator
func (r *RegisterReg1p1clrType) GetEnableweaklinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldEnableweaklinregMask) != 0
}

// SetEnableweaklinreg Enables the weak 1p1 regulator
func (r *RegisterReg1p1clrType) SetEnableweaklinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1clrFieldEnableweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1clrFieldEnableweaklinregMask)
	}
}

type RegisterReg1p1clrFieldSelref_weak_linregEnumType bool

const (
	// RegisterReg1p1clrFieldSelrefweaklinregEnumSelref_weak_linreg_0 Weak-linreg output tracks low-power-bandgap voltage
	RegisterReg1p1clrFieldSelrefweaklinregEnumSelref_weak_linreg_0 RegisterReg1p1clrFieldSelref_weak_linregEnumType = false

	// RegisterReg1p1clrFieldSelrefweaklinregEnumSelref_weak_linreg_1 Weak-linreg output tracks VDD_SOC_IN voltage
	RegisterReg1p1clrFieldSelrefweaklinregEnumSelref_weak_linreg_1 RegisterReg1p1clrFieldSelref_weak_linregEnumType = true

	RegisterReg1p1clrFieldSelrefweaklinregShift = 19
	RegisterReg1p1clrFieldSelrefweaklinregMask  = 0x80000
)

// GetSelrefweaklinreg Selects the source for the reference voltage of the weak 1p1 regulator.
func (r *RegisterReg1p1clrType) GetSelrefweaklinreg() RegisterReg1p1clrFieldSelref_weak_linregEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1clrFieldSelrefweaklinregMask) != 0
}

// SetSelrefweaklinreg Selects the source for the reference voltage of the weak 1p1 regulator.
func (r *RegisterReg1p1clrType) SetSelrefweaklinreg(value RegisterReg1p1clrFieldSelref_weak_linregEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1clrFieldSelrefweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1clrFieldSelrefweaklinregMask)
	}
}

// RegisterReg1p1togType Regulator 1P1 Register
type RegisterReg1p1togType uint32

func (r *RegisterReg1p1togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg1p1togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg1p1togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg1p1togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg1p1togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg1p1togFieldEnablelinregShift = 0
	RegisterReg1p1togFieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg1p1togType) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg1p1togType) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1togFieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1togFieldEnablelinregMask)
	}
}

const (
	RegisterReg1p1togFieldEnableboShift = 1
	RegisterReg1p1togFieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg1p1togType) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg1p1togType) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1togFieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1togFieldEnableboMask)
	}
}

const (
	RegisterReg1p1togFieldEnableilimitShift = 2
	RegisterReg1p1togFieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg1p1togType) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg1p1togType) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1togFieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1togFieldEnableilimitMask)
	}
}

const (
	RegisterReg1p1togFieldEnablepulldownShift = 3
	RegisterReg1p1togFieldEnablepulldownMask  = 0x8
)

// GetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg1p1togType) GetEnablepulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldEnablepulldownMask) != 0
}

// SetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg1p1togType) SetEnablepulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1togFieldEnablepulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1togFieldEnablepulldownMask)
	}
}

const (
	RegisterReg1p1togFieldBooffsetShift = 4
	RegisterReg1p1togFieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg1p1togType) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldBooffsetMask) >> RegisterReg1p1togFieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg1p1togType) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1togFieldBooffsetMask)|(uint32(value)<<RegisterReg1p1togFieldBooffsetShift))
}

type RegisterReg1p1togFieldOutput_trgEnumType uint8

const (
	// RegisterReg1p1togFieldOutputtrgEnumOutput_trg_4 0.8V
	RegisterReg1p1togFieldOutputtrgEnumOutput_trg_4 RegisterReg1p1togFieldOutput_trgEnumType = 0x4

	// RegisterReg1p1togFieldOutputtrgEnumOutput_trg_16 1.1V
	RegisterReg1p1togFieldOutputtrgEnumOutput_trg_16 RegisterReg1p1togFieldOutput_trgEnumType = 0x10

	RegisterReg1p1togFieldOutputtrgShift = 8
	RegisterReg1p1togFieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg1p1togType) GetOutputtrg() RegisterReg1p1togFieldOutput_trgEnumType {
	return RegisterReg1p1togFieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldOutputtrgMask) >> RegisterReg1p1togFieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg1p1togType) SetOutputtrg(value RegisterReg1p1togFieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1togFieldOutputtrgMask)|(uint32(value)<<RegisterReg1p1togFieldOutputtrgShift))
}

const (
	RegisterReg1p1togFieldBovdd1p1Shift = 16
	RegisterReg1p1togFieldBovdd1p1Mask  = 0x10000
)

// GetBovdd1p1 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg1p1togType) GetBovdd1p1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldBovdd1p1Mask) != 0
}

const (
	RegisterReg1p1togFieldOkvdd1p1Shift = 17
	RegisterReg1p1togFieldOkvdd1p1Mask  = 0x20000
)

// GetOkvdd1p1 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg1p1togType) GetOkvdd1p1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldOkvdd1p1Mask) != 0
}

const (
	RegisterReg1p1togFieldEnableweaklinregShift = 18
	RegisterReg1p1togFieldEnableweaklinregMask  = 0x40000
)

// GetEnableweaklinreg Enables the weak 1p1 regulator
func (r *RegisterReg1p1togType) GetEnableweaklinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldEnableweaklinregMask) != 0
}

// SetEnableweaklinreg Enables the weak 1p1 regulator
func (r *RegisterReg1p1togType) SetEnableweaklinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1togFieldEnableweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1togFieldEnableweaklinregMask)
	}
}

type RegisterReg1p1togFieldSelref_weak_linregEnumType bool

const (
	// RegisterReg1p1togFieldSelrefweaklinregEnumSelref_weak_linreg_0 Weak-linreg output tracks low-power-bandgap voltage
	RegisterReg1p1togFieldSelrefweaklinregEnumSelref_weak_linreg_0 RegisterReg1p1togFieldSelref_weak_linregEnumType = false

	// RegisterReg1p1togFieldSelrefweaklinregEnumSelref_weak_linreg_1 Weak-linreg output tracks VDD_SOC_IN voltage
	RegisterReg1p1togFieldSelrefweaklinregEnumSelref_weak_linreg_1 RegisterReg1p1togFieldSelref_weak_linregEnumType = true

	RegisterReg1p1togFieldSelrefweaklinregShift = 19
	RegisterReg1p1togFieldSelrefweaklinregMask  = 0x80000
)

// GetSelrefweaklinreg Selects the source for the reference voltage of the weak 1p1 regulator.
func (r *RegisterReg1p1togType) GetSelrefweaklinreg() RegisterReg1p1togFieldSelref_weak_linregEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1p1togFieldSelrefweaklinregMask) != 0
}

// SetSelrefweaklinreg Selects the source for the reference voltage of the weak 1p1 regulator.
func (r *RegisterReg1p1togType) SetSelrefweaklinreg(value RegisterReg1p1togFieldSelref_weak_linregEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1p1togFieldSelrefweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1p1togFieldSelrefweaklinregMask)
	}
}

// RegisterReg3p0Type Regulator 3P0 Register
type RegisterReg3p0Type uint32

func (r *RegisterReg3p0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg3p0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg3p0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg3p0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg3p0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg3p0FieldEnablelinregShift = 0
	RegisterReg3p0FieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output to be set by the programmed target voltage setting and internal bandgap reference
func (r *RegisterReg3p0Type) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0FieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output to be set by the programmed target voltage setting and internal bandgap reference
func (r *RegisterReg3p0Type) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0FieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0FieldEnablelinregMask)
	}
}

const (
	RegisterReg3p0FieldEnableboShift = 1
	RegisterReg3p0FieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg3p0Type) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0FieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg3p0Type) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0FieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0FieldEnableboMask)
	}
}

const (
	RegisterReg3p0FieldEnableilimitShift = 2
	RegisterReg3p0FieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg3p0Type) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0FieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg3p0Type) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0FieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0FieldEnableilimitMask)
	}
}

const (
	RegisterReg3p0FieldBooffsetShift = 4
	RegisterReg3p0FieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg3p0Type) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0FieldBooffsetMask) >> RegisterReg3p0FieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg3p0Type) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0FieldBooffsetMask)|(uint32(value)<<RegisterReg3p0FieldBooffsetShift))
}

type RegisterReg3p0FieldVbus_selEnumType bool

const (
	// RegisterReg3p0FieldVbusselEnumUsb_otg2_vbus Utilize VBUS OTG2 power
	RegisterReg3p0FieldVbusselEnumUsb_otg2_vbus RegisterReg3p0FieldVbus_selEnumType = false

	// RegisterReg3p0FieldVbusselEnumUsb_otg1_vbus Utilize VBUS OTG1 power
	RegisterReg3p0FieldVbusselEnumUsb_otg1_vbus RegisterReg3p0FieldVbus_selEnumType = true

	RegisterReg3p0FieldVbusselShift = 7
	RegisterReg3p0FieldVbusselMask  = 0x80
)

// GetVbussel Select input voltage source for LDO_3P0 from either USB_OTG1_VBUS or USB_OTG2_VBUS
func (r *RegisterReg3p0Type) GetVbussel() RegisterReg3p0FieldVbus_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0FieldVbusselMask) != 0
}

// SetVbussel Select input voltage source for LDO_3P0 from either USB_OTG1_VBUS or USB_OTG2_VBUS
func (r *RegisterReg3p0Type) SetVbussel(value RegisterReg3p0FieldVbus_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0FieldVbusselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0FieldVbusselMask)
	}
}

type RegisterReg3p0FieldOutput_trgEnumType uint8

const (
	// RegisterReg3p0FieldOutputtrgEnumOutput_trg_0 2.625V
	RegisterReg3p0FieldOutputtrgEnumOutput_trg_0 RegisterReg3p0FieldOutput_trgEnumType = 0x0

	// RegisterReg3p0FieldOutputtrgEnumOutput_trg_15 3.000V
	RegisterReg3p0FieldOutputtrgEnumOutput_trg_15 RegisterReg3p0FieldOutput_trgEnumType = 0xf

	// RegisterReg3p0FieldOutputtrgEnumOutput_trg_31 3.400V
	RegisterReg3p0FieldOutputtrgEnumOutput_trg_31 RegisterReg3p0FieldOutput_trgEnumType = 0x1f

	RegisterReg3p0FieldOutputtrgShift = 8
	RegisterReg3p0FieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg3p0Type) GetOutputtrg() RegisterReg3p0FieldOutput_trgEnumType {
	return RegisterReg3p0FieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0FieldOutputtrgMask) >> RegisterReg3p0FieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg3p0Type) SetOutputtrg(value RegisterReg3p0FieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0FieldOutputtrgMask)|(uint32(value)<<RegisterReg3p0FieldOutputtrgShift))
}

const (
	RegisterReg3p0FieldBovdd3p0Shift = 16
	RegisterReg3p0FieldBovdd3p0Mask  = 0x10000
)

// GetBovdd3p0 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg3p0Type) GetBovdd3p0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0FieldBovdd3p0Mask) != 0
}

const (
	RegisterReg3p0FieldOkvdd3p0Shift = 17
	RegisterReg3p0FieldOkvdd3p0Mask  = 0x20000
)

// GetOkvdd3p0 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg3p0Type) GetOkvdd3p0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0FieldOkvdd3p0Mask) != 0
}

// RegisterReg3p0setType Regulator 3P0 Register
type RegisterReg3p0setType uint32

func (r *RegisterReg3p0setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg3p0setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg3p0setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg3p0setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg3p0setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg3p0setFieldEnablelinregShift = 0
	RegisterReg3p0setFieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output to be set by the programmed target voltage setting and internal bandgap reference
func (r *RegisterReg3p0setType) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0setFieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output to be set by the programmed target voltage setting and internal bandgap reference
func (r *RegisterReg3p0setType) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0setFieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0setFieldEnablelinregMask)
	}
}

const (
	RegisterReg3p0setFieldEnableboShift = 1
	RegisterReg3p0setFieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg3p0setType) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0setFieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg3p0setType) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0setFieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0setFieldEnableboMask)
	}
}

const (
	RegisterReg3p0setFieldEnableilimitShift = 2
	RegisterReg3p0setFieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg3p0setType) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0setFieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg3p0setType) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0setFieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0setFieldEnableilimitMask)
	}
}

const (
	RegisterReg3p0setFieldBooffsetShift = 4
	RegisterReg3p0setFieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg3p0setType) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0setFieldBooffsetMask) >> RegisterReg3p0setFieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg3p0setType) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0setFieldBooffsetMask)|(uint32(value)<<RegisterReg3p0setFieldBooffsetShift))
}

type RegisterReg3p0setFieldVbus_selEnumType bool

const (
	// RegisterReg3p0setFieldVbusselEnumUsb_otg2_vbus Utilize VBUS OTG2 power
	RegisterReg3p0setFieldVbusselEnumUsb_otg2_vbus RegisterReg3p0setFieldVbus_selEnumType = false

	// RegisterReg3p0setFieldVbusselEnumUsb_otg1_vbus Utilize VBUS OTG1 power
	RegisterReg3p0setFieldVbusselEnumUsb_otg1_vbus RegisterReg3p0setFieldVbus_selEnumType = true

	RegisterReg3p0setFieldVbusselShift = 7
	RegisterReg3p0setFieldVbusselMask  = 0x80
)

// GetVbussel Select input voltage source for LDO_3P0 from either USB_OTG1_VBUS or USB_OTG2_VBUS
func (r *RegisterReg3p0setType) GetVbussel() RegisterReg3p0setFieldVbus_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0setFieldVbusselMask) != 0
}

// SetVbussel Select input voltage source for LDO_3P0 from either USB_OTG1_VBUS or USB_OTG2_VBUS
func (r *RegisterReg3p0setType) SetVbussel(value RegisterReg3p0setFieldVbus_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0setFieldVbusselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0setFieldVbusselMask)
	}
}

type RegisterReg3p0setFieldOutput_trgEnumType uint8

const (
	// RegisterReg3p0setFieldOutputtrgEnumOutput_trg_0 2.625V
	RegisterReg3p0setFieldOutputtrgEnumOutput_trg_0 RegisterReg3p0setFieldOutput_trgEnumType = 0x0

	// RegisterReg3p0setFieldOutputtrgEnumOutput_trg_15 3.000V
	RegisterReg3p0setFieldOutputtrgEnumOutput_trg_15 RegisterReg3p0setFieldOutput_trgEnumType = 0xf

	// RegisterReg3p0setFieldOutputtrgEnumOutput_trg_31 3.400V
	RegisterReg3p0setFieldOutputtrgEnumOutput_trg_31 RegisterReg3p0setFieldOutput_trgEnumType = 0x1f

	RegisterReg3p0setFieldOutputtrgShift = 8
	RegisterReg3p0setFieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg3p0setType) GetOutputtrg() RegisterReg3p0setFieldOutput_trgEnumType {
	return RegisterReg3p0setFieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0setFieldOutputtrgMask) >> RegisterReg3p0setFieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg3p0setType) SetOutputtrg(value RegisterReg3p0setFieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0setFieldOutputtrgMask)|(uint32(value)<<RegisterReg3p0setFieldOutputtrgShift))
}

const (
	RegisterReg3p0setFieldBovdd3p0Shift = 16
	RegisterReg3p0setFieldBovdd3p0Mask  = 0x10000
)

// GetBovdd3p0 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg3p0setType) GetBovdd3p0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0setFieldBovdd3p0Mask) != 0
}

const (
	RegisterReg3p0setFieldOkvdd3p0Shift = 17
	RegisterReg3p0setFieldOkvdd3p0Mask  = 0x20000
)

// GetOkvdd3p0 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg3p0setType) GetOkvdd3p0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0setFieldOkvdd3p0Mask) != 0
}

// RegisterReg3p0clrType Regulator 3P0 Register
type RegisterReg3p0clrType uint32

func (r *RegisterReg3p0clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg3p0clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg3p0clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg3p0clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg3p0clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg3p0clrFieldEnablelinregShift = 0
	RegisterReg3p0clrFieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output to be set by the programmed target voltage setting and internal bandgap reference
func (r *RegisterReg3p0clrType) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0clrFieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output to be set by the programmed target voltage setting and internal bandgap reference
func (r *RegisterReg3p0clrType) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0clrFieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0clrFieldEnablelinregMask)
	}
}

const (
	RegisterReg3p0clrFieldEnableboShift = 1
	RegisterReg3p0clrFieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg3p0clrType) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0clrFieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg3p0clrType) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0clrFieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0clrFieldEnableboMask)
	}
}

const (
	RegisterReg3p0clrFieldEnableilimitShift = 2
	RegisterReg3p0clrFieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg3p0clrType) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0clrFieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg3p0clrType) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0clrFieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0clrFieldEnableilimitMask)
	}
}

const (
	RegisterReg3p0clrFieldBooffsetShift = 4
	RegisterReg3p0clrFieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg3p0clrType) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0clrFieldBooffsetMask) >> RegisterReg3p0clrFieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg3p0clrType) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0clrFieldBooffsetMask)|(uint32(value)<<RegisterReg3p0clrFieldBooffsetShift))
}

type RegisterReg3p0clrFieldVbus_selEnumType bool

const (
	// RegisterReg3p0clrFieldVbusselEnumUsb_otg2_vbus Utilize VBUS OTG2 power
	RegisterReg3p0clrFieldVbusselEnumUsb_otg2_vbus RegisterReg3p0clrFieldVbus_selEnumType = false

	// RegisterReg3p0clrFieldVbusselEnumUsb_otg1_vbus Utilize VBUS OTG1 power
	RegisterReg3p0clrFieldVbusselEnumUsb_otg1_vbus RegisterReg3p0clrFieldVbus_selEnumType = true

	RegisterReg3p0clrFieldVbusselShift = 7
	RegisterReg3p0clrFieldVbusselMask  = 0x80
)

// GetVbussel Select input voltage source for LDO_3P0 from either USB_OTG1_VBUS or USB_OTG2_VBUS
func (r *RegisterReg3p0clrType) GetVbussel() RegisterReg3p0clrFieldVbus_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0clrFieldVbusselMask) != 0
}

// SetVbussel Select input voltage source for LDO_3P0 from either USB_OTG1_VBUS or USB_OTG2_VBUS
func (r *RegisterReg3p0clrType) SetVbussel(value RegisterReg3p0clrFieldVbus_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0clrFieldVbusselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0clrFieldVbusselMask)
	}
}

type RegisterReg3p0clrFieldOutput_trgEnumType uint8

const (
	// RegisterReg3p0clrFieldOutputtrgEnumOutput_trg_0 2.625V
	RegisterReg3p0clrFieldOutputtrgEnumOutput_trg_0 RegisterReg3p0clrFieldOutput_trgEnumType = 0x0

	// RegisterReg3p0clrFieldOutputtrgEnumOutput_trg_15 3.000V
	RegisterReg3p0clrFieldOutputtrgEnumOutput_trg_15 RegisterReg3p0clrFieldOutput_trgEnumType = 0xf

	// RegisterReg3p0clrFieldOutputtrgEnumOutput_trg_31 3.400V
	RegisterReg3p0clrFieldOutputtrgEnumOutput_trg_31 RegisterReg3p0clrFieldOutput_trgEnumType = 0x1f

	RegisterReg3p0clrFieldOutputtrgShift = 8
	RegisterReg3p0clrFieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg3p0clrType) GetOutputtrg() RegisterReg3p0clrFieldOutput_trgEnumType {
	return RegisterReg3p0clrFieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0clrFieldOutputtrgMask) >> RegisterReg3p0clrFieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg3p0clrType) SetOutputtrg(value RegisterReg3p0clrFieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0clrFieldOutputtrgMask)|(uint32(value)<<RegisterReg3p0clrFieldOutputtrgShift))
}

const (
	RegisterReg3p0clrFieldBovdd3p0Shift = 16
	RegisterReg3p0clrFieldBovdd3p0Mask  = 0x10000
)

// GetBovdd3p0 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg3p0clrType) GetBovdd3p0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0clrFieldBovdd3p0Mask) != 0
}

const (
	RegisterReg3p0clrFieldOkvdd3p0Shift = 17
	RegisterReg3p0clrFieldOkvdd3p0Mask  = 0x20000
)

// GetOkvdd3p0 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg3p0clrType) GetOkvdd3p0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0clrFieldOkvdd3p0Mask) != 0
}

// RegisterReg3p0togType Regulator 3P0 Register
type RegisterReg3p0togType uint32

func (r *RegisterReg3p0togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg3p0togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg3p0togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg3p0togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg3p0togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg3p0togFieldEnablelinregShift = 0
	RegisterReg3p0togFieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output to be set by the programmed target voltage setting and internal bandgap reference
func (r *RegisterReg3p0togType) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0togFieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output to be set by the programmed target voltage setting and internal bandgap reference
func (r *RegisterReg3p0togType) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0togFieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0togFieldEnablelinregMask)
	}
}

const (
	RegisterReg3p0togFieldEnableboShift = 1
	RegisterReg3p0togFieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg3p0togType) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0togFieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg3p0togType) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0togFieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0togFieldEnableboMask)
	}
}

const (
	RegisterReg3p0togFieldEnableilimitShift = 2
	RegisterReg3p0togFieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg3p0togType) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0togFieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg3p0togType) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0togFieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0togFieldEnableilimitMask)
	}
}

const (
	RegisterReg3p0togFieldBooffsetShift = 4
	RegisterReg3p0togFieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg3p0togType) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0togFieldBooffsetMask) >> RegisterReg3p0togFieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg3p0togType) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0togFieldBooffsetMask)|(uint32(value)<<RegisterReg3p0togFieldBooffsetShift))
}

type RegisterReg3p0togFieldVbus_selEnumType bool

const (
	// RegisterReg3p0togFieldVbusselEnumUsb_otg2_vbus Utilize VBUS OTG2 power
	RegisterReg3p0togFieldVbusselEnumUsb_otg2_vbus RegisterReg3p0togFieldVbus_selEnumType = false

	// RegisterReg3p0togFieldVbusselEnumUsb_otg1_vbus Utilize VBUS OTG1 power
	RegisterReg3p0togFieldVbusselEnumUsb_otg1_vbus RegisterReg3p0togFieldVbus_selEnumType = true

	RegisterReg3p0togFieldVbusselShift = 7
	RegisterReg3p0togFieldVbusselMask  = 0x80
)

// GetVbussel Select input voltage source for LDO_3P0 from either USB_OTG1_VBUS or USB_OTG2_VBUS
func (r *RegisterReg3p0togType) GetVbussel() RegisterReg3p0togFieldVbus_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0togFieldVbusselMask) != 0
}

// SetVbussel Select input voltage source for LDO_3P0 from either USB_OTG1_VBUS or USB_OTG2_VBUS
func (r *RegisterReg3p0togType) SetVbussel(value RegisterReg3p0togFieldVbus_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3p0togFieldVbusselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0togFieldVbusselMask)
	}
}

type RegisterReg3p0togFieldOutput_trgEnumType uint8

const (
	// RegisterReg3p0togFieldOutputtrgEnumOutput_trg_0 2.625V
	RegisterReg3p0togFieldOutputtrgEnumOutput_trg_0 RegisterReg3p0togFieldOutput_trgEnumType = 0x0

	// RegisterReg3p0togFieldOutputtrgEnumOutput_trg_15 3.000V
	RegisterReg3p0togFieldOutputtrgEnumOutput_trg_15 RegisterReg3p0togFieldOutput_trgEnumType = 0xf

	// RegisterReg3p0togFieldOutputtrgEnumOutput_trg_31 3.400V
	RegisterReg3p0togFieldOutputtrgEnumOutput_trg_31 RegisterReg3p0togFieldOutput_trgEnumType = 0x1f

	RegisterReg3p0togFieldOutputtrgShift = 8
	RegisterReg3p0togFieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg3p0togType) GetOutputtrg() RegisterReg3p0togFieldOutput_trgEnumType {
	return RegisterReg3p0togFieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0togFieldOutputtrgMask) >> RegisterReg3p0togFieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg3p0togType) SetOutputtrg(value RegisterReg3p0togFieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3p0togFieldOutputtrgMask)|(uint32(value)<<RegisterReg3p0togFieldOutputtrgShift))
}

const (
	RegisterReg3p0togFieldBovdd3p0Shift = 16
	RegisterReg3p0togFieldBovdd3p0Mask  = 0x10000
)

// GetBovdd3p0 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg3p0togType) GetBovdd3p0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0togFieldBovdd3p0Mask) != 0
}

const (
	RegisterReg3p0togFieldOkvdd3p0Shift = 17
	RegisterReg3p0togFieldOkvdd3p0Mask  = 0x20000
)

// GetOkvdd3p0 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg3p0togType) GetOkvdd3p0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3p0togFieldOkvdd3p0Mask) != 0
}

// RegisterReg2p5Type Regulator 2P5 Register
type RegisterReg2p5Type uint32

func (r *RegisterReg2p5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg2p5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg2p5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg2p5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg2p5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg2p5FieldEnablelinregShift = 0
	RegisterReg2p5FieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg2p5Type) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5FieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg2p5Type) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5FieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5FieldEnablelinregMask)
	}
}

const (
	RegisterReg2p5FieldEnableboShift = 1
	RegisterReg2p5FieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg2p5Type) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5FieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg2p5Type) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5FieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5FieldEnableboMask)
	}
}

const (
	RegisterReg2p5FieldEnableilimitShift = 2
	RegisterReg2p5FieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg2p5Type) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5FieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg2p5Type) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5FieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5FieldEnableilimitMask)
	}
}

const (
	RegisterReg2p5FieldEnablepulldownShift = 3
	RegisterReg2p5FieldEnablepulldownMask  = 0x8
)

// GetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg2p5Type) GetEnablepulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5FieldEnablepulldownMask) != 0
}

// SetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg2p5Type) SetEnablepulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5FieldEnablepulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5FieldEnablepulldownMask)
	}
}

const (
	RegisterReg2p5FieldBooffsetShift = 4
	RegisterReg2p5FieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg2p5Type) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5FieldBooffsetMask) >> RegisterReg2p5FieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg2p5Type) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5FieldBooffsetMask)|(uint32(value)<<RegisterReg2p5FieldBooffsetShift))
}

type RegisterReg2p5FieldOutput_trgEnumType uint8

const (
	// RegisterReg2p5FieldOutputtrgEnumOutput_trg_0 2.10V
	RegisterReg2p5FieldOutputtrgEnumOutput_trg_0 RegisterReg2p5FieldOutput_trgEnumType = 0x0

	// RegisterReg2p5FieldOutputtrgEnumOutput_trg_16 2.50V
	RegisterReg2p5FieldOutputtrgEnumOutput_trg_16 RegisterReg2p5FieldOutput_trgEnumType = 0x10

	// RegisterReg2p5FieldOutputtrgEnumOutput_trg_31 2.875V
	RegisterReg2p5FieldOutputtrgEnumOutput_trg_31 RegisterReg2p5FieldOutput_trgEnumType = 0x1f

	RegisterReg2p5FieldOutputtrgShift = 8
	RegisterReg2p5FieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg2p5Type) GetOutputtrg() RegisterReg2p5FieldOutput_trgEnumType {
	return RegisterReg2p5FieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5FieldOutputtrgMask) >> RegisterReg2p5FieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg2p5Type) SetOutputtrg(value RegisterReg2p5FieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5FieldOutputtrgMask)|(uint32(value)<<RegisterReg2p5FieldOutputtrgShift))
}

const (
	RegisterReg2p5FieldBovdd2p5Shift = 16
	RegisterReg2p5FieldBovdd2p5Mask  = 0x10000
)

// GetBovdd2p5 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg2p5Type) GetBovdd2p5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5FieldBovdd2p5Mask) != 0
}

const (
	RegisterReg2p5FieldOkvdd2p5Shift = 17
	RegisterReg2p5FieldOkvdd2p5Mask  = 0x20000
)

// GetOkvdd2p5 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg2p5Type) GetOkvdd2p5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5FieldOkvdd2p5Mask) != 0
}

const (
	RegisterReg2p5FieldEnableweaklinregShift = 18
	RegisterReg2p5FieldEnableweaklinregMask  = 0x40000
)

// GetEnableweaklinreg Enables the weak 2p5 regulator
func (r *RegisterReg2p5Type) GetEnableweaklinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5FieldEnableweaklinregMask) != 0
}

// SetEnableweaklinreg Enables the weak 2p5 regulator
func (r *RegisterReg2p5Type) SetEnableweaklinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5FieldEnableweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5FieldEnableweaklinregMask)
	}
}

// RegisterReg2p5setType Regulator 2P5 Register
type RegisterReg2p5setType uint32

func (r *RegisterReg2p5setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg2p5setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg2p5setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg2p5setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg2p5setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg2p5setFieldEnablelinregShift = 0
	RegisterReg2p5setFieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg2p5setType) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5setFieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg2p5setType) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5setFieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5setFieldEnablelinregMask)
	}
}

const (
	RegisterReg2p5setFieldEnableboShift = 1
	RegisterReg2p5setFieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg2p5setType) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5setFieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg2p5setType) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5setFieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5setFieldEnableboMask)
	}
}

const (
	RegisterReg2p5setFieldEnableilimitShift = 2
	RegisterReg2p5setFieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg2p5setType) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5setFieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg2p5setType) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5setFieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5setFieldEnableilimitMask)
	}
}

const (
	RegisterReg2p5setFieldEnablepulldownShift = 3
	RegisterReg2p5setFieldEnablepulldownMask  = 0x8
)

// GetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg2p5setType) GetEnablepulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5setFieldEnablepulldownMask) != 0
}

// SetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg2p5setType) SetEnablepulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5setFieldEnablepulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5setFieldEnablepulldownMask)
	}
}

const (
	RegisterReg2p5setFieldBooffsetShift = 4
	RegisterReg2p5setFieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg2p5setType) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5setFieldBooffsetMask) >> RegisterReg2p5setFieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg2p5setType) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5setFieldBooffsetMask)|(uint32(value)<<RegisterReg2p5setFieldBooffsetShift))
}

type RegisterReg2p5setFieldOutput_trgEnumType uint8

const (
	// RegisterReg2p5setFieldOutputtrgEnumOutput_trg_0 2.10V
	RegisterReg2p5setFieldOutputtrgEnumOutput_trg_0 RegisterReg2p5setFieldOutput_trgEnumType = 0x0

	// RegisterReg2p5setFieldOutputtrgEnumOutput_trg_16 2.50V
	RegisterReg2p5setFieldOutputtrgEnumOutput_trg_16 RegisterReg2p5setFieldOutput_trgEnumType = 0x10

	// RegisterReg2p5setFieldOutputtrgEnumOutput_trg_31 2.875V
	RegisterReg2p5setFieldOutputtrgEnumOutput_trg_31 RegisterReg2p5setFieldOutput_trgEnumType = 0x1f

	RegisterReg2p5setFieldOutputtrgShift = 8
	RegisterReg2p5setFieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg2p5setType) GetOutputtrg() RegisterReg2p5setFieldOutput_trgEnumType {
	return RegisterReg2p5setFieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5setFieldOutputtrgMask) >> RegisterReg2p5setFieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg2p5setType) SetOutputtrg(value RegisterReg2p5setFieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5setFieldOutputtrgMask)|(uint32(value)<<RegisterReg2p5setFieldOutputtrgShift))
}

const (
	RegisterReg2p5setFieldBovdd2p5Shift = 16
	RegisterReg2p5setFieldBovdd2p5Mask  = 0x10000
)

// GetBovdd2p5 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg2p5setType) GetBovdd2p5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5setFieldBovdd2p5Mask) != 0
}

const (
	RegisterReg2p5setFieldOkvdd2p5Shift = 17
	RegisterReg2p5setFieldOkvdd2p5Mask  = 0x20000
)

// GetOkvdd2p5 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg2p5setType) GetOkvdd2p5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5setFieldOkvdd2p5Mask) != 0
}

const (
	RegisterReg2p5setFieldEnableweaklinregShift = 18
	RegisterReg2p5setFieldEnableweaklinregMask  = 0x40000
)

// GetEnableweaklinreg Enables the weak 2p5 regulator
func (r *RegisterReg2p5setType) GetEnableweaklinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5setFieldEnableweaklinregMask) != 0
}

// SetEnableweaklinreg Enables the weak 2p5 regulator
func (r *RegisterReg2p5setType) SetEnableweaklinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5setFieldEnableweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5setFieldEnableweaklinregMask)
	}
}

// RegisterReg2p5clrType Regulator 2P5 Register
type RegisterReg2p5clrType uint32

func (r *RegisterReg2p5clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg2p5clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg2p5clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg2p5clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg2p5clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg2p5clrFieldEnablelinregShift = 0
	RegisterReg2p5clrFieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg2p5clrType) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5clrFieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg2p5clrType) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5clrFieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5clrFieldEnablelinregMask)
	}
}

const (
	RegisterReg2p5clrFieldEnableboShift = 1
	RegisterReg2p5clrFieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg2p5clrType) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5clrFieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg2p5clrType) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5clrFieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5clrFieldEnableboMask)
	}
}

const (
	RegisterReg2p5clrFieldEnableilimitShift = 2
	RegisterReg2p5clrFieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg2p5clrType) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5clrFieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg2p5clrType) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5clrFieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5clrFieldEnableilimitMask)
	}
}

const (
	RegisterReg2p5clrFieldEnablepulldownShift = 3
	RegisterReg2p5clrFieldEnablepulldownMask  = 0x8
)

// GetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg2p5clrType) GetEnablepulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5clrFieldEnablepulldownMask) != 0
}

// SetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg2p5clrType) SetEnablepulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5clrFieldEnablepulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5clrFieldEnablepulldownMask)
	}
}

const (
	RegisterReg2p5clrFieldBooffsetShift = 4
	RegisterReg2p5clrFieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg2p5clrType) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5clrFieldBooffsetMask) >> RegisterReg2p5clrFieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg2p5clrType) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5clrFieldBooffsetMask)|(uint32(value)<<RegisterReg2p5clrFieldBooffsetShift))
}

type RegisterReg2p5clrFieldOutput_trgEnumType uint8

const (
	// RegisterReg2p5clrFieldOutputtrgEnumOutput_trg_0 2.10V
	RegisterReg2p5clrFieldOutputtrgEnumOutput_trg_0 RegisterReg2p5clrFieldOutput_trgEnumType = 0x0

	// RegisterReg2p5clrFieldOutputtrgEnumOutput_trg_16 2.50V
	RegisterReg2p5clrFieldOutputtrgEnumOutput_trg_16 RegisterReg2p5clrFieldOutput_trgEnumType = 0x10

	// RegisterReg2p5clrFieldOutputtrgEnumOutput_trg_31 2.875V
	RegisterReg2p5clrFieldOutputtrgEnumOutput_trg_31 RegisterReg2p5clrFieldOutput_trgEnumType = 0x1f

	RegisterReg2p5clrFieldOutputtrgShift = 8
	RegisterReg2p5clrFieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg2p5clrType) GetOutputtrg() RegisterReg2p5clrFieldOutput_trgEnumType {
	return RegisterReg2p5clrFieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5clrFieldOutputtrgMask) >> RegisterReg2p5clrFieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg2p5clrType) SetOutputtrg(value RegisterReg2p5clrFieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5clrFieldOutputtrgMask)|(uint32(value)<<RegisterReg2p5clrFieldOutputtrgShift))
}

const (
	RegisterReg2p5clrFieldBovdd2p5Shift = 16
	RegisterReg2p5clrFieldBovdd2p5Mask  = 0x10000
)

// GetBovdd2p5 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg2p5clrType) GetBovdd2p5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5clrFieldBovdd2p5Mask) != 0
}

const (
	RegisterReg2p5clrFieldOkvdd2p5Shift = 17
	RegisterReg2p5clrFieldOkvdd2p5Mask  = 0x20000
)

// GetOkvdd2p5 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg2p5clrType) GetOkvdd2p5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5clrFieldOkvdd2p5Mask) != 0
}

const (
	RegisterReg2p5clrFieldEnableweaklinregShift = 18
	RegisterReg2p5clrFieldEnableweaklinregMask  = 0x40000
)

// GetEnableweaklinreg Enables the weak 2p5 regulator
func (r *RegisterReg2p5clrType) GetEnableweaklinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5clrFieldEnableweaklinregMask) != 0
}

// SetEnableweaklinreg Enables the weak 2p5 regulator
func (r *RegisterReg2p5clrType) SetEnableweaklinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5clrFieldEnableweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5clrFieldEnableweaklinregMask)
	}
}

// RegisterReg2p5togType Regulator 2P5 Register
type RegisterReg2p5togType uint32

func (r *RegisterReg2p5togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg2p5togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg2p5togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg2p5togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg2p5togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg2p5togFieldEnablelinregShift = 0
	RegisterReg2p5togFieldEnablelinregMask  = 0x1
)

// GetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg2p5togType) GetEnablelinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5togFieldEnablelinregMask) != 0
}

// SetEnablelinreg Control bit to enable the regulator output.
func (r *RegisterReg2p5togType) SetEnablelinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5togFieldEnablelinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5togFieldEnablelinregMask)
	}
}

const (
	RegisterReg2p5togFieldEnableboShift = 1
	RegisterReg2p5togFieldEnableboMask  = 0x2
)

// GetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg2p5togType) GetEnablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5togFieldEnableboMask) != 0
}

// SetEnablebo Control bit to enable the brownout circuitry in the regulator.
func (r *RegisterReg2p5togType) SetEnablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5togFieldEnableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5togFieldEnableboMask)
	}
}

const (
	RegisterReg2p5togFieldEnableilimitShift = 2
	RegisterReg2p5togFieldEnableilimitMask  = 0x4
)

// GetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg2p5togType) GetEnableilimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5togFieldEnableilimitMask) != 0
}

// SetEnableilimit Control bit to enable the current-limit circuitry in the regulator.
func (r *RegisterReg2p5togType) SetEnableilimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5togFieldEnableilimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5togFieldEnableilimitMask)
	}
}

const (
	RegisterReg2p5togFieldEnablepulldownShift = 3
	RegisterReg2p5togFieldEnablepulldownMask  = 0x8
)

// GetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg2p5togType) GetEnablepulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5togFieldEnablepulldownMask) != 0
}

// SetEnablepulldown Control bit to enable the pull-down circuitry in the regulator
func (r *RegisterReg2p5togType) SetEnablepulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5togFieldEnablepulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5togFieldEnablepulldownMask)
	}
}

const (
	RegisterReg2p5togFieldBooffsetShift = 4
	RegisterReg2p5togFieldBooffsetMask  = 0x70
)

// GetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg2p5togType) GetBooffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5togFieldBooffsetMask) >> RegisterReg2p5togFieldBooffsetShift)
}

// SetBooffset Control bits to adjust the regulator brownout offset voltage in 25mV steps
func (r *RegisterReg2p5togType) SetBooffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5togFieldBooffsetMask)|(uint32(value)<<RegisterReg2p5togFieldBooffsetShift))
}

type RegisterReg2p5togFieldOutput_trgEnumType uint8

const (
	// RegisterReg2p5togFieldOutputtrgEnumOutput_trg_0 2.10V
	RegisterReg2p5togFieldOutputtrgEnumOutput_trg_0 RegisterReg2p5togFieldOutput_trgEnumType = 0x0

	// RegisterReg2p5togFieldOutputtrgEnumOutput_trg_16 2.50V
	RegisterReg2p5togFieldOutputtrgEnumOutput_trg_16 RegisterReg2p5togFieldOutput_trgEnumType = 0x10

	// RegisterReg2p5togFieldOutputtrgEnumOutput_trg_31 2.875V
	RegisterReg2p5togFieldOutputtrgEnumOutput_trg_31 RegisterReg2p5togFieldOutput_trgEnumType = 0x1f

	RegisterReg2p5togFieldOutputtrgShift = 8
	RegisterReg2p5togFieldOutputtrgMask  = 0x1f00
)

// GetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg2p5togType) GetOutputtrg() RegisterReg2p5togFieldOutput_trgEnumType {
	return RegisterReg2p5togFieldOutput_trgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5togFieldOutputtrgMask) >> RegisterReg2p5togFieldOutputtrgShift)
}

// SetOutputtrg Control bits to adjust the regulator output voltage
func (r *RegisterReg2p5togType) SetOutputtrg(value RegisterReg2p5togFieldOutput_trgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5togFieldOutputtrgMask)|(uint32(value)<<RegisterReg2p5togFieldOutputtrgShift))
}

const (
	RegisterReg2p5togFieldBovdd2p5Shift = 16
	RegisterReg2p5togFieldBovdd2p5Mask  = 0x10000
)

// GetBovdd2p5 Status bit that signals when a brownout is detected on the regulator output.
func (r *RegisterReg2p5togType) GetBovdd2p5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5togFieldBovdd2p5Mask) != 0
}

const (
	RegisterReg2p5togFieldOkvdd2p5Shift = 17
	RegisterReg2p5togFieldOkvdd2p5Mask  = 0x20000
)

// GetOkvdd2p5 Status bit that signals when the regulator output is ok. 1 = regulator output > brownout target
func (r *RegisterReg2p5togType) GetOkvdd2p5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5togFieldOkvdd2p5Mask) != 0
}

const (
	RegisterReg2p5togFieldEnableweaklinregShift = 18
	RegisterReg2p5togFieldEnableweaklinregMask  = 0x40000
)

// GetEnableweaklinreg Enables the weak 2p5 regulator
func (r *RegisterReg2p5togType) GetEnableweaklinreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2p5togFieldEnableweaklinregMask) != 0
}

// SetEnableweaklinreg Enables the weak 2p5 regulator
func (r *RegisterReg2p5togType) SetEnableweaklinreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2p5togFieldEnableweaklinregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2p5togFieldEnableweaklinregMask)
	}
}

// RegisterRegcoreType Digital Regulator Core Register
type RegisterRegcoreType uint32

func (r *RegisterRegcoreType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegcoreType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegcoreType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegcoreType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegcoreType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRegcoreFieldReg0_targEnumType uint8

const (
	// RegisterRegcoreFieldReg0targEnumReg0_targ_0 Power gated off
	RegisterRegcoreFieldReg0targEnumReg0_targ_0 RegisterRegcoreFieldReg0_targEnumType = 0x0

	// RegisterRegcoreFieldReg0targEnumReg0_targ_1 Target core voltage = 0.725V
	RegisterRegcoreFieldReg0targEnumReg0_targ_1 RegisterRegcoreFieldReg0_targEnumType = 0x1

	// RegisterRegcoreFieldReg0targEnumReg0_targ_2 Target core voltage = 0.750V
	RegisterRegcoreFieldReg0targEnumReg0_targ_2 RegisterRegcoreFieldReg0_targEnumType = 0x2

	// RegisterRegcoreFieldReg0targEnumReg0_targ_3 Target core voltage = 0.775V
	RegisterRegcoreFieldReg0targEnumReg0_targ_3 RegisterRegcoreFieldReg0_targEnumType = 0x3

	// RegisterRegcoreFieldReg0targEnumReg0_targ_16 Target core voltage = 1.100V
	RegisterRegcoreFieldReg0targEnumReg0_targ_16 RegisterRegcoreFieldReg0_targEnumType = 0x10

	// RegisterRegcoreFieldReg0targEnumReg0_targ_30 Target core voltage = 1.450V
	RegisterRegcoreFieldReg0targEnumReg0_targ_30 RegisterRegcoreFieldReg0_targEnumType = 0x1e

	// RegisterRegcoreFieldReg0targEnumReg0_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoreFieldReg0targEnumReg0_targ_31 RegisterRegcoreFieldReg0_targEnumType = 0x1f

	RegisterRegcoreFieldReg0targShift = 0
	RegisterRegcoreFieldReg0targMask  = 0x1f
)

// GetReg0targ This field defines the target voltage for the ARM core power domain
func (r *RegisterRegcoreType) GetReg0targ() RegisterRegcoreFieldReg0_targEnumType {
	return RegisterRegcoreFieldReg0_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreFieldReg0targMask) >> RegisterRegcoreFieldReg0targShift)
}

// SetReg0targ This field defines the target voltage for the ARM core power domain
func (r *RegisterRegcoreType) SetReg0targ(value RegisterRegcoreFieldReg0_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreFieldReg0targMask)|(uint32(value)<<RegisterRegcoreFieldReg0targShift))
}

type RegisterRegcoreFieldReg0_adjEnumType uint8

const (
	// RegisterRegcoreFieldReg0adjEnumReg0_adj_0 No adjustment
	RegisterRegcoreFieldReg0adjEnumReg0_adj_0 RegisterRegcoreFieldReg0_adjEnumType = 0x0

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_1 + 0.25%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_1 RegisterRegcoreFieldReg0_adjEnumType = 0x1

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_2 + 0.50%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_2 RegisterRegcoreFieldReg0_adjEnumType = 0x2

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_3 + 0.75%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_3 RegisterRegcoreFieldReg0_adjEnumType = 0x3

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_4 + 1.00%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_4 RegisterRegcoreFieldReg0_adjEnumType = 0x4

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_5 + 1.25%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_5 RegisterRegcoreFieldReg0_adjEnumType = 0x5

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_6 + 1.50%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_6 RegisterRegcoreFieldReg0_adjEnumType = 0x6

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_7 + 1.75%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_7 RegisterRegcoreFieldReg0_adjEnumType = 0x7

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_8 - 0.25%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_8 RegisterRegcoreFieldReg0_adjEnumType = 0x8

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_9 - 0.50%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_9 RegisterRegcoreFieldReg0_adjEnumType = 0x9

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_10 - 0.75%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_10 RegisterRegcoreFieldReg0_adjEnumType = 0xa

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_11 - 1.00%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_11 RegisterRegcoreFieldReg0_adjEnumType = 0xb

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_12 - 1.25%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_12 RegisterRegcoreFieldReg0_adjEnumType = 0xc

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_13 - 1.50%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_13 RegisterRegcoreFieldReg0_adjEnumType = 0xd

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_14 - 1.75%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_14 RegisterRegcoreFieldReg0_adjEnumType = 0xe

	// RegisterRegcoreFieldReg0adjEnumReg0_adj_15 - 2.00%
	RegisterRegcoreFieldReg0adjEnumReg0_adj_15 RegisterRegcoreFieldReg0_adjEnumType = 0xf

	RegisterRegcoreFieldReg0adjShift = 5
	RegisterRegcoreFieldReg0adjMask  = 0x1e0
)

// GetReg0adj This bit field defines the adjustment bits to calibrate the target value of Reg0. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreType) GetReg0adj() RegisterRegcoreFieldReg0_adjEnumType {
	return RegisterRegcoreFieldReg0_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreFieldReg0adjMask) >> RegisterRegcoreFieldReg0adjShift)
}

// SetReg0adj This bit field defines the adjustment bits to calibrate the target value of Reg0. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreType) SetReg0adj(value RegisterRegcoreFieldReg0_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreFieldReg0adjMask)|(uint32(value)<<RegisterRegcoreFieldReg0adjShift))
}

type RegisterRegcoreFieldReg1_targEnumType uint8

const (
	// RegisterRegcoreFieldReg1targEnumReg1_targ_0 Power gated off
	RegisterRegcoreFieldReg1targEnumReg1_targ_0 RegisterRegcoreFieldReg1_targEnumType = 0x0

	// RegisterRegcoreFieldReg1targEnumReg1_targ_1 Target core voltage = 0.725V
	RegisterRegcoreFieldReg1targEnumReg1_targ_1 RegisterRegcoreFieldReg1_targEnumType = 0x1

	// RegisterRegcoreFieldReg1targEnumReg1_targ_2 Target core voltage = 0.750V
	RegisterRegcoreFieldReg1targEnumReg1_targ_2 RegisterRegcoreFieldReg1_targEnumType = 0x2

	// RegisterRegcoreFieldReg1targEnumReg1_targ_3 Target core voltage = 0.775V
	RegisterRegcoreFieldReg1targEnumReg1_targ_3 RegisterRegcoreFieldReg1_targEnumType = 0x3

	// RegisterRegcoreFieldReg1targEnumReg1_targ_16 Target core voltage = 1.100V
	RegisterRegcoreFieldReg1targEnumReg1_targ_16 RegisterRegcoreFieldReg1_targEnumType = 0x10

	// RegisterRegcoreFieldReg1targEnumReg1_targ_30 Target core voltage = 1.450V
	RegisterRegcoreFieldReg1targEnumReg1_targ_30 RegisterRegcoreFieldReg1_targEnumType = 0x1e

	// RegisterRegcoreFieldReg1targEnumReg1_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoreFieldReg1targEnumReg1_targ_31 RegisterRegcoreFieldReg1_targEnumType = 0x1f

	RegisterRegcoreFieldReg1targShift = 9
	RegisterRegcoreFieldReg1targMask  = 0x3e00
)

// GetReg1targ This bit field defines the target voltage for the vpu/gpu power domain. Single bit increments reflect 25mV core voltage steps. Not all steps will make sense to use either because of input supply limitations or load operation.
func (r *RegisterRegcoreType) GetReg1targ() RegisterRegcoreFieldReg1_targEnumType {
	return RegisterRegcoreFieldReg1_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreFieldReg1targMask) >> RegisterRegcoreFieldReg1targShift)
}

// SetReg1targ This bit field defines the target voltage for the vpu/gpu power domain. Single bit increments reflect 25mV core voltage steps. Not all steps will make sense to use either because of input supply limitations or load operation.
func (r *RegisterRegcoreType) SetReg1targ(value RegisterRegcoreFieldReg1_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreFieldReg1targMask)|(uint32(value)<<RegisterRegcoreFieldReg1targShift))
}

type RegisterRegcoreFieldReg1_adjEnumType uint8

const (
	// RegisterRegcoreFieldReg1adjEnumReg1_adj_0 No adjustment
	RegisterRegcoreFieldReg1adjEnumReg1_adj_0 RegisterRegcoreFieldReg1_adjEnumType = 0x0

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_1 + 0.25%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_1 RegisterRegcoreFieldReg1_adjEnumType = 0x1

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_2 + 0.50%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_2 RegisterRegcoreFieldReg1_adjEnumType = 0x2

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_3 + 0.75%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_3 RegisterRegcoreFieldReg1_adjEnumType = 0x3

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_4 + 1.00%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_4 RegisterRegcoreFieldReg1_adjEnumType = 0x4

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_5 + 1.25%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_5 RegisterRegcoreFieldReg1_adjEnumType = 0x5

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_6 + 1.50%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_6 RegisterRegcoreFieldReg1_adjEnumType = 0x6

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_7 + 1.75%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_7 RegisterRegcoreFieldReg1_adjEnumType = 0x7

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_8 - 0.25%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_8 RegisterRegcoreFieldReg1_adjEnumType = 0x8

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_9 - 0.50%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_9 RegisterRegcoreFieldReg1_adjEnumType = 0x9

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_10 - 0.75%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_10 RegisterRegcoreFieldReg1_adjEnumType = 0xa

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_11 - 1.00%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_11 RegisterRegcoreFieldReg1_adjEnumType = 0xb

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_12 - 1.25%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_12 RegisterRegcoreFieldReg1_adjEnumType = 0xc

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_13 - 1.50%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_13 RegisterRegcoreFieldReg1_adjEnumType = 0xd

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_14 - 1.75%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_14 RegisterRegcoreFieldReg1_adjEnumType = 0xe

	// RegisterRegcoreFieldReg1adjEnumReg1_adj_15 - 2.00%
	RegisterRegcoreFieldReg1adjEnumReg1_adj_15 RegisterRegcoreFieldReg1_adjEnumType = 0xf

	RegisterRegcoreFieldReg1adjShift = 14
	RegisterRegcoreFieldReg1adjMask  = 0x3c000
)

// GetReg1adj This bit field defines the adjustment bits to calibrate the target value of Reg1. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreType) GetReg1adj() RegisterRegcoreFieldReg1_adjEnumType {
	return RegisterRegcoreFieldReg1_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreFieldReg1adjMask) >> RegisterRegcoreFieldReg1adjShift)
}

// SetReg1adj This bit field defines the adjustment bits to calibrate the target value of Reg1. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreType) SetReg1adj(value RegisterRegcoreFieldReg1_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreFieldReg1adjMask)|(uint32(value)<<RegisterRegcoreFieldReg1adjShift))
}

type RegisterRegcoreFieldReg2_targEnumType uint8

const (
	// RegisterRegcoreFieldReg2targEnumReg2_targ_0 Power gated off
	RegisterRegcoreFieldReg2targEnumReg2_targ_0 RegisterRegcoreFieldReg2_targEnumType = 0x0

	// RegisterRegcoreFieldReg2targEnumReg2_targ_1 Target core voltage = 0.725V
	RegisterRegcoreFieldReg2targEnumReg2_targ_1 RegisterRegcoreFieldReg2_targEnumType = 0x1

	// RegisterRegcoreFieldReg2targEnumReg2_targ_2 Target core voltage = 0.750V
	RegisterRegcoreFieldReg2targEnumReg2_targ_2 RegisterRegcoreFieldReg2_targEnumType = 0x2

	// RegisterRegcoreFieldReg2targEnumReg2_targ_3 Target core voltage = 0.775V
	RegisterRegcoreFieldReg2targEnumReg2_targ_3 RegisterRegcoreFieldReg2_targEnumType = 0x3

	// RegisterRegcoreFieldReg2targEnumReg2_targ_16 Target core voltage = 1.100V
	RegisterRegcoreFieldReg2targEnumReg2_targ_16 RegisterRegcoreFieldReg2_targEnumType = 0x10

	// RegisterRegcoreFieldReg2targEnumReg2_targ_30 Target core voltage = 1.450V
	RegisterRegcoreFieldReg2targEnumReg2_targ_30 RegisterRegcoreFieldReg2_targEnumType = 0x1e

	// RegisterRegcoreFieldReg2targEnumReg2_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoreFieldReg2targEnumReg2_targ_31 RegisterRegcoreFieldReg2_targEnumType = 0x1f

	RegisterRegcoreFieldReg2targShift = 18
	RegisterRegcoreFieldReg2targMask  = 0x7c0000
)

// GetReg2targ This field defines the target voltage for the SOC power domain
func (r *RegisterRegcoreType) GetReg2targ() RegisterRegcoreFieldReg2_targEnumType {
	return RegisterRegcoreFieldReg2_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreFieldReg2targMask) >> RegisterRegcoreFieldReg2targShift)
}

// SetReg2targ This field defines the target voltage for the SOC power domain
func (r *RegisterRegcoreType) SetReg2targ(value RegisterRegcoreFieldReg2_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreFieldReg2targMask)|(uint32(value)<<RegisterRegcoreFieldReg2targShift))
}

type RegisterRegcoreFieldReg2_adjEnumType uint8

const (
	// RegisterRegcoreFieldReg2adjEnumReg2_adj_0 No adjustment
	RegisterRegcoreFieldReg2adjEnumReg2_adj_0 RegisterRegcoreFieldReg2_adjEnumType = 0x0

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_1 + 0.25%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_1 RegisterRegcoreFieldReg2_adjEnumType = 0x1

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_2 + 0.50%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_2 RegisterRegcoreFieldReg2_adjEnumType = 0x2

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_3 + 0.75%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_3 RegisterRegcoreFieldReg2_adjEnumType = 0x3

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_4 + 1.00%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_4 RegisterRegcoreFieldReg2_adjEnumType = 0x4

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_5 + 1.25%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_5 RegisterRegcoreFieldReg2_adjEnumType = 0x5

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_6 + 1.50%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_6 RegisterRegcoreFieldReg2_adjEnumType = 0x6

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_7 + 1.75%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_7 RegisterRegcoreFieldReg2_adjEnumType = 0x7

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_8 - 0.25%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_8 RegisterRegcoreFieldReg2_adjEnumType = 0x8

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_9 - 0.50%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_9 RegisterRegcoreFieldReg2_adjEnumType = 0x9

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_10 - 0.75%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_10 RegisterRegcoreFieldReg2_adjEnumType = 0xa

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_11 - 1.00%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_11 RegisterRegcoreFieldReg2_adjEnumType = 0xb

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_12 - 1.25%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_12 RegisterRegcoreFieldReg2_adjEnumType = 0xc

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_13 - 1.50%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_13 RegisterRegcoreFieldReg2_adjEnumType = 0xd

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_14 - 1.75%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_14 RegisterRegcoreFieldReg2_adjEnumType = 0xe

	// RegisterRegcoreFieldReg2adjEnumReg2_adj_15 - 2.00%
	RegisterRegcoreFieldReg2adjEnumReg2_adj_15 RegisterRegcoreFieldReg2_adjEnumType = 0xf

	RegisterRegcoreFieldReg2adjShift = 23
	RegisterRegcoreFieldReg2adjMask  = 0x7800000
)

// GetReg2adj This bit field defines the adjustment bits to calibrate the target value of Reg2. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreType) GetReg2adj() RegisterRegcoreFieldReg2_adjEnumType {
	return RegisterRegcoreFieldReg2_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreFieldReg2adjMask) >> RegisterRegcoreFieldReg2adjShift)
}

// SetReg2adj This bit field defines the adjustment bits to calibrate the target value of Reg2. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreType) SetReg2adj(value RegisterRegcoreFieldReg2_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreFieldReg2adjMask)|(uint32(value)<<RegisterRegcoreFieldReg2adjShift))
}

type RegisterRegcoreFieldRamp_rateEnumType uint8

const (
	// RegisterRegcoreFieldRamprateEnumRamp_rate_0 Fast
	RegisterRegcoreFieldRamprateEnumRamp_rate_0 RegisterRegcoreFieldRamp_rateEnumType = 0x0

	// RegisterRegcoreFieldRamprateEnumRamp_rate_1 Medium Fast
	RegisterRegcoreFieldRamprateEnumRamp_rate_1 RegisterRegcoreFieldRamp_rateEnumType = 0x1

	// RegisterRegcoreFieldRamprateEnumRamp_rate_2 Medium Slow
	RegisterRegcoreFieldRamprateEnumRamp_rate_2 RegisterRegcoreFieldRamp_rateEnumType = 0x2

	// RegisterRegcoreFieldRamprateEnumRamp_rate_3 Slow
	RegisterRegcoreFieldRamprateEnumRamp_rate_3 RegisterRegcoreFieldRamp_rateEnumType = 0x3

	RegisterRegcoreFieldRamprateShift = 27
	RegisterRegcoreFieldRamprateMask  = 0x18000000
)

// GetRamprate Regulator voltage ramp rate.
func (r *RegisterRegcoreType) GetRamprate() RegisterRegcoreFieldRamp_rateEnumType {
	return RegisterRegcoreFieldRamp_rateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreFieldRamprateMask) >> RegisterRegcoreFieldRamprateShift)
}

// SetRamprate Regulator voltage ramp rate.
func (r *RegisterRegcoreType) SetRamprate(value RegisterRegcoreFieldRamp_rateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreFieldRamprateMask)|(uint32(value)<<RegisterRegcoreFieldRamprateShift))
}

const (
	RegisterRegcoreFieldFetodriveShift = 29
	RegisterRegcoreFieldFetodriveMask  = 0x20000000
)

// GetFetodrive If set, increases the gate drive on power gating FETs to reduce leakage in the off state
func (r *RegisterRegcoreType) GetFetodrive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreFieldFetodriveMask) != 0
}

// SetFetodrive If set, increases the gate drive on power gating FETs to reduce leakage in the off state
func (r *RegisterRegcoreType) SetFetodrive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegcoreFieldFetodriveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreFieldFetodriveMask)
	}
}

// RegisterRegcoresetType Digital Regulator Core Register
type RegisterRegcoresetType uint32

func (r *RegisterRegcoresetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegcoresetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegcoresetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegcoresetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegcoresetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRegcoresetFieldReg0_targEnumType uint8

const (
	// RegisterRegcoresetFieldReg0targEnumReg0_targ_0 Power gated off
	RegisterRegcoresetFieldReg0targEnumReg0_targ_0 RegisterRegcoresetFieldReg0_targEnumType = 0x0

	// RegisterRegcoresetFieldReg0targEnumReg0_targ_1 Target core voltage = 0.725V
	RegisterRegcoresetFieldReg0targEnumReg0_targ_1 RegisterRegcoresetFieldReg0_targEnumType = 0x1

	// RegisterRegcoresetFieldReg0targEnumReg0_targ_2 Target core voltage = 0.750V
	RegisterRegcoresetFieldReg0targEnumReg0_targ_2 RegisterRegcoresetFieldReg0_targEnumType = 0x2

	// RegisterRegcoresetFieldReg0targEnumReg0_targ_3 Target core voltage = 0.775V
	RegisterRegcoresetFieldReg0targEnumReg0_targ_3 RegisterRegcoresetFieldReg0_targEnumType = 0x3

	// RegisterRegcoresetFieldReg0targEnumReg0_targ_16 Target core voltage = 1.100V
	RegisterRegcoresetFieldReg0targEnumReg0_targ_16 RegisterRegcoresetFieldReg0_targEnumType = 0x10

	// RegisterRegcoresetFieldReg0targEnumReg0_targ_30 Target core voltage = 1.450V
	RegisterRegcoresetFieldReg0targEnumReg0_targ_30 RegisterRegcoresetFieldReg0_targEnumType = 0x1e

	// RegisterRegcoresetFieldReg0targEnumReg0_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoresetFieldReg0targEnumReg0_targ_31 RegisterRegcoresetFieldReg0_targEnumType = 0x1f

	RegisterRegcoresetFieldReg0targShift = 0
	RegisterRegcoresetFieldReg0targMask  = 0x1f
)

// GetReg0targ This field defines the target voltage for the ARM core power domain
func (r *RegisterRegcoresetType) GetReg0targ() RegisterRegcoresetFieldReg0_targEnumType {
	return RegisterRegcoresetFieldReg0_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoresetFieldReg0targMask) >> RegisterRegcoresetFieldReg0targShift)
}

// SetReg0targ This field defines the target voltage for the ARM core power domain
func (r *RegisterRegcoresetType) SetReg0targ(value RegisterRegcoresetFieldReg0_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoresetFieldReg0targMask)|(uint32(value)<<RegisterRegcoresetFieldReg0targShift))
}

type RegisterRegcoresetFieldReg0_adjEnumType uint8

const (
	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_0 No adjustment
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_0 RegisterRegcoresetFieldReg0_adjEnumType = 0x0

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_1 + 0.25%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_1 RegisterRegcoresetFieldReg0_adjEnumType = 0x1

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_2 + 0.50%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_2 RegisterRegcoresetFieldReg0_adjEnumType = 0x2

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_3 + 0.75%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_3 RegisterRegcoresetFieldReg0_adjEnumType = 0x3

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_4 + 1.00%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_4 RegisterRegcoresetFieldReg0_adjEnumType = 0x4

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_5 + 1.25%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_5 RegisterRegcoresetFieldReg0_adjEnumType = 0x5

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_6 + 1.50%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_6 RegisterRegcoresetFieldReg0_adjEnumType = 0x6

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_7 + 1.75%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_7 RegisterRegcoresetFieldReg0_adjEnumType = 0x7

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_8 - 0.25%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_8 RegisterRegcoresetFieldReg0_adjEnumType = 0x8

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_9 - 0.50%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_9 RegisterRegcoresetFieldReg0_adjEnumType = 0x9

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_10 - 0.75%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_10 RegisterRegcoresetFieldReg0_adjEnumType = 0xa

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_11 - 1.00%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_11 RegisterRegcoresetFieldReg0_adjEnumType = 0xb

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_12 - 1.25%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_12 RegisterRegcoresetFieldReg0_adjEnumType = 0xc

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_13 - 1.50%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_13 RegisterRegcoresetFieldReg0_adjEnumType = 0xd

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_14 - 1.75%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_14 RegisterRegcoresetFieldReg0_adjEnumType = 0xe

	// RegisterRegcoresetFieldReg0adjEnumReg0_adj_15 - 2.00%
	RegisterRegcoresetFieldReg0adjEnumReg0_adj_15 RegisterRegcoresetFieldReg0_adjEnumType = 0xf

	RegisterRegcoresetFieldReg0adjShift = 5
	RegisterRegcoresetFieldReg0adjMask  = 0x1e0
)

// GetReg0adj This bit field defines the adjustment bits to calibrate the target value of Reg0. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoresetType) GetReg0adj() RegisterRegcoresetFieldReg0_adjEnumType {
	return RegisterRegcoresetFieldReg0_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoresetFieldReg0adjMask) >> RegisterRegcoresetFieldReg0adjShift)
}

// SetReg0adj This bit field defines the adjustment bits to calibrate the target value of Reg0. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoresetType) SetReg0adj(value RegisterRegcoresetFieldReg0_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoresetFieldReg0adjMask)|(uint32(value)<<RegisterRegcoresetFieldReg0adjShift))
}

type RegisterRegcoresetFieldReg1_targEnumType uint8

const (
	// RegisterRegcoresetFieldReg1targEnumReg1_targ_0 Power gated off
	RegisterRegcoresetFieldReg1targEnumReg1_targ_0 RegisterRegcoresetFieldReg1_targEnumType = 0x0

	// RegisterRegcoresetFieldReg1targEnumReg1_targ_1 Target core voltage = 0.725V
	RegisterRegcoresetFieldReg1targEnumReg1_targ_1 RegisterRegcoresetFieldReg1_targEnumType = 0x1

	// RegisterRegcoresetFieldReg1targEnumReg1_targ_2 Target core voltage = 0.750V
	RegisterRegcoresetFieldReg1targEnumReg1_targ_2 RegisterRegcoresetFieldReg1_targEnumType = 0x2

	// RegisterRegcoresetFieldReg1targEnumReg1_targ_3 Target core voltage = 0.775V
	RegisterRegcoresetFieldReg1targEnumReg1_targ_3 RegisterRegcoresetFieldReg1_targEnumType = 0x3

	// RegisterRegcoresetFieldReg1targEnumReg1_targ_16 Target core voltage = 1.100V
	RegisterRegcoresetFieldReg1targEnumReg1_targ_16 RegisterRegcoresetFieldReg1_targEnumType = 0x10

	// RegisterRegcoresetFieldReg1targEnumReg1_targ_30 Target core voltage = 1.450V
	RegisterRegcoresetFieldReg1targEnumReg1_targ_30 RegisterRegcoresetFieldReg1_targEnumType = 0x1e

	// RegisterRegcoresetFieldReg1targEnumReg1_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoresetFieldReg1targEnumReg1_targ_31 RegisterRegcoresetFieldReg1_targEnumType = 0x1f

	RegisterRegcoresetFieldReg1targShift = 9
	RegisterRegcoresetFieldReg1targMask  = 0x3e00
)

// GetReg1targ This bit field defines the target voltage for the vpu/gpu power domain. Single bit increments reflect 25mV core voltage steps. Not all steps will make sense to use either because of input supply limitations or load operation.
func (r *RegisterRegcoresetType) GetReg1targ() RegisterRegcoresetFieldReg1_targEnumType {
	return RegisterRegcoresetFieldReg1_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoresetFieldReg1targMask) >> RegisterRegcoresetFieldReg1targShift)
}

// SetReg1targ This bit field defines the target voltage for the vpu/gpu power domain. Single bit increments reflect 25mV core voltage steps. Not all steps will make sense to use either because of input supply limitations or load operation.
func (r *RegisterRegcoresetType) SetReg1targ(value RegisterRegcoresetFieldReg1_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoresetFieldReg1targMask)|(uint32(value)<<RegisterRegcoresetFieldReg1targShift))
}

type RegisterRegcoresetFieldReg1_adjEnumType uint8

const (
	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_0 No adjustment
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_0 RegisterRegcoresetFieldReg1_adjEnumType = 0x0

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_1 + 0.25%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_1 RegisterRegcoresetFieldReg1_adjEnumType = 0x1

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_2 + 0.50%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_2 RegisterRegcoresetFieldReg1_adjEnumType = 0x2

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_3 + 0.75%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_3 RegisterRegcoresetFieldReg1_adjEnumType = 0x3

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_4 + 1.00%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_4 RegisterRegcoresetFieldReg1_adjEnumType = 0x4

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_5 + 1.25%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_5 RegisterRegcoresetFieldReg1_adjEnumType = 0x5

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_6 + 1.50%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_6 RegisterRegcoresetFieldReg1_adjEnumType = 0x6

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_7 + 1.75%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_7 RegisterRegcoresetFieldReg1_adjEnumType = 0x7

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_8 - 0.25%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_8 RegisterRegcoresetFieldReg1_adjEnumType = 0x8

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_9 - 0.50%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_9 RegisterRegcoresetFieldReg1_adjEnumType = 0x9

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_10 - 0.75%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_10 RegisterRegcoresetFieldReg1_adjEnumType = 0xa

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_11 - 1.00%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_11 RegisterRegcoresetFieldReg1_adjEnumType = 0xb

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_12 - 1.25%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_12 RegisterRegcoresetFieldReg1_adjEnumType = 0xc

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_13 - 1.50%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_13 RegisterRegcoresetFieldReg1_adjEnumType = 0xd

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_14 - 1.75%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_14 RegisterRegcoresetFieldReg1_adjEnumType = 0xe

	// RegisterRegcoresetFieldReg1adjEnumReg1_adj_15 - 2.00%
	RegisterRegcoresetFieldReg1adjEnumReg1_adj_15 RegisterRegcoresetFieldReg1_adjEnumType = 0xf

	RegisterRegcoresetFieldReg1adjShift = 14
	RegisterRegcoresetFieldReg1adjMask  = 0x3c000
)

// GetReg1adj This bit field defines the adjustment bits to calibrate the target value of Reg1. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoresetType) GetReg1adj() RegisterRegcoresetFieldReg1_adjEnumType {
	return RegisterRegcoresetFieldReg1_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoresetFieldReg1adjMask) >> RegisterRegcoresetFieldReg1adjShift)
}

// SetReg1adj This bit field defines the adjustment bits to calibrate the target value of Reg1. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoresetType) SetReg1adj(value RegisterRegcoresetFieldReg1_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoresetFieldReg1adjMask)|(uint32(value)<<RegisterRegcoresetFieldReg1adjShift))
}

type RegisterRegcoresetFieldReg2_targEnumType uint8

const (
	// RegisterRegcoresetFieldReg2targEnumReg2_targ_0 Power gated off
	RegisterRegcoresetFieldReg2targEnumReg2_targ_0 RegisterRegcoresetFieldReg2_targEnumType = 0x0

	// RegisterRegcoresetFieldReg2targEnumReg2_targ_1 Target core voltage = 0.725V
	RegisterRegcoresetFieldReg2targEnumReg2_targ_1 RegisterRegcoresetFieldReg2_targEnumType = 0x1

	// RegisterRegcoresetFieldReg2targEnumReg2_targ_2 Target core voltage = 0.750V
	RegisterRegcoresetFieldReg2targEnumReg2_targ_2 RegisterRegcoresetFieldReg2_targEnumType = 0x2

	// RegisterRegcoresetFieldReg2targEnumReg2_targ_3 Target core voltage = 0.775V
	RegisterRegcoresetFieldReg2targEnumReg2_targ_3 RegisterRegcoresetFieldReg2_targEnumType = 0x3

	// RegisterRegcoresetFieldReg2targEnumReg2_targ_16 Target core voltage = 1.100V
	RegisterRegcoresetFieldReg2targEnumReg2_targ_16 RegisterRegcoresetFieldReg2_targEnumType = 0x10

	// RegisterRegcoresetFieldReg2targEnumReg2_targ_30 Target core voltage = 1.450V
	RegisterRegcoresetFieldReg2targEnumReg2_targ_30 RegisterRegcoresetFieldReg2_targEnumType = 0x1e

	// RegisterRegcoresetFieldReg2targEnumReg2_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoresetFieldReg2targEnumReg2_targ_31 RegisterRegcoresetFieldReg2_targEnumType = 0x1f

	RegisterRegcoresetFieldReg2targShift = 18
	RegisterRegcoresetFieldReg2targMask  = 0x7c0000
)

// GetReg2targ This field defines the target voltage for the SOC power domain
func (r *RegisterRegcoresetType) GetReg2targ() RegisterRegcoresetFieldReg2_targEnumType {
	return RegisterRegcoresetFieldReg2_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoresetFieldReg2targMask) >> RegisterRegcoresetFieldReg2targShift)
}

// SetReg2targ This field defines the target voltage for the SOC power domain
func (r *RegisterRegcoresetType) SetReg2targ(value RegisterRegcoresetFieldReg2_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoresetFieldReg2targMask)|(uint32(value)<<RegisterRegcoresetFieldReg2targShift))
}

type RegisterRegcoresetFieldReg2_adjEnumType uint8

const (
	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_0 No adjustment
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_0 RegisterRegcoresetFieldReg2_adjEnumType = 0x0

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_1 + 0.25%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_1 RegisterRegcoresetFieldReg2_adjEnumType = 0x1

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_2 + 0.50%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_2 RegisterRegcoresetFieldReg2_adjEnumType = 0x2

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_3 + 0.75%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_3 RegisterRegcoresetFieldReg2_adjEnumType = 0x3

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_4 + 1.00%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_4 RegisterRegcoresetFieldReg2_adjEnumType = 0x4

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_5 + 1.25%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_5 RegisterRegcoresetFieldReg2_adjEnumType = 0x5

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_6 + 1.50%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_6 RegisterRegcoresetFieldReg2_adjEnumType = 0x6

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_7 + 1.75%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_7 RegisterRegcoresetFieldReg2_adjEnumType = 0x7

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_8 - 0.25%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_8 RegisterRegcoresetFieldReg2_adjEnumType = 0x8

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_9 - 0.50%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_9 RegisterRegcoresetFieldReg2_adjEnumType = 0x9

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_10 - 0.75%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_10 RegisterRegcoresetFieldReg2_adjEnumType = 0xa

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_11 - 1.00%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_11 RegisterRegcoresetFieldReg2_adjEnumType = 0xb

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_12 - 1.25%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_12 RegisterRegcoresetFieldReg2_adjEnumType = 0xc

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_13 - 1.50%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_13 RegisterRegcoresetFieldReg2_adjEnumType = 0xd

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_14 - 1.75%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_14 RegisterRegcoresetFieldReg2_adjEnumType = 0xe

	// RegisterRegcoresetFieldReg2adjEnumReg2_adj_15 - 2.00%
	RegisterRegcoresetFieldReg2adjEnumReg2_adj_15 RegisterRegcoresetFieldReg2_adjEnumType = 0xf

	RegisterRegcoresetFieldReg2adjShift = 23
	RegisterRegcoresetFieldReg2adjMask  = 0x7800000
)

// GetReg2adj This bit field defines the adjustment bits to calibrate the target value of Reg2. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoresetType) GetReg2adj() RegisterRegcoresetFieldReg2_adjEnumType {
	return RegisterRegcoresetFieldReg2_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoresetFieldReg2adjMask) >> RegisterRegcoresetFieldReg2adjShift)
}

// SetReg2adj This bit field defines the adjustment bits to calibrate the target value of Reg2. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoresetType) SetReg2adj(value RegisterRegcoresetFieldReg2_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoresetFieldReg2adjMask)|(uint32(value)<<RegisterRegcoresetFieldReg2adjShift))
}

type RegisterRegcoresetFieldRamp_rateEnumType uint8

const (
	// RegisterRegcoresetFieldRamprateEnumRamp_rate_0 Fast
	RegisterRegcoresetFieldRamprateEnumRamp_rate_0 RegisterRegcoresetFieldRamp_rateEnumType = 0x0

	// RegisterRegcoresetFieldRamprateEnumRamp_rate_1 Medium Fast
	RegisterRegcoresetFieldRamprateEnumRamp_rate_1 RegisterRegcoresetFieldRamp_rateEnumType = 0x1

	// RegisterRegcoresetFieldRamprateEnumRamp_rate_2 Medium Slow
	RegisterRegcoresetFieldRamprateEnumRamp_rate_2 RegisterRegcoresetFieldRamp_rateEnumType = 0x2

	// RegisterRegcoresetFieldRamprateEnumRamp_rate_3 Slow
	RegisterRegcoresetFieldRamprateEnumRamp_rate_3 RegisterRegcoresetFieldRamp_rateEnumType = 0x3

	RegisterRegcoresetFieldRamprateShift = 27
	RegisterRegcoresetFieldRamprateMask  = 0x18000000
)

// GetRamprate Regulator voltage ramp rate.
func (r *RegisterRegcoresetType) GetRamprate() RegisterRegcoresetFieldRamp_rateEnumType {
	return RegisterRegcoresetFieldRamp_rateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoresetFieldRamprateMask) >> RegisterRegcoresetFieldRamprateShift)
}

// SetRamprate Regulator voltage ramp rate.
func (r *RegisterRegcoresetType) SetRamprate(value RegisterRegcoresetFieldRamp_rateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoresetFieldRamprateMask)|(uint32(value)<<RegisterRegcoresetFieldRamprateShift))
}

const (
	RegisterRegcoresetFieldFetodriveShift = 29
	RegisterRegcoresetFieldFetodriveMask  = 0x20000000
)

// GetFetodrive If set, increases the gate drive on power gating FETs to reduce leakage in the off state
func (r *RegisterRegcoresetType) GetFetodrive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegcoresetFieldFetodriveMask) != 0
}

// SetFetodrive If set, increases the gate drive on power gating FETs to reduce leakage in the off state
func (r *RegisterRegcoresetType) SetFetodrive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegcoresetFieldFetodriveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegcoresetFieldFetodriveMask)
	}
}

// RegisterRegcoreclrType Digital Regulator Core Register
type RegisterRegcoreclrType uint32

func (r *RegisterRegcoreclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegcoreclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegcoreclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegcoreclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegcoreclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRegcoreclrFieldReg0_targEnumType uint8

const (
	// RegisterRegcoreclrFieldReg0targEnumReg0_targ_0 Power gated off
	RegisterRegcoreclrFieldReg0targEnumReg0_targ_0 RegisterRegcoreclrFieldReg0_targEnumType = 0x0

	// RegisterRegcoreclrFieldReg0targEnumReg0_targ_1 Target core voltage = 0.725V
	RegisterRegcoreclrFieldReg0targEnumReg0_targ_1 RegisterRegcoreclrFieldReg0_targEnumType = 0x1

	// RegisterRegcoreclrFieldReg0targEnumReg0_targ_2 Target core voltage = 0.750V
	RegisterRegcoreclrFieldReg0targEnumReg0_targ_2 RegisterRegcoreclrFieldReg0_targEnumType = 0x2

	// RegisterRegcoreclrFieldReg0targEnumReg0_targ_3 Target core voltage = 0.775V
	RegisterRegcoreclrFieldReg0targEnumReg0_targ_3 RegisterRegcoreclrFieldReg0_targEnumType = 0x3

	// RegisterRegcoreclrFieldReg0targEnumReg0_targ_16 Target core voltage = 1.100V
	RegisterRegcoreclrFieldReg0targEnumReg0_targ_16 RegisterRegcoreclrFieldReg0_targEnumType = 0x10

	// RegisterRegcoreclrFieldReg0targEnumReg0_targ_30 Target core voltage = 1.450V
	RegisterRegcoreclrFieldReg0targEnumReg0_targ_30 RegisterRegcoreclrFieldReg0_targEnumType = 0x1e

	// RegisterRegcoreclrFieldReg0targEnumReg0_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoreclrFieldReg0targEnumReg0_targ_31 RegisterRegcoreclrFieldReg0_targEnumType = 0x1f

	RegisterRegcoreclrFieldReg0targShift = 0
	RegisterRegcoreclrFieldReg0targMask  = 0x1f
)

// GetReg0targ This field defines the target voltage for the ARM core power domain
func (r *RegisterRegcoreclrType) GetReg0targ() RegisterRegcoreclrFieldReg0_targEnumType {
	return RegisterRegcoreclrFieldReg0_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreclrFieldReg0targMask) >> RegisterRegcoreclrFieldReg0targShift)
}

// SetReg0targ This field defines the target voltage for the ARM core power domain
func (r *RegisterRegcoreclrType) SetReg0targ(value RegisterRegcoreclrFieldReg0_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreclrFieldReg0targMask)|(uint32(value)<<RegisterRegcoreclrFieldReg0targShift))
}

type RegisterRegcoreclrFieldReg0_adjEnumType uint8

const (
	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_0 No adjustment
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_0 RegisterRegcoreclrFieldReg0_adjEnumType = 0x0

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_1 + 0.25%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_1 RegisterRegcoreclrFieldReg0_adjEnumType = 0x1

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_2 + 0.50%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_2 RegisterRegcoreclrFieldReg0_adjEnumType = 0x2

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_3 + 0.75%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_3 RegisterRegcoreclrFieldReg0_adjEnumType = 0x3

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_4 + 1.00%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_4 RegisterRegcoreclrFieldReg0_adjEnumType = 0x4

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_5 + 1.25%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_5 RegisterRegcoreclrFieldReg0_adjEnumType = 0x5

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_6 + 1.50%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_6 RegisterRegcoreclrFieldReg0_adjEnumType = 0x6

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_7 + 1.75%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_7 RegisterRegcoreclrFieldReg0_adjEnumType = 0x7

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_8 - 0.25%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_8 RegisterRegcoreclrFieldReg0_adjEnumType = 0x8

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_9 - 0.50%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_9 RegisterRegcoreclrFieldReg0_adjEnumType = 0x9

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_10 - 0.75%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_10 RegisterRegcoreclrFieldReg0_adjEnumType = 0xa

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_11 - 1.00%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_11 RegisterRegcoreclrFieldReg0_adjEnumType = 0xb

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_12 - 1.25%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_12 RegisterRegcoreclrFieldReg0_adjEnumType = 0xc

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_13 - 1.50%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_13 RegisterRegcoreclrFieldReg0_adjEnumType = 0xd

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_14 - 1.75%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_14 RegisterRegcoreclrFieldReg0_adjEnumType = 0xe

	// RegisterRegcoreclrFieldReg0adjEnumReg0_adj_15 - 2.00%
	RegisterRegcoreclrFieldReg0adjEnumReg0_adj_15 RegisterRegcoreclrFieldReg0_adjEnumType = 0xf

	RegisterRegcoreclrFieldReg0adjShift = 5
	RegisterRegcoreclrFieldReg0adjMask  = 0x1e0
)

// GetReg0adj This bit field defines the adjustment bits to calibrate the target value of Reg0. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreclrType) GetReg0adj() RegisterRegcoreclrFieldReg0_adjEnumType {
	return RegisterRegcoreclrFieldReg0_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreclrFieldReg0adjMask) >> RegisterRegcoreclrFieldReg0adjShift)
}

// SetReg0adj This bit field defines the adjustment bits to calibrate the target value of Reg0. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreclrType) SetReg0adj(value RegisterRegcoreclrFieldReg0_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreclrFieldReg0adjMask)|(uint32(value)<<RegisterRegcoreclrFieldReg0adjShift))
}

type RegisterRegcoreclrFieldReg1_targEnumType uint8

const (
	// RegisterRegcoreclrFieldReg1targEnumReg1_targ_0 Power gated off
	RegisterRegcoreclrFieldReg1targEnumReg1_targ_0 RegisterRegcoreclrFieldReg1_targEnumType = 0x0

	// RegisterRegcoreclrFieldReg1targEnumReg1_targ_1 Target core voltage = 0.725V
	RegisterRegcoreclrFieldReg1targEnumReg1_targ_1 RegisterRegcoreclrFieldReg1_targEnumType = 0x1

	// RegisterRegcoreclrFieldReg1targEnumReg1_targ_2 Target core voltage = 0.750V
	RegisterRegcoreclrFieldReg1targEnumReg1_targ_2 RegisterRegcoreclrFieldReg1_targEnumType = 0x2

	// RegisterRegcoreclrFieldReg1targEnumReg1_targ_3 Target core voltage = 0.775V
	RegisterRegcoreclrFieldReg1targEnumReg1_targ_3 RegisterRegcoreclrFieldReg1_targEnumType = 0x3

	// RegisterRegcoreclrFieldReg1targEnumReg1_targ_16 Target core voltage = 1.100V
	RegisterRegcoreclrFieldReg1targEnumReg1_targ_16 RegisterRegcoreclrFieldReg1_targEnumType = 0x10

	// RegisterRegcoreclrFieldReg1targEnumReg1_targ_30 Target core voltage = 1.450V
	RegisterRegcoreclrFieldReg1targEnumReg1_targ_30 RegisterRegcoreclrFieldReg1_targEnumType = 0x1e

	// RegisterRegcoreclrFieldReg1targEnumReg1_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoreclrFieldReg1targEnumReg1_targ_31 RegisterRegcoreclrFieldReg1_targEnumType = 0x1f

	RegisterRegcoreclrFieldReg1targShift = 9
	RegisterRegcoreclrFieldReg1targMask  = 0x3e00
)

// GetReg1targ This bit field defines the target voltage for the vpu/gpu power domain. Single bit increments reflect 25mV core voltage steps. Not all steps will make sense to use either because of input supply limitations or load operation.
func (r *RegisterRegcoreclrType) GetReg1targ() RegisterRegcoreclrFieldReg1_targEnumType {
	return RegisterRegcoreclrFieldReg1_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreclrFieldReg1targMask) >> RegisterRegcoreclrFieldReg1targShift)
}

// SetReg1targ This bit field defines the target voltage for the vpu/gpu power domain. Single bit increments reflect 25mV core voltage steps. Not all steps will make sense to use either because of input supply limitations or load operation.
func (r *RegisterRegcoreclrType) SetReg1targ(value RegisterRegcoreclrFieldReg1_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreclrFieldReg1targMask)|(uint32(value)<<RegisterRegcoreclrFieldReg1targShift))
}

type RegisterRegcoreclrFieldReg1_adjEnumType uint8

const (
	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_0 No adjustment
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_0 RegisterRegcoreclrFieldReg1_adjEnumType = 0x0

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_1 + 0.25%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_1 RegisterRegcoreclrFieldReg1_adjEnumType = 0x1

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_2 + 0.50%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_2 RegisterRegcoreclrFieldReg1_adjEnumType = 0x2

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_3 + 0.75%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_3 RegisterRegcoreclrFieldReg1_adjEnumType = 0x3

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_4 + 1.00%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_4 RegisterRegcoreclrFieldReg1_adjEnumType = 0x4

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_5 + 1.25%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_5 RegisterRegcoreclrFieldReg1_adjEnumType = 0x5

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_6 + 1.50%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_6 RegisterRegcoreclrFieldReg1_adjEnumType = 0x6

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_7 + 1.75%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_7 RegisterRegcoreclrFieldReg1_adjEnumType = 0x7

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_8 - 0.25%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_8 RegisterRegcoreclrFieldReg1_adjEnumType = 0x8

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_9 - 0.50%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_9 RegisterRegcoreclrFieldReg1_adjEnumType = 0x9

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_10 - 0.75%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_10 RegisterRegcoreclrFieldReg1_adjEnumType = 0xa

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_11 - 1.00%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_11 RegisterRegcoreclrFieldReg1_adjEnumType = 0xb

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_12 - 1.25%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_12 RegisterRegcoreclrFieldReg1_adjEnumType = 0xc

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_13 - 1.50%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_13 RegisterRegcoreclrFieldReg1_adjEnumType = 0xd

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_14 - 1.75%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_14 RegisterRegcoreclrFieldReg1_adjEnumType = 0xe

	// RegisterRegcoreclrFieldReg1adjEnumReg1_adj_15 - 2.00%
	RegisterRegcoreclrFieldReg1adjEnumReg1_adj_15 RegisterRegcoreclrFieldReg1_adjEnumType = 0xf

	RegisterRegcoreclrFieldReg1adjShift = 14
	RegisterRegcoreclrFieldReg1adjMask  = 0x3c000
)

// GetReg1adj This bit field defines the adjustment bits to calibrate the target value of Reg1. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreclrType) GetReg1adj() RegisterRegcoreclrFieldReg1_adjEnumType {
	return RegisterRegcoreclrFieldReg1_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreclrFieldReg1adjMask) >> RegisterRegcoreclrFieldReg1adjShift)
}

// SetReg1adj This bit field defines the adjustment bits to calibrate the target value of Reg1. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreclrType) SetReg1adj(value RegisterRegcoreclrFieldReg1_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreclrFieldReg1adjMask)|(uint32(value)<<RegisterRegcoreclrFieldReg1adjShift))
}

type RegisterRegcoreclrFieldReg2_targEnumType uint8

const (
	// RegisterRegcoreclrFieldReg2targEnumReg2_targ_0 Power gated off
	RegisterRegcoreclrFieldReg2targEnumReg2_targ_0 RegisterRegcoreclrFieldReg2_targEnumType = 0x0

	// RegisterRegcoreclrFieldReg2targEnumReg2_targ_1 Target core voltage = 0.725V
	RegisterRegcoreclrFieldReg2targEnumReg2_targ_1 RegisterRegcoreclrFieldReg2_targEnumType = 0x1

	// RegisterRegcoreclrFieldReg2targEnumReg2_targ_2 Target core voltage = 0.750V
	RegisterRegcoreclrFieldReg2targEnumReg2_targ_2 RegisterRegcoreclrFieldReg2_targEnumType = 0x2

	// RegisterRegcoreclrFieldReg2targEnumReg2_targ_3 Target core voltage = 0.775V
	RegisterRegcoreclrFieldReg2targEnumReg2_targ_3 RegisterRegcoreclrFieldReg2_targEnumType = 0x3

	// RegisterRegcoreclrFieldReg2targEnumReg2_targ_16 Target core voltage = 1.100V
	RegisterRegcoreclrFieldReg2targEnumReg2_targ_16 RegisterRegcoreclrFieldReg2_targEnumType = 0x10

	// RegisterRegcoreclrFieldReg2targEnumReg2_targ_30 Target core voltage = 1.450V
	RegisterRegcoreclrFieldReg2targEnumReg2_targ_30 RegisterRegcoreclrFieldReg2_targEnumType = 0x1e

	// RegisterRegcoreclrFieldReg2targEnumReg2_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoreclrFieldReg2targEnumReg2_targ_31 RegisterRegcoreclrFieldReg2_targEnumType = 0x1f

	RegisterRegcoreclrFieldReg2targShift = 18
	RegisterRegcoreclrFieldReg2targMask  = 0x7c0000
)

// GetReg2targ This field defines the target voltage for the SOC power domain
func (r *RegisterRegcoreclrType) GetReg2targ() RegisterRegcoreclrFieldReg2_targEnumType {
	return RegisterRegcoreclrFieldReg2_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreclrFieldReg2targMask) >> RegisterRegcoreclrFieldReg2targShift)
}

// SetReg2targ This field defines the target voltage for the SOC power domain
func (r *RegisterRegcoreclrType) SetReg2targ(value RegisterRegcoreclrFieldReg2_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreclrFieldReg2targMask)|(uint32(value)<<RegisterRegcoreclrFieldReg2targShift))
}

type RegisterRegcoreclrFieldReg2_adjEnumType uint8

const (
	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_0 No adjustment
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_0 RegisterRegcoreclrFieldReg2_adjEnumType = 0x0

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_1 + 0.25%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_1 RegisterRegcoreclrFieldReg2_adjEnumType = 0x1

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_2 + 0.50%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_2 RegisterRegcoreclrFieldReg2_adjEnumType = 0x2

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_3 + 0.75%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_3 RegisterRegcoreclrFieldReg2_adjEnumType = 0x3

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_4 + 1.00%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_4 RegisterRegcoreclrFieldReg2_adjEnumType = 0x4

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_5 + 1.25%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_5 RegisterRegcoreclrFieldReg2_adjEnumType = 0x5

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_6 + 1.50%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_6 RegisterRegcoreclrFieldReg2_adjEnumType = 0x6

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_7 + 1.75%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_7 RegisterRegcoreclrFieldReg2_adjEnumType = 0x7

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_8 - 0.25%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_8 RegisterRegcoreclrFieldReg2_adjEnumType = 0x8

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_9 - 0.50%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_9 RegisterRegcoreclrFieldReg2_adjEnumType = 0x9

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_10 - 0.75%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_10 RegisterRegcoreclrFieldReg2_adjEnumType = 0xa

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_11 - 1.00%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_11 RegisterRegcoreclrFieldReg2_adjEnumType = 0xb

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_12 - 1.25%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_12 RegisterRegcoreclrFieldReg2_adjEnumType = 0xc

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_13 - 1.50%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_13 RegisterRegcoreclrFieldReg2_adjEnumType = 0xd

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_14 - 1.75%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_14 RegisterRegcoreclrFieldReg2_adjEnumType = 0xe

	// RegisterRegcoreclrFieldReg2adjEnumReg2_adj_15 - 2.00%
	RegisterRegcoreclrFieldReg2adjEnumReg2_adj_15 RegisterRegcoreclrFieldReg2_adjEnumType = 0xf

	RegisterRegcoreclrFieldReg2adjShift = 23
	RegisterRegcoreclrFieldReg2adjMask  = 0x7800000
)

// GetReg2adj This bit field defines the adjustment bits to calibrate the target value of Reg2. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreclrType) GetReg2adj() RegisterRegcoreclrFieldReg2_adjEnumType {
	return RegisterRegcoreclrFieldReg2_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreclrFieldReg2adjMask) >> RegisterRegcoreclrFieldReg2adjShift)
}

// SetReg2adj This bit field defines the adjustment bits to calibrate the target value of Reg2. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoreclrType) SetReg2adj(value RegisterRegcoreclrFieldReg2_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreclrFieldReg2adjMask)|(uint32(value)<<RegisterRegcoreclrFieldReg2adjShift))
}

type RegisterRegcoreclrFieldRamp_rateEnumType uint8

const (
	// RegisterRegcoreclrFieldRamprateEnumRamp_rate_0 Fast
	RegisterRegcoreclrFieldRamprateEnumRamp_rate_0 RegisterRegcoreclrFieldRamp_rateEnumType = 0x0

	// RegisterRegcoreclrFieldRamprateEnumRamp_rate_1 Medium Fast
	RegisterRegcoreclrFieldRamprateEnumRamp_rate_1 RegisterRegcoreclrFieldRamp_rateEnumType = 0x1

	// RegisterRegcoreclrFieldRamprateEnumRamp_rate_2 Medium Slow
	RegisterRegcoreclrFieldRamprateEnumRamp_rate_2 RegisterRegcoreclrFieldRamp_rateEnumType = 0x2

	// RegisterRegcoreclrFieldRamprateEnumRamp_rate_3 Slow
	RegisterRegcoreclrFieldRamprateEnumRamp_rate_3 RegisterRegcoreclrFieldRamp_rateEnumType = 0x3

	RegisterRegcoreclrFieldRamprateShift = 27
	RegisterRegcoreclrFieldRamprateMask  = 0x18000000
)

// GetRamprate Regulator voltage ramp rate.
func (r *RegisterRegcoreclrType) GetRamprate() RegisterRegcoreclrFieldRamp_rateEnumType {
	return RegisterRegcoreclrFieldRamp_rateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreclrFieldRamprateMask) >> RegisterRegcoreclrFieldRamprateShift)
}

// SetRamprate Regulator voltage ramp rate.
func (r *RegisterRegcoreclrType) SetRamprate(value RegisterRegcoreclrFieldRamp_rateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreclrFieldRamprateMask)|(uint32(value)<<RegisterRegcoreclrFieldRamprateShift))
}

const (
	RegisterRegcoreclrFieldFetodriveShift = 29
	RegisterRegcoreclrFieldFetodriveMask  = 0x20000000
)

// GetFetodrive If set, increases the gate drive on power gating FETs to reduce leakage in the off state
func (r *RegisterRegcoreclrType) GetFetodrive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegcoreclrFieldFetodriveMask) != 0
}

// SetFetodrive If set, increases the gate drive on power gating FETs to reduce leakage in the off state
func (r *RegisterRegcoreclrType) SetFetodrive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegcoreclrFieldFetodriveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegcoreclrFieldFetodriveMask)
	}
}

// RegisterRegcoretogType Digital Regulator Core Register
type RegisterRegcoretogType uint32

func (r *RegisterRegcoretogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegcoretogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegcoretogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegcoretogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegcoretogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRegcoretogFieldReg0_targEnumType uint8

const (
	// RegisterRegcoretogFieldReg0targEnumReg0_targ_0 Power gated off
	RegisterRegcoretogFieldReg0targEnumReg0_targ_0 RegisterRegcoretogFieldReg0_targEnumType = 0x0

	// RegisterRegcoretogFieldReg0targEnumReg0_targ_1 Target core voltage = 0.725V
	RegisterRegcoretogFieldReg0targEnumReg0_targ_1 RegisterRegcoretogFieldReg0_targEnumType = 0x1

	// RegisterRegcoretogFieldReg0targEnumReg0_targ_2 Target core voltage = 0.750V
	RegisterRegcoretogFieldReg0targEnumReg0_targ_2 RegisterRegcoretogFieldReg0_targEnumType = 0x2

	// RegisterRegcoretogFieldReg0targEnumReg0_targ_3 Target core voltage = 0.775V
	RegisterRegcoretogFieldReg0targEnumReg0_targ_3 RegisterRegcoretogFieldReg0_targEnumType = 0x3

	// RegisterRegcoretogFieldReg0targEnumReg0_targ_16 Target core voltage = 1.100V
	RegisterRegcoretogFieldReg0targEnumReg0_targ_16 RegisterRegcoretogFieldReg0_targEnumType = 0x10

	// RegisterRegcoretogFieldReg0targEnumReg0_targ_30 Target core voltage = 1.450V
	RegisterRegcoretogFieldReg0targEnumReg0_targ_30 RegisterRegcoretogFieldReg0_targEnumType = 0x1e

	// RegisterRegcoretogFieldReg0targEnumReg0_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoretogFieldReg0targEnumReg0_targ_31 RegisterRegcoretogFieldReg0_targEnumType = 0x1f

	RegisterRegcoretogFieldReg0targShift = 0
	RegisterRegcoretogFieldReg0targMask  = 0x1f
)

// GetReg0targ This field defines the target voltage for the ARM core power domain
func (r *RegisterRegcoretogType) GetReg0targ() RegisterRegcoretogFieldReg0_targEnumType {
	return RegisterRegcoretogFieldReg0_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoretogFieldReg0targMask) >> RegisterRegcoretogFieldReg0targShift)
}

// SetReg0targ This field defines the target voltage for the ARM core power domain
func (r *RegisterRegcoretogType) SetReg0targ(value RegisterRegcoretogFieldReg0_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoretogFieldReg0targMask)|(uint32(value)<<RegisterRegcoretogFieldReg0targShift))
}

type RegisterRegcoretogFieldReg0_adjEnumType uint8

const (
	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_0 No adjustment
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_0 RegisterRegcoretogFieldReg0_adjEnumType = 0x0

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_1 + 0.25%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_1 RegisterRegcoretogFieldReg0_adjEnumType = 0x1

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_2 + 0.50%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_2 RegisterRegcoretogFieldReg0_adjEnumType = 0x2

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_3 + 0.75%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_3 RegisterRegcoretogFieldReg0_adjEnumType = 0x3

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_4 + 1.00%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_4 RegisterRegcoretogFieldReg0_adjEnumType = 0x4

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_5 + 1.25%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_5 RegisterRegcoretogFieldReg0_adjEnumType = 0x5

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_6 + 1.50%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_6 RegisterRegcoretogFieldReg0_adjEnumType = 0x6

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_7 + 1.75%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_7 RegisterRegcoretogFieldReg0_adjEnumType = 0x7

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_8 - 0.25%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_8 RegisterRegcoretogFieldReg0_adjEnumType = 0x8

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_9 - 0.50%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_9 RegisterRegcoretogFieldReg0_adjEnumType = 0x9

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_10 - 0.75%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_10 RegisterRegcoretogFieldReg0_adjEnumType = 0xa

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_11 - 1.00%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_11 RegisterRegcoretogFieldReg0_adjEnumType = 0xb

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_12 - 1.25%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_12 RegisterRegcoretogFieldReg0_adjEnumType = 0xc

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_13 - 1.50%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_13 RegisterRegcoretogFieldReg0_adjEnumType = 0xd

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_14 - 1.75%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_14 RegisterRegcoretogFieldReg0_adjEnumType = 0xe

	// RegisterRegcoretogFieldReg0adjEnumReg0_adj_15 - 2.00%
	RegisterRegcoretogFieldReg0adjEnumReg0_adj_15 RegisterRegcoretogFieldReg0_adjEnumType = 0xf

	RegisterRegcoretogFieldReg0adjShift = 5
	RegisterRegcoretogFieldReg0adjMask  = 0x1e0
)

// GetReg0adj This bit field defines the adjustment bits to calibrate the target value of Reg0. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoretogType) GetReg0adj() RegisterRegcoretogFieldReg0_adjEnumType {
	return RegisterRegcoretogFieldReg0_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoretogFieldReg0adjMask) >> RegisterRegcoretogFieldReg0adjShift)
}

// SetReg0adj This bit field defines the adjustment bits to calibrate the target value of Reg0. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoretogType) SetReg0adj(value RegisterRegcoretogFieldReg0_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoretogFieldReg0adjMask)|(uint32(value)<<RegisterRegcoretogFieldReg0adjShift))
}

type RegisterRegcoretogFieldReg1_targEnumType uint8

const (
	// RegisterRegcoretogFieldReg1targEnumReg1_targ_0 Power gated off
	RegisterRegcoretogFieldReg1targEnumReg1_targ_0 RegisterRegcoretogFieldReg1_targEnumType = 0x0

	// RegisterRegcoretogFieldReg1targEnumReg1_targ_1 Target core voltage = 0.725V
	RegisterRegcoretogFieldReg1targEnumReg1_targ_1 RegisterRegcoretogFieldReg1_targEnumType = 0x1

	// RegisterRegcoretogFieldReg1targEnumReg1_targ_2 Target core voltage = 0.750V
	RegisterRegcoretogFieldReg1targEnumReg1_targ_2 RegisterRegcoretogFieldReg1_targEnumType = 0x2

	// RegisterRegcoretogFieldReg1targEnumReg1_targ_3 Target core voltage = 0.775V
	RegisterRegcoretogFieldReg1targEnumReg1_targ_3 RegisterRegcoretogFieldReg1_targEnumType = 0x3

	// RegisterRegcoretogFieldReg1targEnumReg1_targ_16 Target core voltage = 1.100V
	RegisterRegcoretogFieldReg1targEnumReg1_targ_16 RegisterRegcoretogFieldReg1_targEnumType = 0x10

	// RegisterRegcoretogFieldReg1targEnumReg1_targ_30 Target core voltage = 1.450V
	RegisterRegcoretogFieldReg1targEnumReg1_targ_30 RegisterRegcoretogFieldReg1_targEnumType = 0x1e

	// RegisterRegcoretogFieldReg1targEnumReg1_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoretogFieldReg1targEnumReg1_targ_31 RegisterRegcoretogFieldReg1_targEnumType = 0x1f

	RegisterRegcoretogFieldReg1targShift = 9
	RegisterRegcoretogFieldReg1targMask  = 0x3e00
)

// GetReg1targ This bit field defines the target voltage for the vpu/gpu power domain. Single bit increments reflect 25mV core voltage steps. Not all steps will make sense to use either because of input supply limitations or load operation.
func (r *RegisterRegcoretogType) GetReg1targ() RegisterRegcoretogFieldReg1_targEnumType {
	return RegisterRegcoretogFieldReg1_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoretogFieldReg1targMask) >> RegisterRegcoretogFieldReg1targShift)
}

// SetReg1targ This bit field defines the target voltage for the vpu/gpu power domain. Single bit increments reflect 25mV core voltage steps. Not all steps will make sense to use either because of input supply limitations or load operation.
func (r *RegisterRegcoretogType) SetReg1targ(value RegisterRegcoretogFieldReg1_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoretogFieldReg1targMask)|(uint32(value)<<RegisterRegcoretogFieldReg1targShift))
}

type RegisterRegcoretogFieldReg1_adjEnumType uint8

const (
	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_0 No adjustment
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_0 RegisterRegcoretogFieldReg1_adjEnumType = 0x0

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_1 + 0.25%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_1 RegisterRegcoretogFieldReg1_adjEnumType = 0x1

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_2 + 0.50%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_2 RegisterRegcoretogFieldReg1_adjEnumType = 0x2

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_3 + 0.75%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_3 RegisterRegcoretogFieldReg1_adjEnumType = 0x3

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_4 + 1.00%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_4 RegisterRegcoretogFieldReg1_adjEnumType = 0x4

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_5 + 1.25%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_5 RegisterRegcoretogFieldReg1_adjEnumType = 0x5

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_6 + 1.50%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_6 RegisterRegcoretogFieldReg1_adjEnumType = 0x6

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_7 + 1.75%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_7 RegisterRegcoretogFieldReg1_adjEnumType = 0x7

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_8 - 0.25%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_8 RegisterRegcoretogFieldReg1_adjEnumType = 0x8

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_9 - 0.50%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_9 RegisterRegcoretogFieldReg1_adjEnumType = 0x9

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_10 - 0.75%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_10 RegisterRegcoretogFieldReg1_adjEnumType = 0xa

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_11 - 1.00%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_11 RegisterRegcoretogFieldReg1_adjEnumType = 0xb

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_12 - 1.25%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_12 RegisterRegcoretogFieldReg1_adjEnumType = 0xc

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_13 - 1.50%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_13 RegisterRegcoretogFieldReg1_adjEnumType = 0xd

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_14 - 1.75%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_14 RegisterRegcoretogFieldReg1_adjEnumType = 0xe

	// RegisterRegcoretogFieldReg1adjEnumReg1_adj_15 - 2.00%
	RegisterRegcoretogFieldReg1adjEnumReg1_adj_15 RegisterRegcoretogFieldReg1_adjEnumType = 0xf

	RegisterRegcoretogFieldReg1adjShift = 14
	RegisterRegcoretogFieldReg1adjMask  = 0x3c000
)

// GetReg1adj This bit field defines the adjustment bits to calibrate the target value of Reg1. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoretogType) GetReg1adj() RegisterRegcoretogFieldReg1_adjEnumType {
	return RegisterRegcoretogFieldReg1_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoretogFieldReg1adjMask) >> RegisterRegcoretogFieldReg1adjShift)
}

// SetReg1adj This bit field defines the adjustment bits to calibrate the target value of Reg1. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoretogType) SetReg1adj(value RegisterRegcoretogFieldReg1_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoretogFieldReg1adjMask)|(uint32(value)<<RegisterRegcoretogFieldReg1adjShift))
}

type RegisterRegcoretogFieldReg2_targEnumType uint8

const (
	// RegisterRegcoretogFieldReg2targEnumReg2_targ_0 Power gated off
	RegisterRegcoretogFieldReg2targEnumReg2_targ_0 RegisterRegcoretogFieldReg2_targEnumType = 0x0

	// RegisterRegcoretogFieldReg2targEnumReg2_targ_1 Target core voltage = 0.725V
	RegisterRegcoretogFieldReg2targEnumReg2_targ_1 RegisterRegcoretogFieldReg2_targEnumType = 0x1

	// RegisterRegcoretogFieldReg2targEnumReg2_targ_2 Target core voltage = 0.750V
	RegisterRegcoretogFieldReg2targEnumReg2_targ_2 RegisterRegcoretogFieldReg2_targEnumType = 0x2

	// RegisterRegcoretogFieldReg2targEnumReg2_targ_3 Target core voltage = 0.775V
	RegisterRegcoretogFieldReg2targEnumReg2_targ_3 RegisterRegcoretogFieldReg2_targEnumType = 0x3

	// RegisterRegcoretogFieldReg2targEnumReg2_targ_16 Target core voltage = 1.100V
	RegisterRegcoretogFieldReg2targEnumReg2_targ_16 RegisterRegcoretogFieldReg2_targEnumType = 0x10

	// RegisterRegcoretogFieldReg2targEnumReg2_targ_30 Target core voltage = 1.450V
	RegisterRegcoretogFieldReg2targEnumReg2_targ_30 RegisterRegcoretogFieldReg2_targEnumType = 0x1e

	// RegisterRegcoretogFieldReg2targEnumReg2_targ_31 Power FET switched full on. No regulation.
	RegisterRegcoretogFieldReg2targEnumReg2_targ_31 RegisterRegcoretogFieldReg2_targEnumType = 0x1f

	RegisterRegcoretogFieldReg2targShift = 18
	RegisterRegcoretogFieldReg2targMask  = 0x7c0000
)

// GetReg2targ This field defines the target voltage for the SOC power domain
func (r *RegisterRegcoretogType) GetReg2targ() RegisterRegcoretogFieldReg2_targEnumType {
	return RegisterRegcoretogFieldReg2_targEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoretogFieldReg2targMask) >> RegisterRegcoretogFieldReg2targShift)
}

// SetReg2targ This field defines the target voltage for the SOC power domain
func (r *RegisterRegcoretogType) SetReg2targ(value RegisterRegcoretogFieldReg2_targEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoretogFieldReg2targMask)|(uint32(value)<<RegisterRegcoretogFieldReg2targShift))
}

type RegisterRegcoretogFieldReg2_adjEnumType uint8

const (
	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_0 No adjustment
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_0 RegisterRegcoretogFieldReg2_adjEnumType = 0x0

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_1 + 0.25%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_1 RegisterRegcoretogFieldReg2_adjEnumType = 0x1

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_2 + 0.50%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_2 RegisterRegcoretogFieldReg2_adjEnumType = 0x2

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_3 + 0.75%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_3 RegisterRegcoretogFieldReg2_adjEnumType = 0x3

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_4 + 1.00%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_4 RegisterRegcoretogFieldReg2_adjEnumType = 0x4

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_5 + 1.25%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_5 RegisterRegcoretogFieldReg2_adjEnumType = 0x5

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_6 + 1.50%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_6 RegisterRegcoretogFieldReg2_adjEnumType = 0x6

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_7 + 1.75%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_7 RegisterRegcoretogFieldReg2_adjEnumType = 0x7

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_8 - 0.25%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_8 RegisterRegcoretogFieldReg2_adjEnumType = 0x8

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_9 - 0.50%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_9 RegisterRegcoretogFieldReg2_adjEnumType = 0x9

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_10 - 0.75%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_10 RegisterRegcoretogFieldReg2_adjEnumType = 0xa

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_11 - 1.00%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_11 RegisterRegcoretogFieldReg2_adjEnumType = 0xb

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_12 - 1.25%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_12 RegisterRegcoretogFieldReg2_adjEnumType = 0xc

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_13 - 1.50%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_13 RegisterRegcoretogFieldReg2_adjEnumType = 0xd

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_14 - 1.75%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_14 RegisterRegcoretogFieldReg2_adjEnumType = 0xe

	// RegisterRegcoretogFieldReg2adjEnumReg2_adj_15 - 2.00%
	RegisterRegcoretogFieldReg2adjEnumReg2_adj_15 RegisterRegcoretogFieldReg2_adjEnumType = 0xf

	RegisterRegcoretogFieldReg2adjShift = 23
	RegisterRegcoretogFieldReg2adjMask  = 0x7800000
)

// GetReg2adj This bit field defines the adjustment bits to calibrate the target value of Reg2. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoretogType) GetReg2adj() RegisterRegcoretogFieldReg2_adjEnumType {
	return RegisterRegcoretogFieldReg2_adjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoretogFieldReg2adjMask) >> RegisterRegcoretogFieldReg2adjShift)
}

// SetReg2adj This bit field defines the adjustment bits to calibrate the target value of Reg2. The adjustment is applied on top on any adjustment applied to the global reference in the misc0 register.
func (r *RegisterRegcoretogType) SetReg2adj(value RegisterRegcoretogFieldReg2_adjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoretogFieldReg2adjMask)|(uint32(value)<<RegisterRegcoretogFieldReg2adjShift))
}

type RegisterRegcoretogFieldRamp_rateEnumType uint8

const (
	// RegisterRegcoretogFieldRamprateEnumRamp_rate_0 Fast
	RegisterRegcoretogFieldRamprateEnumRamp_rate_0 RegisterRegcoretogFieldRamp_rateEnumType = 0x0

	// RegisterRegcoretogFieldRamprateEnumRamp_rate_1 Medium Fast
	RegisterRegcoretogFieldRamprateEnumRamp_rate_1 RegisterRegcoretogFieldRamp_rateEnumType = 0x1

	// RegisterRegcoretogFieldRamprateEnumRamp_rate_2 Medium Slow
	RegisterRegcoretogFieldRamprateEnumRamp_rate_2 RegisterRegcoretogFieldRamp_rateEnumType = 0x2

	// RegisterRegcoretogFieldRamprateEnumRamp_rate_3 Slow
	RegisterRegcoretogFieldRamprateEnumRamp_rate_3 RegisterRegcoretogFieldRamp_rateEnumType = 0x3

	RegisterRegcoretogFieldRamprateShift = 27
	RegisterRegcoretogFieldRamprateMask  = 0x18000000
)

// GetRamprate Regulator voltage ramp rate.
func (r *RegisterRegcoretogType) GetRamprate() RegisterRegcoretogFieldRamp_rateEnumType {
	return RegisterRegcoretogFieldRamp_rateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegcoretogFieldRamprateMask) >> RegisterRegcoretogFieldRamprateShift)
}

// SetRamprate Regulator voltage ramp rate.
func (r *RegisterRegcoretogType) SetRamprate(value RegisterRegcoretogFieldRamp_rateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegcoretogFieldRamprateMask)|(uint32(value)<<RegisterRegcoretogFieldRamprateShift))
}

const (
	RegisterRegcoretogFieldFetodriveShift = 29
	RegisterRegcoretogFieldFetodriveMask  = 0x20000000
)

// GetFetodrive If set, increases the gate drive on power gating FETs to reduce leakage in the off state
func (r *RegisterRegcoretogType) GetFetodrive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegcoretogFieldFetodriveMask) != 0
}

// SetFetodrive If set, increases the gate drive on power gating FETs to reduce leakage in the off state
func (r *RegisterRegcoretogType) SetFetodrive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegcoretogFieldFetodriveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegcoretogFieldFetodriveMask)
	}
}

// RegisterMisc0Type Miscellaneous Register 0
type RegisterMisc0Type uint32

func (r *RegisterMisc0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0FieldReftoppwdShift = 0
	RegisterMisc0FieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0Type) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0Type) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftoppwdMask)
	}
}

type RegisterMisc0FieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0FieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0FieldReftop_selfbiasoffEnumType = true

	RegisterMisc0FieldReftopselfbiasoffShift = 3
	RegisterMisc0FieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0Type) GetReftopselfbiasoff() RegisterMisc0FieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0Type) SetReftopselfbiasoff(value RegisterMisc0FieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0FieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0FieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0FieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0FieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0FieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0FieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0FieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0FieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0FieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0FieldReftopvbgadjShift = 4
	RegisterMisc0FieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj no description available
func (r *RegisterMisc0Type) GetReftopvbgadj() RegisterMisc0FieldReftop_vbgadjEnumType {
	return RegisterMisc0FieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftopvbgadjMask) >> RegisterMisc0FieldReftopvbgadjShift)
}

// SetReftopvbgadj no description available
func (r *RegisterMisc0Type) SetReftopvbgadj(value RegisterMisc0FieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0FieldReftopvbgadjShift))
}

const (
	RegisterMisc0FieldReftopvbgupShift = 7
	RegisterMisc0FieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable. 1 - Stable.
func (r *RegisterMisc0Type) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable. 1 - Stable.
func (r *RegisterMisc0Type) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftopvbgupMask)
	}
}

type RegisterMisc0FieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_0 SUSPEND (DSM)
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0FieldStop_mode_configEnumType = 0x0

	// RegisterMisc0FieldStopmodeconfigEnumStandby Analog regulators are ON.
	RegisterMisc0FieldStopmodeconfigEnumStandby RegisterMisc0FieldStop_mode_configEnumType = 0x1

	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_2 STOP (lower power)
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0FieldStop_mode_configEnumType = 0x2

	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_3 STOP (very lower power)
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0FieldStop_mode_configEnumType = 0x3

	RegisterMisc0FieldStopmodeconfigShift = 10
	RegisterMisc0FieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0Type) GetStopmodeconfig() RegisterMisc0FieldStop_mode_configEnumType {
	return RegisterMisc0FieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldStopmodeconfigMask) >> RegisterMisc0FieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0Type) SetStopmodeconfig(value RegisterMisc0FieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0FieldStopmodeconfigShift))
}

type RegisterMisc0FieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0FieldDiscon_high_snvsEnumType = false

	// RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0FieldDiscon_high_snvsEnumType = true

	RegisterMisc0FieldDisconhighsnvsShift = 12
	RegisterMisc0FieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0Type) GetDisconhighsnvs() RegisterMisc0FieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0Type) SetDisconhighsnvs(value RegisterMisc0FieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldDisconhighsnvsMask)
	}
}

type RegisterMisc0FieldOsc_iEnumType uint8

const (
	// RegisterMisc0FieldOsciEnumNominal Nominal
	RegisterMisc0FieldOsciEnumNominal RegisterMisc0FieldOsc_iEnumType = 0x0

	// RegisterMisc0FieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0FieldOsciEnumMinus_12_5_percent RegisterMisc0FieldOsc_iEnumType = 0x1

	// RegisterMisc0FieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0FieldOsciEnumMinus_25_percent RegisterMisc0FieldOsc_iEnumType = 0x2

	// RegisterMisc0FieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0FieldOsciEnumMinus_37_5_percent RegisterMisc0FieldOsc_iEnumType = 0x3

	RegisterMisc0FieldOsciShift = 13
	RegisterMisc0FieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0Type) GetOsci() RegisterMisc0FieldOsc_iEnumType {
	return RegisterMisc0FieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldOsciMask) >> RegisterMisc0FieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0Type) SetOsci(value RegisterMisc0FieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldOsciMask)|(uint32(value)<<RegisterMisc0FieldOsciShift))
}

const (
	RegisterMisc0FieldOscxtalokShift = 15
	RegisterMisc0FieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0Type) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldOscxtalokMask) != 0
}

const (
	RegisterMisc0FieldOscxtalokenShift = 16
	RegisterMisc0FieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0Type) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0Type) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldOscxtalokenMask)
	}
}

type RegisterMisc0FieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0FieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0FieldClkgatectrlEnumAllow_auto_gate RegisterMisc0FieldClkgate_ctrlEnumType = false

	// RegisterMisc0FieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0FieldClkgatectrlEnumNo_auto_gate RegisterMisc0FieldClkgate_ctrlEnumType = true

	RegisterMisc0FieldClkgatectrlShift = 25
	RegisterMisc0FieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0Type) GetClkgatectrl() RegisterMisc0FieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0Type) SetClkgatectrl(value RegisterMisc0FieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldClkgatectrlMask)
	}
}

type RegisterMisc0FieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0FieldClkgate_delayEnumType = 0x0

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0FieldClkgate_delayEnumType = 0x1

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0FieldClkgate_delayEnumType = 0x2

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0FieldClkgate_delayEnumType = 0x3

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0FieldClkgate_delayEnumType = 0x4

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0FieldClkgate_delayEnumType = 0x5

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0FieldClkgate_delayEnumType = 0x6

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0FieldClkgate_delayEnumType = 0x7

	RegisterMisc0FieldClkgatedelayShift = 26
	RegisterMisc0FieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0Type) GetClkgatedelay() RegisterMisc0FieldClkgate_delayEnumType {
	return RegisterMisc0FieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldClkgatedelayMask) >> RegisterMisc0FieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0Type) SetClkgatedelay(value RegisterMisc0FieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0FieldClkgatedelayShift))
}

type RegisterMisc0FieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0FieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0FieldRtc_xtal_sourceEnumType = true

	RegisterMisc0FieldRtcxtalsourceShift = 29
	RegisterMisc0FieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock.
func (r *RegisterMisc0Type) GetRtcxtalsource() RegisterMisc0FieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldRtcxtalsourceMask) != 0
}

const (
	RegisterMisc0FieldXtal24mpwdShift = 30
	RegisterMisc0FieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0Type) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0Type) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldXtal24mpwdMask)
	}
}

type RegisterMisc0FieldVid_pll_predivEnumType bool

const (
	// RegisterMisc0FieldVidpllpredivEnumVid_pll_prediv_0 Divide by 1
	RegisterMisc0FieldVidpllpredivEnumVid_pll_prediv_0 RegisterMisc0FieldVid_pll_predivEnumType = false

	// RegisterMisc0FieldVidpllpredivEnumVid_pll_prediv_1 Divide by 2
	RegisterMisc0FieldVidpllpredivEnumVid_pll_prediv_1 RegisterMisc0FieldVid_pll_predivEnumType = true

	RegisterMisc0FieldVidpllpredivShift = 31
	RegisterMisc0FieldVidpllpredivMask  = 0x80000000
)

// GetVidpllprediv Predivider for the source clock of the PLL's.
func (r *RegisterMisc0Type) GetVidpllprediv() RegisterMisc0FieldVid_pll_predivEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldVidpllpredivMask) != 0
}

// SetVidpllprediv Predivider for the source clock of the PLL's.
func (r *RegisterMisc0Type) SetVidpllprediv(value RegisterMisc0FieldVid_pll_predivEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldVidpllpredivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldVidpllpredivMask)
	}
}

// RegisterMisc0setType Miscellaneous Register 0
type RegisterMisc0setType uint32

func (r *RegisterMisc0setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0setFieldReftoppwdShift = 0
	RegisterMisc0setFieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0setType) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0setType) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftoppwdMask)
	}
}

type RegisterMisc0setFieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0setFieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0setFieldReftop_selfbiasoffEnumType = true

	RegisterMisc0setFieldReftopselfbiasoffShift = 3
	RegisterMisc0setFieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0setType) GetReftopselfbiasoff() RegisterMisc0setFieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0setType) SetReftopselfbiasoff(value RegisterMisc0setFieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0setFieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0setFieldReftopvbgadjShift = 4
	RegisterMisc0setFieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj no description available
func (r *RegisterMisc0setType) GetReftopvbgadj() RegisterMisc0setFieldReftop_vbgadjEnumType {
	return RegisterMisc0setFieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftopvbgadjMask) >> RegisterMisc0setFieldReftopvbgadjShift)
}

// SetReftopvbgadj no description available
func (r *RegisterMisc0setType) SetReftopvbgadj(value RegisterMisc0setFieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0setFieldReftopvbgadjShift))
}

const (
	RegisterMisc0setFieldReftopvbgupShift = 7
	RegisterMisc0setFieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable. 1 - Stable.
func (r *RegisterMisc0setType) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable. 1 - Stable.
func (r *RegisterMisc0setType) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftopvbgupMask)
	}
}

type RegisterMisc0setFieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_0 SUSPEND (DSM)
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0setFieldStop_mode_configEnumType = 0x0

	// RegisterMisc0setFieldStopmodeconfigEnumStandby Analog regulators are ON.
	RegisterMisc0setFieldStopmodeconfigEnumStandby RegisterMisc0setFieldStop_mode_configEnumType = 0x1

	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_2 STOP (lower power)
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0setFieldStop_mode_configEnumType = 0x2

	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_3 STOP (very lower power)
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0setFieldStop_mode_configEnumType = 0x3

	RegisterMisc0setFieldStopmodeconfigShift = 10
	RegisterMisc0setFieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0setType) GetStopmodeconfig() RegisterMisc0setFieldStop_mode_configEnumType {
	return RegisterMisc0setFieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldStopmodeconfigMask) >> RegisterMisc0setFieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0setType) SetStopmodeconfig(value RegisterMisc0setFieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0setFieldStopmodeconfigShift))
}

type RegisterMisc0setFieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0setFieldDiscon_high_snvsEnumType = false

	// RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0setFieldDiscon_high_snvsEnumType = true

	RegisterMisc0setFieldDisconhighsnvsShift = 12
	RegisterMisc0setFieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0setType) GetDisconhighsnvs() RegisterMisc0setFieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0setType) SetDisconhighsnvs(value RegisterMisc0setFieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldDisconhighsnvsMask)
	}
}

type RegisterMisc0setFieldOsc_iEnumType uint8

const (
	// RegisterMisc0setFieldOsciEnumNominal Nominal
	RegisterMisc0setFieldOsciEnumNominal RegisterMisc0setFieldOsc_iEnumType = 0x0

	// RegisterMisc0setFieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0setFieldOsciEnumMinus_12_5_percent RegisterMisc0setFieldOsc_iEnumType = 0x1

	// RegisterMisc0setFieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0setFieldOsciEnumMinus_25_percent RegisterMisc0setFieldOsc_iEnumType = 0x2

	// RegisterMisc0setFieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0setFieldOsciEnumMinus_37_5_percent RegisterMisc0setFieldOsc_iEnumType = 0x3

	RegisterMisc0setFieldOsciShift = 13
	RegisterMisc0setFieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0setType) GetOsci() RegisterMisc0setFieldOsc_iEnumType {
	return RegisterMisc0setFieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldOsciMask) >> RegisterMisc0setFieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0setType) SetOsci(value RegisterMisc0setFieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldOsciMask)|(uint32(value)<<RegisterMisc0setFieldOsciShift))
}

const (
	RegisterMisc0setFieldOscxtalokShift = 15
	RegisterMisc0setFieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0setType) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldOscxtalokMask) != 0
}

const (
	RegisterMisc0setFieldOscxtalokenShift = 16
	RegisterMisc0setFieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0setType) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0setType) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldOscxtalokenMask)
	}
}

type RegisterMisc0setFieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0setFieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0setFieldClkgatectrlEnumAllow_auto_gate RegisterMisc0setFieldClkgate_ctrlEnumType = false

	// RegisterMisc0setFieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0setFieldClkgatectrlEnumNo_auto_gate RegisterMisc0setFieldClkgate_ctrlEnumType = true

	RegisterMisc0setFieldClkgatectrlShift = 25
	RegisterMisc0setFieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0setType) GetClkgatectrl() RegisterMisc0setFieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0setType) SetClkgatectrl(value RegisterMisc0setFieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldClkgatectrlMask)
	}
}

type RegisterMisc0setFieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0setFieldClkgate_delayEnumType = 0x0

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0setFieldClkgate_delayEnumType = 0x1

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0setFieldClkgate_delayEnumType = 0x2

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0setFieldClkgate_delayEnumType = 0x3

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0setFieldClkgate_delayEnumType = 0x4

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0setFieldClkgate_delayEnumType = 0x5

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0setFieldClkgate_delayEnumType = 0x6

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0setFieldClkgate_delayEnumType = 0x7

	RegisterMisc0setFieldClkgatedelayShift = 26
	RegisterMisc0setFieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0setType) GetClkgatedelay() RegisterMisc0setFieldClkgate_delayEnumType {
	return RegisterMisc0setFieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldClkgatedelayMask) >> RegisterMisc0setFieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0setType) SetClkgatedelay(value RegisterMisc0setFieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0setFieldClkgatedelayShift))
}

type RegisterMisc0setFieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0setFieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0setFieldRtc_xtal_sourceEnumType = true

	RegisterMisc0setFieldRtcxtalsourceShift = 29
	RegisterMisc0setFieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock.
func (r *RegisterMisc0setType) GetRtcxtalsource() RegisterMisc0setFieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldRtcxtalsourceMask) != 0
}

const (
	RegisterMisc0setFieldXtal24mpwdShift = 30
	RegisterMisc0setFieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0setType) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0setType) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldXtal24mpwdMask)
	}
}

type RegisterMisc0setFieldVid_pll_predivEnumType bool

const (
	// RegisterMisc0setFieldVidpllpredivEnumVid_pll_prediv_0 Divide by 1
	RegisterMisc0setFieldVidpllpredivEnumVid_pll_prediv_0 RegisterMisc0setFieldVid_pll_predivEnumType = false

	// RegisterMisc0setFieldVidpllpredivEnumVid_pll_prediv_1 Divide by 2
	RegisterMisc0setFieldVidpllpredivEnumVid_pll_prediv_1 RegisterMisc0setFieldVid_pll_predivEnumType = true

	RegisterMisc0setFieldVidpllpredivShift = 31
	RegisterMisc0setFieldVidpllpredivMask  = 0x80000000
)

// GetVidpllprediv Predivider for the source clock of the PLL's.
func (r *RegisterMisc0setType) GetVidpllprediv() RegisterMisc0setFieldVid_pll_predivEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldVidpllpredivMask) != 0
}

// SetVidpllprediv Predivider for the source clock of the PLL's.
func (r *RegisterMisc0setType) SetVidpllprediv(value RegisterMisc0setFieldVid_pll_predivEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldVidpllpredivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldVidpllpredivMask)
	}
}

// RegisterMisc0clrType Miscellaneous Register 0
type RegisterMisc0clrType uint32

func (r *RegisterMisc0clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0clrFieldReftoppwdShift = 0
	RegisterMisc0clrFieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0clrType) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0clrType) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftoppwdMask)
	}
}

type RegisterMisc0clrFieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0clrFieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0clrFieldReftop_selfbiasoffEnumType = true

	RegisterMisc0clrFieldReftopselfbiasoffShift = 3
	RegisterMisc0clrFieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0clrType) GetReftopselfbiasoff() RegisterMisc0clrFieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0clrType) SetReftopselfbiasoff(value RegisterMisc0clrFieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0clrFieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0clrFieldReftopvbgadjShift = 4
	RegisterMisc0clrFieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj no description available
func (r *RegisterMisc0clrType) GetReftopvbgadj() RegisterMisc0clrFieldReftop_vbgadjEnumType {
	return RegisterMisc0clrFieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftopvbgadjMask) >> RegisterMisc0clrFieldReftopvbgadjShift)
}

// SetReftopvbgadj no description available
func (r *RegisterMisc0clrType) SetReftopvbgadj(value RegisterMisc0clrFieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0clrFieldReftopvbgadjShift))
}

const (
	RegisterMisc0clrFieldReftopvbgupShift = 7
	RegisterMisc0clrFieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable. 1 - Stable.
func (r *RegisterMisc0clrType) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable. 1 - Stable.
func (r *RegisterMisc0clrType) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftopvbgupMask)
	}
}

type RegisterMisc0clrFieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_0 SUSPEND (DSM)
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0clrFieldStop_mode_configEnumType = 0x0

	// RegisterMisc0clrFieldStopmodeconfigEnumStandby Analog regulators are ON.
	RegisterMisc0clrFieldStopmodeconfigEnumStandby RegisterMisc0clrFieldStop_mode_configEnumType = 0x1

	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_2 STOP (lower power)
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0clrFieldStop_mode_configEnumType = 0x2

	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_3 STOP (very lower power)
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0clrFieldStop_mode_configEnumType = 0x3

	RegisterMisc0clrFieldStopmodeconfigShift = 10
	RegisterMisc0clrFieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0clrType) GetStopmodeconfig() RegisterMisc0clrFieldStop_mode_configEnumType {
	return RegisterMisc0clrFieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldStopmodeconfigMask) >> RegisterMisc0clrFieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0clrType) SetStopmodeconfig(value RegisterMisc0clrFieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0clrFieldStopmodeconfigShift))
}

type RegisterMisc0clrFieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0clrFieldDiscon_high_snvsEnumType = false

	// RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0clrFieldDiscon_high_snvsEnumType = true

	RegisterMisc0clrFieldDisconhighsnvsShift = 12
	RegisterMisc0clrFieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0clrType) GetDisconhighsnvs() RegisterMisc0clrFieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0clrType) SetDisconhighsnvs(value RegisterMisc0clrFieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldDisconhighsnvsMask)
	}
}

type RegisterMisc0clrFieldOsc_iEnumType uint8

const (
	// RegisterMisc0clrFieldOsciEnumNominal Nominal
	RegisterMisc0clrFieldOsciEnumNominal RegisterMisc0clrFieldOsc_iEnumType = 0x0

	// RegisterMisc0clrFieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0clrFieldOsciEnumMinus_12_5_percent RegisterMisc0clrFieldOsc_iEnumType = 0x1

	// RegisterMisc0clrFieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0clrFieldOsciEnumMinus_25_percent RegisterMisc0clrFieldOsc_iEnumType = 0x2

	// RegisterMisc0clrFieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0clrFieldOsciEnumMinus_37_5_percent RegisterMisc0clrFieldOsc_iEnumType = 0x3

	RegisterMisc0clrFieldOsciShift = 13
	RegisterMisc0clrFieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0clrType) GetOsci() RegisterMisc0clrFieldOsc_iEnumType {
	return RegisterMisc0clrFieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldOsciMask) >> RegisterMisc0clrFieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0clrType) SetOsci(value RegisterMisc0clrFieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldOsciMask)|(uint32(value)<<RegisterMisc0clrFieldOsciShift))
}

const (
	RegisterMisc0clrFieldOscxtalokShift = 15
	RegisterMisc0clrFieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0clrType) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldOscxtalokMask) != 0
}

const (
	RegisterMisc0clrFieldOscxtalokenShift = 16
	RegisterMisc0clrFieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0clrType) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0clrType) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldOscxtalokenMask)
	}
}

type RegisterMisc0clrFieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0clrFieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0clrFieldClkgatectrlEnumAllow_auto_gate RegisterMisc0clrFieldClkgate_ctrlEnumType = false

	// RegisterMisc0clrFieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0clrFieldClkgatectrlEnumNo_auto_gate RegisterMisc0clrFieldClkgate_ctrlEnumType = true

	RegisterMisc0clrFieldClkgatectrlShift = 25
	RegisterMisc0clrFieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0clrType) GetClkgatectrl() RegisterMisc0clrFieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0clrType) SetClkgatectrl(value RegisterMisc0clrFieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldClkgatectrlMask)
	}
}

type RegisterMisc0clrFieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0clrFieldClkgate_delayEnumType = 0x0

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0clrFieldClkgate_delayEnumType = 0x1

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0clrFieldClkgate_delayEnumType = 0x2

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0clrFieldClkgate_delayEnumType = 0x3

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0clrFieldClkgate_delayEnumType = 0x4

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0clrFieldClkgate_delayEnumType = 0x5

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0clrFieldClkgate_delayEnumType = 0x6

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0clrFieldClkgate_delayEnumType = 0x7

	RegisterMisc0clrFieldClkgatedelayShift = 26
	RegisterMisc0clrFieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0clrType) GetClkgatedelay() RegisterMisc0clrFieldClkgate_delayEnumType {
	return RegisterMisc0clrFieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldClkgatedelayMask) >> RegisterMisc0clrFieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0clrType) SetClkgatedelay(value RegisterMisc0clrFieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0clrFieldClkgatedelayShift))
}

type RegisterMisc0clrFieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0clrFieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0clrFieldRtc_xtal_sourceEnumType = true

	RegisterMisc0clrFieldRtcxtalsourceShift = 29
	RegisterMisc0clrFieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock.
func (r *RegisterMisc0clrType) GetRtcxtalsource() RegisterMisc0clrFieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldRtcxtalsourceMask) != 0
}

const (
	RegisterMisc0clrFieldXtal24mpwdShift = 30
	RegisterMisc0clrFieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0clrType) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0clrType) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldXtal24mpwdMask)
	}
}

type RegisterMisc0clrFieldVid_pll_predivEnumType bool

const (
	// RegisterMisc0clrFieldVidpllpredivEnumVid_pll_prediv_0 Divide by 1
	RegisterMisc0clrFieldVidpllpredivEnumVid_pll_prediv_0 RegisterMisc0clrFieldVid_pll_predivEnumType = false

	// RegisterMisc0clrFieldVidpllpredivEnumVid_pll_prediv_1 Divide by 2
	RegisterMisc0clrFieldVidpllpredivEnumVid_pll_prediv_1 RegisterMisc0clrFieldVid_pll_predivEnumType = true

	RegisterMisc0clrFieldVidpllpredivShift = 31
	RegisterMisc0clrFieldVidpllpredivMask  = 0x80000000
)

// GetVidpllprediv Predivider for the source clock of the PLL's.
func (r *RegisterMisc0clrType) GetVidpllprediv() RegisterMisc0clrFieldVid_pll_predivEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldVidpllpredivMask) != 0
}

// SetVidpllprediv Predivider for the source clock of the PLL's.
func (r *RegisterMisc0clrType) SetVidpllprediv(value RegisterMisc0clrFieldVid_pll_predivEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldVidpllpredivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldVidpllpredivMask)
	}
}

// RegisterMisc0togType Miscellaneous Register 0
type RegisterMisc0togType uint32

func (r *RegisterMisc0togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0togFieldReftoppwdShift = 0
	RegisterMisc0togFieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0togType) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0togType) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftoppwdMask)
	}
}

type RegisterMisc0togFieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0togFieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0togFieldReftop_selfbiasoffEnumType = true

	RegisterMisc0togFieldReftopselfbiasoffShift = 3
	RegisterMisc0togFieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0togType) GetReftopselfbiasoff() RegisterMisc0togFieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0togType) SetReftopselfbiasoff(value RegisterMisc0togFieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0togFieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0togFieldReftopvbgadjShift = 4
	RegisterMisc0togFieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj no description available
func (r *RegisterMisc0togType) GetReftopvbgadj() RegisterMisc0togFieldReftop_vbgadjEnumType {
	return RegisterMisc0togFieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftopvbgadjMask) >> RegisterMisc0togFieldReftopvbgadjShift)
}

// SetReftopvbgadj no description available
func (r *RegisterMisc0togType) SetReftopvbgadj(value RegisterMisc0togFieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0togFieldReftopvbgadjShift))
}

const (
	RegisterMisc0togFieldReftopvbgupShift = 7
	RegisterMisc0togFieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable. 1 - Stable.
func (r *RegisterMisc0togType) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable. 1 - Stable.
func (r *RegisterMisc0togType) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftopvbgupMask)
	}
}

type RegisterMisc0togFieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_0 SUSPEND (DSM)
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0togFieldStop_mode_configEnumType = 0x0

	// RegisterMisc0togFieldStopmodeconfigEnumStandby Analog regulators are ON.
	RegisterMisc0togFieldStopmodeconfigEnumStandby RegisterMisc0togFieldStop_mode_configEnumType = 0x1

	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_2 STOP (lower power)
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0togFieldStop_mode_configEnumType = 0x2

	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_3 STOP (very lower power)
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0togFieldStop_mode_configEnumType = 0x3

	RegisterMisc0togFieldStopmodeconfigShift = 10
	RegisterMisc0togFieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0togType) GetStopmodeconfig() RegisterMisc0togFieldStop_mode_configEnumType {
	return RegisterMisc0togFieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldStopmodeconfigMask) >> RegisterMisc0togFieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0togType) SetStopmodeconfig(value RegisterMisc0togFieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0togFieldStopmodeconfigShift))
}

type RegisterMisc0togFieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0togFieldDiscon_high_snvsEnumType = false

	// RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0togFieldDiscon_high_snvsEnumType = true

	RegisterMisc0togFieldDisconhighsnvsShift = 12
	RegisterMisc0togFieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0togType) GetDisconhighsnvs() RegisterMisc0togFieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0togType) SetDisconhighsnvs(value RegisterMisc0togFieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldDisconhighsnvsMask)
	}
}

type RegisterMisc0togFieldOsc_iEnumType uint8

const (
	// RegisterMisc0togFieldOsciEnumNominal Nominal
	RegisterMisc0togFieldOsciEnumNominal RegisterMisc0togFieldOsc_iEnumType = 0x0

	// RegisterMisc0togFieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0togFieldOsciEnumMinus_12_5_percent RegisterMisc0togFieldOsc_iEnumType = 0x1

	// RegisterMisc0togFieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0togFieldOsciEnumMinus_25_percent RegisterMisc0togFieldOsc_iEnumType = 0x2

	// RegisterMisc0togFieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0togFieldOsciEnumMinus_37_5_percent RegisterMisc0togFieldOsc_iEnumType = 0x3

	RegisterMisc0togFieldOsciShift = 13
	RegisterMisc0togFieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0togType) GetOsci() RegisterMisc0togFieldOsc_iEnumType {
	return RegisterMisc0togFieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldOsciMask) >> RegisterMisc0togFieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0togType) SetOsci(value RegisterMisc0togFieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldOsciMask)|(uint32(value)<<RegisterMisc0togFieldOsciShift))
}

const (
	RegisterMisc0togFieldOscxtalokShift = 15
	RegisterMisc0togFieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0togType) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldOscxtalokMask) != 0
}

const (
	RegisterMisc0togFieldOscxtalokenShift = 16
	RegisterMisc0togFieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0togType) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0togType) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldOscxtalokenMask)
	}
}

type RegisterMisc0togFieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0togFieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0togFieldClkgatectrlEnumAllow_auto_gate RegisterMisc0togFieldClkgate_ctrlEnumType = false

	// RegisterMisc0togFieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0togFieldClkgatectrlEnumNo_auto_gate RegisterMisc0togFieldClkgate_ctrlEnumType = true

	RegisterMisc0togFieldClkgatectrlShift = 25
	RegisterMisc0togFieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0togType) GetClkgatectrl() RegisterMisc0togFieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0togType) SetClkgatectrl(value RegisterMisc0togFieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldClkgatectrlMask)
	}
}

type RegisterMisc0togFieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0togFieldClkgate_delayEnumType = 0x0

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0togFieldClkgate_delayEnumType = 0x1

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0togFieldClkgate_delayEnumType = 0x2

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0togFieldClkgate_delayEnumType = 0x3

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0togFieldClkgate_delayEnumType = 0x4

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0togFieldClkgate_delayEnumType = 0x5

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0togFieldClkgate_delayEnumType = 0x6

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0togFieldClkgate_delayEnumType = 0x7

	RegisterMisc0togFieldClkgatedelayShift = 26
	RegisterMisc0togFieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0togType) GetClkgatedelay() RegisterMisc0togFieldClkgate_delayEnumType {
	return RegisterMisc0togFieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldClkgatedelayMask) >> RegisterMisc0togFieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0togType) SetClkgatedelay(value RegisterMisc0togFieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0togFieldClkgatedelayShift))
}

type RegisterMisc0togFieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0togFieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0togFieldRtc_xtal_sourceEnumType = true

	RegisterMisc0togFieldRtcxtalsourceShift = 29
	RegisterMisc0togFieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock.
func (r *RegisterMisc0togType) GetRtcxtalsource() RegisterMisc0togFieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldRtcxtalsourceMask) != 0
}

const (
	RegisterMisc0togFieldXtal24mpwdShift = 30
	RegisterMisc0togFieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0togType) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0togType) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldXtal24mpwdMask)
	}
}

type RegisterMisc0togFieldVid_pll_predivEnumType bool

const (
	// RegisterMisc0togFieldVidpllpredivEnumVid_pll_prediv_0 Divide by 1
	RegisterMisc0togFieldVidpllpredivEnumVid_pll_prediv_0 RegisterMisc0togFieldVid_pll_predivEnumType = false

	// RegisterMisc0togFieldVidpllpredivEnumVid_pll_prediv_1 Divide by 2
	RegisterMisc0togFieldVidpllpredivEnumVid_pll_prediv_1 RegisterMisc0togFieldVid_pll_predivEnumType = true

	RegisterMisc0togFieldVidpllpredivShift = 31
	RegisterMisc0togFieldVidpllpredivMask  = 0x80000000
)

// GetVidpllprediv Predivider for the source clock of the PLL's.
func (r *RegisterMisc0togType) GetVidpllprediv() RegisterMisc0togFieldVid_pll_predivEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldVidpllpredivMask) != 0
}

// SetVidpllprediv Predivider for the source clock of the PLL's.
func (r *RegisterMisc0togType) SetVidpllprediv(value RegisterMisc0togFieldVid_pll_predivEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldVidpllpredivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldVidpllpredivMask)
	}
}

// RegisterMisc1Type Miscellaneous Register 1
type RegisterMisc1Type uint32

func (r *RegisterMisc1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMisc1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMisc1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)&^mask)
}

func (r *RegisterMisc1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc1FieldLvds1_clk_selEnumType uint8

const (
	// RegisterMisc1FieldLvds1clkselEnumArm_pll Arm PLL
	RegisterMisc1FieldLvds1clkselEnumArm_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0x0

	// RegisterMisc1FieldLvds1clkselEnumSys_pll System PLL
	RegisterMisc1FieldLvds1clkselEnumSys_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0x1

	// RegisterMisc1FieldLvds1clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1FieldLvds1clkselEnumPfd4 RegisterMisc1FieldLvds1_clk_selEnumType = 0x2

	// RegisterMisc1FieldLvds1clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1FieldLvds1clkselEnumPfd5 RegisterMisc1FieldLvds1_clk_selEnumType = 0x3

	// RegisterMisc1FieldLvds1clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1FieldLvds1clkselEnumPfd6 RegisterMisc1FieldLvds1_clk_selEnumType = 0x4

	// RegisterMisc1FieldLvds1clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1FieldLvds1clkselEnumPfd7 RegisterMisc1FieldLvds1_clk_selEnumType = 0x5

	// RegisterMisc1FieldLvds1clkselEnumAudio_pll Audio PLL
	RegisterMisc1FieldLvds1clkselEnumAudio_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0x6

	// RegisterMisc1FieldLvds1clkselEnumVideo_pll Video PLL
	RegisterMisc1FieldLvds1clkselEnumVideo_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0x7

	// RegisterMisc1FieldLvds1clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1FieldLvds1clkselEnumEthernet_ref RegisterMisc1FieldLvds1_clk_selEnumType = 0x9

	// RegisterMisc1FieldLvds1clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1FieldLvds1clkselEnumUsb1_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0xc

	// RegisterMisc1FieldLvds1clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1FieldLvds1clkselEnumUsb2_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0xd

	// RegisterMisc1FieldLvds1clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1FieldLvds1clkselEnumPfd0 RegisterMisc1FieldLvds1_clk_selEnumType = 0xe

	// RegisterMisc1FieldLvds1clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1FieldLvds1clkselEnumPfd1 RegisterMisc1FieldLvds1_clk_selEnumType = 0xf

	// RegisterMisc1FieldLvds1clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1FieldLvds1clkselEnumPfd2 RegisterMisc1FieldLvds1_clk_selEnumType = 0x10

	// RegisterMisc1FieldLvds1clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1FieldLvds1clkselEnumPfd3 RegisterMisc1FieldLvds1_clk_selEnumType = 0x11

	// RegisterMisc1FieldLvds1clkselEnumXtal xtal (24M)
	RegisterMisc1FieldLvds1clkselEnumXtal RegisterMisc1FieldLvds1_clk_selEnumType = 0x12

	RegisterMisc1FieldLvds1clkselShift = 0
	RegisterMisc1FieldLvds1clkselMask  = 0x1f
)

// GetLvds1clksel This field selects the clk to be routed to anaclk1/1b.Not related to PMU.
func (r *RegisterMisc1Type) GetLvds1clksel() RegisterMisc1FieldLvds1_clk_selEnumType {
	return RegisterMisc1FieldLvds1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldLvds1clkselMask) >> RegisterMisc1FieldLvds1clkselShift)
}

// SetLvds1clksel This field selects the clk to be routed to anaclk1/1b.Not related to PMU.
func (r *RegisterMisc1Type) SetLvds1clksel(value RegisterMisc1FieldLvds1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fe0)|(uint32(value)<<RegisterMisc1FieldLvds1clkselShift))
}

type RegisterMisc1FieldLvds2_clk_selEnumType uint8

const (
	// RegisterMisc1FieldLvds2clkselEnumArm_pll Arm PLL
	RegisterMisc1FieldLvds2clkselEnumArm_pll RegisterMisc1FieldLvds2_clk_selEnumType = 0x0

	// RegisterMisc1FieldLvds2clkselEnumSys_pll System PLL
	RegisterMisc1FieldLvds2clkselEnumSys_pll RegisterMisc1FieldLvds2_clk_selEnumType = 0x1

	// RegisterMisc1FieldLvds2clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1FieldLvds2clkselEnumPfd4 RegisterMisc1FieldLvds2_clk_selEnumType = 0x2

	// RegisterMisc1FieldLvds2clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1FieldLvds2clkselEnumPfd5 RegisterMisc1FieldLvds2_clk_selEnumType = 0x3

	// RegisterMisc1FieldLvds2clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1FieldLvds2clkselEnumPfd6 RegisterMisc1FieldLvds2_clk_selEnumType = 0x4

	// RegisterMisc1FieldLvds2clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1FieldLvds2clkselEnumPfd7 RegisterMisc1FieldLvds2_clk_selEnumType = 0x5

	// RegisterMisc1FieldLvds2clkselEnumAudio_pll Audio PLL
	RegisterMisc1FieldLvds2clkselEnumAudio_pll RegisterMisc1FieldLvds2_clk_selEnumType = 0x6

	// RegisterMisc1FieldLvds2clkselEnumVideo_pll Video PLL
	RegisterMisc1FieldLvds2clkselEnumVideo_pll RegisterMisc1FieldLvds2_clk_selEnumType = 0x7

	// RegisterMisc1FieldLvds2clkselEnumMlb_pll MLB PLL
	RegisterMisc1FieldLvds2clkselEnumMlb_pll RegisterMisc1FieldLvds2_clk_selEnumType = 0x8

	// RegisterMisc1FieldLvds2clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1FieldLvds2clkselEnumEthernet_ref RegisterMisc1FieldLvds2_clk_selEnumType = 0x9

	// RegisterMisc1FieldLvds2clkselEnumPcie_ref PCIe ref clock (125M)
	RegisterMisc1FieldLvds2clkselEnumPcie_ref RegisterMisc1FieldLvds2_clk_selEnumType = 0xa

	// RegisterMisc1FieldLvds2clkselEnumSata_ref SATA ref clock (100M)
	RegisterMisc1FieldLvds2clkselEnumSata_ref RegisterMisc1FieldLvds2_clk_selEnumType = 0xb

	// RegisterMisc1FieldLvds2clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1FieldLvds2clkselEnumUsb1_pll RegisterMisc1FieldLvds2_clk_selEnumType = 0xc

	// RegisterMisc1FieldLvds2clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1FieldLvds2clkselEnumUsb2_pll RegisterMisc1FieldLvds2_clk_selEnumType = 0xd

	// RegisterMisc1FieldLvds2clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1FieldLvds2clkselEnumPfd0 RegisterMisc1FieldLvds2_clk_selEnumType = 0xe

	// RegisterMisc1FieldLvds2clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1FieldLvds2clkselEnumPfd1 RegisterMisc1FieldLvds2_clk_selEnumType = 0xf

	// RegisterMisc1FieldLvds2clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1FieldLvds2clkselEnumPfd2 RegisterMisc1FieldLvds2_clk_selEnumType = 0x10

	// RegisterMisc1FieldLvds2clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1FieldLvds2clkselEnumPfd3 RegisterMisc1FieldLvds2_clk_selEnumType = 0x11

	// RegisterMisc1FieldLvds2clkselEnumXtal xtal (24M)
	RegisterMisc1FieldLvds2clkselEnumXtal RegisterMisc1FieldLvds2_clk_selEnumType = 0x12

	// RegisterMisc1FieldLvds2clkselEnumLvds1 LVDS1 (loopback)
	RegisterMisc1FieldLvds2clkselEnumLvds1 RegisterMisc1FieldLvds2_clk_selEnumType = 0x13

	// RegisterMisc1FieldLvds2clkselEnumLvds2 LVDS2 (not useful)
	RegisterMisc1FieldLvds2clkselEnumLvds2 RegisterMisc1FieldLvds2_clk_selEnumType = 0x14

	RegisterMisc1FieldLvds2clkselShift = 5
	RegisterMisc1FieldLvds2clkselMask  = 0x3e0
)

// GetLvds2clksel This field selects the clk to be routed to anaclk2/2b.Not related to PMU.
func (r *RegisterMisc1Type) GetLvds2clksel() RegisterMisc1FieldLvds2_clk_selEnumType {
	return RegisterMisc1FieldLvds2_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldLvds2clkselMask) >> RegisterMisc1FieldLvds2clkselShift)
}

// SetLvds2clksel This field selects the clk to be routed to anaclk2/2b.Not related to PMU.
func (r *RegisterMisc1Type) SetLvds2clksel(value RegisterMisc1FieldLvds2_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33c1f)|(uint32(value)<<RegisterMisc1FieldLvds2clkselShift))
}

const (
	RegisterMisc1FieldLvdsclk1obenShift = 10
	RegisterMisc1FieldLvdsclk1obenMask  = 0x400
)

// GetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1Type) GetLvdsclk1oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldLvdsclk1obenMask) != 0
}

// SetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1Type) SetLvdsclk1oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33bff)|RegisterMisc1FieldLvdsclk1obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33bff)&^RegisterMisc1FieldLvdsclk1obenMask)
	}
}

const (
	RegisterMisc1FieldLvdsclk2obenShift = 11
	RegisterMisc1FieldLvdsclk2obenMask  = 0x800
)

// GetLvdsclk2oben This enables the LVDS output buffer for anaclk2/2b
func (r *RegisterMisc1Type) GetLvdsclk2oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldLvdsclk2obenMask) != 0
}

// SetLvdsclk2oben This enables the LVDS output buffer for anaclk2/2b
func (r *RegisterMisc1Type) SetLvdsclk2oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x337ff)|RegisterMisc1FieldLvdsclk2obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x337ff)&^RegisterMisc1FieldLvdsclk2obenMask)
	}
}

const (
	RegisterMisc1FieldLvdsclk1ibenShift = 12
	RegisterMisc1FieldLvdsclk1ibenMask  = 0x1000
)

// GetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1Type) GetLvdsclk1iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldLvdsclk1ibenMask) != 0
}

// SetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1Type) SetLvdsclk1iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x32fff)|RegisterMisc1FieldLvdsclk1ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x32fff)&^RegisterMisc1FieldLvdsclk1ibenMask)
	}
}

const (
	RegisterMisc1FieldLvdsclk2ibenShift = 13
	RegisterMisc1FieldLvdsclk2ibenMask  = 0x2000
)

// GetLvdsclk2iben This enables the LVDS input buffer for anaclk2/2b
func (r *RegisterMisc1Type) GetLvdsclk2iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldLvdsclk2ibenMask) != 0
}

// SetLvdsclk2iben This enables the LVDS input buffer for anaclk2/2b
func (r *RegisterMisc1Type) SetLvdsclk2iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31fff)|RegisterMisc1FieldLvdsclk2ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31fff)&^RegisterMisc1FieldLvdsclk2ibenMask)
	}
}

const (
	RegisterMisc1FieldPfd480autogateenShift = 16
	RegisterMisc1FieldPfd480autogateenMask  = 0x10000
)

// GetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1Type) GetPfd480autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldPfd480autogateenMask) != 0
}

// SetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1Type) SetPfd480autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x23fff)|RegisterMisc1FieldPfd480autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x23fff)&^RegisterMisc1FieldPfd480autogateenMask)
	}
}

const (
	RegisterMisc1FieldPfd528autogateenShift = 17
	RegisterMisc1FieldPfd528autogateenMask  = 0x20000
)

// GetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1Type) GetPfd528autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldPfd528autogateenMask) != 0
}

// SetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1Type) SetPfd528autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13fff)|RegisterMisc1FieldPfd528autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13fff)&^RegisterMisc1FieldPfd528autogateenMask)
	}
}

const (
	RegisterMisc1FieldIrqtemppanicShift = 27
	RegisterMisc1FieldIrqtemppanicMask  = 0x8000000
)

// GetIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
func (r *RegisterMisc1Type) GetIrqtemppanic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqtemppanicMask) != 0
}

// ClearIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
//
// ClearIrqtemppanic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqtemppanic() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1FieldIrqtemppanicMask)
}

const (
	RegisterMisc1FieldIrqtemplowShift = 28
	RegisterMisc1FieldIrqtemplowMask  = 0x10000000
)

// GetIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
func (r *RegisterMisc1Type) GetIrqtemplow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqtemplowMask) != 0
}

// ClearIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
//
// ClearIrqtemplow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqtemplow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1FieldIrqtemplowMask)
}

const (
	RegisterMisc1FieldIrqtemphighShift = 29
	RegisterMisc1FieldIrqtemphighMask  = 0x20000000
)

// GetIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
func (r *RegisterMisc1Type) GetIrqtemphigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqtemphighMask) != 0
}

// ClearIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
//
// ClearIrqtemphigh clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqtemphigh() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1FieldIrqtemphighMask)
}

const (
	RegisterMisc1FieldIrqanaboShift = 30
	RegisterMisc1FieldIrqanaboMask  = 0x40000000
)

// GetIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
func (r *RegisterMisc1Type) GetIrqanabo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqanaboMask) != 0
}

// ClearIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
//
// ClearIrqanabo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqanabo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1FieldIrqanaboMask)
}

const (
	RegisterMisc1FieldIrqdigboShift = 31
	RegisterMisc1FieldIrqdigboMask  = 0x80000000
)

// GetIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
func (r *RegisterMisc1Type) GetIrqdigbo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqdigboMask) != 0
}

// ClearIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
//
// ClearIrqdigbo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqdigbo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1FieldIrqdigboMask)
}

// RegisterMisc1setType Miscellaneous Register 1
type RegisterMisc1setType uint32

func (r *RegisterMisc1setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc1setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMisc1setType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMisc1setType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)&^mask)
}

func (r *RegisterMisc1setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc1setFieldLvds1_clk_selEnumType uint8

const (
	// RegisterMisc1setFieldLvds1clkselEnumArm_pll Arm PLL
	RegisterMisc1setFieldLvds1clkselEnumArm_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0x0

	// RegisterMisc1setFieldLvds1clkselEnumSys_pll System PLL
	RegisterMisc1setFieldLvds1clkselEnumSys_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0x1

	// RegisterMisc1setFieldLvds1clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd4 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x2

	// RegisterMisc1setFieldLvds1clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd5 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x3

	// RegisterMisc1setFieldLvds1clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd6 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x4

	// RegisterMisc1setFieldLvds1clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd7 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x5

	// RegisterMisc1setFieldLvds1clkselEnumAudio_pll Audio PLL
	RegisterMisc1setFieldLvds1clkselEnumAudio_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0x6

	// RegisterMisc1setFieldLvds1clkselEnumVideo_pll Video PLL
	RegisterMisc1setFieldLvds1clkselEnumVideo_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0x7

	// RegisterMisc1setFieldLvds1clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1setFieldLvds1clkselEnumEthernet_ref RegisterMisc1setFieldLvds1_clk_selEnumType = 0x9

	// RegisterMisc1setFieldLvds1clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1setFieldLvds1clkselEnumUsb1_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0xc

	// RegisterMisc1setFieldLvds1clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1setFieldLvds1clkselEnumUsb2_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0xd

	// RegisterMisc1setFieldLvds1clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd0 RegisterMisc1setFieldLvds1_clk_selEnumType = 0xe

	// RegisterMisc1setFieldLvds1clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd1 RegisterMisc1setFieldLvds1_clk_selEnumType = 0xf

	// RegisterMisc1setFieldLvds1clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd2 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x10

	// RegisterMisc1setFieldLvds1clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd3 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x11

	// RegisterMisc1setFieldLvds1clkselEnumXtal xtal (24M)
	RegisterMisc1setFieldLvds1clkselEnumXtal RegisterMisc1setFieldLvds1_clk_selEnumType = 0x12

	RegisterMisc1setFieldLvds1clkselShift = 0
	RegisterMisc1setFieldLvds1clkselMask  = 0x1f
)

// GetLvds1clksel This field selects the clk to be routed to anaclk1/1b.Not related to PMU.
func (r *RegisterMisc1setType) GetLvds1clksel() RegisterMisc1setFieldLvds1_clk_selEnumType {
	return RegisterMisc1setFieldLvds1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldLvds1clkselMask) >> RegisterMisc1setFieldLvds1clkselShift)
}

// SetLvds1clksel This field selects the clk to be routed to anaclk1/1b.Not related to PMU.
func (r *RegisterMisc1setType) SetLvds1clksel(value RegisterMisc1setFieldLvds1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fe0)|(uint32(value)<<RegisterMisc1setFieldLvds1clkselShift))
}

type RegisterMisc1setFieldLvds2_clk_selEnumType uint8

const (
	// RegisterMisc1setFieldLvds2clkselEnumArm_pll Arm PLL
	RegisterMisc1setFieldLvds2clkselEnumArm_pll RegisterMisc1setFieldLvds2_clk_selEnumType = 0x0

	// RegisterMisc1setFieldLvds2clkselEnumSys_pll System PLL
	RegisterMisc1setFieldLvds2clkselEnumSys_pll RegisterMisc1setFieldLvds2_clk_selEnumType = 0x1

	// RegisterMisc1setFieldLvds2clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1setFieldLvds2clkselEnumPfd4 RegisterMisc1setFieldLvds2_clk_selEnumType = 0x2

	// RegisterMisc1setFieldLvds2clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1setFieldLvds2clkselEnumPfd5 RegisterMisc1setFieldLvds2_clk_selEnumType = 0x3

	// RegisterMisc1setFieldLvds2clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1setFieldLvds2clkselEnumPfd6 RegisterMisc1setFieldLvds2_clk_selEnumType = 0x4

	// RegisterMisc1setFieldLvds2clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1setFieldLvds2clkselEnumPfd7 RegisterMisc1setFieldLvds2_clk_selEnumType = 0x5

	// RegisterMisc1setFieldLvds2clkselEnumAudio_pll Audio PLL
	RegisterMisc1setFieldLvds2clkselEnumAudio_pll RegisterMisc1setFieldLvds2_clk_selEnumType = 0x6

	// RegisterMisc1setFieldLvds2clkselEnumVideo_pll Video PLL
	RegisterMisc1setFieldLvds2clkselEnumVideo_pll RegisterMisc1setFieldLvds2_clk_selEnumType = 0x7

	// RegisterMisc1setFieldLvds2clkselEnumMlb_pll MLB PLL
	RegisterMisc1setFieldLvds2clkselEnumMlb_pll RegisterMisc1setFieldLvds2_clk_selEnumType = 0x8

	// RegisterMisc1setFieldLvds2clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1setFieldLvds2clkselEnumEthernet_ref RegisterMisc1setFieldLvds2_clk_selEnumType = 0x9

	// RegisterMisc1setFieldLvds2clkselEnumPcie_ref PCIe ref clock (125M)
	RegisterMisc1setFieldLvds2clkselEnumPcie_ref RegisterMisc1setFieldLvds2_clk_selEnumType = 0xa

	// RegisterMisc1setFieldLvds2clkselEnumSata_ref SATA ref clock (100M)
	RegisterMisc1setFieldLvds2clkselEnumSata_ref RegisterMisc1setFieldLvds2_clk_selEnumType = 0xb

	// RegisterMisc1setFieldLvds2clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1setFieldLvds2clkselEnumUsb1_pll RegisterMisc1setFieldLvds2_clk_selEnumType = 0xc

	// RegisterMisc1setFieldLvds2clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1setFieldLvds2clkselEnumUsb2_pll RegisterMisc1setFieldLvds2_clk_selEnumType = 0xd

	// RegisterMisc1setFieldLvds2clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1setFieldLvds2clkselEnumPfd0 RegisterMisc1setFieldLvds2_clk_selEnumType = 0xe

	// RegisterMisc1setFieldLvds2clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1setFieldLvds2clkselEnumPfd1 RegisterMisc1setFieldLvds2_clk_selEnumType = 0xf

	// RegisterMisc1setFieldLvds2clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1setFieldLvds2clkselEnumPfd2 RegisterMisc1setFieldLvds2_clk_selEnumType = 0x10

	// RegisterMisc1setFieldLvds2clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1setFieldLvds2clkselEnumPfd3 RegisterMisc1setFieldLvds2_clk_selEnumType = 0x11

	// RegisterMisc1setFieldLvds2clkselEnumXtal xtal (24M)
	RegisterMisc1setFieldLvds2clkselEnumXtal RegisterMisc1setFieldLvds2_clk_selEnumType = 0x12

	// RegisterMisc1setFieldLvds2clkselEnumLvds1 LVDS1 (loopback)
	RegisterMisc1setFieldLvds2clkselEnumLvds1 RegisterMisc1setFieldLvds2_clk_selEnumType = 0x13

	// RegisterMisc1setFieldLvds2clkselEnumLvds2 LVDS2 (not useful)
	RegisterMisc1setFieldLvds2clkselEnumLvds2 RegisterMisc1setFieldLvds2_clk_selEnumType = 0x14

	RegisterMisc1setFieldLvds2clkselShift = 5
	RegisterMisc1setFieldLvds2clkselMask  = 0x3e0
)

// GetLvds2clksel This field selects the clk to be routed to anaclk2/2b.Not related to PMU.
func (r *RegisterMisc1setType) GetLvds2clksel() RegisterMisc1setFieldLvds2_clk_selEnumType {
	return RegisterMisc1setFieldLvds2_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldLvds2clkselMask) >> RegisterMisc1setFieldLvds2clkselShift)
}

// SetLvds2clksel This field selects the clk to be routed to anaclk2/2b.Not related to PMU.
func (r *RegisterMisc1setType) SetLvds2clksel(value RegisterMisc1setFieldLvds2_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33c1f)|(uint32(value)<<RegisterMisc1setFieldLvds2clkselShift))
}

const (
	RegisterMisc1setFieldLvdsclk1obenShift = 10
	RegisterMisc1setFieldLvdsclk1obenMask  = 0x400
)

// GetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1setType) GetLvdsclk1oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldLvdsclk1obenMask) != 0
}

// SetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1setType) SetLvdsclk1oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33bff)|RegisterMisc1setFieldLvdsclk1obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33bff)&^RegisterMisc1setFieldLvdsclk1obenMask)
	}
}

const (
	RegisterMisc1setFieldLvdsclk2obenShift = 11
	RegisterMisc1setFieldLvdsclk2obenMask  = 0x800
)

// GetLvdsclk2oben This enables the LVDS output buffer for anaclk2/2b
func (r *RegisterMisc1setType) GetLvdsclk2oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldLvdsclk2obenMask) != 0
}

// SetLvdsclk2oben This enables the LVDS output buffer for anaclk2/2b
func (r *RegisterMisc1setType) SetLvdsclk2oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x337ff)|RegisterMisc1setFieldLvdsclk2obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x337ff)&^RegisterMisc1setFieldLvdsclk2obenMask)
	}
}

const (
	RegisterMisc1setFieldLvdsclk1ibenShift = 12
	RegisterMisc1setFieldLvdsclk1ibenMask  = 0x1000
)

// GetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1setType) GetLvdsclk1iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldLvdsclk1ibenMask) != 0
}

// SetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1setType) SetLvdsclk1iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x32fff)|RegisterMisc1setFieldLvdsclk1ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x32fff)&^RegisterMisc1setFieldLvdsclk1ibenMask)
	}
}

const (
	RegisterMisc1setFieldLvdsclk2ibenShift = 13
	RegisterMisc1setFieldLvdsclk2ibenMask  = 0x2000
)

// GetLvdsclk2iben This enables the LVDS input buffer for anaclk2/2b
func (r *RegisterMisc1setType) GetLvdsclk2iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldLvdsclk2ibenMask) != 0
}

// SetLvdsclk2iben This enables the LVDS input buffer for anaclk2/2b
func (r *RegisterMisc1setType) SetLvdsclk2iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31fff)|RegisterMisc1setFieldLvdsclk2ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31fff)&^RegisterMisc1setFieldLvdsclk2ibenMask)
	}
}

const (
	RegisterMisc1setFieldPfd480autogateenShift = 16
	RegisterMisc1setFieldPfd480autogateenMask  = 0x10000
)

// GetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1setType) GetPfd480autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldPfd480autogateenMask) != 0
}

// SetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1setType) SetPfd480autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x23fff)|RegisterMisc1setFieldPfd480autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x23fff)&^RegisterMisc1setFieldPfd480autogateenMask)
	}
}

const (
	RegisterMisc1setFieldPfd528autogateenShift = 17
	RegisterMisc1setFieldPfd528autogateenMask  = 0x20000
)

// GetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1setType) GetPfd528autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldPfd528autogateenMask) != 0
}

// SetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1setType) SetPfd528autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13fff)|RegisterMisc1setFieldPfd528autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13fff)&^RegisterMisc1setFieldPfd528autogateenMask)
	}
}

const (
	RegisterMisc1setFieldIrqtemppanicShift = 27
	RegisterMisc1setFieldIrqtemppanicMask  = 0x8000000
)

// GetIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
func (r *RegisterMisc1setType) GetIrqtemppanic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqtemppanicMask) != 0
}

// ClearIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
//
// ClearIrqtemppanic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqtemppanic() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1setFieldIrqtemppanicMask)
}

const (
	RegisterMisc1setFieldIrqtemplowShift = 28
	RegisterMisc1setFieldIrqtemplowMask  = 0x10000000
)

// GetIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
func (r *RegisterMisc1setType) GetIrqtemplow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqtemplowMask) != 0
}

// ClearIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
//
// ClearIrqtemplow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqtemplow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1setFieldIrqtemplowMask)
}

const (
	RegisterMisc1setFieldIrqtemphighShift = 29
	RegisterMisc1setFieldIrqtemphighMask  = 0x20000000
)

// GetIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
func (r *RegisterMisc1setType) GetIrqtemphigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqtemphighMask) != 0
}

// ClearIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
//
// ClearIrqtemphigh clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqtemphigh() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1setFieldIrqtemphighMask)
}

const (
	RegisterMisc1setFieldIrqanaboShift = 30
	RegisterMisc1setFieldIrqanaboMask  = 0x40000000
)

// GetIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
func (r *RegisterMisc1setType) GetIrqanabo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqanaboMask) != 0
}

// ClearIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
//
// ClearIrqanabo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqanabo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1setFieldIrqanaboMask)
}

const (
	RegisterMisc1setFieldIrqdigboShift = 31
	RegisterMisc1setFieldIrqdigboMask  = 0x80000000
)

// GetIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
func (r *RegisterMisc1setType) GetIrqdigbo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqdigboMask) != 0
}

// ClearIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
//
// ClearIrqdigbo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqdigbo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1setFieldIrqdigboMask)
}

// RegisterMisc1clrType Miscellaneous Register 1
type RegisterMisc1clrType uint32

func (r *RegisterMisc1clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc1clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMisc1clrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMisc1clrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)&^mask)
}

func (r *RegisterMisc1clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc1clrFieldLvds1_clk_selEnumType uint8

const (
	// RegisterMisc1clrFieldLvds1clkselEnumArm_pll Arm PLL
	RegisterMisc1clrFieldLvds1clkselEnumArm_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x0

	// RegisterMisc1clrFieldLvds1clkselEnumSys_pll System PLL
	RegisterMisc1clrFieldLvds1clkselEnumSys_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x1

	// RegisterMisc1clrFieldLvds1clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd4 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x2

	// RegisterMisc1clrFieldLvds1clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd5 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x3

	// RegisterMisc1clrFieldLvds1clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd6 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x4

	// RegisterMisc1clrFieldLvds1clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd7 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x5

	// RegisterMisc1clrFieldLvds1clkselEnumAudio_pll Audio PLL
	RegisterMisc1clrFieldLvds1clkselEnumAudio_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x6

	// RegisterMisc1clrFieldLvds1clkselEnumVideo_pll Video PLL
	RegisterMisc1clrFieldLvds1clkselEnumVideo_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x7

	// RegisterMisc1clrFieldLvds1clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1clrFieldLvds1clkselEnumEthernet_ref RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x9

	// RegisterMisc1clrFieldLvds1clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1clrFieldLvds1clkselEnumUsb1_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0xc

	// RegisterMisc1clrFieldLvds1clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1clrFieldLvds1clkselEnumUsb2_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0xd

	// RegisterMisc1clrFieldLvds1clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd0 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0xe

	// RegisterMisc1clrFieldLvds1clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd1 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0xf

	// RegisterMisc1clrFieldLvds1clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd2 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x10

	// RegisterMisc1clrFieldLvds1clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd3 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x11

	// RegisterMisc1clrFieldLvds1clkselEnumXtal xtal (24M)
	RegisterMisc1clrFieldLvds1clkselEnumXtal RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x12

	RegisterMisc1clrFieldLvds1clkselShift = 0
	RegisterMisc1clrFieldLvds1clkselMask  = 0x1f
)

// GetLvds1clksel This field selects the clk to be routed to anaclk1/1b.Not related to PMU.
func (r *RegisterMisc1clrType) GetLvds1clksel() RegisterMisc1clrFieldLvds1_clk_selEnumType {
	return RegisterMisc1clrFieldLvds1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldLvds1clkselMask) >> RegisterMisc1clrFieldLvds1clkselShift)
}

// SetLvds1clksel This field selects the clk to be routed to anaclk1/1b.Not related to PMU.
func (r *RegisterMisc1clrType) SetLvds1clksel(value RegisterMisc1clrFieldLvds1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fe0)|(uint32(value)<<RegisterMisc1clrFieldLvds1clkselShift))
}

type RegisterMisc1clrFieldLvds2_clk_selEnumType uint8

const (
	// RegisterMisc1clrFieldLvds2clkselEnumArm_pll Arm PLL
	RegisterMisc1clrFieldLvds2clkselEnumArm_pll RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x0

	// RegisterMisc1clrFieldLvds2clkselEnumSys_pll System PLL
	RegisterMisc1clrFieldLvds2clkselEnumSys_pll RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x1

	// RegisterMisc1clrFieldLvds2clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1clrFieldLvds2clkselEnumPfd4 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x2

	// RegisterMisc1clrFieldLvds2clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1clrFieldLvds2clkselEnumPfd5 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x3

	// RegisterMisc1clrFieldLvds2clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1clrFieldLvds2clkselEnumPfd6 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x4

	// RegisterMisc1clrFieldLvds2clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1clrFieldLvds2clkselEnumPfd7 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x5

	// RegisterMisc1clrFieldLvds2clkselEnumAudio_pll Audio PLL
	RegisterMisc1clrFieldLvds2clkselEnumAudio_pll RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x6

	// RegisterMisc1clrFieldLvds2clkselEnumVideo_pll Video PLL
	RegisterMisc1clrFieldLvds2clkselEnumVideo_pll RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x7

	// RegisterMisc1clrFieldLvds2clkselEnumMlb_pll MLB PLL
	RegisterMisc1clrFieldLvds2clkselEnumMlb_pll RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x8

	// RegisterMisc1clrFieldLvds2clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1clrFieldLvds2clkselEnumEthernet_ref RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x9

	// RegisterMisc1clrFieldLvds2clkselEnumPcie_ref PCIe ref clock (125M)
	RegisterMisc1clrFieldLvds2clkselEnumPcie_ref RegisterMisc1clrFieldLvds2_clk_selEnumType = 0xa

	// RegisterMisc1clrFieldLvds2clkselEnumSata_ref SATA ref clock (100M)
	RegisterMisc1clrFieldLvds2clkselEnumSata_ref RegisterMisc1clrFieldLvds2_clk_selEnumType = 0xb

	// RegisterMisc1clrFieldLvds2clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1clrFieldLvds2clkselEnumUsb1_pll RegisterMisc1clrFieldLvds2_clk_selEnumType = 0xc

	// RegisterMisc1clrFieldLvds2clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1clrFieldLvds2clkselEnumUsb2_pll RegisterMisc1clrFieldLvds2_clk_selEnumType = 0xd

	// RegisterMisc1clrFieldLvds2clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1clrFieldLvds2clkselEnumPfd0 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0xe

	// RegisterMisc1clrFieldLvds2clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1clrFieldLvds2clkselEnumPfd1 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0xf

	// RegisterMisc1clrFieldLvds2clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1clrFieldLvds2clkselEnumPfd2 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x10

	// RegisterMisc1clrFieldLvds2clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1clrFieldLvds2clkselEnumPfd3 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x11

	// RegisterMisc1clrFieldLvds2clkselEnumXtal xtal (24M)
	RegisterMisc1clrFieldLvds2clkselEnumXtal RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x12

	// RegisterMisc1clrFieldLvds2clkselEnumLvds1 LVDS1 (loopback)
	RegisterMisc1clrFieldLvds2clkselEnumLvds1 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x13

	// RegisterMisc1clrFieldLvds2clkselEnumLvds2 LVDS2 (not useful)
	RegisterMisc1clrFieldLvds2clkselEnumLvds2 RegisterMisc1clrFieldLvds2_clk_selEnumType = 0x14

	RegisterMisc1clrFieldLvds2clkselShift = 5
	RegisterMisc1clrFieldLvds2clkselMask  = 0x3e0
)

// GetLvds2clksel This field selects the clk to be routed to anaclk2/2b.Not related to PMU.
func (r *RegisterMisc1clrType) GetLvds2clksel() RegisterMisc1clrFieldLvds2_clk_selEnumType {
	return RegisterMisc1clrFieldLvds2_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldLvds2clkselMask) >> RegisterMisc1clrFieldLvds2clkselShift)
}

// SetLvds2clksel This field selects the clk to be routed to anaclk2/2b.Not related to PMU.
func (r *RegisterMisc1clrType) SetLvds2clksel(value RegisterMisc1clrFieldLvds2_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33c1f)|(uint32(value)<<RegisterMisc1clrFieldLvds2clkselShift))
}

const (
	RegisterMisc1clrFieldLvdsclk1obenShift = 10
	RegisterMisc1clrFieldLvdsclk1obenMask  = 0x400
)

// GetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1clrType) GetLvdsclk1oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldLvdsclk1obenMask) != 0
}

// SetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1clrType) SetLvdsclk1oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33bff)|RegisterMisc1clrFieldLvdsclk1obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33bff)&^RegisterMisc1clrFieldLvdsclk1obenMask)
	}
}

const (
	RegisterMisc1clrFieldLvdsclk2obenShift = 11
	RegisterMisc1clrFieldLvdsclk2obenMask  = 0x800
)

// GetLvdsclk2oben This enables the LVDS output buffer for anaclk2/2b
func (r *RegisterMisc1clrType) GetLvdsclk2oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldLvdsclk2obenMask) != 0
}

// SetLvdsclk2oben This enables the LVDS output buffer for anaclk2/2b
func (r *RegisterMisc1clrType) SetLvdsclk2oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x337ff)|RegisterMisc1clrFieldLvdsclk2obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x337ff)&^RegisterMisc1clrFieldLvdsclk2obenMask)
	}
}

const (
	RegisterMisc1clrFieldLvdsclk1ibenShift = 12
	RegisterMisc1clrFieldLvdsclk1ibenMask  = 0x1000
)

// GetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1clrType) GetLvdsclk1iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldLvdsclk1ibenMask) != 0
}

// SetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1clrType) SetLvdsclk1iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x32fff)|RegisterMisc1clrFieldLvdsclk1ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x32fff)&^RegisterMisc1clrFieldLvdsclk1ibenMask)
	}
}

const (
	RegisterMisc1clrFieldLvdsclk2ibenShift = 13
	RegisterMisc1clrFieldLvdsclk2ibenMask  = 0x2000
)

// GetLvdsclk2iben This enables the LVDS input buffer for anaclk2/2b
func (r *RegisterMisc1clrType) GetLvdsclk2iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldLvdsclk2ibenMask) != 0
}

// SetLvdsclk2iben This enables the LVDS input buffer for anaclk2/2b
func (r *RegisterMisc1clrType) SetLvdsclk2iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31fff)|RegisterMisc1clrFieldLvdsclk2ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31fff)&^RegisterMisc1clrFieldLvdsclk2ibenMask)
	}
}

const (
	RegisterMisc1clrFieldPfd480autogateenShift = 16
	RegisterMisc1clrFieldPfd480autogateenMask  = 0x10000
)

// GetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1clrType) GetPfd480autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldPfd480autogateenMask) != 0
}

// SetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1clrType) SetPfd480autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x23fff)|RegisterMisc1clrFieldPfd480autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x23fff)&^RegisterMisc1clrFieldPfd480autogateenMask)
	}
}

const (
	RegisterMisc1clrFieldPfd528autogateenShift = 17
	RegisterMisc1clrFieldPfd528autogateenMask  = 0x20000
)

// GetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1clrType) GetPfd528autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldPfd528autogateenMask) != 0
}

// SetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1clrType) SetPfd528autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13fff)|RegisterMisc1clrFieldPfd528autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13fff)&^RegisterMisc1clrFieldPfd528autogateenMask)
	}
}

const (
	RegisterMisc1clrFieldIrqtemppanicShift = 27
	RegisterMisc1clrFieldIrqtemppanicMask  = 0x8000000
)

// GetIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
func (r *RegisterMisc1clrType) GetIrqtemppanic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqtemppanicMask) != 0
}

// ClearIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
//
// ClearIrqtemppanic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqtemppanic() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1clrFieldIrqtemppanicMask)
}

const (
	RegisterMisc1clrFieldIrqtemplowShift = 28
	RegisterMisc1clrFieldIrqtemplowMask  = 0x10000000
)

// GetIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
func (r *RegisterMisc1clrType) GetIrqtemplow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqtemplowMask) != 0
}

// ClearIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
//
// ClearIrqtemplow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqtemplow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1clrFieldIrqtemplowMask)
}

const (
	RegisterMisc1clrFieldIrqtemphighShift = 29
	RegisterMisc1clrFieldIrqtemphighMask  = 0x20000000
)

// GetIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
func (r *RegisterMisc1clrType) GetIrqtemphigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqtemphighMask) != 0
}

// ClearIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
//
// ClearIrqtemphigh clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqtemphigh() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1clrFieldIrqtemphighMask)
}

const (
	RegisterMisc1clrFieldIrqanaboShift = 30
	RegisterMisc1clrFieldIrqanaboMask  = 0x40000000
)

// GetIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
func (r *RegisterMisc1clrType) GetIrqanabo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqanaboMask) != 0
}

// ClearIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
//
// ClearIrqanabo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqanabo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1clrFieldIrqanaboMask)
}

const (
	RegisterMisc1clrFieldIrqdigboShift = 31
	RegisterMisc1clrFieldIrqdigboMask  = 0x80000000
)

// GetIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
func (r *RegisterMisc1clrType) GetIrqdigbo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqdigboMask) != 0
}

// ClearIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
//
// ClearIrqdigbo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqdigbo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1clrFieldIrqdigboMask)
}

// RegisterMisc1togType Miscellaneous Register 1
type RegisterMisc1togType uint32

func (r *RegisterMisc1togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc1togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMisc1togType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMisc1togType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)&^mask)
}

func (r *RegisterMisc1togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc1togFieldLvds1_clk_selEnumType uint8

const (
	// RegisterMisc1togFieldLvds1clkselEnumArm_pll Arm PLL
	RegisterMisc1togFieldLvds1clkselEnumArm_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0x0

	// RegisterMisc1togFieldLvds1clkselEnumSys_pll System PLL
	RegisterMisc1togFieldLvds1clkselEnumSys_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0x1

	// RegisterMisc1togFieldLvds1clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd4 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x2

	// RegisterMisc1togFieldLvds1clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd5 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x3

	// RegisterMisc1togFieldLvds1clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd6 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x4

	// RegisterMisc1togFieldLvds1clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd7 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x5

	// RegisterMisc1togFieldLvds1clkselEnumAudio_pll Audio PLL
	RegisterMisc1togFieldLvds1clkselEnumAudio_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0x6

	// RegisterMisc1togFieldLvds1clkselEnumVideo_pll Video PLL
	RegisterMisc1togFieldLvds1clkselEnumVideo_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0x7

	// RegisterMisc1togFieldLvds1clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1togFieldLvds1clkselEnumEthernet_ref RegisterMisc1togFieldLvds1_clk_selEnumType = 0x9

	// RegisterMisc1togFieldLvds1clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1togFieldLvds1clkselEnumUsb1_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0xc

	// RegisterMisc1togFieldLvds1clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1togFieldLvds1clkselEnumUsb2_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0xd

	// RegisterMisc1togFieldLvds1clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd0 RegisterMisc1togFieldLvds1_clk_selEnumType = 0xe

	// RegisterMisc1togFieldLvds1clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd1 RegisterMisc1togFieldLvds1_clk_selEnumType = 0xf

	// RegisterMisc1togFieldLvds1clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd2 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x10

	// RegisterMisc1togFieldLvds1clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd3 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x11

	// RegisterMisc1togFieldLvds1clkselEnumXtal xtal (24M)
	RegisterMisc1togFieldLvds1clkselEnumXtal RegisterMisc1togFieldLvds1_clk_selEnumType = 0x12

	RegisterMisc1togFieldLvds1clkselShift = 0
	RegisterMisc1togFieldLvds1clkselMask  = 0x1f
)

// GetLvds1clksel This field selects the clk to be routed to anaclk1/1b.Not related to PMU.
func (r *RegisterMisc1togType) GetLvds1clksel() RegisterMisc1togFieldLvds1_clk_selEnumType {
	return RegisterMisc1togFieldLvds1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldLvds1clkselMask) >> RegisterMisc1togFieldLvds1clkselShift)
}

// SetLvds1clksel This field selects the clk to be routed to anaclk1/1b.Not related to PMU.
func (r *RegisterMisc1togType) SetLvds1clksel(value RegisterMisc1togFieldLvds1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fe0)|(uint32(value)<<RegisterMisc1togFieldLvds1clkselShift))
}

type RegisterMisc1togFieldLvds2_clk_selEnumType uint8

const (
	// RegisterMisc1togFieldLvds2clkselEnumArm_pll Arm PLL
	RegisterMisc1togFieldLvds2clkselEnumArm_pll RegisterMisc1togFieldLvds2_clk_selEnumType = 0x0

	// RegisterMisc1togFieldLvds2clkselEnumSys_pll System PLL
	RegisterMisc1togFieldLvds2clkselEnumSys_pll RegisterMisc1togFieldLvds2_clk_selEnumType = 0x1

	// RegisterMisc1togFieldLvds2clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1togFieldLvds2clkselEnumPfd4 RegisterMisc1togFieldLvds2_clk_selEnumType = 0x2

	// RegisterMisc1togFieldLvds2clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1togFieldLvds2clkselEnumPfd5 RegisterMisc1togFieldLvds2_clk_selEnumType = 0x3

	// RegisterMisc1togFieldLvds2clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1togFieldLvds2clkselEnumPfd6 RegisterMisc1togFieldLvds2_clk_selEnumType = 0x4

	// RegisterMisc1togFieldLvds2clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1togFieldLvds2clkselEnumPfd7 RegisterMisc1togFieldLvds2_clk_selEnumType = 0x5

	// RegisterMisc1togFieldLvds2clkselEnumAudio_pll Audio PLL
	RegisterMisc1togFieldLvds2clkselEnumAudio_pll RegisterMisc1togFieldLvds2_clk_selEnumType = 0x6

	// RegisterMisc1togFieldLvds2clkselEnumVideo_pll Video PLL
	RegisterMisc1togFieldLvds2clkselEnumVideo_pll RegisterMisc1togFieldLvds2_clk_selEnumType = 0x7

	// RegisterMisc1togFieldLvds2clkselEnumMlb_pll MLB PLL
	RegisterMisc1togFieldLvds2clkselEnumMlb_pll RegisterMisc1togFieldLvds2_clk_selEnumType = 0x8

	// RegisterMisc1togFieldLvds2clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1togFieldLvds2clkselEnumEthernet_ref RegisterMisc1togFieldLvds2_clk_selEnumType = 0x9

	// RegisterMisc1togFieldLvds2clkselEnumPcie_ref PCIe ref clock (125M)
	RegisterMisc1togFieldLvds2clkselEnumPcie_ref RegisterMisc1togFieldLvds2_clk_selEnumType = 0xa

	// RegisterMisc1togFieldLvds2clkselEnumSata_ref SATA ref clock (100M)
	RegisterMisc1togFieldLvds2clkselEnumSata_ref RegisterMisc1togFieldLvds2_clk_selEnumType = 0xb

	// RegisterMisc1togFieldLvds2clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1togFieldLvds2clkselEnumUsb1_pll RegisterMisc1togFieldLvds2_clk_selEnumType = 0xc

	// RegisterMisc1togFieldLvds2clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1togFieldLvds2clkselEnumUsb2_pll RegisterMisc1togFieldLvds2_clk_selEnumType = 0xd

	// RegisterMisc1togFieldLvds2clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1togFieldLvds2clkselEnumPfd0 RegisterMisc1togFieldLvds2_clk_selEnumType = 0xe

	// RegisterMisc1togFieldLvds2clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1togFieldLvds2clkselEnumPfd1 RegisterMisc1togFieldLvds2_clk_selEnumType = 0xf

	// RegisterMisc1togFieldLvds2clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1togFieldLvds2clkselEnumPfd2 RegisterMisc1togFieldLvds2_clk_selEnumType = 0x10

	// RegisterMisc1togFieldLvds2clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1togFieldLvds2clkselEnumPfd3 RegisterMisc1togFieldLvds2_clk_selEnumType = 0x11

	// RegisterMisc1togFieldLvds2clkselEnumXtal xtal (24M)
	RegisterMisc1togFieldLvds2clkselEnumXtal RegisterMisc1togFieldLvds2_clk_selEnumType = 0x12

	// RegisterMisc1togFieldLvds2clkselEnumLvds1 LVDS1 (loopback)
	RegisterMisc1togFieldLvds2clkselEnumLvds1 RegisterMisc1togFieldLvds2_clk_selEnumType = 0x13

	// RegisterMisc1togFieldLvds2clkselEnumLvds2 LVDS2 (not useful)
	RegisterMisc1togFieldLvds2clkselEnumLvds2 RegisterMisc1togFieldLvds2_clk_selEnumType = 0x14

	RegisterMisc1togFieldLvds2clkselShift = 5
	RegisterMisc1togFieldLvds2clkselMask  = 0x3e0
)

// GetLvds2clksel This field selects the clk to be routed to anaclk2/2b.Not related to PMU.
func (r *RegisterMisc1togType) GetLvds2clksel() RegisterMisc1togFieldLvds2_clk_selEnumType {
	return RegisterMisc1togFieldLvds2_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldLvds2clkselMask) >> RegisterMisc1togFieldLvds2clkselShift)
}

// SetLvds2clksel This field selects the clk to be routed to anaclk2/2b.Not related to PMU.
func (r *RegisterMisc1togType) SetLvds2clksel(value RegisterMisc1togFieldLvds2_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33c1f)|(uint32(value)<<RegisterMisc1togFieldLvds2clkselShift))
}

const (
	RegisterMisc1togFieldLvdsclk1obenShift = 10
	RegisterMisc1togFieldLvdsclk1obenMask  = 0x400
)

// GetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1togType) GetLvdsclk1oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldLvdsclk1obenMask) != 0
}

// SetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1togType) SetLvdsclk1oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33bff)|RegisterMisc1togFieldLvdsclk1obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33bff)&^RegisterMisc1togFieldLvdsclk1obenMask)
	}
}

const (
	RegisterMisc1togFieldLvdsclk2obenShift = 11
	RegisterMisc1togFieldLvdsclk2obenMask  = 0x800
)

// GetLvdsclk2oben This enables the LVDS output buffer for anaclk2/2b
func (r *RegisterMisc1togType) GetLvdsclk2oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldLvdsclk2obenMask) != 0
}

// SetLvdsclk2oben This enables the LVDS output buffer for anaclk2/2b
func (r *RegisterMisc1togType) SetLvdsclk2oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x337ff)|RegisterMisc1togFieldLvdsclk2obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x337ff)&^RegisterMisc1togFieldLvdsclk2obenMask)
	}
}

const (
	RegisterMisc1togFieldLvdsclk1ibenShift = 12
	RegisterMisc1togFieldLvdsclk1ibenMask  = 0x1000
)

// GetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1togType) GetLvdsclk1iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldLvdsclk1ibenMask) != 0
}

// SetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1togType) SetLvdsclk1iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x32fff)|RegisterMisc1togFieldLvdsclk1ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x32fff)&^RegisterMisc1togFieldLvdsclk1ibenMask)
	}
}

const (
	RegisterMisc1togFieldLvdsclk2ibenShift = 13
	RegisterMisc1togFieldLvdsclk2ibenMask  = 0x2000
)

// GetLvdsclk2iben This enables the LVDS input buffer for anaclk2/2b
func (r *RegisterMisc1togType) GetLvdsclk2iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldLvdsclk2ibenMask) != 0
}

// SetLvdsclk2iben This enables the LVDS input buffer for anaclk2/2b
func (r *RegisterMisc1togType) SetLvdsclk2iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31fff)|RegisterMisc1togFieldLvdsclk2ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31fff)&^RegisterMisc1togFieldLvdsclk2ibenMask)
	}
}

const (
	RegisterMisc1togFieldPfd480autogateenShift = 16
	RegisterMisc1togFieldPfd480autogateenMask  = 0x10000
)

// GetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1togType) GetPfd480autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldPfd480autogateenMask) != 0
}

// SetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1togType) SetPfd480autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x23fff)|RegisterMisc1togFieldPfd480autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x23fff)&^RegisterMisc1togFieldPfd480autogateenMask)
	}
}

const (
	RegisterMisc1togFieldPfd528autogateenShift = 17
	RegisterMisc1togFieldPfd528autogateenMask  = 0x20000
)

// GetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1togType) GetPfd528autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldPfd528autogateenMask) != 0
}

// SetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1togType) SetPfd528autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13fff)|RegisterMisc1togFieldPfd528autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13fff)&^RegisterMisc1togFieldPfd528autogateenMask)
	}
}

const (
	RegisterMisc1togFieldIrqtemppanicShift = 27
	RegisterMisc1togFieldIrqtemppanicMask  = 0x8000000
)

// GetIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
func (r *RegisterMisc1togType) GetIrqtemppanic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqtemppanicMask) != 0
}

// ClearIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
//
// ClearIrqtemppanic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqtemppanic() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1togFieldIrqtemppanicMask)
}

const (
	RegisterMisc1togFieldIrqtemplowShift = 28
	RegisterMisc1togFieldIrqtemplowMask  = 0x10000000
)

// GetIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
func (r *RegisterMisc1togType) GetIrqtemplow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqtemplowMask) != 0
}

// ClearIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
//
// ClearIrqtemplow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqtemplow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1togFieldIrqtemplowMask)
}

const (
	RegisterMisc1togFieldIrqtemphighShift = 29
	RegisterMisc1togFieldIrqtemphighMask  = 0x20000000
)

// GetIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
func (r *RegisterMisc1togType) GetIrqtemphigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqtemphighMask) != 0
}

// ClearIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
//
// ClearIrqtemphigh clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqtemphigh() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1togFieldIrqtemphighMask)
}

const (
	RegisterMisc1togFieldIrqanaboShift = 30
	RegisterMisc1togFieldIrqanaboMask  = 0x40000000
)

// GetIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
func (r *RegisterMisc1togType) GetIrqanabo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqanaboMask) != 0
}

// ClearIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
//
// ClearIrqanabo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqanabo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1togFieldIrqanaboMask)
}

const (
	RegisterMisc1togFieldIrqdigboShift = 31
	RegisterMisc1togFieldIrqdigboMask  = 0x80000000
)

// GetIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
func (r *RegisterMisc1togType) GetIrqdigbo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqdigboMask) != 0
}

// ClearIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
//
// ClearIrqdigbo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqdigbo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33fff)|RegisterMisc1togFieldIrqdigboMask)
}

// RegisterMisc2Type Miscellaneous Control Register
type RegisterMisc2Type uint32

func (r *RegisterMisc2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc2FieldReg0_bo_offsetEnumType uint8

const (
	// RegisterMisc2FieldReg0booffsetEnumReg0_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2FieldReg0booffsetEnumReg0_bo_offset_4 RegisterMisc2FieldReg0_bo_offsetEnumType = 0x4

	// RegisterMisc2FieldReg0booffsetEnumReg0_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2FieldReg0booffsetEnumReg0_bo_offset_7 RegisterMisc2FieldReg0_bo_offsetEnumType = 0x7

	RegisterMisc2FieldReg0booffsetShift = 0
	RegisterMisc2FieldReg0booffsetMask  = 0x7
)

// GetReg0booffset This field defines the brown out voltage offset for the CORE power domain
func (r *RegisterMisc2Type) GetReg0booffset() RegisterMisc2FieldReg0_bo_offsetEnumType {
	return RegisterMisc2FieldReg0_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg0booffsetMask) >> RegisterMisc2FieldReg0booffsetShift)
}

type RegisterMisc2FieldReg0_bo_statusEnumType bool

const (
	// RegisterMisc2FieldReg0bostatusEnumReg0_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2FieldReg0bostatusEnumReg0_bo_status_1 RegisterMisc2FieldReg0_bo_statusEnumType = true

	RegisterMisc2FieldReg0bostatusShift = 3
	RegisterMisc2FieldReg0bostatusMask  = 0x8
)

// GetReg0bostatus Reg0 brownout status bit.
func (r *RegisterMisc2Type) GetReg0bostatus() RegisterMisc2FieldReg0_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg0bostatusMask) != 0
}

const (
	RegisterMisc2FieldReg0enableboShift = 5
	RegisterMisc2FieldReg0enableboMask  = 0x20
)

// GetReg0enablebo Enables the brownout detection.
func (r *RegisterMisc2Type) GetReg0enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg0enableboMask) != 0
}

// SetReg0enablebo Enables the brownout detection.
func (r *RegisterMisc2Type) SetReg0enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldReg0enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg0enableboMask)
	}
}

const (
	RegisterMisc2FieldPll3disableShift = 7
	RegisterMisc2FieldPll3disableMask  = 0x80
)

// GetPll3disable Default value of "0"
func (r *RegisterMisc2Type) GetPll3disable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldPll3disableMask) != 0
}

// SetPll3disable Default value of "0"
func (r *RegisterMisc2Type) SetPll3disable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldPll3disableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldPll3disableMask)
	}
}

type RegisterMisc2FieldReg1_bo_offsetEnumType uint8

const (
	// RegisterMisc2FieldReg1booffsetEnumReg1_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2FieldReg1booffsetEnumReg1_bo_offset_4 RegisterMisc2FieldReg1_bo_offsetEnumType = 0x4

	// RegisterMisc2FieldReg1booffsetEnumReg1_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2FieldReg1booffsetEnumReg1_bo_offset_7 RegisterMisc2FieldReg1_bo_offsetEnumType = 0x7

	RegisterMisc2FieldReg1booffsetShift = 8
	RegisterMisc2FieldReg1booffsetMask  = 0x700
)

// GetReg1booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2Type) GetReg1booffset() RegisterMisc2FieldReg1_bo_offsetEnumType {
	return RegisterMisc2FieldReg1_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg1booffsetMask) >> RegisterMisc2FieldReg1booffsetShift)
}

type RegisterMisc2FieldReg1_bo_statusEnumType bool

const (
	// RegisterMisc2FieldReg1bostatusEnumReg1_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2FieldReg1bostatusEnumReg1_bo_status_1 RegisterMisc2FieldReg1_bo_statusEnumType = true

	RegisterMisc2FieldReg1bostatusShift = 11
	RegisterMisc2FieldReg1bostatusMask  = 0x800
)

// GetReg1bostatus Reg1 brownout status bit.
func (r *RegisterMisc2Type) GetReg1bostatus() RegisterMisc2FieldReg1_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg1bostatusMask) != 0
}

const (
	RegisterMisc2FieldReg1enableboShift = 13
	RegisterMisc2FieldReg1enableboMask  = 0x2000
)

// GetReg1enablebo Enables the brownout detection.
func (r *RegisterMisc2Type) GetReg1enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg1enableboMask) != 0
}

// SetReg1enablebo Enables the brownout detection.
func (r *RegisterMisc2Type) SetReg1enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldReg1enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg1enableboMask)
	}
}

type RegisterMisc2FieldAudio_div_lsbEnumType bool

const (
	// RegisterMisc2FieldAudiodivlsbEnumAudio_div_lsb_0 divide by 1 (Default)
	RegisterMisc2FieldAudiodivlsbEnumAudio_div_lsb_0 RegisterMisc2FieldAudio_div_lsbEnumType = false

	// RegisterMisc2FieldAudiodivlsbEnumAudio_div_lsb_1 divide by 2
	RegisterMisc2FieldAudiodivlsbEnumAudio_div_lsb_1 RegisterMisc2FieldAudio_div_lsbEnumType = true

	RegisterMisc2FieldAudiodivlsbShift = 15
	RegisterMisc2FieldAudiodivlsbMask  = 0x8000
)

// GetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2Type) GetAudiodivlsb() RegisterMisc2FieldAudio_div_lsbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldAudiodivlsbMask) != 0
}

// SetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2Type) SetAudiodivlsb(value RegisterMisc2FieldAudio_div_lsbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldAudiodivlsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldAudiodivlsbMask)
	}
}

type RegisterMisc2FieldReg2_bo_offsetEnumType uint8

const (
	// RegisterMisc2FieldReg2booffsetEnumReg2_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2FieldReg2booffsetEnumReg2_bo_offset_4 RegisterMisc2FieldReg2_bo_offsetEnumType = 0x4

	// RegisterMisc2FieldReg2booffsetEnumReg2_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2FieldReg2booffsetEnumReg2_bo_offset_7 RegisterMisc2FieldReg2_bo_offsetEnumType = 0x7

	RegisterMisc2FieldReg2booffsetShift = 16
	RegisterMisc2FieldReg2booffsetMask  = 0x70000
)

// GetReg2booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2Type) GetReg2booffset() RegisterMisc2FieldReg2_bo_offsetEnumType {
	return RegisterMisc2FieldReg2_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2booffsetMask) >> RegisterMisc2FieldReg2booffsetShift)
}

const (
	RegisterMisc2FieldReg2bostatusShift = 19
	RegisterMisc2FieldReg2bostatusMask  = 0x80000
)

// GetReg2bostatus Reg2 brownout status bit.
func (r *RegisterMisc2Type) GetReg2bostatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2bostatusMask) != 0
}

const (
	RegisterMisc2FieldReg2enableboShift = 21
	RegisterMisc2FieldReg2enableboMask  = 0x200000
)

// GetReg2enablebo Enables the brownout detection.
func (r *RegisterMisc2Type) GetReg2enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2enableboMask) != 0
}

// SetReg2enablebo Enables the brownout detection.
func (r *RegisterMisc2Type) SetReg2enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldReg2enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg2enableboMask)
	}
}

const (
	RegisterMisc2FieldReg2okShift = 22
	RegisterMisc2FieldReg2okMask  = 0x400000
)

// GetReg2ok Signals that the voltage is above the brownout level for the SOC supply
func (r *RegisterMisc2Type) GetReg2ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2okMask) != 0
}

type RegisterMisc2FieldAudio_div_msbEnumType bool

const (
	// RegisterMisc2FieldAudiodivmsbEnumAudio_div_msb_0 divide by 1 (Default)
	RegisterMisc2FieldAudiodivmsbEnumAudio_div_msb_0 RegisterMisc2FieldAudio_div_msbEnumType = false

	// RegisterMisc2FieldAudiodivmsbEnumAudio_div_msb_1 divide by 2
	RegisterMisc2FieldAudiodivmsbEnumAudio_div_msb_1 RegisterMisc2FieldAudio_div_msbEnumType = true

	RegisterMisc2FieldAudiodivmsbShift = 23
	RegisterMisc2FieldAudiodivmsbMask  = 0x800000
)

// GetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2Type) GetAudiodivmsb() RegisterMisc2FieldAudio_div_msbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldAudiodivmsbMask) != 0
}

// SetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2Type) SetAudiodivmsb(value RegisterMisc2FieldAudio_div_msbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldAudiodivmsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldAudiodivmsbMask)
	}
}

type RegisterMisc2FieldReg0_step_timeEnumType uint8

const (
	// RegisterMisc2FieldReg0steptimeEnum64_clocks 64
	RegisterMisc2FieldReg0steptimeEnum64_clocks RegisterMisc2FieldReg0_step_timeEnumType = 0x0

	// RegisterMisc2FieldReg0steptimeEnum128_clocks 128
	RegisterMisc2FieldReg0steptimeEnum128_clocks RegisterMisc2FieldReg0_step_timeEnumType = 0x1

	// RegisterMisc2FieldReg0steptimeEnum256_clocks 256
	RegisterMisc2FieldReg0steptimeEnum256_clocks RegisterMisc2FieldReg0_step_timeEnumType = 0x2

	// RegisterMisc2FieldReg0steptimeEnum512_clocks 512
	RegisterMisc2FieldReg0steptimeEnum512_clocks RegisterMisc2FieldReg0_step_timeEnumType = 0x3

	RegisterMisc2FieldReg0steptimeShift = 24
	RegisterMisc2FieldReg0steptimeMask  = 0x3000000
)

// GetReg0steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2Type) GetReg0steptime() RegisterMisc2FieldReg0_step_timeEnumType {
	return RegisterMisc2FieldReg0_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg0steptimeMask) >> RegisterMisc2FieldReg0steptimeShift)
}

// SetReg0steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2Type) SetReg0steptime(value RegisterMisc2FieldReg0_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg0steptimeMask)|(uint32(value)<<RegisterMisc2FieldReg0steptimeShift))
}

type RegisterMisc2FieldReg1_step_timeEnumType uint8

const (
	// RegisterMisc2FieldReg1steptimeEnum64_clocks 64
	RegisterMisc2FieldReg1steptimeEnum64_clocks RegisterMisc2FieldReg1_step_timeEnumType = 0x0

	// RegisterMisc2FieldReg1steptimeEnum128_clocks 128
	RegisterMisc2FieldReg1steptimeEnum128_clocks RegisterMisc2FieldReg1_step_timeEnumType = 0x1

	// RegisterMisc2FieldReg1steptimeEnum256_clocks 256
	RegisterMisc2FieldReg1steptimeEnum256_clocks RegisterMisc2FieldReg1_step_timeEnumType = 0x2

	// RegisterMisc2FieldReg1steptimeEnum512_clocks 512
	RegisterMisc2FieldReg1steptimeEnum512_clocks RegisterMisc2FieldReg1_step_timeEnumType = 0x3

	RegisterMisc2FieldReg1steptimeShift = 26
	RegisterMisc2FieldReg1steptimeMask  = 0xc000000
)

// GetReg1steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2Type) GetReg1steptime() RegisterMisc2FieldReg1_step_timeEnumType {
	return RegisterMisc2FieldReg1_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg1steptimeMask) >> RegisterMisc2FieldReg1steptimeShift)
}

// SetReg1steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2Type) SetReg1steptime(value RegisterMisc2FieldReg1_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg1steptimeMask)|(uint32(value)<<RegisterMisc2FieldReg1steptimeShift))
}

type RegisterMisc2FieldReg2_step_timeEnumType uint8

const (
	// RegisterMisc2FieldReg2steptimeEnum64_clocks 64
	RegisterMisc2FieldReg2steptimeEnum64_clocks RegisterMisc2FieldReg2_step_timeEnumType = 0x0

	// RegisterMisc2FieldReg2steptimeEnum128_clocks 128
	RegisterMisc2FieldReg2steptimeEnum128_clocks RegisterMisc2FieldReg2_step_timeEnumType = 0x1

	// RegisterMisc2FieldReg2steptimeEnum256_clocks 256
	RegisterMisc2FieldReg2steptimeEnum256_clocks RegisterMisc2FieldReg2_step_timeEnumType = 0x2

	// RegisterMisc2FieldReg2steptimeEnum512_clocks 512
	RegisterMisc2FieldReg2steptimeEnum512_clocks RegisterMisc2FieldReg2_step_timeEnumType = 0x3

	RegisterMisc2FieldReg2steptimeShift = 28
	RegisterMisc2FieldReg2steptimeMask  = 0x30000000
)

// GetReg2steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2Type) GetReg2steptime() RegisterMisc2FieldReg2_step_timeEnumType {
	return RegisterMisc2FieldReg2_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2steptimeMask) >> RegisterMisc2FieldReg2steptimeShift)
}

// SetReg2steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2Type) SetReg2steptime(value RegisterMisc2FieldReg2_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg2steptimeMask)|(uint32(value)<<RegisterMisc2FieldReg2steptimeShift))
}

type RegisterMisc2FieldVideo_divEnumType uint8

const (
	// RegisterMisc2FieldVideodivEnumVideo_div_0 divide by 1 (Default)
	RegisterMisc2FieldVideodivEnumVideo_div_0 RegisterMisc2FieldVideo_divEnumType = 0x0

	// RegisterMisc2FieldVideodivEnumVideo_div_1 divide by 2
	RegisterMisc2FieldVideodivEnumVideo_div_1 RegisterMisc2FieldVideo_divEnumType = 0x1

	// RegisterMisc2FieldVideodivEnumVideo_div_2 divide by 1
	RegisterMisc2FieldVideodivEnumVideo_div_2 RegisterMisc2FieldVideo_divEnumType = 0x2

	// RegisterMisc2FieldVideodivEnumVideo_div_3 divide by 4
	RegisterMisc2FieldVideodivEnumVideo_div_3 RegisterMisc2FieldVideo_divEnumType = 0x3

	RegisterMisc2FieldVideodivShift = 30
	RegisterMisc2FieldVideodivMask  = 0xc0000000
)

// GetVideodiv Post-divider for video
func (r *RegisterMisc2Type) GetVideodiv() RegisterMisc2FieldVideo_divEnumType {
	return RegisterMisc2FieldVideo_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldVideodivMask) >> RegisterMisc2FieldVideodivShift)
}

// SetVideodiv Post-divider for video
func (r *RegisterMisc2Type) SetVideodiv(value RegisterMisc2FieldVideo_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldVideodivMask)|(uint32(value)<<RegisterMisc2FieldVideodivShift))
}

// RegisterMisc2setType Miscellaneous Control Register
type RegisterMisc2setType uint32

func (r *RegisterMisc2setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc2setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc2setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc2setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc2setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc2setFieldReg0_bo_offsetEnumType uint8

const (
	// RegisterMisc2setFieldReg0booffsetEnumReg0_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2setFieldReg0booffsetEnumReg0_bo_offset_4 RegisterMisc2setFieldReg0_bo_offsetEnumType = 0x4

	// RegisterMisc2setFieldReg0booffsetEnumReg0_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2setFieldReg0booffsetEnumReg0_bo_offset_7 RegisterMisc2setFieldReg0_bo_offsetEnumType = 0x7

	RegisterMisc2setFieldReg0booffsetShift = 0
	RegisterMisc2setFieldReg0booffsetMask  = 0x7
)

// GetReg0booffset This field defines the brown out voltage offset for the CORE power domain
func (r *RegisterMisc2setType) GetReg0booffset() RegisterMisc2setFieldReg0_bo_offsetEnumType {
	return RegisterMisc2setFieldReg0_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg0booffsetMask) >> RegisterMisc2setFieldReg0booffsetShift)
}

type RegisterMisc2setFieldReg0_bo_statusEnumType bool

const (
	// RegisterMisc2setFieldReg0bostatusEnumReg0_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2setFieldReg0bostatusEnumReg0_bo_status_1 RegisterMisc2setFieldReg0_bo_statusEnumType = true

	RegisterMisc2setFieldReg0bostatusShift = 3
	RegisterMisc2setFieldReg0bostatusMask  = 0x8
)

// GetReg0bostatus Reg0 brownout status bit.
func (r *RegisterMisc2setType) GetReg0bostatus() RegisterMisc2setFieldReg0_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg0bostatusMask) != 0
}

const (
	RegisterMisc2setFieldReg0enableboShift = 5
	RegisterMisc2setFieldReg0enableboMask  = 0x20
)

// GetReg0enablebo Enables the brownout detection.
func (r *RegisterMisc2setType) GetReg0enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg0enableboMask) != 0
}

// SetReg0enablebo Enables the brownout detection.
func (r *RegisterMisc2setType) SetReg0enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldReg0enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg0enableboMask)
	}
}

const (
	RegisterMisc2setFieldPll3disableShift = 7
	RegisterMisc2setFieldPll3disableMask  = 0x80
)

// GetPll3disable Default value of "0"
func (r *RegisterMisc2setType) GetPll3disable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldPll3disableMask) != 0
}

// SetPll3disable Default value of "0"
func (r *RegisterMisc2setType) SetPll3disable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldPll3disableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldPll3disableMask)
	}
}

type RegisterMisc2setFieldReg1_bo_offsetEnumType uint8

const (
	// RegisterMisc2setFieldReg1booffsetEnumReg1_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2setFieldReg1booffsetEnumReg1_bo_offset_4 RegisterMisc2setFieldReg1_bo_offsetEnumType = 0x4

	// RegisterMisc2setFieldReg1booffsetEnumReg1_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2setFieldReg1booffsetEnumReg1_bo_offset_7 RegisterMisc2setFieldReg1_bo_offsetEnumType = 0x7

	RegisterMisc2setFieldReg1booffsetShift = 8
	RegisterMisc2setFieldReg1booffsetMask  = 0x700
)

// GetReg1booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2setType) GetReg1booffset() RegisterMisc2setFieldReg1_bo_offsetEnumType {
	return RegisterMisc2setFieldReg1_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg1booffsetMask) >> RegisterMisc2setFieldReg1booffsetShift)
}

type RegisterMisc2setFieldReg1_bo_statusEnumType bool

const (
	// RegisterMisc2setFieldReg1bostatusEnumReg1_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2setFieldReg1bostatusEnumReg1_bo_status_1 RegisterMisc2setFieldReg1_bo_statusEnumType = true

	RegisterMisc2setFieldReg1bostatusShift = 11
	RegisterMisc2setFieldReg1bostatusMask  = 0x800
)

// GetReg1bostatus Reg1 brownout status bit.
func (r *RegisterMisc2setType) GetReg1bostatus() RegisterMisc2setFieldReg1_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg1bostatusMask) != 0
}

const (
	RegisterMisc2setFieldReg1enableboShift = 13
	RegisterMisc2setFieldReg1enableboMask  = 0x2000
)

// GetReg1enablebo Enables the brownout detection.
func (r *RegisterMisc2setType) GetReg1enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg1enableboMask) != 0
}

// SetReg1enablebo Enables the brownout detection.
func (r *RegisterMisc2setType) SetReg1enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldReg1enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg1enableboMask)
	}
}

type RegisterMisc2setFieldAudio_div_lsbEnumType bool

const (
	// RegisterMisc2setFieldAudiodivlsbEnumAudio_div_lsb_0 divide by 1 (Default)
	RegisterMisc2setFieldAudiodivlsbEnumAudio_div_lsb_0 RegisterMisc2setFieldAudio_div_lsbEnumType = false

	// RegisterMisc2setFieldAudiodivlsbEnumAudio_div_lsb_1 divide by 2
	RegisterMisc2setFieldAudiodivlsbEnumAudio_div_lsb_1 RegisterMisc2setFieldAudio_div_lsbEnumType = true

	RegisterMisc2setFieldAudiodivlsbShift = 15
	RegisterMisc2setFieldAudiodivlsbMask  = 0x8000
)

// GetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2setType) GetAudiodivlsb() RegisterMisc2setFieldAudio_div_lsbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldAudiodivlsbMask) != 0
}

// SetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2setType) SetAudiodivlsb(value RegisterMisc2setFieldAudio_div_lsbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldAudiodivlsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldAudiodivlsbMask)
	}
}

type RegisterMisc2setFieldReg2_bo_offsetEnumType uint8

const (
	// RegisterMisc2setFieldReg2booffsetEnumReg2_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2setFieldReg2booffsetEnumReg2_bo_offset_4 RegisterMisc2setFieldReg2_bo_offsetEnumType = 0x4

	// RegisterMisc2setFieldReg2booffsetEnumReg2_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2setFieldReg2booffsetEnumReg2_bo_offset_7 RegisterMisc2setFieldReg2_bo_offsetEnumType = 0x7

	RegisterMisc2setFieldReg2booffsetShift = 16
	RegisterMisc2setFieldReg2booffsetMask  = 0x70000
)

// GetReg2booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2setType) GetReg2booffset() RegisterMisc2setFieldReg2_bo_offsetEnumType {
	return RegisterMisc2setFieldReg2_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2booffsetMask) >> RegisterMisc2setFieldReg2booffsetShift)
}

const (
	RegisterMisc2setFieldReg2bostatusShift = 19
	RegisterMisc2setFieldReg2bostatusMask  = 0x80000
)

// GetReg2bostatus Reg2 brownout status bit.
func (r *RegisterMisc2setType) GetReg2bostatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2bostatusMask) != 0
}

const (
	RegisterMisc2setFieldReg2enableboShift = 21
	RegisterMisc2setFieldReg2enableboMask  = 0x200000
)

// GetReg2enablebo Enables the brownout detection.
func (r *RegisterMisc2setType) GetReg2enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2enableboMask) != 0
}

// SetReg2enablebo Enables the brownout detection.
func (r *RegisterMisc2setType) SetReg2enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldReg2enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg2enableboMask)
	}
}

const (
	RegisterMisc2setFieldReg2okShift = 22
	RegisterMisc2setFieldReg2okMask  = 0x400000
)

// GetReg2ok Signals that the voltage is above the brownout level for the SOC supply
func (r *RegisterMisc2setType) GetReg2ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2okMask) != 0
}

type RegisterMisc2setFieldAudio_div_msbEnumType bool

const (
	// RegisterMisc2setFieldAudiodivmsbEnumAudio_div_msb_0 divide by 1 (Default)
	RegisterMisc2setFieldAudiodivmsbEnumAudio_div_msb_0 RegisterMisc2setFieldAudio_div_msbEnumType = false

	// RegisterMisc2setFieldAudiodivmsbEnumAudio_div_msb_1 divide by 2
	RegisterMisc2setFieldAudiodivmsbEnumAudio_div_msb_1 RegisterMisc2setFieldAudio_div_msbEnumType = true

	RegisterMisc2setFieldAudiodivmsbShift = 23
	RegisterMisc2setFieldAudiodivmsbMask  = 0x800000
)

// GetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2setType) GetAudiodivmsb() RegisterMisc2setFieldAudio_div_msbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldAudiodivmsbMask) != 0
}

// SetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2setType) SetAudiodivmsb(value RegisterMisc2setFieldAudio_div_msbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldAudiodivmsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldAudiodivmsbMask)
	}
}

type RegisterMisc2setFieldReg0_step_timeEnumType uint8

const (
	// RegisterMisc2setFieldReg0steptimeEnum64_clocks 64
	RegisterMisc2setFieldReg0steptimeEnum64_clocks RegisterMisc2setFieldReg0_step_timeEnumType = 0x0

	// RegisterMisc2setFieldReg0steptimeEnum128_clocks 128
	RegisterMisc2setFieldReg0steptimeEnum128_clocks RegisterMisc2setFieldReg0_step_timeEnumType = 0x1

	// RegisterMisc2setFieldReg0steptimeEnum256_clocks 256
	RegisterMisc2setFieldReg0steptimeEnum256_clocks RegisterMisc2setFieldReg0_step_timeEnumType = 0x2

	// RegisterMisc2setFieldReg0steptimeEnum512_clocks 512
	RegisterMisc2setFieldReg0steptimeEnum512_clocks RegisterMisc2setFieldReg0_step_timeEnumType = 0x3

	RegisterMisc2setFieldReg0steptimeShift = 24
	RegisterMisc2setFieldReg0steptimeMask  = 0x3000000
)

// GetReg0steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2setType) GetReg0steptime() RegisterMisc2setFieldReg0_step_timeEnumType {
	return RegisterMisc2setFieldReg0_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg0steptimeMask) >> RegisterMisc2setFieldReg0steptimeShift)
}

// SetReg0steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2setType) SetReg0steptime(value RegisterMisc2setFieldReg0_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg0steptimeMask)|(uint32(value)<<RegisterMisc2setFieldReg0steptimeShift))
}

type RegisterMisc2setFieldReg1_step_timeEnumType uint8

const (
	// RegisterMisc2setFieldReg1steptimeEnum64_clocks 64
	RegisterMisc2setFieldReg1steptimeEnum64_clocks RegisterMisc2setFieldReg1_step_timeEnumType = 0x0

	// RegisterMisc2setFieldReg1steptimeEnum128_clocks 128
	RegisterMisc2setFieldReg1steptimeEnum128_clocks RegisterMisc2setFieldReg1_step_timeEnumType = 0x1

	// RegisterMisc2setFieldReg1steptimeEnum256_clocks 256
	RegisterMisc2setFieldReg1steptimeEnum256_clocks RegisterMisc2setFieldReg1_step_timeEnumType = 0x2

	// RegisterMisc2setFieldReg1steptimeEnum512_clocks 512
	RegisterMisc2setFieldReg1steptimeEnum512_clocks RegisterMisc2setFieldReg1_step_timeEnumType = 0x3

	RegisterMisc2setFieldReg1steptimeShift = 26
	RegisterMisc2setFieldReg1steptimeMask  = 0xc000000
)

// GetReg1steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2setType) GetReg1steptime() RegisterMisc2setFieldReg1_step_timeEnumType {
	return RegisterMisc2setFieldReg1_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg1steptimeMask) >> RegisterMisc2setFieldReg1steptimeShift)
}

// SetReg1steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2setType) SetReg1steptime(value RegisterMisc2setFieldReg1_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg1steptimeMask)|(uint32(value)<<RegisterMisc2setFieldReg1steptimeShift))
}

type RegisterMisc2setFieldReg2_step_timeEnumType uint8

const (
	// RegisterMisc2setFieldReg2steptimeEnum64_clocks 64
	RegisterMisc2setFieldReg2steptimeEnum64_clocks RegisterMisc2setFieldReg2_step_timeEnumType = 0x0

	// RegisterMisc2setFieldReg2steptimeEnum128_clocks 128
	RegisterMisc2setFieldReg2steptimeEnum128_clocks RegisterMisc2setFieldReg2_step_timeEnumType = 0x1

	// RegisterMisc2setFieldReg2steptimeEnum256_clocks 256
	RegisterMisc2setFieldReg2steptimeEnum256_clocks RegisterMisc2setFieldReg2_step_timeEnumType = 0x2

	// RegisterMisc2setFieldReg2steptimeEnum512_clocks 512
	RegisterMisc2setFieldReg2steptimeEnum512_clocks RegisterMisc2setFieldReg2_step_timeEnumType = 0x3

	RegisterMisc2setFieldReg2steptimeShift = 28
	RegisterMisc2setFieldReg2steptimeMask  = 0x30000000
)

// GetReg2steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2setType) GetReg2steptime() RegisterMisc2setFieldReg2_step_timeEnumType {
	return RegisterMisc2setFieldReg2_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2steptimeMask) >> RegisterMisc2setFieldReg2steptimeShift)
}

// SetReg2steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2setType) SetReg2steptime(value RegisterMisc2setFieldReg2_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg2steptimeMask)|(uint32(value)<<RegisterMisc2setFieldReg2steptimeShift))
}

type RegisterMisc2setFieldVideo_divEnumType uint8

const (
	// RegisterMisc2setFieldVideodivEnumVideo_div_0 divide by 1 (Default)
	RegisterMisc2setFieldVideodivEnumVideo_div_0 RegisterMisc2setFieldVideo_divEnumType = 0x0

	// RegisterMisc2setFieldVideodivEnumVideo_div_1 divide by 2
	RegisterMisc2setFieldVideodivEnumVideo_div_1 RegisterMisc2setFieldVideo_divEnumType = 0x1

	// RegisterMisc2setFieldVideodivEnumVideo_div_2 divide by 1
	RegisterMisc2setFieldVideodivEnumVideo_div_2 RegisterMisc2setFieldVideo_divEnumType = 0x2

	// RegisterMisc2setFieldVideodivEnumVideo_div_3 divide by 4
	RegisterMisc2setFieldVideodivEnumVideo_div_3 RegisterMisc2setFieldVideo_divEnumType = 0x3

	RegisterMisc2setFieldVideodivShift = 30
	RegisterMisc2setFieldVideodivMask  = 0xc0000000
)

// GetVideodiv Post-divider for video
func (r *RegisterMisc2setType) GetVideodiv() RegisterMisc2setFieldVideo_divEnumType {
	return RegisterMisc2setFieldVideo_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldVideodivMask) >> RegisterMisc2setFieldVideodivShift)
}

// SetVideodiv Post-divider for video
func (r *RegisterMisc2setType) SetVideodiv(value RegisterMisc2setFieldVideo_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldVideodivMask)|(uint32(value)<<RegisterMisc2setFieldVideodivShift))
}

// RegisterMisc2clrType Miscellaneous Control Register
type RegisterMisc2clrType uint32

func (r *RegisterMisc2clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc2clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc2clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc2clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc2clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc2clrFieldReg0_bo_offsetEnumType uint8

const (
	// RegisterMisc2clrFieldReg0booffsetEnumReg0_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2clrFieldReg0booffsetEnumReg0_bo_offset_4 RegisterMisc2clrFieldReg0_bo_offsetEnumType = 0x4

	// RegisterMisc2clrFieldReg0booffsetEnumReg0_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2clrFieldReg0booffsetEnumReg0_bo_offset_7 RegisterMisc2clrFieldReg0_bo_offsetEnumType = 0x7

	RegisterMisc2clrFieldReg0booffsetShift = 0
	RegisterMisc2clrFieldReg0booffsetMask  = 0x7
)

// GetReg0booffset This field defines the brown out voltage offset for the CORE power domain
func (r *RegisterMisc2clrType) GetReg0booffset() RegisterMisc2clrFieldReg0_bo_offsetEnumType {
	return RegisterMisc2clrFieldReg0_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg0booffsetMask) >> RegisterMisc2clrFieldReg0booffsetShift)
}

type RegisterMisc2clrFieldReg0_bo_statusEnumType bool

const (
	// RegisterMisc2clrFieldReg0bostatusEnumReg0_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2clrFieldReg0bostatusEnumReg0_bo_status_1 RegisterMisc2clrFieldReg0_bo_statusEnumType = true

	RegisterMisc2clrFieldReg0bostatusShift = 3
	RegisterMisc2clrFieldReg0bostatusMask  = 0x8
)

// GetReg0bostatus Reg0 brownout status bit.
func (r *RegisterMisc2clrType) GetReg0bostatus() RegisterMisc2clrFieldReg0_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg0bostatusMask) != 0
}

const (
	RegisterMisc2clrFieldReg0enableboShift = 5
	RegisterMisc2clrFieldReg0enableboMask  = 0x20
)

// GetReg0enablebo Enables the brownout detection.
func (r *RegisterMisc2clrType) GetReg0enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg0enableboMask) != 0
}

// SetReg0enablebo Enables the brownout detection.
func (r *RegisterMisc2clrType) SetReg0enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldReg0enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg0enableboMask)
	}
}

const (
	RegisterMisc2clrFieldPll3disableShift = 7
	RegisterMisc2clrFieldPll3disableMask  = 0x80
)

// GetPll3disable Default value of "0"
func (r *RegisterMisc2clrType) GetPll3disable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldPll3disableMask) != 0
}

// SetPll3disable Default value of "0"
func (r *RegisterMisc2clrType) SetPll3disable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldPll3disableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldPll3disableMask)
	}
}

type RegisterMisc2clrFieldReg1_bo_offsetEnumType uint8

const (
	// RegisterMisc2clrFieldReg1booffsetEnumReg1_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2clrFieldReg1booffsetEnumReg1_bo_offset_4 RegisterMisc2clrFieldReg1_bo_offsetEnumType = 0x4

	// RegisterMisc2clrFieldReg1booffsetEnumReg1_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2clrFieldReg1booffsetEnumReg1_bo_offset_7 RegisterMisc2clrFieldReg1_bo_offsetEnumType = 0x7

	RegisterMisc2clrFieldReg1booffsetShift = 8
	RegisterMisc2clrFieldReg1booffsetMask  = 0x700
)

// GetReg1booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2clrType) GetReg1booffset() RegisterMisc2clrFieldReg1_bo_offsetEnumType {
	return RegisterMisc2clrFieldReg1_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg1booffsetMask) >> RegisterMisc2clrFieldReg1booffsetShift)
}

type RegisterMisc2clrFieldReg1_bo_statusEnumType bool

const (
	// RegisterMisc2clrFieldReg1bostatusEnumReg1_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2clrFieldReg1bostatusEnumReg1_bo_status_1 RegisterMisc2clrFieldReg1_bo_statusEnumType = true

	RegisterMisc2clrFieldReg1bostatusShift = 11
	RegisterMisc2clrFieldReg1bostatusMask  = 0x800
)

// GetReg1bostatus Reg1 brownout status bit.
func (r *RegisterMisc2clrType) GetReg1bostatus() RegisterMisc2clrFieldReg1_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg1bostatusMask) != 0
}

const (
	RegisterMisc2clrFieldReg1enableboShift = 13
	RegisterMisc2clrFieldReg1enableboMask  = 0x2000
)

// GetReg1enablebo Enables the brownout detection.
func (r *RegisterMisc2clrType) GetReg1enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg1enableboMask) != 0
}

// SetReg1enablebo Enables the brownout detection.
func (r *RegisterMisc2clrType) SetReg1enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldReg1enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg1enableboMask)
	}
}

type RegisterMisc2clrFieldAudio_div_lsbEnumType bool

const (
	// RegisterMisc2clrFieldAudiodivlsbEnumAudio_div_lsb_0 divide by 1 (Default)
	RegisterMisc2clrFieldAudiodivlsbEnumAudio_div_lsb_0 RegisterMisc2clrFieldAudio_div_lsbEnumType = false

	// RegisterMisc2clrFieldAudiodivlsbEnumAudio_div_lsb_1 divide by 2
	RegisterMisc2clrFieldAudiodivlsbEnumAudio_div_lsb_1 RegisterMisc2clrFieldAudio_div_lsbEnumType = true

	RegisterMisc2clrFieldAudiodivlsbShift = 15
	RegisterMisc2clrFieldAudiodivlsbMask  = 0x8000
)

// GetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2clrType) GetAudiodivlsb() RegisterMisc2clrFieldAudio_div_lsbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldAudiodivlsbMask) != 0
}

// SetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2clrType) SetAudiodivlsb(value RegisterMisc2clrFieldAudio_div_lsbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldAudiodivlsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldAudiodivlsbMask)
	}
}

type RegisterMisc2clrFieldReg2_bo_offsetEnumType uint8

const (
	// RegisterMisc2clrFieldReg2booffsetEnumReg2_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2clrFieldReg2booffsetEnumReg2_bo_offset_4 RegisterMisc2clrFieldReg2_bo_offsetEnumType = 0x4

	// RegisterMisc2clrFieldReg2booffsetEnumReg2_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2clrFieldReg2booffsetEnumReg2_bo_offset_7 RegisterMisc2clrFieldReg2_bo_offsetEnumType = 0x7

	RegisterMisc2clrFieldReg2booffsetShift = 16
	RegisterMisc2clrFieldReg2booffsetMask  = 0x70000
)

// GetReg2booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2clrType) GetReg2booffset() RegisterMisc2clrFieldReg2_bo_offsetEnumType {
	return RegisterMisc2clrFieldReg2_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2booffsetMask) >> RegisterMisc2clrFieldReg2booffsetShift)
}

const (
	RegisterMisc2clrFieldReg2bostatusShift = 19
	RegisterMisc2clrFieldReg2bostatusMask  = 0x80000
)

// GetReg2bostatus Reg2 brownout status bit.
func (r *RegisterMisc2clrType) GetReg2bostatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2bostatusMask) != 0
}

const (
	RegisterMisc2clrFieldReg2enableboShift = 21
	RegisterMisc2clrFieldReg2enableboMask  = 0x200000
)

// GetReg2enablebo Enables the brownout detection.
func (r *RegisterMisc2clrType) GetReg2enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2enableboMask) != 0
}

// SetReg2enablebo Enables the brownout detection.
func (r *RegisterMisc2clrType) SetReg2enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldReg2enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg2enableboMask)
	}
}

const (
	RegisterMisc2clrFieldReg2okShift = 22
	RegisterMisc2clrFieldReg2okMask  = 0x400000
)

// GetReg2ok Signals that the voltage is above the brownout level for the SOC supply
func (r *RegisterMisc2clrType) GetReg2ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2okMask) != 0
}

type RegisterMisc2clrFieldAudio_div_msbEnumType bool

const (
	// RegisterMisc2clrFieldAudiodivmsbEnumAudio_div_msb_0 divide by 1 (Default)
	RegisterMisc2clrFieldAudiodivmsbEnumAudio_div_msb_0 RegisterMisc2clrFieldAudio_div_msbEnumType = false

	// RegisterMisc2clrFieldAudiodivmsbEnumAudio_div_msb_1 divide by 2
	RegisterMisc2clrFieldAudiodivmsbEnumAudio_div_msb_1 RegisterMisc2clrFieldAudio_div_msbEnumType = true

	RegisterMisc2clrFieldAudiodivmsbShift = 23
	RegisterMisc2clrFieldAudiodivmsbMask  = 0x800000
)

// GetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2clrType) GetAudiodivmsb() RegisterMisc2clrFieldAudio_div_msbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldAudiodivmsbMask) != 0
}

// SetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2clrType) SetAudiodivmsb(value RegisterMisc2clrFieldAudio_div_msbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldAudiodivmsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldAudiodivmsbMask)
	}
}

type RegisterMisc2clrFieldReg0_step_timeEnumType uint8

const (
	// RegisterMisc2clrFieldReg0steptimeEnum64_clocks 64
	RegisterMisc2clrFieldReg0steptimeEnum64_clocks RegisterMisc2clrFieldReg0_step_timeEnumType = 0x0

	// RegisterMisc2clrFieldReg0steptimeEnum128_clocks 128
	RegisterMisc2clrFieldReg0steptimeEnum128_clocks RegisterMisc2clrFieldReg0_step_timeEnumType = 0x1

	// RegisterMisc2clrFieldReg0steptimeEnum256_clocks 256
	RegisterMisc2clrFieldReg0steptimeEnum256_clocks RegisterMisc2clrFieldReg0_step_timeEnumType = 0x2

	// RegisterMisc2clrFieldReg0steptimeEnum512_clocks 512
	RegisterMisc2clrFieldReg0steptimeEnum512_clocks RegisterMisc2clrFieldReg0_step_timeEnumType = 0x3

	RegisterMisc2clrFieldReg0steptimeShift = 24
	RegisterMisc2clrFieldReg0steptimeMask  = 0x3000000
)

// GetReg0steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2clrType) GetReg0steptime() RegisterMisc2clrFieldReg0_step_timeEnumType {
	return RegisterMisc2clrFieldReg0_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg0steptimeMask) >> RegisterMisc2clrFieldReg0steptimeShift)
}

// SetReg0steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2clrType) SetReg0steptime(value RegisterMisc2clrFieldReg0_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg0steptimeMask)|(uint32(value)<<RegisterMisc2clrFieldReg0steptimeShift))
}

type RegisterMisc2clrFieldReg1_step_timeEnumType uint8

const (
	// RegisterMisc2clrFieldReg1steptimeEnum64_clocks 64
	RegisterMisc2clrFieldReg1steptimeEnum64_clocks RegisterMisc2clrFieldReg1_step_timeEnumType = 0x0

	// RegisterMisc2clrFieldReg1steptimeEnum128_clocks 128
	RegisterMisc2clrFieldReg1steptimeEnum128_clocks RegisterMisc2clrFieldReg1_step_timeEnumType = 0x1

	// RegisterMisc2clrFieldReg1steptimeEnum256_clocks 256
	RegisterMisc2clrFieldReg1steptimeEnum256_clocks RegisterMisc2clrFieldReg1_step_timeEnumType = 0x2

	// RegisterMisc2clrFieldReg1steptimeEnum512_clocks 512
	RegisterMisc2clrFieldReg1steptimeEnum512_clocks RegisterMisc2clrFieldReg1_step_timeEnumType = 0x3

	RegisterMisc2clrFieldReg1steptimeShift = 26
	RegisterMisc2clrFieldReg1steptimeMask  = 0xc000000
)

// GetReg1steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2clrType) GetReg1steptime() RegisterMisc2clrFieldReg1_step_timeEnumType {
	return RegisterMisc2clrFieldReg1_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg1steptimeMask) >> RegisterMisc2clrFieldReg1steptimeShift)
}

// SetReg1steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2clrType) SetReg1steptime(value RegisterMisc2clrFieldReg1_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg1steptimeMask)|(uint32(value)<<RegisterMisc2clrFieldReg1steptimeShift))
}

type RegisterMisc2clrFieldReg2_step_timeEnumType uint8

const (
	// RegisterMisc2clrFieldReg2steptimeEnum64_clocks 64
	RegisterMisc2clrFieldReg2steptimeEnum64_clocks RegisterMisc2clrFieldReg2_step_timeEnumType = 0x0

	// RegisterMisc2clrFieldReg2steptimeEnum128_clocks 128
	RegisterMisc2clrFieldReg2steptimeEnum128_clocks RegisterMisc2clrFieldReg2_step_timeEnumType = 0x1

	// RegisterMisc2clrFieldReg2steptimeEnum256_clocks 256
	RegisterMisc2clrFieldReg2steptimeEnum256_clocks RegisterMisc2clrFieldReg2_step_timeEnumType = 0x2

	// RegisterMisc2clrFieldReg2steptimeEnum512_clocks 512
	RegisterMisc2clrFieldReg2steptimeEnum512_clocks RegisterMisc2clrFieldReg2_step_timeEnumType = 0x3

	RegisterMisc2clrFieldReg2steptimeShift = 28
	RegisterMisc2clrFieldReg2steptimeMask  = 0x30000000
)

// GetReg2steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2clrType) GetReg2steptime() RegisterMisc2clrFieldReg2_step_timeEnumType {
	return RegisterMisc2clrFieldReg2_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2steptimeMask) >> RegisterMisc2clrFieldReg2steptimeShift)
}

// SetReg2steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2clrType) SetReg2steptime(value RegisterMisc2clrFieldReg2_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg2steptimeMask)|(uint32(value)<<RegisterMisc2clrFieldReg2steptimeShift))
}

type RegisterMisc2clrFieldVideo_divEnumType uint8

const (
	// RegisterMisc2clrFieldVideodivEnumVideo_div_0 divide by 1 (Default)
	RegisterMisc2clrFieldVideodivEnumVideo_div_0 RegisterMisc2clrFieldVideo_divEnumType = 0x0

	// RegisterMisc2clrFieldVideodivEnumVideo_div_1 divide by 2
	RegisterMisc2clrFieldVideodivEnumVideo_div_1 RegisterMisc2clrFieldVideo_divEnumType = 0x1

	// RegisterMisc2clrFieldVideodivEnumVideo_div_2 divide by 1
	RegisterMisc2clrFieldVideodivEnumVideo_div_2 RegisterMisc2clrFieldVideo_divEnumType = 0x2

	// RegisterMisc2clrFieldVideodivEnumVideo_div_3 divide by 4
	RegisterMisc2clrFieldVideodivEnumVideo_div_3 RegisterMisc2clrFieldVideo_divEnumType = 0x3

	RegisterMisc2clrFieldVideodivShift = 30
	RegisterMisc2clrFieldVideodivMask  = 0xc0000000
)

// GetVideodiv Post-divider for video
func (r *RegisterMisc2clrType) GetVideodiv() RegisterMisc2clrFieldVideo_divEnumType {
	return RegisterMisc2clrFieldVideo_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldVideodivMask) >> RegisterMisc2clrFieldVideodivShift)
}

// SetVideodiv Post-divider for video
func (r *RegisterMisc2clrType) SetVideodiv(value RegisterMisc2clrFieldVideo_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldVideodivMask)|(uint32(value)<<RegisterMisc2clrFieldVideodivShift))
}

// RegisterMisc2togType Miscellaneous Control Register
type RegisterMisc2togType uint32

func (r *RegisterMisc2togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc2togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc2togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc2togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc2togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc2togFieldReg0_bo_offsetEnumType uint8

const (
	// RegisterMisc2togFieldReg0booffsetEnumReg0_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2togFieldReg0booffsetEnumReg0_bo_offset_4 RegisterMisc2togFieldReg0_bo_offsetEnumType = 0x4

	// RegisterMisc2togFieldReg0booffsetEnumReg0_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2togFieldReg0booffsetEnumReg0_bo_offset_7 RegisterMisc2togFieldReg0_bo_offsetEnumType = 0x7

	RegisterMisc2togFieldReg0booffsetShift = 0
	RegisterMisc2togFieldReg0booffsetMask  = 0x7
)

// GetReg0booffset This field defines the brown out voltage offset for the CORE power domain
func (r *RegisterMisc2togType) GetReg0booffset() RegisterMisc2togFieldReg0_bo_offsetEnumType {
	return RegisterMisc2togFieldReg0_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg0booffsetMask) >> RegisterMisc2togFieldReg0booffsetShift)
}

type RegisterMisc2togFieldReg0_bo_statusEnumType bool

const (
	// RegisterMisc2togFieldReg0bostatusEnumReg0_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2togFieldReg0bostatusEnumReg0_bo_status_1 RegisterMisc2togFieldReg0_bo_statusEnumType = true

	RegisterMisc2togFieldReg0bostatusShift = 3
	RegisterMisc2togFieldReg0bostatusMask  = 0x8
)

// GetReg0bostatus Reg0 brownout status bit.
func (r *RegisterMisc2togType) GetReg0bostatus() RegisterMisc2togFieldReg0_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg0bostatusMask) != 0
}

const (
	RegisterMisc2togFieldReg0enableboShift = 5
	RegisterMisc2togFieldReg0enableboMask  = 0x20
)

// GetReg0enablebo Enables the brownout detection.
func (r *RegisterMisc2togType) GetReg0enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg0enableboMask) != 0
}

// SetReg0enablebo Enables the brownout detection.
func (r *RegisterMisc2togType) SetReg0enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldReg0enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg0enableboMask)
	}
}

const (
	RegisterMisc2togFieldPll3disableShift = 7
	RegisterMisc2togFieldPll3disableMask  = 0x80
)

// GetPll3disable Default value of "0"
func (r *RegisterMisc2togType) GetPll3disable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldPll3disableMask) != 0
}

// SetPll3disable Default value of "0"
func (r *RegisterMisc2togType) SetPll3disable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldPll3disableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldPll3disableMask)
	}
}

type RegisterMisc2togFieldReg1_bo_offsetEnumType uint8

const (
	// RegisterMisc2togFieldReg1booffsetEnumReg1_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2togFieldReg1booffsetEnumReg1_bo_offset_4 RegisterMisc2togFieldReg1_bo_offsetEnumType = 0x4

	// RegisterMisc2togFieldReg1booffsetEnumReg1_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2togFieldReg1booffsetEnumReg1_bo_offset_7 RegisterMisc2togFieldReg1_bo_offsetEnumType = 0x7

	RegisterMisc2togFieldReg1booffsetShift = 8
	RegisterMisc2togFieldReg1booffsetMask  = 0x700
)

// GetReg1booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2togType) GetReg1booffset() RegisterMisc2togFieldReg1_bo_offsetEnumType {
	return RegisterMisc2togFieldReg1_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg1booffsetMask) >> RegisterMisc2togFieldReg1booffsetShift)
}

type RegisterMisc2togFieldReg1_bo_statusEnumType bool

const (
	// RegisterMisc2togFieldReg1bostatusEnumReg1_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2togFieldReg1bostatusEnumReg1_bo_status_1 RegisterMisc2togFieldReg1_bo_statusEnumType = true

	RegisterMisc2togFieldReg1bostatusShift = 11
	RegisterMisc2togFieldReg1bostatusMask  = 0x800
)

// GetReg1bostatus Reg1 brownout status bit.
func (r *RegisterMisc2togType) GetReg1bostatus() RegisterMisc2togFieldReg1_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg1bostatusMask) != 0
}

const (
	RegisterMisc2togFieldReg1enableboShift = 13
	RegisterMisc2togFieldReg1enableboMask  = 0x2000
)

// GetReg1enablebo Enables the brownout detection.
func (r *RegisterMisc2togType) GetReg1enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg1enableboMask) != 0
}

// SetReg1enablebo Enables the brownout detection.
func (r *RegisterMisc2togType) SetReg1enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldReg1enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg1enableboMask)
	}
}

type RegisterMisc2togFieldAudio_div_lsbEnumType bool

const (
	// RegisterMisc2togFieldAudiodivlsbEnumAudio_div_lsb_0 divide by 1 (Default)
	RegisterMisc2togFieldAudiodivlsbEnumAudio_div_lsb_0 RegisterMisc2togFieldAudio_div_lsbEnumType = false

	// RegisterMisc2togFieldAudiodivlsbEnumAudio_div_lsb_1 divide by 2
	RegisterMisc2togFieldAudiodivlsbEnumAudio_div_lsb_1 RegisterMisc2togFieldAudio_div_lsbEnumType = true

	RegisterMisc2togFieldAudiodivlsbShift = 15
	RegisterMisc2togFieldAudiodivlsbMask  = 0x8000
)

// GetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2togType) GetAudiodivlsb() RegisterMisc2togFieldAudio_div_lsbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldAudiodivlsbMask) != 0
}

// SetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2togType) SetAudiodivlsb(value RegisterMisc2togFieldAudio_div_lsbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldAudiodivlsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldAudiodivlsbMask)
	}
}

type RegisterMisc2togFieldReg2_bo_offsetEnumType uint8

const (
	// RegisterMisc2togFieldReg2booffsetEnumReg2_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2togFieldReg2booffsetEnumReg2_bo_offset_4 RegisterMisc2togFieldReg2_bo_offsetEnumType = 0x4

	// RegisterMisc2togFieldReg2booffsetEnumReg2_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2togFieldReg2booffsetEnumReg2_bo_offset_7 RegisterMisc2togFieldReg2_bo_offsetEnumType = 0x7

	RegisterMisc2togFieldReg2booffsetShift = 16
	RegisterMisc2togFieldReg2booffsetMask  = 0x70000
)

// GetReg2booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2togType) GetReg2booffset() RegisterMisc2togFieldReg2_bo_offsetEnumType {
	return RegisterMisc2togFieldReg2_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2booffsetMask) >> RegisterMisc2togFieldReg2booffsetShift)
}

const (
	RegisterMisc2togFieldReg2bostatusShift = 19
	RegisterMisc2togFieldReg2bostatusMask  = 0x80000
)

// GetReg2bostatus Reg2 brownout status bit.
func (r *RegisterMisc2togType) GetReg2bostatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2bostatusMask) != 0
}

const (
	RegisterMisc2togFieldReg2enableboShift = 21
	RegisterMisc2togFieldReg2enableboMask  = 0x200000
)

// GetReg2enablebo Enables the brownout detection.
func (r *RegisterMisc2togType) GetReg2enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2enableboMask) != 0
}

// SetReg2enablebo Enables the brownout detection.
func (r *RegisterMisc2togType) SetReg2enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldReg2enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg2enableboMask)
	}
}

const (
	RegisterMisc2togFieldReg2okShift = 22
	RegisterMisc2togFieldReg2okMask  = 0x400000
)

// GetReg2ok Signals that the voltage is above the brownout level for the SOC supply
func (r *RegisterMisc2togType) GetReg2ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2okMask) != 0
}

type RegisterMisc2togFieldAudio_div_msbEnumType bool

const (
	// RegisterMisc2togFieldAudiodivmsbEnumAudio_div_msb_0 divide by 1 (Default)
	RegisterMisc2togFieldAudiodivmsbEnumAudio_div_msb_0 RegisterMisc2togFieldAudio_div_msbEnumType = false

	// RegisterMisc2togFieldAudiodivmsbEnumAudio_div_msb_1 divide by 2
	RegisterMisc2togFieldAudiodivmsbEnumAudio_div_msb_1 RegisterMisc2togFieldAudio_div_msbEnumType = true

	RegisterMisc2togFieldAudiodivmsbShift = 23
	RegisterMisc2togFieldAudiodivmsbMask  = 0x800000
)

// GetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2togType) GetAudiodivmsb() RegisterMisc2togFieldAudio_div_msbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldAudiodivmsbMask) != 0
}

// SetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2togType) SetAudiodivmsb(value RegisterMisc2togFieldAudio_div_msbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldAudiodivmsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldAudiodivmsbMask)
	}
}

type RegisterMisc2togFieldReg0_step_timeEnumType uint8

const (
	// RegisterMisc2togFieldReg0steptimeEnum64_clocks 64
	RegisterMisc2togFieldReg0steptimeEnum64_clocks RegisterMisc2togFieldReg0_step_timeEnumType = 0x0

	// RegisterMisc2togFieldReg0steptimeEnum128_clocks 128
	RegisterMisc2togFieldReg0steptimeEnum128_clocks RegisterMisc2togFieldReg0_step_timeEnumType = 0x1

	// RegisterMisc2togFieldReg0steptimeEnum256_clocks 256
	RegisterMisc2togFieldReg0steptimeEnum256_clocks RegisterMisc2togFieldReg0_step_timeEnumType = 0x2

	// RegisterMisc2togFieldReg0steptimeEnum512_clocks 512
	RegisterMisc2togFieldReg0steptimeEnum512_clocks RegisterMisc2togFieldReg0_step_timeEnumType = 0x3

	RegisterMisc2togFieldReg0steptimeShift = 24
	RegisterMisc2togFieldReg0steptimeMask  = 0x3000000
)

// GetReg0steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2togType) GetReg0steptime() RegisterMisc2togFieldReg0_step_timeEnumType {
	return RegisterMisc2togFieldReg0_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg0steptimeMask) >> RegisterMisc2togFieldReg0steptimeShift)
}

// SetReg0steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2togType) SetReg0steptime(value RegisterMisc2togFieldReg0_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg0steptimeMask)|(uint32(value)<<RegisterMisc2togFieldReg0steptimeShift))
}

type RegisterMisc2togFieldReg1_step_timeEnumType uint8

const (
	// RegisterMisc2togFieldReg1steptimeEnum64_clocks 64
	RegisterMisc2togFieldReg1steptimeEnum64_clocks RegisterMisc2togFieldReg1_step_timeEnumType = 0x0

	// RegisterMisc2togFieldReg1steptimeEnum128_clocks 128
	RegisterMisc2togFieldReg1steptimeEnum128_clocks RegisterMisc2togFieldReg1_step_timeEnumType = 0x1

	// RegisterMisc2togFieldReg1steptimeEnum256_clocks 256
	RegisterMisc2togFieldReg1steptimeEnum256_clocks RegisterMisc2togFieldReg1_step_timeEnumType = 0x2

	// RegisterMisc2togFieldReg1steptimeEnum512_clocks 512
	RegisterMisc2togFieldReg1steptimeEnum512_clocks RegisterMisc2togFieldReg1_step_timeEnumType = 0x3

	RegisterMisc2togFieldReg1steptimeShift = 26
	RegisterMisc2togFieldReg1steptimeMask  = 0xc000000
)

// GetReg1steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2togType) GetReg1steptime() RegisterMisc2togFieldReg1_step_timeEnumType {
	return RegisterMisc2togFieldReg1_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg1steptimeMask) >> RegisterMisc2togFieldReg1steptimeShift)
}

// SetReg1steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2togType) SetReg1steptime(value RegisterMisc2togFieldReg1_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg1steptimeMask)|(uint32(value)<<RegisterMisc2togFieldReg1steptimeShift))
}

type RegisterMisc2togFieldReg2_step_timeEnumType uint8

const (
	// RegisterMisc2togFieldReg2steptimeEnum64_clocks 64
	RegisterMisc2togFieldReg2steptimeEnum64_clocks RegisterMisc2togFieldReg2_step_timeEnumType = 0x0

	// RegisterMisc2togFieldReg2steptimeEnum128_clocks 128
	RegisterMisc2togFieldReg2steptimeEnum128_clocks RegisterMisc2togFieldReg2_step_timeEnumType = 0x1

	// RegisterMisc2togFieldReg2steptimeEnum256_clocks 256
	RegisterMisc2togFieldReg2steptimeEnum256_clocks RegisterMisc2togFieldReg2_step_timeEnumType = 0x2

	// RegisterMisc2togFieldReg2steptimeEnum512_clocks 512
	RegisterMisc2togFieldReg2steptimeEnum512_clocks RegisterMisc2togFieldReg2_step_timeEnumType = 0x3

	RegisterMisc2togFieldReg2steptimeShift = 28
	RegisterMisc2togFieldReg2steptimeMask  = 0x30000000
)

// GetReg2steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2togType) GetReg2steptime() RegisterMisc2togFieldReg2_step_timeEnumType {
	return RegisterMisc2togFieldReg2_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2steptimeMask) >> RegisterMisc2togFieldReg2steptimeShift)
}

// SetReg2steptime Number of clock periods (24MHz clock).
func (r *RegisterMisc2togType) SetReg2steptime(value RegisterMisc2togFieldReg2_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg2steptimeMask)|(uint32(value)<<RegisterMisc2togFieldReg2steptimeShift))
}

type RegisterMisc2togFieldVideo_divEnumType uint8

const (
	// RegisterMisc2togFieldVideodivEnumVideo_div_0 divide by 1 (Default)
	RegisterMisc2togFieldVideodivEnumVideo_div_0 RegisterMisc2togFieldVideo_divEnumType = 0x0

	// RegisterMisc2togFieldVideodivEnumVideo_div_1 divide by 2
	RegisterMisc2togFieldVideodivEnumVideo_div_1 RegisterMisc2togFieldVideo_divEnumType = 0x1

	// RegisterMisc2togFieldVideodivEnumVideo_div_2 divide by 1
	RegisterMisc2togFieldVideodivEnumVideo_div_2 RegisterMisc2togFieldVideo_divEnumType = 0x2

	// RegisterMisc2togFieldVideodivEnumVideo_div_3 divide by 4
	RegisterMisc2togFieldVideodivEnumVideo_div_3 RegisterMisc2togFieldVideo_divEnumType = 0x3

	RegisterMisc2togFieldVideodivShift = 30
	RegisterMisc2togFieldVideodivMask  = 0xc0000000
)

// GetVideodiv Post-divider for video
func (r *RegisterMisc2togType) GetVideodiv() RegisterMisc2togFieldVideo_divEnumType {
	return RegisterMisc2togFieldVideo_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldVideodivMask) >> RegisterMisc2togFieldVideodivShift)
}

// SetVideodiv Post-divider for video
func (r *RegisterMisc2togType) SetVideodiv(value RegisterMisc2togFieldVideo_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldVideodivMask)|(uint32(value)<<RegisterMisc2togFieldVideodivShift))
}
