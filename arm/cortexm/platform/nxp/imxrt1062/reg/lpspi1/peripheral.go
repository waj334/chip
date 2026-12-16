//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package lpspi1

import (
	"unsafe"
	"volatile"
)

var (
	Lpspi1 = (*_lpspi1)(unsafe.Pointer(uintptr(0x40394000)))
	Lpspi2 = (*_lpspi1)(unsafe.Pointer(uintptr(0x40398000)))
	Lpspi3 = (*_lpspi1)(unsafe.Pointer(uintptr(0x4039c000)))
	Lpspi4 = (*_lpspi1)(unsafe.Pointer(uintptr(0x403a0000)))

	Instances = [4]*_lpspi1{
		Lpspi1,
		Lpspi2,
		Lpspi3,
		Lpspi4,
	}
)

type _lpspi1 struct {
	Verid RegisterVeridType
	Param RegisterParamType
	_     [8]byte
	Cr    RegisterCrType
	Sr    RegisterSrType
	Ier   RegisterIerType
	Der   RegisterDerType
	Cfgr0 RegisterCfgr0Type
	Cfgr1 RegisterCfgr1Type
	_     [8]byte
	Dmr0  RegisterDmr0Type
	Dmr1  RegisterDmr1Type
	_     [8]byte
	Ccr   RegisterCcrType
	_     [20]byte
	Fcr   RegisterFcrType
	Fsr   RegisterFsrType
	Tcr   RegisterTcrType
	Tdr   RegisterTdrType
	_     [8]byte
	Rsr   RegisterRsrType
	Rdr   RegisterRdrType
}

// RegisterVeridType Version ID Register
type RegisterVeridType uint32

func (r *RegisterVeridType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVeridType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVeridType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVeridType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVeridType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterVeridFieldFeatureEnumType uint16

const (
	// RegisterVeridFieldFeatureEnumFeature_4 Standard feature set supporting a 32-bit shift register.
	RegisterVeridFieldFeatureEnumFeature_4 RegisterVeridFieldFeatureEnumType = 0x4

	RegisterVeridFieldFeatureShift = 0
	RegisterVeridFieldFeatureMask  = 0xffff
)

// GetFeature Module Identification Number
func (r *RegisterVeridType) GetFeature() RegisterVeridFieldFeatureEnumType {
	return RegisterVeridFieldFeatureEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVeridFieldFeatureMask) >> RegisterVeridFieldFeatureShift)
}

const (
	RegisterVeridFieldMinorShift = 16
	RegisterVeridFieldMinorMask  = 0xff0000
)

// GetMinor Minor Version Number
func (r *RegisterVeridType) GetMinor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVeridFieldMinorMask) >> RegisterVeridFieldMinorShift)
}

const (
	RegisterVeridFieldMajorShift = 24
	RegisterVeridFieldMajorMask  = 0xff000000
)

// GetMajor Major Version Number
func (r *RegisterVeridType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVeridFieldMajorMask) >> RegisterVeridFieldMajorShift)
}

// RegisterParamType Parameter Register
type RegisterParamType uint32

func (r *RegisterParamType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterParamType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterParamType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterParamType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterParamType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterParamFieldTxfifoShift = 0
	RegisterParamFieldTxfifoMask  = 0xff
)

// GetTxfifo Transmit FIFO Size
func (r *RegisterParamType) GetTxfifo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldTxfifoMask) >> RegisterParamFieldTxfifoShift)
}

const (
	RegisterParamFieldRxfifoShift = 8
	RegisterParamFieldRxfifoMask  = 0xff00
)

// GetRxfifo Receive FIFO Size
func (r *RegisterParamType) GetRxfifo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldRxfifoMask) >> RegisterParamFieldRxfifoShift)
}

const (
	RegisterParamFieldPcsnumShift = 16
	RegisterParamFieldPcsnumMask  = 0xff0000
)

// GetPcsnum PCS Number
func (r *RegisterParamType) GetPcsnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldPcsnumMask) >> RegisterParamFieldPcsnumShift)
}

// RegisterCrType Control Register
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

type RegisterCrFieldMenEnumType bool

const (
	// RegisterCrFieldMenEnumMen_0 Module is disabled
	RegisterCrFieldMenEnumMen_0 RegisterCrFieldMenEnumType = false

	// RegisterCrFieldMenEnumMen_1 Module is enabled
	RegisterCrFieldMenEnumMen_1 RegisterCrFieldMenEnumType = true

	RegisterCrFieldMenShift = 0
	RegisterCrFieldMenMask  = 0x1
)

// GetMen Module Enable
func (r *RegisterCrType) GetMen() RegisterCrFieldMenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldMenMask) != 0
}

// SetMen Module Enable
func (r *RegisterCrType) SetMen(value RegisterCrFieldMenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldMenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldMenMask)
	}
}

type RegisterCrFieldRstEnumType bool

const (
	// RegisterCrFieldRstEnumRst_0 Module is not reset
	RegisterCrFieldRstEnumRst_0 RegisterCrFieldRstEnumType = false

	// RegisterCrFieldRstEnumRst_1 Module is reset
	RegisterCrFieldRstEnumRst_1 RegisterCrFieldRstEnumType = true

	RegisterCrFieldRstShift = 1
	RegisterCrFieldRstMask  = 0x2
)

// GetRst Software Reset
func (r *RegisterCrType) GetRst() RegisterCrFieldRstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldRstMask) != 0
}

// SetRst Software Reset
func (r *RegisterCrType) SetRst(value RegisterCrFieldRstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldRstMask)
	}
}

type RegisterCrFieldDozenEnumType bool

const (
	// RegisterCrFieldDozenEnumDozen_0 Module is enabled in Doze mode
	RegisterCrFieldDozenEnumDozen_0 RegisterCrFieldDozenEnumType = false

	// RegisterCrFieldDozenEnumDozen_1 Module is disabled in Doze mode
	RegisterCrFieldDozenEnumDozen_1 RegisterCrFieldDozenEnumType = true

	RegisterCrFieldDozenShift = 2
	RegisterCrFieldDozenMask  = 0x4
)

// GetDozen Doze mode enable
func (r *RegisterCrType) GetDozen() RegisterCrFieldDozenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldDozenMask) != 0
}

// SetDozen Doze mode enable
func (r *RegisterCrType) SetDozen(value RegisterCrFieldDozenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldDozenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldDozenMask)
	}
}

type RegisterCrFieldDbgenEnumType bool

const (
	// RegisterCrFieldDbgenEnumDbgen_0 Module is disabled in debug mode
	RegisterCrFieldDbgenEnumDbgen_0 RegisterCrFieldDbgenEnumType = false

	// RegisterCrFieldDbgenEnumDbgen_1 Module is enabled in debug mode
	RegisterCrFieldDbgenEnumDbgen_1 RegisterCrFieldDbgenEnumType = true

	RegisterCrFieldDbgenShift = 3
	RegisterCrFieldDbgenMask  = 0x8
)

// GetDbgen Debug Enable
func (r *RegisterCrType) GetDbgen() RegisterCrFieldDbgenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrFieldDbgenMask) != 0
}

// SetDbgen Debug Enable
func (r *RegisterCrType) SetDbgen(value RegisterCrFieldDbgenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldDbgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldDbgenMask)
	}
}

type RegisterCrFieldRtfEnumType bool

const (
	// RegisterCrFieldRtfEnumRtf_0 No effect
	RegisterCrFieldRtfEnumRtf_0 RegisterCrFieldRtfEnumType = false

	// RegisterCrFieldRtfEnumRtf_1 Transmit FIFO is reset
	RegisterCrFieldRtfEnumRtf_1 RegisterCrFieldRtfEnumType = true

	RegisterCrFieldRtfShift = 8
	RegisterCrFieldRtfMask  = 0x100
)

