//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package can

import (
	"unsafe"
	"volatile"
)

var (
	Can0 = (*_can)(unsafe.Pointer(uintptr(0x42000000)))
	Can1 = (*_can)(unsafe.Pointer(uintptr(0x42000400)))

	Instances = [2]*_can{
		Can0,
		Can1,
	}
)

type _can struct {
	Crel   RegisterCrelType
	Endn   RegisterEndnType
	Mrcfg  RegisterMrcfgType
	Dbtp   RegisterDbtpType
	Test   RegisterTestType
	Rwd    RegisterRwdType
	Cccr   RegisterCccrType
	Nbtp   RegisterNbtpType
	Tscc   RegisterTsccType
	Tscv   RegisterTscvType
	Tocc   RegisterToccType
	Tocv   RegisterTocvType
	_      [16]byte
	Ecr    RegisterEcrType
	Psr    RegisterPsrType
	Tdcr   RegisterTdcrType
	_      [4]byte
	Ir     RegisterIrType
	Ie     RegisterIeType
	Ils    RegisterIlsType
	Ile    RegisterIleType
	_      [32]byte
	Gfc    RegisterGfcType
	Sidfc  RegisterSidfcType
	Xidfc  RegisterXidfcType
	_      [4]byte
	Xidam  RegisterXidamType
	Hpms   RegisterHpmsType
	Ndat1  RegisterNdat1Type
	Ndat2  RegisterNdat2Type
	Rxf0c  RegisterRxf0cType
	Rxf0s  RegisterRxf0sType
	Rxf0a  RegisterRxf0aType
	Rxbc   RegisterRxbcType
	Rxf1c  RegisterRxf1cType
	Rxf1s  RegisterRxf1sType
	Rxf1a  RegisterRxf1aType
	Rxesc  RegisterRxescType
	Txbc   RegisterTxbcType
	Txfqs  RegisterTxfqsType
	Txesc  RegisterTxescType
	Txbrp  RegisterTxbrpType
	Txbar  RegisterTxbarType
	Txbcr  RegisterTxbcrType
	Txbto  RegisterTxbtoType
	Txbcf  RegisterTxbcfType
	Txbtie RegisterTxbtieType
	Txbcie RegisterTxbcieType
	_      [8]byte
	Txefc  RegisterTxefcType
	Txefs  RegisterTxefsType
	Txefa  RegisterTxefaType
}

// RegisterCrelType Core Release
type RegisterCrelType uint32

func (r *RegisterCrelType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrelType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrelType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrelType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrelType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrelFieldSubstepShift = 20
	RegisterCrelFieldSubstepMask  = 0xf00000
)

// GetSubstep Sub-step of Core Release
func (r *RegisterCrelType) GetSubstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrelFieldSubstepMask) >> RegisterCrelFieldSubstepShift)
}

const (
	RegisterCrelFieldStepShift = 24
	RegisterCrelFieldStepMask  = 0xf000000
)

// GetStep Step of Core Release
func (r *RegisterCrelType) GetStep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrelFieldStepMask) >> RegisterCrelFieldStepShift)
}

const (
	RegisterCrelFieldRelShift = 28
	RegisterCrelFieldRelMask  = 0xf0000000
)

// GetRel Core Release
func (r *RegisterCrelType) GetRel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrelFieldRelMask) >> RegisterCrelFieldRelShift)
}

// RegisterEndnType Endian
type RegisterEndnType uint32

func (r *RegisterEndnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndnFieldEtvShift = 0
	RegisterEndnFieldEtvMask  = 0xffffffff
)

// GetEtv Endianness Test Value
func (r *RegisterEndnType) GetEtv() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEndnFieldEtvMask) >> RegisterEndnFieldEtvShift)
}

// RegisterMrcfgType Message RAM Configuration
type RegisterMrcfgType uint32

func (r *RegisterMrcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMrcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMrcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMrcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMrcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMrcfgFieldQosEnumType uint8

const (
	// RegisterMrcfgFieldQosEnumDisable Background (no sensitive operation)
	RegisterMrcfgFieldQosEnumDisable RegisterMrcfgFieldQosEnumType = 0x0

	// RegisterMrcfgFieldQosEnumLow Sensitive Bandwidth
	RegisterMrcfgFieldQosEnumLow RegisterMrcfgFieldQosEnumType = 0x1

	// RegisterMrcfgFieldQosEnumMedium Sensitive Latency
	RegisterMrcfgFieldQosEnumMedium RegisterMrcfgFieldQosEnumType = 0x2

	// RegisterMrcfgFieldQosEnumHigh Critical Latency
	RegisterMrcfgFieldQosEnumHigh RegisterMrcfgFieldQosEnumType = 0x3

	RegisterMrcfgFieldQosShift = 0
	RegisterMrcfgFieldQosMask  = 0x3
)

// GetQos Quality of Service
func (r *RegisterMrcfgType) GetQos() RegisterMrcfgFieldQosEnumType {
	return RegisterMrcfgFieldQosEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMrcfgFieldQosMask) >> RegisterMrcfgFieldQosShift)
}

// SetQos Quality of Service
func (r *RegisterMrcfgType) SetQos(value RegisterMrcfgFieldQosEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMrcfgFieldQosMask)|(uint32(value)<<RegisterMrcfgFieldQosShift))
}

// RegisterDbtpType Fast Bit Timing and Prescaler
type RegisterDbtpType uint32

func (r *RegisterDbtpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbtpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbtpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbtpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbtpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbtpFieldDsjwShift = 0
	RegisterDbtpFieldDsjwMask  = 0xf
)

// GetDsjw Data (Re)Synchronization Jump Width
func (r *RegisterDbtpType) GetDsjw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbtpFieldDsjwMask) >> RegisterDbtpFieldDsjwShift)
}

// SetDsjw Data (Re)Synchronization Jump Width
func (r *RegisterDbtpType) SetDsjw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbtpFieldDsjwMask)|(uint32(value)<<RegisterDbtpFieldDsjwShift))
}

const (
	RegisterDbtpFieldDtseg2Shift = 4
	RegisterDbtpFieldDtseg2Mask  = 0xf0
)

// GetDtseg2 Data time segment after sample point
func (r *RegisterDbtpType) GetDtseg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbtpFieldDtseg2Mask) >> RegisterDbtpFieldDtseg2Shift)
}

// SetDtseg2 Data time segment after sample point
func (r *RegisterDbtpType) SetDtseg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbtpFieldDtseg2Mask)|(uint32(value)<<RegisterDbtpFieldDtseg2Shift))
}

const (
	RegisterDbtpFieldDtseg1Shift = 8
	RegisterDbtpFieldDtseg1Mask  = 0x1f00
)

// GetDtseg1 Data time segment before sample point
func (r *RegisterDbtpType) GetDtseg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbtpFieldDtseg1Mask) >> RegisterDbtpFieldDtseg1Shift)
}

// SetDtseg1 Data time segment before sample point
func (r *RegisterDbtpType) SetDtseg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbtpFieldDtseg1Mask)|(uint32(value)<<RegisterDbtpFieldDtseg1Shift))
}

const (
	RegisterDbtpFieldDbrpShift = 16
	RegisterDbtpFieldDbrpMask  = 0x1f0000
)

// GetDbrp Data Baud Rate Prescaler
func (r *RegisterDbtpType) GetDbrp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbtpFieldDbrpMask) >> RegisterDbtpFieldDbrpShift)
}

// SetDbrp Data Baud Rate Prescaler
func (r *RegisterDbtpType) SetDbrp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbtpFieldDbrpMask)|(uint32(value)<<RegisterDbtpFieldDbrpShift))
}

const (
	RegisterDbtpFieldTdcShift = 23
	RegisterDbtpFieldTdcMask  = 0x800000
)

// GetTdc Tranceiver Delay Compensation
func (r *RegisterDbtpType) GetTdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbtpFieldTdcMask) != 0
}

// SetTdc Tranceiver Delay Compensation
func (r *RegisterDbtpType) SetTdc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbtpFieldTdcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbtpFieldTdcMask)
	}
}

// RegisterTestType Test
type RegisterTestType uint32

func (r *RegisterTestType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTestType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTestType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTestType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTestType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTestFieldLbckShift = 4
	RegisterTestFieldLbckMask  = 0x10
)

// GetLbck Loop Back Mode
func (r *RegisterTestType) GetLbck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldLbckMask) != 0
}

// SetLbck Loop Back Mode
func (r *RegisterTestType) SetLbck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestFieldLbckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestFieldLbckMask)
	}
}

type RegisterTestFieldTxEnumType uint8

const (
	// RegisterTestFieldTxEnumCore TX controlled by CAN core
	RegisterTestFieldTxEnumCore RegisterTestFieldTxEnumType = 0x0

	// RegisterTestFieldTxEnumSample TX monitoring sample point
	RegisterTestFieldTxEnumSample RegisterTestFieldTxEnumType = 0x1

	// RegisterTestFieldTxEnumDominant Dominant (0) level at pin CAN_TX
	RegisterTestFieldTxEnumDominant RegisterTestFieldTxEnumType = 0x2

	// RegisterTestFieldTxEnumRecessive Recessive (1) level at pin CAN_TX
	RegisterTestFieldTxEnumRecessive RegisterTestFieldTxEnumType = 0x3

	RegisterTestFieldTxShift = 5
	RegisterTestFieldTxMask  = 0x60
)

// GetTx Control of Transmit Pin
func (r *RegisterTestType) GetTx() RegisterTestFieldTxEnumType {
	return RegisterTestFieldTxEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldTxMask) >> RegisterTestFieldTxShift)
}

// SetTx Control of Transmit Pin
func (r *RegisterTestType) SetTx(value RegisterTestFieldTxEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTestFieldTxMask)|(uint32(value)<<RegisterTestFieldTxShift))
}

const (
	RegisterTestFieldRxShift = 7
	RegisterTestFieldRxMask  = 0x80
)

// GetRx Receive Pin
func (r *RegisterTestType) GetRx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldRxMask) != 0
}

// SetRx Receive Pin
func (r *RegisterTestType) SetRx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestFieldRxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestFieldRxMask)
	}
}

// RegisterRwdType RAM Watchdog
type RegisterRwdType uint32

func (r *RegisterRwdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRwdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRwdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRwdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRwdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRwdFieldWdcShift = 0
	RegisterRwdFieldWdcMask  = 0xff
)

// GetWdc Watchdog Configuration
func (r *RegisterRwdType) GetWdc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwdFieldWdcMask) >> RegisterRwdFieldWdcShift)
}

// SetWdc Watchdog Configuration
func (r *RegisterRwdType) SetWdc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwdFieldWdcMask)|(uint32(value)<<RegisterRwdFieldWdcShift))
}

const (
	RegisterRwdFieldWdvShift = 8
	RegisterRwdFieldWdvMask  = 0xff00
)

// GetWdv Watchdog Value
func (r *RegisterRwdType) GetWdv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwdFieldWdvMask) >> RegisterRwdFieldWdvShift)
}

// SetWdv Watchdog Value
func (r *RegisterRwdType) SetWdv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwdFieldWdvMask)|(uint32(value)<<RegisterRwdFieldWdvShift))
}

// RegisterCccrType CC Control
type RegisterCccrType uint32

func (r *RegisterCccrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCccrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCccrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCccrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCccrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCccrFieldInitShift = 0
	RegisterCccrFieldInitMask  = 0x1
)

// GetInit Initialization
func (r *RegisterCccrType) GetInit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldInitMask) != 0
}

// SetInit Initialization
func (r *RegisterCccrType) SetInit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldInitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldInitMask)
	}
}

const (
	RegisterCccrFieldCceShift = 1
	RegisterCccrFieldCceMask  = 0x2
)

// GetCce Configuration Change Enable
func (r *RegisterCccrType) GetCce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldCceMask) != 0
}

// SetCce Configuration Change Enable
func (r *RegisterCccrType) SetCce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldCceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldCceMask)
	}
}

const (
	RegisterCccrFieldAsmShift = 2
	RegisterCccrFieldAsmMask  = 0x4
)

// GetAsm ASM Restricted Operation Mode
func (r *RegisterCccrType) GetAsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldAsmMask) != 0
}

// SetAsm ASM Restricted Operation Mode
func (r *RegisterCccrType) SetAsm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldAsmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldAsmMask)
	}
}

const (
	RegisterCccrFieldCsaShift = 3
	RegisterCccrFieldCsaMask  = 0x8
)

// GetCsa Clock Stop Acknowledge
func (r *RegisterCccrType) GetCsa() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldCsaMask) != 0
}

// SetCsa Clock Stop Acknowledge
func (r *RegisterCccrType) SetCsa(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldCsaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldCsaMask)
	}
}

const (
	RegisterCccrFieldCsrShift = 4
	RegisterCccrFieldCsrMask  = 0x10
)

// GetCsr Clock Stop Request
func (r *RegisterCccrType) GetCsr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldCsrMask) != 0
}

// SetCsr Clock Stop Request
func (r *RegisterCccrType) SetCsr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldCsrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldCsrMask)
	}
}

const (
	RegisterCccrFieldMonShift = 5
	RegisterCccrFieldMonMask  = 0x20
)

// GetMon Bus Monitoring Mode
func (r *RegisterCccrType) GetMon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldMonMask) != 0
}

// SetMon Bus Monitoring Mode
func (r *RegisterCccrType) SetMon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldMonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldMonMask)
	}
}

const (
	RegisterCccrFieldDarShift = 6
	RegisterCccrFieldDarMask  = 0x40
)

// GetDar Disable Automatic Retransmission
func (r *RegisterCccrType) GetDar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldDarMask) != 0
}

// SetDar Disable Automatic Retransmission
func (r *RegisterCccrType) SetDar(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldDarMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldDarMask)
	}
}

const (
	RegisterCccrFieldTestShift = 7
	RegisterCccrFieldTestMask  = 0x80
)

// GetTest Test Mode Enable
func (r *RegisterCccrType) GetTest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldTestMask) != 0
}

// SetTest Test Mode Enable
func (r *RegisterCccrType) SetTest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldTestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldTestMask)
	}
}

const (
	RegisterCccrFieldFdoeShift = 8
	RegisterCccrFieldFdoeMask  = 0x100
)

// GetFdoe FD Operation Enable
func (r *RegisterCccrType) GetFdoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldFdoeMask) != 0
}

// SetFdoe FD Operation Enable
func (r *RegisterCccrType) SetFdoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldFdoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldFdoeMask)
	}
}

const (
	RegisterCccrFieldBrseShift = 9
	RegisterCccrFieldBrseMask  = 0x200
)

// GetBrse Bit Rate Switch Enable
func (r *RegisterCccrType) GetBrse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldBrseMask) != 0
}

// SetBrse Bit Rate Switch Enable
func (r *RegisterCccrType) SetBrse(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldBrseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldBrseMask)
	}
}

const (
	RegisterCccrFieldPxhdShift = 12
	RegisterCccrFieldPxhdMask  = 0x1000
)

// GetPxhd Protocol Exception Handling Disable
func (r *RegisterCccrType) GetPxhd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldPxhdMask) != 0
}

// SetPxhd Protocol Exception Handling Disable
func (r *RegisterCccrType) SetPxhd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldPxhdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldPxhdMask)
	}
}

const (
	RegisterCccrFieldEfbiShift = 13
	RegisterCccrFieldEfbiMask  = 0x2000
)

// GetEfbi Edge Filtering during Bus Integration
func (r *RegisterCccrType) GetEfbi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldEfbiMask) != 0
}

// SetEfbi Edge Filtering during Bus Integration
func (r *RegisterCccrType) SetEfbi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldEfbiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldEfbiMask)
	}
}

const (
	RegisterCccrFieldTxpShift = 14
	RegisterCccrFieldTxpMask  = 0x4000
)

// GetTxp Transmit Pause
func (r *RegisterCccrType) GetTxp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldTxpMask) != 0
}

// SetTxp Transmit Pause
func (r *RegisterCccrType) SetTxp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldTxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldTxpMask)
	}
}

const (
	RegisterCccrFieldNisoShift = 15
	RegisterCccrFieldNisoMask  = 0x8000
)

// GetNiso Non ISO Operation
func (r *RegisterCccrType) GetNiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCccrFieldNisoMask) != 0
}

// SetNiso Non ISO Operation
func (r *RegisterCccrType) SetNiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCccrFieldNisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCccrFieldNisoMask)
	}
}

// RegisterNbtpType Nominal Bit Timing and Prescaler
type RegisterNbtpType uint32

func (r *RegisterNbtpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNbtpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNbtpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNbtpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNbtpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNbtpFieldNtseg2Shift = 0
	RegisterNbtpFieldNtseg2Mask  = 0x7f
)

// GetNtseg2 Nominal Time segment after sample point
func (r *RegisterNbtpType) GetNtseg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNbtpFieldNtseg2Mask) >> RegisterNbtpFieldNtseg2Shift)
}

// SetNtseg2 Nominal Time segment after sample point
func (r *RegisterNbtpType) SetNtseg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNbtpFieldNtseg2Mask)|(uint32(value)<<RegisterNbtpFieldNtseg2Shift))
}

const (
	RegisterNbtpFieldNtseg1Shift = 8
	RegisterNbtpFieldNtseg1Mask  = 0xff00
)

// GetNtseg1 Nominal Time segment before sample point
func (r *RegisterNbtpType) GetNtseg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNbtpFieldNtseg1Mask) >> RegisterNbtpFieldNtseg1Shift)
}

// SetNtseg1 Nominal Time segment before sample point
func (r *RegisterNbtpType) SetNtseg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNbtpFieldNtseg1Mask)|(uint32(value)<<RegisterNbtpFieldNtseg1Shift))
}

const (
	RegisterNbtpFieldNbrpShift = 16
	RegisterNbtpFieldNbrpMask  = 0x1ff0000
)

// GetNbrp Nominal Baud Rate Prescaler
func (r *RegisterNbtpType) GetNbrp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterNbtpFieldNbrpMask) >> RegisterNbtpFieldNbrpShift)
}

// SetNbrp Nominal Baud Rate Prescaler
func (r *RegisterNbtpType) SetNbrp(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNbtpFieldNbrpMask)|(uint32(value)<<RegisterNbtpFieldNbrpShift))
}

const (
	RegisterNbtpFieldNsjwShift = 25
	RegisterNbtpFieldNsjwMask  = 0xfe000000
)

// GetNsjw Nominal (Re)Synchronization Jump Width
func (r *RegisterNbtpType) GetNsjw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNbtpFieldNsjwMask) >> RegisterNbtpFieldNsjwShift)
}

// SetNsjw Nominal (Re)Synchronization Jump Width
func (r *RegisterNbtpType) SetNsjw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNbtpFieldNsjwMask)|(uint32(value)<<RegisterNbtpFieldNsjwShift))
}

// RegisterTsccType Timestamp Counter Configuration
type RegisterTsccType uint32

func (r *RegisterTsccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTsccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTsccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTsccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTsccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTsccFieldTssEnumType uint8

const (
	// RegisterTsccFieldTssEnumZero Timestamp counter value always 0x0000
	RegisterTsccFieldTssEnumZero RegisterTsccFieldTssEnumType = 0x0

	// RegisterTsccFieldTssEnumInc Timestamp counter value incremented by TCP
	RegisterTsccFieldTssEnumInc RegisterTsccFieldTssEnumType = 0x1

	// RegisterTsccFieldTssEnumExt External timestamp counter value used
	RegisterTsccFieldTssEnumExt RegisterTsccFieldTssEnumType = 0x2

	RegisterTsccFieldTssShift = 0
	RegisterTsccFieldTssMask  = 0x3
)

// GetTss Timestamp Select
func (r *RegisterTsccType) GetTss() RegisterTsccFieldTssEnumType {
	return RegisterTsccFieldTssEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTsccFieldTssMask) >> RegisterTsccFieldTssShift)
}

// SetTss Timestamp Select
func (r *RegisterTsccType) SetTss(value RegisterTsccFieldTssEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTsccFieldTssMask)|(uint32(value)<<RegisterTsccFieldTssShift))
}

const (
	RegisterTsccFieldTcpShift = 16
	RegisterTsccFieldTcpMask  = 0xf0000
)

// GetTcp Timestamp Counter Prescaler
func (r *RegisterTsccType) GetTcp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTsccFieldTcpMask) >> RegisterTsccFieldTcpShift)
}

// SetTcp Timestamp Counter Prescaler
func (r *RegisterTsccType) SetTcp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTsccFieldTcpMask)|(uint32(value)<<RegisterTsccFieldTcpShift))
}

// RegisterTscvType Timestamp Counter Value
type RegisterTscvType uint32

func (r *RegisterTscvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTscvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTscvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTscvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTscvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTscvFieldTscShift = 0
	RegisterTscvFieldTscMask  = 0xffff
)

// GetTsc Timestamp Counter
func (r *RegisterTscvType) GetTsc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTscvFieldTscMask) >> RegisterTscvFieldTscShift)
}

// RegisterToccType Timeout Counter Configuration
type RegisterToccType uint32

func (r *RegisterToccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterToccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterToccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterToccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterToccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterToccFieldEtocShift = 0
	RegisterToccFieldEtocMask  = 0x1
)

// GetEtoc Enable Timeout Counter
func (r *RegisterToccType) GetEtoc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterToccFieldEtocMask) != 0
}

// SetEtoc Enable Timeout Counter
func (r *RegisterToccType) SetEtoc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterToccFieldEtocMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterToccFieldEtocMask)
	}
}

type RegisterToccFieldTosEnumType uint8

const (
	// RegisterToccFieldTosEnumCont Continuout operation
	RegisterToccFieldTosEnumCont RegisterToccFieldTosEnumType = 0x0

	// RegisterToccFieldTosEnumTxef Timeout controlled by TX Event FIFO
	RegisterToccFieldTosEnumTxef RegisterToccFieldTosEnumType = 0x1

	// RegisterToccFieldTosEnumRxf0 Timeout controlled by Rx FIFO 0
	RegisterToccFieldTosEnumRxf0 RegisterToccFieldTosEnumType = 0x2

	// RegisterToccFieldTosEnumRxf1 Timeout controlled by Rx FIFO 1
	RegisterToccFieldTosEnumRxf1 RegisterToccFieldTosEnumType = 0x3

	RegisterToccFieldTosShift = 1
	RegisterToccFieldTosMask  = 0x6
)

// GetTos Timeout Select
func (r *RegisterToccType) GetTos() RegisterToccFieldTosEnumType {
	return RegisterToccFieldTosEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterToccFieldTosMask) >> RegisterToccFieldTosShift)
}

// SetTos Timeout Select
func (r *RegisterToccType) SetTos(value RegisterToccFieldTosEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterToccFieldTosMask)|(uint32(value)<<RegisterToccFieldTosShift))
}

const (
	RegisterToccFieldTopShift = 16
	RegisterToccFieldTopMask  = 0xffff0000
)

// GetTop Timeout Period
func (r *RegisterToccType) GetTop() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterToccFieldTopMask) >> RegisterToccFieldTopShift)
}

// SetTop Timeout Period
func (r *RegisterToccType) SetTop(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterToccFieldTopMask)|(uint32(value)<<RegisterToccFieldTopShift))
}

// RegisterTocvType Timeout Counter Value
type RegisterTocvType uint32

func (r *RegisterTocvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTocvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTocvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTocvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTocvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTocvFieldTocShift = 0
	RegisterTocvFieldTocMask  = 0xffff
)

// GetToc Timeout Counter
func (r *RegisterTocvType) GetToc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTocvFieldTocMask) >> RegisterTocvFieldTocShift)
}

// SetToc Timeout Counter
func (r *RegisterTocvType) SetToc(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTocvFieldTocMask)|(uint32(value)<<RegisterTocvFieldTocShift))
}

// RegisterEcrType Error Counter
type RegisterEcrType uint32

func (r *RegisterEcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEcrFieldTecShift = 0
	RegisterEcrFieldTecMask  = 0xff
)

// GetTec Transmit Error Counter
func (r *RegisterEcrType) GetTec() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldTecMask) >> RegisterEcrFieldTecShift)
}

const (
	RegisterEcrFieldRecShift = 8
	RegisterEcrFieldRecMask  = 0x7f00
)

// GetRec Receive Error Counter
func (r *RegisterEcrType) GetRec() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldRecMask) >> RegisterEcrFieldRecShift)
}

const (
	RegisterEcrFieldRpShift = 15
	RegisterEcrFieldRpMask  = 0x8000
)

// GetRp Receive Error Passive
func (r *RegisterEcrType) GetRp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldRpMask) != 0
}

const (
	RegisterEcrFieldCelShift = 16
	RegisterEcrFieldCelMask  = 0xff0000
)

// GetCel CAN Error Logging
func (r *RegisterEcrType) GetCel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldCelMask) >> RegisterEcrFieldCelShift)
}

// RegisterPsrType Protocol Status
type RegisterPsrType uint32

func (r *RegisterPsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPsrFieldLecEnumType uint8

const (
	// RegisterPsrFieldLecEnumNone No Error
	RegisterPsrFieldLecEnumNone RegisterPsrFieldLecEnumType = 0x0

	// RegisterPsrFieldLecEnumStuff Stuff Error
	RegisterPsrFieldLecEnumStuff RegisterPsrFieldLecEnumType = 0x1

	// RegisterPsrFieldLecEnumForm Form Error
	RegisterPsrFieldLecEnumForm RegisterPsrFieldLecEnumType = 0x2

	// RegisterPsrFieldLecEnumAck Ack Error
	RegisterPsrFieldLecEnumAck RegisterPsrFieldLecEnumType = 0x3

	// RegisterPsrFieldLecEnumBit1 Bit1 Error
	RegisterPsrFieldLecEnumBit1 RegisterPsrFieldLecEnumType = 0x4

	// RegisterPsrFieldLecEnumBit0 Bit0 Error
	RegisterPsrFieldLecEnumBit0 RegisterPsrFieldLecEnumType = 0x5

	// RegisterPsrFieldLecEnumCrc CRC Error
	RegisterPsrFieldLecEnumCrc RegisterPsrFieldLecEnumType = 0x6

	// RegisterPsrFieldLecEnumNc No Change
	RegisterPsrFieldLecEnumNc RegisterPsrFieldLecEnumType = 0x7

	RegisterPsrFieldLecShift = 0
	RegisterPsrFieldLecMask  = 0x7
)

// GetLec Last Error Code
func (r *RegisterPsrType) GetLec() RegisterPsrFieldLecEnumType {
	return RegisterPsrFieldLecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldLecMask) >> RegisterPsrFieldLecShift)
}

