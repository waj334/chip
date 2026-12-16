//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package sai1

import (
	"unsafe"
	"volatile"
)

var (
	Sai1 = (*_sai1)(unsafe.Pointer(uintptr(0x40384000)))
	Sai2 = (*_sai1)(unsafe.Pointer(uintptr(0x40388000)))
	Sai3 = (*_sai1)(unsafe.Pointer(uintptr(0x4038c000)))
)

type _sai1 struct {
	Verid RegisterVeridType
	Param RegisterParamType
	Tcsr  RegisterTcsrType
	Tcr1  RegisterTcr1Type
	Tcr2  RegisterTcr2Type
	Tcr3  RegisterTcr3Type
	Tcr4  RegisterTcr4Type
	Tcr5  RegisterTcr5Type
	Tdr   [4]RegisterTdrType
	_     [16]byte
	Tfr   [4]RegisterTfrType
	_     [16]byte
	Tmr   RegisterTmrType
	_     [36]byte
	Rcsr  RegisterRcsrType
	Rcr1  RegisterRcr1Type
	Rcr2  RegisterRcr2Type
	Rcr3  RegisterRcr3Type
	Rcr4  RegisterRcr4Type
	Rcr5  RegisterRcr5Type
	Rdr   [4]RegisterRdrType
	_     [16]byte
	Rfr   [4]RegisterRfrType
	_     [16]byte
	Rmr   RegisterRmrType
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
	// RegisterVeridFieldFeatureEnumFeature_0 Standard feature set.
	RegisterVeridFieldFeatureEnumFeature_0 RegisterVeridFieldFeatureEnumType = 0x0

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
	RegisterParamFieldDatalineShift = 0
	RegisterParamFieldDatalineMask  = 0xf
)

// GetDataline Number of Datalines
func (r *RegisterParamType) GetDataline() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldDatalineMask) >> RegisterParamFieldDatalineShift)
}

const (
	RegisterParamFieldFifoShift = 8
	RegisterParamFieldFifoMask  = 0xf00
)

// GetFifo FIFO Size
func (r *RegisterParamType) GetFifo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldFifoMask) >> RegisterParamFieldFifoShift)
}

const (
	RegisterParamFieldFrameShift = 16
	RegisterParamFieldFrameMask  = 0xf0000
)

// GetFrame Frame Size
func (r *RegisterParamType) GetFrame() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldFrameMask) >> RegisterParamFieldFrameShift)
}

// RegisterTcsrType SAI Transmit Control Register
type RegisterTcsrType uint32

func (r *RegisterTcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTcsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTcsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)&^mask)
}

func (r *RegisterTcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTcsrFieldFrdeEnumType bool

const (
	// RegisterTcsrFieldFrdeEnumFrde_0 Disables the DMA request.
	RegisterTcsrFieldFrdeEnumFrde_0 RegisterTcsrFieldFrdeEnumType = false

	// RegisterTcsrFieldFrdeEnumFrde_1 Enables the DMA request.
	RegisterTcsrFieldFrdeEnumFrde_1 RegisterTcsrFieldFrdeEnumType = true

	RegisterTcsrFieldFrdeShift = 0
	RegisterTcsrFieldFrdeMask  = 0x1
)

// GetFrde FIFO Request DMA Enable
func (r *RegisterTcsrType) GetFrde() RegisterTcsrFieldFrdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldFrdeMask) != 0
}

// SetFrde FIFO Request DMA Enable
func (r *RegisterTcsrType) SetFrde(value RegisterTcsrFieldFrdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f02)|RegisterTcsrFieldFrdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f02)&^RegisterTcsrFieldFrdeMask)
	}
}

type RegisterTcsrFieldFwdeEnumType bool

const (
	// RegisterTcsrFieldFwdeEnumFwde_0 Disables the DMA request.
	RegisterTcsrFieldFwdeEnumFwde_0 RegisterTcsrFieldFwdeEnumType = false

	// RegisterTcsrFieldFwdeEnumFwde_1 Enables the DMA request.
	RegisterTcsrFieldFwdeEnumFwde_1 RegisterTcsrFieldFwdeEnumType = true

	RegisterTcsrFieldFwdeShift = 1
	RegisterTcsrFieldFwdeMask  = 0x2
)

// GetFwde FIFO Warning DMA Enable
func (r *RegisterTcsrType) GetFwde() RegisterTcsrFieldFwdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldFwdeMask) != 0
}

// SetFwde FIFO Warning DMA Enable
func (r *RegisterTcsrType) SetFwde(value RegisterTcsrFieldFwdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f01)|RegisterTcsrFieldFwdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f01)&^RegisterTcsrFieldFwdeMask)
	}
}

type RegisterTcsrFieldFrieEnumType bool

const (
	// RegisterTcsrFieldFrieEnumFrie_0 Disables the interrupt.
	RegisterTcsrFieldFrieEnumFrie_0 RegisterTcsrFieldFrieEnumType = false

	// RegisterTcsrFieldFrieEnumFrie_1 Enables the interrupt.
	RegisterTcsrFieldFrieEnumFrie_1 RegisterTcsrFieldFrieEnumType = true

	RegisterTcsrFieldFrieShift = 8
	RegisterTcsrFieldFrieMask  = 0x100
)

// GetFrie FIFO Request Interrupt Enable
func (r *RegisterTcsrType) GetFrie() RegisterTcsrFieldFrieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldFrieMask) != 0
}

// SetFrie FIFO Request Interrupt Enable
func (r *RegisterTcsrType) SetFrie(value RegisterTcsrFieldFrieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001e03)|RegisterTcsrFieldFrieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001e03)&^RegisterTcsrFieldFrieMask)
	}
}

type RegisterTcsrFieldFwieEnumType bool

const (
	// RegisterTcsrFieldFwieEnumFwie_0 Disables the interrupt.
	RegisterTcsrFieldFwieEnumFwie_0 RegisterTcsrFieldFwieEnumType = false

	// RegisterTcsrFieldFwieEnumFwie_1 Enables the interrupt.
	RegisterTcsrFieldFwieEnumFwie_1 RegisterTcsrFieldFwieEnumType = true

	RegisterTcsrFieldFwieShift = 9
	RegisterTcsrFieldFwieMask  = 0x200
)

// GetFwie FIFO Warning Interrupt Enable
func (r *RegisterTcsrType) GetFwie() RegisterTcsrFieldFwieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldFwieMask) != 0
}

// SetFwie FIFO Warning Interrupt Enable
func (r *RegisterTcsrType) SetFwie(value RegisterTcsrFieldFwieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001d03)|RegisterTcsrFieldFwieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001d03)&^RegisterTcsrFieldFwieMask)
	}
}

type RegisterTcsrFieldFeieEnumType bool

const (
	// RegisterTcsrFieldFeieEnumFeie_0 Disables the interrupt.
	RegisterTcsrFieldFeieEnumFeie_0 RegisterTcsrFieldFeieEnumType = false

	// RegisterTcsrFieldFeieEnumFeie_1 Enables the interrupt.
	RegisterTcsrFieldFeieEnumFeie_1 RegisterTcsrFieldFeieEnumType = true

	RegisterTcsrFieldFeieShift = 10
	RegisterTcsrFieldFeieMask  = 0x400
)

// GetFeie FIFO Error Interrupt Enable
func (r *RegisterTcsrType) GetFeie() RegisterTcsrFieldFeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldFeieMask) != 0
}

// SetFeie FIFO Error Interrupt Enable
func (r *RegisterTcsrType) SetFeie(value RegisterTcsrFieldFeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001b03)|RegisterTcsrFieldFeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001b03)&^RegisterTcsrFieldFeieMask)
	}
}

type RegisterTcsrFieldSeieEnumType bool

const (
	// RegisterTcsrFieldSeieEnumSeie_0 Disables interrupt.
	RegisterTcsrFieldSeieEnumSeie_0 RegisterTcsrFieldSeieEnumType = false

	// RegisterTcsrFieldSeieEnumSeie_1 Enables interrupt.
	RegisterTcsrFieldSeieEnumSeie_1 RegisterTcsrFieldSeieEnumType = true

	RegisterTcsrFieldSeieShift = 11
	RegisterTcsrFieldSeieMask  = 0x800
)

// GetSeie Sync Error Interrupt Enable
func (r *RegisterTcsrType) GetSeie() RegisterTcsrFieldSeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldSeieMask) != 0
}

// SetSeie Sync Error Interrupt Enable
func (r *RegisterTcsrType) SetSeie(value RegisterTcsrFieldSeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001703)|RegisterTcsrFieldSeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001703)&^RegisterTcsrFieldSeieMask)
	}
}

type RegisterTcsrFieldWsieEnumType bool

const (
	// RegisterTcsrFieldWsieEnumWsie_0 Disables interrupt.
	RegisterTcsrFieldWsieEnumWsie_0 RegisterTcsrFieldWsieEnumType = false

	// RegisterTcsrFieldWsieEnumWsie_1 Enables interrupt.
	RegisterTcsrFieldWsieEnumWsie_1 RegisterTcsrFieldWsieEnumType = true

	RegisterTcsrFieldWsieShift = 12
	RegisterTcsrFieldWsieMask  = 0x1000
)

// GetWsie Word Start Interrupt Enable
func (r *RegisterTcsrType) GetWsie() RegisterTcsrFieldWsieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldWsieMask) != 0
}

// SetWsie Word Start Interrupt Enable
func (r *RegisterTcsrType) SetWsie(value RegisterTcsrFieldWsieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3000f03)|RegisterTcsrFieldWsieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3000f03)&^RegisterTcsrFieldWsieMask)
	}
}

type RegisterTcsrFieldFrfEnumType bool

const (
	// RegisterTcsrFieldFrfEnumFrf_0 Transmit FIFO watermark has not been reached.
	RegisterTcsrFieldFrfEnumFrf_0 RegisterTcsrFieldFrfEnumType = false

	// RegisterTcsrFieldFrfEnumFrf_1 Transmit FIFO watermark has been reached.
	RegisterTcsrFieldFrfEnumFrf_1 RegisterTcsrFieldFrfEnumType = true

	RegisterTcsrFieldFrfShift = 16
	RegisterTcsrFieldFrfMask  = 0x10000
)

// GetFrf FIFO Request Flag
func (r *RegisterTcsrType) GetFrf() RegisterTcsrFieldFrfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldFrfMask) != 0
}

type RegisterTcsrFieldFwfEnumType bool

