//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package icm

import (
	"unsafe"
	"volatile"
)

var (
	Icm = (*_icm)(unsafe.Pointer(uintptr(0x42002c00)))
)

type _icm struct {
	Cfg    RegisterCfgType
	Ctrl   RegisterCtrlType
	Sr     RegisterSrType
	_      [4]byte
	Ier    RegisterIerType
	Idr    RegisterIdrType
	Imr    RegisterImrType
	Isr    RegisterIsrType
	Uasr   RegisterUasrType
	_      [12]byte
	Dscr   RegisterDscrType
	Hash   RegisterHashType
	Uihval [8]RegisterUihvalType
}

// RegisterCfgType Configuration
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

const (
	RegisterCfgFieldWbdisShift = 0
	RegisterCfgFieldWbdisMask  = 0x1
)

// GetWbdis Write Back Disable
func (r *RegisterCfgType) GetWbdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldWbdisMask) != 0
}

// SetWbdis Write Back Disable
func (r *RegisterCfgType) SetWbdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldWbdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldWbdisMask)
	}
}

const (
	RegisterCfgFieldEomdisShift = 1
	RegisterCfgFieldEomdisMask  = 0x2
)

// GetEomdis End of Monitoring Disable
func (r *RegisterCfgType) GetEomdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldEomdisMask) != 0
}

// SetEomdis End of Monitoring Disable
func (r *RegisterCfgType) SetEomdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldEomdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldEomdisMask)
	}
}

const (
	RegisterCfgFieldSlbdisShift = 2
	RegisterCfgFieldSlbdisMask  = 0x4
)

// GetSlbdis Secondary List Branching Disable
func (r *RegisterCfgType) GetSlbdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldSlbdisMask) != 0
}

// SetSlbdis Secondary List Branching Disable
func (r *RegisterCfgType) SetSlbdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldSlbdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldSlbdisMask)
	}
}

const (
	RegisterCfgFieldBbcShift = 4
	RegisterCfgFieldBbcMask  = 0xf0
)

// GetBbc Bus Burden Control
func (r *RegisterCfgType) GetBbc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldBbcMask) >> RegisterCfgFieldBbcShift)
}

// SetBbc Bus Burden Control
func (r *RegisterCfgType) SetBbc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldBbcMask)|(uint32(value)<<RegisterCfgFieldBbcShift))
}

const (
	RegisterCfgFieldAscdShift = 8
	RegisterCfgFieldAscdMask  = 0x100
)

// GetAscd Automatic Switch To Compare Digest
func (r *RegisterCfgType) GetAscd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldAscdMask) != 0
}

// SetAscd Automatic Switch To Compare Digest
func (r *RegisterCfgType) SetAscd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldAscdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldAscdMask)
	}
}

const (
	RegisterCfgFieldDualbuffShift = 9
	RegisterCfgFieldDualbuffMask  = 0x200
)

// GetDualbuff Dual Input Buffer
func (r *RegisterCfgType) GetDualbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldDualbuffMask) != 0
}

// SetDualbuff Dual Input Buffer
func (r *RegisterCfgType) SetDualbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldDualbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldDualbuffMask)
	}
}

const (
	RegisterCfgFieldUihashShift = 12
	RegisterCfgFieldUihashMask  = 0x1000
)

// GetUihash User Initial Hash Value
func (r *RegisterCfgType) GetUihash() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldUihashMask) != 0
}

// SetUihash User Initial Hash Value
func (r *RegisterCfgType) SetUihash(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldUihashMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldUihashMask)
	}
}

type RegisterCfgFieldUalgoEnumType uint8

const (
	// RegisterCfgFieldUalgoEnumSha1 SHA1 Algorithm
	RegisterCfgFieldUalgoEnumSha1 RegisterCfgFieldUalgoEnumType = 0x0

	// RegisterCfgFieldUalgoEnumSha256 SHA256 Algorithm
	RegisterCfgFieldUalgoEnumSha256 RegisterCfgFieldUalgoEnumType = 0x1

	// RegisterCfgFieldUalgoEnumSha224 SHA224 Algorithm
	RegisterCfgFieldUalgoEnumSha224 RegisterCfgFieldUalgoEnumType = 0x4

	RegisterCfgFieldUalgoShift = 13
	RegisterCfgFieldUalgoMask  = 0xe000
)