// SetRtf Reset Transmit FIFO
func (r *RegisterCrType) SetRtf(value RegisterCrFieldRtfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldRtfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldRtfMask)
	}
}

type RegisterCrFieldRrfEnumType bool

const (
	// RegisterCrFieldRrfEnumRrf_0 No effect
	RegisterCrFieldRrfEnumRrf_0 RegisterCrFieldRrfEnumType = false

	// RegisterCrFieldRrfEnumRrf_1 Receive FIFO is reset
	RegisterCrFieldRrfEnumRrf_1 RegisterCrFieldRrfEnumType = true

	RegisterCrFieldRrfShift = 9
	RegisterCrFieldRrfMask  = 0x200
)

// SetRrf Reset Receive FIFO
func (r *RegisterCrType) SetRrf(value RegisterCrFieldRrfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrFieldRrfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrFieldRrfMask)
	}
}

// RegisterSrType Status Register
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

type RegisterSrFieldTdfEnumType bool

const (
	// RegisterSrFieldTdfEnumTdf_0 Transmit data not requested
	RegisterSrFieldTdfEnumTdf_0 RegisterSrFieldTdfEnumType = false

	// RegisterSrFieldTdfEnumTdf_1 Transmit data is requested
	RegisterSrFieldTdfEnumTdf_1 RegisterSrFieldTdfEnumType = true

	RegisterSrFieldTdfShift = 0
	RegisterSrFieldTdfMask  = 0x1
)

// GetTdf Transmit Data Flag
func (r *RegisterSrType) GetTdf() RegisterSrFieldTdfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTdfMask) != 0
}

type RegisterSrFieldRdfEnumType bool

const (
	// RegisterSrFieldRdfEnumRdf_0 Receive Data is not ready
	RegisterSrFieldRdfEnumRdf_0 RegisterSrFieldRdfEnumType = false

	// RegisterSrFieldRdfEnumRdf_1 Receive data is ready
	RegisterSrFieldRdfEnumRdf_1 RegisterSrFieldRdfEnumType = true

	RegisterSrFieldRdfShift = 1
	RegisterSrFieldRdfMask  = 0x2
)

// GetRdf Receive Data Flag
func (r *RegisterSrType) GetRdf() RegisterSrFieldRdfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRdfMask) != 0
}

type RegisterSrFieldWcfEnumType bool

const (
	// RegisterSrFieldWcfEnumWcf_0 Transfer of a received word has not yet completed
	RegisterSrFieldWcfEnumWcf_0 RegisterSrFieldWcfEnumType = false

	// RegisterSrFieldWcfEnumWcf_1 Transfer of a received word has completed
	RegisterSrFieldWcfEnumWcf_1 RegisterSrFieldWcfEnumType = true

	RegisterSrFieldWcfShift = 8
	RegisterSrFieldWcfMask  = 0x100
)

// GetWcf Word Complete Flag
func (r *RegisterSrType) GetWcf() RegisterSrFieldWcfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldWcfMask) != 0
}

// ClearWcf Word Complete Flag
//
// ClearWcf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearWcf() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldWcfMask)
}

type RegisterSrFieldFcfEnumType bool

const (
	// RegisterSrFieldFcfEnumFcf_0 Frame transfer has not completed
	RegisterSrFieldFcfEnumFcf_0 RegisterSrFieldFcfEnumType = false

	// RegisterSrFieldFcfEnumFcf_1 Frame transfer has completed
	RegisterSrFieldFcfEnumFcf_1 RegisterSrFieldFcfEnumType = true

	RegisterSrFieldFcfShift = 9
	RegisterSrFieldFcfMask  = 0x200
)

// GetFcf Frame Complete Flag
func (r *RegisterSrType) GetFcf() RegisterSrFieldFcfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldFcfMask) != 0
}

// ClearFcf Frame Complete Flag
//
// ClearFcf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearFcf() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldFcfMask)
}

type RegisterSrFieldTcfEnumType bool

const (
	// RegisterSrFieldTcfEnumTcf_0 All transfers have not completed
	RegisterSrFieldTcfEnumTcf_0 RegisterSrFieldTcfEnumType = false

	// RegisterSrFieldTcfEnumTcf_1 All transfers have completed
	RegisterSrFieldTcfEnumTcf_1 RegisterSrFieldTcfEnumType = true

	RegisterSrFieldTcfShift = 10
	RegisterSrFieldTcfMask  = 0x400
)

// GetTcf Transfer Complete Flag
func (r *RegisterSrType) GetTcf() RegisterSrFieldTcfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTcfMask) != 0
}

// ClearTcf Transfer Complete Flag
//
// ClearTcf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearTcf() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldTcfMask)
}

type RegisterSrFieldTefEnumType bool

const (
	// RegisterSrFieldTefEnumTef_0 Transmit FIFO underrun has not occurred
	RegisterSrFieldTefEnumTef_0 RegisterSrFieldTefEnumType = false

	// RegisterSrFieldTefEnumTef_1 Transmit FIFO underrun has occurred
	RegisterSrFieldTefEnumTef_1 RegisterSrFieldTefEnumType = true

	RegisterSrFieldTefShift = 11
	RegisterSrFieldTefMask  = 0x800
)

// GetTef Transmit Error Flag
func (r *RegisterSrType) GetTef() RegisterSrFieldTefEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTefMask) != 0
}

// ClearTef Transmit Error Flag
//
// ClearTef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearTef() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldTefMask)
}

type RegisterSrFieldRefEnumType bool

const (
	// RegisterSrFieldRefEnumRef_0 Receive FIFO has not overflowed
	RegisterSrFieldRefEnumRef_0 RegisterSrFieldRefEnumType = false

	// RegisterSrFieldRefEnumRef_1 Receive FIFO has overflowed
	RegisterSrFieldRefEnumRef_1 RegisterSrFieldRefEnumType = true

	RegisterSrFieldRefShift = 12
	RegisterSrFieldRefMask  = 0x1000
)

// GetRef Receive Error Flag
func (r *RegisterSrType) GetRef() RegisterSrFieldRefEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRefMask) != 0
}

// ClearRef Receive Error Flag
//
// ClearRef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearRef() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldRefMask)
}

type RegisterSrFieldDmfEnumType bool

const (
	// RegisterSrFieldDmfEnumDmf_0 Have not received matching data
	RegisterSrFieldDmfEnumDmf_0 RegisterSrFieldDmfEnumType = false

	// RegisterSrFieldDmfEnumDmf_1 Have received matching data
	RegisterSrFieldDmfEnumDmf_1 RegisterSrFieldDmfEnumType = true

	RegisterSrFieldDmfShift = 13
	RegisterSrFieldDmfMask  = 0x2000
)

// GetDmf Data Match Flag
func (r *RegisterSrType) GetDmf() RegisterSrFieldDmfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldDmfMask) != 0
}

// ClearDmf Data Match Flag
//
// ClearDmf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrType) ClearDmf() {
	volatile.StoreUint32((*uint32)(r), RegisterSrFieldDmfMask)
}

type RegisterSrFieldMbfEnumType bool

const (
	// RegisterSrFieldMbfEnumMbf_0 LPSPI is idle
	RegisterSrFieldMbfEnumMbf_0 RegisterSrFieldMbfEnumType = false

	// RegisterSrFieldMbfEnumMbf_1 LPSPI is busy
	RegisterSrFieldMbfEnumMbf_1 RegisterSrFieldMbfEnumType = true

	RegisterSrFieldMbfShift = 24
	RegisterSrFieldMbfMask  = 0x1000000
)

// GetMbf Module Busy Flag
func (r *RegisterSrType) GetMbf() RegisterSrFieldMbfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldMbfMask) != 0
}

// RegisterIerType Interrupt Enable Register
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