type RegisterPsrFieldActEnumType uint8

const (
	// RegisterPsrFieldActEnumSync Node is synchronizing on CAN communication
	RegisterPsrFieldActEnumSync RegisterPsrFieldActEnumType = 0x0

	// RegisterPsrFieldActEnumIdle Node is neither receiver nor transmitter
	RegisterPsrFieldActEnumIdle RegisterPsrFieldActEnumType = 0x1

	// RegisterPsrFieldActEnumRx Node is operating as receiver
	RegisterPsrFieldActEnumRx RegisterPsrFieldActEnumType = 0x2

	// RegisterPsrFieldActEnumTx Node is operating as transmitter
	RegisterPsrFieldActEnumTx RegisterPsrFieldActEnumType = 0x3

	RegisterPsrFieldActShift = 3
	RegisterPsrFieldActMask  = 0x18
)

// GetAct Activity
func (r *RegisterPsrType) GetAct() RegisterPsrFieldActEnumType {
	return RegisterPsrFieldActEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldActMask) >> RegisterPsrFieldActShift)
}

const (
	RegisterPsrFieldEpShift = 5
	RegisterPsrFieldEpMask  = 0x20
)

// GetEp Error Passive
func (r *RegisterPsrType) GetEp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldEpMask) != 0
}

const (
	RegisterPsrFieldEwShift = 6
	RegisterPsrFieldEwMask  = 0x40
)

// GetEw Warning Status
func (r *RegisterPsrType) GetEw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldEwMask) != 0
}

const (
	RegisterPsrFieldBoShift = 7
	RegisterPsrFieldBoMask  = 0x80
)

// GetBo Bus_Off Status
func (r *RegisterPsrType) GetBo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldBoMask) != 0
}

type RegisterPsrFieldDlecEnumType uint8

const (
	// RegisterPsrFieldDlecEnumNone No Error
	RegisterPsrFieldDlecEnumNone RegisterPsrFieldDlecEnumType = 0x0

	// RegisterPsrFieldDlecEnumStuff Stuff Error
	RegisterPsrFieldDlecEnumStuff RegisterPsrFieldDlecEnumType = 0x1

	// RegisterPsrFieldDlecEnumForm Form Error
	RegisterPsrFieldDlecEnumForm RegisterPsrFieldDlecEnumType = 0x2

	// RegisterPsrFieldDlecEnumAck Ack Error
	RegisterPsrFieldDlecEnumAck RegisterPsrFieldDlecEnumType = 0x3

	// RegisterPsrFieldDlecEnumBit1 Bit1 Error
	RegisterPsrFieldDlecEnumBit1 RegisterPsrFieldDlecEnumType = 0x4

	// RegisterPsrFieldDlecEnumBit0 Bit0 Error
	RegisterPsrFieldDlecEnumBit0 RegisterPsrFieldDlecEnumType = 0x5

	// RegisterPsrFieldDlecEnumCrc CRC Error
	RegisterPsrFieldDlecEnumCrc RegisterPsrFieldDlecEnumType = 0x6

	// RegisterPsrFieldDlecEnumNc No Change
	RegisterPsrFieldDlecEnumNc RegisterPsrFieldDlecEnumType = 0x7

	RegisterPsrFieldDlecShift = 8
	RegisterPsrFieldDlecMask  = 0x700
)

// GetDlec Data Phase Last Error Code
func (r *RegisterPsrType) GetDlec() RegisterPsrFieldDlecEnumType {
	return RegisterPsrFieldDlecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldDlecMask) >> RegisterPsrFieldDlecShift)
}

const (
	RegisterPsrFieldResiShift = 11
	RegisterPsrFieldResiMask  = 0x800
)

// GetResi ESI flag of last received CAN FD Message
func (r *RegisterPsrType) GetResi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldResiMask) != 0
}

const (
	RegisterPsrFieldRbrsShift = 12
	RegisterPsrFieldRbrsMask  = 0x1000
)

// GetRbrs BRS flag of last received CAN FD Message
func (r *RegisterPsrType) GetRbrs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldRbrsMask) != 0
}

const (
	RegisterPsrFieldRfdfShift = 13
	RegisterPsrFieldRfdfMask  = 0x2000
)

// GetRfdf Received a CAN FD Message
func (r *RegisterPsrType) GetRfdf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldRfdfMask) != 0
}

const (
	RegisterPsrFieldPxeShift = 14
	RegisterPsrFieldPxeMask  = 0x4000
)

// GetPxe Protocol Exception Event
func (r *RegisterPsrType) GetPxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldPxeMask) != 0
}

const (
	RegisterPsrFieldTdcvShift = 16
	RegisterPsrFieldTdcvMask  = 0x7f0000
)

// GetTdcv Transmitter Delay Compensation Value
func (r *RegisterPsrType) GetTdcv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldTdcvMask) >> RegisterPsrFieldTdcvShift)
}

// RegisterTdcrType Extended ID Filter Configuration
type RegisterTdcrType uint32

func (r *RegisterTdcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTdcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTdcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTdcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTdcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTdcrFieldTdcfShift = 0
	RegisterTdcrFieldTdcfMask  = 0x7f
)

// GetTdcf Transmitter Delay Compensation Filter Length
func (r *RegisterTdcrType) GetTdcf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTdcrFieldTdcfMask) >> RegisterTdcrFieldTdcfShift)
}

// SetTdcf Transmitter Delay Compensation Filter Length
func (r *RegisterTdcrType) SetTdcf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTdcrFieldTdcfMask)|(uint32(value)<<RegisterTdcrFieldTdcfShift))
}

const (
	RegisterTdcrFieldTdcoShift = 8
	RegisterTdcrFieldTdcoMask  = 0x7f00
)

// GetTdco Transmitter Delay Compensation Offset
func (r *RegisterTdcrType) GetTdco() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTdcrFieldTdcoMask) >> RegisterTdcrFieldTdcoShift)
}

// SetTdco Transmitter Delay Compensation Offset
func (r *RegisterTdcrType) SetTdco(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTdcrFieldTdcoMask)|(uint32(value)<<RegisterTdcrFieldTdcoShift))
}

// RegisterIrType Interrupt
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
	RegisterIrFieldRf0nShift = 0
	RegisterIrFieldRf0nMask  = 0x1
)

// GetRf0n Rx FIFO 0 New Message
func (r *RegisterIrType) GetRf0n() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldRf0nMask) != 0
}

// SetRf0n Rx FIFO 0 New Message
func (r *RegisterIrType) SetRf0n(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldRf0nMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldRf0nMask)
	}
}

const (
	RegisterIrFieldRf0wShift = 1
	RegisterIrFieldRf0wMask  = 0x2
)

// GetRf0w Rx FIFO 0 Watermark Reached
func (r *RegisterIrType) GetRf0w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldRf0wMask) != 0
}

// SetRf0w Rx FIFO 0 Watermark Reached
func (r *RegisterIrType) SetRf0w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldRf0wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldRf0wMask)
	}
}

const (
	RegisterIrFieldRf0fShift = 2
	RegisterIrFieldRf0fMask  = 0x4
)

// GetRf0f Rx FIFO 0 Full
func (r *RegisterIrType) GetRf0f() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldRf0fMask) != 0
}

// SetRf0f Rx FIFO 0 Full
func (r *RegisterIrType) SetRf0f(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldRf0fMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldRf0fMask)
	}
}

const (
	RegisterIrFieldRf0lShift = 3
	RegisterIrFieldRf0lMask  = 0x8
)

// GetRf0l Rx FIFO 0 Message Lost
func (r *RegisterIrType) GetRf0l() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldRf0lMask) != 0
}

// SetRf0l Rx FIFO 0 Message Lost
func (r *RegisterIrType) SetRf0l(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldRf0lMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldRf0lMask)
	}
}

const (
	RegisterIrFieldRf1nShift = 4
	RegisterIrFieldRf1nMask  = 0x10
)

// GetRf1n Rx FIFO 1 New Message
func (r *RegisterIrType) GetRf1n() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldRf1nMask) != 0
}

// SetRf1n Rx FIFO 1 New Message
func (r *RegisterIrType) SetRf1n(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldRf1nMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldRf1nMask)
	}
}

const (
	RegisterIrFieldRf1wShift = 5
	RegisterIrFieldRf1wMask  = 0x20
)

// GetRf1w Rx FIFO 1 Watermark Reached
func (r *RegisterIrType) GetRf1w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldRf1wMask) != 0
}

// SetRf1w Rx FIFO 1 Watermark Reached
func (r *RegisterIrType) SetRf1w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldRf1wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldRf1wMask)
	}
}

const (
	RegisterIrFieldRf1fShift = 6
	RegisterIrFieldRf1fMask  = 0x40
)

// GetRf1f Rx FIFO 1 FIFO Full
func (r *RegisterIrType) GetRf1f() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldRf1fMask) != 0
}

// SetRf1f Rx FIFO 1 FIFO Full
func (r *RegisterIrType) SetRf1f(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldRf1fMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldRf1fMask)
	}
}

const (
	RegisterIrFieldRf1lShift = 7
	RegisterIrFieldRf1lMask  = 0x80
)

// GetRf1l Rx FIFO 1 Message Lost
func (r *RegisterIrType) GetRf1l() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldRf1lMask) != 0
}

// SetRf1l Rx FIFO 1 Message Lost
func (r *RegisterIrType) SetRf1l(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldRf1lMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldRf1lMask)
	}
}

const (
	RegisterIrFieldHpmShift = 8
	RegisterIrFieldHpmMask  = 0x100
)

// GetHpm High Priority Message
func (r *RegisterIrType) GetHpm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldHpmMask) != 0
}

// SetHpm High Priority Message
func (r *RegisterIrType) SetHpm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldHpmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldHpmMask)
	}
}

const (
	RegisterIrFieldTcShift = 9
	RegisterIrFieldTcMask  = 0x200
)

// GetTc Timestamp Completed
func (r *RegisterIrType) GetTc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldTcMask) != 0
}

// SetTc Timestamp Completed
func (r *RegisterIrType) SetTc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldTcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldTcMask)
	}
}

const (
	RegisterIrFieldTcfShift = 10
	RegisterIrFieldTcfMask  = 0x400
)

// GetTcf Transmission Cancellation Finished
func (r *RegisterIrType) GetTcf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldTcfMask) != 0
}

// SetTcf Transmission Cancellation Finished
func (r *RegisterIrType) SetTcf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldTcfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldTcfMask)
	}
}

const (
	RegisterIrFieldTfeShift = 11
	RegisterIrFieldTfeMask  = 0x800
)

// GetTfe Tx FIFO Empty
func (r *RegisterIrType) GetTfe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldTfeMask) != 0
}

// SetTfe Tx FIFO Empty
func (r *RegisterIrType) SetTfe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldTfeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldTfeMask)
	}
}

const (
	RegisterIrFieldTefnShift = 12
	RegisterIrFieldTefnMask  = 0x1000
)

// GetTefn Tx Event FIFO New Entry
func (r *RegisterIrType) GetTefn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldTefnMask) != 0
}

// SetTefn Tx Event FIFO New Entry
func (r *RegisterIrType) SetTefn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldTefnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldTefnMask)
	}
}

const (
	RegisterIrFieldTefwShift = 13
	RegisterIrFieldTefwMask  = 0x2000
)

// GetTefw Tx Event FIFO Watermark Reached
func (r *RegisterIrType) GetTefw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldTefwMask) != 0
}

// SetTefw Tx Event FIFO Watermark Reached
func (r *RegisterIrType) SetTefw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldTefwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldTefwMask)
	}
}

const (
	RegisterIrFieldTeffShift = 14
	RegisterIrFieldTeffMask  = 0x4000
)

// GetTeff Tx Event FIFO Full
func (r *RegisterIrType) GetTeff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldTeffMask) != 0
}

// SetTeff Tx Event FIFO Full
func (r *RegisterIrType) SetTeff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldTeffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldTeffMask)
	}
}

const (
	RegisterIrFieldTeflShift = 15
	RegisterIrFieldTeflMask  = 0x8000
)

// GetTefl Tx Event FIFO Element Lost
func (r *RegisterIrType) GetTefl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldTeflMask) != 0
}

// SetTefl Tx Event FIFO Element Lost
func (r *RegisterIrType) SetTefl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldTeflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldTeflMask)
	}
}

const (
	RegisterIrFieldTswShift = 16
	RegisterIrFieldTswMask  = 0x10000
)

// GetTsw Timestamp Wraparound
func (r *RegisterIrType) GetTsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldTswMask) != 0
}

// SetTsw Timestamp Wraparound
func (r *RegisterIrType) SetTsw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldTswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldTswMask)
	}
}

const (
	RegisterIrFieldMrafShift = 17
	RegisterIrFieldMrafMask  = 0x20000
)

// GetMraf Message RAM Access Failure
func (r *RegisterIrType) GetMraf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldMrafMask) != 0
}

// SetMraf Message RAM Access Failure
func (r *RegisterIrType) SetMraf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldMrafMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldMrafMask)
	}
}

const (
	RegisterIrFieldTooShift = 18
	RegisterIrFieldTooMask  = 0x40000
)

// GetToo Timeout Occurred
func (r *RegisterIrType) GetToo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldTooMask) != 0
}

// SetToo Timeout Occurred
func (r *RegisterIrType) SetToo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldTooMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldTooMask)
	}
}

const (
	RegisterIrFieldDrxShift = 19
	RegisterIrFieldDrxMask  = 0x80000
)

// GetDrx Message stored to Dedicated Rx Buffer
func (r *RegisterIrType) GetDrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldDrxMask) != 0
}

// SetDrx Message stored to Dedicated Rx Buffer
func (r *RegisterIrType) SetDrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldDrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldDrxMask)
	}
}

const (
	RegisterIrFieldBecShift = 20
	RegisterIrFieldBecMask  = 0x100000
)

// GetBec Bit Error Corrected
func (r *RegisterIrType) GetBec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldBecMask) != 0
}

// SetBec Bit Error Corrected
func (r *RegisterIrType) SetBec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldBecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldBecMask)
	}
}

const (
	RegisterIrFieldBeuShift = 21
	RegisterIrFieldBeuMask  = 0x200000
)

// GetBeu Bit Error Uncorrected
func (r *RegisterIrType) GetBeu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldBeuMask) != 0
}

// SetBeu Bit Error Uncorrected
func (r *RegisterIrType) SetBeu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldBeuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldBeuMask)
	}
}

const (
	RegisterIrFieldEloShift = 22
	RegisterIrFieldEloMask  = 0x400000
)

// GetElo Error Logging Overflow
func (r *RegisterIrType) GetElo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldEloMask) != 0
}

// SetElo Error Logging Overflow
func (r *RegisterIrType) SetElo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldEloMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldEloMask)
	}
}

const (
	RegisterIrFieldEpShift = 23
	RegisterIrFieldEpMask  = 0x800000
)

// GetEp Error Passive
func (r *RegisterIrType) GetEp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldEpMask) != 0
}

// SetEp Error Passive
func (r *RegisterIrType) SetEp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldEpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldEpMask)
	}
}

const (
	RegisterIrFieldEwShift = 24
	RegisterIrFieldEwMask  = 0x1000000
)

// GetEw Warning Status
func (r *RegisterIrType) GetEw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldEwMask) != 0
}

// SetEw Warning Status
func (r *RegisterIrType) SetEw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldEwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldEwMask)
	}
}

const (
	RegisterIrFieldBoShift = 25
	RegisterIrFieldBoMask  = 0x2000000
)

// GetBo Bus_Off Status
func (r *RegisterIrType) GetBo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldBoMask) != 0
}

// SetBo Bus_Off Status
func (r *RegisterIrType) SetBo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldBoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldBoMask)
	}
}

const (
	RegisterIrFieldWdiShift = 26
	RegisterIrFieldWdiMask  = 0x4000000
)

// GetWdi Watchdog Interrupt
func (r *RegisterIrType) GetWdi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldWdiMask) != 0
}

// SetWdi Watchdog Interrupt
func (r *RegisterIrType) SetWdi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldWdiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldWdiMask)
	}
}

const (
	RegisterIrFieldPeaShift = 27
	RegisterIrFieldPeaMask  = 0x8000000
)

// GetPea Protocol Error in Arbitration Phase
func (r *RegisterIrType) GetPea() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldPeaMask) != 0
}

// SetPea Protocol Error in Arbitration Phase
func (r *RegisterIrType) SetPea(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldPeaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldPeaMask)
	}
}

const (
	RegisterIrFieldPedShift = 28
	RegisterIrFieldPedMask  = 0x10000000
)

// GetPed Protocol Error in Data Phase
func (r *RegisterIrType) GetPed() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldPedMask) != 0
}

// SetPed Protocol Error in Data Phase
func (r *RegisterIrType) SetPed(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldPedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldPedMask)
	}
}

const (
	RegisterIrFieldAraShift = 29
	RegisterIrFieldAraMask  = 0x20000000
)

// GetAra Access to Reserved Address
func (r *RegisterIrType) GetAra() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldAraMask) != 0
}

// SetAra Access to Reserved Address
func (r *RegisterIrType) SetAra(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrFieldAraMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrFieldAraMask)
	}
}

// RegisterIeType Interrupt Enable
type RegisterIeType uint32

func (r *RegisterIeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeFieldRf0neShift = 0
	RegisterIeFieldRf0neMask  = 0x1
)

// GetRf0ne Rx FIFO 0 New Message Interrupt Enable
func (r *RegisterIeType) GetRf0ne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldRf0neMask) != 0
}

// SetRf0ne Rx FIFO 0 New Message Interrupt Enable
func (r *RegisterIeType) SetRf0ne(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldRf0neMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldRf0neMask)
	}
}

const (
	RegisterIeFieldRf0weShift = 1
	RegisterIeFieldRf0weMask  = 0x2
)

// GetRf0we Rx FIFO 0 Watermark Reached Interrupt Enable
func (r *RegisterIeType) GetRf0we() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldRf0weMask) != 0
}

// SetRf0we Rx FIFO 0 Watermark Reached Interrupt Enable
func (r *RegisterIeType) SetRf0we(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldRf0weMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldRf0weMask)
	}
}

const (
	RegisterIeFieldRf0feShift = 2
	RegisterIeFieldRf0feMask  = 0x4
)

// GetRf0fe Rx FIFO 0 Full Interrupt Enable
func (r *RegisterIeType) GetRf0fe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldRf0feMask) != 0
}

// SetRf0fe Rx FIFO 0 Full Interrupt Enable
func (r *RegisterIeType) SetRf0fe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldRf0feMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldRf0feMask)
	}
}

const (
	RegisterIeFieldRf0leShift = 3
	RegisterIeFieldRf0leMask  = 0x8
)

// GetRf0le Rx FIFO 0 Message Lost Interrupt Enable
func (r *RegisterIeType) GetRf0le() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldRf0leMask) != 0
}

// SetRf0le Rx FIFO 0 Message Lost Interrupt Enable
func (r *RegisterIeType) SetRf0le(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldRf0leMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldRf0leMask)
	}
}

const (
	RegisterIeFieldRf1neShift = 4
	RegisterIeFieldRf1neMask  = 0x10
)

// GetRf1ne Rx FIFO 1 New Message Interrupt Enable
func (r *RegisterIeType) GetRf1ne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldRf1neMask) != 0
}

// SetRf1ne Rx FIFO 1 New Message Interrupt Enable
func (r *RegisterIeType) SetRf1ne(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldRf1neMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldRf1neMask)
	}
}

const (
	RegisterIeFieldRf1weShift = 5
	RegisterIeFieldRf1weMask  = 0x20
)

// GetRf1we Rx FIFO 1 Watermark Reached Interrupt Enable
func (r *RegisterIeType) GetRf1we() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldRf1weMask) != 0
}

// SetRf1we Rx FIFO 1 Watermark Reached Interrupt Enable
func (r *RegisterIeType) SetRf1we(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldRf1weMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldRf1weMask)
	}
}

const (
	RegisterIeFieldRf1feShift = 6
	RegisterIeFieldRf1feMask  = 0x40
)

// GetRf1fe Rx FIFO 1 FIFO Full Interrupt Enable
func (r *RegisterIeType) GetRf1fe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldRf1feMask) != 0
}

// SetRf1fe Rx FIFO 1 FIFO Full Interrupt Enable
func (r *RegisterIeType) SetRf1fe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldRf1feMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldRf1feMask)
	}
}

const (
	RegisterIeFieldRf1leShift = 7
	RegisterIeFieldRf1leMask  = 0x80
)

// GetRf1le Rx FIFO 1 Message Lost Interrupt Enable
func (r *RegisterIeType) GetRf1le() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldRf1leMask) != 0
}

// SetRf1le Rx FIFO 1 Message Lost Interrupt Enable
func (r *RegisterIeType) SetRf1le(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldRf1leMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldRf1leMask)
	}
}

const (
	RegisterIeFieldHpmeShift = 8
	RegisterIeFieldHpmeMask  = 0x100
)

// GetHpme High Priority Message Interrupt Enable
func (r *RegisterIeType) GetHpme() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldHpmeMask) != 0
}

// SetHpme High Priority Message Interrupt Enable
func (r *RegisterIeType) SetHpme(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldHpmeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldHpmeMask)
	}
}

const (
	RegisterIeFieldTceShift = 9
	RegisterIeFieldTceMask  = 0x200
)

// GetTce Timestamp Completed Interrupt Enable
func (r *RegisterIeType) GetTce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldTceMask) != 0
}

// SetTce Timestamp Completed Interrupt Enable
func (r *RegisterIeType) SetTce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldTceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldTceMask)
	}
}

const (
	RegisterIeFieldTcfeShift = 10
	RegisterIeFieldTcfeMask  = 0x400
)

// GetTcfe Transmission Cancellation Finished Interrupt Enable
func (r *RegisterIeType) GetTcfe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldTcfeMask) != 0
}

// SetTcfe Transmission Cancellation Finished Interrupt Enable
func (r *RegisterIeType) SetTcfe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldTcfeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldTcfeMask)
	}
}

const (
	RegisterIeFieldTfeeShift = 11
	RegisterIeFieldTfeeMask  = 0x800
)

// GetTfee Tx FIFO Empty Interrupt Enable
func (r *RegisterIeType) GetTfee() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldTfeeMask) != 0
}

// SetTfee Tx FIFO Empty Interrupt Enable
func (r *RegisterIeType) SetTfee(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldTfeeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldTfeeMask)
	}
}

const (
	RegisterIeFieldTefneShift = 12
	RegisterIeFieldTefneMask  = 0x1000
)

// GetTefne Tx Event FIFO New Entry Interrupt Enable
func (r *RegisterIeType) GetTefne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldTefneMask) != 0
}

// SetTefne Tx Event FIFO New Entry Interrupt Enable
func (r *RegisterIeType) SetTefne(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldTefneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldTefneMask)
	}
}

const (
	RegisterIeFieldTefweShift = 13
	RegisterIeFieldTefweMask  = 0x2000
)

// GetTefwe Tx Event FIFO Watermark Reached Interrupt Enable
func (r *RegisterIeType) GetTefwe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldTefweMask) != 0
}

// SetTefwe Tx Event FIFO Watermark Reached Interrupt Enable
func (r *RegisterIeType) SetTefwe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldTefweMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldTefweMask)
	}
}

const (
	RegisterIeFieldTeffeShift = 14
	RegisterIeFieldTeffeMask  = 0x4000
)

// GetTeffe Tx Event FIFO Full Interrupt Enable
func (r *RegisterIeType) GetTeffe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldTeffeMask) != 0
}

// SetTeffe Tx Event FIFO Full Interrupt Enable
func (r *RegisterIeType) SetTeffe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldTeffeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldTeffeMask)
	}
}

const (
	RegisterIeFieldTefleShift = 15
	RegisterIeFieldTefleMask  = 0x8000
)

// GetTefle Tx Event FIFO Element Lost Interrupt Enable
func (r *RegisterIeType) GetTefle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldTefleMask) != 0
}

// SetTefle Tx Event FIFO Element Lost Interrupt Enable
func (r *RegisterIeType) SetTefle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldTefleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldTefleMask)
	}
}

const (
	RegisterIeFieldTsweShift = 16
	RegisterIeFieldTsweMask  = 0x10000
)

// GetTswe Timestamp Wraparound Interrupt Enable
func (r *RegisterIeType) GetTswe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldTsweMask) != 0
}

// SetTswe Timestamp Wraparound Interrupt Enable
func (r *RegisterIeType) SetTswe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldTsweMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldTsweMask)
	}
}

const (
	RegisterIeFieldMrafeShift = 17
	RegisterIeFieldMrafeMask  = 0x20000
)

// GetMrafe Message RAM Access Failure Interrupt Enable
func (r *RegisterIeType) GetMrafe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldMrafeMask) != 0
}

// SetMrafe Message RAM Access Failure Interrupt Enable
func (r *RegisterIeType) SetMrafe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldMrafeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldMrafeMask)
	}
}

const (
	RegisterIeFieldTooeShift = 18
	RegisterIeFieldTooeMask  = 0x40000
)