// GetUalgo User SHA Algorithm
func (r *RegisterCfgType) GetUalgo() RegisterCfgFieldUalgoEnumType {
	return RegisterCfgFieldUalgoEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldUalgoMask) >> RegisterCfgFieldUalgoShift)
}

// SetUalgo User SHA Algorithm
func (r *RegisterCfgType) SetUalgo(value RegisterCfgFieldUalgoEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldUalgoMask)|(uint32(value)<<RegisterCfgFieldUalgoShift))
}

const (
	RegisterCfgFieldHaprotShift = 16
	RegisterCfgFieldHaprotMask  = 0x3f0000
)

// GetHaprot Region Hash Area Protection
func (r *RegisterCfgType) GetHaprot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldHaprotMask) >> RegisterCfgFieldHaprotShift)
}

// SetHaprot Region Hash Area Protection
func (r *RegisterCfgType) SetHaprot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldHaprotMask)|(uint32(value)<<RegisterCfgFieldHaprotShift))
}

const (
	RegisterCfgFieldDaprotShift = 24
	RegisterCfgFieldDaprotMask  = 0x3f000000
)

// GetDaprot Region Descriptor Area Protection
func (r *RegisterCfgType) GetDaprot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldDaprotMask) >> RegisterCfgFieldDaprotShift)
}

// SetDaprot Region Descriptor Area Protection
func (r *RegisterCfgType) SetDaprot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldDaprotMask)|(uint32(value)<<RegisterCfgFieldDaprotShift))
}

// RegisterCtrlType Control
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

const (
	RegisterCtrlFieldEnableShift = 0
	RegisterCtrlFieldEnableMask  = 0x1
)

// SetEnable ICM Enable
func (r *RegisterCtrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnableMask)
	}
}

const (
	RegisterCtrlFieldDisableShift = 1
	RegisterCtrlFieldDisableMask  = 0x2
)

// SetDisable ICM Disable Register
func (r *RegisterCtrlType) SetDisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDisableMask)
	}
}

const (
	RegisterCtrlFieldSwrstShift = 2
	RegisterCtrlFieldSwrstMask  = 0x4
)

// SetSwrst Software Reset
func (r *RegisterCtrlType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSwrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSwrstMask)
	}
}

const (
	RegisterCtrlFieldRehashShift = 4
	RegisterCtrlFieldRehashMask  = 0xf0
)

// SetRehash Recompute Internal Hash
func (r *RegisterCtrlType) SetRehash(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRehashMask)|(uint32(value)<<RegisterCtrlFieldRehashShift))
}

const (
	RegisterCtrlFieldRmdisShift = 8
	RegisterCtrlFieldRmdisMask  = 0xf00
)

// SetRmdis Region Monitoring Disable
func (r *RegisterCtrlType) SetRmdis(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRmdisMask)|(uint32(value)<<RegisterCtrlFieldRmdisShift))
}

const (
	RegisterCtrlFieldRmenShift = 12
	RegisterCtrlFieldRmenMask  = 0xf000
)

// SetRmen Region Monitoring Enable
func (r *RegisterCtrlType) SetRmen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRmenMask)|(uint32(value)<<RegisterCtrlFieldRmenShift))
}

// RegisterSrType Status
type RegisterSrType uint32

func (r *RegisterSrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrFieldEnableShift = 0
	RegisterSrFieldEnableMask  = 0x1
)

// GetEnable ICM Controller Enable Register
func (r *RegisterSrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldEnableMask) != 0
}

const (
	RegisterSrFieldRawrmdisShift = 8
	RegisterSrFieldRawrmdisMask  = 0xf00
)

// GetRawrmdis RAW Region Monitoring Disabled Status
func (r *RegisterSrType) GetRawrmdis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRawrmdisMask) >> RegisterSrFieldRawrmdisShift)
}

