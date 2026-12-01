//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package dsu

import (
	"unsafe"
	"volatile"
)

var (
	Dsu = (*_dsu)(unsafe.Pointer(uintptr(0x41002000)))
)

type _dsu struct {
	Ctrl    RegisterCtrlType
	Statusa RegisterStatusaType
	Statusb RegisterStatusbType
	_       [1]byte
	Addr    RegisterAddrType
	Length  RegisterLengthType
	Data    RegisterDataType
	Dcc     [2]RegisterDccType
	Did     RegisterDidType
	Cfg     RegisterCfgType
	_       [208]byte
	Dcfg    [2]RegisterDcfgType
	_       [3848]byte
	Entry0  RegisterEntry0Type
	Entry1  RegisterEntry1Type
	End     RegisterEndType
	_       [4032]byte
	Memtype RegisterMemtypeType
	Pid4    RegisterPid4Type
	Pid5    RegisterPid5Type
	Pid6    RegisterPid6Type
	Pid7    RegisterPid7Type
	Pid0    RegisterPid0Type
	Pid1    RegisterPid1Type
	Pid2    RegisterPid2Type
	Pid3    RegisterPid3Type
	Cid0    RegisterCid0Type
	Cid1    RegisterCid1Type
	Cid2    RegisterCid2Type
	Cid3    RegisterCid3Type
}

// RegisterCtrlType Control
type RegisterCtrlType uint8

func (r *RegisterCtrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSwrstShift = 0
	RegisterCtrlFieldSwrstMask  = 0x1
)

// SetSwrst Software Reset
func (r *RegisterCtrlType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldSwrstMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldSwrstMask)
	}
}

const (
	RegisterCtrlFieldCrcShift = 2
	RegisterCtrlFieldCrcMask  = 0x4
)

// SetCrc 32-bit Cyclic Redundancy Code
func (r *RegisterCtrlType) SetCrc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldCrcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldCrcMask)
	}
}

const (
	RegisterCtrlFieldMbistShift = 3
	RegisterCtrlFieldMbistMask  = 0x8
)

// SetMbist Memory built-in self-test
func (r *RegisterCtrlType) SetMbist(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldMbistMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldMbistMask)
	}
}

const (
	RegisterCtrlFieldCeShift = 4
	RegisterCtrlFieldCeMask  = 0x10
)

// SetCe Chip-Erase
func (r *RegisterCtrlType) SetCe(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldCeMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldCeMask)
	}
}

const (
	RegisterCtrlFieldArrShift = 6
	RegisterCtrlFieldArrMask  = 0x40
)

// SetArr Auxiliary Row Read
func (r *RegisterCtrlType) SetArr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldArrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldArrMask)
	}
}

const (
	RegisterCtrlFieldSmsaShift = 7
	RegisterCtrlFieldSmsaMask  = 0x80
)

// SetSmsa Start Memory Stream Access
func (r *RegisterCtrlType) SetSmsa(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldSmsaMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldSmsaMask)
	}
}

// RegisterStatusaType Status A
type RegisterStatusaType uint8

func (r *RegisterStatusaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatusaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStatusaType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStatusaType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStatusaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusaFieldDoneShift = 0
	RegisterStatusaFieldDoneMask  = 0x1
)

// GetDone Done
func (r *RegisterStatusaType) GetDone() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusaFieldDoneMask) != 0
}

// SetDone Done
func (r *RegisterStatusaType) SetDone(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterStatusaFieldDoneMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterStatusaFieldDoneMask)
	}
}

const (
	RegisterStatusaFieldCrstextShift = 1
	RegisterStatusaFieldCrstextMask  = 0x2
)

// GetCrstext CPU Reset Phase Extension
func (r *RegisterStatusaType) GetCrstext() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusaFieldCrstextMask) != 0
}

// SetCrstext CPU Reset Phase Extension
func (r *RegisterStatusaType) SetCrstext(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterStatusaFieldCrstextMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterStatusaFieldCrstextMask)
	}
}

const (
	RegisterStatusaFieldBerrShift = 2
	RegisterStatusaFieldBerrMask  = 0x4
)