const (
	// RegisterTcsrFieldFwfEnumFwf_0 No enabled transmit FIFO is empty.
	RegisterTcsrFieldFwfEnumFwf_0 RegisterTcsrFieldFwfEnumType = false

	// RegisterTcsrFieldFwfEnumFwf_1 Enabled transmit FIFO is empty.
	RegisterTcsrFieldFwfEnumFwf_1 RegisterTcsrFieldFwfEnumType = true

	RegisterTcsrFieldFwfShift = 17
	RegisterTcsrFieldFwfMask  = 0x20000
)

// GetFwf FIFO Warning Flag
func (r *RegisterTcsrType) GetFwf() RegisterTcsrFieldFwfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldFwfMask) != 0
}

type RegisterTcsrFieldFefEnumType bool

const (
	// RegisterTcsrFieldFefEnumFef_0 Transmit underrun not detected.
	RegisterTcsrFieldFefEnumFef_0 RegisterTcsrFieldFefEnumType = false

	// RegisterTcsrFieldFefEnumFef_1 Transmit underrun detected.
	RegisterTcsrFieldFefEnumFef_1 RegisterTcsrFieldFefEnumType = true

	RegisterTcsrFieldFefShift = 18
	RegisterTcsrFieldFefMask  = 0x40000
)

// GetFef FIFO Error Flag
func (r *RegisterTcsrType) GetFef() RegisterTcsrFieldFefEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldFefMask) != 0
}

// ClearFef FIFO Error Flag
//
// ClearFef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTcsrType) ClearFef() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)|RegisterTcsrFieldFefMask)
}

type RegisterTcsrFieldSefEnumType bool

const (
	// RegisterTcsrFieldSefEnumSef_0 Sync error not detected.
	RegisterTcsrFieldSefEnumSef_0 RegisterTcsrFieldSefEnumType = false

	// RegisterTcsrFieldSefEnumSef_1 Frame sync error detected.
	RegisterTcsrFieldSefEnumSef_1 RegisterTcsrFieldSefEnumType = true

	RegisterTcsrFieldSefShift = 19
	RegisterTcsrFieldSefMask  = 0x80000
)

// GetSef Sync Error Flag
func (r *RegisterTcsrType) GetSef() RegisterTcsrFieldSefEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldSefMask) != 0
}

// ClearSef Sync Error Flag
//
// ClearSef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTcsrType) ClearSef() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)|RegisterTcsrFieldSefMask)
}

type RegisterTcsrFieldWsfEnumType bool

const (
	// RegisterTcsrFieldWsfEnumWsf_0 Start of word not detected.
	RegisterTcsrFieldWsfEnumWsf_0 RegisterTcsrFieldWsfEnumType = false

	// RegisterTcsrFieldWsfEnumWsf_1 Start of word detected.
	RegisterTcsrFieldWsfEnumWsf_1 RegisterTcsrFieldWsfEnumType = true

	RegisterTcsrFieldWsfShift = 20
	RegisterTcsrFieldWsfMask  = 0x100000
)

// GetWsf Word Start Flag
func (r *RegisterTcsrType) GetWsf() RegisterTcsrFieldWsfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldWsfMask) != 0
}

// ClearWsf Word Start Flag
//
// ClearWsf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTcsrType) ClearWsf() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)|RegisterTcsrFieldWsfMask)
}

type RegisterTcsrFieldSrEnumType bool

const (
	// RegisterTcsrFieldSrEnumSr_0 No effect.
	RegisterTcsrFieldSrEnumSr_0 RegisterTcsrFieldSrEnumType = false

	// RegisterTcsrFieldSrEnumSr_1 Software reset.
	RegisterTcsrFieldSrEnumSr_1 RegisterTcsrFieldSrEnumType = true

	RegisterTcsrFieldSrShift = 24
	RegisterTcsrFieldSrMask  = 0x1000000
)

// GetSr Software Reset
func (r *RegisterTcsrType) GetSr() RegisterTcsrFieldSrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldSrMask) != 0
}

// SetSr Software Reset
func (r *RegisterTcsrType) SetSr(value RegisterTcsrFieldSrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf2001f03)|RegisterTcsrFieldSrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf2001f03)&^RegisterTcsrFieldSrMask)
	}
}

type RegisterTcsrFieldFrEnumType bool

const (
	// RegisterTcsrFieldFrEnumFr_0 No effect.
	RegisterTcsrFieldFrEnumFr_0 RegisterTcsrFieldFrEnumType = false

	// RegisterTcsrFieldFrEnumFr_1 FIFO reset.
	RegisterTcsrFieldFrEnumFr_1 RegisterTcsrFieldFrEnumType = true

	RegisterTcsrFieldFrShift = 25
	RegisterTcsrFieldFrMask  = 0x2000000
)

// GetFr FIFO Reset
func (r *RegisterTcsrType) GetFr() RegisterTcsrFieldFrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldFrMask) != 0
}

// SetFr FIFO Reset
func (r *RegisterTcsrType) SetFr(value RegisterTcsrFieldFrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1001f03)|RegisterTcsrFieldFrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1001f03)&^RegisterTcsrFieldFrMask)
	}
}

type RegisterTcsrFieldBceEnumType bool

const (
	// RegisterTcsrFieldBceEnumBce_0 Transmit bit clock is disabled.
	RegisterTcsrFieldBceEnumBce_0 RegisterTcsrFieldBceEnumType = false

	// RegisterTcsrFieldBceEnumBce_1 Transmit bit clock is enabled.
	RegisterTcsrFieldBceEnumBce_1 RegisterTcsrFieldBceEnumType = true

	RegisterTcsrFieldBceShift = 28
	RegisterTcsrFieldBceMask  = 0x10000000
)

// GetBce Bit Clock Enable
func (r *RegisterTcsrType) GetBce() RegisterTcsrFieldBceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldBceMask) != 0
}

// SetBce Bit Clock Enable
func (r *RegisterTcsrType) SetBce(value RegisterTcsrFieldBceEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe3001f03)|RegisterTcsrFieldBceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe3001f03)&^RegisterTcsrFieldBceMask)
	}
}

type RegisterTcsrFieldDbgeEnumType bool

const (
	// RegisterTcsrFieldDbgeEnumDbge_0 Transmitter is disabled in Debug mode, after completing the current frame.
	RegisterTcsrFieldDbgeEnumDbge_0 RegisterTcsrFieldDbgeEnumType = false

	// RegisterTcsrFieldDbgeEnumDbge_1 Transmitter is enabled in Debug mode.
	RegisterTcsrFieldDbgeEnumDbge_1 RegisterTcsrFieldDbgeEnumType = true

	RegisterTcsrFieldDbgeShift = 29
	RegisterTcsrFieldDbgeMask  = 0x20000000
)

// GetDbge Debug Enable
func (r *RegisterTcsrType) GetDbge() RegisterTcsrFieldDbgeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldDbgeMask) != 0
}

// SetDbge Debug Enable
func (r *RegisterTcsrType) SetDbge(value RegisterTcsrFieldDbgeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xd3001f03)|RegisterTcsrFieldDbgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xd3001f03)&^RegisterTcsrFieldDbgeMask)
	}
}

type RegisterTcsrFieldStopeEnumType bool

const (
	// RegisterTcsrFieldStopeEnumStope_0 Transmitter disabled in Stop mode.
	RegisterTcsrFieldStopeEnumStope_0 RegisterTcsrFieldStopeEnumType = false

	// RegisterTcsrFieldStopeEnumStope_1 Transmitter enabled in Stop mode.
	RegisterTcsrFieldStopeEnumStope_1 RegisterTcsrFieldStopeEnumType = true

	RegisterTcsrFieldStopeShift = 30
	RegisterTcsrFieldStopeMask  = 0x40000000
)

// GetStope Stop Enable
func (r *RegisterTcsrType) GetStope() RegisterTcsrFieldStopeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldStopeMask) != 0
}

// SetStope Stop Enable
func (r *RegisterTcsrType) SetStope(value RegisterTcsrFieldStopeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3001f03)|RegisterTcsrFieldStopeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3001f03)&^RegisterTcsrFieldStopeMask)
	}
}

type RegisterTcsrFieldTeEnumType bool

const (
	// RegisterTcsrFieldTeEnumTe_0 Transmitter is disabled.
	RegisterTcsrFieldTeEnumTe_0 RegisterTcsrFieldTeEnumType = false

	// RegisterTcsrFieldTeEnumTe_1 Transmitter is enabled, or transmitter has been disabled and has not yet reached end of frame.
	RegisterTcsrFieldTeEnumTe_1 RegisterTcsrFieldTeEnumType = true

	RegisterTcsrFieldTeShift = 31
	RegisterTcsrFieldTeMask  = 0x80000000
)

// GetTe Transmitter Enable
func (r *RegisterTcsrType) GetTe() RegisterTcsrFieldTeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsrFieldTeMask) != 0
}

// SetTe Transmitter Enable
func (r *RegisterTcsrType) SetTe(value RegisterTcsrFieldTeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73001f03)|RegisterTcsrFieldTeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73001f03)&^RegisterTcsrFieldTeMask)
	}
}

// RegisterTcr1Type SAI Transmit Configuration 1 Register
type RegisterTcr1Type uint32

func (r *RegisterTcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTcr1FieldTfwShift = 0
	RegisterTcr1FieldTfwMask  = 0x1f
)

// GetTfw Transmit FIFO Watermark
func (r *RegisterTcr1Type) GetTfw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr1FieldTfwMask) >> RegisterTcr1FieldTfwShift)
}

// SetTfw Transmit FIFO Watermark
func (r *RegisterTcr1Type) SetTfw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr1FieldTfwMask)|(uint32(value)<<RegisterTcr1FieldTfwShift))
}

// RegisterTcr2Type SAI Transmit Configuration 2 Register
type RegisterTcr2Type uint32

func (r *RegisterTcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTcr2FieldDivShift = 0
	RegisterTcr2FieldDivMask  = 0xff
)

// GetDiv Bit Clock Divide
func (r *RegisterTcr2Type) GetDiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr2FieldDivMask) >> RegisterTcr2FieldDivShift)
}

// SetDiv Bit Clock Divide
func (r *RegisterTcr2Type) SetDiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr2FieldDivMask)|(uint32(value)<<RegisterTcr2FieldDivShift))
}

type RegisterTcr2FieldBcdEnumType bool

const (
	// RegisterTcr2FieldBcdEnumBcd_0 Bit clock is generated externally in Slave mode.
	RegisterTcr2FieldBcdEnumBcd_0 RegisterTcr2FieldBcdEnumType = false

	// RegisterTcr2FieldBcdEnumBcd_1 Bit clock is generated internally in Master mode.
	RegisterTcr2FieldBcdEnumBcd_1 RegisterTcr2FieldBcdEnumType = true

	RegisterTcr2FieldBcdShift = 24
	RegisterTcr2FieldBcdMask  = 0x1000000
)