const (
	RegisterSrFieldRmdisShift = 12
	RegisterSrFieldRmdisMask  = 0xf000
)

// GetRmdis Region Monitoring Disabled Status
func (r *RegisterSrType) GetRmdis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRmdisMask) >> RegisterSrFieldRmdisShift)
}

// RegisterIerType Interrupt Enable
type RegisterIerType uint32

func (r *RegisterIerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIerFieldRhcShift = 0
	RegisterIerFieldRhcMask  = 0xf
)

// SetRhc Region Hash Completed Interrupt Enable
func (r *RegisterIerType) SetRhc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRhcMask)|(uint32(value)<<RegisterIerFieldRhcShift))
}

const (
	RegisterIerFieldRdmShift = 4
	RegisterIerFieldRdmMask  = 0xf0
)

// SetRdm Region Digest Mismatch Interrupt Enable
func (r *RegisterIerType) SetRdm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRdmMask)|(uint32(value)<<RegisterIerFieldRdmShift))
}

const (
	RegisterIerFieldRbeShift = 8
	RegisterIerFieldRbeMask  = 0xf00
)

// SetRbe Region Bus Error Interrupt Enable
func (r *RegisterIerType) SetRbe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRbeMask)|(uint32(value)<<RegisterIerFieldRbeShift))
}

const (
	RegisterIerFieldRwcShift = 12
	RegisterIerFieldRwcMask  = 0xf000
)

// SetRwc Region Wrap Condition detected Interrupt Enable
func (r *RegisterIerType) SetRwc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRwcMask)|(uint32(value)<<RegisterIerFieldRwcShift))
}

const (
	RegisterIerFieldRecShift = 16
	RegisterIerFieldRecMask  = 0xf0000
)

// SetRec Region End bit Condition Detected Interrupt Enable
func (r *RegisterIerType) SetRec(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRecMask)|(uint32(value)<<RegisterIerFieldRecShift))
}

const (
	RegisterIerFieldRsuShift = 20
	RegisterIerFieldRsuMask  = 0xf00000
)

// SetRsu Region Status Updated Interrupt Disable
func (r *RegisterIerType) SetRsu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRsuMask)|(uint32(value)<<RegisterIerFieldRsuShift))
}

const (
	RegisterIerFieldUradShift = 24
	RegisterIerFieldUradMask  = 0x1000000
)

// SetUrad Undefined Register Access Detection Interrupt Enable
func (r *RegisterIerType) SetUrad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldUradMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldUradMask)
	}
}

// RegisterIdrType Interrupt Disable
type RegisterIdrType uint32

func (r *RegisterIdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdrFieldRhcShift = 0
	RegisterIdrFieldRhcMask  = 0xf
)

// SetRhc Region Hash Completed Interrupt Disable
func (r *RegisterIdrType) SetRhc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRhcMask)|(uint32(value)<<RegisterIdrFieldRhcShift))
}

const (
	RegisterIdrFieldRdmShift = 4
	RegisterIdrFieldRdmMask  = 0xf0
)

// SetRdm Region Digest Mismatch Interrupt Disable
func (r *RegisterIdrType) SetRdm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRdmMask)|(uint32(value)<<RegisterIdrFieldRdmShift))
}

const (
	RegisterIdrFieldRbeShift = 8
	RegisterIdrFieldRbeMask  = 0xf00
)

// SetRbe Region Bus Error Interrupt Disable
func (r *RegisterIdrType) SetRbe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRbeMask)|(uint32(value)<<RegisterIdrFieldRbeShift))
}

const (
	RegisterIdrFieldRwcShift = 12
	RegisterIdrFieldRwcMask  = 0xf000
)

// SetRwc Region Wrap Condition Detected Interrupt Disable
func (r *RegisterIdrType) SetRwc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRwcMask)|(uint32(value)<<RegisterIdrFieldRwcShift))
}

const (
	RegisterIdrFieldRecShift = 16
	RegisterIdrFieldRecMask  = 0xf0000
)

