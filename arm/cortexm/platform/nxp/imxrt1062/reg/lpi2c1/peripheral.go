//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package lpi2c1

import (
	"unsafe"
	"volatile"
)

var (
	Lpi2c1 = (*_lpi2c1)(unsafe.Pointer(uintptr(0x403f0000)))
	Lpi2c2 = (*_lpi2c1)(unsafe.Pointer(uintptr(0x403f4000)))
	Lpi2c3 = (*_lpi2c1)(unsafe.Pointer(uintptr(0x403f8000)))
	Lpi2c4 = (*_lpi2c1)(unsafe.Pointer(uintptr(0x403fc000)))

	Instances = [4]*_lpi2c1{
		Lpi2c1,
		Lpi2c2,
		Lpi2c3,
		Lpi2c4,
	}
)

type _lpi2c1 struct {
	Verid  RegisterVeridType
	Param  RegisterParamType
	_      [8]byte
	Mcr    RegisterMcrType
	Msr    RegisterMsrType
	Mier   RegisterMierType
	Mder   RegisterMderType
	Mcfgr0 RegisterMcfgr0Type
	Mcfgr1 RegisterMcfgr1Type
	Mcfgr2 RegisterMcfgr2Type
	Mcfgr3 RegisterMcfgr3Type
	_      [16]byte
	Mdmr   RegisterMdmrType
	_      [4]byte
	Mccr0  RegisterMccr0Type
	_      [4]byte
	Mccr1  RegisterMccr1Type
	_      [4]byte
	Mfcr   RegisterMfcrType
	Mfsr   RegisterMfsrType
	Mtdr   RegisterMtdrType
	_      [12]byte
	Mrdr   RegisterMrdrType
	_      [156]byte
	Scr    RegisterScrType
	Ssr    RegisterSsrType
	Sier   RegisterSierType
	Sder   RegisterSderType
	_      [4]byte
	Scfgr1 RegisterScfgr1Type
	Scfgr2 RegisterScfgr2Type
	_      [20]byte
	Samr   RegisterSamrType
	_      [12]byte
	Sasr   RegisterSasrType
	Star   RegisterStarType
	_      [8]byte
	Stdr   RegisterStdrType
	_      [12]byte
	Srdr   RegisterSrdrType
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
	// RegisterVeridFieldFeatureEnumFeature_2 Master only, with standard feature set
	RegisterVeridFieldFeatureEnumFeature_2 RegisterVeridFieldFeatureEnumType = 0x2

	// RegisterVeridFieldFeatureEnumFeature_3 Master and slave, with standard feature set
	RegisterVeridFieldFeatureEnumFeature_3 RegisterVeridFieldFeatureEnumType = 0x3

	RegisterVeridFieldFeatureShift = 0
	RegisterVeridFieldFeatureMask  = 0xffff
)

// GetFeature Feature Specification Number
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
	RegisterParamFieldMtxfifoShift = 0
	RegisterParamFieldMtxfifoMask  = 0xf
)

// GetMtxfifo Master Transmit FIFO Size
func (r *RegisterParamType) GetMtxfifo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldMtxfifoMask) >> RegisterParamFieldMtxfifoShift)
}

const (
	RegisterParamFieldMrxfifoShift = 8
	RegisterParamFieldMrxfifoMask  = 0xf00
)

// GetMrxfifo Master Receive FIFO Size
func (r *RegisterParamType) GetMrxfifo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldMrxfifoMask) >> RegisterParamFieldMrxfifoShift)
}

// RegisterMcrType Master Control Register
type RegisterMcrType uint32

func (r *RegisterMcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMcrFieldMenEnumType bool

const (
	// RegisterMcrFieldMenEnumMen_0 Master logic is disabled
	RegisterMcrFieldMenEnumMen_0 RegisterMcrFieldMenEnumType = false

	// RegisterMcrFieldMenEnumMen_1 Master logic is enabled
	RegisterMcrFieldMenEnumMen_1 RegisterMcrFieldMenEnumType = true

	RegisterMcrFieldMenShift = 0
	RegisterMcrFieldMenMask  = 0x1
)

// GetMen Master Enable
func (r *RegisterMcrType) GetMen() RegisterMcrFieldMenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldMenMask) != 0
}

// SetMen Master Enable
func (r *RegisterMcrType) SetMen(value RegisterMcrFieldMenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldMenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldMenMask)
	}
}

type RegisterMcrFieldRstEnumType bool

const (
	// RegisterMcrFieldRstEnumRst_0 Master logic is not reset
	RegisterMcrFieldRstEnumRst_0 RegisterMcrFieldRstEnumType = false

	// RegisterMcrFieldRstEnumRst_1 Master logic is reset
	RegisterMcrFieldRstEnumRst_1 RegisterMcrFieldRstEnumType = true

	RegisterMcrFieldRstShift = 1
	RegisterMcrFieldRstMask  = 0x2
)

// GetRst Software Reset
func (r *RegisterMcrType) GetRst() RegisterMcrFieldRstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldRstMask) != 0
}

// SetRst Software Reset
func (r *RegisterMcrType) SetRst(value RegisterMcrFieldRstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldRstMask)
	}
}

type RegisterMcrFieldDozenEnumType bool

const (
	// RegisterMcrFieldDozenEnumDozen_0 Master is enabled in Doze mode
	RegisterMcrFieldDozenEnumDozen_0 RegisterMcrFieldDozenEnumType = false

	// RegisterMcrFieldDozenEnumDozen_1 Master is disabled in Doze mode
	RegisterMcrFieldDozenEnumDozen_1 RegisterMcrFieldDozenEnumType = true

	RegisterMcrFieldDozenShift = 2
	RegisterMcrFieldDozenMask  = 0x4
)

// GetDozen Doze mode enable
func (r *RegisterMcrType) GetDozen() RegisterMcrFieldDozenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldDozenMask) != 0
}

// SetDozen Doze mode enable
func (r *RegisterMcrType) SetDozen(value RegisterMcrFieldDozenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldDozenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldDozenMask)
	}
}

type RegisterMcrFieldDbgenEnumType bool

const (
	// RegisterMcrFieldDbgenEnumDbgen_0 Master is disabled in debug mode
	RegisterMcrFieldDbgenEnumDbgen_0 RegisterMcrFieldDbgenEnumType = false

	// RegisterMcrFieldDbgenEnumDbgen_1 Master is enabled in debug mode
	RegisterMcrFieldDbgenEnumDbgen_1 RegisterMcrFieldDbgenEnumType = true

	RegisterMcrFieldDbgenShift = 3
	RegisterMcrFieldDbgenMask  = 0x8
)

// GetDbgen Debug Enable
func (r *RegisterMcrType) GetDbgen() RegisterMcrFieldDbgenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldDbgenMask) != 0
}

// SetDbgen Debug Enable
func (r *RegisterMcrType) SetDbgen(value RegisterMcrFieldDbgenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldDbgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldDbgenMask)
	}
}

type RegisterMcrFieldRtfEnumType bool

const (
	// RegisterMcrFieldRtfEnumRtf_0 No effect
	RegisterMcrFieldRtfEnumRtf_0 RegisterMcrFieldRtfEnumType = false

	// RegisterMcrFieldRtfEnumRtf_1 Transmit FIFO is reset
	RegisterMcrFieldRtfEnumRtf_1 RegisterMcrFieldRtfEnumType = true

	RegisterMcrFieldRtfShift = 8
	RegisterMcrFieldRtfMask  = 0x100
)

// GetRtf Reset Transmit FIFO
func (r *RegisterMcrType) GetRtf() RegisterMcrFieldRtfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldRtfMask) != 0
}

// SetRtf Reset Transmit FIFO
func (r *RegisterMcrType) SetRtf(value RegisterMcrFieldRtfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldRtfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldRtfMask)
	}
}

type RegisterMcrFieldRrfEnumType bool

const (
	// RegisterMcrFieldRrfEnumRrf_0 No effect
	RegisterMcrFieldRrfEnumRrf_0 RegisterMcrFieldRrfEnumType = false

	// RegisterMcrFieldRrfEnumRrf_1 Receive FIFO is reset
	RegisterMcrFieldRrfEnumRrf_1 RegisterMcrFieldRrfEnumType = true

	RegisterMcrFieldRrfShift = 9
	RegisterMcrFieldRrfMask  = 0x200
)

// GetRrf Reset Receive FIFO
func (r *RegisterMcrType) GetRrf() RegisterMcrFieldRrfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldRrfMask) != 0
}

// SetRrf Reset Receive FIFO
func (r *RegisterMcrType) SetRrf(value RegisterMcrFieldRrfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldRrfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldRrfMask)
	}
}

// RegisterMsrType Master Status Register
type RegisterMsrType uint32

func (r *RegisterMsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterMsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMsrFieldTdfEnumType bool

const (
	// RegisterMsrFieldTdfEnumTdf_0 Transmit data is not requested
	RegisterMsrFieldTdfEnumTdf_0 RegisterMsrFieldTdfEnumType = false

	// RegisterMsrFieldTdfEnumTdf_1 Transmit data is requested
	RegisterMsrFieldTdfEnumTdf_1 RegisterMsrFieldTdfEnumType = true

	RegisterMsrFieldTdfShift = 0
	RegisterMsrFieldTdfMask  = 0x1
)

// GetTdf Transmit Data Flag
func (r *RegisterMsrType) GetTdf() RegisterMsrFieldTdfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldTdfMask) != 0
}

type RegisterMsrFieldRdfEnumType bool

const (
	// RegisterMsrFieldRdfEnumRdf_0 Receive Data is not ready
	RegisterMsrFieldRdfEnumRdf_0 RegisterMsrFieldRdfEnumType = false

	// RegisterMsrFieldRdfEnumRdf_1 Receive data is ready
	RegisterMsrFieldRdfEnumRdf_1 RegisterMsrFieldRdfEnumType = true

	RegisterMsrFieldRdfShift = 1
	RegisterMsrFieldRdfMask  = 0x2
)

// GetRdf Receive Data Flag
func (r *RegisterMsrType) GetRdf() RegisterMsrFieldRdfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldRdfMask) != 0
}

type RegisterMsrFieldEpfEnumType bool

const (
	// RegisterMsrFieldEpfEnumEpf_0 Master has not generated a STOP or Repeated START condition
	RegisterMsrFieldEpfEnumEpf_0 RegisterMsrFieldEpfEnumType = false

	// RegisterMsrFieldEpfEnumEpf_1 Master has generated a STOP or Repeated START condition
	RegisterMsrFieldEpfEnumEpf_1 RegisterMsrFieldEpfEnumType = true

	RegisterMsrFieldEpfShift = 8
	RegisterMsrFieldEpfMask  = 0x100
)

// GetEpf End Packet Flag
func (r *RegisterMsrType) GetEpf() RegisterMsrFieldEpfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldEpfMask) != 0
}

// ClearEpf End Packet Flag
//
// ClearEpf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMsrType) ClearEpf() {
	volatile.StoreUint32((*uint32)(r), RegisterMsrFieldEpfMask)
}

type RegisterMsrFieldSdfEnumType bool

const (
	// RegisterMsrFieldSdfEnumSdf_0 Master has not generated a STOP condition
	RegisterMsrFieldSdfEnumSdf_0 RegisterMsrFieldSdfEnumType = false

	// RegisterMsrFieldSdfEnumSdf_1 Master has generated a STOP condition
	RegisterMsrFieldSdfEnumSdf_1 RegisterMsrFieldSdfEnumType = true

	RegisterMsrFieldSdfShift = 9
	RegisterMsrFieldSdfMask  = 0x200
)

// GetSdf STOP Detect Flag
func (r *RegisterMsrType) GetSdf() RegisterMsrFieldSdfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldSdfMask) != 0
}

// ClearSdf STOP Detect Flag
//
// ClearSdf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMsrType) ClearSdf() {
	volatile.StoreUint32((*uint32)(r), RegisterMsrFieldSdfMask)
}

type RegisterMsrFieldNdfEnumType bool

const (
	// RegisterMsrFieldNdfEnumNdf_0 Unexpected NACK was not detected
	RegisterMsrFieldNdfEnumNdf_0 RegisterMsrFieldNdfEnumType = false

	// RegisterMsrFieldNdfEnumNdf_1 Unexpected NACK was detected
	RegisterMsrFieldNdfEnumNdf_1 RegisterMsrFieldNdfEnumType = true

	RegisterMsrFieldNdfShift = 10
	RegisterMsrFieldNdfMask  = 0x400
)

// GetNdf NACK Detect Flag
func (r *RegisterMsrType) GetNdf() RegisterMsrFieldNdfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldNdfMask) != 0
}

// ClearNdf NACK Detect Flag
//
// ClearNdf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMsrType) ClearNdf() {
	volatile.StoreUint32((*uint32)(r), RegisterMsrFieldNdfMask)
}

type RegisterMsrFieldAlfEnumType bool

const (
	// RegisterMsrFieldAlfEnumAlf_0 Master has not lost arbitration
	RegisterMsrFieldAlfEnumAlf_0 RegisterMsrFieldAlfEnumType = false

	// RegisterMsrFieldAlfEnumAlf_1 Master has lost arbitration
	RegisterMsrFieldAlfEnumAlf_1 RegisterMsrFieldAlfEnumType = true

	RegisterMsrFieldAlfShift = 11
	RegisterMsrFieldAlfMask  = 0x800
)

// GetAlf Arbitration Lost Flag
func (r *RegisterMsrType) GetAlf() RegisterMsrFieldAlfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldAlfMask) != 0
}

// ClearAlf Arbitration Lost Flag
//
// ClearAlf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMsrType) ClearAlf() {
	volatile.StoreUint32((*uint32)(r), RegisterMsrFieldAlfMask)
}

type RegisterMsrFieldFefEnumType bool