// GetTooe Timeout Occurred Interrupt Enable
func (r *RegisterIeType) GetTooe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldTooeMask) != 0
}

// SetTooe Timeout Occurred Interrupt Enable
func (r *RegisterIeType) SetTooe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldTooeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldTooeMask)
	}
}

const (
	RegisterIeFieldDrxeShift = 19
	RegisterIeFieldDrxeMask  = 0x80000
)

// GetDrxe Message stored to Dedicated Rx Buffer Interrupt Enable
func (r *RegisterIeType) GetDrxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldDrxeMask) != 0
}

// SetDrxe Message stored to Dedicated Rx Buffer Interrupt Enable
func (r *RegisterIeType) SetDrxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldDrxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldDrxeMask)
	}
}

const (
	RegisterIeFieldBeceShift = 20
	RegisterIeFieldBeceMask  = 0x100000
)

// GetBece Bit Error Corrected Interrupt Enable
func (r *RegisterIeType) GetBece() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldBeceMask) != 0
}

// SetBece Bit Error Corrected Interrupt Enable
func (r *RegisterIeType) SetBece(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldBeceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldBeceMask)
	}
}

const (
	RegisterIeFieldBeueShift = 21
	RegisterIeFieldBeueMask  = 0x200000
)

// GetBeue Bit Error Uncorrected Interrupt Enable
func (r *RegisterIeType) GetBeue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldBeueMask) != 0
}

// SetBeue Bit Error Uncorrected Interrupt Enable
func (r *RegisterIeType) SetBeue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldBeueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldBeueMask)
	}
}

const (
	RegisterIeFieldEloeShift = 22
	RegisterIeFieldEloeMask  = 0x400000
)

// GetEloe Error Logging Overflow Interrupt Enable
func (r *RegisterIeType) GetEloe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldEloeMask) != 0
}

// SetEloe Error Logging Overflow Interrupt Enable
func (r *RegisterIeType) SetEloe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldEloeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldEloeMask)
	}
}

const (
	RegisterIeFieldEpeShift = 23
	RegisterIeFieldEpeMask  = 0x800000
)

// GetEpe Error Passive Interrupt Enable
func (r *RegisterIeType) GetEpe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldEpeMask) != 0
}

// SetEpe Error Passive Interrupt Enable
func (r *RegisterIeType) SetEpe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldEpeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldEpeMask)
	}
}

const (
	RegisterIeFieldEweShift = 24
	RegisterIeFieldEweMask  = 0x1000000
)

// GetEwe Warning Status Interrupt Enable
func (r *RegisterIeType) GetEwe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldEweMask) != 0
}

// SetEwe Warning Status Interrupt Enable
func (r *RegisterIeType) SetEwe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldEweMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldEweMask)
	}
}

const (
	RegisterIeFieldBoeShift = 25
	RegisterIeFieldBoeMask  = 0x2000000
)

// GetBoe Bus_Off Status Interrupt Enable
func (r *RegisterIeType) GetBoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldBoeMask) != 0
}

// SetBoe Bus_Off Status Interrupt Enable
func (r *RegisterIeType) SetBoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldBoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldBoeMask)
	}
}

const (
	RegisterIeFieldWdieShift = 26
	RegisterIeFieldWdieMask  = 0x4000000
)

// GetWdie Watchdog Interrupt Interrupt Enable
func (r *RegisterIeType) GetWdie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldWdieMask) != 0
}

// SetWdie Watchdog Interrupt Interrupt Enable
func (r *RegisterIeType) SetWdie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldWdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldWdieMask)
	}
}

const (
	RegisterIeFieldPeaeShift = 27
	RegisterIeFieldPeaeMask  = 0x8000000
)

// GetPeae Protocol Error in Arbitration Phase Enable
func (r *RegisterIeType) GetPeae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldPeaeMask) != 0
}

// SetPeae Protocol Error in Arbitration Phase Enable
func (r *RegisterIeType) SetPeae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldPeaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldPeaeMask)
	}
}

const (
	RegisterIeFieldPedeShift = 28
	RegisterIeFieldPedeMask  = 0x10000000
)

// GetPede Protocol Error in Data Phase Enable
func (r *RegisterIeType) GetPede() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldPedeMask) != 0
}

// SetPede Protocol Error in Data Phase Enable
func (r *RegisterIeType) SetPede(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldPedeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldPedeMask)
	}
}

const (
	RegisterIeFieldAraeShift = 29
	RegisterIeFieldAraeMask  = 0x20000000
)

// GetArae Access to Reserved Address Enable
func (r *RegisterIeType) GetArae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIeFieldAraeMask) != 0
}

// SetArae Access to Reserved Address Enable
func (r *RegisterIeType) SetArae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIeFieldAraeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIeFieldAraeMask)
	}
}

// RegisterIlsType Interrupt Line Select
type RegisterIlsType uint32

func (r *RegisterIlsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIlsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIlsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIlsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIlsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIlsFieldRf0nlShift = 0
	RegisterIlsFieldRf0nlMask  = 0x1
)

// GetRf0nl Rx FIFO 0 New Message Interrupt Line
func (r *RegisterIlsType) GetRf0nl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldRf0nlMask) != 0
}

// SetRf0nl Rx FIFO 0 New Message Interrupt Line
func (r *RegisterIlsType) SetRf0nl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldRf0nlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldRf0nlMask)
	}
}

const (
	RegisterIlsFieldRf0wlShift = 1
	RegisterIlsFieldRf0wlMask  = 0x2
)

// GetRf0wl Rx FIFO 0 Watermark Reached Interrupt Line
func (r *RegisterIlsType) GetRf0wl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldRf0wlMask) != 0
}

// SetRf0wl Rx FIFO 0 Watermark Reached Interrupt Line
func (r *RegisterIlsType) SetRf0wl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldRf0wlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldRf0wlMask)
	}
}

const (
	RegisterIlsFieldRf0flShift = 2
	RegisterIlsFieldRf0flMask  = 0x4
)

// GetRf0fl Rx FIFO 0 Full Interrupt Line
func (r *RegisterIlsType) GetRf0fl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldRf0flMask) != 0
}

// SetRf0fl Rx FIFO 0 Full Interrupt Line
func (r *RegisterIlsType) SetRf0fl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldRf0flMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldRf0flMask)
	}
}

const (
	RegisterIlsFieldRf0llShift = 3
	RegisterIlsFieldRf0llMask  = 0x8
)

// GetRf0ll Rx FIFO 0 Message Lost Interrupt Line
func (r *RegisterIlsType) GetRf0ll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldRf0llMask) != 0
}

// SetRf0ll Rx FIFO 0 Message Lost Interrupt Line
func (r *RegisterIlsType) SetRf0ll(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldRf0llMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldRf0llMask)
	}
}

const (
	RegisterIlsFieldRf1nlShift = 4
	RegisterIlsFieldRf1nlMask  = 0x10
)

// GetRf1nl Rx FIFO 1 New Message Interrupt Line
func (r *RegisterIlsType) GetRf1nl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldRf1nlMask) != 0
}

// SetRf1nl Rx FIFO 1 New Message Interrupt Line
func (r *RegisterIlsType) SetRf1nl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldRf1nlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldRf1nlMask)
	}
}

const (
	RegisterIlsFieldRf1wlShift = 5
	RegisterIlsFieldRf1wlMask  = 0x20
)

// GetRf1wl Rx FIFO 1 Watermark Reached Interrupt Line
func (r *RegisterIlsType) GetRf1wl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldRf1wlMask) != 0
}

// SetRf1wl Rx FIFO 1 Watermark Reached Interrupt Line
func (r *RegisterIlsType) SetRf1wl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldRf1wlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldRf1wlMask)
	}
}

const (
	RegisterIlsFieldRf1flShift = 6
	RegisterIlsFieldRf1flMask  = 0x40
)

// GetRf1fl Rx FIFO 1 FIFO Full Interrupt Line
func (r *RegisterIlsType) GetRf1fl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldRf1flMask) != 0
}

// SetRf1fl Rx FIFO 1 FIFO Full Interrupt Line
func (r *RegisterIlsType) SetRf1fl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldRf1flMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldRf1flMask)
	}
}

const (
	RegisterIlsFieldRf1llShift = 7
	RegisterIlsFieldRf1llMask  = 0x80
)

// GetRf1ll Rx FIFO 1 Message Lost Interrupt Line
func (r *RegisterIlsType) GetRf1ll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldRf1llMask) != 0
}

// SetRf1ll Rx FIFO 1 Message Lost Interrupt Line
func (r *RegisterIlsType) SetRf1ll(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldRf1llMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldRf1llMask)
	}
}

const (
	RegisterIlsFieldHpmlShift = 8
	RegisterIlsFieldHpmlMask  = 0x100
)

// GetHpml High Priority Message Interrupt Line
func (r *RegisterIlsType) GetHpml() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldHpmlMask) != 0
}

// SetHpml High Priority Message Interrupt Line
func (r *RegisterIlsType) SetHpml(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldHpmlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldHpmlMask)
	}
}

const (
	RegisterIlsFieldTclShift = 9
	RegisterIlsFieldTclMask  = 0x200
)

// GetTcl Timestamp Completed Interrupt Line
func (r *RegisterIlsType) GetTcl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldTclMask) != 0
}

// SetTcl Timestamp Completed Interrupt Line
func (r *RegisterIlsType) SetTcl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldTclMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldTclMask)
	}
}

const (
	RegisterIlsFieldTcflShift = 10
	RegisterIlsFieldTcflMask  = 0x400
)

// GetTcfl Transmission Cancellation Finished Interrupt Line
func (r *RegisterIlsType) GetTcfl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldTcflMask) != 0
}

// SetTcfl Transmission Cancellation Finished Interrupt Line
func (r *RegisterIlsType) SetTcfl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldTcflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldTcflMask)
	}
}

const (
	RegisterIlsFieldTfelShift = 11
	RegisterIlsFieldTfelMask  = 0x800
)

// GetTfel Tx FIFO Empty Interrupt Line
func (r *RegisterIlsType) GetTfel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldTfelMask) != 0
}

// SetTfel Tx FIFO Empty Interrupt Line
func (r *RegisterIlsType) SetTfel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldTfelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldTfelMask)
	}
}

const (
	RegisterIlsFieldTefnlShift = 12
	RegisterIlsFieldTefnlMask  = 0x1000
)

// GetTefnl Tx Event FIFO New Entry Interrupt Line
func (r *RegisterIlsType) GetTefnl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldTefnlMask) != 0
}

// SetTefnl Tx Event FIFO New Entry Interrupt Line
func (r *RegisterIlsType) SetTefnl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldTefnlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldTefnlMask)
	}
}

const (
	RegisterIlsFieldTefwlShift = 13
	RegisterIlsFieldTefwlMask  = 0x2000
)

// GetTefwl Tx Event FIFO Watermark Reached Interrupt Line
func (r *RegisterIlsType) GetTefwl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldTefwlMask) != 0
}

// SetTefwl Tx Event FIFO Watermark Reached Interrupt Line
func (r *RegisterIlsType) SetTefwl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldTefwlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldTefwlMask)
	}
}

const (
	RegisterIlsFieldTefflShift = 14
	RegisterIlsFieldTefflMask  = 0x4000
)

// GetTeffl Tx Event FIFO Full Interrupt Line
func (r *RegisterIlsType) GetTeffl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldTefflMask) != 0
}

// SetTeffl Tx Event FIFO Full Interrupt Line
func (r *RegisterIlsType) SetTeffl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldTefflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldTefflMask)
	}
}

const (
	RegisterIlsFieldTefllShift = 15
	RegisterIlsFieldTefllMask  = 0x8000
)

// GetTefll Tx Event FIFO Element Lost Interrupt Line
func (r *RegisterIlsType) GetTefll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldTefllMask) != 0
}

// SetTefll Tx Event FIFO Element Lost Interrupt Line
func (r *RegisterIlsType) SetTefll(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldTefllMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldTefllMask)
	}
}

const (
	RegisterIlsFieldTswlShift = 16
	RegisterIlsFieldTswlMask  = 0x10000
)

// GetTswl Timestamp Wraparound Interrupt Line
func (r *RegisterIlsType) GetTswl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldTswlMask) != 0
}

// SetTswl Timestamp Wraparound Interrupt Line
func (r *RegisterIlsType) SetTswl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldTswlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldTswlMask)
	}
}

const (
	RegisterIlsFieldMraflShift = 17
	RegisterIlsFieldMraflMask  = 0x20000
)

// GetMrafl Message RAM Access Failure Interrupt Line
func (r *RegisterIlsType) GetMrafl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldMraflMask) != 0
}

// SetMrafl Message RAM Access Failure Interrupt Line
func (r *RegisterIlsType) SetMrafl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldMraflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldMraflMask)
	}
}

const (
	RegisterIlsFieldToolShift = 18
	RegisterIlsFieldToolMask  = 0x40000
)

// GetTool Timeout Occurred Interrupt Line
func (r *RegisterIlsType) GetTool() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldToolMask) != 0
}

// SetTool Timeout Occurred Interrupt Line
func (r *RegisterIlsType) SetTool(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldToolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldToolMask)
	}
}

const (
	RegisterIlsFieldDrxlShift = 19
	RegisterIlsFieldDrxlMask  = 0x80000
)

// GetDrxl Message stored to Dedicated Rx Buffer Interrupt Line
func (r *RegisterIlsType) GetDrxl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldDrxlMask) != 0
}

// SetDrxl Message stored to Dedicated Rx Buffer Interrupt Line
func (r *RegisterIlsType) SetDrxl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldDrxlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldDrxlMask)
	}
}

const (
	RegisterIlsFieldBeclShift = 20
	RegisterIlsFieldBeclMask  = 0x100000
)

// GetBecl Bit Error Corrected Interrupt Line
func (r *RegisterIlsType) GetBecl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldBeclMask) != 0
}

// SetBecl Bit Error Corrected Interrupt Line
func (r *RegisterIlsType) SetBecl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldBeclMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldBeclMask)
	}
}

const (
	RegisterIlsFieldBeulShift = 21
	RegisterIlsFieldBeulMask  = 0x200000
)

// GetBeul Bit Error Uncorrected Interrupt Line
func (r *RegisterIlsType) GetBeul() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldBeulMask) != 0
}

// SetBeul Bit Error Uncorrected Interrupt Line
func (r *RegisterIlsType) SetBeul(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldBeulMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldBeulMask)
	}
}

const (
	RegisterIlsFieldElolShift = 22
	RegisterIlsFieldElolMask  = 0x400000
)

// GetElol Error Logging Overflow Interrupt Line
func (r *RegisterIlsType) GetElol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldElolMask) != 0
}

// SetElol Error Logging Overflow Interrupt Line
func (r *RegisterIlsType) SetElol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldElolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldElolMask)
	}
}

const (
	RegisterIlsFieldEplShift = 23
	RegisterIlsFieldEplMask  = 0x800000
)

// GetEpl Error Passive Interrupt Line
func (r *RegisterIlsType) GetEpl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldEplMask) != 0
}

// SetEpl Error Passive Interrupt Line
func (r *RegisterIlsType) SetEpl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldEplMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldEplMask)
	}
}

const (
	RegisterIlsFieldEwlShift = 24
	RegisterIlsFieldEwlMask  = 0x1000000
)

// GetEwl Warning Status Interrupt Line
func (r *RegisterIlsType) GetEwl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldEwlMask) != 0
}

// SetEwl Warning Status Interrupt Line
func (r *RegisterIlsType) SetEwl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldEwlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldEwlMask)
	}
}

const (
	RegisterIlsFieldBolShift = 25
	RegisterIlsFieldBolMask  = 0x2000000
)

// GetBol Bus_Off Status Interrupt Line
func (r *RegisterIlsType) GetBol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldBolMask) != 0
}

// SetBol Bus_Off Status Interrupt Line
func (r *RegisterIlsType) SetBol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldBolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldBolMask)
	}
}

const (
	RegisterIlsFieldWdilShift = 26
	RegisterIlsFieldWdilMask  = 0x4000000
)

// GetWdil Watchdog Interrupt Interrupt Line
func (r *RegisterIlsType) GetWdil() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldWdilMask) != 0
}

// SetWdil Watchdog Interrupt Interrupt Line
func (r *RegisterIlsType) SetWdil(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldWdilMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldWdilMask)
	}
}

const (
	RegisterIlsFieldPealShift = 27
	RegisterIlsFieldPealMask  = 0x8000000
)

// GetPeal Protocol Error in Arbitration Phase Line
func (r *RegisterIlsType) GetPeal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldPealMask) != 0
}

// SetPeal Protocol Error in Arbitration Phase Line
func (r *RegisterIlsType) SetPeal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldPealMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldPealMask)
	}
}

const (
	RegisterIlsFieldPedlShift = 28
	RegisterIlsFieldPedlMask  = 0x10000000
)

// GetPedl Protocol Error in Data Phase Line
func (r *RegisterIlsType) GetPedl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldPedlMask) != 0
}

// SetPedl Protocol Error in Data Phase Line
func (r *RegisterIlsType) SetPedl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldPedlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldPedlMask)
	}
}

const (
	RegisterIlsFieldAralShift = 29
	RegisterIlsFieldAralMask  = 0x20000000
)

// GetAral Access to Reserved Address Line
func (r *RegisterIlsType) GetAral() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIlsFieldAralMask) != 0
}

// SetAral Access to Reserved Address Line
func (r *RegisterIlsType) SetAral(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIlsFieldAralMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIlsFieldAralMask)
	}
}

// RegisterIleType Interrupt Line Enable
type RegisterIleType uint32

func (r *RegisterIleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIleFieldEint0Shift = 0
	RegisterIleFieldEint0Mask  = 0x1
)

// GetEint0 Enable Interrupt Line 0
func (r *RegisterIleType) GetEint0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIleFieldEint0Mask) != 0
}

// SetEint0 Enable Interrupt Line 0
func (r *RegisterIleType) SetEint0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIleFieldEint0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIleFieldEint0Mask)
	}
}

const (
	RegisterIleFieldEint1Shift = 1
	RegisterIleFieldEint1Mask  = 0x2
)

// GetEint1 Enable Interrupt Line 1
func (r *RegisterIleType) GetEint1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIleFieldEint1Mask) != 0
}

// SetEint1 Enable Interrupt Line 1
func (r *RegisterIleType) SetEint1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIleFieldEint1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIleFieldEint1Mask)
	}
}

// RegisterGfcType Global Filter Configuration
type RegisterGfcType uint32

func (r *RegisterGfcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGfcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGfcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGfcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGfcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGfcFieldRrfeShift = 0
	RegisterGfcFieldRrfeMask  = 0x1
)

// GetRrfe Reject Remote Frames Extended
func (r *RegisterGfcType) GetRrfe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGfcFieldRrfeMask) != 0
}

// SetRrfe Reject Remote Frames Extended
func (r *RegisterGfcType) SetRrfe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGfcFieldRrfeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGfcFieldRrfeMask)
	}
}

const (
	RegisterGfcFieldRrfsShift = 1
	RegisterGfcFieldRrfsMask  = 0x2
)

// GetRrfs Reject Remote Frames Standard
func (r *RegisterGfcType) GetRrfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGfcFieldRrfsMask) != 0
}

// SetRrfs Reject Remote Frames Standard
func (r *RegisterGfcType) SetRrfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGfcFieldRrfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGfcFieldRrfsMask)
	}
}

type RegisterGfcFieldAnfeEnumType uint8

const (
	// RegisterGfcFieldAnfeEnumRxf0 Accept in Rx FIFO 0
	RegisterGfcFieldAnfeEnumRxf0 RegisterGfcFieldAnfeEnumType = 0x0

	// RegisterGfcFieldAnfeEnumRxf1 Accept in Rx FIFO 1
	RegisterGfcFieldAnfeEnumRxf1 RegisterGfcFieldAnfeEnumType = 0x1

	// RegisterGfcFieldAnfeEnumReject Reject
	RegisterGfcFieldAnfeEnumReject RegisterGfcFieldAnfeEnumType = 0x2

	RegisterGfcFieldAnfeShift = 2
	RegisterGfcFieldAnfeMask  = 0xc
)

// GetAnfe Accept Non-matching Frames Extended
func (r *RegisterGfcType) GetAnfe() RegisterGfcFieldAnfeEnumType {
	return RegisterGfcFieldAnfeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGfcFieldAnfeMask) >> RegisterGfcFieldAnfeShift)
}

// SetAnfe Accept Non-matching Frames Extended
func (r *RegisterGfcType) SetAnfe(value RegisterGfcFieldAnfeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGfcFieldAnfeMask)|(uint32(value)<<RegisterGfcFieldAnfeShift))
}

type RegisterGfcFieldAnfsEnumType uint8

const (
	// RegisterGfcFieldAnfsEnumRxf0 Accept in Rx FIFO 0
	RegisterGfcFieldAnfsEnumRxf0 RegisterGfcFieldAnfsEnumType = 0x0

	// RegisterGfcFieldAnfsEnumRxf1 Accept in Rx FIFO 1
	RegisterGfcFieldAnfsEnumRxf1 RegisterGfcFieldAnfsEnumType = 0x1

	// RegisterGfcFieldAnfsEnumReject Reject
	RegisterGfcFieldAnfsEnumReject RegisterGfcFieldAnfsEnumType = 0x2

	RegisterGfcFieldAnfsShift = 4
	RegisterGfcFieldAnfsMask  = 0x30
)

// GetAnfs Accept Non-matching Frames Standard
func (r *RegisterGfcType) GetAnfs() RegisterGfcFieldAnfsEnumType {
	return RegisterGfcFieldAnfsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGfcFieldAnfsMask) >> RegisterGfcFieldAnfsShift)
}

// SetAnfs Accept Non-matching Frames Standard
func (r *RegisterGfcType) SetAnfs(value RegisterGfcFieldAnfsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGfcFieldAnfsMask)|(uint32(value)<<RegisterGfcFieldAnfsShift))
}

// RegisterSidfcType Standard ID Filter Configuration
type RegisterSidfcType uint32

func (r *RegisterSidfcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSidfcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSidfcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSidfcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSidfcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSidfcFieldFlssaShift = 0
	RegisterSidfcFieldFlssaMask  = 0xffff
)

// GetFlssa Filter List Standard Start Address
func (r *RegisterSidfcType) GetFlssa() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSidfcFieldFlssaMask) >> RegisterSidfcFieldFlssaShift)
}

// SetFlssa Filter List Standard Start Address
func (r *RegisterSidfcType) SetFlssa(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSidfcFieldFlssaMask)|(uint32(value)<<RegisterSidfcFieldFlssaShift))
}

const (
	RegisterSidfcFieldLssShift = 16
	RegisterSidfcFieldLssMask  = 0xff0000
)

// GetLss List Size Standard
func (r *RegisterSidfcType) GetLss() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSidfcFieldLssMask) >> RegisterSidfcFieldLssShift)
}

// SetLss List Size Standard
func (r *RegisterSidfcType) SetLss(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSidfcFieldLssMask)|(uint32(value)<<RegisterSidfcFieldLssShift))
}

// RegisterXidfcType Extended ID Filter Configuration
type RegisterXidfcType uint32

func (r *RegisterXidfcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXidfcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXidfcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXidfcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXidfcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXidfcFieldFlesaShift = 0
	RegisterXidfcFieldFlesaMask  = 0xffff
)

// GetFlesa Filter List Extended Start Address
func (r *RegisterXidfcType) GetFlesa() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterXidfcFieldFlesaMask) >> RegisterXidfcFieldFlesaShift)
}

// SetFlesa Filter List Extended Start Address
func (r *RegisterXidfcType) SetFlesa(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXidfcFieldFlesaMask)|(uint32(value)<<RegisterXidfcFieldFlesaShift))
}

const (
	RegisterXidfcFieldLseShift = 16
	RegisterXidfcFieldLseMask  = 0x7f0000
)

// GetLse List Size Extended
func (r *RegisterXidfcType) GetLse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXidfcFieldLseMask) >> RegisterXidfcFieldLseShift)
}

// SetLse List Size Extended
func (r *RegisterXidfcType) SetLse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXidfcFieldLseMask)|(uint32(value)<<RegisterXidfcFieldLseShift))
}

// RegisterXidamType Extended ID AND Mask
type RegisterXidamType uint32

func (r *RegisterXidamType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXidamType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXidamType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXidamType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXidamType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXidamFieldEidmShift = 0
	RegisterXidamFieldEidmMask  = 0x1fffffff
)

// GetEidm Extended ID Mask
func (r *RegisterXidamType) GetEidm() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterXidamFieldEidmMask) >> RegisterXidamFieldEidmShift)
}

// SetEidm Extended ID Mask
func (r *RegisterXidamType) SetEidm(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXidamFieldEidmMask)|(uint32(value)<<RegisterXidamFieldEidmShift))
}

// RegisterHpmsType High Priority Message Status
type RegisterHpmsType uint32

func (r *RegisterHpmsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpmsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHpmsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHpmsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHpmsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHpmsFieldBidxShift = 0
	RegisterHpmsFieldBidxMask  = 0x3f
)

// GetBidx Buffer Index
func (r *RegisterHpmsType) GetBidx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHpmsFieldBidxMask) >> RegisterHpmsFieldBidxShift)
}

type RegisterHpmsFieldMsiEnumType uint8