// SetRec Region End bit Condition detected Interrupt Disable
func (r *RegisterIdrType) SetRec(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRecMask)|(uint32(value)<<RegisterIdrFieldRecShift))
}

const (
	RegisterIdrFieldRsuShift = 20
	RegisterIdrFieldRsuMask  = 0xf00000
)

// SetRsu Region Status Updated Interrupt Disable
func (r *RegisterIdrType) SetRsu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRsuMask)|(uint32(value)<<RegisterIdrFieldRsuShift))
}

const (
	RegisterIdrFieldUradShift = 24
	RegisterIdrFieldUradMask  = 0x1000000
)

// SetUrad Undefined Register Access Detection Interrupt Disable
func (r *RegisterIdrType) SetUrad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldUradMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldUradMask)
	}
}

// RegisterImrType Interrupt Mask
type RegisterImrType uint32

func (r *RegisterImrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImrFieldRhcShift = 0
	RegisterImrFieldRhcMask  = 0xf
)

// GetRhc Region Hash Completed Interrupt Mask
func (r *RegisterImrType) GetRhc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRhcMask) >> RegisterImrFieldRhcShift)
}

const (
	RegisterImrFieldRdmShift = 4
	RegisterImrFieldRdmMask  = 0xf0
)

// GetRdm Region Digest Mismatch Interrupt Mask
func (r *RegisterImrType) GetRdm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRdmMask) >> RegisterImrFieldRdmShift)
}

const (
	RegisterImrFieldRbeShift = 8
	RegisterImrFieldRbeMask  = 0xf00
)

// GetRbe Region Bus Error Interrupt Mask
func (r *RegisterImrType) GetRbe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRbeMask) >> RegisterImrFieldRbeShift)
}

const (
	RegisterImrFieldRwcShift = 12
	RegisterImrFieldRwcMask  = 0xf000
)

// GetRwc Region Wrap Condition Detected Interrupt Mask
func (r *RegisterImrType) GetRwc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRwcMask) >> RegisterImrFieldRwcShift)
}

const (
	RegisterImrFieldRecShift = 16
	RegisterImrFieldRecMask  = 0xf0000
)

// GetRec Region End bit Condition Detected Interrupt Mask
func (r *RegisterImrType) GetRec() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRecMask) >> RegisterImrFieldRecShift)
}

const (
	RegisterImrFieldRsuShift = 20
	RegisterImrFieldRsuMask  = 0xf00000
)

// GetRsu Region Status Updated Interrupt Mask
func (r *RegisterImrType) GetRsu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRsuMask) >> RegisterImrFieldRsuShift)
}

const (
	RegisterImrFieldUradShift = 24
	RegisterImrFieldUradMask  = 0x1000000
)

// GetUrad Undefined Register Access Detection Interrupt Mask
func (r *RegisterImrType) GetUrad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldUradMask) != 0
}

// RegisterIsrType Interrupt Status
type RegisterIsrType uint32

func (r *RegisterIsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsrFieldRhcShift = 0
	RegisterIsrFieldRhcMask  = 0xf
)

// GetRhc Region Hash Completed
func (r *RegisterIsrType) GetRhc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRhcMask) >> RegisterIsrFieldRhcShift)
}

const (
	RegisterIsrFieldRdmShift = 4
	RegisterIsrFieldRdmMask  = 0xf0
)

// GetRdm Region Digest Mismatch
func (r *RegisterIsrType) GetRdm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRdmMask) >> RegisterIsrFieldRdmShift)
}

const (
	RegisterIsrFieldRbeShift = 8
	RegisterIsrFieldRbeMask  = 0xf00
)

// GetRbe Region Bus Error
func (r *RegisterIsrType) GetRbe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRbeMask) >> RegisterIsrFieldRbeShift)
}

const (
	RegisterIsrFieldRwcShift = 12
	RegisterIsrFieldRwcMask  = 0xf000
)

// GetRwc Region Wrap Condition Detected
func (r *RegisterIsrType) GetRwc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRwcMask) >> RegisterIsrFieldRwcShift)
}