const (
	// RegisterMsrFieldFefEnumFef_0 No error
	RegisterMsrFieldFefEnumFef_0 RegisterMsrFieldFefEnumType = false

	// RegisterMsrFieldFefEnumFef_1 Master sending or receiving data without a START condition
	RegisterMsrFieldFefEnumFef_1 RegisterMsrFieldFefEnumType = true

	RegisterMsrFieldFefShift = 12
	RegisterMsrFieldFefMask  = 0x1000
)

// GetFef FIFO Error Flag
func (r *RegisterMsrType) GetFef() RegisterMsrFieldFefEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldFefMask) != 0
}

// ClearFef FIFO Error Flag
//
// ClearFef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMsrType) ClearFef() {
	volatile.StoreUint32((*uint32)(r), RegisterMsrFieldFefMask)
}

type RegisterMsrFieldPltfEnumType bool

const (
	// RegisterMsrFieldPltfEnumPltf_0 Pin low timeout has not occurred or is disabled
	RegisterMsrFieldPltfEnumPltf_0 RegisterMsrFieldPltfEnumType = false

	// RegisterMsrFieldPltfEnumPltf_1 Pin low timeout has occurred
	RegisterMsrFieldPltfEnumPltf_1 RegisterMsrFieldPltfEnumType = true

	RegisterMsrFieldPltfShift = 13
	RegisterMsrFieldPltfMask  = 0x2000
)

// GetPltf Pin Low Timeout Flag
func (r *RegisterMsrType) GetPltf() RegisterMsrFieldPltfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldPltfMask) != 0
}

// ClearPltf Pin Low Timeout Flag
//
// ClearPltf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMsrType) ClearPltf() {
	volatile.StoreUint32((*uint32)(r), RegisterMsrFieldPltfMask)
}

type RegisterMsrFieldDmfEnumType bool

const (
	// RegisterMsrFieldDmfEnumDmf_0 Have not received matching data
	RegisterMsrFieldDmfEnumDmf_0 RegisterMsrFieldDmfEnumType = false

	// RegisterMsrFieldDmfEnumDmf_1 Have received matching data
	RegisterMsrFieldDmfEnumDmf_1 RegisterMsrFieldDmfEnumType = true

	RegisterMsrFieldDmfShift = 14
	RegisterMsrFieldDmfMask  = 0x4000
)

// GetDmf Data Match Flag
func (r *RegisterMsrType) GetDmf() RegisterMsrFieldDmfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldDmfMask) != 0
}

// ClearDmf Data Match Flag
//
// ClearDmf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMsrType) ClearDmf() {
	volatile.StoreUint32((*uint32)(r), RegisterMsrFieldDmfMask)
}

type RegisterMsrFieldMbfEnumType bool

const (
	// RegisterMsrFieldMbfEnumMbf_0 I2C Master is idle
	RegisterMsrFieldMbfEnumMbf_0 RegisterMsrFieldMbfEnumType = false

	// RegisterMsrFieldMbfEnumMbf_1 I2C Master is busy
	RegisterMsrFieldMbfEnumMbf_1 RegisterMsrFieldMbfEnumType = true

	RegisterMsrFieldMbfShift = 24
	RegisterMsrFieldMbfMask  = 0x1000000
)

// GetMbf Master Busy Flag
func (r *RegisterMsrType) GetMbf() RegisterMsrFieldMbfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldMbfMask) != 0
}

type RegisterMsrFieldBbfEnumType bool

const (
	// RegisterMsrFieldBbfEnumBbf_0 I2C Bus is idle
	RegisterMsrFieldBbfEnumBbf_0 RegisterMsrFieldBbfEnumType = false

	// RegisterMsrFieldBbfEnumBbf_1 I2C Bus is busy
	RegisterMsrFieldBbfEnumBbf_1 RegisterMsrFieldBbfEnumType = true

	RegisterMsrFieldBbfShift = 25
	RegisterMsrFieldBbfMask  = 0x2000000
)

// GetBbf Bus Busy Flag
func (r *RegisterMsrType) GetBbf() RegisterMsrFieldBbfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldBbfMask) != 0
}

// RegisterMierType Master Interrupt Enable Register
type RegisterMierType uint32

func (r *RegisterMierType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMierType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMierType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMierType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMierType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMierFieldTdieEnumType bool

const (
	// RegisterMierFieldTdieEnumTdie_0 Disabled
	RegisterMierFieldTdieEnumTdie_0 RegisterMierFieldTdieEnumType = false

	// RegisterMierFieldTdieEnumTdie_1 Enabled
	RegisterMierFieldTdieEnumTdie_1 RegisterMierFieldTdieEnumType = true

	RegisterMierFieldTdieShift = 0
	RegisterMierFieldTdieMask  = 0x1
)

// GetTdie Transmit Data Interrupt Enable
func (r *RegisterMierType) GetTdie() RegisterMierFieldTdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMierFieldTdieMask) != 0
}

// SetTdie Transmit Data Interrupt Enable
func (r *RegisterMierType) SetTdie(value RegisterMierFieldTdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMierFieldTdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMierFieldTdieMask)
	}
}

type RegisterMierFieldRdieEnumType bool

const (
	// RegisterMierFieldRdieEnumRdie_0 Disabled
	RegisterMierFieldRdieEnumRdie_0 RegisterMierFieldRdieEnumType = false

	// RegisterMierFieldRdieEnumRdie_1 Enabled
	RegisterMierFieldRdieEnumRdie_1 RegisterMierFieldRdieEnumType = true

	RegisterMierFieldRdieShift = 1
	RegisterMierFieldRdieMask  = 0x2
)

// GetRdie Receive Data Interrupt Enable
func (r *RegisterMierType) GetRdie() RegisterMierFieldRdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMierFieldRdieMask) != 0
}

// SetRdie Receive Data Interrupt Enable
func (r *RegisterMierType) SetRdie(value RegisterMierFieldRdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMierFieldRdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMierFieldRdieMask)
	}
}

type RegisterMierFieldEpieEnumType bool

const (
	// RegisterMierFieldEpieEnumEpie_0 Disabled
	RegisterMierFieldEpieEnumEpie_0 RegisterMierFieldEpieEnumType = false

	// RegisterMierFieldEpieEnumEpie_1 Enabled
	RegisterMierFieldEpieEnumEpie_1 RegisterMierFieldEpieEnumType = true

	RegisterMierFieldEpieShift = 8
	RegisterMierFieldEpieMask  = 0x100
)

// GetEpie End Packet Interrupt Enable
func (r *RegisterMierType) GetEpie() RegisterMierFieldEpieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMierFieldEpieMask) != 0
}

// SetEpie End Packet Interrupt Enable
func (r *RegisterMierType) SetEpie(value RegisterMierFieldEpieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMierFieldEpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMierFieldEpieMask)
	}
}

type RegisterMierFieldSdieEnumType bool

const (
	// RegisterMierFieldSdieEnumSdie_0 Disabled
	RegisterMierFieldSdieEnumSdie_0 RegisterMierFieldSdieEnumType = false

	// RegisterMierFieldSdieEnumSdie_1 Enabled
	RegisterMierFieldSdieEnumSdie_1 RegisterMierFieldSdieEnumType = true

	RegisterMierFieldSdieShift = 9
	RegisterMierFieldSdieMask  = 0x200
)

// GetSdie STOP Detect Interrupt Enable
func (r *RegisterMierType) GetSdie() RegisterMierFieldSdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMierFieldSdieMask) != 0
}

// SetSdie STOP Detect Interrupt Enable
func (r *RegisterMierType) SetSdie(value RegisterMierFieldSdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMierFieldSdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMierFieldSdieMask)
	}
}

type RegisterMierFieldNdieEnumType bool

const (
	// RegisterMierFieldNdieEnumNdie_0 Disabled
	RegisterMierFieldNdieEnumNdie_0 RegisterMierFieldNdieEnumType = false

	// RegisterMierFieldNdieEnumNdie_1 Enabled
	RegisterMierFieldNdieEnumNdie_1 RegisterMierFieldNdieEnumType = true

	RegisterMierFieldNdieShift = 10
	RegisterMierFieldNdieMask  = 0x400
)

// GetNdie NACK Detect Interrupt Enable
func (r *RegisterMierType) GetNdie() RegisterMierFieldNdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMierFieldNdieMask) != 0
}

// SetNdie NACK Detect Interrupt Enable
func (r *RegisterMierType) SetNdie(value RegisterMierFieldNdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMierFieldNdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMierFieldNdieMask)
	}
}

type RegisterMierFieldAlieEnumType bool

const (
	// RegisterMierFieldAlieEnumAlie_0 Disabled
	RegisterMierFieldAlieEnumAlie_0 RegisterMierFieldAlieEnumType = false

	// RegisterMierFieldAlieEnumAlie_1 Enabled
	RegisterMierFieldAlieEnumAlie_1 RegisterMierFieldAlieEnumType = true

	RegisterMierFieldAlieShift = 11
	RegisterMierFieldAlieMask  = 0x800
)

// GetAlie Arbitration Lost Interrupt Enable
func (r *RegisterMierType) GetAlie() RegisterMierFieldAlieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMierFieldAlieMask) != 0
}

// SetAlie Arbitration Lost Interrupt Enable
func (r *RegisterMierType) SetAlie(value RegisterMierFieldAlieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMierFieldAlieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMierFieldAlieMask)
	}
}

type RegisterMierFieldFeieEnumType bool

const (
	// RegisterMierFieldFeieEnumFeie_0 Enabled
	RegisterMierFieldFeieEnumFeie_0 RegisterMierFieldFeieEnumType = false

	// RegisterMierFieldFeieEnumFeie_1 Disabled
	RegisterMierFieldFeieEnumFeie_1 RegisterMierFieldFeieEnumType = true

	RegisterMierFieldFeieShift = 12
	RegisterMierFieldFeieMask  = 0x1000
)

// GetFeie FIFO Error Interrupt Enable
func (r *RegisterMierType) GetFeie() RegisterMierFieldFeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMierFieldFeieMask) != 0
}

// SetFeie FIFO Error Interrupt Enable
func (r *RegisterMierType) SetFeie(value RegisterMierFieldFeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMierFieldFeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMierFieldFeieMask)
	}
}

type RegisterMierFieldPltieEnumType bool

const (
	// RegisterMierFieldPltieEnumPltie_0 Disabled
	RegisterMierFieldPltieEnumPltie_0 RegisterMierFieldPltieEnumType = false

	// RegisterMierFieldPltieEnumPltie_1 Enabled
	RegisterMierFieldPltieEnumPltie_1 RegisterMierFieldPltieEnumType = true

	RegisterMierFieldPltieShift = 13
	RegisterMierFieldPltieMask  = 0x2000
)

// GetPltie Pin Low Timeout Interrupt Enable
func (r *RegisterMierType) GetPltie() RegisterMierFieldPltieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMierFieldPltieMask) != 0
}

// SetPltie Pin Low Timeout Interrupt Enable
func (r *RegisterMierType) SetPltie(value RegisterMierFieldPltieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMierFieldPltieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMierFieldPltieMask)
	}
}

type RegisterMierFieldDmieEnumType bool

const (
	// RegisterMierFieldDmieEnumDmie_0 Disabled
	RegisterMierFieldDmieEnumDmie_0 RegisterMierFieldDmieEnumType = false

	// RegisterMierFieldDmieEnumDmie_1 Enabled
	RegisterMierFieldDmieEnumDmie_1 RegisterMierFieldDmieEnumType = true

	RegisterMierFieldDmieShift = 14
	RegisterMierFieldDmieMask  = 0x4000
)

// GetDmie Data Match Interrupt Enable
func (r *RegisterMierType) GetDmie() RegisterMierFieldDmieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMierFieldDmieMask) != 0
}

// SetDmie Data Match Interrupt Enable
func (r *RegisterMierType) SetDmie(value RegisterMierFieldDmieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMierFieldDmieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMierFieldDmieMask)
	}
}

// RegisterMderType Master DMA Enable Register
type RegisterMderType uint32

func (r *RegisterMderType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMderType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMderType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMderType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMderType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMderFieldTddeEnumType bool

const (
	// RegisterMderFieldTddeEnumTdde_0 DMA request is disabled
	RegisterMderFieldTddeEnumTdde_0 RegisterMderFieldTddeEnumType = false

	// RegisterMderFieldTddeEnumTdde_1 DMA request is enabled
	RegisterMderFieldTddeEnumTdde_1 RegisterMderFieldTddeEnumType = true

	RegisterMderFieldTddeShift = 0
	RegisterMderFieldTddeMask  = 0x1
)

// GetTdde Transmit Data DMA Enable
func (r *RegisterMderType) GetTdde() RegisterMderFieldTddeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMderFieldTddeMask) != 0
}

// SetTdde Transmit Data DMA Enable
func (r *RegisterMderType) SetTdde(value RegisterMderFieldTddeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMderFieldTddeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMderFieldTddeMask)
	}
}

type RegisterMderFieldRddeEnumType bool

const (
	// RegisterMderFieldRddeEnumRdde_0 DMA request is disabled
	RegisterMderFieldRddeEnumRdde_0 RegisterMderFieldRddeEnumType = false

	// RegisterMderFieldRddeEnumRdde_1 DMA request is enabled
	RegisterMderFieldRddeEnumRdde_1 RegisterMderFieldRddeEnumType = true

	RegisterMderFieldRddeShift = 1
	RegisterMderFieldRddeMask  = 0x2
)

// GetRdde Receive Data DMA Enable
func (r *RegisterMderType) GetRdde() RegisterMderFieldRddeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMderFieldRddeMask) != 0
}

// SetRdde Receive Data DMA Enable
func (r *RegisterMderType) SetRdde(value RegisterMderFieldRddeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMderFieldRddeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMderFieldRddeMask)
	}
}

