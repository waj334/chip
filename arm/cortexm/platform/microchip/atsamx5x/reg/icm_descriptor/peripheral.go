//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package icm_descriptor

import (
	"volatile"
)

type PeripheralType = _icmDescriptor

type _icmDescriptor struct {
	Raddr RegisterRaddrType
	Rcfg  RegisterRcfgType
	Rctrl RegisterRctrlType
	Rnext RegisterRnextType
}

// RegisterRaddrType Region Start Address
type RegisterRaddrType uint32

func (r *RegisterRaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterRcfgType Region Configuration
type RegisterRcfgType uint32

func (r *RegisterRcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRcfgFieldCdwbnEnumType bool

const (
	RegisterRcfgFieldCdwbnEnumWrba RegisterRcfgFieldCdwbnEnumType = false
	RegisterRcfgFieldCdwbnEnumComp RegisterRcfgFieldCdwbnEnumType = true

	RegisterRcfgFieldCdwbnShift = 0
	RegisterRcfgFieldCdwbnMask  = 0x1
)

// GetCdwbn Compare Digest Write Back
func (r *RegisterRcfgType) GetCdwbn() RegisterRcfgFieldCdwbnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldCdwbnMask) != 0
}

// SetCdwbn Compare Digest Write Back
func (r *RegisterRcfgType) SetCdwbn(value RegisterRcfgFieldCdwbnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldCdwbnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldCdwbnMask)
	}
}

type RegisterRcfgFieldWrapEnumType bool

const (
	RegisterRcfgFieldWrapEnumNo  RegisterRcfgFieldWrapEnumType = false
	RegisterRcfgFieldWrapEnumYes RegisterRcfgFieldWrapEnumType = true

	RegisterRcfgFieldWrapShift = 1
	RegisterRcfgFieldWrapMask  = 0x2
)

// GetWrap Region Wrap
func (r *RegisterRcfgType) GetWrap() RegisterRcfgFieldWrapEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldWrapMask) != 0
}

// SetWrap Region Wrap
func (r *RegisterRcfgType) SetWrap(value RegisterRcfgFieldWrapEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldWrapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldWrapMask)
	}
}

type RegisterRcfgFieldEomEnumType bool

const (
	RegisterRcfgFieldEomEnumNo  RegisterRcfgFieldEomEnumType = false
	RegisterRcfgFieldEomEnumYes RegisterRcfgFieldEomEnumType = true

	RegisterRcfgFieldEomShift = 2
	RegisterRcfgFieldEomMask  = 0x4
)

// GetEom End of Monitoring
func (r *RegisterRcfgType) GetEom() RegisterRcfgFieldEomEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldEomMask) != 0
}

// SetEom End of Monitoring
func (r *RegisterRcfgType) SetEom(value RegisterRcfgFieldEomEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldEomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldEomMask)
	}
}

type RegisterRcfgFieldRhienEnumType bool

const (
	RegisterRcfgFieldRhienEnumEn  RegisterRcfgFieldRhienEnumType = false
	RegisterRcfgFieldRhienEnumDis RegisterRcfgFieldRhienEnumType = true

	RegisterRcfgFieldRhienShift = 4
	RegisterRcfgFieldRhienMask  = 0x10
)

// GetRhien Region Hash Interrupt Enable
func (r *RegisterRcfgType) GetRhien() RegisterRcfgFieldRhienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldRhienMask) != 0
}

// SetRhien Region Hash Interrupt Enable
func (r *RegisterRcfgType) SetRhien(value RegisterRcfgFieldRhienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldRhienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldRhienMask)
	}
}

type RegisterRcfgFieldDmienEnumType bool

const (
	RegisterRcfgFieldDmienEnumEn  RegisterRcfgFieldDmienEnumType = false
	RegisterRcfgFieldDmienEnumDis RegisterRcfgFieldDmienEnumType = true

	RegisterRcfgFieldDmienShift = 5
	RegisterRcfgFieldDmienMask  = 0x20
)

// GetDmien Region Digest Mismatch Interrupt Enable
func (r *RegisterRcfgType) GetDmien() RegisterRcfgFieldDmienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldDmienMask) != 0
}

// SetDmien Region Digest Mismatch Interrupt Enable
func (r *RegisterRcfgType) SetDmien(value RegisterRcfgFieldDmienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldDmienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldDmienMask)
	}
}

type RegisterRcfgFieldBeienEnumType bool

const (
	RegisterRcfgFieldBeienEnumEn  RegisterRcfgFieldBeienEnumType = false
	RegisterRcfgFieldBeienEnumDis RegisterRcfgFieldBeienEnumType = true

	RegisterRcfgFieldBeienShift = 6
	RegisterRcfgFieldBeienMask  = 0x40
)

// GetBeien Region Bus Error Interrupt Enable
func (r *RegisterRcfgType) GetBeien() RegisterRcfgFieldBeienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldBeienMask) != 0
}