type RegisterIerFieldTdieEnumType bool

const (
	// RegisterIerFieldTdieEnumTdie_0 Disabled
	RegisterIerFieldTdieEnumTdie_0 RegisterIerFieldTdieEnumType = false

	// RegisterIerFieldTdieEnumTdie_1 Enabled
	RegisterIerFieldTdieEnumTdie_1 RegisterIerFieldTdieEnumType = true

	RegisterIerFieldTdieShift = 0
	RegisterIerFieldTdieMask  = 0x1
)

// GetTdie Transmit Data Interrupt Enable
func (r *RegisterIerType) GetTdie() RegisterIerFieldTdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldTdieMask) != 0
}

// SetTdie Transmit Data Interrupt Enable
func (r *RegisterIerType) SetTdie(value RegisterIerFieldTdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldTdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldTdieMask)
	}
}

type RegisterIerFieldRdieEnumType bool

const (
	// RegisterIerFieldRdieEnumRdie_0 Disabled
	RegisterIerFieldRdieEnumRdie_0 RegisterIerFieldRdieEnumType = false

	// RegisterIerFieldRdieEnumRdie_1 Enabled
	RegisterIerFieldRdieEnumRdie_1 RegisterIerFieldRdieEnumType = true

	RegisterIerFieldRdieShift = 1
	RegisterIerFieldRdieMask  = 0x2
)

// GetRdie Receive Data Interrupt Enable
func (r *RegisterIerType) GetRdie() RegisterIerFieldRdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldRdieMask) != 0
}

// SetRdie Receive Data Interrupt Enable
func (r *RegisterIerType) SetRdie(value RegisterIerFieldRdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldRdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRdieMask)
	}
}

type RegisterIerFieldWcieEnumType bool

const (
	// RegisterIerFieldWcieEnumWcie_0 Disabled
	RegisterIerFieldWcieEnumWcie_0 RegisterIerFieldWcieEnumType = false

	// RegisterIerFieldWcieEnumWcie_1 Enabled
	RegisterIerFieldWcieEnumWcie_1 RegisterIerFieldWcieEnumType = true

	RegisterIerFieldWcieShift = 8
	RegisterIerFieldWcieMask  = 0x100
)

// GetWcie Word Complete Interrupt Enable
func (r *RegisterIerType) GetWcie() RegisterIerFieldWcieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldWcieMask) != 0
}

// SetWcie Word Complete Interrupt Enable
func (r *RegisterIerType) SetWcie(value RegisterIerFieldWcieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldWcieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldWcieMask)
	}
}

type RegisterIerFieldFcieEnumType bool

const (
	// RegisterIerFieldFcieEnumFcie_0 Disabled
	RegisterIerFieldFcieEnumFcie_0 RegisterIerFieldFcieEnumType = false

	// RegisterIerFieldFcieEnumFcie_1 Enabled
	RegisterIerFieldFcieEnumFcie_1 RegisterIerFieldFcieEnumType = true

	RegisterIerFieldFcieShift = 9
	RegisterIerFieldFcieMask  = 0x200
)

// GetFcie Frame Complete Interrupt Enable
func (r *RegisterIerType) GetFcie() RegisterIerFieldFcieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldFcieMask) != 0
}

// SetFcie Frame Complete Interrupt Enable
func (r *RegisterIerType) SetFcie(value RegisterIerFieldFcieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldFcieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldFcieMask)
	}
}

type RegisterIerFieldTcieEnumType bool

const (
	// RegisterIerFieldTcieEnumTcie_0 Disabled
	RegisterIerFieldTcieEnumTcie_0 RegisterIerFieldTcieEnumType = false

	// RegisterIerFieldTcieEnumTcie_1 Enabled
	RegisterIerFieldTcieEnumTcie_1 RegisterIerFieldTcieEnumType = true

	RegisterIerFieldTcieShift = 10
	RegisterIerFieldTcieMask  = 0x400
)

// GetTcie Transfer Complete Interrupt Enable
func (r *RegisterIerType) GetTcie() RegisterIerFieldTcieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldTcieMask) != 0
}

// SetTcie Transfer Complete Interrupt Enable
func (r *RegisterIerType) SetTcie(value RegisterIerFieldTcieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldTcieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldTcieMask)
	}
}

type RegisterIerFieldTeieEnumType bool

const (
	// RegisterIerFieldTeieEnumTeie_0 Disabled
	RegisterIerFieldTeieEnumTeie_0 RegisterIerFieldTeieEnumType = false

	// RegisterIerFieldTeieEnumTeie_1 Enabled
	RegisterIerFieldTeieEnumTeie_1 RegisterIerFieldTeieEnumType = true

	RegisterIerFieldTeieShift = 11
	RegisterIerFieldTeieMask  = 0x800
)

// GetTeie Transmit Error Interrupt Enable
func (r *RegisterIerType) GetTeie() RegisterIerFieldTeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldTeieMask) != 0
}

// SetTeie Transmit Error Interrupt Enable
func (r *RegisterIerType) SetTeie(value RegisterIerFieldTeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldTeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldTeieMask)
	}
}

type RegisterIerFieldReieEnumType bool

const (
	// RegisterIerFieldReieEnumReie_0 Disabled
	RegisterIerFieldReieEnumReie_0 RegisterIerFieldReieEnumType = false

	// RegisterIerFieldReieEnumReie_1 Enabled
	RegisterIerFieldReieEnumReie_1 RegisterIerFieldReieEnumType = true

	RegisterIerFieldReieShift = 12
	RegisterIerFieldReieMask  = 0x1000
)

// GetReie Receive Error Interrupt Enable
func (r *RegisterIerType) GetReie() RegisterIerFieldReieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldReieMask) != 0
}

// SetReie Receive Error Interrupt Enable
func (r *RegisterIerType) SetReie(value RegisterIerFieldReieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldReieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldReieMask)
	}
}

type RegisterIerFieldDmieEnumType bool

const (
	// RegisterIerFieldDmieEnumDmie_0 Disabled
	RegisterIerFieldDmieEnumDmie_0 RegisterIerFieldDmieEnumType = false

	// RegisterIerFieldDmieEnumDmie_1 Enabled
	RegisterIerFieldDmieEnumDmie_1 RegisterIerFieldDmieEnumType = true

	RegisterIerFieldDmieShift = 13
	RegisterIerFieldDmieMask  = 0x2000
)

// GetDmie Data Match Interrupt Enable
func (r *RegisterIerType) GetDmie() RegisterIerFieldDmieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldDmieMask) != 0
}

// SetDmie Data Match Interrupt Enable
func (r *RegisterIerType) SetDmie(value RegisterIerFieldDmieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldDmieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldDmieMask)
	}
}

// RegisterDerType DMA Enable Register
type RegisterDerType uint32

func (r *RegisterDerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDerFieldTddeEnumType bool

const (
	// RegisterDerFieldTddeEnumTdde_0 DMA request is disabled
	RegisterDerFieldTddeEnumTdde_0 RegisterDerFieldTddeEnumType = false

	// RegisterDerFieldTddeEnumTdde_1 DMA request is enabled
	RegisterDerFieldTddeEnumTdde_1 RegisterDerFieldTddeEnumType = true

	RegisterDerFieldTddeShift = 0
	RegisterDerFieldTddeMask  = 0x1
)

// GetTdde Transmit Data DMA Enable
func (r *RegisterDerType) GetTdde() RegisterDerFieldTddeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDerFieldTddeMask) != 0
}

// SetTdde Transmit Data DMA Enable
func (r *RegisterDerType) SetTdde(value RegisterDerFieldTddeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDerFieldTddeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDerFieldTddeMask)
	}
}

type RegisterDerFieldRddeEnumType bool