// RegisterMcfgr0Type Master Configuration Register 0
type RegisterMcfgr0Type uint32

func (r *RegisterMcfgr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcfgr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcfgr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcfgr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcfgr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMcfgr0FieldHrenEnumType bool

const (
	// RegisterMcfgr0FieldHrenEnumHren_0 Host request input is disabled
	RegisterMcfgr0FieldHrenEnumHren_0 RegisterMcfgr0FieldHrenEnumType = false

	// RegisterMcfgr0FieldHrenEnumHren_1 Host request input is enabled
	RegisterMcfgr0FieldHrenEnumHren_1 RegisterMcfgr0FieldHrenEnumType = true

	RegisterMcfgr0FieldHrenShift = 0
	RegisterMcfgr0FieldHrenMask  = 0x1
)

// GetHren Host Request Enable
func (r *RegisterMcfgr0Type) GetHren() RegisterMcfgr0FieldHrenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr0FieldHrenMask) != 0
}

// SetHren Host Request Enable
func (r *RegisterMcfgr0Type) SetHren(value RegisterMcfgr0FieldHrenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcfgr0FieldHrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr0FieldHrenMask)
	}
}

type RegisterMcfgr0FieldHrpolEnumType bool

const (
	// RegisterMcfgr0FieldHrpolEnumHrpol_0 Active low
	RegisterMcfgr0FieldHrpolEnumHrpol_0 RegisterMcfgr0FieldHrpolEnumType = false

	// RegisterMcfgr0FieldHrpolEnumHrpol_1 Active high
	RegisterMcfgr0FieldHrpolEnumHrpol_1 RegisterMcfgr0FieldHrpolEnumType = true

	RegisterMcfgr0FieldHrpolShift = 1
	RegisterMcfgr0FieldHrpolMask  = 0x2
)

// GetHrpol Host Request Polarity
func (r *RegisterMcfgr0Type) GetHrpol() RegisterMcfgr0FieldHrpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr0FieldHrpolMask) != 0
}

// SetHrpol Host Request Polarity
func (r *RegisterMcfgr0Type) SetHrpol(value RegisterMcfgr0FieldHrpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcfgr0FieldHrpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr0FieldHrpolMask)
	}
}

type RegisterMcfgr0FieldHrselEnumType bool

const (
	// RegisterMcfgr0FieldHrselEnumHrsel_0 Host request input is pin HREQ
	RegisterMcfgr0FieldHrselEnumHrsel_0 RegisterMcfgr0FieldHrselEnumType = false

	// RegisterMcfgr0FieldHrselEnumHrsel_1 Host request input is input trigger
	RegisterMcfgr0FieldHrselEnumHrsel_1 RegisterMcfgr0FieldHrselEnumType = true

	RegisterMcfgr0FieldHrselShift = 2
	RegisterMcfgr0FieldHrselMask  = 0x4
)

// GetHrsel Host Request Select
func (r *RegisterMcfgr0Type) GetHrsel() RegisterMcfgr0FieldHrselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr0FieldHrselMask) != 0
}

// SetHrsel Host Request Select
func (r *RegisterMcfgr0Type) SetHrsel(value RegisterMcfgr0FieldHrselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcfgr0FieldHrselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr0FieldHrselMask)
	}
}

type RegisterMcfgr0FieldCirfifoEnumType bool

const (
	// RegisterMcfgr0FieldCirfifoEnumCirfifo_0 Circular FIFO is disabled
	RegisterMcfgr0FieldCirfifoEnumCirfifo_0 RegisterMcfgr0FieldCirfifoEnumType = false

	// RegisterMcfgr0FieldCirfifoEnumCirfifo_1 Circular FIFO is enabled
	RegisterMcfgr0FieldCirfifoEnumCirfifo_1 RegisterMcfgr0FieldCirfifoEnumType = true

	RegisterMcfgr0FieldCirfifoShift = 8
	RegisterMcfgr0FieldCirfifoMask  = 0x100
)

// GetCirfifo Circular FIFO Enable
func (r *RegisterMcfgr0Type) GetCirfifo() RegisterMcfgr0FieldCirfifoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr0FieldCirfifoMask) != 0
}

// SetCirfifo Circular FIFO Enable
func (r *RegisterMcfgr0Type) SetCirfifo(value RegisterMcfgr0FieldCirfifoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcfgr0FieldCirfifoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr0FieldCirfifoMask)
	}
}

type RegisterMcfgr0FieldRdmoEnumType bool

const (
	// RegisterMcfgr0FieldRdmoEnumRdmo_0 Received data is stored in the receive FIFO
	RegisterMcfgr0FieldRdmoEnumRdmo_0 RegisterMcfgr0FieldRdmoEnumType = false

	// RegisterMcfgr0FieldRdmoEnumRdmo_1 Received data is discarded unless the the Data Match Flag (MSR[DMF]) is set
	RegisterMcfgr0FieldRdmoEnumRdmo_1 RegisterMcfgr0FieldRdmoEnumType = true

	RegisterMcfgr0FieldRdmoShift = 9
	RegisterMcfgr0FieldRdmoMask  = 0x200
)

// GetRdmo Receive Data Match Only
func (r *RegisterMcfgr0Type) GetRdmo() RegisterMcfgr0FieldRdmoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr0FieldRdmoMask) != 0
}

// SetRdmo Receive Data Match Only
func (r *RegisterMcfgr0Type) SetRdmo(value RegisterMcfgr0FieldRdmoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcfgr0FieldRdmoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr0FieldRdmoMask)
	}
}

// RegisterMcfgr1Type Master Configuration Register 1
type RegisterMcfgr1Type uint32

func (r *RegisterMcfgr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcfgr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcfgr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcfgr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcfgr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMcfgr1FieldPrescaleEnumType uint8

const (
	// RegisterMcfgr1FieldPrescaleEnumPrescale_0 Divide by 1
	RegisterMcfgr1FieldPrescaleEnumPrescale_0 RegisterMcfgr1FieldPrescaleEnumType = 0x0

	// RegisterMcfgr1FieldPrescaleEnumPrescale_1 Divide by 2
	RegisterMcfgr1FieldPrescaleEnumPrescale_1 RegisterMcfgr1FieldPrescaleEnumType = 0x1

	// RegisterMcfgr1FieldPrescaleEnumPrescale_2 Divide by 4
	RegisterMcfgr1FieldPrescaleEnumPrescale_2 RegisterMcfgr1FieldPrescaleEnumType = 0x2

	// RegisterMcfgr1FieldPrescaleEnumPrescale_3 Divide by 8
	RegisterMcfgr1FieldPrescaleEnumPrescale_3 RegisterMcfgr1FieldPrescaleEnumType = 0x3

	// RegisterMcfgr1FieldPrescaleEnumPrescale_4 Divide by 16
	RegisterMcfgr1FieldPrescaleEnumPrescale_4 RegisterMcfgr1FieldPrescaleEnumType = 0x4

	// RegisterMcfgr1FieldPrescaleEnumPrescale_5 Divide by 32
	RegisterMcfgr1FieldPrescaleEnumPrescale_5 RegisterMcfgr1FieldPrescaleEnumType = 0x5

	// RegisterMcfgr1FieldPrescaleEnumPrescale_6 Divide by 64
	RegisterMcfgr1FieldPrescaleEnumPrescale_6 RegisterMcfgr1FieldPrescaleEnumType = 0x6

	// RegisterMcfgr1FieldPrescaleEnumPrescale_7 Divide by 128
	RegisterMcfgr1FieldPrescaleEnumPrescale_7 RegisterMcfgr1FieldPrescaleEnumType = 0x7

	RegisterMcfgr1FieldPrescaleShift = 0
	RegisterMcfgr1FieldPrescaleMask  = 0x7
)

// GetPrescale Prescaler
func (r *RegisterMcfgr1Type) GetPrescale() RegisterMcfgr1FieldPrescaleEnumType {
	return RegisterMcfgr1FieldPrescaleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr1FieldPrescaleMask) >> RegisterMcfgr1FieldPrescaleShift)
}

// SetPrescale Prescaler
func (r *RegisterMcfgr1Type) SetPrescale(value RegisterMcfgr1FieldPrescaleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr1FieldPrescaleMask)|(uint32(value)<<RegisterMcfgr1FieldPrescaleShift))
}

type RegisterMcfgr1FieldAutostopEnumType bool

const (
	// RegisterMcfgr1FieldAutostopEnumAutostop_0 No effect
	RegisterMcfgr1FieldAutostopEnumAutostop_0 RegisterMcfgr1FieldAutostopEnumType = false

	// RegisterMcfgr1FieldAutostopEnumAutostop_1 STOP condition is automatically generated whenever the transmit FIFO is empty and the LPI2C master is busy
	RegisterMcfgr1FieldAutostopEnumAutostop_1 RegisterMcfgr1FieldAutostopEnumType = true

	RegisterMcfgr1FieldAutostopShift = 8
	RegisterMcfgr1FieldAutostopMask  = 0x100
)

// GetAutostop Automatic STOP Generation
func (r *RegisterMcfgr1Type) GetAutostop() RegisterMcfgr1FieldAutostopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr1FieldAutostopMask) != 0
}

// SetAutostop Automatic STOP Generation
func (r *RegisterMcfgr1Type) SetAutostop(value RegisterMcfgr1FieldAutostopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcfgr1FieldAutostopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr1FieldAutostopMask)
	}
}

type RegisterMcfgr1FieldIgnackEnumType bool

const (
	// RegisterMcfgr1FieldIgnackEnumIgnack_0 LPI2C Master will receive ACK and NACK normally
	RegisterMcfgr1FieldIgnackEnumIgnack_0 RegisterMcfgr1FieldIgnackEnumType = false

	// RegisterMcfgr1FieldIgnackEnumIgnack_1 LPI2C Master will treat a received NACK as if it (NACK) was an ACK
	RegisterMcfgr1FieldIgnackEnumIgnack_1 RegisterMcfgr1FieldIgnackEnumType = true

	RegisterMcfgr1FieldIgnackShift = 9
	RegisterMcfgr1FieldIgnackMask  = 0x200
)

// GetIgnack IGNACK
func (r *RegisterMcfgr1Type) GetIgnack() RegisterMcfgr1FieldIgnackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr1FieldIgnackMask) != 0
}

// SetIgnack IGNACK
func (r *RegisterMcfgr1Type) SetIgnack(value RegisterMcfgr1FieldIgnackEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcfgr1FieldIgnackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr1FieldIgnackMask)
	}
}

type RegisterMcfgr1FieldTimecfgEnumType bool

const (
	// RegisterMcfgr1FieldTimecfgEnumTimecfg_0 Pin Low Timeout Flag will set if SCL is low for longer than the configured timeout
	RegisterMcfgr1FieldTimecfgEnumTimecfg_0 RegisterMcfgr1FieldTimecfgEnumType = false

	// RegisterMcfgr1FieldTimecfgEnumTimecfg_1 Pin Low Timeout Flag will set if either SCL or SDA is low for longer than the configured timeout
	RegisterMcfgr1FieldTimecfgEnumTimecfg_1 RegisterMcfgr1FieldTimecfgEnumType = true

	RegisterMcfgr1FieldTimecfgShift = 10
	RegisterMcfgr1FieldTimecfgMask  = 0x400
)

// GetTimecfg Timeout Configuration
func (r *RegisterMcfgr1Type) GetTimecfg() RegisterMcfgr1FieldTimecfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr1FieldTimecfgMask) != 0
}

// SetTimecfg Timeout Configuration
func (r *RegisterMcfgr1Type) SetTimecfg(value RegisterMcfgr1FieldTimecfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcfgr1FieldTimecfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr1FieldTimecfgMask)
	}
}

type RegisterMcfgr1FieldMatcfgEnumType uint8

const (
	// RegisterMcfgr1FieldMatcfgEnumMatcfg_0 Match is disabled
	RegisterMcfgr1FieldMatcfgEnumMatcfg_0 RegisterMcfgr1FieldMatcfgEnumType = 0x0

	// RegisterMcfgr1FieldMatcfgEnumMatcfg_2 Match is enabled (1st data word equals MATCH0 OR MATCH1)
	RegisterMcfgr1FieldMatcfgEnumMatcfg_2 RegisterMcfgr1FieldMatcfgEnumType = 0x2

	// RegisterMcfgr1FieldMatcfgEnumMatcfg_3 Match is enabled (any data word equals MATCH0 OR MATCH1)
	RegisterMcfgr1FieldMatcfgEnumMatcfg_3 RegisterMcfgr1FieldMatcfgEnumType = 0x3

	// RegisterMcfgr1FieldMatcfgEnumMatcfg_4 Match is enabled (1st data word equals MATCH0 AND 2nd data word equals MATCH1)
	RegisterMcfgr1FieldMatcfgEnumMatcfg_4 RegisterMcfgr1FieldMatcfgEnumType = 0x4

	// RegisterMcfgr1FieldMatcfgEnumMatcfg_5 Match is enabled (any data word equals MATCH0 AND next data word equals MATCH1)
	RegisterMcfgr1FieldMatcfgEnumMatcfg_5 RegisterMcfgr1FieldMatcfgEnumType = 0x5

	// RegisterMcfgr1FieldMatcfgEnumMatcfg_6 Match is enabled (1st data word AND MATCH1 equals MATCH0 AND MATCH1)
	RegisterMcfgr1FieldMatcfgEnumMatcfg_6 RegisterMcfgr1FieldMatcfgEnumType = 0x6

	// RegisterMcfgr1FieldMatcfgEnumMatcfg_7 Match is enabled (any data word AND MATCH1 equals MATCH0 AND MATCH1)
	RegisterMcfgr1FieldMatcfgEnumMatcfg_7 RegisterMcfgr1FieldMatcfgEnumType = 0x7

	RegisterMcfgr1FieldMatcfgShift = 16
	RegisterMcfgr1FieldMatcfgMask  = 0x70000
)