// GetBcd Bit Clock Direction
func (r *RegisterTcr2Type) GetBcd() RegisterTcr2FieldBcdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr2FieldBcdMask) != 0
}

// SetBcd Bit Clock Direction
func (r *RegisterTcr2Type) SetBcd(value RegisterTcr2FieldBcdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr2FieldBcdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr2FieldBcdMask)
	}
}

type RegisterTcr2FieldBcpEnumType bool

const (
	// RegisterTcr2FieldBcpEnumBcp_0 Bit clock is active high with drive outputs on rising edge and sample inputs on falling edge.
	RegisterTcr2FieldBcpEnumBcp_0 RegisterTcr2FieldBcpEnumType = false

	// RegisterTcr2FieldBcpEnumBcp_1 Bit clock is active low with drive outputs on falling edge and sample inputs on rising edge.
	RegisterTcr2FieldBcpEnumBcp_1 RegisterTcr2FieldBcpEnumType = true

	RegisterTcr2FieldBcpShift = 25
	RegisterTcr2FieldBcpMask  = 0x2000000
)

// GetBcp Bit Clock Polarity
func (r *RegisterTcr2Type) GetBcp() RegisterTcr2FieldBcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr2FieldBcpMask) != 0
}

// SetBcp Bit Clock Polarity
func (r *RegisterTcr2Type) SetBcp(value RegisterTcr2FieldBcpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr2FieldBcpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr2FieldBcpMask)
	}
}

type RegisterTcr2FieldMselEnumType uint8

const (
	// RegisterTcr2FieldMselEnumMsel_0 Bus Clock selected.
	RegisterTcr2FieldMselEnumMsel_0 RegisterTcr2FieldMselEnumType = 0x0

	// RegisterTcr2FieldMselEnumMsel_1 Master Clock (MCLK) 1 option selected.
	RegisterTcr2FieldMselEnumMsel_1 RegisterTcr2FieldMselEnumType = 0x1

	// RegisterTcr2FieldMselEnumMsel_2 Master Clock (MCLK) 2 option selected.
	RegisterTcr2FieldMselEnumMsel_2 RegisterTcr2FieldMselEnumType = 0x2

	// RegisterTcr2FieldMselEnumMsel_3 Master Clock (MCLK) 3 option selected.
	RegisterTcr2FieldMselEnumMsel_3 RegisterTcr2FieldMselEnumType = 0x3

	RegisterTcr2FieldMselShift = 26
	RegisterTcr2FieldMselMask  = 0xc000000
)

// GetMsel MCLK Select
func (r *RegisterTcr2Type) GetMsel() RegisterTcr2FieldMselEnumType {
	return RegisterTcr2FieldMselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcr2FieldMselMask) >> RegisterTcr2FieldMselShift)
}

// SetMsel MCLK Select
func (r *RegisterTcr2Type) SetMsel(value RegisterTcr2FieldMselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr2FieldMselMask)|(uint32(value)<<RegisterTcr2FieldMselShift))
}

type RegisterTcr2FieldBciEnumType bool

const (
	// RegisterTcr2FieldBciEnumBci_0 No effect.
	RegisterTcr2FieldBciEnumBci_0 RegisterTcr2FieldBciEnumType = false

	// RegisterTcr2FieldBciEnumBci_1 Internal logic is clocked as if bit clock was externally generated.
	RegisterTcr2FieldBciEnumBci_1 RegisterTcr2FieldBciEnumType = true

	RegisterTcr2FieldBciShift = 28
	RegisterTcr2FieldBciMask  = 0x10000000
)

// GetBci Bit Clock Input
func (r *RegisterTcr2Type) GetBci() RegisterTcr2FieldBciEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr2FieldBciMask) != 0
}

// SetBci Bit Clock Input
func (r *RegisterTcr2Type) SetBci(value RegisterTcr2FieldBciEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr2FieldBciMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr2FieldBciMask)
	}
}

type RegisterTcr2FieldBcsEnumType bool

const (
	// RegisterTcr2FieldBcsEnumBcs_0 Use the normal bit clock source.
	RegisterTcr2FieldBcsEnumBcs_0 RegisterTcr2FieldBcsEnumType = false

	// RegisterTcr2FieldBcsEnumBcs_1 Swap the bit clock source.
	RegisterTcr2FieldBcsEnumBcs_1 RegisterTcr2FieldBcsEnumType = true

	RegisterTcr2FieldBcsShift = 29
	RegisterTcr2FieldBcsMask  = 0x20000000
)

// GetBcs Bit Clock Swap
func (r *RegisterTcr2Type) GetBcs() RegisterTcr2FieldBcsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr2FieldBcsMask) != 0
}

// SetBcs Bit Clock Swap
func (r *RegisterTcr2Type) SetBcs(value RegisterTcr2FieldBcsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr2FieldBcsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr2FieldBcsMask)
	}
}

type RegisterTcr2FieldSyncEnumType uint8

const (
	// RegisterTcr2FieldSyncEnumSync_0 Asynchronous mode.
	RegisterTcr2FieldSyncEnumSync_0 RegisterTcr2FieldSyncEnumType = 0x0

	// RegisterTcr2FieldSyncEnumSync_1 Synchronous with receiver.
	RegisterTcr2FieldSyncEnumSync_1 RegisterTcr2FieldSyncEnumType = 0x1

	RegisterTcr2FieldSyncShift = 30
	RegisterTcr2FieldSyncMask  = 0xc0000000
)

// GetSync Synchronous Mode
func (r *RegisterTcr2Type) GetSync() RegisterTcr2FieldSyncEnumType {
	return RegisterTcr2FieldSyncEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcr2FieldSyncMask) >> RegisterTcr2FieldSyncShift)
}

// SetSync Synchronous Mode
func (r *RegisterTcr2Type) SetSync(value RegisterTcr2FieldSyncEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr2FieldSyncMask)|(uint32(value)<<RegisterTcr2FieldSyncShift))
}

// RegisterTcr3Type SAI Transmit Configuration 3 Register
type RegisterTcr3Type uint32

func (r *RegisterTcr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTcr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTcr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTcr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTcr3FieldWdflShift = 0
	RegisterTcr3FieldWdflMask  = 0x1f
)

// GetWdfl Word Flag Configuration
func (r *RegisterTcr3Type) GetWdfl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr3FieldWdflMask) >> RegisterTcr3FieldWdflShift)
}

// SetWdfl Word Flag Configuration
func (r *RegisterTcr3Type) SetWdfl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr3FieldWdflMask)|(uint32(value)<<RegisterTcr3FieldWdflShift))
}

const (
	RegisterTcr3FieldTceShift = 16
	RegisterTcr3FieldTceMask  = 0xf0000
)

// GetTce Transmit Channel Enable
func (r *RegisterTcr3Type) GetTce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr3FieldTceMask) >> RegisterTcr3FieldTceShift)
}

// SetTce Transmit Channel Enable
func (r *RegisterTcr3Type) SetTce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr3FieldTceMask)|(uint32(value)<<RegisterTcr3FieldTceShift))
}

const (
	RegisterTcr3FieldCfrShift = 24
	RegisterTcr3FieldCfrMask  = 0xf000000
)

// GetCfr Channel FIFO Reset
func (r *RegisterTcr3Type) GetCfr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr3FieldCfrMask) >> RegisterTcr3FieldCfrShift)
}

// SetCfr Channel FIFO Reset
func (r *RegisterTcr3Type) SetCfr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr3FieldCfrMask)|(uint32(value)<<RegisterTcr3FieldCfrShift))
}

// RegisterTcr4Type SAI Transmit Configuration 4 Register
type RegisterTcr4Type uint32

func (r *RegisterTcr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTcr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTcr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTcr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTcr4FieldFsdEnumType bool

const (
	// RegisterTcr4FieldFsdEnumFsd_0 Frame sync is generated externally in Slave mode.
	RegisterTcr4FieldFsdEnumFsd_0 RegisterTcr4FieldFsdEnumType = false

	// RegisterTcr4FieldFsdEnumFsd_1 Frame sync is generated internally in Master mode.
	RegisterTcr4FieldFsdEnumFsd_1 RegisterTcr4FieldFsdEnumType = true

	RegisterTcr4FieldFsdShift = 0
	RegisterTcr4FieldFsdMask  = 0x1
)

// GetFsd Frame Sync Direction
func (r *RegisterTcr4Type) GetFsd() RegisterTcr4FieldFsdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldFsdMask) != 0
}

// SetFsd Frame Sync Direction
func (r *RegisterTcr4Type) SetFsd(value RegisterTcr4FieldFsdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr4FieldFsdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldFsdMask)
	}
}

type RegisterTcr4FieldFspEnumType bool

const (
	// RegisterTcr4FieldFspEnumFsp_0 Frame sync is active high.
	RegisterTcr4FieldFspEnumFsp_0 RegisterTcr4FieldFspEnumType = false

	// RegisterTcr4FieldFspEnumFsp_1 Frame sync is active low.
	RegisterTcr4FieldFspEnumFsp_1 RegisterTcr4FieldFspEnumType = true

	RegisterTcr4FieldFspShift = 1
	RegisterTcr4FieldFspMask  = 0x2
)

// GetFsp Frame Sync Polarity
func (r *RegisterTcr4Type) GetFsp() RegisterTcr4FieldFspEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldFspMask) != 0
}

// SetFsp Frame Sync Polarity
func (r *RegisterTcr4Type) SetFsp(value RegisterTcr4FieldFspEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr4FieldFspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldFspMask)
	}
}

type RegisterTcr4FieldOndemEnumType bool

const (
	// RegisterTcr4FieldOndemEnumOndem_0 Internal frame sync is generated continuously.
	RegisterTcr4FieldOndemEnumOndem_0 RegisterTcr4FieldOndemEnumType = false

	// RegisterTcr4FieldOndemEnumOndem_1 Internal frame sync is generated when the FIFO warning flag is clear.
	RegisterTcr4FieldOndemEnumOndem_1 RegisterTcr4FieldOndemEnumType = true

	RegisterTcr4FieldOndemShift = 2
	RegisterTcr4FieldOndemMask  = 0x4
)

// GetOndem On Demand Mode
func (r *RegisterTcr4Type) GetOndem() RegisterTcr4FieldOndemEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldOndemMask) != 0
}

// SetOndem On Demand Mode
func (r *RegisterTcr4Type) SetOndem(value RegisterTcr4FieldOndemEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr4FieldOndemMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldOndemMask)
	}
}

type RegisterTcr4FieldFseEnumType bool