// GetBerr Bus Error
func (r *RegisterStatusaType) GetBerr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusaFieldBerrMask) != 0
}

// SetBerr Bus Error
func (r *RegisterStatusaType) SetBerr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterStatusaFieldBerrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterStatusaFieldBerrMask)
	}
}

const (
	RegisterStatusaFieldFailShift = 3
	RegisterStatusaFieldFailMask  = 0x8
)

// GetFail Failure
func (r *RegisterStatusaType) GetFail() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusaFieldFailMask) != 0
}

// SetFail Failure
func (r *RegisterStatusaType) SetFail(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterStatusaFieldFailMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterStatusaFieldFailMask)
	}
}

const (
	RegisterStatusaFieldPerrShift = 4
	RegisterStatusaFieldPerrMask  = 0x10
)

// GetPerr Protection Error
func (r *RegisterStatusaType) GetPerr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusaFieldPerrMask) != 0
}

// SetPerr Protection Error
func (r *RegisterStatusaType) SetPerr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterStatusaFieldPerrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterStatusaFieldPerrMask)
	}
}

// RegisterStatusbType Status B
type RegisterStatusbType uint8

func (r *RegisterStatusbType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatusbType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStatusbType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStatusbType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStatusbType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusbFieldProtShift = 0
	RegisterStatusbFieldProtMask  = 0x1
)

// GetProt Protected
func (r *RegisterStatusbType) GetProt() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldProtMask) != 0
}

const (
	RegisterStatusbFieldDbgpresShift = 1
	RegisterStatusbFieldDbgpresMask  = 0x2
)

// GetDbgpres Debugger Present
func (r *RegisterStatusbType) GetDbgpres() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldDbgpresMask) != 0
}

const (
	RegisterStatusbFieldDccd0Shift = 2
	RegisterStatusbFieldDccd0Mask  = 0x4
)

// GetDccd0 Debug Communication Channel 0 Dirty
func (r *RegisterStatusbType) GetDccd0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldDccd0Mask) != 0
}

const (
	RegisterStatusbFieldDccd1Shift = 3
	RegisterStatusbFieldDccd1Mask  = 0x8
)

// GetDccd1 Debug Communication Channel 1 Dirty
func (r *RegisterStatusbType) GetDccd1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldDccd1Mask) != 0
}

const (
	RegisterStatusbFieldHpeShift = 4
	RegisterStatusbFieldHpeMask  = 0x10
)

// GetHpe Hot-Plugging Enable
func (r *RegisterStatusbType) GetHpe() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldHpeMask) != 0
}

const (
	RegisterStatusbFieldCelckShift = 5
	RegisterStatusbFieldCelckMask  = 0x20
)

// GetCelck Chip Erase Locked
func (r *RegisterStatusbType) GetCelck() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldCelckMask) != 0
}

const (
	RegisterStatusbFieldTdccd0Shift = 6
	RegisterStatusbFieldTdccd0Mask  = 0x40
)

// GetTdccd0 Test Debug Communication Channel 0 Dirty
func (r *RegisterStatusbType) GetTdccd0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldTdccd0Mask) != 0
}

const (
	RegisterStatusbFieldTdccd1Shift = 7
	RegisterStatusbFieldTdccd1Mask  = 0x80
)

// GetTdccd1 Test Debug Communication Channel 1 Dirty
func (r *RegisterStatusbType) GetTdccd1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusbFieldTdccd1Mask) != 0
}

// RegisterAddrType Address
type RegisterAddrType uint32

func (r *RegisterAddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrFieldAmodShift = 0
	RegisterAddrFieldAmodMask  = 0x3
)

// GetAmod Access Mode
func (r *RegisterAddrType) GetAmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAmodMask) >> RegisterAddrFieldAmodShift)
}

// SetAmod Access Mode
func (r *RegisterAddrType) SetAmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAmodMask)|(uint32(value)<<RegisterAddrFieldAmodShift))
}

const (
	RegisterAddrFieldAddrShift = 2
	RegisterAddrFieldAddrMask  = 0xfffffffc
)