const (
	// RegisterDerFieldRddeEnumRdde_0 DMA request is disabled
	RegisterDerFieldRddeEnumRdde_0 RegisterDerFieldRddeEnumType = false

	// RegisterDerFieldRddeEnumRdde_1 DMA request is enabled
	RegisterDerFieldRddeEnumRdde_1 RegisterDerFieldRddeEnumType = true

	RegisterDerFieldRddeShift = 1
	RegisterDerFieldRddeMask  = 0x2
)

// GetRdde Receive Data DMA Enable
func (r *RegisterDerType) GetRdde() RegisterDerFieldRddeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDerFieldRddeMask) != 0
}

// SetRdde Receive Data DMA Enable
func (r *RegisterDerType) SetRdde(value RegisterDerFieldRddeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDerFieldRddeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDerFieldRddeMask)
	}
}

// RegisterCfgr0Type Configuration Register 0
type RegisterCfgr0Type uint32

func (r *RegisterCfgr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfgr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfgr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfgr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfgr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCfgr0FieldHrenEnumType bool

const (
	// RegisterCfgr0FieldHrenEnumHren_0 Host request is disabled
	RegisterCfgr0FieldHrenEnumHren_0 RegisterCfgr0FieldHrenEnumType = false

	// RegisterCfgr0FieldHrenEnumHren_1 Host request is enabled
	RegisterCfgr0FieldHrenEnumHren_1 RegisterCfgr0FieldHrenEnumType = true

	RegisterCfgr0FieldHrenShift = 0
	RegisterCfgr0FieldHrenMask  = 0x1
)

// GetHren Host Request Enable
func (r *RegisterCfgr0Type) GetHren() RegisterCfgr0FieldHrenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr0FieldHrenMask) != 0
}

// SetHren Host Request Enable
func (r *RegisterCfgr0Type) SetHren(value RegisterCfgr0FieldHrenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr0FieldHrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr0FieldHrenMask)
	}
}

type RegisterCfgr0FieldHrpolEnumType bool

const (
	// RegisterCfgr0FieldHrpolEnumHrpol_0 Active low
	RegisterCfgr0FieldHrpolEnumHrpol_0 RegisterCfgr0FieldHrpolEnumType = false

	// RegisterCfgr0FieldHrpolEnumHrpol_1 Active high
	RegisterCfgr0FieldHrpolEnumHrpol_1 RegisterCfgr0FieldHrpolEnumType = true

	RegisterCfgr0FieldHrpolShift = 1
	RegisterCfgr0FieldHrpolMask  = 0x2
)

// GetHrpol Host Request Polarity
func (r *RegisterCfgr0Type) GetHrpol() RegisterCfgr0FieldHrpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr0FieldHrpolMask) != 0
}

// SetHrpol Host Request Polarity
func (r *RegisterCfgr0Type) SetHrpol(value RegisterCfgr0FieldHrpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr0FieldHrpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr0FieldHrpolMask)
	}
}

type RegisterCfgr0FieldHrselEnumType bool

const (
	// RegisterCfgr0FieldHrselEnumHrsel_0 Host request input is the LPSPI_HREQ pin
	RegisterCfgr0FieldHrselEnumHrsel_0 RegisterCfgr0FieldHrselEnumType = false

	// RegisterCfgr0FieldHrselEnumHrsel_1 Host request input is the input trigger
	RegisterCfgr0FieldHrselEnumHrsel_1 RegisterCfgr0FieldHrselEnumType = true

	RegisterCfgr0FieldHrselShift = 2
	RegisterCfgr0FieldHrselMask  = 0x4
)

// GetHrsel Host Request Select
func (r *RegisterCfgr0Type) GetHrsel() RegisterCfgr0FieldHrselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr0FieldHrselMask) != 0
}

// SetHrsel Host Request Select
func (r *RegisterCfgr0Type) SetHrsel(value RegisterCfgr0FieldHrselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr0FieldHrselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr0FieldHrselMask)
	}
}

type RegisterCfgr0FieldCirfifoEnumType bool

const (
	// RegisterCfgr0FieldCirfifoEnumCirfifo_0 Circular FIFO is disabled
	RegisterCfgr0FieldCirfifoEnumCirfifo_0 RegisterCfgr0FieldCirfifoEnumType = false

	// RegisterCfgr0FieldCirfifoEnumCirfifo_1 Circular FIFO is enabled
	RegisterCfgr0FieldCirfifoEnumCirfifo_1 RegisterCfgr0FieldCirfifoEnumType = true

	RegisterCfgr0FieldCirfifoShift = 8
	RegisterCfgr0FieldCirfifoMask  = 0x100
)

// GetCirfifo Circular FIFO Enable
func (r *RegisterCfgr0Type) GetCirfifo() RegisterCfgr0FieldCirfifoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr0FieldCirfifoMask) != 0
}

// SetCirfifo Circular FIFO Enable
func (r *RegisterCfgr0Type) SetCirfifo(value RegisterCfgr0FieldCirfifoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr0FieldCirfifoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr0FieldCirfifoMask)
	}
}

type RegisterCfgr0FieldRdmoEnumType bool

const (
	// RegisterCfgr0FieldRdmoEnumRdmo_0 Received data is stored in the receive FIFO as in normal operations
	RegisterCfgr0FieldRdmoEnumRdmo_0 RegisterCfgr0FieldRdmoEnumType = false

	// RegisterCfgr0FieldRdmoEnumRdmo_1 Received data is discarded unless the Data Match Flag (DMF) is set
	RegisterCfgr0FieldRdmoEnumRdmo_1 RegisterCfgr0FieldRdmoEnumType = true

	RegisterCfgr0FieldRdmoShift = 9
	RegisterCfgr0FieldRdmoMask  = 0x200
)

// GetRdmo Receive Data Match Only
func (r *RegisterCfgr0Type) GetRdmo() RegisterCfgr0FieldRdmoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr0FieldRdmoMask) != 0
}

// SetRdmo Receive Data Match Only
func (r *RegisterCfgr0Type) SetRdmo(value RegisterCfgr0FieldRdmoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr0FieldRdmoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr0FieldRdmoMask)
	}
}

// RegisterCfgr1Type Configuration Register 1
type RegisterCfgr1Type uint32

func (r *RegisterCfgr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfgr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfgr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfgr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfgr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCfgr1FieldMasterEnumType bool

const (
	// RegisterCfgr1FieldMasterEnumMaster_0 Slave mode
	RegisterCfgr1FieldMasterEnumMaster_0 RegisterCfgr1FieldMasterEnumType = false

	// RegisterCfgr1FieldMasterEnumMaster_1 Master mode
	RegisterCfgr1FieldMasterEnumMaster_1 RegisterCfgr1FieldMasterEnumType = true

	RegisterCfgr1FieldMasterShift = 0
	RegisterCfgr1FieldMasterMask  = 0x1
)

// GetMaster Master Mode
func (r *RegisterCfgr1Type) GetMaster() RegisterCfgr1FieldMasterEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr1FieldMasterMask) != 0
}

// SetMaster Master Mode
func (r *RegisterCfgr1Type) SetMaster(value RegisterCfgr1FieldMasterEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr1FieldMasterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr1FieldMasterMask)
	}
}

type RegisterCfgr1FieldSampleEnumType bool

const (
	// RegisterCfgr1FieldSampleEnumSample_0 Input data is sampled on SCK edge
	RegisterCfgr1FieldSampleEnumSample_0 RegisterCfgr1FieldSampleEnumType = false

	// RegisterCfgr1FieldSampleEnumSample_1 Input data is sampled on delayed SCK edge
	RegisterCfgr1FieldSampleEnumSample_1 RegisterCfgr1FieldSampleEnumType = true

	RegisterCfgr1FieldSampleShift = 1
	RegisterCfgr1FieldSampleMask  = 0x2
)