// GetMatcfg Match Configuration
func (r *RegisterMcfgr1Type) GetMatcfg() RegisterMcfgr1FieldMatcfgEnumType {
	return RegisterMcfgr1FieldMatcfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr1FieldMatcfgMask) >> RegisterMcfgr1FieldMatcfgShift)
}

// SetMatcfg Match Configuration
func (r *RegisterMcfgr1Type) SetMatcfg(value RegisterMcfgr1FieldMatcfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr1FieldMatcfgMask)|(uint32(value)<<RegisterMcfgr1FieldMatcfgShift))
}

type RegisterMcfgr1FieldPincfgEnumType uint8

const (
	// RegisterMcfgr1FieldPincfgEnumPincfg_0 2-pin open drain mode
	RegisterMcfgr1FieldPincfgEnumPincfg_0 RegisterMcfgr1FieldPincfgEnumType = 0x0

	// RegisterMcfgr1FieldPincfgEnumPincfg_1 2-pin output only mode (ultra-fast mode)
	RegisterMcfgr1FieldPincfgEnumPincfg_1 RegisterMcfgr1FieldPincfgEnumType = 0x1

	// RegisterMcfgr1FieldPincfgEnumPincfg_2 2-pin push-pull mode
	RegisterMcfgr1FieldPincfgEnumPincfg_2 RegisterMcfgr1FieldPincfgEnumType = 0x2

	// RegisterMcfgr1FieldPincfgEnumPincfg_3 4-pin push-pull mode
	RegisterMcfgr1FieldPincfgEnumPincfg_3 RegisterMcfgr1FieldPincfgEnumType = 0x3

	// RegisterMcfgr1FieldPincfgEnumPincfg_4 2-pin open drain mode with separate LPI2C slave
	RegisterMcfgr1FieldPincfgEnumPincfg_4 RegisterMcfgr1FieldPincfgEnumType = 0x4

	// RegisterMcfgr1FieldPincfgEnumPincfg_5 2-pin output only mode (ultra-fast mode) with separate LPI2C slave
	RegisterMcfgr1FieldPincfgEnumPincfg_5 RegisterMcfgr1FieldPincfgEnumType = 0x5

	// RegisterMcfgr1FieldPincfgEnumPincfg_6 2-pin push-pull mode with separate LPI2C slave
	RegisterMcfgr1FieldPincfgEnumPincfg_6 RegisterMcfgr1FieldPincfgEnumType = 0x6

	// RegisterMcfgr1FieldPincfgEnumPincfg_7 4-pin push-pull mode (inverted outputs)
	RegisterMcfgr1FieldPincfgEnumPincfg_7 RegisterMcfgr1FieldPincfgEnumType = 0x7

	RegisterMcfgr1FieldPincfgShift = 24
	RegisterMcfgr1FieldPincfgMask  = 0x7000000
)

// GetPincfg Pin Configuration
func (r *RegisterMcfgr1Type) GetPincfg() RegisterMcfgr1FieldPincfgEnumType {
	return RegisterMcfgr1FieldPincfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr1FieldPincfgMask) >> RegisterMcfgr1FieldPincfgShift)
}

// SetPincfg Pin Configuration
func (r *RegisterMcfgr1Type) SetPincfg(value RegisterMcfgr1FieldPincfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr1FieldPincfgMask)|(uint32(value)<<RegisterMcfgr1FieldPincfgShift))
}

// RegisterMcfgr2Type Master Configuration Register 2
type RegisterMcfgr2Type uint32

func (r *RegisterMcfgr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcfgr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcfgr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcfgr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcfgr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMcfgr2FieldBusidleShift = 0
	RegisterMcfgr2FieldBusidleMask  = 0xfff
)

// GetBusidle Bus Idle Timeout
func (r *RegisterMcfgr2Type) GetBusidle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr2FieldBusidleMask) >> RegisterMcfgr2FieldBusidleShift)
}

// SetBusidle Bus Idle Timeout
func (r *RegisterMcfgr2Type) SetBusidle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr2FieldBusidleMask)|(uint32(value)<<RegisterMcfgr2FieldBusidleShift))
}

const (
	RegisterMcfgr2FieldFiltsclShift = 16
	RegisterMcfgr2FieldFiltsclMask  = 0xf0000
)

// GetFiltscl Glitch Filter SCL
func (r *RegisterMcfgr2Type) GetFiltscl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr2FieldFiltsclMask) >> RegisterMcfgr2FieldFiltsclShift)
}

// SetFiltscl Glitch Filter SCL
func (r *RegisterMcfgr2Type) SetFiltscl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr2FieldFiltsclMask)|(uint32(value)<<RegisterMcfgr2FieldFiltsclShift))
}

const (
	RegisterMcfgr2FieldFiltsdaShift = 24
	RegisterMcfgr2FieldFiltsdaMask  = 0xf000000
)

// GetFiltsda Glitch Filter SDA
func (r *RegisterMcfgr2Type) GetFiltsda() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr2FieldFiltsdaMask) >> RegisterMcfgr2FieldFiltsdaShift)
}

// SetFiltsda Glitch Filter SDA
func (r *RegisterMcfgr2Type) SetFiltsda(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr2FieldFiltsdaMask)|(uint32(value)<<RegisterMcfgr2FieldFiltsdaShift))
}

// RegisterMcfgr3Type Master Configuration Register 3
type RegisterMcfgr3Type uint32

func (r *RegisterMcfgr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcfgr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcfgr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcfgr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcfgr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMcfgr3FieldPinlowShift = 8
	RegisterMcfgr3FieldPinlowMask  = 0xfff00
)

// GetPinlow Pin Low Timeout
func (r *RegisterMcfgr3Type) GetPinlow() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMcfgr3FieldPinlowMask) >> RegisterMcfgr3FieldPinlowShift)
}

// SetPinlow Pin Low Timeout
func (r *RegisterMcfgr3Type) SetPinlow(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcfgr3FieldPinlowMask)|(uint32(value)<<RegisterMcfgr3FieldPinlowShift))
}

// RegisterMdmrType Master Data Match Register
type RegisterMdmrType uint32

func (r *RegisterMdmrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMdmrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMdmrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMdmrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMdmrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMdmrFieldMatch0Shift = 0
	RegisterMdmrFieldMatch0Mask  = 0xff
)

// GetMatch0 Match 0 Value
func (r *RegisterMdmrType) GetMatch0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMdmrFieldMatch0Mask) >> RegisterMdmrFieldMatch0Shift)
}

// SetMatch0 Match 0 Value
func (r *RegisterMdmrType) SetMatch0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMdmrFieldMatch0Mask)|(uint32(value)<<RegisterMdmrFieldMatch0Shift))
}

const (
	RegisterMdmrFieldMatch1Shift = 16
	RegisterMdmrFieldMatch1Mask  = 0xff0000
)

// GetMatch1 Match 1 Value
func (r *RegisterMdmrType) GetMatch1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMdmrFieldMatch1Mask) >> RegisterMdmrFieldMatch1Shift)
}

// SetMatch1 Match 1 Value
func (r *RegisterMdmrType) SetMatch1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMdmrFieldMatch1Mask)|(uint32(value)<<RegisterMdmrFieldMatch1Shift))
}

// RegisterMccr0Type Master Clock Configuration Register 0
type RegisterMccr0Type uint32

func (r *RegisterMccr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMccr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMccr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMccr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMccr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMccr0FieldClkloShift = 0
	RegisterMccr0FieldClkloMask  = 0x3f
)

// GetClklo Clock Low Period
func (r *RegisterMccr0Type) GetClklo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMccr0FieldClkloMask) >> RegisterMccr0FieldClkloShift)
}

// SetClklo Clock Low Period
func (r *RegisterMccr0Type) SetClklo(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMccr0FieldClkloMask)|(uint32(value)<<RegisterMccr0FieldClkloShift))
}

const (
	RegisterMccr0FieldClkhiShift = 8
	RegisterMccr0FieldClkhiMask  = 0x3f00
)

// GetClkhi Clock High Period
func (r *RegisterMccr0Type) GetClkhi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMccr0FieldClkhiMask) >> RegisterMccr0FieldClkhiShift)
}

// SetClkhi Clock High Period
func (r *RegisterMccr0Type) SetClkhi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMccr0FieldClkhiMask)|(uint32(value)<<RegisterMccr0FieldClkhiShift))
}

const (
	RegisterMccr0FieldSetholdShift = 16
	RegisterMccr0FieldSetholdMask  = 0x3f0000
)

// GetSethold Setup Hold Delay
func (r *RegisterMccr0Type) GetSethold() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMccr0FieldSetholdMask) >> RegisterMccr0FieldSetholdShift)
}

// SetSethold Setup Hold Delay
func (r *RegisterMccr0Type) SetSethold(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMccr0FieldSetholdMask)|(uint32(value)<<RegisterMccr0FieldSetholdShift))
}

const (
	RegisterMccr0FieldDatavdShift = 24
	RegisterMccr0FieldDatavdMask  = 0x3f000000
)

// GetDatavd Data Valid Delay
func (r *RegisterMccr0Type) GetDatavd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMccr0FieldDatavdMask) >> RegisterMccr0FieldDatavdShift)
}

// SetDatavd Data Valid Delay
func (r *RegisterMccr0Type) SetDatavd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMccr0FieldDatavdMask)|(uint32(value)<<RegisterMccr0FieldDatavdShift))
}

// RegisterMccr1Type Master Clock Configuration Register 1
type RegisterMccr1Type uint32

func (r *RegisterMccr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMccr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMccr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMccr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMccr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMccr1FieldClkloShift = 0
	RegisterMccr1FieldClkloMask  = 0x3f
)

// GetClklo Clock Low Period
func (r *RegisterMccr1Type) GetClklo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMccr1FieldClkloMask) >> RegisterMccr1FieldClkloShift)
}

// SetClklo Clock Low Period
func (r *RegisterMccr1Type) SetClklo(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMccr1FieldClkloMask)|(uint32(value)<<RegisterMccr1FieldClkloShift))
}

const (
	RegisterMccr1FieldClkhiShift = 8
	RegisterMccr1FieldClkhiMask  = 0x3f00
)

// GetClkhi Clock High Period
func (r *RegisterMccr1Type) GetClkhi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMccr1FieldClkhiMask) >> RegisterMccr1FieldClkhiShift)
}

// SetClkhi Clock High Period
func (r *RegisterMccr1Type) SetClkhi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMccr1FieldClkhiMask)|(uint32(value)<<RegisterMccr1FieldClkhiShift))
}

const (
	RegisterMccr1FieldSetholdShift = 16
	RegisterMccr1FieldSetholdMask  = 0x3f0000
)

// GetSethold Setup Hold Delay
func (r *RegisterMccr1Type) GetSethold() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMccr1FieldSetholdMask) >> RegisterMccr1FieldSetholdShift)
}

// SetSethold Setup Hold Delay
func (r *RegisterMccr1Type) SetSethold(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMccr1FieldSetholdMask)|(uint32(value)<<RegisterMccr1FieldSetholdShift))
}

const (
	RegisterMccr1FieldDatavdShift = 24
	RegisterMccr1FieldDatavdMask  = 0x3f000000
)

// GetDatavd Data Valid Delay
func (r *RegisterMccr1Type) GetDatavd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMccr1FieldDatavdMask) >> RegisterMccr1FieldDatavdShift)
}

// SetDatavd Data Valid Delay
func (r *RegisterMccr1Type) SetDatavd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMccr1FieldDatavdMask)|(uint32(value)<<RegisterMccr1FieldDatavdShift))
}

// RegisterMfcrType Master FIFO Control Register
type RegisterMfcrType uint32

func (r *RegisterMfcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMfcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMfcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMfcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMfcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMfcrFieldTxwaterShift = 0
	RegisterMfcrFieldTxwaterMask  = 0x3
)

// GetTxwater Transmit FIFO Watermark
func (r *RegisterMfcrType) GetTxwater() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMfcrFieldTxwaterMask) >> RegisterMfcrFieldTxwaterShift)
}

// SetTxwater Transmit FIFO Watermark
func (r *RegisterMfcrType) SetTxwater(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMfcrFieldTxwaterMask)|(uint32(value)<<RegisterMfcrFieldTxwaterShift))
}

const (
	RegisterMfcrFieldRxwaterShift = 16
	RegisterMfcrFieldRxwaterMask  = 0x30000
)

// GetRxwater Receive FIFO Watermark
func (r *RegisterMfcrType) GetRxwater() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMfcrFieldRxwaterMask) >> RegisterMfcrFieldRxwaterShift)
}

// SetRxwater Receive FIFO Watermark
func (r *RegisterMfcrType) SetRxwater(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMfcrFieldRxwaterMask)|(uint32(value)<<RegisterMfcrFieldRxwaterShift))
}

// RegisterMfsrType Master FIFO Status Register
type RegisterMfsrType uint32

func (r *RegisterMfsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMfsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMfsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMfsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMfsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMfsrFieldTxcountShift = 0
	RegisterMfsrFieldTxcountMask  = 0x7
)

// GetTxcount Transmit FIFO Count
func (r *RegisterMfsrType) GetTxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMfsrFieldTxcountMask) >> RegisterMfsrFieldTxcountShift)
}

const (
	RegisterMfsrFieldRxcountShift = 16
	RegisterMfsrFieldRxcountMask  = 0x70000
)

// GetRxcount Receive FIFO Count
func (r *RegisterMfsrType) GetRxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMfsrFieldRxcountMask) >> RegisterMfsrFieldRxcountShift)
}

// RegisterMtdrType Master Transmit Data Register
type RegisterMtdrType uint32