const (
	// RegisterHpmsFieldMsiEnumNone No FIFO selected
	RegisterHpmsFieldMsiEnumNone RegisterHpmsFieldMsiEnumType = 0x0

	// RegisterHpmsFieldMsiEnumLost FIFO message lost
	RegisterHpmsFieldMsiEnumLost RegisterHpmsFieldMsiEnumType = 0x1

	// RegisterHpmsFieldMsiEnumFifo0 Message stored in FIFO 0
	RegisterHpmsFieldMsiEnumFifo0 RegisterHpmsFieldMsiEnumType = 0x2

	// RegisterHpmsFieldMsiEnumFifo1 Message stored in FIFO 1
	RegisterHpmsFieldMsiEnumFifo1 RegisterHpmsFieldMsiEnumType = 0x3

	RegisterHpmsFieldMsiShift = 6
	RegisterHpmsFieldMsiMask  = 0xc0
)

// GetMsi Message Storage Indicator
func (r *RegisterHpmsType) GetMsi() RegisterHpmsFieldMsiEnumType {
	return RegisterHpmsFieldMsiEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHpmsFieldMsiMask) >> RegisterHpmsFieldMsiShift)
}

const (
	RegisterHpmsFieldFidxShift = 8
	RegisterHpmsFieldFidxMask  = 0x7f00
)

// GetFidx Filter Index
func (r *RegisterHpmsType) GetFidx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHpmsFieldFidxMask) >> RegisterHpmsFieldFidxShift)
}

const (
	RegisterHpmsFieldFlstShift = 15
	RegisterHpmsFieldFlstMask  = 0x8000
)

// GetFlst Filter List
func (r *RegisterHpmsType) GetFlst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpmsFieldFlstMask) != 0
}

// RegisterNdat1Type New Data 1
type RegisterNdat1Type uint32

func (r *RegisterNdat1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNdat1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNdat1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNdat1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNdat1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNdat1FieldNd0Shift = 0
	RegisterNdat1FieldNd0Mask  = 0x1
)

// GetNd0 New Data 0
func (r *RegisterNdat1Type) GetNd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd0Mask) != 0
}

// SetNd0 New Data 0
func (r *RegisterNdat1Type) SetNd0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd0Mask)
	}
}

const (
	RegisterNdat1FieldNd1Shift = 1
	RegisterNdat1FieldNd1Mask  = 0x2
)

// GetNd1 New Data 1
func (r *RegisterNdat1Type) GetNd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd1Mask) != 0
}

// SetNd1 New Data 1
func (r *RegisterNdat1Type) SetNd1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd1Mask)
	}
}

const (
	RegisterNdat1FieldNd2Shift = 2
	RegisterNdat1FieldNd2Mask  = 0x4
)

// GetNd2 New Data 2
func (r *RegisterNdat1Type) GetNd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd2Mask) != 0
}

// SetNd2 New Data 2
func (r *RegisterNdat1Type) SetNd2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd2Mask)
	}
}

const (
	RegisterNdat1FieldNd3Shift = 3
	RegisterNdat1FieldNd3Mask  = 0x8
)

// GetNd3 New Data 3
func (r *RegisterNdat1Type) GetNd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd3Mask) != 0
}

// SetNd3 New Data 3
func (r *RegisterNdat1Type) SetNd3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd3Mask)
	}
}

const (
	RegisterNdat1FieldNd4Shift = 4
	RegisterNdat1FieldNd4Mask  = 0x10
)

// GetNd4 New Data 4
func (r *RegisterNdat1Type) GetNd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd4Mask) != 0
}

// SetNd4 New Data 4
func (r *RegisterNdat1Type) SetNd4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd4Mask)
	}
}

const (
	RegisterNdat1FieldNd5Shift = 5
	RegisterNdat1FieldNd5Mask  = 0x20
)

// GetNd5 New Data 5
func (r *RegisterNdat1Type) GetNd5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd5Mask) != 0
}

// SetNd5 New Data 5
func (r *RegisterNdat1Type) SetNd5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd5Mask)
	}
}

const (
	RegisterNdat1FieldNd6Shift = 6
	RegisterNdat1FieldNd6Mask  = 0x40
)

// GetNd6 New Data 6
func (r *RegisterNdat1Type) GetNd6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd6Mask) != 0
}

// SetNd6 New Data 6
func (r *RegisterNdat1Type) SetNd6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd6Mask)
	}
}

const (
	RegisterNdat1FieldNd7Shift = 7
	RegisterNdat1FieldNd7Mask  = 0x80
)

// GetNd7 New Data 7
func (r *RegisterNdat1Type) GetNd7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd7Mask) != 0
}

// SetNd7 New Data 7
func (r *RegisterNdat1Type) SetNd7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd7Mask)
	}
}

const (
	RegisterNdat1FieldNd8Shift = 8
	RegisterNdat1FieldNd8Mask  = 0x100
)

// GetNd8 New Data 8
func (r *RegisterNdat1Type) GetNd8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd8Mask) != 0
}

// SetNd8 New Data 8
func (r *RegisterNdat1Type) SetNd8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd8Mask)
	}
}

const (
	RegisterNdat1FieldNd9Shift = 9
	RegisterNdat1FieldNd9Mask  = 0x200
)

// GetNd9 New Data 9
func (r *RegisterNdat1Type) GetNd9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd9Mask) != 0
}

// SetNd9 New Data 9
func (r *RegisterNdat1Type) SetNd9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd9Mask)
	}
}

const (
	RegisterNdat1FieldNd10Shift = 10
	RegisterNdat1FieldNd10Mask  = 0x400
)

// GetNd10 New Data 10
func (r *RegisterNdat1Type) GetNd10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd10Mask) != 0
}

// SetNd10 New Data 10
func (r *RegisterNdat1Type) SetNd10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd10Mask)
	}
}

const (
	RegisterNdat1FieldNd11Shift = 11
	RegisterNdat1FieldNd11Mask  = 0x800
)

// GetNd11 New Data 11
func (r *RegisterNdat1Type) GetNd11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd11Mask) != 0
}

// SetNd11 New Data 11
func (r *RegisterNdat1Type) SetNd11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd11Mask)
	}
}

const (
	RegisterNdat1FieldNd12Shift = 12
	RegisterNdat1FieldNd12Mask  = 0x1000
)

// GetNd12 New Data 12
func (r *RegisterNdat1Type) GetNd12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd12Mask) != 0
}

// SetNd12 New Data 12
func (r *RegisterNdat1Type) SetNd12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd12Mask)
	}
}

const (
	RegisterNdat1FieldNd13Shift = 13
	RegisterNdat1FieldNd13Mask  = 0x2000
)

// GetNd13 New Data 13
func (r *RegisterNdat1Type) GetNd13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd13Mask) != 0
}

// SetNd13 New Data 13
func (r *RegisterNdat1Type) SetNd13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd13Mask)
	}
}

const (
	RegisterNdat1FieldNd14Shift = 14
	RegisterNdat1FieldNd14Mask  = 0x4000
)

// GetNd14 New Data 14
func (r *RegisterNdat1Type) GetNd14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd14Mask) != 0
}

// SetNd14 New Data 14
func (r *RegisterNdat1Type) SetNd14(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd14Mask)
	}
}

const (
	RegisterNdat1FieldNd15Shift = 15
	RegisterNdat1FieldNd15Mask  = 0x8000
)

// GetNd15 New Data 15
func (r *RegisterNdat1Type) GetNd15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd15Mask) != 0
}

// SetNd15 New Data 15
func (r *RegisterNdat1Type) SetNd15(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd15Mask)
	}
}

const (
	RegisterNdat1FieldNd16Shift = 16
	RegisterNdat1FieldNd16Mask  = 0x10000
)

// GetNd16 New Data 16
func (r *RegisterNdat1Type) GetNd16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd16Mask) != 0
}

// SetNd16 New Data 16
func (r *RegisterNdat1Type) SetNd16(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd16Mask)
	}
}

const (
	RegisterNdat1FieldNd17Shift = 17
	RegisterNdat1FieldNd17Mask  = 0x20000
)

// GetNd17 New Data 17
func (r *RegisterNdat1Type) GetNd17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd17Mask) != 0
}

// SetNd17 New Data 17
func (r *RegisterNdat1Type) SetNd17(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd17Mask)
	}
}

const (
	RegisterNdat1FieldNd18Shift = 18
	RegisterNdat1FieldNd18Mask  = 0x40000
)

// GetNd18 New Data 18
func (r *RegisterNdat1Type) GetNd18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd18Mask) != 0
}

// SetNd18 New Data 18
func (r *RegisterNdat1Type) SetNd18(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd18Mask)
	}
}

const (
	RegisterNdat1FieldNd19Shift = 19
	RegisterNdat1FieldNd19Mask  = 0x80000
)

// GetNd19 New Data 19
func (r *RegisterNdat1Type) GetNd19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd19Mask) != 0
}

// SetNd19 New Data 19
func (r *RegisterNdat1Type) SetNd19(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd19Mask)
	}
}

const (
	RegisterNdat1FieldNd20Shift = 20
	RegisterNdat1FieldNd20Mask  = 0x100000
)

// GetNd20 New Data 20
func (r *RegisterNdat1Type) GetNd20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd20Mask) != 0
}

// SetNd20 New Data 20
func (r *RegisterNdat1Type) SetNd20(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd20Mask)
	}
}

const (
	RegisterNdat1FieldNd21Shift = 21
	RegisterNdat1FieldNd21Mask  = 0x200000
)

// GetNd21 New Data 21
func (r *RegisterNdat1Type) GetNd21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd21Mask) != 0
}

// SetNd21 New Data 21
func (r *RegisterNdat1Type) SetNd21(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd21Mask)
	}
}

const (
	RegisterNdat1FieldNd22Shift = 22
	RegisterNdat1FieldNd22Mask  = 0x400000
)

// GetNd22 New Data 22
func (r *RegisterNdat1Type) GetNd22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd22Mask) != 0
}

// SetNd22 New Data 22
func (r *RegisterNdat1Type) SetNd22(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd22Mask)
	}
}

const (
	RegisterNdat1FieldNd23Shift = 23
	RegisterNdat1FieldNd23Mask  = 0x800000
)

// GetNd23 New Data 23
func (r *RegisterNdat1Type) GetNd23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd23Mask) != 0
}

// SetNd23 New Data 23
func (r *RegisterNdat1Type) SetNd23(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd23Mask)
	}
}

const (
	RegisterNdat1FieldNd24Shift = 24
	RegisterNdat1FieldNd24Mask  = 0x1000000
)

// GetNd24 New Data 24
func (r *RegisterNdat1Type) GetNd24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd24Mask) != 0
}

// SetNd24 New Data 24
func (r *RegisterNdat1Type) SetNd24(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd24Mask)
	}
}

const (
	RegisterNdat1FieldNd25Shift = 25
	RegisterNdat1FieldNd25Mask  = 0x2000000
)

// GetNd25 New Data 25
func (r *RegisterNdat1Type) GetNd25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd25Mask) != 0
}

// SetNd25 New Data 25
func (r *RegisterNdat1Type) SetNd25(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd25Mask)
	}
}

const (
	RegisterNdat1FieldNd26Shift = 26
	RegisterNdat1FieldNd26Mask  = 0x4000000
)

// GetNd26 New Data 26
func (r *RegisterNdat1Type) GetNd26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd26Mask) != 0
}

// SetNd26 New Data 26
func (r *RegisterNdat1Type) SetNd26(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd26Mask)
	}
}

const (
	RegisterNdat1FieldNd27Shift = 27
	RegisterNdat1FieldNd27Mask  = 0x8000000
)

// GetNd27 New Data 27
func (r *RegisterNdat1Type) GetNd27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd27Mask) != 0
}

// SetNd27 New Data 27
func (r *RegisterNdat1Type) SetNd27(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd27Mask)
	}
}

const (
	RegisterNdat1FieldNd28Shift = 28
	RegisterNdat1FieldNd28Mask  = 0x10000000
)

// GetNd28 New Data 28
func (r *RegisterNdat1Type) GetNd28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd28Mask) != 0
}

// SetNd28 New Data 28
func (r *RegisterNdat1Type) SetNd28(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd28Mask)
	}
}

const (
	RegisterNdat1FieldNd29Shift = 29
	RegisterNdat1FieldNd29Mask  = 0x20000000
)

// GetNd29 New Data 29
func (r *RegisterNdat1Type) GetNd29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd29Mask) != 0
}

// SetNd29 New Data 29
func (r *RegisterNdat1Type) SetNd29(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd29Mask)
	}
}

const (
	RegisterNdat1FieldNd30Shift = 30
	RegisterNdat1FieldNd30Mask  = 0x40000000
)

// GetNd30 New Data 30
func (r *RegisterNdat1Type) GetNd30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd30Mask) != 0
}

// SetNd30 New Data 30
func (r *RegisterNdat1Type) SetNd30(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd30Mask)
	}
}

const (
	RegisterNdat1FieldNd31Shift = 31
	RegisterNdat1FieldNd31Mask  = 0x80000000
)

// GetNd31 New Data 31
func (r *RegisterNdat1Type) GetNd31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat1FieldNd31Mask) != 0
}

// SetNd31 New Data 31
func (r *RegisterNdat1Type) SetNd31(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat1FieldNd31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat1FieldNd31Mask)
	}
}

// RegisterNdat2Type New Data 2
type RegisterNdat2Type uint32

func (r *RegisterNdat2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNdat2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNdat2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNdat2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNdat2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNdat2FieldNd32Shift = 0
	RegisterNdat2FieldNd32Mask  = 0x1
)

// GetNd32 New Data 32
func (r *RegisterNdat2Type) GetNd32() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd32Mask) != 0
}

// SetNd32 New Data 32
func (r *RegisterNdat2Type) SetNd32(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd32Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd32Mask)
	}
}

const (
	RegisterNdat2FieldNd33Shift = 1
	RegisterNdat2FieldNd33Mask  = 0x2
)

// GetNd33 New Data 33
func (r *RegisterNdat2Type) GetNd33() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd33Mask) != 0
}

// SetNd33 New Data 33
func (r *RegisterNdat2Type) SetNd33(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd33Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd33Mask)
	}
}

const (
	RegisterNdat2FieldNd34Shift = 2
	RegisterNdat2FieldNd34Mask  = 0x4
)

// GetNd34 New Data 34
func (r *RegisterNdat2Type) GetNd34() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd34Mask) != 0
}

// SetNd34 New Data 34
func (r *RegisterNdat2Type) SetNd34(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd34Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd34Mask)
	}
}

const (
	RegisterNdat2FieldNd35Shift = 3
	RegisterNdat2FieldNd35Mask  = 0x8
)

// GetNd35 New Data 35
func (r *RegisterNdat2Type) GetNd35() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd35Mask) != 0
}

// SetNd35 New Data 35
func (r *RegisterNdat2Type) SetNd35(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd35Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd35Mask)
	}
}

const (
	RegisterNdat2FieldNd36Shift = 4
	RegisterNdat2FieldNd36Mask  = 0x10
)

// GetNd36 New Data 36
func (r *RegisterNdat2Type) GetNd36() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd36Mask) != 0
}

// SetNd36 New Data 36
func (r *RegisterNdat2Type) SetNd36(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd36Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd36Mask)
	}
}

const (
	RegisterNdat2FieldNd37Shift = 5
	RegisterNdat2FieldNd37Mask  = 0x20
)

// GetNd37 New Data 37
func (r *RegisterNdat2Type) GetNd37() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd37Mask) != 0
}

// SetNd37 New Data 37
func (r *RegisterNdat2Type) SetNd37(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd37Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd37Mask)
	}
}

const (
	RegisterNdat2FieldNd38Shift = 6
	RegisterNdat2FieldNd38Mask  = 0x40
)

// GetNd38 New Data 38
func (r *RegisterNdat2Type) GetNd38() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd38Mask) != 0
}

// SetNd38 New Data 38
func (r *RegisterNdat2Type) SetNd38(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd38Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd38Mask)
	}
}

const (
	RegisterNdat2FieldNd39Shift = 7
	RegisterNdat2FieldNd39Mask  = 0x80
)

// GetNd39 New Data 39
func (r *RegisterNdat2Type) GetNd39() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd39Mask) != 0
}

// SetNd39 New Data 39
func (r *RegisterNdat2Type) SetNd39(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd39Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd39Mask)
	}
}

const (
	RegisterNdat2FieldNd40Shift = 8
	RegisterNdat2FieldNd40Mask  = 0x100
)

// GetNd40 New Data 40
func (r *RegisterNdat2Type) GetNd40() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd40Mask) != 0
}

// SetNd40 New Data 40
func (r *RegisterNdat2Type) SetNd40(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd40Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd40Mask)
	}
}

const (
	RegisterNdat2FieldNd41Shift = 9
	RegisterNdat2FieldNd41Mask  = 0x200
)

// GetNd41 New Data 41
func (r *RegisterNdat2Type) GetNd41() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd41Mask) != 0
}

// SetNd41 New Data 41
func (r *RegisterNdat2Type) SetNd41(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd41Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd41Mask)
	}
}

const (
	RegisterNdat2FieldNd42Shift = 10
	RegisterNdat2FieldNd42Mask  = 0x400
)

// GetNd42 New Data 42
func (r *RegisterNdat2Type) GetNd42() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd42Mask) != 0
}

// SetNd42 New Data 42
func (r *RegisterNdat2Type) SetNd42(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd42Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd42Mask)
	}
}

const (
	RegisterNdat2FieldNd43Shift = 11
	RegisterNdat2FieldNd43Mask  = 0x800
)

// GetNd43 New Data 43
func (r *RegisterNdat2Type) GetNd43() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd43Mask) != 0
}

// SetNd43 New Data 43
func (r *RegisterNdat2Type) SetNd43(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd43Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd43Mask)
	}
}

const (
	RegisterNdat2FieldNd44Shift = 12
	RegisterNdat2FieldNd44Mask  = 0x1000
)

// GetNd44 New Data 44
func (r *RegisterNdat2Type) GetNd44() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd44Mask) != 0
}

// SetNd44 New Data 44
func (r *RegisterNdat2Type) SetNd44(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd44Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd44Mask)
	}
}

const (
	RegisterNdat2FieldNd45Shift = 13
	RegisterNdat2FieldNd45Mask  = 0x2000
)

// GetNd45 New Data 45
func (r *RegisterNdat2Type) GetNd45() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd45Mask) != 0
}

// SetNd45 New Data 45
func (r *RegisterNdat2Type) SetNd45(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd45Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd45Mask)
	}
}

const (
	RegisterNdat2FieldNd46Shift = 14
	RegisterNdat2FieldNd46Mask  = 0x4000
)

// GetNd46 New Data 46
func (r *RegisterNdat2Type) GetNd46() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd46Mask) != 0
}

// SetNd46 New Data 46
func (r *RegisterNdat2Type) SetNd46(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd46Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd46Mask)
	}
}

const (
	RegisterNdat2FieldNd47Shift = 15
	RegisterNdat2FieldNd47Mask  = 0x8000
)

// GetNd47 New Data 47
func (r *RegisterNdat2Type) GetNd47() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd47Mask) != 0
}

// SetNd47 New Data 47
func (r *RegisterNdat2Type) SetNd47(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd47Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd47Mask)
	}
}

const (
	RegisterNdat2FieldNd48Shift = 16
	RegisterNdat2FieldNd48Mask  = 0x10000
)

// GetNd48 New Data 48
func (r *RegisterNdat2Type) GetNd48() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd48Mask) != 0
}

// SetNd48 New Data 48
func (r *RegisterNdat2Type) SetNd48(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd48Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd48Mask)
	}
}

const (
	RegisterNdat2FieldNd49Shift = 17
	RegisterNdat2FieldNd49Mask  = 0x20000
)

// GetNd49 New Data 49
func (r *RegisterNdat2Type) GetNd49() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd49Mask) != 0
}

// SetNd49 New Data 49
func (r *RegisterNdat2Type) SetNd49(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd49Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd49Mask)
	}
}

const (
	RegisterNdat2FieldNd50Shift = 18
	RegisterNdat2FieldNd50Mask  = 0x40000
)

// GetNd50 New Data 50
func (r *RegisterNdat2Type) GetNd50() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd50Mask) != 0
}

// SetNd50 New Data 50
func (r *RegisterNdat2Type) SetNd50(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd50Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd50Mask)
	}
}

const (
	RegisterNdat2FieldNd51Shift = 19
	RegisterNdat2FieldNd51Mask  = 0x80000
)

// GetNd51 New Data 51
func (r *RegisterNdat2Type) GetNd51() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd51Mask) != 0
}

// SetNd51 New Data 51
func (r *RegisterNdat2Type) SetNd51(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd51Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd51Mask)
	}
}

const (
	RegisterNdat2FieldNd52Shift = 20
	RegisterNdat2FieldNd52Mask  = 0x100000
)

// GetNd52 New Data 52
func (r *RegisterNdat2Type) GetNd52() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd52Mask) != 0
}

// SetNd52 New Data 52
func (r *RegisterNdat2Type) SetNd52(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd52Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd52Mask)
	}
}

const (
	RegisterNdat2FieldNd53Shift = 21
	RegisterNdat2FieldNd53Mask  = 0x200000
)

// GetNd53 New Data 53
func (r *RegisterNdat2Type) GetNd53() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd53Mask) != 0
}

// SetNd53 New Data 53
func (r *RegisterNdat2Type) SetNd53(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd53Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd53Mask)
	}
}

const (
	RegisterNdat2FieldNd54Shift = 22
	RegisterNdat2FieldNd54Mask  = 0x400000
)

// GetNd54 New Data 54
func (r *RegisterNdat2Type) GetNd54() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd54Mask) != 0
}

// SetNd54 New Data 54
func (r *RegisterNdat2Type) SetNd54(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd54Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd54Mask)
	}
}

const (
	RegisterNdat2FieldNd55Shift = 23
	RegisterNdat2FieldNd55Mask  = 0x800000
)

// GetNd55 New Data 55
func (r *RegisterNdat2Type) GetNd55() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd55Mask) != 0
}

// SetNd55 New Data 55
func (r *RegisterNdat2Type) SetNd55(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd55Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd55Mask)
	}
}

const (
	RegisterNdat2FieldNd56Shift = 24
	RegisterNdat2FieldNd56Mask  = 0x1000000
)

// GetNd56 New Data 56
func (r *RegisterNdat2Type) GetNd56() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd56Mask) != 0
}

// SetNd56 New Data 56
func (r *RegisterNdat2Type) SetNd56(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd56Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd56Mask)
	}
}

const (
	RegisterNdat2FieldNd57Shift = 25
	RegisterNdat2FieldNd57Mask  = 0x2000000
)

// GetNd57 New Data 57
func (r *RegisterNdat2Type) GetNd57() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd57Mask) != 0
}

// SetNd57 New Data 57
func (r *RegisterNdat2Type) SetNd57(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd57Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd57Mask)
	}
}

const (
	RegisterNdat2FieldNd58Shift = 26
	RegisterNdat2FieldNd58Mask  = 0x4000000
)

// GetNd58 New Data 58
func (r *RegisterNdat2Type) GetNd58() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd58Mask) != 0
}

// SetNd58 New Data 58
func (r *RegisterNdat2Type) SetNd58(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd58Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd58Mask)
	}
}

const (
	RegisterNdat2FieldNd59Shift = 27
	RegisterNdat2FieldNd59Mask  = 0x8000000
)

// GetNd59 New Data 59
func (r *RegisterNdat2Type) GetNd59() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd59Mask) != 0
}

// SetNd59 New Data 59
func (r *RegisterNdat2Type) SetNd59(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd59Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd59Mask)
	}
}

const (
	RegisterNdat2FieldNd60Shift = 28
	RegisterNdat2FieldNd60Mask  = 0x10000000
)

// GetNd60 New Data 60
func (r *RegisterNdat2Type) GetNd60() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd60Mask) != 0
}

// SetNd60 New Data 60
func (r *RegisterNdat2Type) SetNd60(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd60Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd60Mask)
	}
}

const (
	RegisterNdat2FieldNd61Shift = 29
	RegisterNdat2FieldNd61Mask  = 0x20000000
)

// GetNd61 New Data 61
func (r *RegisterNdat2Type) GetNd61() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd61Mask) != 0
}

// SetNd61 New Data 61
func (r *RegisterNdat2Type) SetNd61(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd61Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd61Mask)
	}
}

const (
	RegisterNdat2FieldNd62Shift = 30
	RegisterNdat2FieldNd62Mask  = 0x40000000
)

// GetNd62 New Data 62
func (r *RegisterNdat2Type) GetNd62() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd62Mask) != 0
}

// SetNd62 New Data 62
func (r *RegisterNdat2Type) SetNd62(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd62Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd62Mask)
	}
}

const (
	RegisterNdat2FieldNd63Shift = 31
	RegisterNdat2FieldNd63Mask  = 0x80000000
)

// GetNd63 New Data 63
func (r *RegisterNdat2Type) GetNd63() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNdat2FieldNd63Mask) != 0
}

// SetNd63 New Data 63
func (r *RegisterNdat2Type) SetNd63(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNdat2FieldNd63Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNdat2FieldNd63Mask)
	}
}

// RegisterRxf0cType Rx FIFO 0 Configuration
type RegisterRxf0cType uint32

func (r *RegisterRxf0cType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf0cType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf0cType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf0cType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf0cType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf0cFieldF0saShift = 0
	RegisterRxf0cFieldF0saMask  = 0xffff
)

// GetF0sa Rx FIFO 0 Start Address
func (r *RegisterRxf0cType) GetF0sa() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0cFieldF0saMask) >> RegisterRxf0cFieldF0saShift)
}

// SetF0sa Rx FIFO 0 Start Address
func (r *RegisterRxf0cType) SetF0sa(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf0cFieldF0saMask)|(uint32(value)<<RegisterRxf0cFieldF0saShift))
}

const (
	RegisterRxf0cFieldF0sShift = 16
	RegisterRxf0cFieldF0sMask  = 0x7f0000
)

// GetF0s Rx FIFO 0 Size
func (r *RegisterRxf0cType) GetF0s() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0cFieldF0sMask) >> RegisterRxf0cFieldF0sShift)
}

// SetF0s Rx FIFO 0 Size
func (r *RegisterRxf0cType) SetF0s(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf0cFieldF0sMask)|(uint32(value)<<RegisterRxf0cFieldF0sShift))
}