// SetBeien Region Bus Error Interrupt Enable
func (r *RegisterRcfgType) SetBeien(value RegisterRcfgFieldBeienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldBeienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldBeienMask)
	}
}

type RegisterRcfgFieldWcienEnumType bool

const (
	RegisterRcfgFieldWcienEnumEn  RegisterRcfgFieldWcienEnumType = false
	RegisterRcfgFieldWcienEnumDis RegisterRcfgFieldWcienEnumType = true

	RegisterRcfgFieldWcienShift = 7
	RegisterRcfgFieldWcienMask  = 0x80
)

// GetWcien Region Wrap Condition Detected Interrupt Enable
func (r *RegisterRcfgType) GetWcien() RegisterRcfgFieldWcienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldWcienMask) != 0
}

// SetWcien Region Wrap Condition Detected Interrupt Enable
func (r *RegisterRcfgType) SetWcien(value RegisterRcfgFieldWcienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldWcienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldWcienMask)
	}
}

type RegisterRcfgFieldEcienEnumType bool

const (
	RegisterRcfgFieldEcienEnumEn  RegisterRcfgFieldEcienEnumType = false
	RegisterRcfgFieldEcienEnumDis RegisterRcfgFieldEcienEnumType = true

	RegisterRcfgFieldEcienShift = 8
	RegisterRcfgFieldEcienMask  = 0x100
)

// GetEcien Region End bit Condition detected Interrupt Enable
func (r *RegisterRcfgType) GetEcien() RegisterRcfgFieldEcienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldEcienMask) != 0
}

// SetEcien Region End bit Condition detected Interrupt Enable
func (r *RegisterRcfgType) SetEcien(value RegisterRcfgFieldEcienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldEcienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldEcienMask)
	}
}

type RegisterRcfgFieldSuienEnumType bool

const (
	RegisterRcfgFieldSuienEnumEn  RegisterRcfgFieldSuienEnumType = false
	RegisterRcfgFieldSuienEnumDis RegisterRcfgFieldSuienEnumType = true

	RegisterRcfgFieldSuienShift = 9
	RegisterRcfgFieldSuienMask  = 0x200
)

// GetSuien Region Status Updated Interrupt Enable
func (r *RegisterRcfgType) GetSuien() RegisterRcfgFieldSuienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldSuienMask) != 0
}

// SetSuien Region Status Updated Interrupt Enable
func (r *RegisterRcfgType) SetSuien(value RegisterRcfgFieldSuienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldSuienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldSuienMask)
	}
}

type RegisterRcfgFieldProcdlyEnumType bool

const (
	RegisterRcfgFieldProcdlyEnumShort RegisterRcfgFieldProcdlyEnumType = false
	RegisterRcfgFieldProcdlyEnumLong  RegisterRcfgFieldProcdlyEnumType = true

	RegisterRcfgFieldProcdlyShift = 10
	RegisterRcfgFieldProcdlyMask  = 0x400
)

// GetProcdly SHA Processing Delay
func (r *RegisterRcfgType) GetProcdly() RegisterRcfgFieldProcdlyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldProcdlyMask) != 0
}

// SetProcdly SHA Processing Delay
func (r *RegisterRcfgType) SetProcdly(value RegisterRcfgFieldProcdlyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcfgFieldProcdlyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldProcdlyMask)
	}
}

const (
	RegisterRcfgFieldAlgoShift = 12
	RegisterRcfgFieldAlgoMask  = 0x7000
)

// GetAlgo SHA Algorithm
func (r *RegisterRcfgType) GetAlgo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldAlgoMask) >> RegisterRcfgFieldAlgoShift)
}

// SetAlgo SHA Algorithm
func (r *RegisterRcfgType) SetAlgo(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldAlgoMask)|(uint32(value)<<RegisterRcfgFieldAlgoShift))
}

const (
	RegisterRcfgFieldMrprotShift = 24
	RegisterRcfgFieldMrprotMask  = 0x3f000000
)

// GetMrprot Memory Region AHB Protection
func (r *RegisterRcfgType) GetMrprot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcfgFieldMrprotMask) >> RegisterRcfgFieldMrprotShift)
}

// SetMrprot Memory Region AHB Protection
func (r *RegisterRcfgType) SetMrprot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcfgFieldMrprotMask)|(uint32(value)<<RegisterRcfgFieldMrprotShift))
}

// RegisterRctrlType Region Control
type RegisterRctrlType uint32

func (r *RegisterRctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRctrlFieldTrsizeShift = 0
	RegisterRctrlFieldTrsizeMask  = 0xffff
)

// GetTrsize Transfer Size
func (r *RegisterRctrlType) GetTrsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRctrlFieldTrsizeMask) >> RegisterRctrlFieldTrsizeShift)
}

// SetTrsize Transfer Size
func (r *RegisterRctrlType) SetTrsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRctrlFieldTrsizeMask)|(uint32(value)<<RegisterRctrlFieldTrsizeShift))
}

// RegisterRnextType Region Next Address
type RegisterRnextType uint32

func (r *RegisterRnextType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRnextType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRnextType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRnextType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRnextType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