func (r *RegisterMtdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMtdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMtdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMtdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMtdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMtdrFieldDataShift = 0
	RegisterMtdrFieldDataMask  = 0xff
)

// SetData Transmit Data
func (r *RegisterMtdrType) SetData(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMtdrFieldDataMask)|(uint32(value)<<RegisterMtdrFieldDataShift))
}

type RegisterMtdrFieldCmdEnumType uint8

const (
	// RegisterMtdrFieldCmdEnumCmd_0 Transmit DATA[7:0]
	RegisterMtdrFieldCmdEnumCmd_0 RegisterMtdrFieldCmdEnumType = 0x0

	// RegisterMtdrFieldCmdEnumCmd_1 Receive (DATA[7:0] + 1) bytes
	RegisterMtdrFieldCmdEnumCmd_1 RegisterMtdrFieldCmdEnumType = 0x1

	// RegisterMtdrFieldCmdEnumCmd_2 Generate STOP condition
	RegisterMtdrFieldCmdEnumCmd_2 RegisterMtdrFieldCmdEnumType = 0x2

	// RegisterMtdrFieldCmdEnumCmd_3 Receive and discard (DATA[7:0] + 1) bytes
	RegisterMtdrFieldCmdEnumCmd_3 RegisterMtdrFieldCmdEnumType = 0x3

	// RegisterMtdrFieldCmdEnumCmd_4 Generate (repeated) START and transmit address in DATA[7:0]
	RegisterMtdrFieldCmdEnumCmd_4 RegisterMtdrFieldCmdEnumType = 0x4

	// RegisterMtdrFieldCmdEnumCmd_5 Generate (repeated) START and transmit address in DATA[7:0]. This transfer expects a NACK to be returned.
	RegisterMtdrFieldCmdEnumCmd_5 RegisterMtdrFieldCmdEnumType = 0x5

	// RegisterMtdrFieldCmdEnumCmd_6 Generate (repeated) START and transmit address in DATA[7:0] using high speed mode
	RegisterMtdrFieldCmdEnumCmd_6 RegisterMtdrFieldCmdEnumType = 0x6

	// RegisterMtdrFieldCmdEnumCmd_7 Generate (repeated) START and transmit address in DATA[7:0] using high speed mode. This transfer expects a NACK to be returned.
	RegisterMtdrFieldCmdEnumCmd_7 RegisterMtdrFieldCmdEnumType = 0x7

	RegisterMtdrFieldCmdShift = 8
	RegisterMtdrFieldCmdMask  = 0x700
)

// SetCmd Command Data
func (r *RegisterMtdrType) SetCmd(value RegisterMtdrFieldCmdEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMtdrFieldCmdMask)|(uint32(value)<<RegisterMtdrFieldCmdShift))
}

// RegisterMrdrType Master Receive Data Register
type RegisterMrdrType uint32

func (r *RegisterMrdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMrdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMrdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMrdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMrdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMrdrFieldDataShift = 0
	RegisterMrdrFieldDataMask  = 0xff
)

// GetData Receive Data
func (r *RegisterMrdrType) GetData() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMrdrFieldDataMask) >> RegisterMrdrFieldDataShift)
}

type RegisterMrdrFieldRxemptyEnumType bool

const (
	// RegisterMrdrFieldRxemptyEnumRxempty_0 Receive FIFO is not empty
	RegisterMrdrFieldRxemptyEnumRxempty_0 RegisterMrdrFieldRxemptyEnumType = false

	// RegisterMrdrFieldRxemptyEnumRxempty_1 Receive FIFO is empty
	RegisterMrdrFieldRxemptyEnumRxempty_1 RegisterMrdrFieldRxemptyEnumType = true

	RegisterMrdrFieldRxemptyShift = 14
	RegisterMrdrFieldRxemptyMask  = 0x4000
)

// GetRxempty RX Empty
func (r *RegisterMrdrType) GetRxempty() RegisterMrdrFieldRxemptyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMrdrFieldRxemptyMask) != 0
}

// RegisterScrType Slave Control Register
type RegisterScrType uint32

func (r *RegisterScrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterScrFieldSenEnumType bool

const (
	// RegisterScrFieldSenEnumSen_0 I2C Slave mode is disabled
	RegisterScrFieldSenEnumSen_0 RegisterScrFieldSenEnumType = false

	// RegisterScrFieldSenEnumSen_1 I2C Slave mode is enabled
	RegisterScrFieldSenEnumSen_1 RegisterScrFieldSenEnumType = true

	RegisterScrFieldSenShift = 0
	RegisterScrFieldSenMask  = 0x1
)

// GetSen Slave Enable
func (r *RegisterScrType) GetSen() RegisterScrFieldSenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldSenMask) != 0
}

// SetSen Slave Enable
func (r *RegisterScrType) SetSen(value RegisterScrFieldSenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldSenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldSenMask)
	}
}

type RegisterScrFieldRstEnumType bool

const (
	// RegisterScrFieldRstEnumRst_0 Slave mode logic is not reset
	RegisterScrFieldRstEnumRst_0 RegisterScrFieldRstEnumType = false

	// RegisterScrFieldRstEnumRst_1 Slave mode logic is reset
	RegisterScrFieldRstEnumRst_1 RegisterScrFieldRstEnumType = true

	RegisterScrFieldRstShift = 1
	RegisterScrFieldRstMask  = 0x2
)

// GetRst Software Reset
func (r *RegisterScrType) GetRst() RegisterScrFieldRstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldRstMask) != 0
}

// SetRst Software Reset
func (r *RegisterScrType) SetRst(value RegisterScrFieldRstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldRstMask)
	}
}

type RegisterScrFieldFiltenEnumType bool

const (
	// RegisterScrFieldFiltenEnumFilten_0 Disable digital filter and output delay counter for slave mode
	RegisterScrFieldFiltenEnumFilten_0 RegisterScrFieldFiltenEnumType = false

	// RegisterScrFieldFiltenEnumFilten_1 Enable digital filter and output delay counter for slave mode
	RegisterScrFieldFiltenEnumFilten_1 RegisterScrFieldFiltenEnumType = true

	RegisterScrFieldFiltenShift = 4
	RegisterScrFieldFiltenMask  = 0x10
)

// GetFilten Filter Enable
func (r *RegisterScrType) GetFilten() RegisterScrFieldFiltenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldFiltenMask) != 0
}

// SetFilten Filter Enable
func (r *RegisterScrType) SetFilten(value RegisterScrFieldFiltenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldFiltenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldFiltenMask)
	}
}

type RegisterScrFieldFiltdzEnumType bool

const (
	// RegisterScrFieldFiltdzEnumFiltdz_0 Filter remains enabled in Doze mode
	RegisterScrFieldFiltdzEnumFiltdz_0 RegisterScrFieldFiltdzEnumType = false

	// RegisterScrFieldFiltdzEnumFiltdz_1 Filter is disabled in Doze mode
	RegisterScrFieldFiltdzEnumFiltdz_1 RegisterScrFieldFiltdzEnumType = true

	RegisterScrFieldFiltdzShift = 5
	RegisterScrFieldFiltdzMask  = 0x20
)

// GetFiltdz Filter Doze Enable
func (r *RegisterScrType) GetFiltdz() RegisterScrFieldFiltdzEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldFiltdzMask) != 0
}

// SetFiltdz Filter Doze Enable
func (r *RegisterScrType) SetFiltdz(value RegisterScrFieldFiltdzEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldFiltdzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldFiltdzMask)
	}
}

type RegisterScrFieldRtfEnumType bool

const (
	// RegisterScrFieldRtfEnumRtf_0 No effect
	RegisterScrFieldRtfEnumRtf_0 RegisterScrFieldRtfEnumType = false

	// RegisterScrFieldRtfEnumRtf_1 Transmit Data Register is now empty
	RegisterScrFieldRtfEnumRtf_1 RegisterScrFieldRtfEnumType = true

	RegisterScrFieldRtfShift = 8
	RegisterScrFieldRtfMask  = 0x100
)

// GetRtf Reset Transmit FIFO
func (r *RegisterScrType) GetRtf() RegisterScrFieldRtfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldRtfMask) != 0
}

// SetRtf Reset Transmit FIFO
func (r *RegisterScrType) SetRtf(value RegisterScrFieldRtfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldRtfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldRtfMask)
	}
}

type RegisterScrFieldRrfEnumType bool

const (
	// RegisterScrFieldRrfEnumRrf_0 No effect
	RegisterScrFieldRrfEnumRrf_0 RegisterScrFieldRrfEnumType = false

	// RegisterScrFieldRrfEnumRrf_1 Receive Data Register is now empty
	RegisterScrFieldRrfEnumRrf_1 RegisterScrFieldRrfEnumType = true

	RegisterScrFieldRrfShift = 9
	RegisterScrFieldRrfMask  = 0x200
)

// GetRrf Reset Receive FIFO
func (r *RegisterScrType) GetRrf() RegisterScrFieldRrfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldRrfMask) != 0
}

// SetRrf Reset Receive FIFO
func (r *RegisterScrType) SetRrf(value RegisterScrFieldRrfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldRrfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldRrfMask)
	}
}

// RegisterSsrType Slave Status Register
type RegisterSsrType uint32

func (r *RegisterSsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSsrFieldTdfEnumType bool

const (
	// RegisterSsrFieldTdfEnumTdf_0 Transmit data not requested
	RegisterSsrFieldTdfEnumTdf_0 RegisterSsrFieldTdfEnumType = false

	// RegisterSsrFieldTdfEnumTdf_1 Transmit data is requested
	RegisterSsrFieldTdfEnumTdf_1 RegisterSsrFieldTdfEnumType = true

	RegisterSsrFieldTdfShift = 0
	RegisterSsrFieldTdfMask  = 0x1
)

// GetTdf Transmit Data Flag
func (r *RegisterSsrType) GetTdf() RegisterSsrFieldTdfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldTdfMask) != 0
}

type RegisterSsrFieldRdfEnumType bool

const (
	// RegisterSsrFieldRdfEnumRdf_0 Receive data is not ready
	RegisterSsrFieldRdfEnumRdf_0 RegisterSsrFieldRdfEnumType = false

	// RegisterSsrFieldRdfEnumRdf_1 Receive data is ready
	RegisterSsrFieldRdfEnumRdf_1 RegisterSsrFieldRdfEnumType = true

	RegisterSsrFieldRdfShift = 1
	RegisterSsrFieldRdfMask  = 0x2
)

// GetRdf Receive Data Flag
func (r *RegisterSsrType) GetRdf() RegisterSsrFieldRdfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldRdfMask) != 0
}

type RegisterSsrFieldAvfEnumType bool

const (
	// RegisterSsrFieldAvfEnumAvf_0 Address Status Register is not valid
	RegisterSsrFieldAvfEnumAvf_0 RegisterSsrFieldAvfEnumType = false

	// RegisterSsrFieldAvfEnumAvf_1 Address Status Register is valid
	RegisterSsrFieldAvfEnumAvf_1 RegisterSsrFieldAvfEnumType = true

	RegisterSsrFieldAvfShift = 2
	RegisterSsrFieldAvfMask  = 0x4
)

// GetAvf Address Valid Flag
func (r *RegisterSsrType) GetAvf() RegisterSsrFieldAvfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldAvfMask) != 0
}

type RegisterSsrFieldTafEnumType bool

const (
	// RegisterSsrFieldTafEnumTaf_0 Transmit ACK/NACK is not required
	RegisterSsrFieldTafEnumTaf_0 RegisterSsrFieldTafEnumType = false

	// RegisterSsrFieldTafEnumTaf_1 Transmit ACK/NACK is required
	RegisterSsrFieldTafEnumTaf_1 RegisterSsrFieldTafEnumType = true

	RegisterSsrFieldTafShift = 3
	RegisterSsrFieldTafMask  = 0x8
)

// GetTaf Transmit ACK Flag
func (r *RegisterSsrType) GetTaf() RegisterSsrFieldTafEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldTafMask) != 0
}

type RegisterSsrFieldRsfEnumType bool

const (
	// RegisterSsrFieldRsfEnumRsf_0 Slave has not detected a Repeated START condition
	RegisterSsrFieldRsfEnumRsf_0 RegisterSsrFieldRsfEnumType = false

	// RegisterSsrFieldRsfEnumRsf_1 Slave has detected a Repeated START condition
	RegisterSsrFieldRsfEnumRsf_1 RegisterSsrFieldRsfEnumType = true

	RegisterSsrFieldRsfShift = 8
	RegisterSsrFieldRsfMask  = 0x100
)

// GetRsf Repeated Start Flag
func (r *RegisterSsrType) GetRsf() RegisterSsrFieldRsfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldRsfMask) != 0
}

// ClearRsf Repeated Start Flag
//
// ClearRsf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSsrType) ClearRsf() {
	volatile.StoreUint32((*uint32)(r), RegisterSsrFieldRsfMask)
}

type RegisterSsrFieldSdfEnumType bool

const (
	// RegisterSsrFieldSdfEnumSdf_0 Slave has not detected a STOP condition
	RegisterSsrFieldSdfEnumSdf_0 RegisterSsrFieldSdfEnumType = false

	// RegisterSsrFieldSdfEnumSdf_1 Slave has detected a STOP condition
	RegisterSsrFieldSdfEnumSdf_1 RegisterSsrFieldSdfEnumType = true

	RegisterSsrFieldSdfShift = 9
	RegisterSsrFieldSdfMask  = 0x200
)

// GetSdf STOP Detect Flag
func (r *RegisterSsrType) GetSdf() RegisterSsrFieldSdfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldSdfMask) != 0
}

// ClearSdf STOP Detect Flag
//
// ClearSdf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSsrType) ClearSdf() {
	volatile.StoreUint32((*uint32)(r), RegisterSsrFieldSdfMask)
}