const (
	// RegisterTcr4FieldFseEnumFse_0 Frame sync asserts with the first bit of the frame.
	RegisterTcr4FieldFseEnumFse_0 RegisterTcr4FieldFseEnumType = false

	// RegisterTcr4FieldFseEnumFse_1 Frame sync asserts one bit before the first bit of the frame.
	RegisterTcr4FieldFseEnumFse_1 RegisterTcr4FieldFseEnumType = true

	RegisterTcr4FieldFseShift = 3
	RegisterTcr4FieldFseMask  = 0x8
)

// GetFse Frame Sync Early
func (r *RegisterTcr4Type) GetFse() RegisterTcr4FieldFseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldFseMask) != 0
}

// SetFse Frame Sync Early
func (r *RegisterTcr4Type) SetFse(value RegisterTcr4FieldFseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr4FieldFseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldFseMask)
	}
}

type RegisterTcr4FieldMfEnumType bool

const (
	// RegisterTcr4FieldMfEnumMf_0 LSB is transmitted first.
	RegisterTcr4FieldMfEnumMf_0 RegisterTcr4FieldMfEnumType = false

	// RegisterTcr4FieldMfEnumMf_1 MSB is transmitted first.
	RegisterTcr4FieldMfEnumMf_1 RegisterTcr4FieldMfEnumType = true

	RegisterTcr4FieldMfShift = 4
	RegisterTcr4FieldMfMask  = 0x10
)

// GetMf MSB First
func (r *RegisterTcr4Type) GetMf() RegisterTcr4FieldMfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldMfMask) != 0
}

// SetMf MSB First
func (r *RegisterTcr4Type) SetMf(value RegisterTcr4FieldMfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr4FieldMfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldMfMask)
	}
}

type RegisterTcr4FieldChmodEnumType bool

const (
	// RegisterTcr4FieldChmodEnumChmod_0 TDM mode, transmit data pins are tri-stated when slots are masked or channels are disabled.
	RegisterTcr4FieldChmodEnumChmod_0 RegisterTcr4FieldChmodEnumType = false

	// RegisterTcr4FieldChmodEnumChmod_1 Output mode, transmit data pins are never tri-stated and will output zero when slots are masked or channels are disabled.
	RegisterTcr4FieldChmodEnumChmod_1 RegisterTcr4FieldChmodEnumType = true

	RegisterTcr4FieldChmodShift = 5
	RegisterTcr4FieldChmodMask  = 0x20
)

// GetChmod Channel Mode
func (r *RegisterTcr4Type) GetChmod() RegisterTcr4FieldChmodEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldChmodMask) != 0
}

// SetChmod Channel Mode
func (r *RegisterTcr4Type) SetChmod(value RegisterTcr4FieldChmodEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr4FieldChmodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldChmodMask)
	}
}

const (
	RegisterTcr4FieldSywdShift = 8
	RegisterTcr4FieldSywdMask  = 0x1f00
)

// GetSywd Sync Width
func (r *RegisterTcr4Type) GetSywd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldSywdMask) >> RegisterTcr4FieldSywdShift)
}

// SetSywd Sync Width
func (r *RegisterTcr4Type) SetSywd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldSywdMask)|(uint32(value)<<RegisterTcr4FieldSywdShift))
}

const (
	RegisterTcr4FieldFrszShift = 16
	RegisterTcr4FieldFrszMask  = 0x1f0000
)

// GetFrsz Frame size
func (r *RegisterTcr4Type) GetFrsz() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldFrszMask) >> RegisterTcr4FieldFrszShift)
}

// SetFrsz Frame size
func (r *RegisterTcr4Type) SetFrsz(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldFrszMask)|(uint32(value)<<RegisterTcr4FieldFrszShift))
}

type RegisterTcr4FieldFpackEnumType uint8

const (
	// RegisterTcr4FieldFpackEnumFpack_0 FIFO packing is disabled
	RegisterTcr4FieldFpackEnumFpack_0 RegisterTcr4FieldFpackEnumType = 0x0

	// RegisterTcr4FieldFpackEnumFpack_2 8-bit FIFO packing is enabled
	RegisterTcr4FieldFpackEnumFpack_2 RegisterTcr4FieldFpackEnumType = 0x2

	// RegisterTcr4FieldFpackEnumFpack_3 16-bit FIFO packing is enabled
	RegisterTcr4FieldFpackEnumFpack_3 RegisterTcr4FieldFpackEnumType = 0x3

	RegisterTcr4FieldFpackShift = 24
	RegisterTcr4FieldFpackMask  = 0x3000000
)

// GetFpack FIFO Packing Mode
func (r *RegisterTcr4Type) GetFpack() RegisterTcr4FieldFpackEnumType {
	return RegisterTcr4FieldFpackEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldFpackMask) >> RegisterTcr4FieldFpackShift)
}

// SetFpack FIFO Packing Mode
func (r *RegisterTcr4Type) SetFpack(value RegisterTcr4FieldFpackEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldFpackMask)|(uint32(value)<<RegisterTcr4FieldFpackShift))
}

type RegisterTcr4FieldFcombEnumType uint8

const (
	// RegisterTcr4FieldFcombEnumFcomb_0 FIFO combine mode disabled.
	RegisterTcr4FieldFcombEnumFcomb_0 RegisterTcr4FieldFcombEnumType = 0x0

	// RegisterTcr4FieldFcombEnumFcomb_1 FIFO combine mode enabled on FIFO reads (from transmit shift registers).
	RegisterTcr4FieldFcombEnumFcomb_1 RegisterTcr4FieldFcombEnumType = 0x1

	// RegisterTcr4FieldFcombEnumFcomb_2 FIFO combine mode enabled on FIFO writes (by software).
	RegisterTcr4FieldFcombEnumFcomb_2 RegisterTcr4FieldFcombEnumType = 0x2

	// RegisterTcr4FieldFcombEnumFcomb_3 FIFO combine mode enabled on FIFO reads (from transmit shift registers) and writes (by software).
	RegisterTcr4FieldFcombEnumFcomb_3 RegisterTcr4FieldFcombEnumType = 0x3

	RegisterTcr4FieldFcombShift = 26
	RegisterTcr4FieldFcombMask  = 0xc000000
)

// GetFcomb FIFO Combine Mode
func (r *RegisterTcr4Type) GetFcomb() RegisterTcr4FieldFcombEnumType {
	return RegisterTcr4FieldFcombEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldFcombMask) >> RegisterTcr4FieldFcombShift)
}

// SetFcomb FIFO Combine Mode
func (r *RegisterTcr4Type) SetFcomb(value RegisterTcr4FieldFcombEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldFcombMask)|(uint32(value)<<RegisterTcr4FieldFcombShift))
}

type RegisterTcr4FieldFcontEnumType bool

const (
	// RegisterTcr4FieldFcontEnumFcont_0 On FIFO error, the SAI will continue from the start of the next frame after the FIFO error flag has been cleared.
	RegisterTcr4FieldFcontEnumFcont_0 RegisterTcr4FieldFcontEnumType = false

	// RegisterTcr4FieldFcontEnumFcont_1 On FIFO error, the SAI will continue from the same word that caused the FIFO error to set after the FIFO warning flag has been cleared.
	RegisterTcr4FieldFcontEnumFcont_1 RegisterTcr4FieldFcontEnumType = true

	RegisterTcr4FieldFcontShift = 28
	RegisterTcr4FieldFcontMask  = 0x10000000
)

// GetFcont FIFO Continue on Error
func (r *RegisterTcr4Type) GetFcont() RegisterTcr4FieldFcontEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcr4FieldFcontMask) != 0
}

// SetFcont FIFO Continue on Error
func (r *RegisterTcr4Type) SetFcont(value RegisterTcr4FieldFcontEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcr4FieldFcontMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcr4FieldFcontMask)
	}
}

// RegisterTcr5Type SAI Transmit Configuration 5 Register
type RegisterTcr5Type uint32

func (r *RegisterTcr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTcr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTcr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTcr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTcr5FieldFbtShift = 8
	RegisterTcr5FieldFbtMask  = 0x1f00
)

// GetFbt First Bit Shifted
func (r *RegisterTcr5Type) GetFbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr5FieldFbtMask) >> RegisterTcr5FieldFbtShift)
}

// SetFbt First Bit Shifted
func (r *RegisterTcr5Type) SetFbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr5FieldFbtMask)|(uint32(value)<<RegisterTcr5FieldFbtShift))
}

const (
	RegisterTcr5FieldW0wShift = 16
	RegisterTcr5FieldW0wMask  = 0x1f0000
)

// GetW0w Word 0 Width
func (r *RegisterTcr5Type) GetW0w() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr5FieldW0wMask) >> RegisterTcr5FieldW0wShift)
}

// SetW0w Word 0 Width
func (r *RegisterTcr5Type) SetW0w(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr5FieldW0wMask)|(uint32(value)<<RegisterTcr5FieldW0wShift))
}

const (
	RegisterTcr5FieldWnwShift = 24
	RegisterTcr5FieldWnwMask  = 0x1f000000
)

// GetWnw Word N Width
func (r *RegisterTcr5Type) GetWnw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTcr5FieldWnwMask) >> RegisterTcr5FieldWnwShift)
}

// SetWnw Word N Width
func (r *RegisterTcr5Type) SetWnw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcr5FieldWnwMask)|(uint32(value)<<RegisterTcr5FieldWnwShift))
}

// RegisterTdrType SAI Transmit Data Register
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
	RegisterTdrFieldTdrShift = 0
	RegisterTdrFieldTdrMask  = 0xffffffff
)

// GetTdr Transmit Data Register
func (r *RegisterTdrType) GetTdr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTdrFieldTdrMask) >> RegisterTdrFieldTdrShift)
}

// SetTdr Transmit Data Register
func (r *RegisterTdrType) SetTdr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTdrFieldTdrMask)|(uint32(value)<<RegisterTdrFieldTdrShift))
}

// RegisterTfrType SAI Transmit FIFO Register
type RegisterTfrType uint32

func (r *RegisterTfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTfrFieldRfpShift = 0
	RegisterTfrFieldRfpMask  = 0x3f
)

// GetRfp Read FIFO Pointer
func (r *RegisterTfrType) GetRfp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTfrFieldRfpMask) >> RegisterTfrFieldRfpShift)
}

const (
	RegisterTfrFieldWfpShift = 16
	RegisterTfrFieldWfpMask  = 0x3f0000
)

// GetWfp Write FIFO Pointer
func (r *RegisterTfrType) GetWfp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTfrFieldWfpMask) >> RegisterTfrFieldWfpShift)
}

type RegisterTfrFieldWcpEnumType bool