const (
	RegisterRxf0cFieldF0wmShift = 24
	RegisterRxf0cFieldF0wmMask  = 0x7f000000
)

// GetF0wm Rx FIFO 0 Watermark
func (r *RegisterRxf0cType) GetF0wm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0cFieldF0wmMask) >> RegisterRxf0cFieldF0wmShift)
}

// SetF0wm Rx FIFO 0 Watermark
func (r *RegisterRxf0cType) SetF0wm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf0cFieldF0wmMask)|(uint32(value)<<RegisterRxf0cFieldF0wmShift))
}

const (
	RegisterRxf0cFieldF0omShift = 31
	RegisterRxf0cFieldF0omMask  = 0x80000000
)

// GetF0om FIFO 0 Operation Mode
func (r *RegisterRxf0cType) GetF0om() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxf0cFieldF0omMask) != 0
}

// SetF0om FIFO 0 Operation Mode
func (r *RegisterRxf0cType) SetF0om(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxf0cFieldF0omMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxf0cFieldF0omMask)
	}
}

// RegisterRxf0sType Rx FIFO 0 Status
type RegisterRxf0sType uint32

func (r *RegisterRxf0sType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf0sType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf0sType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf0sType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf0sType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf0sFieldF0flShift = 0
	RegisterRxf0sFieldF0flMask  = 0x7f
)

// GetF0fl Rx FIFO 0 Fill Level
func (r *RegisterRxf0sType) GetF0fl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0sFieldF0flMask) >> RegisterRxf0sFieldF0flShift)
}

const (
	RegisterRxf0sFieldF0giShift = 8
	RegisterRxf0sFieldF0giMask  = 0x3f00
)

// GetF0gi Rx FIFO 0 Get Index
func (r *RegisterRxf0sType) GetF0gi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0sFieldF0giMask) >> RegisterRxf0sFieldF0giShift)
}

const (
	RegisterRxf0sFieldF0piShift = 16
	RegisterRxf0sFieldF0piMask  = 0x3f0000
)

// GetF0pi Rx FIFO 0 Put Index
func (r *RegisterRxf0sType) GetF0pi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0sFieldF0piMask) >> RegisterRxf0sFieldF0piShift)
}

const (
	RegisterRxf0sFieldF0fShift = 24
	RegisterRxf0sFieldF0fMask  = 0x1000000
)

// GetF0f Rx FIFO 0 Full
func (r *RegisterRxf0sType) GetF0f() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxf0sFieldF0fMask) != 0
}

const (
	RegisterRxf0sFieldRf0lShift = 25
	RegisterRxf0sFieldRf0lMask  = 0x2000000
)

// GetRf0l Rx FIFO 0 Message Lost
func (r *RegisterRxf0sType) GetRf0l() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxf0sFieldRf0lMask) != 0
}

// RegisterRxf0aType Rx FIFO 0 Acknowledge
type RegisterRxf0aType uint32

func (r *RegisterRxf0aType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf0aType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf0aType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf0aType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf0aType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf0aFieldF0aiShift = 0
	RegisterRxf0aFieldF0aiMask  = 0x3f
)

// GetF0ai Rx FIFO 0 Acknowledge Index
func (r *RegisterRxf0aType) GetF0ai() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0aFieldF0aiMask) >> RegisterRxf0aFieldF0aiShift)
}

// SetF0ai Rx FIFO 0 Acknowledge Index
func (r *RegisterRxf0aType) SetF0ai(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf0aFieldF0aiMask)|(uint32(value)<<RegisterRxf0aFieldF0aiShift))
}

// RegisterRxbcType Rx Buffer Configuration
type RegisterRxbcType uint32

func (r *RegisterRxbcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxbcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxbcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxbcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxbcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxbcFieldRbsaShift = 0
	RegisterRxbcFieldRbsaMask  = 0xffff
)

// GetRbsa Rx Buffer Start Address
func (r *RegisterRxbcType) GetRbsa() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxbcFieldRbsaMask) >> RegisterRxbcFieldRbsaShift)
}

// SetRbsa Rx Buffer Start Address
func (r *RegisterRxbcType) SetRbsa(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxbcFieldRbsaMask)|(uint32(value)<<RegisterRxbcFieldRbsaShift))
}

// RegisterRxf1cType Rx FIFO 1 Configuration
type RegisterRxf1cType uint32

func (r *RegisterRxf1cType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf1cType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf1cType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf1cType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf1cType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf1cFieldF1saShift = 0
	RegisterRxf1cFieldF1saMask  = 0xffff
)

// GetF1sa Rx FIFO 1 Start Address
func (r *RegisterRxf1cType) GetF1sa() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1cFieldF1saMask) >> RegisterRxf1cFieldF1saShift)
}

// SetF1sa Rx FIFO 1 Start Address
func (r *RegisterRxf1cType) SetF1sa(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf1cFieldF1saMask)|(uint32(value)<<RegisterRxf1cFieldF1saShift))
}

const (
	RegisterRxf1cFieldF1sShift = 16
	RegisterRxf1cFieldF1sMask  = 0x7f0000
)

// GetF1s Rx FIFO 1 Size
func (r *RegisterRxf1cType) GetF1s() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1cFieldF1sMask) >> RegisterRxf1cFieldF1sShift)
}

// SetF1s Rx FIFO 1 Size
func (r *RegisterRxf1cType) SetF1s(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf1cFieldF1sMask)|(uint32(value)<<RegisterRxf1cFieldF1sShift))
}

const (
	RegisterRxf1cFieldF1wmShift = 24
	RegisterRxf1cFieldF1wmMask  = 0x7f000000
)

// GetF1wm Rx FIFO 1 Watermark
func (r *RegisterRxf1cType) GetF1wm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1cFieldF1wmMask) >> RegisterRxf1cFieldF1wmShift)
}

// SetF1wm Rx FIFO 1 Watermark
func (r *RegisterRxf1cType) SetF1wm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf1cFieldF1wmMask)|(uint32(value)<<RegisterRxf1cFieldF1wmShift))
}

const (
	RegisterRxf1cFieldF1omShift = 31
	RegisterRxf1cFieldF1omMask  = 0x80000000
)

// GetF1om FIFO 1 Operation Mode
func (r *RegisterRxf1cType) GetF1om() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxf1cFieldF1omMask) != 0
}

// SetF1om FIFO 1 Operation Mode
func (r *RegisterRxf1cType) SetF1om(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxf1cFieldF1omMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxf1cFieldF1omMask)
	}
}

// RegisterRxf1sType Rx FIFO 1 Status
type RegisterRxf1sType uint32

func (r *RegisterRxf1sType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf1sType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf1sType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf1sType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf1sType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf1sFieldF1flShift = 0
	RegisterRxf1sFieldF1flMask  = 0x7f
)

// GetF1fl Rx FIFO 1 Fill Level
func (r *RegisterRxf1sType) GetF1fl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1sFieldF1flMask) >> RegisterRxf1sFieldF1flShift)
}

const (
	RegisterRxf1sFieldF1giShift = 8
	RegisterRxf1sFieldF1giMask  = 0x3f00
)

// GetF1gi Rx FIFO 1 Get Index
func (r *RegisterRxf1sType) GetF1gi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1sFieldF1giMask) >> RegisterRxf1sFieldF1giShift)
}

const (
	RegisterRxf1sFieldF1piShift = 16
	RegisterRxf1sFieldF1piMask  = 0x3f0000
)

// GetF1pi Rx FIFO 1 Put Index
func (r *RegisterRxf1sType) GetF1pi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1sFieldF1piMask) >> RegisterRxf1sFieldF1piShift)
}

const (
	RegisterRxf1sFieldF1fShift = 24
	RegisterRxf1sFieldF1fMask  = 0x1000000
)

// GetF1f Rx FIFO 1 Full
func (r *RegisterRxf1sType) GetF1f() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxf1sFieldF1fMask) != 0
}

const (
	RegisterRxf1sFieldRf1lShift = 25
	RegisterRxf1sFieldRf1lMask  = 0x2000000
)

// GetRf1l Rx FIFO 1 Message Lost
func (r *RegisterRxf1sType) GetRf1l() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxf1sFieldRf1lMask) != 0
}

type RegisterRxf1sFieldDmsEnumType uint8

const (
	// RegisterRxf1sFieldDmsEnumIdle Idle state
	RegisterRxf1sFieldDmsEnumIdle RegisterRxf1sFieldDmsEnumType = 0x0

	// RegisterRxf1sFieldDmsEnumDbga Debug message A received
	RegisterRxf1sFieldDmsEnumDbga RegisterRxf1sFieldDmsEnumType = 0x1

	// RegisterRxf1sFieldDmsEnumDbgb Debug message A/B received
	RegisterRxf1sFieldDmsEnumDbgb RegisterRxf1sFieldDmsEnumType = 0x2

	// RegisterRxf1sFieldDmsEnumDbgc Debug message A/B/C received, DMA request set
	RegisterRxf1sFieldDmsEnumDbgc RegisterRxf1sFieldDmsEnumType = 0x3

	RegisterRxf1sFieldDmsShift = 30
	RegisterRxf1sFieldDmsMask  = 0xc0000000
)

// GetDms Debug Message Status
func (r *RegisterRxf1sType) GetDms() RegisterRxf1sFieldDmsEnumType {
	return RegisterRxf1sFieldDmsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1sFieldDmsMask) >> RegisterRxf1sFieldDmsShift)
}

// RegisterRxf1aType Rx FIFO 1 Acknowledge
type RegisterRxf1aType uint32

func (r *RegisterRxf1aType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf1aType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf1aType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf1aType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf1aType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf1aFieldF1aiShift = 0
	RegisterRxf1aFieldF1aiMask  = 0x3f
)

// GetF1ai Rx FIFO 1 Acknowledge Index
func (r *RegisterRxf1aType) GetF1ai() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1aFieldF1aiMask) >> RegisterRxf1aFieldF1aiShift)
}

// SetF1ai Rx FIFO 1 Acknowledge Index
func (r *RegisterRxf1aType) SetF1ai(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf1aFieldF1aiMask)|(uint32(value)<<RegisterRxf1aFieldF1aiShift))
}

// RegisterRxescType Rx Buffer / FIFO Element Size Configuration
type RegisterRxescType uint32

func (r *RegisterRxescType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxescType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxescType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxescType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxescType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRxescFieldF0dsEnumType uint8

const (
	// RegisterRxescFieldF0dsEnumData8 8 byte data field
	RegisterRxescFieldF0dsEnumData8 RegisterRxescFieldF0dsEnumType = 0x0

	// RegisterRxescFieldF0dsEnumData12 12 byte data field
	RegisterRxescFieldF0dsEnumData12 RegisterRxescFieldF0dsEnumType = 0x1

	// RegisterRxescFieldF0dsEnumData16 16 byte data field
	RegisterRxescFieldF0dsEnumData16 RegisterRxescFieldF0dsEnumType = 0x2

	// RegisterRxescFieldF0dsEnumData20 20 byte data field
	RegisterRxescFieldF0dsEnumData20 RegisterRxescFieldF0dsEnumType = 0x3

	// RegisterRxescFieldF0dsEnumData24 24 byte data field
	RegisterRxescFieldF0dsEnumData24 RegisterRxescFieldF0dsEnumType = 0x4

	// RegisterRxescFieldF0dsEnumData32 32 byte data field
	RegisterRxescFieldF0dsEnumData32 RegisterRxescFieldF0dsEnumType = 0x5

	// RegisterRxescFieldF0dsEnumData48 48 byte data field
	RegisterRxescFieldF0dsEnumData48 RegisterRxescFieldF0dsEnumType = 0x6

	// RegisterRxescFieldF0dsEnumData64 64 byte data field
	RegisterRxescFieldF0dsEnumData64 RegisterRxescFieldF0dsEnumType = 0x7

	RegisterRxescFieldF0dsShift = 0
	RegisterRxescFieldF0dsMask  = 0x7
)

// GetF0ds Rx FIFO 0 Data Field Size
func (r *RegisterRxescType) GetF0ds() RegisterRxescFieldF0dsEnumType {
	return RegisterRxescFieldF0dsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRxescFieldF0dsMask) >> RegisterRxescFieldF0dsShift)
}

// SetF0ds Rx FIFO 0 Data Field Size
func (r *RegisterRxescType) SetF0ds(value RegisterRxescFieldF0dsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxescFieldF0dsMask)|(uint32(value)<<RegisterRxescFieldF0dsShift))
}

type RegisterRxescFieldF1dsEnumType uint8

const (
	// RegisterRxescFieldF1dsEnumData8 8 byte data field
	RegisterRxescFieldF1dsEnumData8 RegisterRxescFieldF1dsEnumType = 0x0

	// RegisterRxescFieldF1dsEnumData12 12 byte data field
	RegisterRxescFieldF1dsEnumData12 RegisterRxescFieldF1dsEnumType = 0x1

	// RegisterRxescFieldF1dsEnumData16 16 byte data field
	RegisterRxescFieldF1dsEnumData16 RegisterRxescFieldF1dsEnumType = 0x2

	// RegisterRxescFieldF1dsEnumData20 20 byte data field
	RegisterRxescFieldF1dsEnumData20 RegisterRxescFieldF1dsEnumType = 0x3

	// RegisterRxescFieldF1dsEnumData24 24 byte data field
	RegisterRxescFieldF1dsEnumData24 RegisterRxescFieldF1dsEnumType = 0x4

	// RegisterRxescFieldF1dsEnumData32 32 byte data field
	RegisterRxescFieldF1dsEnumData32 RegisterRxescFieldF1dsEnumType = 0x5

	// RegisterRxescFieldF1dsEnumData48 48 byte data field
	RegisterRxescFieldF1dsEnumData48 RegisterRxescFieldF1dsEnumType = 0x6

	// RegisterRxescFieldF1dsEnumData64 64 byte data field
	RegisterRxescFieldF1dsEnumData64 RegisterRxescFieldF1dsEnumType = 0x7

	RegisterRxescFieldF1dsShift = 4
	RegisterRxescFieldF1dsMask  = 0x70
)

// GetF1ds Rx FIFO 1 Data Field Size
func (r *RegisterRxescType) GetF1ds() RegisterRxescFieldF1dsEnumType {
	return RegisterRxescFieldF1dsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRxescFieldF1dsMask) >> RegisterRxescFieldF1dsShift)
}

// SetF1ds Rx FIFO 1 Data Field Size
func (r *RegisterRxescType) SetF1ds(value RegisterRxescFieldF1dsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxescFieldF1dsMask)|(uint32(value)<<RegisterRxescFieldF1dsShift))
}

type RegisterRxescFieldRbdsEnumType uint8

const (
	// RegisterRxescFieldRbdsEnumData8 8 byte data field
	RegisterRxescFieldRbdsEnumData8 RegisterRxescFieldRbdsEnumType = 0x0

	// RegisterRxescFieldRbdsEnumData12 12 byte data field
	RegisterRxescFieldRbdsEnumData12 RegisterRxescFieldRbdsEnumType = 0x1

	// RegisterRxescFieldRbdsEnumData16 16 byte data field
	RegisterRxescFieldRbdsEnumData16 RegisterRxescFieldRbdsEnumType = 0x2

	// RegisterRxescFieldRbdsEnumData20 20 byte data field
	RegisterRxescFieldRbdsEnumData20 RegisterRxescFieldRbdsEnumType = 0x3

	// RegisterRxescFieldRbdsEnumData24 24 byte data field
	RegisterRxescFieldRbdsEnumData24 RegisterRxescFieldRbdsEnumType = 0x4

	// RegisterRxescFieldRbdsEnumData32 32 byte data field
	RegisterRxescFieldRbdsEnumData32 RegisterRxescFieldRbdsEnumType = 0x5

	// RegisterRxescFieldRbdsEnumData48 48 byte data field
	RegisterRxescFieldRbdsEnumData48 RegisterRxescFieldRbdsEnumType = 0x6

	// RegisterRxescFieldRbdsEnumData64 64 byte data field
	RegisterRxescFieldRbdsEnumData64 RegisterRxescFieldRbdsEnumType = 0x7

	RegisterRxescFieldRbdsShift = 8
	RegisterRxescFieldRbdsMask  = 0x700
)

// GetRbds Rx Buffer Data Field Size
func (r *RegisterRxescType) GetRbds() RegisterRxescFieldRbdsEnumType {
	return RegisterRxescFieldRbdsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRxescFieldRbdsMask) >> RegisterRxescFieldRbdsShift)
}

// SetRbds Rx Buffer Data Field Size
func (r *RegisterRxescType) SetRbds(value RegisterRxescFieldRbdsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxescFieldRbdsMask)|(uint32(value)<<RegisterRxescFieldRbdsShift))
}

// RegisterTxbcType Tx Buffer Configuration
type RegisterTxbcType uint32

func (r *RegisterTxbcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxbcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxbcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxbcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxbcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxbcFieldTbsaShift = 0
	RegisterTxbcFieldTbsaMask  = 0xffff
)

// GetTbsa Tx Buffers Start Address
func (r *RegisterTxbcType) GetTbsa() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxbcFieldTbsaMask) >> RegisterTxbcFieldTbsaShift)
}

// SetTbsa Tx Buffers Start Address
func (r *RegisterTxbcType) SetTbsa(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxbcFieldTbsaMask)|(uint32(value)<<RegisterTxbcFieldTbsaShift))
}

const (
	RegisterTxbcFieldNdtbShift = 16
	RegisterTxbcFieldNdtbMask  = 0x3f0000
)

// GetNdtb Number of Dedicated Transmit Buffers
func (r *RegisterTxbcType) GetNdtb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxbcFieldNdtbMask) >> RegisterTxbcFieldNdtbShift)
}

// SetNdtb Number of Dedicated Transmit Buffers
func (r *RegisterTxbcType) SetNdtb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxbcFieldNdtbMask)|(uint32(value)<<RegisterTxbcFieldNdtbShift))
}

const (
	RegisterTxbcFieldTfqsShift = 24
	RegisterTxbcFieldTfqsMask  = 0x3f000000
)

// GetTfqs Transmit FIFO/Queue Size
func (r *RegisterTxbcType) GetTfqs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxbcFieldTfqsMask) >> RegisterTxbcFieldTfqsShift)
}

// SetTfqs Transmit FIFO/Queue Size
func (r *RegisterTxbcType) SetTfqs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxbcFieldTfqsMask)|(uint32(value)<<RegisterTxbcFieldTfqsShift))
}

const (
	RegisterTxbcFieldTfqmShift = 30
	RegisterTxbcFieldTfqmMask  = 0x40000000
)

// GetTfqm Tx FIFO/Queue Mode
func (r *RegisterTxbcType) GetTfqm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcFieldTfqmMask) != 0
}

// SetTfqm Tx FIFO/Queue Mode
func (r *RegisterTxbcType) SetTfqm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcFieldTfqmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcFieldTfqmMask)
	}
}

// RegisterTxfqsType Tx FIFO / Queue Status
type RegisterTxfqsType uint32

func (r *RegisterTxfqsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxfqsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxfqsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxfqsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxfqsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxfqsFieldTfflShift = 0
	RegisterTxfqsFieldTfflMask  = 0x3f
)

// GetTffl Tx FIFO Free Level
func (r *RegisterTxfqsType) GetTffl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxfqsFieldTfflMask) >> RegisterTxfqsFieldTfflShift)
}

const (
	RegisterTxfqsFieldTfgiShift = 8
	RegisterTxfqsFieldTfgiMask  = 0x1f00
)

// GetTfgi Tx FIFO Get Index
func (r *RegisterTxfqsType) GetTfgi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxfqsFieldTfgiMask) >> RegisterTxfqsFieldTfgiShift)
}

const (
	RegisterTxfqsFieldTfqpiShift = 16
	RegisterTxfqsFieldTfqpiMask  = 0x1f0000
)

// GetTfqpi Tx FIFO/Queue Put Index
func (r *RegisterTxfqsType) GetTfqpi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxfqsFieldTfqpiMask) >> RegisterTxfqsFieldTfqpiShift)
}

const (
	RegisterTxfqsFieldTfqfShift = 21
	RegisterTxfqsFieldTfqfMask  = 0x200000
)

// GetTfqf Tx FIFO/Queue Full
func (r *RegisterTxfqsType) GetTfqf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxfqsFieldTfqfMask) != 0
}

// RegisterTxescType Tx Buffer Element Size Configuration
type RegisterTxescType uint32

func (r *RegisterTxescType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxescType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxescType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxescType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxescType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTxescFieldTbdsEnumType uint8

const (
	// RegisterTxescFieldTbdsEnumData8 8 byte data field
	RegisterTxescFieldTbdsEnumData8 RegisterTxescFieldTbdsEnumType = 0x0

	// RegisterTxescFieldTbdsEnumData12 12 byte data field
	RegisterTxescFieldTbdsEnumData12 RegisterTxescFieldTbdsEnumType = 0x1

	// RegisterTxescFieldTbdsEnumData16 16 byte data field
	RegisterTxescFieldTbdsEnumData16 RegisterTxescFieldTbdsEnumType = 0x2

	// RegisterTxescFieldTbdsEnumData20 20 byte data field
	RegisterTxescFieldTbdsEnumData20 RegisterTxescFieldTbdsEnumType = 0x3

	// RegisterTxescFieldTbdsEnumData24 24 byte data field
	RegisterTxescFieldTbdsEnumData24 RegisterTxescFieldTbdsEnumType = 0x4

	// RegisterTxescFieldTbdsEnumData32 32 byte data field
	RegisterTxescFieldTbdsEnumData32 RegisterTxescFieldTbdsEnumType = 0x5

	// RegisterTxescFieldTbdsEnumData48 48 byte data field
	RegisterTxescFieldTbdsEnumData48 RegisterTxescFieldTbdsEnumType = 0x6

	// RegisterTxescFieldTbdsEnumData64 64 byte data field
	RegisterTxescFieldTbdsEnumData64 RegisterTxescFieldTbdsEnumType = 0x7

	RegisterTxescFieldTbdsShift = 0
	RegisterTxescFieldTbdsMask  = 0x7
)

// GetTbds Tx Buffer Data Field Size
func (r *RegisterTxescType) GetTbds() RegisterTxescFieldTbdsEnumType {
	return RegisterTxescFieldTbdsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTxescFieldTbdsMask) >> RegisterTxescFieldTbdsShift)
}

// SetTbds Tx Buffer Data Field Size
func (r *RegisterTxescType) SetTbds(value RegisterTxescFieldTbdsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxescFieldTbdsMask)|(uint32(value)<<RegisterTxescFieldTbdsShift))
}

// RegisterTxbrpType Tx Buffer Request Pending
type RegisterTxbrpType uint32

func (r *RegisterTxbrpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxbrpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxbrpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxbrpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxbrpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxbrpFieldTrp0Shift = 0
	RegisterTxbrpFieldTrp0Mask  = 0x1
)

// GetTrp0 Transmission Request Pending 0
func (r *RegisterTxbrpType) GetTrp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp0Mask) != 0
}

const (
	RegisterTxbrpFieldTrp1Shift = 1
	RegisterTxbrpFieldTrp1Mask  = 0x2
)

// GetTrp1 Transmission Request Pending 1
func (r *RegisterTxbrpType) GetTrp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp1Mask) != 0
}

const (
	RegisterTxbrpFieldTrp2Shift = 2
	RegisterTxbrpFieldTrp2Mask  = 0x4
)

// GetTrp2 Transmission Request Pending 2
func (r *RegisterTxbrpType) GetTrp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp2Mask) != 0
}

const (
	RegisterTxbrpFieldTrp3Shift = 3
	RegisterTxbrpFieldTrp3Mask  = 0x8
)

// GetTrp3 Transmission Request Pending 3
func (r *RegisterTxbrpType) GetTrp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp3Mask) != 0
}

const (
	RegisterTxbrpFieldTrp4Shift = 4
	RegisterTxbrpFieldTrp4Mask  = 0x10
)

// GetTrp4 Transmission Request Pending 4
func (r *RegisterTxbrpType) GetTrp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp4Mask) != 0
}

const (
	RegisterTxbrpFieldTrp5Shift = 5
	RegisterTxbrpFieldTrp5Mask  = 0x20
)

// GetTrp5 Transmission Request Pending 5
func (r *RegisterTxbrpType) GetTrp5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp5Mask) != 0
}

const (
	RegisterTxbrpFieldTrp6Shift = 6
	RegisterTxbrpFieldTrp6Mask  = 0x40
)

// GetTrp6 Transmission Request Pending 6
func (r *RegisterTxbrpType) GetTrp6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp6Mask) != 0
}

const (
	RegisterTxbrpFieldTrp7Shift = 7
	RegisterTxbrpFieldTrp7Mask  = 0x80
)

// GetTrp7 Transmission Request Pending 7
func (r *RegisterTxbrpType) GetTrp7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp7Mask) != 0
}

const (
	RegisterTxbrpFieldTrp8Shift = 8
	RegisterTxbrpFieldTrp8Mask  = 0x100
)

// GetTrp8 Transmission Request Pending 8
func (r *RegisterTxbrpType) GetTrp8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp8Mask) != 0
}

const (
	RegisterTxbrpFieldTrp9Shift = 9
	RegisterTxbrpFieldTrp9Mask  = 0x200
)

// GetTrp9 Transmission Request Pending 9
func (r *RegisterTxbrpType) GetTrp9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp9Mask) != 0
}

const (
	RegisterTxbrpFieldTrp10Shift = 10
	RegisterTxbrpFieldTrp10Mask  = 0x400
)

// GetTrp10 Transmission Request Pending 10
func (r *RegisterTxbrpType) GetTrp10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp10Mask) != 0
}

const (
	RegisterTxbrpFieldTrp11Shift = 11
	RegisterTxbrpFieldTrp11Mask  = 0x800
)

// GetTrp11 Transmission Request Pending 11
func (r *RegisterTxbrpType) GetTrp11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp11Mask) != 0
}

const (
	RegisterTxbrpFieldTrp12Shift = 12
	RegisterTxbrpFieldTrp12Mask  = 0x1000
)

// GetTrp12 Transmission Request Pending 12
func (r *RegisterTxbrpType) GetTrp12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp12Mask) != 0
}