const (
	RegisterIsrFieldRecShift = 16
	RegisterIsrFieldRecMask  = 0xf0000
)

// GetRec Region End bit Condition Detected
func (r *RegisterIsrType) GetRec() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRecMask) >> RegisterIsrFieldRecShift)
}

const (
	RegisterIsrFieldRsuShift = 20
	RegisterIsrFieldRsuMask  = 0xf00000
)

// GetRsu Region Status Updated Detected
func (r *RegisterIsrType) GetRsu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRsuMask) >> RegisterIsrFieldRsuShift)
}

const (
	RegisterIsrFieldUradShift = 24
	RegisterIsrFieldUradMask  = 0x1000000
)

// GetUrad Undefined Register Access Detection Status
func (r *RegisterIsrType) GetUrad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldUradMask) != 0
}

// RegisterUasrType Undefined Access Status
type RegisterUasrType uint32

func (r *RegisterUasrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUasrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUasrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUasrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUasrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUasrFieldUratEnumType uint8

const (
	// RegisterUasrFieldUratEnumUnspec_struct_member Unspecified structure member set to one detected when the descriptor is loaded
	RegisterUasrFieldUratEnumUnspec_struct_member RegisterUasrFieldUratEnumType = 0x0

	// RegisterUasrFieldUratEnumCfg_modified CFG modified during active monitoring
	RegisterUasrFieldUratEnumCfg_modified RegisterUasrFieldUratEnumType = 0x1

	// RegisterUasrFieldUratEnumDscr_modified DSCR modified during active monitoring
	RegisterUasrFieldUratEnumDscr_modified RegisterUasrFieldUratEnumType = 0x2

	// RegisterUasrFieldUratEnumHash_modified HASH modified during active monitoring
	RegisterUasrFieldUratEnumHash_modified RegisterUasrFieldUratEnumType = 0x3

	// RegisterUasrFieldUratEnumRead_access Write-only register read access
	RegisterUasrFieldUratEnumRead_access RegisterUasrFieldUratEnumType = 0x4

	RegisterUasrFieldUratShift = 0
	RegisterUasrFieldUratMask  = 0x7
)

// GetUrat Undefined Register Access Trace
func (r *RegisterUasrType) GetUrat() RegisterUasrFieldUratEnumType {
	return RegisterUasrFieldUratEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUasrFieldUratMask) >> RegisterUasrFieldUratShift)
}

// RegisterDscrType Region Descriptor Area Start Address
type RegisterDscrType uint32

func (r *RegisterDscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDscrFieldDasaShift = 6
	RegisterDscrFieldDasaMask  = 0xffffffc0
)

// GetDasa Descriptor Area Start Address
func (r *RegisterDscrType) GetDasa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDscrFieldDasaMask) >> RegisterDscrFieldDasaShift)
}

// SetDasa Descriptor Area Start Address
func (r *RegisterDscrType) SetDasa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDscrFieldDasaMask)|(uint32(value)<<RegisterDscrFieldDasaShift))
}

// RegisterHashType Region Hash Area Start Address
type RegisterHashType uint32

func (r *RegisterHashType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHashType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHashType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHashType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHashType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHashFieldHasaShift = 7
	RegisterHashFieldHasaMask  = 0xffffff80
)

// GetHasa Hash Area Start Address
func (r *RegisterHashType) GetHasa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHashFieldHasaMask) >> RegisterHashFieldHasaShift)
}

// SetHasa Hash Area Start Address
func (r *RegisterHashType) SetHasa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHashFieldHasaMask)|(uint32(value)<<RegisterHashFieldHasaShift))
}

// RegisterUihvalType User Initial Hash Value n
type RegisterUihvalType uint32

func (r *RegisterUihvalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUihvalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUihvalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUihvalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUihvalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUihvalFieldValShift = 0
	RegisterUihvalFieldValMask  = 0xffffffff
)

// SetVal Initial Hash Value
func (r *RegisterUihvalType) SetVal(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUihvalFieldValMask)|(uint32(value)<<RegisterUihvalFieldValShift))
}