const (
	// RegisterTfrFieldWcpEnumWcp_0 No effect.
	RegisterTfrFieldWcpEnumWcp_0 RegisterTfrFieldWcpEnumType = false

	// RegisterTfrFieldWcpEnumWcp_1 FIFO combine is enabled for FIFO writes and this FIFO will be written on the next FIFO write.
	RegisterTfrFieldWcpEnumWcp_1 RegisterTfrFieldWcpEnumType = true

	RegisterTfrFieldWcpShift = 31
	RegisterTfrFieldWcpMask  = 0x80000000
)

// GetWcp Write Channel Pointer
func (r *RegisterTfrType) GetWcp() RegisterTfrFieldWcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTfrFieldWcpMask) != 0
}

// RegisterTmrType SAI Transmit Mask Register
type RegisterTmrType uint32

func (r *RegisterTmrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTmrFieldTwmEnumType uint32

const (
	// RegisterTmrFieldTwmEnumTwm_0 Word N is enabled.
	RegisterTmrFieldTwmEnumTwm_0 RegisterTmrFieldTwmEnumType = 0x0

	// RegisterTmrFieldTwmEnumTwm_1 Word N is masked. The transmit data pins are tri-stated or drive zero when masked.
	RegisterTmrFieldTwmEnumTwm_1 RegisterTmrFieldTwmEnumType = 0x1

	RegisterTmrFieldTwmShift = 0
	RegisterTmrFieldTwmMask  = 0xffffffff
)

// GetTwm Transmit Word Mask
func (r *RegisterTmrType) GetTwm() RegisterTmrFieldTwmEnumType {
	return RegisterTmrFieldTwmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTmrFieldTwmMask) >> RegisterTmrFieldTwmShift)
}

// SetTwm Transmit Word Mask
func (r *RegisterTmrType) SetTwm(value RegisterTmrFieldTwmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTmrFieldTwmMask)|(uint32(value)<<RegisterTmrFieldTwmShift))
}

// RegisterRcsrType SAI Receive Control Register
type RegisterRcsrType uint32

func (r *RegisterRcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterRcsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterRcsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)&^mask)
}

func (r *RegisterRcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRcsrFieldFrdeEnumType bool

const (
	// RegisterRcsrFieldFrdeEnumFrde_0 Disables the DMA request.
	RegisterRcsrFieldFrdeEnumFrde_0 RegisterRcsrFieldFrdeEnumType = false

	// RegisterRcsrFieldFrdeEnumFrde_1 Enables the DMA request.
	RegisterRcsrFieldFrdeEnumFrde_1 RegisterRcsrFieldFrdeEnumType = true

	RegisterRcsrFieldFrdeShift = 0
	RegisterRcsrFieldFrdeMask  = 0x1
)

// GetFrde FIFO Request DMA Enable
func (r *RegisterRcsrType) GetFrde() RegisterRcsrFieldFrdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldFrdeMask) != 0
}

// SetFrde FIFO Request DMA Enable
func (r *RegisterRcsrType) SetFrde(value RegisterRcsrFieldFrdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f02)|RegisterRcsrFieldFrdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f02)&^RegisterRcsrFieldFrdeMask)
	}
}

type RegisterRcsrFieldFwdeEnumType bool

const (
	// RegisterRcsrFieldFwdeEnumFwde_0 Disables the DMA request.
	RegisterRcsrFieldFwdeEnumFwde_0 RegisterRcsrFieldFwdeEnumType = false

	// RegisterRcsrFieldFwdeEnumFwde_1 Enables the DMA request.
	RegisterRcsrFieldFwdeEnumFwde_1 RegisterRcsrFieldFwdeEnumType = true

	RegisterRcsrFieldFwdeShift = 1
	RegisterRcsrFieldFwdeMask  = 0x2
)

// GetFwde FIFO Warning DMA Enable
func (r *RegisterRcsrType) GetFwde() RegisterRcsrFieldFwdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldFwdeMask) != 0
}

// SetFwde FIFO Warning DMA Enable
func (r *RegisterRcsrType) SetFwde(value RegisterRcsrFieldFwdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f01)|RegisterRcsrFieldFwdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f01)&^RegisterRcsrFieldFwdeMask)
	}
}

type RegisterRcsrFieldFrieEnumType bool

const (
	// RegisterRcsrFieldFrieEnumFrie_0 Disables the interrupt.
	RegisterRcsrFieldFrieEnumFrie_0 RegisterRcsrFieldFrieEnumType = false

	// RegisterRcsrFieldFrieEnumFrie_1 Enables the interrupt.
	RegisterRcsrFieldFrieEnumFrie_1 RegisterRcsrFieldFrieEnumType = true

	RegisterRcsrFieldFrieShift = 8
	RegisterRcsrFieldFrieMask  = 0x100
)

// GetFrie FIFO Request Interrupt Enable
func (r *RegisterRcsrType) GetFrie() RegisterRcsrFieldFrieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldFrieMask) != 0
}

// SetFrie FIFO Request Interrupt Enable
func (r *RegisterRcsrType) SetFrie(value RegisterRcsrFieldFrieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001e03)|RegisterRcsrFieldFrieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001e03)&^RegisterRcsrFieldFrieMask)
	}
}

type RegisterRcsrFieldFwieEnumType bool

const (
	// RegisterRcsrFieldFwieEnumFwie_0 Disables the interrupt.
	RegisterRcsrFieldFwieEnumFwie_0 RegisterRcsrFieldFwieEnumType = false

	// RegisterRcsrFieldFwieEnumFwie_1 Enables the interrupt.
	RegisterRcsrFieldFwieEnumFwie_1 RegisterRcsrFieldFwieEnumType = true

	RegisterRcsrFieldFwieShift = 9
	RegisterRcsrFieldFwieMask  = 0x200
)

// GetFwie FIFO Warning Interrupt Enable
func (r *RegisterRcsrType) GetFwie() RegisterRcsrFieldFwieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldFwieMask) != 0
}

// SetFwie FIFO Warning Interrupt Enable
func (r *RegisterRcsrType) SetFwie(value RegisterRcsrFieldFwieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001d03)|RegisterRcsrFieldFwieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001d03)&^RegisterRcsrFieldFwieMask)
	}
}

type RegisterRcsrFieldFeieEnumType bool

const (
	// RegisterRcsrFieldFeieEnumFeie_0 Disables the interrupt.
	RegisterRcsrFieldFeieEnumFeie_0 RegisterRcsrFieldFeieEnumType = false

	// RegisterRcsrFieldFeieEnumFeie_1 Enables the interrupt.
	RegisterRcsrFieldFeieEnumFeie_1 RegisterRcsrFieldFeieEnumType = true

	RegisterRcsrFieldFeieShift = 10
	RegisterRcsrFieldFeieMask  = 0x400
)

// GetFeie FIFO Error Interrupt Enable
func (r *RegisterRcsrType) GetFeie() RegisterRcsrFieldFeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldFeieMask) != 0
}

// SetFeie FIFO Error Interrupt Enable
func (r *RegisterRcsrType) SetFeie(value RegisterRcsrFieldFeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001b03)|RegisterRcsrFieldFeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001b03)&^RegisterRcsrFieldFeieMask)
	}
}

type RegisterRcsrFieldSeieEnumType bool

const (
	// RegisterRcsrFieldSeieEnumSeie_0 Disables interrupt.
	RegisterRcsrFieldSeieEnumSeie_0 RegisterRcsrFieldSeieEnumType = false

	// RegisterRcsrFieldSeieEnumSeie_1 Enables interrupt.
	RegisterRcsrFieldSeieEnumSeie_1 RegisterRcsrFieldSeieEnumType = true

	RegisterRcsrFieldSeieShift = 11
	RegisterRcsrFieldSeieMask  = 0x800
)

// GetSeie Sync Error Interrupt Enable
func (r *RegisterRcsrType) GetSeie() RegisterRcsrFieldSeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldSeieMask) != 0
}

// SetSeie Sync Error Interrupt Enable
func (r *RegisterRcsrType) SetSeie(value RegisterRcsrFieldSeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001703)|RegisterRcsrFieldSeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001703)&^RegisterRcsrFieldSeieMask)
	}
}

type RegisterRcsrFieldWsieEnumType bool

const (
	// RegisterRcsrFieldWsieEnumWsie_0 Disables interrupt.
	RegisterRcsrFieldWsieEnumWsie_0 RegisterRcsrFieldWsieEnumType = false

	// RegisterRcsrFieldWsieEnumWsie_1 Enables interrupt.
	RegisterRcsrFieldWsieEnumWsie_1 RegisterRcsrFieldWsieEnumType = true

	RegisterRcsrFieldWsieShift = 12
	RegisterRcsrFieldWsieMask  = 0x1000
)

// GetWsie Word Start Interrupt Enable
func (r *RegisterRcsrType) GetWsie() RegisterRcsrFieldWsieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldWsieMask) != 0
}

// SetWsie Word Start Interrupt Enable
func (r *RegisterRcsrType) SetWsie(value RegisterRcsrFieldWsieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3000f03)|RegisterRcsrFieldWsieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3000f03)&^RegisterRcsrFieldWsieMask)
	}
}

type RegisterRcsrFieldFrfEnumType bool

const (
	// RegisterRcsrFieldFrfEnumFrf_0 Receive FIFO watermark not reached.
	RegisterRcsrFieldFrfEnumFrf_0 RegisterRcsrFieldFrfEnumType = false

	// RegisterRcsrFieldFrfEnumFrf_1 Receive FIFO watermark has been reached.
	RegisterRcsrFieldFrfEnumFrf_1 RegisterRcsrFieldFrfEnumType = true

	RegisterRcsrFieldFrfShift = 16
	RegisterRcsrFieldFrfMask  = 0x10000
)

// GetFrf FIFO Request Flag
func (r *RegisterRcsrType) GetFrf() RegisterRcsrFieldFrfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldFrfMask) != 0
}

type RegisterRcsrFieldFwfEnumType bool

const (
	// RegisterRcsrFieldFwfEnumFwf_0 No enabled receive FIFO is full.
	RegisterRcsrFieldFwfEnumFwf_0 RegisterRcsrFieldFwfEnumType = false

	// RegisterRcsrFieldFwfEnumFwf_1 Enabled receive FIFO is full.
	RegisterRcsrFieldFwfEnumFwf_1 RegisterRcsrFieldFwfEnumType = true

	RegisterRcsrFieldFwfShift = 17
	RegisterRcsrFieldFwfMask  = 0x20000
)

// GetFwf FIFO Warning Flag
func (r *RegisterRcsrType) GetFwf() RegisterRcsrFieldFwfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldFwfMask) != 0
}

type RegisterRcsrFieldFefEnumType bool