const (
	RegisterTxbrpFieldTrp13Shift = 13
	RegisterTxbrpFieldTrp13Mask  = 0x2000
)

// GetTrp13 Transmission Request Pending 13
func (r *RegisterTxbrpType) GetTrp13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp13Mask) != 0
}

const (
	RegisterTxbrpFieldTrp14Shift = 14
	RegisterTxbrpFieldTrp14Mask  = 0x4000
)

// GetTrp14 Transmission Request Pending 14
func (r *RegisterTxbrpType) GetTrp14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp14Mask) != 0
}

const (
	RegisterTxbrpFieldTrp15Shift = 15
	RegisterTxbrpFieldTrp15Mask  = 0x8000
)

// GetTrp15 Transmission Request Pending 15
func (r *RegisterTxbrpType) GetTrp15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp15Mask) != 0
}

const (
	RegisterTxbrpFieldTrp16Shift = 16
	RegisterTxbrpFieldTrp16Mask  = 0x10000
)

// GetTrp16 Transmission Request Pending 16
func (r *RegisterTxbrpType) GetTrp16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp16Mask) != 0
}

const (
	RegisterTxbrpFieldTrp17Shift = 17
	RegisterTxbrpFieldTrp17Mask  = 0x20000
)

// GetTrp17 Transmission Request Pending 17
func (r *RegisterTxbrpType) GetTrp17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp17Mask) != 0
}

const (
	RegisterTxbrpFieldTrp18Shift = 18
	RegisterTxbrpFieldTrp18Mask  = 0x40000
)

// GetTrp18 Transmission Request Pending 18
func (r *RegisterTxbrpType) GetTrp18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp18Mask) != 0
}

const (
	RegisterTxbrpFieldTrp19Shift = 19
	RegisterTxbrpFieldTrp19Mask  = 0x80000
)

// GetTrp19 Transmission Request Pending 19
func (r *RegisterTxbrpType) GetTrp19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp19Mask) != 0
}

const (
	RegisterTxbrpFieldTrp20Shift = 20
	RegisterTxbrpFieldTrp20Mask  = 0x100000
)

// GetTrp20 Transmission Request Pending 20
func (r *RegisterTxbrpType) GetTrp20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp20Mask) != 0
}

const (
	RegisterTxbrpFieldTrp21Shift = 21
	RegisterTxbrpFieldTrp21Mask  = 0x200000
)

// GetTrp21 Transmission Request Pending 21
func (r *RegisterTxbrpType) GetTrp21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp21Mask) != 0
}

const (
	RegisterTxbrpFieldTrp22Shift = 22
	RegisterTxbrpFieldTrp22Mask  = 0x400000
)

// GetTrp22 Transmission Request Pending 22
func (r *RegisterTxbrpType) GetTrp22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp22Mask) != 0
}

const (
	RegisterTxbrpFieldTrp23Shift = 23
	RegisterTxbrpFieldTrp23Mask  = 0x800000
)

// GetTrp23 Transmission Request Pending 23
func (r *RegisterTxbrpType) GetTrp23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp23Mask) != 0
}

const (
	RegisterTxbrpFieldTrp24Shift = 24
	RegisterTxbrpFieldTrp24Mask  = 0x1000000
)

// GetTrp24 Transmission Request Pending 24
func (r *RegisterTxbrpType) GetTrp24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp24Mask) != 0
}

const (
	RegisterTxbrpFieldTrp25Shift = 25
	RegisterTxbrpFieldTrp25Mask  = 0x2000000
)

// GetTrp25 Transmission Request Pending 25
func (r *RegisterTxbrpType) GetTrp25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp25Mask) != 0
}

const (
	RegisterTxbrpFieldTrp26Shift = 26
	RegisterTxbrpFieldTrp26Mask  = 0x4000000
)

// GetTrp26 Transmission Request Pending 26
func (r *RegisterTxbrpType) GetTrp26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp26Mask) != 0
}

const (
	RegisterTxbrpFieldTrp27Shift = 27
	RegisterTxbrpFieldTrp27Mask  = 0x8000000
)

// GetTrp27 Transmission Request Pending 27
func (r *RegisterTxbrpType) GetTrp27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp27Mask) != 0
}

const (
	RegisterTxbrpFieldTrp28Shift = 28
	RegisterTxbrpFieldTrp28Mask  = 0x10000000
)

// GetTrp28 Transmission Request Pending 28
func (r *RegisterTxbrpType) GetTrp28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp28Mask) != 0
}

const (
	RegisterTxbrpFieldTrp29Shift = 29
	RegisterTxbrpFieldTrp29Mask  = 0x20000000
)

// GetTrp29 Transmission Request Pending 29
func (r *RegisterTxbrpType) GetTrp29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp29Mask) != 0
}

const (
	RegisterTxbrpFieldTrp30Shift = 30
	RegisterTxbrpFieldTrp30Mask  = 0x40000000
)

// GetTrp30 Transmission Request Pending 30
func (r *RegisterTxbrpType) GetTrp30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp30Mask) != 0
}

const (
	RegisterTxbrpFieldTrp31Shift = 31
	RegisterTxbrpFieldTrp31Mask  = 0x80000000
)

// GetTrp31 Transmission Request Pending 31
func (r *RegisterTxbrpType) GetTrp31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbrpFieldTrp31Mask) != 0
}

// RegisterTxbarType Tx Buffer Add Request
type RegisterTxbarType uint32

func (r *RegisterTxbarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxbarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxbarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxbarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxbarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxbarFieldAr0Shift = 0
	RegisterTxbarFieldAr0Mask  = 0x1
)

// GetAr0 Add Request 0
func (r *RegisterTxbarType) GetAr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr0Mask) != 0
}

// SetAr0 Add Request 0
func (r *RegisterTxbarType) SetAr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr0Mask)
	}
}

const (
	RegisterTxbarFieldAr1Shift = 1
	RegisterTxbarFieldAr1Mask  = 0x2
)

// GetAr1 Add Request 1
func (r *RegisterTxbarType) GetAr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr1Mask) != 0
}

// SetAr1 Add Request 1
func (r *RegisterTxbarType) SetAr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr1Mask)
	}
}

const (
	RegisterTxbarFieldAr2Shift = 2
	RegisterTxbarFieldAr2Mask  = 0x4
)

// GetAr2 Add Request 2
func (r *RegisterTxbarType) GetAr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr2Mask) != 0
}

// SetAr2 Add Request 2
func (r *RegisterTxbarType) SetAr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr2Mask)
	}
}

const (
	RegisterTxbarFieldAr3Shift = 3
	RegisterTxbarFieldAr3Mask  = 0x8
)

// GetAr3 Add Request 3
func (r *RegisterTxbarType) GetAr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr3Mask) != 0
}

// SetAr3 Add Request 3
func (r *RegisterTxbarType) SetAr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr3Mask)
	}
}

const (
	RegisterTxbarFieldAr4Shift = 4
	RegisterTxbarFieldAr4Mask  = 0x10
)

// GetAr4 Add Request 4
func (r *RegisterTxbarType) GetAr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr4Mask) != 0
}

// SetAr4 Add Request 4
func (r *RegisterTxbarType) SetAr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr4Mask)
	}
}

const (
	RegisterTxbarFieldAr5Shift = 5
	RegisterTxbarFieldAr5Mask  = 0x20
)

// GetAr5 Add Request 5
func (r *RegisterTxbarType) GetAr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr5Mask) != 0
}

// SetAr5 Add Request 5
func (r *RegisterTxbarType) SetAr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr5Mask)
	}
}

const (
	RegisterTxbarFieldAr6Shift = 6
	RegisterTxbarFieldAr6Mask  = 0x40
)

// GetAr6 Add Request 6
func (r *RegisterTxbarType) GetAr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr6Mask) != 0
}

// SetAr6 Add Request 6
func (r *RegisterTxbarType) SetAr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr6Mask)
	}
}

const (
	RegisterTxbarFieldAr7Shift = 7
	RegisterTxbarFieldAr7Mask  = 0x80
)

// GetAr7 Add Request 7
func (r *RegisterTxbarType) GetAr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr7Mask) != 0
}

// SetAr7 Add Request 7
func (r *RegisterTxbarType) SetAr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr7Mask)
	}
}

const (
	RegisterTxbarFieldAr8Shift = 8
	RegisterTxbarFieldAr8Mask  = 0x100
)

// GetAr8 Add Request 8
func (r *RegisterTxbarType) GetAr8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr8Mask) != 0
}

// SetAr8 Add Request 8
func (r *RegisterTxbarType) SetAr8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr8Mask)
	}
}

const (
	RegisterTxbarFieldAr9Shift = 9
	RegisterTxbarFieldAr9Mask  = 0x200
)

// GetAr9 Add Request 9
func (r *RegisterTxbarType) GetAr9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr9Mask) != 0
}

// SetAr9 Add Request 9
func (r *RegisterTxbarType) SetAr9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr9Mask)
	}
}

const (
	RegisterTxbarFieldAr10Shift = 10
	RegisterTxbarFieldAr10Mask  = 0x400
)

// GetAr10 Add Request 10
func (r *RegisterTxbarType) GetAr10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr10Mask) != 0
}

// SetAr10 Add Request 10
func (r *RegisterTxbarType) SetAr10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr10Mask)
	}
}

const (
	RegisterTxbarFieldAr11Shift = 11
	RegisterTxbarFieldAr11Mask  = 0x800
)

// GetAr11 Add Request 11
func (r *RegisterTxbarType) GetAr11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr11Mask) != 0
}

// SetAr11 Add Request 11
func (r *RegisterTxbarType) SetAr11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr11Mask)
	}
}

const (
	RegisterTxbarFieldAr12Shift = 12
	RegisterTxbarFieldAr12Mask  = 0x1000
)

// GetAr12 Add Request 12
func (r *RegisterTxbarType) GetAr12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr12Mask) != 0
}

// SetAr12 Add Request 12
func (r *RegisterTxbarType) SetAr12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr12Mask)
	}
}

const (
	RegisterTxbarFieldAr13Shift = 13
	RegisterTxbarFieldAr13Mask  = 0x2000
)

// GetAr13 Add Request 13
func (r *RegisterTxbarType) GetAr13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr13Mask) != 0
}

// SetAr13 Add Request 13
func (r *RegisterTxbarType) SetAr13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr13Mask)
	}
}

const (
	RegisterTxbarFieldAr14Shift = 14
	RegisterTxbarFieldAr14Mask  = 0x4000
)

// GetAr14 Add Request 14
func (r *RegisterTxbarType) GetAr14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr14Mask) != 0
}

// SetAr14 Add Request 14
func (r *RegisterTxbarType) SetAr14(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr14Mask)
	}
}

const (
	RegisterTxbarFieldAr15Shift = 15
	RegisterTxbarFieldAr15Mask  = 0x8000
)

// GetAr15 Add Request 15
func (r *RegisterTxbarType) GetAr15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr15Mask) != 0
}

// SetAr15 Add Request 15
func (r *RegisterTxbarType) SetAr15(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr15Mask)
	}
}

const (
	RegisterTxbarFieldAr16Shift = 16
	RegisterTxbarFieldAr16Mask  = 0x10000
)

// GetAr16 Add Request 16
func (r *RegisterTxbarType) GetAr16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr16Mask) != 0
}

// SetAr16 Add Request 16
func (r *RegisterTxbarType) SetAr16(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr16Mask)
	}
}

const (
	RegisterTxbarFieldAr17Shift = 17
	RegisterTxbarFieldAr17Mask  = 0x20000
)

// GetAr17 Add Request 17
func (r *RegisterTxbarType) GetAr17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr17Mask) != 0
}

// SetAr17 Add Request 17
func (r *RegisterTxbarType) SetAr17(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr17Mask)
	}
}

const (
	RegisterTxbarFieldAr18Shift = 18
	RegisterTxbarFieldAr18Mask  = 0x40000
)

// GetAr18 Add Request 18
func (r *RegisterTxbarType) GetAr18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr18Mask) != 0
}

// SetAr18 Add Request 18
func (r *RegisterTxbarType) SetAr18(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr18Mask)
	}
}

const (
	RegisterTxbarFieldAr19Shift = 19
	RegisterTxbarFieldAr19Mask  = 0x80000
)

// GetAr19 Add Request 19
func (r *RegisterTxbarType) GetAr19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr19Mask) != 0
}

// SetAr19 Add Request 19
func (r *RegisterTxbarType) SetAr19(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr19Mask)
	}
}

const (
	RegisterTxbarFieldAr20Shift = 20
	RegisterTxbarFieldAr20Mask  = 0x100000
)

// GetAr20 Add Request 20
func (r *RegisterTxbarType) GetAr20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr20Mask) != 0
}

// SetAr20 Add Request 20
func (r *RegisterTxbarType) SetAr20(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr20Mask)
	}
}

const (
	RegisterTxbarFieldAr21Shift = 21
	RegisterTxbarFieldAr21Mask  = 0x200000
)

// GetAr21 Add Request 21
func (r *RegisterTxbarType) GetAr21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr21Mask) != 0
}

// SetAr21 Add Request 21
func (r *RegisterTxbarType) SetAr21(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr21Mask)
	}
}

const (
	RegisterTxbarFieldAr22Shift = 22
	RegisterTxbarFieldAr22Mask  = 0x400000
)

// GetAr22 Add Request 22
func (r *RegisterTxbarType) GetAr22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr22Mask) != 0
}

// SetAr22 Add Request 22
func (r *RegisterTxbarType) SetAr22(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr22Mask)
	}
}

const (
	RegisterTxbarFieldAr23Shift = 23
	RegisterTxbarFieldAr23Mask  = 0x800000
)

// GetAr23 Add Request 23
func (r *RegisterTxbarType) GetAr23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr23Mask) != 0
}

// SetAr23 Add Request 23
func (r *RegisterTxbarType) SetAr23(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr23Mask)
	}
}

const (
	RegisterTxbarFieldAr24Shift = 24
	RegisterTxbarFieldAr24Mask  = 0x1000000
)

// GetAr24 Add Request 24
func (r *RegisterTxbarType) GetAr24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr24Mask) != 0
}

// SetAr24 Add Request 24
func (r *RegisterTxbarType) SetAr24(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr24Mask)
	}
}

const (
	RegisterTxbarFieldAr25Shift = 25
	RegisterTxbarFieldAr25Mask  = 0x2000000
)

// GetAr25 Add Request 25
func (r *RegisterTxbarType) GetAr25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr25Mask) != 0
}

// SetAr25 Add Request 25
func (r *RegisterTxbarType) SetAr25(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr25Mask)
	}
}

const (
	RegisterTxbarFieldAr26Shift = 26
	RegisterTxbarFieldAr26Mask  = 0x4000000
)

// GetAr26 Add Request 26
func (r *RegisterTxbarType) GetAr26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr26Mask) != 0
}

// SetAr26 Add Request 26
func (r *RegisterTxbarType) SetAr26(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr26Mask)
	}
}

const (
	RegisterTxbarFieldAr27Shift = 27
	RegisterTxbarFieldAr27Mask  = 0x8000000
)

// GetAr27 Add Request 27
func (r *RegisterTxbarType) GetAr27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr27Mask) != 0
}

// SetAr27 Add Request 27
func (r *RegisterTxbarType) SetAr27(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr27Mask)
	}
}

const (
	RegisterTxbarFieldAr28Shift = 28
	RegisterTxbarFieldAr28Mask  = 0x10000000
)

// GetAr28 Add Request 28
func (r *RegisterTxbarType) GetAr28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr28Mask) != 0
}

// SetAr28 Add Request 28
func (r *RegisterTxbarType) SetAr28(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr28Mask)
	}
}

const (
	RegisterTxbarFieldAr29Shift = 29
	RegisterTxbarFieldAr29Mask  = 0x20000000
)

// GetAr29 Add Request 29
func (r *RegisterTxbarType) GetAr29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr29Mask) != 0
}

// SetAr29 Add Request 29
func (r *RegisterTxbarType) SetAr29(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr29Mask)
	}
}

const (
	RegisterTxbarFieldAr30Shift = 30
	RegisterTxbarFieldAr30Mask  = 0x40000000
)

// GetAr30 Add Request 30
func (r *RegisterTxbarType) GetAr30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr30Mask) != 0
}

// SetAr30 Add Request 30
func (r *RegisterTxbarType) SetAr30(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr30Mask)
	}
}

const (
	RegisterTxbarFieldAr31Shift = 31
	RegisterTxbarFieldAr31Mask  = 0x80000000
)

// GetAr31 Add Request 31
func (r *RegisterTxbarType) GetAr31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbarFieldAr31Mask) != 0
}

// SetAr31 Add Request 31
func (r *RegisterTxbarType) SetAr31(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbarFieldAr31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbarFieldAr31Mask)
	}
}

// RegisterTxbcrType Tx Buffer Cancellation Request
type RegisterTxbcrType uint32

func (r *RegisterTxbcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxbcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxbcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxbcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxbcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxbcrFieldCr0Shift = 0
	RegisterTxbcrFieldCr0Mask  = 0x1
)

// GetCr0 Cancellation Request 0
func (r *RegisterTxbcrType) GetCr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr0Mask) != 0
}

// SetCr0 Cancellation Request 0
func (r *RegisterTxbcrType) SetCr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr0Mask)
	}
}

const (
	RegisterTxbcrFieldCr1Shift = 1
	RegisterTxbcrFieldCr1Mask  = 0x2
)

// GetCr1 Cancellation Request 1
func (r *RegisterTxbcrType) GetCr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr1Mask) != 0
}

// SetCr1 Cancellation Request 1
func (r *RegisterTxbcrType) SetCr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr1Mask)
	}
}

const (
	RegisterTxbcrFieldCr2Shift = 2
	RegisterTxbcrFieldCr2Mask  = 0x4
)

// GetCr2 Cancellation Request 2
func (r *RegisterTxbcrType) GetCr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr2Mask) != 0
}

// SetCr2 Cancellation Request 2
func (r *RegisterTxbcrType) SetCr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr2Mask)
	}
}

const (
	RegisterTxbcrFieldCr3Shift = 3
	RegisterTxbcrFieldCr3Mask  = 0x8
)

// GetCr3 Cancellation Request 3
func (r *RegisterTxbcrType) GetCr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr3Mask) != 0
}

// SetCr3 Cancellation Request 3
func (r *RegisterTxbcrType) SetCr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr3Mask)
	}
}

const (
	RegisterTxbcrFieldCr4Shift = 4
	RegisterTxbcrFieldCr4Mask  = 0x10
)

// GetCr4 Cancellation Request 4
func (r *RegisterTxbcrType) GetCr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr4Mask) != 0
}

// SetCr4 Cancellation Request 4
func (r *RegisterTxbcrType) SetCr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr4Mask)
	}
}

const (
	RegisterTxbcrFieldCr5Shift = 5
	RegisterTxbcrFieldCr5Mask  = 0x20
)

// GetCr5 Cancellation Request 5
func (r *RegisterTxbcrType) GetCr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr5Mask) != 0
}

// SetCr5 Cancellation Request 5
func (r *RegisterTxbcrType) SetCr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr5Mask)
	}
}

const (
	RegisterTxbcrFieldCr6Shift = 6
	RegisterTxbcrFieldCr6Mask  = 0x40
)

// GetCr6 Cancellation Request 6
func (r *RegisterTxbcrType) GetCr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr6Mask) != 0
}

// SetCr6 Cancellation Request 6
func (r *RegisterTxbcrType) SetCr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr6Mask)
	}
}

const (
	RegisterTxbcrFieldCr7Shift = 7
	RegisterTxbcrFieldCr7Mask  = 0x80
)

// GetCr7 Cancellation Request 7
func (r *RegisterTxbcrType) GetCr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr7Mask) != 0
}

// SetCr7 Cancellation Request 7
func (r *RegisterTxbcrType) SetCr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr7Mask)
	}
}

const (
	RegisterTxbcrFieldCr8Shift = 8
	RegisterTxbcrFieldCr8Mask  = 0x100
)

// GetCr8 Cancellation Request 8
func (r *RegisterTxbcrType) GetCr8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr8Mask) != 0
}

// SetCr8 Cancellation Request 8
func (r *RegisterTxbcrType) SetCr8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr8Mask)
	}
}

const (
	RegisterTxbcrFieldCr9Shift = 9
	RegisterTxbcrFieldCr9Mask  = 0x200
)

// GetCr9 Cancellation Request 9
func (r *RegisterTxbcrType) GetCr9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr9Mask) != 0
}

// SetCr9 Cancellation Request 9
func (r *RegisterTxbcrType) SetCr9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr9Mask)
	}
}

const (
	RegisterTxbcrFieldCr10Shift = 10
	RegisterTxbcrFieldCr10Mask  = 0x400
)

// GetCr10 Cancellation Request 10
func (r *RegisterTxbcrType) GetCr10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr10Mask) != 0
}

// SetCr10 Cancellation Request 10
func (r *RegisterTxbcrType) SetCr10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr10Mask)
	}
}

const (
	RegisterTxbcrFieldCr11Shift = 11
	RegisterTxbcrFieldCr11Mask  = 0x800
)

// GetCr11 Cancellation Request 11
func (r *RegisterTxbcrType) GetCr11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr11Mask) != 0
}

// SetCr11 Cancellation Request 11
func (r *RegisterTxbcrType) SetCr11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr11Mask)
	}
}

const (
	RegisterTxbcrFieldCr12Shift = 12
	RegisterTxbcrFieldCr12Mask  = 0x1000
)

// GetCr12 Cancellation Request 12
func (r *RegisterTxbcrType) GetCr12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr12Mask) != 0
}

// SetCr12 Cancellation Request 12
func (r *RegisterTxbcrType) SetCr12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr12Mask)
	}
}

const (
	RegisterTxbcrFieldCr13Shift = 13
	RegisterTxbcrFieldCr13Mask  = 0x2000
)

// GetCr13 Cancellation Request 13
func (r *RegisterTxbcrType) GetCr13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr13Mask) != 0
}

// SetCr13 Cancellation Request 13
func (r *RegisterTxbcrType) SetCr13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr13Mask)
	}
}

const (
	RegisterTxbcrFieldCr14Shift = 14
	RegisterTxbcrFieldCr14Mask  = 0x4000
)

// GetCr14 Cancellation Request 14
func (r *RegisterTxbcrType) GetCr14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr14Mask) != 0
}

// SetCr14 Cancellation Request 14
func (r *RegisterTxbcrType) SetCr14(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr14Mask)
	}
}

const (
	RegisterTxbcrFieldCr15Shift = 15
	RegisterTxbcrFieldCr15Mask  = 0x8000
)

// GetCr15 Cancellation Request 15
func (r *RegisterTxbcrType) GetCr15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr15Mask) != 0
}

// SetCr15 Cancellation Request 15
func (r *RegisterTxbcrType) SetCr15(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr15Mask)
	}
}

const (
	RegisterTxbcrFieldCr16Shift = 16
	RegisterTxbcrFieldCr16Mask  = 0x10000
)

// GetCr16 Cancellation Request 16
func (r *RegisterTxbcrType) GetCr16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr16Mask) != 0
}

// SetCr16 Cancellation Request 16
func (r *RegisterTxbcrType) SetCr16(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr16Mask)
	}
}

const (
	RegisterTxbcrFieldCr17Shift = 17
	RegisterTxbcrFieldCr17Mask  = 0x20000
)

// GetCr17 Cancellation Request 17
func (r *RegisterTxbcrType) GetCr17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr17Mask) != 0
}

// SetCr17 Cancellation Request 17
func (r *RegisterTxbcrType) SetCr17(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr17Mask)
	}
}

const (
	RegisterTxbcrFieldCr18Shift = 18
	RegisterTxbcrFieldCr18Mask  = 0x40000
)

// GetCr18 Cancellation Request 18
func (r *RegisterTxbcrType) GetCr18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr18Mask) != 0
}

// SetCr18 Cancellation Request 18
func (r *RegisterTxbcrType) SetCr18(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr18Mask)
	}
}

const (
	RegisterTxbcrFieldCr19Shift = 19
	RegisterTxbcrFieldCr19Mask  = 0x80000
)

// GetCr19 Cancellation Request 19
func (r *RegisterTxbcrType) GetCr19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr19Mask) != 0
}

// SetCr19 Cancellation Request 19
func (r *RegisterTxbcrType) SetCr19(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr19Mask)
	}
}

const (
	RegisterTxbcrFieldCr20Shift = 20
	RegisterTxbcrFieldCr20Mask  = 0x100000
)

// GetCr20 Cancellation Request 20
func (r *RegisterTxbcrType) GetCr20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr20Mask) != 0
}

// SetCr20 Cancellation Request 20
func (r *RegisterTxbcrType) SetCr20(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr20Mask)
	}
}

const (
	RegisterTxbcrFieldCr21Shift = 21
	RegisterTxbcrFieldCr21Mask  = 0x200000
)

// GetCr21 Cancellation Request 21
func (r *RegisterTxbcrType) GetCr21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr21Mask) != 0
}

// SetCr21 Cancellation Request 21
func (r *RegisterTxbcrType) SetCr21(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr21Mask)
	}
}

const (
	RegisterTxbcrFieldCr22Shift = 22
	RegisterTxbcrFieldCr22Mask  = 0x400000
)

// GetCr22 Cancellation Request 22
func (r *RegisterTxbcrType) GetCr22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr22Mask) != 0
}

// SetCr22 Cancellation Request 22
func (r *RegisterTxbcrType) SetCr22(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr22Mask)
	}
}

const (
	RegisterTxbcrFieldCr23Shift = 23
	RegisterTxbcrFieldCr23Mask  = 0x800000
)

// GetCr23 Cancellation Request 23
func (r *RegisterTxbcrType) GetCr23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr23Mask) != 0
}

// SetCr23 Cancellation Request 23
func (r *RegisterTxbcrType) SetCr23(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr23Mask)
	}
}

const (
	RegisterTxbcrFieldCr24Shift = 24
	RegisterTxbcrFieldCr24Mask  = 0x1000000
)