// GetAddr Address
func (r *RegisterAddrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAddrMask) >> RegisterAddrFieldAddrShift)
}

// SetAddr Address
func (r *RegisterAddrType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAddrMask)|(uint32(value)<<RegisterAddrFieldAddrShift))
}

// RegisterLengthType Length
type RegisterLengthType uint32

func (r *RegisterLengthType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLengthType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLengthType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLengthType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLengthType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLengthFieldLengthShift = 2
	RegisterLengthFieldLengthMask  = 0xfffffffc
)

// GetLength Length
func (r *RegisterLengthType) GetLength() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLengthFieldLengthMask) >> RegisterLengthFieldLengthShift)
}

// SetLength Length
func (r *RegisterLengthType) SetLength(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLengthFieldLengthMask)|(uint32(value)<<RegisterLengthFieldLengthShift))
}

// RegisterDataType Data
type RegisterDataType uint32

func (r *RegisterDataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDataFieldDataShift = 0
	RegisterDataFieldDataMask  = 0xffffffff
)

// GetData Data
func (r *RegisterDataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldDataMask) >> RegisterDataFieldDataShift)
}

// SetData Data
func (r *RegisterDataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldDataMask)|(uint32(value)<<RegisterDataFieldDataShift))
}

// RegisterDccType Debug Communication Channel n
type RegisterDccType uint32

func (r *RegisterDccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDccFieldDataShift = 0
	RegisterDccFieldDataMask  = 0xffffffff
)

// GetData Data
func (r *RegisterDccType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDccFieldDataMask) >> RegisterDccFieldDataShift)
}

// SetData Data
func (r *RegisterDccType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDccFieldDataMask)|(uint32(value)<<RegisterDccFieldDataShift))
}

// RegisterDidType Device Identification
type RegisterDidType uint32

func (r *RegisterDidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDidFieldDevselShift = 0
	RegisterDidFieldDevselMask  = 0xff
)

// GetDevsel Device Select
func (r *RegisterDidType) GetDevsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDidFieldDevselMask) >> RegisterDidFieldDevselShift)
}

const (
	RegisterDidFieldRevisionShift = 8
	RegisterDidFieldRevisionMask  = 0xf00
)

// GetRevision Revision Number
func (r *RegisterDidType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDidFieldRevisionMask) >> RegisterDidFieldRevisionShift)
}

const (
	RegisterDidFieldDieShift = 12
	RegisterDidFieldDieMask  = 0xf000
)

// GetDie Die Number
func (r *RegisterDidType) GetDie() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDidFieldDieMask) >> RegisterDidFieldDieShift)
}

type RegisterDidFieldSeriesEnumType uint8

const (
	// RegisterDidFieldSeriesEnumV_0 Cortex-M0+ processor, basic feature set
	RegisterDidFieldSeriesEnumV_0 RegisterDidFieldSeriesEnumType = 0x0

	// RegisterDidFieldSeriesEnumV_1 Cortex-M0+ processor, USB
	RegisterDidFieldSeriesEnumV_1 RegisterDidFieldSeriesEnumType = 0x1

	RegisterDidFieldSeriesShift = 16
	RegisterDidFieldSeriesMask  = 0x3f0000
)

// GetSeries Series
func (r *RegisterDidType) GetSeries() RegisterDidFieldSeriesEnumType {
	return RegisterDidFieldSeriesEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDidFieldSeriesMask) >> RegisterDidFieldSeriesShift)
}

type RegisterDidFieldFamilyEnumType uint8

const (
	// RegisterDidFieldFamilyEnumV_0 General purpose microcontroller
	RegisterDidFieldFamilyEnumV_0 RegisterDidFieldFamilyEnumType = 0x0

	// RegisterDidFieldFamilyEnumV_1 PicoPower
	RegisterDidFieldFamilyEnumV_1 RegisterDidFieldFamilyEnumType = 0x1

	RegisterDidFieldFamilyShift = 23
	RegisterDidFieldFamilyMask  = 0xf800000
)