const (
	// RegisterRcsrFieldFefEnumFef_0 Receive overflow not detected.
	RegisterRcsrFieldFefEnumFef_0 RegisterRcsrFieldFefEnumType = false

	// RegisterRcsrFieldFefEnumFef_1 Receive overflow detected.
	RegisterRcsrFieldFefEnumFef_1 RegisterRcsrFieldFefEnumType = true

	RegisterRcsrFieldFefShift = 18
	RegisterRcsrFieldFefMask  = 0x40000
)

// GetFef FIFO Error Flag
func (r *RegisterRcsrType) GetFef() RegisterRcsrFieldFefEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldFefMask) != 0
}

// ClearFef FIFO Error Flag
//
// ClearFef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterRcsrType) ClearFef() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)|RegisterRcsrFieldFefMask)
}

type RegisterRcsrFieldSefEnumType bool

const (
	// RegisterRcsrFieldSefEnumSef_0 Sync error not detected.
	RegisterRcsrFieldSefEnumSef_0 RegisterRcsrFieldSefEnumType = false

	// RegisterRcsrFieldSefEnumSef_1 Frame sync error detected.
	RegisterRcsrFieldSefEnumSef_1 RegisterRcsrFieldSefEnumType = true

	RegisterRcsrFieldSefShift = 19
	RegisterRcsrFieldSefMask  = 0x80000
)

// GetSef Sync Error Flag
func (r *RegisterRcsrType) GetSef() RegisterRcsrFieldSefEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldSefMask) != 0
}

// ClearSef Sync Error Flag
//
// ClearSef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterRcsrType) ClearSef() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)|RegisterRcsrFieldSefMask)
}

type RegisterRcsrFieldWsfEnumType bool

const (
	// RegisterRcsrFieldWsfEnumWsf_0 Start of word not detected.
	RegisterRcsrFieldWsfEnumWsf_0 RegisterRcsrFieldWsfEnumType = false

	// RegisterRcsrFieldWsfEnumWsf_1 Start of word detected.
	RegisterRcsrFieldWsfEnumWsf_1 RegisterRcsrFieldWsfEnumType = true

	RegisterRcsrFieldWsfShift = 20
	RegisterRcsrFieldWsfMask  = 0x100000
)

// GetWsf Word Start Flag
func (r *RegisterRcsrType) GetWsf() RegisterRcsrFieldWsfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldWsfMask) != 0
}

// ClearWsf Word Start Flag
//
// ClearWsf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterRcsrType) ClearWsf() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf3001f03)|RegisterRcsrFieldWsfMask)
}

type RegisterRcsrFieldSrEnumType bool

const (
	// RegisterRcsrFieldSrEnumSr_0 No effect.
	RegisterRcsrFieldSrEnumSr_0 RegisterRcsrFieldSrEnumType = false

	// RegisterRcsrFieldSrEnumSr_1 Software reset.
	RegisterRcsrFieldSrEnumSr_1 RegisterRcsrFieldSrEnumType = true

	RegisterRcsrFieldSrShift = 24
	RegisterRcsrFieldSrMask  = 0x1000000
)

// GetSr Software Reset
func (r *RegisterRcsrType) GetSr() RegisterRcsrFieldSrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldSrMask) != 0
}

// SetSr Software Reset
func (r *RegisterRcsrType) SetSr(value RegisterRcsrFieldSrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf2001f03)|RegisterRcsrFieldSrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf2001f03)&^RegisterRcsrFieldSrMask)
	}
}

type RegisterRcsrFieldFrEnumType bool

const (
	// RegisterRcsrFieldFrEnumFr_0 No effect.
	RegisterRcsrFieldFrEnumFr_0 RegisterRcsrFieldFrEnumType = false

	// RegisterRcsrFieldFrEnumFr_1 FIFO reset.
	RegisterRcsrFieldFrEnumFr_1 RegisterRcsrFieldFrEnumType = true

	RegisterRcsrFieldFrShift = 25
	RegisterRcsrFieldFrMask  = 0x2000000
)

// GetFr FIFO Reset
func (r *RegisterRcsrType) GetFr() RegisterRcsrFieldFrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldFrMask) != 0
}

// SetFr FIFO Reset
func (r *RegisterRcsrType) SetFr(value RegisterRcsrFieldFrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1001f03)|RegisterRcsrFieldFrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1001f03)&^RegisterRcsrFieldFrMask)
	}
}

type RegisterRcsrFieldBceEnumType bool

const (
	// RegisterRcsrFieldBceEnumBce_0 Receive bit clock is disabled.
	RegisterRcsrFieldBceEnumBce_0 RegisterRcsrFieldBceEnumType = false

	// RegisterRcsrFieldBceEnumBce_1 Receive bit clock is enabled.
	RegisterRcsrFieldBceEnumBce_1 RegisterRcsrFieldBceEnumType = true

	RegisterRcsrFieldBceShift = 28
	RegisterRcsrFieldBceMask  = 0x10000000
)

// GetBce Bit Clock Enable
func (r *RegisterRcsrType) GetBce() RegisterRcsrFieldBceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldBceMask) != 0
}

// SetBce Bit Clock Enable
func (r *RegisterRcsrType) SetBce(value RegisterRcsrFieldBceEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe3001f03)|RegisterRcsrFieldBceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe3001f03)&^RegisterRcsrFieldBceMask)
	}
}

type RegisterRcsrFieldDbgeEnumType bool

const (
	// RegisterRcsrFieldDbgeEnumDbge_0 Receiver is disabled in Debug mode, after completing the current frame.
	RegisterRcsrFieldDbgeEnumDbge_0 RegisterRcsrFieldDbgeEnumType = false

	// RegisterRcsrFieldDbgeEnumDbge_1 Receiver is enabled in Debug mode.
	RegisterRcsrFieldDbgeEnumDbge_1 RegisterRcsrFieldDbgeEnumType = true

	RegisterRcsrFieldDbgeShift = 29
	RegisterRcsrFieldDbgeMask  = 0x20000000
)

// GetDbge Debug Enable
func (r *RegisterRcsrType) GetDbge() RegisterRcsrFieldDbgeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldDbgeMask) != 0
}

// SetDbge Debug Enable
func (r *RegisterRcsrType) SetDbge(value RegisterRcsrFieldDbgeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xd3001f03)|RegisterRcsrFieldDbgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xd3001f03)&^RegisterRcsrFieldDbgeMask)
	}
}

type RegisterRcsrFieldStopeEnumType bool

const (
	// RegisterRcsrFieldStopeEnumStope_0 Receiver disabled in Stop mode.
	RegisterRcsrFieldStopeEnumStope_0 RegisterRcsrFieldStopeEnumType = false

	// RegisterRcsrFieldStopeEnumStope_1 Receiver enabled in Stop mode.
	RegisterRcsrFieldStopeEnumStope_1 RegisterRcsrFieldStopeEnumType = true

	RegisterRcsrFieldStopeShift = 30
	RegisterRcsrFieldStopeMask  = 0x40000000
)

// GetStope Stop Enable
func (r *RegisterRcsrType) GetStope() RegisterRcsrFieldStopeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldStopeMask) != 0
}

// SetStope Stop Enable
func (r *RegisterRcsrType) SetStope(value RegisterRcsrFieldStopeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3001f03)|RegisterRcsrFieldStopeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3001f03)&^RegisterRcsrFieldStopeMask)
	}
}

type RegisterRcsrFieldReEnumType bool

const (
	// RegisterRcsrFieldReEnumRe_0 Receiver is disabled.
	RegisterRcsrFieldReEnumRe_0 RegisterRcsrFieldReEnumType = false

	// RegisterRcsrFieldReEnumRe_1 Receiver is enabled, or receiver has been disabled and has not yet reached end of frame.
	RegisterRcsrFieldReEnumRe_1 RegisterRcsrFieldReEnumType = true

	RegisterRcsrFieldReShift = 31
	RegisterRcsrFieldReMask  = 0x80000000
)

// GetRe Receiver Enable
func (r *RegisterRcsrType) GetRe() RegisterRcsrFieldReEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcsrFieldReMask) != 0
}

// SetRe Receiver Enable
func (r *RegisterRcsrType) SetRe(value RegisterRcsrFieldReEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73001f03)|RegisterRcsrFieldReMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73001f03)&^RegisterRcsrFieldReMask)
	}
}

// RegisterRcr1Type SAI Receive Configuration 1 Register
type RegisterRcr1Type uint32

func (r *RegisterRcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRcr1FieldRfwShift = 0
	RegisterRcr1FieldRfwMask  = 0x1f
)

// GetRfw Receive FIFO Watermark
func (r *RegisterRcr1Type) GetRfw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr1FieldRfwMask) >> RegisterRcr1FieldRfwShift)
}

// SetRfw Receive FIFO Watermark
func (r *RegisterRcr1Type) SetRfw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr1FieldRfwMask)|(uint32(value)<<RegisterRcr1FieldRfwShift))
}

// RegisterRcr2Type SAI Receive Configuration 2 Register
type RegisterRcr2Type uint32

func (r *RegisterRcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRcr2FieldDivShift = 0
	RegisterRcr2FieldDivMask  = 0xff
)

// GetDiv Bit Clock Divide
func (r *RegisterRcr2Type) GetDiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr2FieldDivMask) >> RegisterRcr2FieldDivShift)
}

// SetDiv Bit Clock Divide
func (r *RegisterRcr2Type) SetDiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr2FieldDivMask)|(uint32(value)<<RegisterRcr2FieldDivShift))
}

type RegisterRcr2FieldBcdEnumType bool

const (
	// RegisterRcr2FieldBcdEnumBcd_0 Bit clock is generated externally in Slave mode.
	RegisterRcr2FieldBcdEnumBcd_0 RegisterRcr2FieldBcdEnumType = false

	// RegisterRcr2FieldBcdEnumBcd_1 Bit clock is generated internally in Master mode.
	RegisterRcr2FieldBcdEnumBcd_1 RegisterRcr2FieldBcdEnumType = true

	RegisterRcr2FieldBcdShift = 24
	RegisterRcr2FieldBcdMask  = 0x1000000
)

// GetBcd Bit Clock Direction
func (r *RegisterRcr2Type) GetBcd() RegisterRcr2FieldBcdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr2FieldBcdMask) != 0
}

// SetBcd Bit Clock Direction
func (r *RegisterRcr2Type) SetBcd(value RegisterRcr2FieldBcdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr2FieldBcdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr2FieldBcdMask)
	}
}

type RegisterRcr2FieldBcpEnumType bool