type RegisterSsrFieldBefEnumType bool

const (
	// RegisterSsrFieldBefEnumBef_0 Slave has not detected a bit error
	RegisterSsrFieldBefEnumBef_0 RegisterSsrFieldBefEnumType = false

	// RegisterSsrFieldBefEnumBef_1 Slave has detected a bit error
	RegisterSsrFieldBefEnumBef_1 RegisterSsrFieldBefEnumType = true

	RegisterSsrFieldBefShift = 10
	RegisterSsrFieldBefMask  = 0x400
)

// GetBef Bit Error Flag
func (r *RegisterSsrType) GetBef() RegisterSsrFieldBefEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldBefMask) != 0
}

// ClearBef Bit Error Flag
//
// ClearBef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSsrType) ClearBef() {
	volatile.StoreUint32((*uint32)(r), RegisterSsrFieldBefMask)
}

type RegisterSsrFieldFefEnumType bool

const (
	// RegisterSsrFieldFefEnumFef_0 FIFO underflow or overflow was not detected
	RegisterSsrFieldFefEnumFef_0 RegisterSsrFieldFefEnumType = false

	// RegisterSsrFieldFefEnumFef_1 FIFO underflow or overflow was detected
	RegisterSsrFieldFefEnumFef_1 RegisterSsrFieldFefEnumType = true

	RegisterSsrFieldFefShift = 11
	RegisterSsrFieldFefMask  = 0x800
)

// GetFef FIFO Error Flag
func (r *RegisterSsrType) GetFef() RegisterSsrFieldFefEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldFefMask) != 0
}

// ClearFef FIFO Error Flag
//
// ClearFef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSsrType) ClearFef() {
	volatile.StoreUint32((*uint32)(r), RegisterSsrFieldFefMask)
}

type RegisterSsrFieldAm0fEnumType bool

const (
	// RegisterSsrFieldAm0fEnumAm0f_0 Have not received an ADDR0 matching address
	RegisterSsrFieldAm0fEnumAm0f_0 RegisterSsrFieldAm0fEnumType = false

	// RegisterSsrFieldAm0fEnumAm0f_1 Have received an ADDR0 matching address
	RegisterSsrFieldAm0fEnumAm0f_1 RegisterSsrFieldAm0fEnumType = true

	RegisterSsrFieldAm0fShift = 12
	RegisterSsrFieldAm0fMask  = 0x1000
)

// GetAm0f Address Match 0 Flag
func (r *RegisterSsrType) GetAm0f() RegisterSsrFieldAm0fEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldAm0fMask) != 0
}

type RegisterSsrFieldAm1fEnumType bool

const (
	// RegisterSsrFieldAm1fEnumAm1f_0 Have not received an ADDR1 or ADDR0/ADDR1 range matching address
	RegisterSsrFieldAm1fEnumAm1f_0 RegisterSsrFieldAm1fEnumType = false

	// RegisterSsrFieldAm1fEnumAm1f_1 Have received an ADDR1 or ADDR0/ADDR1 range matching address
	RegisterSsrFieldAm1fEnumAm1f_1 RegisterSsrFieldAm1fEnumType = true

	RegisterSsrFieldAm1fShift = 13
	RegisterSsrFieldAm1fMask  = 0x2000
)

// GetAm1f Address Match 1 Flag
func (r *RegisterSsrType) GetAm1f() RegisterSsrFieldAm1fEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldAm1fMask) != 0
}

type RegisterSsrFieldGcfEnumType bool

const (
	// RegisterSsrFieldGcfEnumGcf_0 Slave has not detected the General Call Address or the General Call Address is disabled
	RegisterSsrFieldGcfEnumGcf_0 RegisterSsrFieldGcfEnumType = false

	// RegisterSsrFieldGcfEnumGcf_1 Slave has detected the General Call Address
	RegisterSsrFieldGcfEnumGcf_1 RegisterSsrFieldGcfEnumType = true

	RegisterSsrFieldGcfShift = 14
	RegisterSsrFieldGcfMask  = 0x4000
)

// GetGcf General Call Flag
func (r *RegisterSsrType) GetGcf() RegisterSsrFieldGcfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldGcfMask) != 0
}

type RegisterSsrFieldSarfEnumType bool

const (
	// RegisterSsrFieldSarfEnumSarf_0 SMBus Alert Response is disabled or not detected
	RegisterSsrFieldSarfEnumSarf_0 RegisterSsrFieldSarfEnumType = false

	// RegisterSsrFieldSarfEnumSarf_1 SMBus Alert Response is enabled and detected
	RegisterSsrFieldSarfEnumSarf_1 RegisterSsrFieldSarfEnumType = true

	RegisterSsrFieldSarfShift = 15
	RegisterSsrFieldSarfMask  = 0x8000
)

// GetSarf SMBus Alert Response Flag
func (r *RegisterSsrType) GetSarf() RegisterSsrFieldSarfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldSarfMask) != 0
}

type RegisterSsrFieldSbfEnumType bool

const (
	// RegisterSsrFieldSbfEnumSbf_0 I2C Slave is idle
	RegisterSsrFieldSbfEnumSbf_0 RegisterSsrFieldSbfEnumType = false

	// RegisterSsrFieldSbfEnumSbf_1 I2C Slave is busy
	RegisterSsrFieldSbfEnumSbf_1 RegisterSsrFieldSbfEnumType = true

	RegisterSsrFieldSbfShift = 24
	RegisterSsrFieldSbfMask  = 0x1000000
)

// GetSbf Slave Busy Flag
func (r *RegisterSsrType) GetSbf() RegisterSsrFieldSbfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldSbfMask) != 0
}

type RegisterSsrFieldBbfEnumType bool

const (
	// RegisterSsrFieldBbfEnumBbf_0 I2C Bus is idle
	RegisterSsrFieldBbfEnumBbf_0 RegisterSsrFieldBbfEnumType = false

	// RegisterSsrFieldBbfEnumBbf_1 I2C Bus is busy
	RegisterSsrFieldBbfEnumBbf_1 RegisterSsrFieldBbfEnumType = true

	RegisterSsrFieldBbfShift = 25
	RegisterSsrFieldBbfMask  = 0x2000000
)

// GetBbf Bus Busy Flag
func (r *RegisterSsrType) GetBbf() RegisterSsrFieldBbfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsrFieldBbfMask) != 0
}

// RegisterSierType Slave Interrupt Enable Register
type RegisterSierType uint32

func (r *RegisterSierType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSierType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSierType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSierType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSierType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSierFieldTdieEnumType bool

const (
	// RegisterSierFieldTdieEnumTdie_0 Disabled
	RegisterSierFieldTdieEnumTdie_0 RegisterSierFieldTdieEnumType = false

	// RegisterSierFieldTdieEnumTdie_1 Enabled
	RegisterSierFieldTdieEnumTdie_1 RegisterSierFieldTdieEnumType = true

	RegisterSierFieldTdieShift = 0
	RegisterSierFieldTdieMask  = 0x1
)

// GetTdie Transmit Data Interrupt Enable
func (r *RegisterSierType) GetTdie() RegisterSierFieldTdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldTdieMask) != 0
}

// SetTdie Transmit Data Interrupt Enable
func (r *RegisterSierType) SetTdie(value RegisterSierFieldTdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldTdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldTdieMask)
	}
}

type RegisterSierFieldRdieEnumType bool

const (
	// RegisterSierFieldRdieEnumRdie_0 Disabled
	RegisterSierFieldRdieEnumRdie_0 RegisterSierFieldRdieEnumType = false

	// RegisterSierFieldRdieEnumRdie_1 Enabled
	RegisterSierFieldRdieEnumRdie_1 RegisterSierFieldRdieEnumType = true

	RegisterSierFieldRdieShift = 1
	RegisterSierFieldRdieMask  = 0x2
)

// GetRdie Receive Data Interrupt Enable
func (r *RegisterSierType) GetRdie() RegisterSierFieldRdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldRdieMask) != 0
}

// SetRdie Receive Data Interrupt Enable
func (r *RegisterSierType) SetRdie(value RegisterSierFieldRdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldRdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldRdieMask)
	}
}

type RegisterSierFieldAvieEnumType bool

const (
	// RegisterSierFieldAvieEnumAvie_0 Disabled
	RegisterSierFieldAvieEnumAvie_0 RegisterSierFieldAvieEnumType = false

	// RegisterSierFieldAvieEnumAvie_1 Enabled
	RegisterSierFieldAvieEnumAvie_1 RegisterSierFieldAvieEnumType = true

	RegisterSierFieldAvieShift = 2
	RegisterSierFieldAvieMask  = 0x4
)

// GetAvie Address Valid Interrupt Enable
func (r *RegisterSierType) GetAvie() RegisterSierFieldAvieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldAvieMask) != 0
}

// SetAvie Address Valid Interrupt Enable
func (r *RegisterSierType) SetAvie(value RegisterSierFieldAvieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldAvieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldAvieMask)
	}
}

type RegisterSierFieldTaieEnumType bool

const (
	// RegisterSierFieldTaieEnumTaie_0 Disabled
	RegisterSierFieldTaieEnumTaie_0 RegisterSierFieldTaieEnumType = false

	// RegisterSierFieldTaieEnumTaie_1 Enabled
	RegisterSierFieldTaieEnumTaie_1 RegisterSierFieldTaieEnumType = true

	RegisterSierFieldTaieShift = 3
	RegisterSierFieldTaieMask  = 0x8
)

// GetTaie Transmit ACK Interrupt Enable
func (r *RegisterSierType) GetTaie() RegisterSierFieldTaieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldTaieMask) != 0
}

// SetTaie Transmit ACK Interrupt Enable
func (r *RegisterSierType) SetTaie(value RegisterSierFieldTaieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldTaieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldTaieMask)
	}
}

type RegisterSierFieldRsieEnumType bool

const (
	// RegisterSierFieldRsieEnumRsie_0 Disabled
	RegisterSierFieldRsieEnumRsie_0 RegisterSierFieldRsieEnumType = false

	// RegisterSierFieldRsieEnumRsie_1 Enabled
	RegisterSierFieldRsieEnumRsie_1 RegisterSierFieldRsieEnumType = true

	RegisterSierFieldRsieShift = 8
	RegisterSierFieldRsieMask  = 0x100
)

// GetRsie Repeated Start Interrupt Enable
func (r *RegisterSierType) GetRsie() RegisterSierFieldRsieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldRsieMask) != 0
}

// SetRsie Repeated Start Interrupt Enable
func (r *RegisterSierType) SetRsie(value RegisterSierFieldRsieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldRsieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldRsieMask)
	}
}

type RegisterSierFieldSdieEnumType bool

const (
	// RegisterSierFieldSdieEnumSdie_0 Disabled
	RegisterSierFieldSdieEnumSdie_0 RegisterSierFieldSdieEnumType = false

	// RegisterSierFieldSdieEnumSdie_1 Enabled
	RegisterSierFieldSdieEnumSdie_1 RegisterSierFieldSdieEnumType = true

	RegisterSierFieldSdieShift = 9
	RegisterSierFieldSdieMask  = 0x200
)

// GetSdie STOP Detect Interrupt Enable
func (r *RegisterSierType) GetSdie() RegisterSierFieldSdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldSdieMask) != 0
}

// SetSdie STOP Detect Interrupt Enable
func (r *RegisterSierType) SetSdie(value RegisterSierFieldSdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldSdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldSdieMask)
	}
}

type RegisterSierFieldBeieEnumType bool

const (
	// RegisterSierFieldBeieEnumBeie_0 Disabled
	RegisterSierFieldBeieEnumBeie_0 RegisterSierFieldBeieEnumType = false

	// RegisterSierFieldBeieEnumBeie_1 Enabled
	RegisterSierFieldBeieEnumBeie_1 RegisterSierFieldBeieEnumType = true

	RegisterSierFieldBeieShift = 10
	RegisterSierFieldBeieMask  = 0x400
)

// GetBeie Bit Error Interrupt Enable
func (r *RegisterSierType) GetBeie() RegisterSierFieldBeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldBeieMask) != 0
}

// SetBeie Bit Error Interrupt Enable
func (r *RegisterSierType) SetBeie(value RegisterSierFieldBeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldBeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldBeieMask)
	}
}

type RegisterSierFieldFeieEnumType bool

const (
	// RegisterSierFieldFeieEnumFeie_0 Disabled
	RegisterSierFieldFeieEnumFeie_0 RegisterSierFieldFeieEnumType = false

	// RegisterSierFieldFeieEnumFeie_1 Enabled
	RegisterSierFieldFeieEnumFeie_1 RegisterSierFieldFeieEnumType = true

	RegisterSierFieldFeieShift = 11
	RegisterSierFieldFeieMask  = 0x800
)

// GetFeie FIFO Error Interrupt Enable
func (r *RegisterSierType) GetFeie() RegisterSierFieldFeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldFeieMask) != 0
}

// SetFeie FIFO Error Interrupt Enable
func (r *RegisterSierType) SetFeie(value RegisterSierFieldFeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldFeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldFeieMask)
	}
}

type RegisterSierFieldAm0ieEnumType bool

const (
	// RegisterSierFieldAm0ieEnumAm0ie_0 Enabled
	RegisterSierFieldAm0ieEnumAm0ie_0 RegisterSierFieldAm0ieEnumType = false

	// RegisterSierFieldAm0ieEnumAm0ie_1 Disabled
	RegisterSierFieldAm0ieEnumAm0ie_1 RegisterSierFieldAm0ieEnumType = true

	RegisterSierFieldAm0ieShift = 12
	RegisterSierFieldAm0ieMask  = 0x1000
)