// GetFamily Family
func (r *RegisterDidType) GetFamily() RegisterDidFieldFamilyEnumType {
	return RegisterDidFieldFamilyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDidFieldFamilyMask) >> RegisterDidFieldFamilyShift)
}

type RegisterDidFieldProcessorEnumType uint8

const (
	// RegisterDidFieldProcessorEnumCm0p Cortex-M0+
	RegisterDidFieldProcessorEnumCm0p RegisterDidFieldProcessorEnumType = 0x1

	// RegisterDidFieldProcessorEnumCm23 Cortex-M23
	RegisterDidFieldProcessorEnumCm23 RegisterDidFieldProcessorEnumType = 0x2

	// RegisterDidFieldProcessorEnumCm3 Cortex-M3
	RegisterDidFieldProcessorEnumCm3 RegisterDidFieldProcessorEnumType = 0x3

	// RegisterDidFieldProcessorEnumCm4 Cortex-M4
	RegisterDidFieldProcessorEnumCm4 RegisterDidFieldProcessorEnumType = 0x5

	// RegisterDidFieldProcessorEnumCm4f Cortex-M4 with FPU
	RegisterDidFieldProcessorEnumCm4f RegisterDidFieldProcessorEnumType = 0x6

	// RegisterDidFieldProcessorEnumCm33 Cortex-M33
	RegisterDidFieldProcessorEnumCm33 RegisterDidFieldProcessorEnumType = 0x7

	RegisterDidFieldProcessorShift = 28
	RegisterDidFieldProcessorMask  = 0xf0000000
)

// GetProcessor Processor
func (r *RegisterDidType) GetProcessor() RegisterDidFieldProcessorEnumType {
	return RegisterDidFieldProcessorEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDidFieldProcessorMask) >> RegisterDidFieldProcessorShift)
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
	RegisterCfgFieldLqosShift = 0
	RegisterCfgFieldLqosMask  = 0x3
)

// GetLqos Latency Quality Of Service
func (r *RegisterCfgType) GetLqos() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldLqosMask) >> RegisterCfgFieldLqosShift)
}

// SetLqos Latency Quality Of Service
func (r *RegisterCfgType) SetLqos(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldLqosMask)|(uint32(value)<<RegisterCfgFieldLqosShift))
}

type RegisterCfgFieldDccdmalevelEnumType uint8

const (
	// RegisterCfgFieldDccdmalevelEnumEmpty Trigger rises when DCC is empty
	RegisterCfgFieldDccdmalevelEnumEmpty RegisterCfgFieldDccdmalevelEnumType = 0x0

	// RegisterCfgFieldDccdmalevelEnumFull Trigger rises when DCC is full
	RegisterCfgFieldDccdmalevelEnumFull RegisterCfgFieldDccdmalevelEnumType = 0x1

	RegisterCfgFieldDccdmalevelShift = 2
	RegisterCfgFieldDccdmalevelMask  = 0xc
)

// GetDccdmalevel DMA Trigger Level
func (r *RegisterCfgType) GetDccdmalevel() RegisterCfgFieldDccdmalevelEnumType {
	return RegisterCfgFieldDccdmalevelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldDccdmalevelMask) >> RegisterCfgFieldDccdmalevelShift)
}

// SetDccdmalevel DMA Trigger Level
func (r *RegisterCfgType) SetDccdmalevel(value RegisterCfgFieldDccdmalevelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldDccdmalevelMask)|(uint32(value)<<RegisterCfgFieldDccdmalevelShift))
}

const (
	RegisterCfgFieldEtbramenShift = 4
	RegisterCfgFieldEtbramenMask  = 0x10
)

// GetEtbramen Trace Control
func (r *RegisterCfgType) GetEtbramen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldEtbramenMask) != 0
}

// SetEtbramen Trace Control
func (r *RegisterCfgType) SetEtbramen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldEtbramenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldEtbramenMask)
	}
}

// RegisterDcfgType Device Configuration
type RegisterDcfgType uint32

func (r *RegisterDcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcfgFieldDcfgShift = 0
	RegisterDcfgFieldDcfgMask  = 0xffffffff
)