// GetSample Sample Point
func (r *RegisterCfgr1Type) GetSample() RegisterCfgr1FieldSampleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr1FieldSampleMask) != 0
}

// SetSample Sample Point
func (r *RegisterCfgr1Type) SetSample(value RegisterCfgr1FieldSampleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr1FieldSampleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr1FieldSampleMask)
	}
}

type RegisterCfgr1FieldAutopcsEnumType bool

const (
	// RegisterCfgr1FieldAutopcsEnumAutopcs_0 Automatic PCS generation is disabled
	RegisterCfgr1FieldAutopcsEnumAutopcs_0 RegisterCfgr1FieldAutopcsEnumType = false

	// RegisterCfgr1FieldAutopcsEnumAutopcs_1 Automatic PCS generation is enabled
	RegisterCfgr1FieldAutopcsEnumAutopcs_1 RegisterCfgr1FieldAutopcsEnumType = true

	RegisterCfgr1FieldAutopcsShift = 2
	RegisterCfgr1FieldAutopcsMask  = 0x4
)

// GetAutopcs Automatic PCS
func (r *RegisterCfgr1Type) GetAutopcs() RegisterCfgr1FieldAutopcsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr1FieldAutopcsMask) != 0
}

// SetAutopcs Automatic PCS
func (r *RegisterCfgr1Type) SetAutopcs(value RegisterCfgr1FieldAutopcsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr1FieldAutopcsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr1FieldAutopcsMask)
	}
}

type RegisterCfgr1FieldNostallEnumType bool

const (
	// RegisterCfgr1FieldNostallEnumNostall_0 Transfers will stall when the transmit FIFO is empty or the receive FIFO is full
	RegisterCfgr1FieldNostallEnumNostall_0 RegisterCfgr1FieldNostallEnumType = false

	// RegisterCfgr1FieldNostallEnumNostall_1 Transfers will not stall, allowing transmit FIFO underruns or receive FIFO overruns to occur
	RegisterCfgr1FieldNostallEnumNostall_1 RegisterCfgr1FieldNostallEnumType = true

	RegisterCfgr1FieldNostallShift = 3
	RegisterCfgr1FieldNostallMask  = 0x8
)

// GetNostall No Stall
func (r *RegisterCfgr1Type) GetNostall() RegisterCfgr1FieldNostallEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr1FieldNostallMask) != 0
}

// SetNostall No Stall
func (r *RegisterCfgr1Type) SetNostall(value RegisterCfgr1FieldNostallEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr1FieldNostallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr1FieldNostallMask)
	}
}

type RegisterCfgr1FieldPcspolEnumType uint8

const (
	// RegisterCfgr1FieldPcspolEnumPcspol_0 The Peripheral Chip Select pin PCSx is active low
	RegisterCfgr1FieldPcspolEnumPcspol_0 RegisterCfgr1FieldPcspolEnumType = 0x0

	// RegisterCfgr1FieldPcspolEnumPcspol_1 The Peripheral Chip Select pin PCSx is active high
	RegisterCfgr1FieldPcspolEnumPcspol_1 RegisterCfgr1FieldPcspolEnumType = 0x1

	RegisterCfgr1FieldPcspolShift = 8
	RegisterCfgr1FieldPcspolMask  = 0xf00
)

// GetPcspol Peripheral Chip Select Polarity
func (r *RegisterCfgr1Type) GetPcspol() RegisterCfgr1FieldPcspolEnumType {
	return RegisterCfgr1FieldPcspolEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgr1FieldPcspolMask) >> RegisterCfgr1FieldPcspolShift)
}

// SetPcspol Peripheral Chip Select Polarity
func (r *RegisterCfgr1Type) SetPcspol(value RegisterCfgr1FieldPcspolEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgr1FieldPcspolMask)|(uint32(value)<<RegisterCfgr1FieldPcspolShift))
}

type RegisterCfgr1FieldMatcfgEnumType uint8

const (
	// RegisterCfgr1FieldMatcfgEnumMatcfg_0 Match is disabled
	RegisterCfgr1FieldMatcfgEnumMatcfg_0 RegisterCfgr1FieldMatcfgEnumType = 0x0

	// RegisterCfgr1FieldMatcfgEnumMatcfg_2 010b - Match is enabled, if 1st data word equals MATCH0 OR MATCH1, i.e., (1st data word = MATCH0 + MATCH1)
	RegisterCfgr1FieldMatcfgEnumMatcfg_2 RegisterCfgr1FieldMatcfgEnumType = 0x2

	// RegisterCfgr1FieldMatcfgEnumMatcfg_3 011b - Match is enabled, if any data word equals MATCH0 OR MATCH1, i.e., (any data word = MATCH0 + MATCH1)
	RegisterCfgr1FieldMatcfgEnumMatcfg_3 RegisterCfgr1FieldMatcfgEnumType = 0x3

	// RegisterCfgr1FieldMatcfgEnumMatcfg_4 100b - Match is enabled, if 1st data word equals MATCH0 AND 2nd data word equals MATCH1, i.e., [(1st data word = MATCH0) * (2nd data word = MATCH1)]
	RegisterCfgr1FieldMatcfgEnumMatcfg_4 RegisterCfgr1FieldMatcfgEnumType = 0x4

	// RegisterCfgr1FieldMatcfgEnumMatcfg_5 101b - Match is enabled, if any data word equals MATCH0 AND the next data word equals MATCH1, i.e., [(any data word = MATCH0) * (next data word = MATCH1)]
	RegisterCfgr1FieldMatcfgEnumMatcfg_5 RegisterCfgr1FieldMatcfgEnumType = 0x5

	// RegisterCfgr1FieldMatcfgEnumMatcfg_6 110b - Match is enabled, if (1st data word AND MATCH1) equals (MATCH0 AND MATCH1), i.e., [(1st data word * MATCH1) = (MATCH0 * MATCH1)]
	RegisterCfgr1FieldMatcfgEnumMatcfg_6 RegisterCfgr1FieldMatcfgEnumType = 0x6

	// RegisterCfgr1FieldMatcfgEnumMatcfg_7 111b - Match is enabled, if (any data word AND MATCH1) equals (MATCH0 AND MATCH1), i.e., [(any data word * MATCH1) = (MATCH0 * MATCH1)]
	RegisterCfgr1FieldMatcfgEnumMatcfg_7 RegisterCfgr1FieldMatcfgEnumType = 0x7

	RegisterCfgr1FieldMatcfgShift = 16
	RegisterCfgr1FieldMatcfgMask  = 0x70000
)

// GetMatcfg Match Configuration
func (r *RegisterCfgr1Type) GetMatcfg() RegisterCfgr1FieldMatcfgEnumType {
	return RegisterCfgr1FieldMatcfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgr1FieldMatcfgMask) >> RegisterCfgr1FieldMatcfgShift)
}

// SetMatcfg Match Configuration
func (r *RegisterCfgr1Type) SetMatcfg(value RegisterCfgr1FieldMatcfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgr1FieldMatcfgMask)|(uint32(value)<<RegisterCfgr1FieldMatcfgShift))
}

type RegisterCfgr1FieldPincfgEnumType uint8

const (
	// RegisterCfgr1FieldPincfgEnumPincfg_0 SIN is used for input data and SOUT is used for output data
	RegisterCfgr1FieldPincfgEnumPincfg_0 RegisterCfgr1FieldPincfgEnumType = 0x0

	// RegisterCfgr1FieldPincfgEnumPincfg_1 SIN is used for both input and output data
	RegisterCfgr1FieldPincfgEnumPincfg_1 RegisterCfgr1FieldPincfgEnumType = 0x1

	// RegisterCfgr1FieldPincfgEnumPincfg_2 SOUT is used for both input and output data
	RegisterCfgr1FieldPincfgEnumPincfg_2 RegisterCfgr1FieldPincfgEnumType = 0x2

	// RegisterCfgr1FieldPincfgEnumPincfg_3 SOUT is used for input data and SIN is used for output data
	RegisterCfgr1FieldPincfgEnumPincfg_3 RegisterCfgr1FieldPincfgEnumType = 0x3

	RegisterCfgr1FieldPincfgShift = 24
	RegisterCfgr1FieldPincfgMask  = 0x3000000
)