const (
	// RegisterRcr2FieldBcpEnumBcp_0 Bit Clock is active high with drive outputs on rising edge and sample inputs on falling edge.
	RegisterRcr2FieldBcpEnumBcp_0 RegisterRcr2FieldBcpEnumType = false

	// RegisterRcr2FieldBcpEnumBcp_1 Bit Clock is active low with drive outputs on falling edge and sample inputs on rising edge.
	RegisterRcr2FieldBcpEnumBcp_1 RegisterRcr2FieldBcpEnumType = true

	RegisterRcr2FieldBcpShift = 25
	RegisterRcr2FieldBcpMask  = 0x2000000
)

// GetBcp Bit Clock Polarity
func (r *RegisterRcr2Type) GetBcp() RegisterRcr2FieldBcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr2FieldBcpMask) != 0
}

// SetBcp Bit Clock Polarity
func (r *RegisterRcr2Type) SetBcp(value RegisterRcr2FieldBcpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr2FieldBcpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr2FieldBcpMask)
	}
}

type RegisterRcr2FieldMselEnumType uint8

const (
	// RegisterRcr2FieldMselEnumMsel_0 Bus Clock selected.
	RegisterRcr2FieldMselEnumMsel_0 RegisterRcr2FieldMselEnumType = 0x0

	// RegisterRcr2FieldMselEnumMsel_1 Master Clock (MCLK) 1 option selected.
	RegisterRcr2FieldMselEnumMsel_1 RegisterRcr2FieldMselEnumType = 0x1

	// RegisterRcr2FieldMselEnumMsel_2 Master Clock (MCLK) 2 option selected.
	RegisterRcr2FieldMselEnumMsel_2 RegisterRcr2FieldMselEnumType = 0x2

	// RegisterRcr2FieldMselEnumMsel_3 Master Clock (MCLK) 3 option selected.
	RegisterRcr2FieldMselEnumMsel_3 RegisterRcr2FieldMselEnumType = 0x3

	RegisterRcr2FieldMselShift = 26
	RegisterRcr2FieldMselMask  = 0xc000000
)

// GetMsel MCLK Select
func (r *RegisterRcr2Type) GetMsel() RegisterRcr2FieldMselEnumType {
	return RegisterRcr2FieldMselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRcr2FieldMselMask) >> RegisterRcr2FieldMselShift)
}

// SetMsel MCLK Select
func (r *RegisterRcr2Type) SetMsel(value RegisterRcr2FieldMselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr2FieldMselMask)|(uint32(value)<<RegisterRcr2FieldMselShift))
}

type RegisterRcr2FieldBciEnumType bool

const (
	// RegisterRcr2FieldBciEnumBci_0 No effect.
	RegisterRcr2FieldBciEnumBci_0 RegisterRcr2FieldBciEnumType = false

	// RegisterRcr2FieldBciEnumBci_1 Internal logic is clocked as if bit clock was externally generated.
	RegisterRcr2FieldBciEnumBci_1 RegisterRcr2FieldBciEnumType = true

	RegisterRcr2FieldBciShift = 28
	RegisterRcr2FieldBciMask  = 0x10000000
)

// GetBci Bit Clock Input
func (r *RegisterRcr2Type) GetBci() RegisterRcr2FieldBciEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr2FieldBciMask) != 0
}

// SetBci Bit Clock Input
func (r *RegisterRcr2Type) SetBci(value RegisterRcr2FieldBciEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr2FieldBciMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr2FieldBciMask)
	}
}

type RegisterRcr2FieldBcsEnumType bool

const (
	// RegisterRcr2FieldBcsEnumBcs_0 Use the normal bit clock source.
	RegisterRcr2FieldBcsEnumBcs_0 RegisterRcr2FieldBcsEnumType = false

	// RegisterRcr2FieldBcsEnumBcs_1 Swap the bit clock source.
	RegisterRcr2FieldBcsEnumBcs_1 RegisterRcr2FieldBcsEnumType = true

	RegisterRcr2FieldBcsShift = 29
	RegisterRcr2FieldBcsMask  = 0x20000000
)

// GetBcs Bit Clock Swap
func (r *RegisterRcr2Type) GetBcs() RegisterRcr2FieldBcsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr2FieldBcsMask) != 0
}

// SetBcs Bit Clock Swap
func (r *RegisterRcr2Type) SetBcs(value RegisterRcr2FieldBcsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr2FieldBcsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr2FieldBcsMask)
	}
}

type RegisterRcr2FieldSyncEnumType uint8

const (
	// RegisterRcr2FieldSyncEnumSync_0 Asynchronous mode.
	RegisterRcr2FieldSyncEnumSync_0 RegisterRcr2FieldSyncEnumType = 0x0

	// RegisterRcr2FieldSyncEnumSync_1 Synchronous with transmitter.
	RegisterRcr2FieldSyncEnumSync_1 RegisterRcr2FieldSyncEnumType = 0x1

	RegisterRcr2FieldSyncShift = 30
	RegisterRcr2FieldSyncMask  = 0xc0000000
)

// GetSync Synchronous Mode
func (r *RegisterRcr2Type) GetSync() RegisterRcr2FieldSyncEnumType {
	return RegisterRcr2FieldSyncEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRcr2FieldSyncMask) >> RegisterRcr2FieldSyncShift)
}

// SetSync Synchronous Mode
func (r *RegisterRcr2Type) SetSync(value RegisterRcr2FieldSyncEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr2FieldSyncMask)|(uint32(value)<<RegisterRcr2FieldSyncShift))
}

// RegisterRcr3Type SAI Receive Configuration 3 Register
type RegisterRcr3Type uint32

func (r *RegisterRcr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRcr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRcr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRcr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRcr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRcr3FieldWdflShift = 0
	RegisterRcr3FieldWdflMask  = 0x1f
)

// GetWdfl Word Flag Configuration
func (r *RegisterRcr3Type) GetWdfl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr3FieldWdflMask) >> RegisterRcr3FieldWdflShift)
}

// SetWdfl Word Flag Configuration
func (r *RegisterRcr3Type) SetWdfl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr3FieldWdflMask)|(uint32(value)<<RegisterRcr3FieldWdflShift))
}

const (
	RegisterRcr3FieldRceShift = 16
	RegisterRcr3FieldRceMask  = 0xf0000
)

// GetRce Receive Channel Enable
func (r *RegisterRcr3Type) GetRce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr3FieldRceMask) >> RegisterRcr3FieldRceShift)
}

// SetRce Receive Channel Enable
func (r *RegisterRcr3Type) SetRce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr3FieldRceMask)|(uint32(value)<<RegisterRcr3FieldRceShift))
}

const (
	RegisterRcr3FieldCfrShift = 24
	RegisterRcr3FieldCfrMask  = 0xf000000
)

// GetCfr Channel FIFO Reset
func (r *RegisterRcr3Type) GetCfr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr3FieldCfrMask) >> RegisterRcr3FieldCfrShift)
}

// SetCfr Channel FIFO Reset
func (r *RegisterRcr3Type) SetCfr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr3FieldCfrMask)|(uint32(value)<<RegisterRcr3FieldCfrShift))
}

// RegisterRcr4Type SAI Receive Configuration 4 Register
type RegisterRcr4Type uint32

func (r *RegisterRcr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRcr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRcr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRcr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRcr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRcr4FieldFsdEnumType bool

const (
	// RegisterRcr4FieldFsdEnumFsd_0 Frame Sync is generated externally in Slave mode.
	RegisterRcr4FieldFsdEnumFsd_0 RegisterRcr4FieldFsdEnumType = false

	// RegisterRcr4FieldFsdEnumFsd_1 Frame Sync is generated internally in Master mode.
	RegisterRcr4FieldFsdEnumFsd_1 RegisterRcr4FieldFsdEnumType = true

	RegisterRcr4FieldFsdShift = 0
	RegisterRcr4FieldFsdMask  = 0x1
)

// GetFsd Frame Sync Direction
func (r *RegisterRcr4Type) GetFsd() RegisterRcr4FieldFsdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldFsdMask) != 0
}

// SetFsd Frame Sync Direction
func (r *RegisterRcr4Type) SetFsd(value RegisterRcr4FieldFsdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr4FieldFsdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldFsdMask)
	}
}

type RegisterRcr4FieldFspEnumType bool

const (
	// RegisterRcr4FieldFspEnumFsp_0 Frame sync is active high.
	RegisterRcr4FieldFspEnumFsp_0 RegisterRcr4FieldFspEnumType = false

	// RegisterRcr4FieldFspEnumFsp_1 Frame sync is active low.
	RegisterRcr4FieldFspEnumFsp_1 RegisterRcr4FieldFspEnumType = true

	RegisterRcr4FieldFspShift = 1
	RegisterRcr4FieldFspMask  = 0x2
)

// GetFsp Frame Sync Polarity
func (r *RegisterRcr4Type) GetFsp() RegisterRcr4FieldFspEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldFspMask) != 0
}

// SetFsp Frame Sync Polarity
func (r *RegisterRcr4Type) SetFsp(value RegisterRcr4FieldFspEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr4FieldFspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldFspMask)
	}
}

type RegisterRcr4FieldOndemEnumType bool

const (
	// RegisterRcr4FieldOndemEnumOndem_0 Internal frame sync is generated continuously.
	RegisterRcr4FieldOndemEnumOndem_0 RegisterRcr4FieldOndemEnumType = false

	// RegisterRcr4FieldOndemEnumOndem_1 Internal frame sync is generated when the FIFO warning flag is clear.
	RegisterRcr4FieldOndemEnumOndem_1 RegisterRcr4FieldOndemEnumType = true

	RegisterRcr4FieldOndemShift = 2
	RegisterRcr4FieldOndemMask  = 0x4
)

// GetOndem On Demand Mode
func (r *RegisterRcr4Type) GetOndem() RegisterRcr4FieldOndemEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldOndemMask) != 0
}

// SetOndem On Demand Mode
func (r *RegisterRcr4Type) SetOndem(value RegisterRcr4FieldOndemEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr4FieldOndemMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldOndemMask)
	}
}

type RegisterRcr4FieldFseEnumType bool

const (
	// RegisterRcr4FieldFseEnumFse_0 Frame sync asserts with the first bit of the frame.
	RegisterRcr4FieldFseEnumFse_0 RegisterRcr4FieldFseEnumType = false

	// RegisterRcr4FieldFseEnumFse_1 Frame sync asserts one bit before the first bit of the frame.
	RegisterRcr4FieldFseEnumFse_1 RegisterRcr4FieldFseEnumType = true

	RegisterRcr4FieldFseShift = 3
	RegisterRcr4FieldFseMask  = 0x8
)

// GetFse Frame Sync Early
func (r *RegisterRcr4Type) GetFse() RegisterRcr4FieldFseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldFseMask) != 0
}