// GetDcfg Device Configuration
func (r *RegisterDcfgType) GetDcfg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldDcfgMask) >> RegisterDcfgFieldDcfgShift)
}

// SetDcfg Device Configuration
func (r *RegisterDcfgType) SetDcfg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldDcfgMask)|(uint32(value)<<RegisterDcfgFieldDcfgShift))
}

// RegisterEntry0Type CoreSight ROM Table Entry 0
type RegisterEntry0Type uint32

func (r *RegisterEntry0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEntry0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEntry0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEntry0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEntry0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEntry0FieldEpresShift = 0
	RegisterEntry0FieldEpresMask  = 0x1
)

// GetEpres Entry Present
func (r *RegisterEntry0Type) GetEpres() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEntry0FieldEpresMask) != 0
}

const (
	RegisterEntry0FieldFmtShift = 1
	RegisterEntry0FieldFmtMask  = 0x2
)

// GetFmt Format
func (r *RegisterEntry0Type) GetFmt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEntry0FieldFmtMask) != 0
}

const (
	RegisterEntry0FieldAddoffShift = 12
	RegisterEntry0FieldAddoffMask  = 0xfffff000
)

// GetAddoff Address Offset
func (r *RegisterEntry0Type) GetAddoff() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEntry0FieldAddoffMask) >> RegisterEntry0FieldAddoffShift)
}

// RegisterEntry1Type CoreSight ROM Table Entry 1
type RegisterEntry1Type uint32

func (r *RegisterEntry1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEntry1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEntry1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEntry1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEntry1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterEndType CoreSight ROM Table End
type RegisterEndType uint32

func (r *RegisterEndType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndFieldEndShift = 0
	RegisterEndFieldEndMask  = 0xffffffff
)

// GetEnd End Marker
func (r *RegisterEndType) GetEnd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEndFieldEndMask) >> RegisterEndFieldEndShift)
}

// RegisterMemtypeType CoreSight ROM Table Memory Type
type RegisterMemtypeType uint32

func (r *RegisterMemtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMemtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMemtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMemtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMemtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMemtypeFieldSmempShift = 0
	RegisterMemtypeFieldSmempMask  = 0x1
)

// GetSmemp System Memory Present
func (r *RegisterMemtypeType) GetSmemp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemtypeFieldSmempMask) != 0
}

// RegisterPid4Type Peripheral Identification 4
type RegisterPid4Type uint32

func (r *RegisterPid4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPid4FieldJepccShift = 0
	RegisterPid4FieldJepccMask  = 0xf
)

// GetJepcc JEP-106 Continuation Code
func (r *RegisterPid4Type) GetJepcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPid4FieldJepccMask) >> RegisterPid4FieldJepccShift)
}

const (
	RegisterPid4FieldFkbcShift = 4
	RegisterPid4FieldFkbcMask  = 0xf0
)

// GetFkbc 4KB count
func (r *RegisterPid4Type) GetFkbc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPid4FieldFkbcMask) >> RegisterPid4FieldFkbcShift)
}

// RegisterPid5Type Peripheral Identification 5
type RegisterPid5Type uint32

func (r *RegisterPid5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid6Type Peripheral Identification 6
type RegisterPid6Type uint32

func (r *RegisterPid6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid7Type Peripheral Identification 7
type RegisterPid7Type uint32

func (r *RegisterPid7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid0Type Peripheral Identification 0
type RegisterPid0Type uint32

func (r *RegisterPid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPid0FieldPartnblShift = 0
	RegisterPid0FieldPartnblMask  = 0xff
)

// GetPartnbl Part Number Low
func (r *RegisterPid0Type) GetPartnbl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPid0FieldPartnblMask) >> RegisterPid0FieldPartnblShift)
}

// RegisterPid1Type Peripheral Identification 1
type RegisterPid1Type uint32

func (r *RegisterPid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPid1FieldPartnbhShift = 0
	RegisterPid1FieldPartnbhMask  = 0xf
)

// GetPartnbh Part Number High
func (r *RegisterPid1Type) GetPartnbh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPid1FieldPartnbhMask) >> RegisterPid1FieldPartnbhShift)
}