// GetCr24 Cancellation Request 24
func (r *RegisterTxbcrType) GetCr24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr24Mask) != 0
}

// SetCr24 Cancellation Request 24
func (r *RegisterTxbcrType) SetCr24(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr24Mask)
	}
}

const (
	RegisterTxbcrFieldCr25Shift = 25
	RegisterTxbcrFieldCr25Mask  = 0x2000000
)

// GetCr25 Cancellation Request 25
func (r *RegisterTxbcrType) GetCr25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr25Mask) != 0
}

// SetCr25 Cancellation Request 25
func (r *RegisterTxbcrType) SetCr25(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr25Mask)
	}
}

const (
	RegisterTxbcrFieldCr26Shift = 26
	RegisterTxbcrFieldCr26Mask  = 0x4000000
)

// GetCr26 Cancellation Request 26
func (r *RegisterTxbcrType) GetCr26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr26Mask) != 0
}

// SetCr26 Cancellation Request 26
func (r *RegisterTxbcrType) SetCr26(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr26Mask)
	}
}

const (
	RegisterTxbcrFieldCr27Shift = 27
	RegisterTxbcrFieldCr27Mask  = 0x8000000
)

// GetCr27 Cancellation Request 27
func (r *RegisterTxbcrType) GetCr27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr27Mask) != 0
}

// SetCr27 Cancellation Request 27
func (r *RegisterTxbcrType) SetCr27(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr27Mask)
	}
}

const (
	RegisterTxbcrFieldCr28Shift = 28
	RegisterTxbcrFieldCr28Mask  = 0x10000000
)

// GetCr28 Cancellation Request 28
func (r *RegisterTxbcrType) GetCr28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr28Mask) != 0
}

// SetCr28 Cancellation Request 28
func (r *RegisterTxbcrType) SetCr28(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr28Mask)
	}
}

const (
	RegisterTxbcrFieldCr29Shift = 29
	RegisterTxbcrFieldCr29Mask  = 0x20000000
)

// GetCr29 Cancellation Request 29
func (r *RegisterTxbcrType) GetCr29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr29Mask) != 0
}

// SetCr29 Cancellation Request 29
func (r *RegisterTxbcrType) SetCr29(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr29Mask)
	}
}

const (
	RegisterTxbcrFieldCr30Shift = 30
	RegisterTxbcrFieldCr30Mask  = 0x40000000
)

// GetCr30 Cancellation Request 30
func (r *RegisterTxbcrType) GetCr30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr30Mask) != 0
}

// SetCr30 Cancellation Request 30
func (r *RegisterTxbcrType) SetCr30(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr30Mask)
	}
}

const (
	RegisterTxbcrFieldCr31Shift = 31
	RegisterTxbcrFieldCr31Mask  = 0x80000000
)

// GetCr31 Cancellation Request 31
func (r *RegisterTxbcrType) GetCr31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcrFieldCr31Mask) != 0
}

// SetCr31 Cancellation Request 31
func (r *RegisterTxbcrType) SetCr31(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcrFieldCr31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcrFieldCr31Mask)
	}
}

// RegisterTxbtoType Tx Buffer Transmission Occurred
type RegisterTxbtoType uint32

func (r *RegisterTxbtoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxbtoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxbtoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxbtoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxbtoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxbtoFieldTo0Shift = 0
	RegisterTxbtoFieldTo0Mask  = 0x1
)

// GetTo0 Transmission Occurred 0
func (r *RegisterTxbtoType) GetTo0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo0Mask) != 0
}

const (
	RegisterTxbtoFieldTo1Shift = 1
	RegisterTxbtoFieldTo1Mask  = 0x2
)

// GetTo1 Transmission Occurred 1
func (r *RegisterTxbtoType) GetTo1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo1Mask) != 0
}

const (
	RegisterTxbtoFieldTo2Shift = 2
	RegisterTxbtoFieldTo2Mask  = 0x4
)

// GetTo2 Transmission Occurred 2
func (r *RegisterTxbtoType) GetTo2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo2Mask) != 0
}

const (
	RegisterTxbtoFieldTo3Shift = 3
	RegisterTxbtoFieldTo3Mask  = 0x8
)

// GetTo3 Transmission Occurred 3
func (r *RegisterTxbtoType) GetTo3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo3Mask) != 0
}

const (
	RegisterTxbtoFieldTo4Shift = 4
	RegisterTxbtoFieldTo4Mask  = 0x10
)

// GetTo4 Transmission Occurred 4
func (r *RegisterTxbtoType) GetTo4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo4Mask) != 0
}

const (
	RegisterTxbtoFieldTo5Shift = 5
	RegisterTxbtoFieldTo5Mask  = 0x20
)

// GetTo5 Transmission Occurred 5
func (r *RegisterTxbtoType) GetTo5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo5Mask) != 0
}

const (
	RegisterTxbtoFieldTo6Shift = 6
	RegisterTxbtoFieldTo6Mask  = 0x40
)

// GetTo6 Transmission Occurred 6
func (r *RegisterTxbtoType) GetTo6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo6Mask) != 0
}

const (
	RegisterTxbtoFieldTo7Shift = 7
	RegisterTxbtoFieldTo7Mask  = 0x80
)

// GetTo7 Transmission Occurred 7
func (r *RegisterTxbtoType) GetTo7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo7Mask) != 0
}

const (
	RegisterTxbtoFieldTo8Shift = 8
	RegisterTxbtoFieldTo8Mask  = 0x100
)

// GetTo8 Transmission Occurred 8
func (r *RegisterTxbtoType) GetTo8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo8Mask) != 0
}

const (
	RegisterTxbtoFieldTo9Shift = 9
	RegisterTxbtoFieldTo9Mask  = 0x200
)

// GetTo9 Transmission Occurred 9
func (r *RegisterTxbtoType) GetTo9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo9Mask) != 0
}

const (
	RegisterTxbtoFieldTo10Shift = 10
	RegisterTxbtoFieldTo10Mask  = 0x400
)

// GetTo10 Transmission Occurred 10
func (r *RegisterTxbtoType) GetTo10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo10Mask) != 0
}

const (
	RegisterTxbtoFieldTo11Shift = 11
	RegisterTxbtoFieldTo11Mask  = 0x800
)

// GetTo11 Transmission Occurred 11
func (r *RegisterTxbtoType) GetTo11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo11Mask) != 0
}

const (
	RegisterTxbtoFieldTo12Shift = 12
	RegisterTxbtoFieldTo12Mask  = 0x1000
)

// GetTo12 Transmission Occurred 12
func (r *RegisterTxbtoType) GetTo12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo12Mask) != 0
}

const (
	RegisterTxbtoFieldTo13Shift = 13
	RegisterTxbtoFieldTo13Mask  = 0x2000
)

// GetTo13 Transmission Occurred 13
func (r *RegisterTxbtoType) GetTo13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo13Mask) != 0
}

const (
	RegisterTxbtoFieldTo14Shift = 14
	RegisterTxbtoFieldTo14Mask  = 0x4000
)

// GetTo14 Transmission Occurred 14
func (r *RegisterTxbtoType) GetTo14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo14Mask) != 0
}

const (
	RegisterTxbtoFieldTo15Shift = 15
	RegisterTxbtoFieldTo15Mask  = 0x8000
)

// GetTo15 Transmission Occurred 15
func (r *RegisterTxbtoType) GetTo15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo15Mask) != 0
}

const (
	RegisterTxbtoFieldTo16Shift = 16
	RegisterTxbtoFieldTo16Mask  = 0x10000
)

// GetTo16 Transmission Occurred 16
func (r *RegisterTxbtoType) GetTo16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo16Mask) != 0
}

const (
	RegisterTxbtoFieldTo17Shift = 17
	RegisterTxbtoFieldTo17Mask  = 0x20000
)

// GetTo17 Transmission Occurred 17
func (r *RegisterTxbtoType) GetTo17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo17Mask) != 0
}

const (
	RegisterTxbtoFieldTo18Shift = 18
	RegisterTxbtoFieldTo18Mask  = 0x40000
)

// GetTo18 Transmission Occurred 18
func (r *RegisterTxbtoType) GetTo18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo18Mask) != 0
}

const (
	RegisterTxbtoFieldTo19Shift = 19
	RegisterTxbtoFieldTo19Mask  = 0x80000
)

// GetTo19 Transmission Occurred 19
func (r *RegisterTxbtoType) GetTo19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo19Mask) != 0
}

const (
	RegisterTxbtoFieldTo20Shift = 20
	RegisterTxbtoFieldTo20Mask  = 0x100000
)

// GetTo20 Transmission Occurred 20
func (r *RegisterTxbtoType) GetTo20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo20Mask) != 0
}

const (
	RegisterTxbtoFieldTo21Shift = 21
	RegisterTxbtoFieldTo21Mask  = 0x200000
)

// GetTo21 Transmission Occurred 21
func (r *RegisterTxbtoType) GetTo21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo21Mask) != 0
}

const (
	RegisterTxbtoFieldTo22Shift = 22
	RegisterTxbtoFieldTo22Mask  = 0x400000
)

// GetTo22 Transmission Occurred 22
func (r *RegisterTxbtoType) GetTo22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo22Mask) != 0
}

const (
	RegisterTxbtoFieldTo23Shift = 23
	RegisterTxbtoFieldTo23Mask  = 0x800000
)

// GetTo23 Transmission Occurred 23
func (r *RegisterTxbtoType) GetTo23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo23Mask) != 0
}

const (
	RegisterTxbtoFieldTo24Shift = 24
	RegisterTxbtoFieldTo24Mask  = 0x1000000
)

// GetTo24 Transmission Occurred 24
func (r *RegisterTxbtoType) GetTo24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo24Mask) != 0
}

const (
	RegisterTxbtoFieldTo25Shift = 25
	RegisterTxbtoFieldTo25Mask  = 0x2000000
)

// GetTo25 Transmission Occurred 25
func (r *RegisterTxbtoType) GetTo25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo25Mask) != 0
}

const (
	RegisterTxbtoFieldTo26Shift = 26
	RegisterTxbtoFieldTo26Mask  = 0x4000000
)

// GetTo26 Transmission Occurred 26
func (r *RegisterTxbtoType) GetTo26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo26Mask) != 0
}

const (
	RegisterTxbtoFieldTo27Shift = 27
	RegisterTxbtoFieldTo27Mask  = 0x8000000
)

// GetTo27 Transmission Occurred 27
func (r *RegisterTxbtoType) GetTo27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo27Mask) != 0
}

const (
	RegisterTxbtoFieldTo28Shift = 28
	RegisterTxbtoFieldTo28Mask  = 0x10000000
)

// GetTo28 Transmission Occurred 28
func (r *RegisterTxbtoType) GetTo28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo28Mask) != 0
}

const (
	RegisterTxbtoFieldTo29Shift = 29
	RegisterTxbtoFieldTo29Mask  = 0x20000000
)

// GetTo29 Transmission Occurred 29
func (r *RegisterTxbtoType) GetTo29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo29Mask) != 0
}

const (
	RegisterTxbtoFieldTo30Shift = 30
	RegisterTxbtoFieldTo30Mask  = 0x40000000
)

// GetTo30 Transmission Occurred 30
func (r *RegisterTxbtoType) GetTo30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo30Mask) != 0
}

const (
	RegisterTxbtoFieldTo31Shift = 31
	RegisterTxbtoFieldTo31Mask  = 0x80000000
)

// GetTo31 Transmission Occurred 31
func (r *RegisterTxbtoType) GetTo31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtoFieldTo31Mask) != 0
}

// RegisterTxbcfType Tx Buffer Cancellation Finished
type RegisterTxbcfType uint32

func (r *RegisterTxbcfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxbcfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxbcfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxbcfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxbcfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxbcfFieldCf0Shift = 0
	RegisterTxbcfFieldCf0Mask  = 0x1
)

// GetCf0 Tx Buffer Cancellation Finished 0
func (r *RegisterTxbcfType) GetCf0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf0Mask) != 0
}

const (
	RegisterTxbcfFieldCf1Shift = 1
	RegisterTxbcfFieldCf1Mask  = 0x2
)

// GetCf1 Tx Buffer Cancellation Finished 1
func (r *RegisterTxbcfType) GetCf1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf1Mask) != 0
}

const (
	RegisterTxbcfFieldCf2Shift = 2
	RegisterTxbcfFieldCf2Mask  = 0x4
)

// GetCf2 Tx Buffer Cancellation Finished 2
func (r *RegisterTxbcfType) GetCf2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf2Mask) != 0
}

const (
	RegisterTxbcfFieldCf3Shift = 3
	RegisterTxbcfFieldCf3Mask  = 0x8
)

// GetCf3 Tx Buffer Cancellation Finished 3
func (r *RegisterTxbcfType) GetCf3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf3Mask) != 0
}

const (
	RegisterTxbcfFieldCf4Shift = 4
	RegisterTxbcfFieldCf4Mask  = 0x10
)

// GetCf4 Tx Buffer Cancellation Finished 4
func (r *RegisterTxbcfType) GetCf4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf4Mask) != 0
}

const (
	RegisterTxbcfFieldCf5Shift = 5
	RegisterTxbcfFieldCf5Mask  = 0x20
)

// GetCf5 Tx Buffer Cancellation Finished 5
func (r *RegisterTxbcfType) GetCf5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf5Mask) != 0
}

const (
	RegisterTxbcfFieldCf6Shift = 6
	RegisterTxbcfFieldCf6Mask  = 0x40
)

// GetCf6 Tx Buffer Cancellation Finished 6
func (r *RegisterTxbcfType) GetCf6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf6Mask) != 0
}

const (
	RegisterTxbcfFieldCf7Shift = 7
	RegisterTxbcfFieldCf7Mask  = 0x80
)

// GetCf7 Tx Buffer Cancellation Finished 7
func (r *RegisterTxbcfType) GetCf7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf7Mask) != 0
}

const (
	RegisterTxbcfFieldCf8Shift = 8
	RegisterTxbcfFieldCf8Mask  = 0x100
)

// GetCf8 Tx Buffer Cancellation Finished 8
func (r *RegisterTxbcfType) GetCf8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf8Mask) != 0
}

const (
	RegisterTxbcfFieldCf9Shift = 9
	RegisterTxbcfFieldCf9Mask  = 0x200
)

// GetCf9 Tx Buffer Cancellation Finished 9
func (r *RegisterTxbcfType) GetCf9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf9Mask) != 0
}

const (
	RegisterTxbcfFieldCf10Shift = 10
	RegisterTxbcfFieldCf10Mask  = 0x400
)

// GetCf10 Tx Buffer Cancellation Finished 10
func (r *RegisterTxbcfType) GetCf10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf10Mask) != 0
}

const (
	RegisterTxbcfFieldCf11Shift = 11
	RegisterTxbcfFieldCf11Mask  = 0x800
)

// GetCf11 Tx Buffer Cancellation Finished 11
func (r *RegisterTxbcfType) GetCf11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf11Mask) != 0
}

const (
	RegisterTxbcfFieldCf12Shift = 12
	RegisterTxbcfFieldCf12Mask  = 0x1000
)

// GetCf12 Tx Buffer Cancellation Finished 12
func (r *RegisterTxbcfType) GetCf12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf12Mask) != 0
}

const (
	RegisterTxbcfFieldCf13Shift = 13
	RegisterTxbcfFieldCf13Mask  = 0x2000
)

// GetCf13 Tx Buffer Cancellation Finished 13
func (r *RegisterTxbcfType) GetCf13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf13Mask) != 0
}

const (
	RegisterTxbcfFieldCf14Shift = 14
	RegisterTxbcfFieldCf14Mask  = 0x4000
)

// GetCf14 Tx Buffer Cancellation Finished 14
func (r *RegisterTxbcfType) GetCf14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf14Mask) != 0
}

const (
	RegisterTxbcfFieldCf15Shift = 15
	RegisterTxbcfFieldCf15Mask  = 0x8000
)

// GetCf15 Tx Buffer Cancellation Finished 15
func (r *RegisterTxbcfType) GetCf15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf15Mask) != 0
}

const (
	RegisterTxbcfFieldCf16Shift = 16
	RegisterTxbcfFieldCf16Mask  = 0x10000
)

// GetCf16 Tx Buffer Cancellation Finished 16
func (r *RegisterTxbcfType) GetCf16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf16Mask) != 0
}

const (
	RegisterTxbcfFieldCf17Shift = 17
	RegisterTxbcfFieldCf17Mask  = 0x20000
)

// GetCf17 Tx Buffer Cancellation Finished 17
func (r *RegisterTxbcfType) GetCf17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf17Mask) != 0
}

const (
	RegisterTxbcfFieldCf18Shift = 18
	RegisterTxbcfFieldCf18Mask  = 0x40000
)

// GetCf18 Tx Buffer Cancellation Finished 18
func (r *RegisterTxbcfType) GetCf18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf18Mask) != 0
}

const (
	RegisterTxbcfFieldCf19Shift = 19
	RegisterTxbcfFieldCf19Mask  = 0x80000
)

// GetCf19 Tx Buffer Cancellation Finished 19
func (r *RegisterTxbcfType) GetCf19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf19Mask) != 0
}

const (
	RegisterTxbcfFieldCf20Shift = 20
	RegisterTxbcfFieldCf20Mask  = 0x100000
)

// GetCf20 Tx Buffer Cancellation Finished 20
func (r *RegisterTxbcfType) GetCf20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf20Mask) != 0
}

const (
	RegisterTxbcfFieldCf21Shift = 21
	RegisterTxbcfFieldCf21Mask  = 0x200000
)

// GetCf21 Tx Buffer Cancellation Finished 21
func (r *RegisterTxbcfType) GetCf21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf21Mask) != 0
}

const (
	RegisterTxbcfFieldCf22Shift = 22
	RegisterTxbcfFieldCf22Mask  = 0x400000
)

// GetCf22 Tx Buffer Cancellation Finished 22
func (r *RegisterTxbcfType) GetCf22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf22Mask) != 0
}

const (
	RegisterTxbcfFieldCf23Shift = 23
	RegisterTxbcfFieldCf23Mask  = 0x800000
)

// GetCf23 Tx Buffer Cancellation Finished 23
func (r *RegisterTxbcfType) GetCf23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf23Mask) != 0
}

const (
	RegisterTxbcfFieldCf24Shift = 24
	RegisterTxbcfFieldCf24Mask  = 0x1000000
)

// GetCf24 Tx Buffer Cancellation Finished 24
func (r *RegisterTxbcfType) GetCf24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf24Mask) != 0
}

const (
	RegisterTxbcfFieldCf25Shift = 25
	RegisterTxbcfFieldCf25Mask  = 0x2000000
)

// GetCf25 Tx Buffer Cancellation Finished 25
func (r *RegisterTxbcfType) GetCf25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf25Mask) != 0
}

const (
	RegisterTxbcfFieldCf26Shift = 26
	RegisterTxbcfFieldCf26Mask  = 0x4000000
)

// GetCf26 Tx Buffer Cancellation Finished 26
func (r *RegisterTxbcfType) GetCf26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf26Mask) != 0
}

const (
	RegisterTxbcfFieldCf27Shift = 27
	RegisterTxbcfFieldCf27Mask  = 0x8000000
)

// GetCf27 Tx Buffer Cancellation Finished 27
func (r *RegisterTxbcfType) GetCf27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf27Mask) != 0
}

const (
	RegisterTxbcfFieldCf28Shift = 28
	RegisterTxbcfFieldCf28Mask  = 0x10000000
)

// GetCf28 Tx Buffer Cancellation Finished 28
func (r *RegisterTxbcfType) GetCf28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf28Mask) != 0
}

const (
	RegisterTxbcfFieldCf29Shift = 29
	RegisterTxbcfFieldCf29Mask  = 0x20000000
)

// GetCf29 Tx Buffer Cancellation Finished 29
func (r *RegisterTxbcfType) GetCf29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf29Mask) != 0
}

const (
	RegisterTxbcfFieldCf30Shift = 30
	RegisterTxbcfFieldCf30Mask  = 0x40000000
)

// GetCf30 Tx Buffer Cancellation Finished 30
func (r *RegisterTxbcfType) GetCf30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf30Mask) != 0
}

const (
	RegisterTxbcfFieldCf31Shift = 31
	RegisterTxbcfFieldCf31Mask  = 0x80000000
)

// GetCf31 Tx Buffer Cancellation Finished 31
func (r *RegisterTxbcfType) GetCf31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcfFieldCf31Mask) != 0
}

// RegisterTxbtieType Tx Buffer Transmission Interrupt Enable
type RegisterTxbtieType uint32

func (r *RegisterTxbtieType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxbtieType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxbtieType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxbtieType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxbtieType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxbtieFieldTie0Shift = 0
	RegisterTxbtieFieldTie0Mask  = 0x1
)

// GetTie0 Transmission Interrupt Enable 0
func (r *RegisterTxbtieType) GetTie0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie0Mask) != 0
}

// SetTie0 Transmission Interrupt Enable 0
func (r *RegisterTxbtieType) SetTie0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie0Mask)
	}
}

const (
	RegisterTxbtieFieldTie1Shift = 1
	RegisterTxbtieFieldTie1Mask  = 0x2
)

// GetTie1 Transmission Interrupt Enable 1
func (r *RegisterTxbtieType) GetTie1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie1Mask) != 0
}

// SetTie1 Transmission Interrupt Enable 1
func (r *RegisterTxbtieType) SetTie1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie1Mask)
	}
}

const (
	RegisterTxbtieFieldTie2Shift = 2
	RegisterTxbtieFieldTie2Mask  = 0x4
)

// GetTie2 Transmission Interrupt Enable 2
func (r *RegisterTxbtieType) GetTie2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie2Mask) != 0
}

// SetTie2 Transmission Interrupt Enable 2
func (r *RegisterTxbtieType) SetTie2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie2Mask)
	}
}

const (
	RegisterTxbtieFieldTie3Shift = 3
	RegisterTxbtieFieldTie3Mask  = 0x8
)

// GetTie3 Transmission Interrupt Enable 3
func (r *RegisterTxbtieType) GetTie3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie3Mask) != 0
}

// SetTie3 Transmission Interrupt Enable 3
func (r *RegisterTxbtieType) SetTie3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie3Mask)
	}
}

const (
	RegisterTxbtieFieldTie4Shift = 4
	RegisterTxbtieFieldTie4Mask  = 0x10
)

// GetTie4 Transmission Interrupt Enable 4
func (r *RegisterTxbtieType) GetTie4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie4Mask) != 0
}

// SetTie4 Transmission Interrupt Enable 4
func (r *RegisterTxbtieType) SetTie4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie4Mask)
	}
}

const (
	RegisterTxbtieFieldTie5Shift = 5
	RegisterTxbtieFieldTie5Mask  = 0x20
)

// GetTie5 Transmission Interrupt Enable 5
func (r *RegisterTxbtieType) GetTie5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie5Mask) != 0
}

// SetTie5 Transmission Interrupt Enable 5
func (r *RegisterTxbtieType) SetTie5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie5Mask)
	}
}

const (
	RegisterTxbtieFieldTie6Shift = 6
	RegisterTxbtieFieldTie6Mask  = 0x40
)

// GetTie6 Transmission Interrupt Enable 6
func (r *RegisterTxbtieType) GetTie6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie6Mask) != 0
}

// SetTie6 Transmission Interrupt Enable 6
func (r *RegisterTxbtieType) SetTie6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie6Mask)
	}
}

const (
	RegisterTxbtieFieldTie7Shift = 7
	RegisterTxbtieFieldTie7Mask  = 0x80
)

// GetTie7 Transmission Interrupt Enable 7
func (r *RegisterTxbtieType) GetTie7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie7Mask) != 0
}

// SetTie7 Transmission Interrupt Enable 7
func (r *RegisterTxbtieType) SetTie7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie7Mask)
	}
}

const (
	RegisterTxbtieFieldTie8Shift = 8
	RegisterTxbtieFieldTie8Mask  = 0x100
)

// GetTie8 Transmission Interrupt Enable 8
func (r *RegisterTxbtieType) GetTie8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie8Mask) != 0
}

// SetTie8 Transmission Interrupt Enable 8
func (r *RegisterTxbtieType) SetTie8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie8Mask)
	}
}

const (
	RegisterTxbtieFieldTie9Shift = 9
	RegisterTxbtieFieldTie9Mask  = 0x200
)

// GetTie9 Transmission Interrupt Enable 9
func (r *RegisterTxbtieType) GetTie9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie9Mask) != 0
}

// SetTie9 Transmission Interrupt Enable 9
func (r *RegisterTxbtieType) SetTie9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie9Mask)
	}
}

const (
	RegisterTxbtieFieldTie10Shift = 10
	RegisterTxbtieFieldTie10Mask  = 0x400
)

// GetTie10 Transmission Interrupt Enable 10
func (r *RegisterTxbtieType) GetTie10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie10Mask) != 0
}

// SetTie10 Transmission Interrupt Enable 10
func (r *RegisterTxbtieType) SetTie10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie10Mask)
	}
}

const (
	RegisterTxbtieFieldTie11Shift = 11
	RegisterTxbtieFieldTie11Mask  = 0x800
)

// GetTie11 Transmission Interrupt Enable 11
func (r *RegisterTxbtieType) GetTie11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie11Mask) != 0
}

// SetTie11 Transmission Interrupt Enable 11
func (r *RegisterTxbtieType) SetTie11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie11Mask)
	}
}

const (
	RegisterTxbtieFieldTie12Shift = 12
	RegisterTxbtieFieldTie12Mask  = 0x1000
)

// GetTie12 Transmission Interrupt Enable 12
func (r *RegisterTxbtieType) GetTie12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie12Mask) != 0
}

// SetTie12 Transmission Interrupt Enable 12
func (r *RegisterTxbtieType) SetTie12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie12Mask)
	}
}

const (
	RegisterTxbtieFieldTie13Shift = 13
	RegisterTxbtieFieldTie13Mask  = 0x2000
)