// GetPincfg Pin Configuration
func (r *RegisterCfgr1Type) GetPincfg() RegisterCfgr1FieldPincfgEnumType {
	return RegisterCfgr1FieldPincfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgr1FieldPincfgMask) >> RegisterCfgr1FieldPincfgShift)
}

// SetPincfg Pin Configuration
func (r *RegisterCfgr1Type) SetPincfg(value RegisterCfgr1FieldPincfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgr1FieldPincfgMask)|(uint32(value)<<RegisterCfgr1FieldPincfgShift))
}

type RegisterCfgr1FieldOutcfgEnumType bool

const (
	// RegisterCfgr1FieldOutcfgEnumOutcfg_0 Output data retains last value when chip select is negated
	RegisterCfgr1FieldOutcfgEnumOutcfg_0 RegisterCfgr1FieldOutcfgEnumType = false

	// RegisterCfgr1FieldOutcfgEnumOutcfg_1 Output data is tristated when chip select is negated
	RegisterCfgr1FieldOutcfgEnumOutcfg_1 RegisterCfgr1FieldOutcfgEnumType = true

	RegisterCfgr1FieldOutcfgShift = 26
	RegisterCfgr1FieldOutcfgMask  = 0x4000000
)

// GetOutcfg Output Config
func (r *RegisterCfgr1Type) GetOutcfg() RegisterCfgr1FieldOutcfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr1FieldOutcfgMask) != 0
}

// SetOutcfg Output Config
func (r *RegisterCfgr1Type) SetOutcfg(value RegisterCfgr1FieldOutcfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr1FieldOutcfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr1FieldOutcfgMask)
	}
}

type RegisterCfgr1FieldPcscfgEnumType bool

const (
	// RegisterCfgr1FieldPcscfgEnumPcscfg_0 PCS[3:2] are enabled
	RegisterCfgr1FieldPcscfgEnumPcscfg_0 RegisterCfgr1FieldPcscfgEnumType = false

	// RegisterCfgr1FieldPcscfgEnumPcscfg_1 PCS[3:2] are disabled
	RegisterCfgr1FieldPcscfgEnumPcscfg_1 RegisterCfgr1FieldPcscfgEnumType = true

	RegisterCfgr1FieldPcscfgShift = 27
	RegisterCfgr1FieldPcscfgMask  = 0x8000000
)

// GetPcscfg Peripheral Chip Select Configuration
func (r *RegisterCfgr1Type) GetPcscfg() RegisterCfgr1FieldPcscfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgr1FieldPcscfgMask) != 0
}

// SetPcscfg Peripheral Chip Select Configuration
func (r *RegisterCfgr1Type) SetPcscfg(value RegisterCfgr1FieldPcscfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgr1FieldPcscfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgr1FieldPcscfgMask)
	}
}

// RegisterDmr0Type Data Match Register 0
type RegisterDmr0Type uint32

func (r *RegisterDmr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmr0FieldMatch0Shift = 0
	RegisterDmr0FieldMatch0Mask  = 0xffffffff
)

// GetMatch0 Match 0 Value
func (r *RegisterDmr0Type) GetMatch0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmr0FieldMatch0Mask) >> RegisterDmr0FieldMatch0Shift)
}

// SetMatch0 Match 0 Value
func (r *RegisterDmr0Type) SetMatch0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmr0FieldMatch0Mask)|(uint32(value)<<RegisterDmr0FieldMatch0Shift))
}

// RegisterDmr1Type Data Match Register 1
type RegisterDmr1Type uint32

func (r *RegisterDmr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmr1FieldMatch1Shift = 0
	RegisterDmr1FieldMatch1Mask  = 0xffffffff
)

// GetMatch1 Match 1 Value
func (r *RegisterDmr1Type) GetMatch1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmr1FieldMatch1Mask) >> RegisterDmr1FieldMatch1Shift)
}

// SetMatch1 Match 1 Value
func (r *RegisterDmr1Type) SetMatch1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmr1FieldMatch1Mask)|(uint32(value)<<RegisterDmr1FieldMatch1Shift))
}

// RegisterCcrType Clock Configuration Register
type RegisterCcrType uint32

func (r *RegisterCcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcrFieldSckdivShift = 0
	RegisterCcrFieldSckdivMask  = 0xff
)

// GetSckdiv SCK Divider
func (r *RegisterCcrType) GetSckdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldSckdivMask) >> RegisterCcrFieldSckdivShift)
}

// SetSckdiv SCK Divider
func (r *RegisterCcrType) SetSckdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldSckdivMask)|(uint32(value)<<RegisterCcrFieldSckdivShift))
}

const (
	RegisterCcrFieldDbtShift = 8
	RegisterCcrFieldDbtMask  = 0xff00
)

// GetDbt Delay Between Transfers
func (r *RegisterCcrType) GetDbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldDbtMask) >> RegisterCcrFieldDbtShift)
}

// SetDbt Delay Between Transfers
func (r *RegisterCcrType) SetDbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldDbtMask)|(uint32(value)<<RegisterCcrFieldDbtShift))
}

const (
	RegisterCcrFieldPcssckShift = 16
	RegisterCcrFieldPcssckMask  = 0xff0000
)

// GetPcssck PCS-to-SCK Delay
func (r *RegisterCcrType) GetPcssck() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldPcssckMask) >> RegisterCcrFieldPcssckShift)
}

// SetPcssck PCS-to-SCK Delay
func (r *RegisterCcrType) SetPcssck(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldPcssckMask)|(uint32(value)<<RegisterCcrFieldPcssckShift))
}

const (
	RegisterCcrFieldSckpcsShift = 24
	RegisterCcrFieldSckpcsMask  = 0xff000000
)

// GetSckpcs SCK-to-PCS Delay
func (r *RegisterCcrType) GetSckpcs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldSckpcsMask) >> RegisterCcrFieldSckpcsShift)
}

// SetSckpcs SCK-to-PCS Delay
func (r *RegisterCcrType) SetSckpcs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldSckpcsMask)|(uint32(value)<<RegisterCcrFieldSckpcsShift))
}

// RegisterFcrType FIFO Control Register
type RegisterFcrType uint32

func (r *RegisterFcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFcrFieldTxwaterShift = 0
	RegisterFcrFieldTxwaterMask  = 0xf
)

// GetTxwater Transmit FIFO Watermark
func (r *RegisterFcrType) GetTxwater() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFcrFieldTxwaterMask) >> RegisterFcrFieldTxwaterShift)
}

// SetTxwater Transmit FIFO Watermark
func (r *RegisterFcrType) SetTxwater(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFcrFieldTxwaterMask)|(uint32(value)<<RegisterFcrFieldTxwaterShift))
}

const (
	RegisterFcrFieldRxwaterShift = 16
	RegisterFcrFieldRxwaterMask  = 0xf0000
)

// GetRxwater Receive FIFO Watermark
func (r *RegisterFcrType) GetRxwater() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFcrFieldRxwaterMask) >> RegisterFcrFieldRxwaterShift)
}

// SetRxwater Receive FIFO Watermark
func (r *RegisterFcrType) SetRxwater(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFcrFieldRxwaterMask)|(uint32(value)<<RegisterFcrFieldRxwaterShift))
}

// RegisterFsrType FIFO Status Register
type RegisterFsrType uint32

func (r *RegisterFsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFsrFieldTxcountShift = 0
	RegisterFsrFieldTxcountMask  = 0x1f
)