// GetAm0ie Address Match 0 Interrupt Enable
func (r *RegisterSierType) GetAm0ie() RegisterSierFieldAm0ieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldAm0ieMask) != 0
}

// SetAm0ie Address Match 0 Interrupt Enable
func (r *RegisterSierType) SetAm0ie(value RegisterSierFieldAm0ieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldAm0ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldAm0ieMask)
	}
}

type RegisterSierFieldAm1fEnumType bool

const (
	// RegisterSierFieldAm1fEnumAm1f_0 Disabled
	RegisterSierFieldAm1fEnumAm1f_0 RegisterSierFieldAm1fEnumType = false

	// RegisterSierFieldAm1fEnumAm1f_1 Enabled
	RegisterSierFieldAm1fEnumAm1f_1 RegisterSierFieldAm1fEnumType = true

	RegisterSierFieldAm1fShift = 13
	RegisterSierFieldAm1fMask  = 0x2000
)

// GetAm1f Address Match 1 Interrupt Enable
func (r *RegisterSierType) GetAm1f() RegisterSierFieldAm1fEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldAm1fMask) != 0
}

// SetAm1f Address Match 1 Interrupt Enable
func (r *RegisterSierType) SetAm1f(value RegisterSierFieldAm1fEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldAm1fMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldAm1fMask)
	}
}

type RegisterSierFieldGcieEnumType bool

const (
	// RegisterSierFieldGcieEnumGcie_0 Disabled
	RegisterSierFieldGcieEnumGcie_0 RegisterSierFieldGcieEnumType = false

	// RegisterSierFieldGcieEnumGcie_1 Enabled
	RegisterSierFieldGcieEnumGcie_1 RegisterSierFieldGcieEnumType = true

	RegisterSierFieldGcieShift = 14
	RegisterSierFieldGcieMask  = 0x4000
)

// GetGcie General Call Interrupt Enable
func (r *RegisterSierType) GetGcie() RegisterSierFieldGcieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldGcieMask) != 0
}

// SetGcie General Call Interrupt Enable
func (r *RegisterSierType) SetGcie(value RegisterSierFieldGcieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldGcieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldGcieMask)
	}
}

type RegisterSierFieldSarieEnumType bool

const (
	// RegisterSierFieldSarieEnumSarie_0 Disabled
	RegisterSierFieldSarieEnumSarie_0 RegisterSierFieldSarieEnumType = false

	// RegisterSierFieldSarieEnumSarie_1 Enabled
	RegisterSierFieldSarieEnumSarie_1 RegisterSierFieldSarieEnumType = true

	RegisterSierFieldSarieShift = 15
	RegisterSierFieldSarieMask  = 0x8000
)

// GetSarie SMBus Alert Response Interrupt Enable
func (r *RegisterSierType) GetSarie() RegisterSierFieldSarieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSierFieldSarieMask) != 0
}

// SetSarie SMBus Alert Response Interrupt Enable
func (r *RegisterSierType) SetSarie(value RegisterSierFieldSarieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSierFieldSarieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSierFieldSarieMask)
	}
}

// RegisterSderType Slave DMA Enable Register
type RegisterSderType uint32

func (r *RegisterSderType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSderType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSderType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSderType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSderType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSderFieldTddeEnumType bool

const (
	// RegisterSderFieldTddeEnumTdde_0 DMA request is disabled
	RegisterSderFieldTddeEnumTdde_0 RegisterSderFieldTddeEnumType = false

	// RegisterSderFieldTddeEnumTdde_1 DMA request is enabled
	RegisterSderFieldTddeEnumTdde_1 RegisterSderFieldTddeEnumType = true

	RegisterSderFieldTddeShift = 0
	RegisterSderFieldTddeMask  = 0x1
)

// GetTdde Transmit Data DMA Enable
func (r *RegisterSderType) GetTdde() RegisterSderFieldTddeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSderFieldTddeMask) != 0
}

// SetTdde Transmit Data DMA Enable
func (r *RegisterSderType) SetTdde(value RegisterSderFieldTddeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSderFieldTddeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSderFieldTddeMask)
	}
}

type RegisterSderFieldRddeEnumType bool

const (
	// RegisterSderFieldRddeEnumRdde_0 DMA request is disabled
	RegisterSderFieldRddeEnumRdde_0 RegisterSderFieldRddeEnumType = false

	// RegisterSderFieldRddeEnumRdde_1 DMA request is enabled
	RegisterSderFieldRddeEnumRdde_1 RegisterSderFieldRddeEnumType = true

	RegisterSderFieldRddeShift = 1
	RegisterSderFieldRddeMask  = 0x2
)

// GetRdde Receive Data DMA Enable
func (r *RegisterSderType) GetRdde() RegisterSderFieldRddeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSderFieldRddeMask) != 0
}

// SetRdde Receive Data DMA Enable
func (r *RegisterSderType) SetRdde(value RegisterSderFieldRddeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSderFieldRddeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSderFieldRddeMask)
	}
}

type RegisterSderFieldAvdeEnumType bool

const (
	// RegisterSderFieldAvdeEnumAvde_0 DMA request is disabled
	RegisterSderFieldAvdeEnumAvde_0 RegisterSderFieldAvdeEnumType = false

	// RegisterSderFieldAvdeEnumAvde_1 DMA request is enabled
	RegisterSderFieldAvdeEnumAvde_1 RegisterSderFieldAvdeEnumType = true

	RegisterSderFieldAvdeShift = 2
	RegisterSderFieldAvdeMask  = 0x4
)

// GetAvde Address Valid DMA Enable
func (r *RegisterSderType) GetAvde() RegisterSderFieldAvdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSderFieldAvdeMask) != 0
}

// SetAvde Address Valid DMA Enable
func (r *RegisterSderType) SetAvde(value RegisterSderFieldAvdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSderFieldAvdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSderFieldAvdeMask)
	}
}

// RegisterScfgr1Type Slave Configuration Register 1
type RegisterScfgr1Type uint32

func (r *RegisterScfgr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScfgr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScfgr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScfgr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScfgr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterScfgr1FieldAdrstallEnumType bool

const (
	// RegisterScfgr1FieldAdrstallEnumAdrstall_0 Clock stretching is disabled
	RegisterScfgr1FieldAdrstallEnumAdrstall_0 RegisterScfgr1FieldAdrstallEnumType = false

	// RegisterScfgr1FieldAdrstallEnumAdrstall_1 Clock stretching is enabled
	RegisterScfgr1FieldAdrstallEnumAdrstall_1 RegisterScfgr1FieldAdrstallEnumType = true

	RegisterScfgr1FieldAdrstallShift = 0
	RegisterScfgr1FieldAdrstallMask  = 0x1
)

// GetAdrstall Address SCL Stall
func (r *RegisterScfgr1Type) GetAdrstall() RegisterScfgr1FieldAdrstallEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldAdrstallMask) != 0
}

// SetAdrstall Address SCL Stall
func (r *RegisterScfgr1Type) SetAdrstall(value RegisterScfgr1FieldAdrstallEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldAdrstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldAdrstallMask)
	}
}

type RegisterScfgr1FieldRxstallEnumType bool

const (
	// RegisterScfgr1FieldRxstallEnumRxstall_0 Clock stretching is disabled
	RegisterScfgr1FieldRxstallEnumRxstall_0 RegisterScfgr1FieldRxstallEnumType = false

	// RegisterScfgr1FieldRxstallEnumRxstall_1 Clock stretching is enabled
	RegisterScfgr1FieldRxstallEnumRxstall_1 RegisterScfgr1FieldRxstallEnumType = true

	RegisterScfgr1FieldRxstallShift = 1
	RegisterScfgr1FieldRxstallMask  = 0x2
)

// GetRxstall RX SCL Stall
func (r *RegisterScfgr1Type) GetRxstall() RegisterScfgr1FieldRxstallEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldRxstallMask) != 0
}

// SetRxstall RX SCL Stall
func (r *RegisterScfgr1Type) SetRxstall(value RegisterScfgr1FieldRxstallEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldRxstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldRxstallMask)
	}
}

type RegisterScfgr1FieldTxdstallEnumType bool

const (
	// RegisterScfgr1FieldTxdstallEnumTxdstall_0 Clock stretching is disabled
	RegisterScfgr1FieldTxdstallEnumTxdstall_0 RegisterScfgr1FieldTxdstallEnumType = false

	// RegisterScfgr1FieldTxdstallEnumTxdstall_1 Clock stretching is enabled
	RegisterScfgr1FieldTxdstallEnumTxdstall_1 RegisterScfgr1FieldTxdstallEnumType = true

	RegisterScfgr1FieldTxdstallShift = 2
	RegisterScfgr1FieldTxdstallMask  = 0x4
)

// GetTxdstall TX Data SCL Stall
func (r *RegisterScfgr1Type) GetTxdstall() RegisterScfgr1FieldTxdstallEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldTxdstallMask) != 0
}

// SetTxdstall TX Data SCL Stall
func (r *RegisterScfgr1Type) SetTxdstall(value RegisterScfgr1FieldTxdstallEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldTxdstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldTxdstallMask)
	}
}

type RegisterScfgr1FieldAckstallEnumType bool

const (
	// RegisterScfgr1FieldAckstallEnumAckstall_0 Clock stretching is disabled
	RegisterScfgr1FieldAckstallEnumAckstall_0 RegisterScfgr1FieldAckstallEnumType = false

	// RegisterScfgr1FieldAckstallEnumAckstall_1 Clock stretching is enabled
	RegisterScfgr1FieldAckstallEnumAckstall_1 RegisterScfgr1FieldAckstallEnumType = true

	RegisterScfgr1FieldAckstallShift = 3
	RegisterScfgr1FieldAckstallMask  = 0x8
)

// GetAckstall ACK SCL Stall
func (r *RegisterScfgr1Type) GetAckstall() RegisterScfgr1FieldAckstallEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldAckstallMask) != 0
}

// SetAckstall ACK SCL Stall
func (r *RegisterScfgr1Type) SetAckstall(value RegisterScfgr1FieldAckstallEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldAckstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldAckstallMask)
	}
}

type RegisterScfgr1FieldGcenEnumType bool

const (
	// RegisterScfgr1FieldGcenEnumGcen_0 General Call address is disabled
	RegisterScfgr1FieldGcenEnumGcen_0 RegisterScfgr1FieldGcenEnumType = false

	// RegisterScfgr1FieldGcenEnumGcen_1 General Call address is enabled
	RegisterScfgr1FieldGcenEnumGcen_1 RegisterScfgr1FieldGcenEnumType = true

	RegisterScfgr1FieldGcenShift = 8
	RegisterScfgr1FieldGcenMask  = 0x100
)

// GetGcen General Call Enable
func (r *RegisterScfgr1Type) GetGcen() RegisterScfgr1FieldGcenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldGcenMask) != 0
}

// SetGcen General Call Enable
func (r *RegisterScfgr1Type) SetGcen(value RegisterScfgr1FieldGcenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldGcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldGcenMask)
	}
}

type RegisterScfgr1FieldSaenEnumType bool

const (
	// RegisterScfgr1FieldSaenEnumSaen_0 Disables match on SMBus Alert
	RegisterScfgr1FieldSaenEnumSaen_0 RegisterScfgr1FieldSaenEnumType = false

	// RegisterScfgr1FieldSaenEnumSaen_1 Enables match on SMBus Alert
	RegisterScfgr1FieldSaenEnumSaen_1 RegisterScfgr1FieldSaenEnumType = true

	RegisterScfgr1FieldSaenShift = 9
	RegisterScfgr1FieldSaenMask  = 0x200
)

// GetSaen SMBus Alert Enable
func (r *RegisterScfgr1Type) GetSaen() RegisterScfgr1FieldSaenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldSaenMask) != 0
}

// SetSaen SMBus Alert Enable
func (r *RegisterScfgr1Type) SetSaen(value RegisterScfgr1FieldSaenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldSaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldSaenMask)
	}
}

type RegisterScfgr1FieldTxcfgEnumType bool

const (
	// RegisterScfgr1FieldTxcfgEnumTxcfg_0 Transmit Data Flag will only assert during a slave-transmit transfer when the Transmit Data register is empty
	RegisterScfgr1FieldTxcfgEnumTxcfg_0 RegisterScfgr1FieldTxcfgEnumType = false

	// RegisterScfgr1FieldTxcfgEnumTxcfg_1 Transmit Data Flag will assert whenever the Transmit Data register is empty
	RegisterScfgr1FieldTxcfgEnumTxcfg_1 RegisterScfgr1FieldTxcfgEnumType = true

	RegisterScfgr1FieldTxcfgShift = 10
	RegisterScfgr1FieldTxcfgMask  = 0x400
)

// GetTxcfg Transmit Flag Configuration
func (r *RegisterScfgr1Type) GetTxcfg() RegisterScfgr1FieldTxcfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldTxcfgMask) != 0
}

// SetTxcfg Transmit Flag Configuration
func (r *RegisterScfgr1Type) SetTxcfg(value RegisterScfgr1FieldTxcfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldTxcfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldTxcfgMask)
	}
}

type RegisterScfgr1FieldRxcfgEnumType bool

const (
	// RegisterScfgr1FieldRxcfgEnumRxcfg_0 Reading the Receive Data register will return received data and clear the Receive Data flag (MSR[RDF]).
	RegisterScfgr1FieldRxcfgEnumRxcfg_0 RegisterScfgr1FieldRxcfgEnumType = false

	// RegisterScfgr1FieldRxcfgEnumRxcfg_1 Reading the Receive Data register when the Address Valid flag (SSR[AVF])is set, will return the Address Status register and clear the Address Valid flag. Reading the Receive Data register when the Address Valid flag is clear, will return received data and clear the Receive Data flag (MSR[RDF]).
	RegisterScfgr1FieldRxcfgEnumRxcfg_1 RegisterScfgr1FieldRxcfgEnumType = true

	RegisterScfgr1FieldRxcfgShift = 11
	RegisterScfgr1FieldRxcfgMask  = 0x800
)