// SetFse Frame Sync Early
func (r *RegisterRcr4Type) SetFse(value RegisterRcr4FieldFseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr4FieldFseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldFseMask)
	}
}

type RegisterRcr4FieldMfEnumType bool

const (
	// RegisterRcr4FieldMfEnumMf_0 LSB is received first.
	RegisterRcr4FieldMfEnumMf_0 RegisterRcr4FieldMfEnumType = false

	// RegisterRcr4FieldMfEnumMf_1 MSB is received first.
	RegisterRcr4FieldMfEnumMf_1 RegisterRcr4FieldMfEnumType = true

	RegisterRcr4FieldMfShift = 4
	RegisterRcr4FieldMfMask  = 0x10
)

// GetMf MSB First
func (r *RegisterRcr4Type) GetMf() RegisterRcr4FieldMfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldMfMask) != 0
}

// SetMf MSB First
func (r *RegisterRcr4Type) SetMf(value RegisterRcr4FieldMfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr4FieldMfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldMfMask)
	}
}

const (
	RegisterRcr4FieldSywdShift = 8
	RegisterRcr4FieldSywdMask  = 0x1f00
)

// GetSywd Sync Width
func (r *RegisterRcr4Type) GetSywd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldSywdMask) >> RegisterRcr4FieldSywdShift)
}

// SetSywd Sync Width
func (r *RegisterRcr4Type) SetSywd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldSywdMask)|(uint32(value)<<RegisterRcr4FieldSywdShift))
}

const (
	RegisterRcr4FieldFrszShift = 16
	RegisterRcr4FieldFrszMask  = 0x1f0000
)

// GetFrsz Frame Size
func (r *RegisterRcr4Type) GetFrsz() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldFrszMask) >> RegisterRcr4FieldFrszShift)
}

// SetFrsz Frame Size
func (r *RegisterRcr4Type) SetFrsz(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldFrszMask)|(uint32(value)<<RegisterRcr4FieldFrszShift))
}

type RegisterRcr4FieldFpackEnumType uint8

const (
	// RegisterRcr4FieldFpackEnumFpack_0 FIFO packing is disabled
	RegisterRcr4FieldFpackEnumFpack_0 RegisterRcr4FieldFpackEnumType = 0x0

	// RegisterRcr4FieldFpackEnumFpack_2 8-bit FIFO packing is enabled
	RegisterRcr4FieldFpackEnumFpack_2 RegisterRcr4FieldFpackEnumType = 0x2

	// RegisterRcr4FieldFpackEnumFpack_3 16-bit FIFO packing is enabled
	RegisterRcr4FieldFpackEnumFpack_3 RegisterRcr4FieldFpackEnumType = 0x3

	RegisterRcr4FieldFpackShift = 24
	RegisterRcr4FieldFpackMask  = 0x3000000
)

// GetFpack FIFO Packing Mode
func (r *RegisterRcr4Type) GetFpack() RegisterRcr4FieldFpackEnumType {
	return RegisterRcr4FieldFpackEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldFpackMask) >> RegisterRcr4FieldFpackShift)
}

// SetFpack FIFO Packing Mode
func (r *RegisterRcr4Type) SetFpack(value RegisterRcr4FieldFpackEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldFpackMask)|(uint32(value)<<RegisterRcr4FieldFpackShift))
}

type RegisterRcr4FieldFcombEnumType uint8

const (
	// RegisterRcr4FieldFcombEnumFcomb_0 FIFO combine mode disabled.
	RegisterRcr4FieldFcombEnumFcomb_0 RegisterRcr4FieldFcombEnumType = 0x0

	// RegisterRcr4FieldFcombEnumFcomb_1 FIFO combine mode enabled on FIFO writes (from receive shift registers).
	RegisterRcr4FieldFcombEnumFcomb_1 RegisterRcr4FieldFcombEnumType = 0x1

	// RegisterRcr4FieldFcombEnumFcomb_2 FIFO combine mode enabled on FIFO reads (by software).
	RegisterRcr4FieldFcombEnumFcomb_2 RegisterRcr4FieldFcombEnumType = 0x2

	// RegisterRcr4FieldFcombEnumFcomb_3 FIFO combine mode enabled on FIFO writes (from receive shift registers) and reads (by software).
	RegisterRcr4FieldFcombEnumFcomb_3 RegisterRcr4FieldFcombEnumType = 0x3

	RegisterRcr4FieldFcombShift = 26
	RegisterRcr4FieldFcombMask  = 0xc000000
)

// GetFcomb FIFO Combine Mode
func (r *RegisterRcr4Type) GetFcomb() RegisterRcr4FieldFcombEnumType {
	return RegisterRcr4FieldFcombEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldFcombMask) >> RegisterRcr4FieldFcombShift)
}

// SetFcomb FIFO Combine Mode
func (r *RegisterRcr4Type) SetFcomb(value RegisterRcr4FieldFcombEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldFcombMask)|(uint32(value)<<RegisterRcr4FieldFcombShift))
}

type RegisterRcr4FieldFcontEnumType bool

const (
	// RegisterRcr4FieldFcontEnumFcont_0 On FIFO error, the SAI will continue from the start of the next frame after the FIFO error flag has been cleared.
	RegisterRcr4FieldFcontEnumFcont_0 RegisterRcr4FieldFcontEnumType = false

	// RegisterRcr4FieldFcontEnumFcont_1 On FIFO error, the SAI will continue from the same word that caused the FIFO error to set after the FIFO warning flag has been cleared.
	RegisterRcr4FieldFcontEnumFcont_1 RegisterRcr4FieldFcontEnumType = true

	RegisterRcr4FieldFcontShift = 28
	RegisterRcr4FieldFcontMask  = 0x10000000
)

// GetFcont FIFO Continue on Error
func (r *RegisterRcr4Type) GetFcont() RegisterRcr4FieldFcontEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcr4FieldFcontMask) != 0
}

// SetFcont FIFO Continue on Error
func (r *RegisterRcr4Type) SetFcont(value RegisterRcr4FieldFcontEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcr4FieldFcontMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcr4FieldFcontMask)
	}
}

// RegisterRcr5Type SAI Receive Configuration 5 Register
type RegisterRcr5Type uint32

func (r *RegisterRcr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRcr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRcr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRcr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRcr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRcr5FieldFbtShift = 8
	RegisterRcr5FieldFbtMask  = 0x1f00
)

// GetFbt First Bit Shifted
func (r *RegisterRcr5Type) GetFbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr5FieldFbtMask) >> RegisterRcr5FieldFbtShift)
}

// SetFbt First Bit Shifted
func (r *RegisterRcr5Type) SetFbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr5FieldFbtMask)|(uint32(value)<<RegisterRcr5FieldFbtShift))
}

const (
	RegisterRcr5FieldW0wShift = 16
	RegisterRcr5FieldW0wMask  = 0x1f0000
)

// GetW0w Word 0 Width
func (r *RegisterRcr5Type) GetW0w() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr5FieldW0wMask) >> RegisterRcr5FieldW0wShift)
}

// SetW0w Word 0 Width
func (r *RegisterRcr5Type) SetW0w(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr5FieldW0wMask)|(uint32(value)<<RegisterRcr5FieldW0wShift))
}

const (
	RegisterRcr5FieldWnwShift = 24
	RegisterRcr5FieldWnwMask  = 0x1f000000
)

// GetWnw Word N Width
func (r *RegisterRcr5Type) GetWnw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRcr5FieldWnwMask) >> RegisterRcr5FieldWnwShift)
}

// SetWnw Word N Width
func (r *RegisterRcr5Type) SetWnw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcr5FieldWnwMask)|(uint32(value)<<RegisterRcr5FieldWnwShift))
}

// RegisterRdrType SAI Receive Data Register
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
	RegisterRdrFieldRdrShift = 0
	RegisterRdrFieldRdrMask  = 0xffffffff
)

// GetRdr Receive Data Register
func (r *RegisterRdrType) GetRdr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdrFieldRdrMask) >> RegisterRdrFieldRdrShift)
}

// RegisterRfrType SAI Receive FIFO Register
type RegisterRfrType uint32

func (r *RegisterRfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRfrFieldRfpShift = 0
	RegisterRfrFieldRfpMask  = 0x3f
)

// GetRfp Read FIFO Pointer
func (r *RegisterRfrType) GetRfp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRfrFieldRfpMask) >> RegisterRfrFieldRfpShift)
}

type RegisterRfrFieldRcpEnumType bool

const (
	// RegisterRfrFieldRcpEnumRcp_0 No effect.
	RegisterRfrFieldRcpEnumRcp_0 RegisterRfrFieldRcpEnumType = false

	// RegisterRfrFieldRcpEnumRcp_1 FIFO combine is enabled for FIFO reads and this FIFO will be read on the next FIFO read.
	RegisterRfrFieldRcpEnumRcp_1 RegisterRfrFieldRcpEnumType = true

	RegisterRfrFieldRcpShift = 15
	RegisterRfrFieldRcpMask  = 0x8000
)

// GetRcp Receive Channel Pointer
func (r *RegisterRfrType) GetRcp() RegisterRfrFieldRcpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRfrFieldRcpMask) != 0
}

const (
	RegisterRfrFieldWfpShift = 16
	RegisterRfrFieldWfpMask  = 0x3f0000
)

// GetWfp Write FIFO Pointer
func (r *RegisterRfrType) GetWfp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRfrFieldWfpMask) >> RegisterRfrFieldWfpShift)
}

// RegisterRmrType SAI Receive Mask Register
type RegisterRmrType uint32

func (r *RegisterRmrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRmrFieldRwmEnumType uint32

const (
	// RegisterRmrFieldRwmEnumRwm_0 Word N is enabled.
	RegisterRmrFieldRwmEnumRwm_0 RegisterRmrFieldRwmEnumType = 0x0

	// RegisterRmrFieldRwmEnumRwm_1 Word N is masked.
	RegisterRmrFieldRwmEnumRwm_1 RegisterRmrFieldRwmEnumType = 0x1

	RegisterRmrFieldRwmShift = 0
	RegisterRmrFieldRwmMask  = 0xffffffff
)

// GetRwm Receive Word Mask
func (r *RegisterRmrType) GetRwm() RegisterRmrFieldRwmEnumType {
	return RegisterRmrFieldRwmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRmrFieldRwmMask) >> RegisterRmrFieldRwmShift)
}

// SetRwm Receive Word Mask
func (r *RegisterRmrType) SetRwm(value RegisterRmrFieldRwmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRmrFieldRwmMask)|(uint32(value)<<RegisterRmrFieldRwmShift))
}