// GetTxcount Transmit FIFO Count
func (r *RegisterFsrType) GetTxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsrFieldTxcountMask) >> RegisterFsrFieldTxcountShift)
}

const (
	RegisterFsrFieldRxcountShift = 16
	RegisterFsrFieldRxcountMask  = 0x1f0000
)

// GetRxcount Receive FIFO Count
func (r *RegisterFsrType) GetRxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsrFieldRxcountMask) >> RegisterFsrFieldRxcountShift)
}

// RegisterTcrType Transmit Command Register
type RegisterTcrType uint32

func (r *RegisterTcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTcrFieldFrameszShift = 0
	RegisterTcrFieldFrameszMask  = 0xfff
)

// GetFramesz Frame Size
func (r *RegisterTcrType) GetFramesz() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldFrameszMask) >> RegisterTcrFieldFrameszShift)
}

// SetFramesz Frame Size
func (r *RegisterTcrType) SetFramesz(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldFrameszMask)|(uint32(value)<<RegisterTcrFieldFrameszShift))
}

type RegisterTcrFieldWidthEnumType uint8

const (
	// RegisterTcrFieldWidthEnumWidth_0 1 bit transfer
	RegisterTcrFieldWidthEnumWidth_0 RegisterTcrFieldWidthEnumType = 0x0

	// RegisterTcrFieldWidthEnumWidth_1 2 bit transfer
	RegisterTcrFieldWidthEnumWidth_1 RegisterTcrFieldWidthEnumType = 0x1

	// RegisterTcrFieldWidthEnumWidth_2 4 bit transfer
	RegisterTcrFieldWidthEnumWidth_2 RegisterTcrFieldWidthEnumType = 0x2

	RegisterTcrFieldWidthShift = 16
	RegisterTcrFieldWidthMask  = 0x30000
)

// GetWidth Transfer Width
func (r *RegisterTcrType) GetWidth() RegisterTcrFieldWidthEnumType {
	return RegisterTcrFieldWidthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldWidthMask) >> RegisterTcrFieldWidthShift)
}

// SetWidth Transfer Width
func (r *RegisterTcrType) SetWidth(value RegisterTcrFieldWidthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldWidthMask)|(uint32(value)<<RegisterTcrFieldWidthShift))
}

type RegisterTcrFieldTxmskEnumType bool

const (
	// RegisterTcrFieldTxmskEnumTxmsk_0 Normal transfer
	RegisterTcrFieldTxmskEnumTxmsk_0 RegisterTcrFieldTxmskEnumType = false

	// RegisterTcrFieldTxmskEnumTxmsk_1 Mask transmit data
	RegisterTcrFieldTxmskEnumTxmsk_1 RegisterTcrFieldTxmskEnumType = true

	RegisterTcrFieldTxmskShift = 18
	RegisterTcrFieldTxmskMask  = 0x40000
)

// GetTxmsk Transmit Data Mask
func (r *RegisterTcrType) GetTxmsk() RegisterTcrFieldTxmskEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldTxmskMask) != 0
}

// SetTxmsk Transmit Data Mask
func (r *RegisterTcrType) SetTxmsk(value RegisterTcrFieldTxmskEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldTxmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldTxmskMask)
	}
}

type RegisterTcrFieldRxmskEnumType bool

const (
	// RegisterTcrFieldRxmskEnumRxmsk_0 Normal transfer
	RegisterTcrFieldRxmskEnumRxmsk_0 RegisterTcrFieldRxmskEnumType = false

	// RegisterTcrFieldRxmskEnumRxmsk_1 Receive data is masked
	RegisterTcrFieldRxmskEnumRxmsk_1 RegisterTcrFieldRxmskEnumType = true

	RegisterTcrFieldRxmskShift = 19
	RegisterTcrFieldRxmskMask  = 0x80000
)

// GetRxmsk Receive Data Mask
func (r *RegisterTcrType) GetRxmsk() RegisterTcrFieldRxmskEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldRxmskMask) != 0
}

// SetRxmsk Receive Data Mask
func (r *RegisterTcrType) SetRxmsk(value RegisterTcrFieldRxmskEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldRxmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldRxmskMask)
	}
}

type RegisterTcrFieldContcEnumType bool

const (
	// RegisterTcrFieldContcEnumContc_0 Command word for start of new transfer
	RegisterTcrFieldContcEnumContc_0 RegisterTcrFieldContcEnumType = false

	// RegisterTcrFieldContcEnumContc_1 Command word for continuing transfer
	RegisterTcrFieldContcEnumContc_1 RegisterTcrFieldContcEnumType = true

	RegisterTcrFieldContcShift = 20
	RegisterTcrFieldContcMask  = 0x100000
)

// GetContc Continuing Command
func (r *RegisterTcrType) GetContc() RegisterTcrFieldContcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldContcMask) != 0
}

// SetContc Continuing Command
func (r *RegisterTcrType) SetContc(value RegisterTcrFieldContcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldContcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldContcMask)
	}
}

type RegisterTcrFieldContEnumType bool

const (
	// RegisterTcrFieldContEnumCont_0 Continuous transfer is disabled
	RegisterTcrFieldContEnumCont_0 RegisterTcrFieldContEnumType = false

	// RegisterTcrFieldContEnumCont_1 Continuous transfer is enabled
	RegisterTcrFieldContEnumCont_1 RegisterTcrFieldContEnumType = true

	RegisterTcrFieldContShift = 21
	RegisterTcrFieldContMask  = 0x200000
)

// GetCont Continuous Transfer
func (r *RegisterTcrType) GetCont() RegisterTcrFieldContEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldContMask) != 0
}

// SetCont Continuous Transfer
func (r *RegisterTcrType) SetCont(value RegisterTcrFieldContEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldContMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldContMask)
	}
}

type RegisterTcrFieldByswEnumType bool

const (
	// RegisterTcrFieldByswEnumBysw_0 Byte swap is disabled
	RegisterTcrFieldByswEnumBysw_0 RegisterTcrFieldByswEnumType = false

	// RegisterTcrFieldByswEnumBysw_1 Byte swap is enabled
	RegisterTcrFieldByswEnumBysw_1 RegisterTcrFieldByswEnumType = true

	RegisterTcrFieldByswShift = 22
	RegisterTcrFieldByswMask  = 0x400000
)

// GetBysw Byte Swap
func (r *RegisterTcrType) GetBysw() RegisterTcrFieldByswEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldByswMask) != 0
}

// SetBysw Byte Swap
func (r *RegisterTcrType) SetBysw(value RegisterTcrFieldByswEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldByswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldByswMask)
	}
}

type RegisterTcrFieldLsbfEnumType bool

const (
	// RegisterTcrFieldLsbfEnumLsbf_0 Data is transferred MSB first
	RegisterTcrFieldLsbfEnumLsbf_0 RegisterTcrFieldLsbfEnumType = false

	// RegisterTcrFieldLsbfEnumLsbf_1 Data is transferred LSB first
	RegisterTcrFieldLsbfEnumLsbf_1 RegisterTcrFieldLsbfEnumType = true

	RegisterTcrFieldLsbfShift = 23
	RegisterTcrFieldLsbfMask  = 0x800000
)

// GetLsbf LSB First
func (r *RegisterTcrType) GetLsbf() RegisterTcrFieldLsbfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldLsbfMask) != 0
}

// SetLsbf LSB First
func (r *RegisterTcrType) SetLsbf(value RegisterTcrFieldLsbfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldLsbfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldLsbfMask)
	}
}

type RegisterTcrFieldPcsEnumType uint8