// GetRxcfg Receive Data Configuration
func (r *RegisterScfgr1Type) GetRxcfg() RegisterScfgr1FieldRxcfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldRxcfgMask) != 0
}

// SetRxcfg Receive Data Configuration
func (r *RegisterScfgr1Type) SetRxcfg(value RegisterScfgr1FieldRxcfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldRxcfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldRxcfgMask)
	}
}

type RegisterScfgr1FieldIgnackEnumType bool

const (
	// RegisterScfgr1FieldIgnackEnumIgnack_0 Slave will end transfer when NACK is detected
	RegisterScfgr1FieldIgnackEnumIgnack_0 RegisterScfgr1FieldIgnackEnumType = false

	// RegisterScfgr1FieldIgnackEnumIgnack_1 Slave will not end transfer when NACK detected
	RegisterScfgr1FieldIgnackEnumIgnack_1 RegisterScfgr1FieldIgnackEnumType = true

	RegisterScfgr1FieldIgnackShift = 12
	RegisterScfgr1FieldIgnackMask  = 0x1000
)

// GetIgnack Ignore NACK
func (r *RegisterScfgr1Type) GetIgnack() RegisterScfgr1FieldIgnackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldIgnackMask) != 0
}

// SetIgnack Ignore NACK
func (r *RegisterScfgr1Type) SetIgnack(value RegisterScfgr1FieldIgnackEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldIgnackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldIgnackMask)
	}
}

type RegisterScfgr1FieldHsmenEnumType bool

const (
	// RegisterScfgr1FieldHsmenEnumHsmen_0 Disables detection of HS-mode master code
	RegisterScfgr1FieldHsmenEnumHsmen_0 RegisterScfgr1FieldHsmenEnumType = false

	// RegisterScfgr1FieldHsmenEnumHsmen_1 Enables detection of HS-mode master code
	RegisterScfgr1FieldHsmenEnumHsmen_1 RegisterScfgr1FieldHsmenEnumType = true

	RegisterScfgr1FieldHsmenShift = 13
	RegisterScfgr1FieldHsmenMask  = 0x2000
)

// GetHsmen High Speed Mode Enable
func (r *RegisterScfgr1Type) GetHsmen() RegisterScfgr1FieldHsmenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldHsmenMask) != 0
}

// SetHsmen High Speed Mode Enable
func (r *RegisterScfgr1Type) SetHsmen(value RegisterScfgr1FieldHsmenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScfgr1FieldHsmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldHsmenMask)
	}
}

type RegisterScfgr1FieldAddrcfgEnumType uint8

const (
	// RegisterScfgr1FieldAddrcfgEnumAddrcfg_0 Address match 0 (7-bit)
	RegisterScfgr1FieldAddrcfgEnumAddrcfg_0 RegisterScfgr1FieldAddrcfgEnumType = 0x0

	// RegisterScfgr1FieldAddrcfgEnumAddrcfg_1 Address match 0 (10-bit)
	RegisterScfgr1FieldAddrcfgEnumAddrcfg_1 RegisterScfgr1FieldAddrcfgEnumType = 0x1

	// RegisterScfgr1FieldAddrcfgEnumAddrcfg_2 Address match 0 (7-bit) or Address match 1 (7-bit)
	RegisterScfgr1FieldAddrcfgEnumAddrcfg_2 RegisterScfgr1FieldAddrcfgEnumType = 0x2

	// RegisterScfgr1FieldAddrcfgEnumAddrcfg_3 Address match 0 (10-bit) or Address match 1 (10-bit)
	RegisterScfgr1FieldAddrcfgEnumAddrcfg_3 RegisterScfgr1FieldAddrcfgEnumType = 0x3

	// RegisterScfgr1FieldAddrcfgEnumAddrcfg_4 Address match 0 (7-bit) or Address match 1 (10-bit)
	RegisterScfgr1FieldAddrcfgEnumAddrcfg_4 RegisterScfgr1FieldAddrcfgEnumType = 0x4

	// RegisterScfgr1FieldAddrcfgEnumAddrcfg_5 Address match 0 (10-bit) or Address match 1 (7-bit)
	RegisterScfgr1FieldAddrcfgEnumAddrcfg_5 RegisterScfgr1FieldAddrcfgEnumType = 0x5

	// RegisterScfgr1FieldAddrcfgEnumAddrcfg_6 From Address match 0 (7-bit) to Address match 1 (7-bit)
	RegisterScfgr1FieldAddrcfgEnumAddrcfg_6 RegisterScfgr1FieldAddrcfgEnumType = 0x6

	// RegisterScfgr1FieldAddrcfgEnumAddrcfg_7 From Address match 0 (10-bit) to Address match 1 (10-bit)
	RegisterScfgr1FieldAddrcfgEnumAddrcfg_7 RegisterScfgr1FieldAddrcfgEnumType = 0x7

	RegisterScfgr1FieldAddrcfgShift = 16
	RegisterScfgr1FieldAddrcfgMask  = 0x70000
)

// GetAddrcfg Address Configuration
func (r *RegisterScfgr1Type) GetAddrcfg() RegisterScfgr1FieldAddrcfgEnumType {
	return RegisterScfgr1FieldAddrcfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterScfgr1FieldAddrcfgMask) >> RegisterScfgr1FieldAddrcfgShift)
}

// SetAddrcfg Address Configuration
func (r *RegisterScfgr1Type) SetAddrcfg(value RegisterScfgr1FieldAddrcfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScfgr1FieldAddrcfgMask)|(uint32(value)<<RegisterScfgr1FieldAddrcfgShift))
}

// RegisterScfgr2Type Slave Configuration Register 2
type RegisterScfgr2Type uint32

func (r *RegisterScfgr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScfgr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScfgr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScfgr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScfgr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScfgr2FieldClkholdShift = 0
	RegisterScfgr2FieldClkholdMask  = 0xf
)

// GetClkhold Clock Hold Time
func (r *RegisterScfgr2Type) GetClkhold() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterScfgr2FieldClkholdMask) >> RegisterScfgr2FieldClkholdShift)
}

// SetClkhold Clock Hold Time
func (r *RegisterScfgr2Type) SetClkhold(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScfgr2FieldClkholdMask)|(uint32(value)<<RegisterScfgr2FieldClkholdShift))
}

const (
	RegisterScfgr2FieldDatavdShift = 8
	RegisterScfgr2FieldDatavdMask  = 0x3f00
)

// GetDatavd Data Valid Delay
func (r *RegisterScfgr2Type) GetDatavd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterScfgr2FieldDatavdMask) >> RegisterScfgr2FieldDatavdShift)
}

// SetDatavd Data Valid Delay
func (r *RegisterScfgr2Type) SetDatavd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScfgr2FieldDatavdMask)|(uint32(value)<<RegisterScfgr2FieldDatavdShift))
}

const (
	RegisterScfgr2FieldFiltsclShift = 16
	RegisterScfgr2FieldFiltsclMask  = 0xf0000
)

// GetFiltscl Glitch Filter SCL
func (r *RegisterScfgr2Type) GetFiltscl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterScfgr2FieldFiltsclMask) >> RegisterScfgr2FieldFiltsclShift)
}

// SetFiltscl Glitch Filter SCL
func (r *RegisterScfgr2Type) SetFiltscl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScfgr2FieldFiltsclMask)|(uint32(value)<<RegisterScfgr2FieldFiltsclShift))
}

const (
	RegisterScfgr2FieldFiltsdaShift = 24
	RegisterScfgr2FieldFiltsdaMask  = 0xf000000
)

// GetFiltsda Glitch Filter SDA
func (r *RegisterScfgr2Type) GetFiltsda() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterScfgr2FieldFiltsdaMask) >> RegisterScfgr2FieldFiltsdaShift)
}

// SetFiltsda Glitch Filter SDA
func (r *RegisterScfgr2Type) SetFiltsda(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScfgr2FieldFiltsdaMask)|(uint32(value)<<RegisterScfgr2FieldFiltsdaShift))
}

// RegisterSamrType Slave Address Match Register
type RegisterSamrType uint32

func (r *RegisterSamrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSamrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSamrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSamrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSamrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSamrFieldAddr0Shift = 1
	RegisterSamrFieldAddr0Mask  = 0x7fe
)

// GetAddr0 Address 0 Value
func (r *RegisterSamrType) GetAddr0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSamrFieldAddr0Mask) >> RegisterSamrFieldAddr0Shift)
}

// SetAddr0 Address 0 Value
func (r *RegisterSamrType) SetAddr0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamrFieldAddr0Mask)|(uint32(value)<<RegisterSamrFieldAddr0Shift))
}

const (
	RegisterSamrFieldAddr1Shift = 17
	RegisterSamrFieldAddr1Mask  = 0x7fe0000
)

// GetAddr1 Address 1 Value
func (r *RegisterSamrType) GetAddr1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSamrFieldAddr1Mask) >> RegisterSamrFieldAddr1Shift)
}

// SetAddr1 Address 1 Value
func (r *RegisterSamrType) SetAddr1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamrFieldAddr1Mask)|(uint32(value)<<RegisterSamrFieldAddr1Shift))
}

// RegisterSasrType Slave Address Status Register
type RegisterSasrType uint32

func (r *RegisterSasrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSasrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSasrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSasrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSasrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSasrFieldRaddrShift = 0
	RegisterSasrFieldRaddrMask  = 0x7ff
)

// GetRaddr Received Address
func (r *RegisterSasrType) GetRaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSasrFieldRaddrMask) >> RegisterSasrFieldRaddrShift)
}

type RegisterSasrFieldAnvEnumType bool

const (
	// RegisterSasrFieldAnvEnumAnv_0 Received Address (RADDR) is valid
	RegisterSasrFieldAnvEnumAnv_0 RegisterSasrFieldAnvEnumType = false

	// RegisterSasrFieldAnvEnumAnv_1 Received Address (RADDR) is not valid
	RegisterSasrFieldAnvEnumAnv_1 RegisterSasrFieldAnvEnumType = true

	RegisterSasrFieldAnvShift = 14
	RegisterSasrFieldAnvMask  = 0x4000
)

// GetAnv Address Not Valid
func (r *RegisterSasrType) GetAnv() RegisterSasrFieldAnvEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSasrFieldAnvMask) != 0
}

// RegisterStarType Slave Transmit ACK Register
type RegisterStarType uint32

func (r *RegisterStarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterStarFieldTxnackEnumType bool

const (
	// RegisterStarFieldTxnackEnumTxnack_0 Write a Transmit ACK for each received word
	RegisterStarFieldTxnackEnumTxnack_0 RegisterStarFieldTxnackEnumType = false

	// RegisterStarFieldTxnackEnumTxnack_1 Write a Transmit NACK for each received word
	RegisterStarFieldTxnackEnumTxnack_1 RegisterStarFieldTxnackEnumType = true

	RegisterStarFieldTxnackShift = 0
	RegisterStarFieldTxnackMask  = 0x1
)

// GetTxnack Transmit NACK
func (r *RegisterStarType) GetTxnack() RegisterStarFieldTxnackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStarFieldTxnackMask) != 0
}

// SetTxnack Transmit NACK
func (r *RegisterStarType) SetTxnack(value RegisterStarFieldTxnackEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStarFieldTxnackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStarFieldTxnackMask)
	}
}

// RegisterStdrType Slave Transmit Data Register
type RegisterStdrType uint32

func (r *RegisterStdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStdrFieldDataShift = 0
	RegisterStdrFieldDataMask  = 0xff
)

// SetData Transmit Data
func (r *RegisterStdrType) SetData(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStdrFieldDataMask)|(uint32(value)<<RegisterStdrFieldDataShift))
}

// RegisterSrdrType Slave Receive Data Register
type RegisterSrdrType uint32

func (r *RegisterSrdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrdrFieldDataShift = 0
	RegisterSrdrFieldDataMask  = 0xff
)

// GetData Receive Data
func (r *RegisterSrdrType) GetData() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrdrFieldDataMask) >> RegisterSrdrFieldDataShift)
}

type RegisterSrdrFieldRxemptyEnumType bool

const (
	// RegisterSrdrFieldRxemptyEnumRxempty_0 The Receive Data Register is not empty
	RegisterSrdrFieldRxemptyEnumRxempty_0 RegisterSrdrFieldRxemptyEnumType = false

	// RegisterSrdrFieldRxemptyEnumRxempty_1 The Receive Data Register is empty
	RegisterSrdrFieldRxemptyEnumRxempty_1 RegisterSrdrFieldRxemptyEnumType = true

	RegisterSrdrFieldRxemptyShift = 14
	RegisterSrdrFieldRxemptyMask  = 0x4000
)

// GetRxempty RX Empty
func (r *RegisterSrdrType) GetRxempty() RegisterSrdrFieldRxemptyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrdrFieldRxemptyMask) != 0
}

type RegisterSrdrFieldSofEnumType bool

const (
	// RegisterSrdrFieldSofEnumSof_0 Indicates this is not the first data word since a (repeated) START or STOP condition
	RegisterSrdrFieldSofEnumSof_0 RegisterSrdrFieldSofEnumType = false

	// RegisterSrdrFieldSofEnumSof_1 Indicates this is the first data word since a (repeated) START or STOP condition
	RegisterSrdrFieldSofEnumSof_1 RegisterSrdrFieldSofEnumType = true

	RegisterSrdrFieldSofShift = 15
	RegisterSrdrFieldSofMask  = 0x8000
)

// GetSof Start Of Frame
func (r *RegisterSrdrType) GetSof() RegisterSrdrFieldSofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrdrFieldSofMask) != 0
}