// GetTie13 Transmission Interrupt Enable 13
func (r *RegisterTxbtieType) GetTie13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie13Mask) != 0
}

// SetTie13 Transmission Interrupt Enable 13
func (r *RegisterTxbtieType) SetTie13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie13Mask)
	}
}

const (
	RegisterTxbtieFieldTie14Shift = 14
	RegisterTxbtieFieldTie14Mask  = 0x4000
)

// GetTie14 Transmission Interrupt Enable 14
func (r *RegisterTxbtieType) GetTie14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie14Mask) != 0
}

// SetTie14 Transmission Interrupt Enable 14
func (r *RegisterTxbtieType) SetTie14(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie14Mask)
	}
}

const (
	RegisterTxbtieFieldTie15Shift = 15
	RegisterTxbtieFieldTie15Mask  = 0x8000
)

// GetTie15 Transmission Interrupt Enable 15
func (r *RegisterTxbtieType) GetTie15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie15Mask) != 0
}

// SetTie15 Transmission Interrupt Enable 15
func (r *RegisterTxbtieType) SetTie15(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie15Mask)
	}
}

const (
	RegisterTxbtieFieldTie16Shift = 16
	RegisterTxbtieFieldTie16Mask  = 0x10000
)

// GetTie16 Transmission Interrupt Enable 16
func (r *RegisterTxbtieType) GetTie16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie16Mask) != 0
}

// SetTie16 Transmission Interrupt Enable 16
func (r *RegisterTxbtieType) SetTie16(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie16Mask)
	}
}

const (
	RegisterTxbtieFieldTie17Shift = 17
	RegisterTxbtieFieldTie17Mask  = 0x20000
)

// GetTie17 Transmission Interrupt Enable 17
func (r *RegisterTxbtieType) GetTie17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie17Mask) != 0
}

// SetTie17 Transmission Interrupt Enable 17
func (r *RegisterTxbtieType) SetTie17(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie17Mask)
	}
}

const (
	RegisterTxbtieFieldTie18Shift = 18
	RegisterTxbtieFieldTie18Mask  = 0x40000
)

// GetTie18 Transmission Interrupt Enable 18
func (r *RegisterTxbtieType) GetTie18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie18Mask) != 0
}

// SetTie18 Transmission Interrupt Enable 18
func (r *RegisterTxbtieType) SetTie18(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie18Mask)
	}
}

const (
	RegisterTxbtieFieldTie19Shift = 19
	RegisterTxbtieFieldTie19Mask  = 0x80000
)

// GetTie19 Transmission Interrupt Enable 19
func (r *RegisterTxbtieType) GetTie19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie19Mask) != 0
}

// SetTie19 Transmission Interrupt Enable 19
func (r *RegisterTxbtieType) SetTie19(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie19Mask)
	}
}

const (
	RegisterTxbtieFieldTie20Shift = 20
	RegisterTxbtieFieldTie20Mask  = 0x100000
)

// GetTie20 Transmission Interrupt Enable 20
func (r *RegisterTxbtieType) GetTie20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie20Mask) != 0
}

// SetTie20 Transmission Interrupt Enable 20
func (r *RegisterTxbtieType) SetTie20(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie20Mask)
	}
}

const (
	RegisterTxbtieFieldTie21Shift = 21
	RegisterTxbtieFieldTie21Mask  = 0x200000
)

// GetTie21 Transmission Interrupt Enable 21
func (r *RegisterTxbtieType) GetTie21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie21Mask) != 0
}

// SetTie21 Transmission Interrupt Enable 21
func (r *RegisterTxbtieType) SetTie21(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie21Mask)
	}
}

const (
	RegisterTxbtieFieldTie22Shift = 22
	RegisterTxbtieFieldTie22Mask  = 0x400000
)

// GetTie22 Transmission Interrupt Enable 22
func (r *RegisterTxbtieType) GetTie22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie22Mask) != 0
}

// SetTie22 Transmission Interrupt Enable 22
func (r *RegisterTxbtieType) SetTie22(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie22Mask)
	}
}

const (
	RegisterTxbtieFieldTie23Shift = 23
	RegisterTxbtieFieldTie23Mask  = 0x800000
)

// GetTie23 Transmission Interrupt Enable 23
func (r *RegisterTxbtieType) GetTie23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie23Mask) != 0
}

// SetTie23 Transmission Interrupt Enable 23
func (r *RegisterTxbtieType) SetTie23(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie23Mask)
	}
}

const (
	RegisterTxbtieFieldTie24Shift = 24
	RegisterTxbtieFieldTie24Mask  = 0x1000000
)

// GetTie24 Transmission Interrupt Enable 24
func (r *RegisterTxbtieType) GetTie24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie24Mask) != 0
}

// SetTie24 Transmission Interrupt Enable 24
func (r *RegisterTxbtieType) SetTie24(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie24Mask)
	}
}

const (
	RegisterTxbtieFieldTie25Shift = 25
	RegisterTxbtieFieldTie25Mask  = 0x2000000
)

// GetTie25 Transmission Interrupt Enable 25
func (r *RegisterTxbtieType) GetTie25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie25Mask) != 0
}

// SetTie25 Transmission Interrupt Enable 25
func (r *RegisterTxbtieType) SetTie25(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie25Mask)
	}
}

const (
	RegisterTxbtieFieldTie26Shift = 26
	RegisterTxbtieFieldTie26Mask  = 0x4000000
)

// GetTie26 Transmission Interrupt Enable 26
func (r *RegisterTxbtieType) GetTie26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie26Mask) != 0
}

// SetTie26 Transmission Interrupt Enable 26
func (r *RegisterTxbtieType) SetTie26(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie26Mask)
	}
}

const (
	RegisterTxbtieFieldTie27Shift = 27
	RegisterTxbtieFieldTie27Mask  = 0x8000000
)

// GetTie27 Transmission Interrupt Enable 27
func (r *RegisterTxbtieType) GetTie27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie27Mask) != 0
}

// SetTie27 Transmission Interrupt Enable 27
func (r *RegisterTxbtieType) SetTie27(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie27Mask)
	}
}

const (
	RegisterTxbtieFieldTie28Shift = 28
	RegisterTxbtieFieldTie28Mask  = 0x10000000
)

// GetTie28 Transmission Interrupt Enable 28
func (r *RegisterTxbtieType) GetTie28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie28Mask) != 0
}

// SetTie28 Transmission Interrupt Enable 28
func (r *RegisterTxbtieType) SetTie28(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie28Mask)
	}
}

const (
	RegisterTxbtieFieldTie29Shift = 29
	RegisterTxbtieFieldTie29Mask  = 0x20000000
)

// GetTie29 Transmission Interrupt Enable 29
func (r *RegisterTxbtieType) GetTie29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie29Mask) != 0
}

// SetTie29 Transmission Interrupt Enable 29
func (r *RegisterTxbtieType) SetTie29(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie29Mask)
	}
}

const (
	RegisterTxbtieFieldTie30Shift = 30
	RegisterTxbtieFieldTie30Mask  = 0x40000000
)

// GetTie30 Transmission Interrupt Enable 30
func (r *RegisterTxbtieType) GetTie30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie30Mask) != 0
}

// SetTie30 Transmission Interrupt Enable 30
func (r *RegisterTxbtieType) SetTie30(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie30Mask)
	}
}

const (
	RegisterTxbtieFieldTie31Shift = 31
	RegisterTxbtieFieldTie31Mask  = 0x80000000
)

// GetTie31 Transmission Interrupt Enable 31
func (r *RegisterTxbtieType) GetTie31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbtieFieldTie31Mask) != 0
}

// SetTie31 Transmission Interrupt Enable 31
func (r *RegisterTxbtieType) SetTie31(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbtieFieldTie31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbtieFieldTie31Mask)
	}
}

// RegisterTxbcieType Tx Buffer Cancellation Finished Interrupt Enable
type RegisterTxbcieType uint32

func (r *RegisterTxbcieType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxbcieType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxbcieType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxbcieType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxbcieType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxbcieFieldCfie0Shift = 0
	RegisterTxbcieFieldCfie0Mask  = 0x1
)

// GetCfie0 Cancellation Finished Interrupt Enable 0
func (r *RegisterTxbcieType) GetCfie0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie0Mask) != 0
}

// SetCfie0 Cancellation Finished Interrupt Enable 0
func (r *RegisterTxbcieType) SetCfie0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie0Mask)
	}
}

const (
	RegisterTxbcieFieldCfie1Shift = 1
	RegisterTxbcieFieldCfie1Mask  = 0x2
)

// GetCfie1 Cancellation Finished Interrupt Enable 1
func (r *RegisterTxbcieType) GetCfie1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie1Mask) != 0
}

// SetCfie1 Cancellation Finished Interrupt Enable 1
func (r *RegisterTxbcieType) SetCfie1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie1Mask)
	}
}

const (
	RegisterTxbcieFieldCfie2Shift = 2
	RegisterTxbcieFieldCfie2Mask  = 0x4
)

// GetCfie2 Cancellation Finished Interrupt Enable 2
func (r *RegisterTxbcieType) GetCfie2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie2Mask) != 0
}

// SetCfie2 Cancellation Finished Interrupt Enable 2
func (r *RegisterTxbcieType) SetCfie2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie2Mask)
	}
}

const (
	RegisterTxbcieFieldCfie3Shift = 3
	RegisterTxbcieFieldCfie3Mask  = 0x8
)

// GetCfie3 Cancellation Finished Interrupt Enable 3
func (r *RegisterTxbcieType) GetCfie3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie3Mask) != 0
}

// SetCfie3 Cancellation Finished Interrupt Enable 3
func (r *RegisterTxbcieType) SetCfie3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie3Mask)
	}
}

const (
	RegisterTxbcieFieldCfie4Shift = 4
	RegisterTxbcieFieldCfie4Mask  = 0x10
)

// GetCfie4 Cancellation Finished Interrupt Enable 4
func (r *RegisterTxbcieType) GetCfie4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie4Mask) != 0
}

// SetCfie4 Cancellation Finished Interrupt Enable 4
func (r *RegisterTxbcieType) SetCfie4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie4Mask)
	}
}

const (
	RegisterTxbcieFieldCfie5Shift = 5
	RegisterTxbcieFieldCfie5Mask  = 0x20
)

// GetCfie5 Cancellation Finished Interrupt Enable 5
func (r *RegisterTxbcieType) GetCfie5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie5Mask) != 0
}

// SetCfie5 Cancellation Finished Interrupt Enable 5
func (r *RegisterTxbcieType) SetCfie5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie5Mask)
	}
}

const (
	RegisterTxbcieFieldCfie6Shift = 6
	RegisterTxbcieFieldCfie6Mask  = 0x40
)

// GetCfie6 Cancellation Finished Interrupt Enable 6
func (r *RegisterTxbcieType) GetCfie6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie6Mask) != 0
}

// SetCfie6 Cancellation Finished Interrupt Enable 6
func (r *RegisterTxbcieType) SetCfie6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie6Mask)
	}
}

const (
	RegisterTxbcieFieldCfie7Shift = 7
	RegisterTxbcieFieldCfie7Mask  = 0x80
)

// GetCfie7 Cancellation Finished Interrupt Enable 7
func (r *RegisterTxbcieType) GetCfie7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie7Mask) != 0
}

// SetCfie7 Cancellation Finished Interrupt Enable 7
func (r *RegisterTxbcieType) SetCfie7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie7Mask)
	}
}

const (
	RegisterTxbcieFieldCfie8Shift = 8
	RegisterTxbcieFieldCfie8Mask  = 0x100
)

// GetCfie8 Cancellation Finished Interrupt Enable 8
func (r *RegisterTxbcieType) GetCfie8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie8Mask) != 0
}

// SetCfie8 Cancellation Finished Interrupt Enable 8
func (r *RegisterTxbcieType) SetCfie8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie8Mask)
	}
}

const (
	RegisterTxbcieFieldCfie9Shift = 9
	RegisterTxbcieFieldCfie9Mask  = 0x200
)

// GetCfie9 Cancellation Finished Interrupt Enable 9
func (r *RegisterTxbcieType) GetCfie9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie9Mask) != 0
}

// SetCfie9 Cancellation Finished Interrupt Enable 9
func (r *RegisterTxbcieType) SetCfie9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie9Mask)
	}
}

const (
	RegisterTxbcieFieldCfie10Shift = 10
	RegisterTxbcieFieldCfie10Mask  = 0x400
)

// GetCfie10 Cancellation Finished Interrupt Enable 10
func (r *RegisterTxbcieType) GetCfie10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie10Mask) != 0
}

// SetCfie10 Cancellation Finished Interrupt Enable 10
func (r *RegisterTxbcieType) SetCfie10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie10Mask)
	}
}

const (
	RegisterTxbcieFieldCfie11Shift = 11
	RegisterTxbcieFieldCfie11Mask  = 0x800
)

// GetCfie11 Cancellation Finished Interrupt Enable 11
func (r *RegisterTxbcieType) GetCfie11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie11Mask) != 0
}

// SetCfie11 Cancellation Finished Interrupt Enable 11
func (r *RegisterTxbcieType) SetCfie11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie11Mask)
	}
}

const (
	RegisterTxbcieFieldCfie12Shift = 12
	RegisterTxbcieFieldCfie12Mask  = 0x1000
)

// GetCfie12 Cancellation Finished Interrupt Enable 12
func (r *RegisterTxbcieType) GetCfie12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie12Mask) != 0
}

// SetCfie12 Cancellation Finished Interrupt Enable 12
func (r *RegisterTxbcieType) SetCfie12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie12Mask)
	}
}

const (
	RegisterTxbcieFieldCfie13Shift = 13
	RegisterTxbcieFieldCfie13Mask  = 0x2000
)

// GetCfie13 Cancellation Finished Interrupt Enable 13
func (r *RegisterTxbcieType) GetCfie13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie13Mask) != 0
}

// SetCfie13 Cancellation Finished Interrupt Enable 13
func (r *RegisterTxbcieType) SetCfie13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie13Mask)
	}
}

const (
	RegisterTxbcieFieldCfie14Shift = 14
	RegisterTxbcieFieldCfie14Mask  = 0x4000
)

// GetCfie14 Cancellation Finished Interrupt Enable 14
func (r *RegisterTxbcieType) GetCfie14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie14Mask) != 0
}

// SetCfie14 Cancellation Finished Interrupt Enable 14
func (r *RegisterTxbcieType) SetCfie14(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie14Mask)
	}
}

const (
	RegisterTxbcieFieldCfie15Shift = 15
	RegisterTxbcieFieldCfie15Mask  = 0x8000
)

// GetCfie15 Cancellation Finished Interrupt Enable 15
func (r *RegisterTxbcieType) GetCfie15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie15Mask) != 0
}

// SetCfie15 Cancellation Finished Interrupt Enable 15
func (r *RegisterTxbcieType) SetCfie15(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie15Mask)
	}
}

const (
	RegisterTxbcieFieldCfie16Shift = 16
	RegisterTxbcieFieldCfie16Mask  = 0x10000
)

// GetCfie16 Cancellation Finished Interrupt Enable 16
func (r *RegisterTxbcieType) GetCfie16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie16Mask) != 0
}

// SetCfie16 Cancellation Finished Interrupt Enable 16
func (r *RegisterTxbcieType) SetCfie16(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie16Mask)
	}
}

const (
	RegisterTxbcieFieldCfie17Shift = 17
	RegisterTxbcieFieldCfie17Mask  = 0x20000
)

// GetCfie17 Cancellation Finished Interrupt Enable 17
func (r *RegisterTxbcieType) GetCfie17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie17Mask) != 0
}

// SetCfie17 Cancellation Finished Interrupt Enable 17
func (r *RegisterTxbcieType) SetCfie17(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie17Mask)
	}
}

const (
	RegisterTxbcieFieldCfie18Shift = 18
	RegisterTxbcieFieldCfie18Mask  = 0x40000
)

// GetCfie18 Cancellation Finished Interrupt Enable 18
func (r *RegisterTxbcieType) GetCfie18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie18Mask) != 0
}

// SetCfie18 Cancellation Finished Interrupt Enable 18
func (r *RegisterTxbcieType) SetCfie18(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie18Mask)
	}
}

const (
	RegisterTxbcieFieldCfie19Shift = 19
	RegisterTxbcieFieldCfie19Mask  = 0x80000
)

// GetCfie19 Cancellation Finished Interrupt Enable 19
func (r *RegisterTxbcieType) GetCfie19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie19Mask) != 0
}

// SetCfie19 Cancellation Finished Interrupt Enable 19
func (r *RegisterTxbcieType) SetCfie19(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie19Mask)
	}
}

const (
	RegisterTxbcieFieldCfie20Shift = 20
	RegisterTxbcieFieldCfie20Mask  = 0x100000
)

// GetCfie20 Cancellation Finished Interrupt Enable 20
func (r *RegisterTxbcieType) GetCfie20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie20Mask) != 0
}

// SetCfie20 Cancellation Finished Interrupt Enable 20
func (r *RegisterTxbcieType) SetCfie20(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie20Mask)
	}
}

const (
	RegisterTxbcieFieldCfie21Shift = 21
	RegisterTxbcieFieldCfie21Mask  = 0x200000
)

// GetCfie21 Cancellation Finished Interrupt Enable 21
func (r *RegisterTxbcieType) GetCfie21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie21Mask) != 0
}

// SetCfie21 Cancellation Finished Interrupt Enable 21
func (r *RegisterTxbcieType) SetCfie21(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie21Mask)
	}
}

const (
	RegisterTxbcieFieldCfie22Shift = 22
	RegisterTxbcieFieldCfie22Mask  = 0x400000
)

// GetCfie22 Cancellation Finished Interrupt Enable 22
func (r *RegisterTxbcieType) GetCfie22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie22Mask) != 0
}

// SetCfie22 Cancellation Finished Interrupt Enable 22
func (r *RegisterTxbcieType) SetCfie22(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie22Mask)
	}
}

const (
	RegisterTxbcieFieldCfie23Shift = 23
	RegisterTxbcieFieldCfie23Mask  = 0x800000
)

// GetCfie23 Cancellation Finished Interrupt Enable 23
func (r *RegisterTxbcieType) GetCfie23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie23Mask) != 0
}

// SetCfie23 Cancellation Finished Interrupt Enable 23
func (r *RegisterTxbcieType) SetCfie23(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie23Mask)
	}
}

const (
	RegisterTxbcieFieldCfie24Shift = 24
	RegisterTxbcieFieldCfie24Mask  = 0x1000000
)

// GetCfie24 Cancellation Finished Interrupt Enable 24
func (r *RegisterTxbcieType) GetCfie24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie24Mask) != 0
}

// SetCfie24 Cancellation Finished Interrupt Enable 24
func (r *RegisterTxbcieType) SetCfie24(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie24Mask)
	}
}

const (
	RegisterTxbcieFieldCfie25Shift = 25
	RegisterTxbcieFieldCfie25Mask  = 0x2000000
)

// GetCfie25 Cancellation Finished Interrupt Enable 25
func (r *RegisterTxbcieType) GetCfie25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie25Mask) != 0
}

// SetCfie25 Cancellation Finished Interrupt Enable 25
func (r *RegisterTxbcieType) SetCfie25(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie25Mask)
	}
}

const (
	RegisterTxbcieFieldCfie26Shift = 26
	RegisterTxbcieFieldCfie26Mask  = 0x4000000
)

// GetCfie26 Cancellation Finished Interrupt Enable 26
func (r *RegisterTxbcieType) GetCfie26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie26Mask) != 0
}

// SetCfie26 Cancellation Finished Interrupt Enable 26
func (r *RegisterTxbcieType) SetCfie26(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie26Mask)
	}
}

const (
	RegisterTxbcieFieldCfie27Shift = 27
	RegisterTxbcieFieldCfie27Mask  = 0x8000000
)

// GetCfie27 Cancellation Finished Interrupt Enable 27
func (r *RegisterTxbcieType) GetCfie27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie27Mask) != 0
}

// SetCfie27 Cancellation Finished Interrupt Enable 27
func (r *RegisterTxbcieType) SetCfie27(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie27Mask)
	}
}

const (
	RegisterTxbcieFieldCfie28Shift = 28
	RegisterTxbcieFieldCfie28Mask  = 0x10000000
)

// GetCfie28 Cancellation Finished Interrupt Enable 28
func (r *RegisterTxbcieType) GetCfie28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie28Mask) != 0
}

// SetCfie28 Cancellation Finished Interrupt Enable 28
func (r *RegisterTxbcieType) SetCfie28(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie28Mask)
	}
}

const (
	RegisterTxbcieFieldCfie29Shift = 29
	RegisterTxbcieFieldCfie29Mask  = 0x20000000
)

// GetCfie29 Cancellation Finished Interrupt Enable 29
func (r *RegisterTxbcieType) GetCfie29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie29Mask) != 0
}

// SetCfie29 Cancellation Finished Interrupt Enable 29
func (r *RegisterTxbcieType) SetCfie29(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie29Mask)
	}
}

const (
	RegisterTxbcieFieldCfie30Shift = 30
	RegisterTxbcieFieldCfie30Mask  = 0x40000000
)

// GetCfie30 Cancellation Finished Interrupt Enable 30
func (r *RegisterTxbcieType) GetCfie30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie30Mask) != 0
}

// SetCfie30 Cancellation Finished Interrupt Enable 30
func (r *RegisterTxbcieType) SetCfie30(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie30Mask)
	}
}

const (
	RegisterTxbcieFieldCfie31Shift = 31
	RegisterTxbcieFieldCfie31Mask  = 0x80000000
)

// GetCfie31 Cancellation Finished Interrupt Enable 31
func (r *RegisterTxbcieType) GetCfie31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxbcieFieldCfie31Mask) != 0
}

// SetCfie31 Cancellation Finished Interrupt Enable 31
func (r *RegisterTxbcieType) SetCfie31(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxbcieFieldCfie31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxbcieFieldCfie31Mask)
	}
}

// RegisterTxefcType Tx Event FIFO Configuration
type RegisterTxefcType uint32

func (r *RegisterTxefcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxefcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxefcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxefcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxefcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxefcFieldEfsaShift = 0
	RegisterTxefcFieldEfsaMask  = 0xffff
)

// GetEfsa Event FIFO Start Address
func (r *RegisterTxefcType) GetEfsa() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxefcFieldEfsaMask) >> RegisterTxefcFieldEfsaShift)
}

// SetEfsa Event FIFO Start Address
func (r *RegisterTxefcType) SetEfsa(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxefcFieldEfsaMask)|(uint32(value)<<RegisterTxefcFieldEfsaShift))
}

const (
	RegisterTxefcFieldEfsShift = 16
	RegisterTxefcFieldEfsMask  = 0x3f0000
)

// GetEfs Event FIFO Size
func (r *RegisterTxefcType) GetEfs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxefcFieldEfsMask) >> RegisterTxefcFieldEfsShift)
}

// SetEfs Event FIFO Size
func (r *RegisterTxefcType) SetEfs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxefcFieldEfsMask)|(uint32(value)<<RegisterTxefcFieldEfsShift))
}

const (
	RegisterTxefcFieldEfwmShift = 24
	RegisterTxefcFieldEfwmMask  = 0x3f000000
)

// GetEfwm Event FIFO Watermark
func (r *RegisterTxefcType) GetEfwm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxefcFieldEfwmMask) >> RegisterTxefcFieldEfwmShift)
}

// SetEfwm Event FIFO Watermark
func (r *RegisterTxefcType) SetEfwm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxefcFieldEfwmMask)|(uint32(value)<<RegisterTxefcFieldEfwmShift))
}

// RegisterTxefsType Tx Event FIFO Status
type RegisterTxefsType uint32

func (r *RegisterTxefsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxefsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxefsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxefsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxefsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxefsFieldEfflShift = 0
	RegisterTxefsFieldEfflMask  = 0x3f
)

// GetEffl Event FIFO Fill Level
func (r *RegisterTxefsType) GetEffl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxefsFieldEfflMask) >> RegisterTxefsFieldEfflShift)
}

const (
	RegisterTxefsFieldEfgiShift = 8
	RegisterTxefsFieldEfgiMask  = 0x1f00
)

// GetEfgi Event FIFO Get Index
func (r *RegisterTxefsType) GetEfgi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxefsFieldEfgiMask) >> RegisterTxefsFieldEfgiShift)
}

const (
	RegisterTxefsFieldEfpiShift = 16
	RegisterTxefsFieldEfpiMask  = 0x1f0000
)

// GetEfpi Event FIFO Put Index
func (r *RegisterTxefsType) GetEfpi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxefsFieldEfpiMask) >> RegisterTxefsFieldEfpiShift)
}

const (
	RegisterTxefsFieldEffShift = 24
	RegisterTxefsFieldEffMask  = 0x1000000
)

// GetEff Event FIFO Full
func (r *RegisterTxefsType) GetEff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxefsFieldEffMask) != 0
}

const (
	RegisterTxefsFieldTeflShift = 25
	RegisterTxefsFieldTeflMask  = 0x2000000
)

// GetTefl Tx Event FIFO Element Lost
func (r *RegisterTxefsType) GetTefl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxefsFieldTeflMask) != 0
}

// RegisterTxefaType Tx Event FIFO Acknowledge
type RegisterTxefaType uint32

func (r *RegisterTxefaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxefaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxefaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxefaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxefaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxefaFieldEfaiShift = 0
	RegisterTxefaFieldEfaiMask  = 0x1f
)

// GetEfai Event FIFO Acknowledge Index
func (r *RegisterTxefaType) GetEfai() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxefaFieldEfaiMask) >> RegisterTxefaFieldEfaiShift)
}

// SetEfai Event FIFO Acknowledge Index
func (r *RegisterTxefaType) SetEfai(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxefaFieldEfaiMask)|(uint32(value)<<RegisterTxefaFieldEfaiShift))
}