const (
	// RegisterTcrFieldPcsEnumPcs_0 Transfer using LPSPI_PCS[0]
	RegisterTcrFieldPcsEnumPcs_0 RegisterTcrFieldPcsEnumType = 0x0

	// RegisterTcrFieldPcsEnumPcs_1 Transfer using LPSPI_PCS[1]
	RegisterTcrFieldPcsEnumPcs_1 RegisterTcrFieldPcsEnumType = 0x1

	// RegisterTcrFieldPcsEnumPcs_2 Transfer using LPSPI_PCS[2]
	RegisterTcrFieldPcsEnumPcs_2 RegisterTcrFieldPcsEnumType = 0x2

	// RegisterTcrFieldPcsEnumPcs_3 Transfer using LPSPI_PCS[3]
	RegisterTcrFieldPcsEnumPcs_3 RegisterTcrFieldPcsEnumType = 0x3

	RegisterTcrFieldPcsShift = 24
	RegisterTcrFieldPcsMask  = 0x3000000
)

// GetPcs Peripheral Chip Select
func (r *RegisterTcrType) GetPcs() RegisterTcrFieldPcsEnumType {
	return RegisterTcrFieldPcsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldPcsMask) >> RegisterTcrFieldPcsShift)
}

// SetPcs Peripheral Chip Select
func (r *RegisterTcrType) SetPcs(value RegisterTcrFieldPcsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldPcsMask)|(uint32(value)<<RegisterTcrFieldPcsShift))
}

type RegisterTcrFieldPrescaleEnumType uint8

const (
	// RegisterTcrFieldPrescaleEnumPrescale_0 Divide by 1
	RegisterTcrFieldPrescaleEnumPrescale_0 RegisterTcrFieldPrescaleEnumType = 0x0

	// RegisterTcrFieldPrescaleEnumPrescale_1 Divide by 2
	RegisterTcrFieldPrescaleEnumPrescale_1 RegisterTcrFieldPrescaleEnumType = 0x1

	// RegisterTcrFieldPrescaleEnumPrescale_2 Divide by 4
	RegisterTcrFieldPrescaleEnumPrescale_2 RegisterTcrFieldPrescaleEnumType = 0x2

	// RegisterTcrFieldPrescaleEnumPrescale_3 Divide by 8
	RegisterTcrFieldPrescaleEnumPrescale_3 RegisterTcrFieldPrescaleEnumType = 0x3

	// RegisterTcrFieldPrescaleEnumPrescale_4 Divide by 16
	RegisterTcrFieldPrescaleEnumPrescale_4 RegisterTcrFieldPrescaleEnumType = 0x4

	// RegisterTcrFieldPrescaleEnumPrescale_5 Divide by 32
	RegisterTcrFieldPrescaleEnumPrescale_5 RegisterTcrFieldPrescaleEnumType = 0x5

	// RegisterTcrFieldPrescaleEnumPrescale_6 Divide by 64
	RegisterTcrFieldPrescaleEnumPrescale_6 RegisterTcrFieldPrescaleEnumType = 0x6

	// RegisterTcrFieldPrescaleEnumPrescale_7 Divide by 128
	RegisterTcrFieldPrescaleEnumPrescale_7 RegisterTcrFieldPrescaleEnumType = 0x7

	RegisterTcrFieldPrescaleShift = 27
	RegisterTcrFieldPrescaleMask  = 0x38000000
)

// GetPrescale Prescaler Value
func (r *RegisterTcrType) GetPrescale() RegisterTcrFieldPrescaleEnumType {
	return RegisterTcrFieldPrescaleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldPrescaleMask) >> RegisterTcrFieldPrescaleShift)
}

// SetPrescale Prescaler Value
func (r *RegisterTcrType) SetPrescale(value RegisterTcrFieldPrescaleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldPrescaleMask)|(uint32(value)<<RegisterTcrFieldPrescaleShift))
}

type RegisterTcrFieldCphaEnumType bool

const (
	// RegisterTcrFieldCphaEnumCpha_0 Data is captured on the leading edge of SCK and changed on the following edge of SCK
	RegisterTcrFieldCphaEnumCpha_0 RegisterTcrFieldCphaEnumType = false

	// RegisterTcrFieldCphaEnumCpha_1 Data is changed on the leading edge of SCK and captured on the following edge of SCK
	RegisterTcrFieldCphaEnumCpha_1 RegisterTcrFieldCphaEnumType = true

	RegisterTcrFieldCphaShift = 30
	RegisterTcrFieldCphaMask  = 0x40000000
)

// GetCpha Clock Phase
func (r *RegisterTcrType) GetCpha() RegisterTcrFieldCphaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldCphaMask) != 0
}

// SetCpha Clock Phase
func (r *RegisterTcrType) SetCpha(value RegisterTcrFieldCphaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldCphaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldCphaMask)
	}
}

type RegisterTcrFieldCpolEnumType bool

const (
	// RegisterTcrFieldCpolEnumCpol_0 The inactive state value of SCK is low
	RegisterTcrFieldCpolEnumCpol_0 RegisterTcrFieldCpolEnumType = false

	// RegisterTcrFieldCpolEnumCpol_1 The inactive state value of SCK is high
	RegisterTcrFieldCpolEnumCpol_1 RegisterTcrFieldCpolEnumType = true

	RegisterTcrFieldCpolShift = 31
	RegisterTcrFieldCpolMask  = 0x80000000
)

// GetCpol Clock Polarity
func (r *RegisterTcrType) GetCpol() RegisterTcrFieldCpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldCpolMask) != 0
}

// SetCpol Clock Polarity
func (r *RegisterTcrType) SetCpol(value RegisterTcrFieldCpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldCpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldCpolMask)
	}
}

// RegisterTdrType Transmit Data Register
type RegisterTdrType uint32

func (r *RegisterTdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTdrFieldDataShift = 0
	RegisterTdrFieldDataMask  = 0xffffffff
)

// SetData Transmit Data
func (r *RegisterTdrType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTdrFieldDataMask)|(uint32(value)<<RegisterTdrFieldDataShift))
}

// RegisterRsrType Receive Status Register
type RegisterRsrType uint32

func (r *RegisterRsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRsrFieldSofEnumType bool

const (
	// RegisterRsrFieldSofEnumSof_0 Subsequent data word received after LPSPI_PCS assertion
	RegisterRsrFieldSofEnumSof_0 RegisterRsrFieldSofEnumType = false

	// RegisterRsrFieldSofEnumSof_1 First data word received after LPSPI_PCS assertion
	RegisterRsrFieldSofEnumSof_1 RegisterRsrFieldSofEnumType = true

	RegisterRsrFieldSofShift = 0
	RegisterRsrFieldSofMask  = 0x1
)

// GetSof Start Of Frame
func (r *RegisterRsrType) GetSof() RegisterRsrFieldSofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsrFieldSofMask) != 0
}

type RegisterRsrFieldRxemptyEnumType bool

const (
	// RegisterRsrFieldRxemptyEnumRxempty_0 RX FIFO is not empty
	RegisterRsrFieldRxemptyEnumRxempty_0 RegisterRsrFieldRxemptyEnumType = false

	// RegisterRsrFieldRxemptyEnumRxempty_1 RX FIFO is empty
	RegisterRsrFieldRxemptyEnumRxempty_1 RegisterRsrFieldRxemptyEnumType = true

	RegisterRsrFieldRxemptyShift = 1
	RegisterRsrFieldRxemptyMask  = 0x2
)

// GetRxempty RX FIFO Empty
func (r *RegisterRsrType) GetRxempty() RegisterRsrFieldRxemptyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsrFieldRxemptyMask) != 0
}

// RegisterRdrType Receive Data Register
type RegisterRdrType uint32

func (r *RegisterRdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrFieldDataShift = 0
	RegisterRdrFieldDataMask  = 0xffffffff
)

// GetData Receive Data
func (r *RegisterRdrType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdrFieldDataMask) >> RegisterRdrFieldDataShift)
}