const (
	RegisterPid1FieldJepidclShift = 4
	RegisterPid1FieldJepidclMask  = 0xf0
)

// GetJepidcl Low part of the JEP-106 Identity Code
func (r *RegisterPid1Type) GetJepidcl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPid1FieldJepidclMask) >> RegisterPid1FieldJepidclShift)
}

// RegisterPid2Type Peripheral Identification 2
type RegisterPid2Type uint32

func (r *RegisterPid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPid2FieldJepidchShift = 0
	RegisterPid2FieldJepidchMask  = 0x7
)

// GetJepidch JEP-106 Identity Code High
func (r *RegisterPid2Type) GetJepidch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPid2FieldJepidchMask) >> RegisterPid2FieldJepidchShift)
}

const (
	RegisterPid2FieldJepuShift = 3
	RegisterPid2FieldJepuMask  = 0x8
)

// GetJepu JEP-106 Identity Code is used
func (r *RegisterPid2Type) GetJepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPid2FieldJepuMask) != 0
}

const (
	RegisterPid2FieldRevisionShift = 4
	RegisterPid2FieldRevisionMask  = 0xf0
)

// GetRevision Revision Number
func (r *RegisterPid2Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPid2FieldRevisionMask) >> RegisterPid2FieldRevisionShift)
}

// RegisterPid3Type Peripheral Identification 3
type RegisterPid3Type uint32

func (r *RegisterPid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPid3FieldCusmodShift = 0
	RegisterPid3FieldCusmodMask  = 0xf
)

// GetCusmod ARM CUSMOD
func (r *RegisterPid3Type) GetCusmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPid3FieldCusmodMask) >> RegisterPid3FieldCusmodShift)
}

const (
	RegisterPid3FieldRevandShift = 4
	RegisterPid3FieldRevandMask  = 0xf0
)

// GetRevand Revision Number
func (r *RegisterPid3Type) GetRevand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPid3FieldRevandMask) >> RegisterPid3FieldRevandShift)
}

// RegisterCid0Type Component Identification 0
type RegisterCid0Type uint32

func (r *RegisterCid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCid0FieldPreambleb0Shift = 0
	RegisterCid0FieldPreambleb0Mask  = 0xff
)

// GetPreambleb0 Preamble Byte 0
func (r *RegisterCid0Type) GetPreambleb0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCid0FieldPreambleb0Mask) >> RegisterCid0FieldPreambleb0Shift)
}

// RegisterCid1Type Component Identification 1
type RegisterCid1Type uint32

func (r *RegisterCid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCid1FieldPreambleShift = 0
	RegisterCid1FieldPreambleMask  = 0xf
)

// GetPreamble Preamble
func (r *RegisterCid1Type) GetPreamble() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCid1FieldPreambleMask) >> RegisterCid1FieldPreambleShift)
}

const (
	RegisterCid1FieldCclassShift = 4
	RegisterCid1FieldCclassMask  = 0xf0
)

// GetCclass Component Class
func (r *RegisterCid1Type) GetCclass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCid1FieldCclassMask) >> RegisterCid1FieldCclassShift)
}

// RegisterCid2Type Component Identification 2
type RegisterCid2Type uint32

func (r *RegisterCid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCid2FieldPreambleb2Shift = 0
	RegisterCid2FieldPreambleb2Mask  = 0xff
)

// GetPreambleb2 Preamble Byte 2
func (r *RegisterCid2Type) GetPreambleb2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCid2FieldPreambleb2Mask) >> RegisterCid2FieldPreambleb2Shift)
}

// RegisterCid3Type Component Identification 3
type RegisterCid3Type uint32

func (r *RegisterCid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCid3FieldPreambleb3Shift = 0
	RegisterCid3FieldPreambleb3Mask  = 0xff
)

// GetPreambleb3 Preamble Byte 3
func (r *RegisterCid3Type) GetPreambleb3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCid3FieldPreambleb3Mask) >> RegisterCid3FieldPreambleb3Shift)
}
