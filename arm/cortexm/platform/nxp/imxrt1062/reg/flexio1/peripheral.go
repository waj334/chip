//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package flexio1

import (
	"unsafe"
	"volatile"
)

var (
	Flexio1 = (*_flexio1)(unsafe.Pointer(uintptr(0x401ac000)))
	Flexio2 = (*_flexio1)(unsafe.Pointer(uintptr(0x401b0000)))
	Flexio3 = (*_flexio1)(unsafe.Pointer(uintptr(0x42020000)))
)

type _flexio1 struct {
	Verid       RegisterVeridType
	Param       RegisterParamType
	Ctrl        RegisterCtrlType
	Pin         RegisterPinType
	Shiftstat   RegisterShiftstatType
	Shifterr    RegisterShifterrType
	Timstat     RegisterTimstatType
	_           [4]byte
	Shiftsien   RegisterShiftsienType
	Shifteien   RegisterShifteienType
	Timien      RegisterTimienType
	_           [4]byte
	Shiftsden   RegisterShiftsdenType
	_           [12]byte
	Shiftstate  RegisterShiftstateType
	_           [60]byte
	Shiftctl    [4]RegisterShiftctlType
	_           [112]byte
	Shiftcfg    [4]RegisterShiftcfgType
	_           [240]byte
	Shiftbuf    [4]RegisterShiftbufType
	_           [112]byte
	Shiftbufbis [4]RegisterShiftbufbisType
	_           [112]byte
	Shiftbufbys [4]RegisterShiftbufbysType
	_           [112]byte
	Shiftbufbbs [4]RegisterShiftbufbbsType
	_           [112]byte
	Timctl      [4]RegisterTimctlType
	_           [112]byte
	Timcfg      [4]RegisterTimcfgType
	_           [112]byte
	Timcmp      [4]RegisterTimcmpType
	_           [368]byte
	Shiftbufnbs [4]RegisterShiftbufnbsType
	_           [112]byte
	Shiftbufhws [4]RegisterShiftbufhwsType
	_           [112]byte
	Shiftbufnis [4]RegisterShiftbufnisType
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
	// RegisterVeridFieldFeatureEnumFeature_0 Standard features implemented.
	RegisterVeridFieldFeatureEnumFeature_0 RegisterVeridFieldFeatureEnumType = 0x0

	// RegisterVeridFieldFeatureEnumFeature_1 Supports state, logic and parallel modes.
	RegisterVeridFieldFeatureEnumFeature_1 RegisterVeridFieldFeatureEnumType = 0x1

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
	RegisterParamFieldShifterShift = 0
	RegisterParamFieldShifterMask  = 0xff
)

// GetShifter Shifter Number
func (r *RegisterParamType) GetShifter() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldShifterMask) >> RegisterParamFieldShifterShift)
}

const (
	RegisterParamFieldTimerShift = 8
	RegisterParamFieldTimerMask  = 0xff00
)

// GetTimer Timer Number
func (r *RegisterParamType) GetTimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldTimerMask) >> RegisterParamFieldTimerShift)
}

const (
	RegisterParamFieldPinShift = 16
	RegisterParamFieldPinMask  = 0xff0000
)

// GetPin Pin Number
func (r *RegisterParamType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldPinMask) >> RegisterParamFieldPinShift)
}

const (
	RegisterParamFieldTriggerShift = 24
	RegisterParamFieldTriggerMask  = 0xff000000
)

// GetTrigger Trigger Number
func (r *RegisterParamType) GetTrigger() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldTriggerMask) >> RegisterParamFieldTriggerShift)
}

// RegisterCtrlType FlexIO Control Register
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

type RegisterCtrlFieldFlexenEnumType bool

const (
	// RegisterCtrlFieldFlexenEnumFlexen_0 FlexIO module is disabled.
	RegisterCtrlFieldFlexenEnumFlexen_0 RegisterCtrlFieldFlexenEnumType = false

	// RegisterCtrlFieldFlexenEnumFlexen_1 FlexIO module is enabled.
	RegisterCtrlFieldFlexenEnumFlexen_1 RegisterCtrlFieldFlexenEnumType = true

	RegisterCtrlFieldFlexenShift = 0
	RegisterCtrlFieldFlexenMask  = 0x1
)

// GetFlexen FlexIO Enable
func (r *RegisterCtrlType) GetFlexen() RegisterCtrlFieldFlexenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFlexenMask) != 0
}

// SetFlexen FlexIO Enable
func (r *RegisterCtrlType) SetFlexen(value RegisterCtrlFieldFlexenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFlexenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFlexenMask)
	}
}

type RegisterCtrlFieldSwrstEnumType bool

const (
	// RegisterCtrlFieldSwrstEnumSwrst_0 Software reset is disabled
	RegisterCtrlFieldSwrstEnumSwrst_0 RegisterCtrlFieldSwrstEnumType = false

	// RegisterCtrlFieldSwrstEnumSwrst_1 Software reset is enabled, all FlexIO registers except the Control Register are reset.
	RegisterCtrlFieldSwrstEnumSwrst_1 RegisterCtrlFieldSwrstEnumType = true

	RegisterCtrlFieldSwrstShift = 1
	RegisterCtrlFieldSwrstMask  = 0x2
)

// GetSwrst Software Reset
func (r *RegisterCtrlType) GetSwrst() RegisterCtrlFieldSwrstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSwrstMask) != 0
}

// SetSwrst Software Reset
func (r *RegisterCtrlType) SetSwrst(value RegisterCtrlFieldSwrstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSwrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSwrstMask)
	}
}

type RegisterCtrlFieldFastaccEnumType bool

const (
	// RegisterCtrlFieldFastaccEnumFastacc_0 Configures for normal register accesses to FlexIO
	RegisterCtrlFieldFastaccEnumFastacc_0 RegisterCtrlFieldFastaccEnumType = false

	// RegisterCtrlFieldFastaccEnumFastacc_1 Configures for fast register accesses to FlexIO
	RegisterCtrlFieldFastaccEnumFastacc_1 RegisterCtrlFieldFastaccEnumType = true

	RegisterCtrlFieldFastaccShift = 2
	RegisterCtrlFieldFastaccMask  = 0x4
)

// GetFastacc Fast Access
func (r *RegisterCtrlType) GetFastacc() RegisterCtrlFieldFastaccEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFastaccMask) != 0
}

// SetFastacc Fast Access
func (r *RegisterCtrlType) SetFastacc(value RegisterCtrlFieldFastaccEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFastaccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFastaccMask)
	}
}

type RegisterCtrlFieldDbgeEnumType bool

const (
	// RegisterCtrlFieldDbgeEnumDbge_0 FlexIO is disabled in debug modes.
	RegisterCtrlFieldDbgeEnumDbge_0 RegisterCtrlFieldDbgeEnumType = false

	// RegisterCtrlFieldDbgeEnumDbge_1 FlexIO is enabled in debug modes
	RegisterCtrlFieldDbgeEnumDbge_1 RegisterCtrlFieldDbgeEnumType = true

	RegisterCtrlFieldDbgeShift = 30
	RegisterCtrlFieldDbgeMask  = 0x40000000
)

// GetDbge Debug Enable
func (r *RegisterCtrlType) GetDbge() RegisterCtrlFieldDbgeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDbgeMask) != 0
}

// SetDbge Debug Enable
func (r *RegisterCtrlType) SetDbge(value RegisterCtrlFieldDbgeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDbgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDbgeMask)
	}
}

type RegisterCtrlFieldDozenEnumType bool

const (
	// RegisterCtrlFieldDozenEnumDozen_0 FlexIO enabled in Doze modes.
	RegisterCtrlFieldDozenEnumDozen_0 RegisterCtrlFieldDozenEnumType = false

	// RegisterCtrlFieldDozenEnumDozen_1 FlexIO disabled in Doze modes.
	RegisterCtrlFieldDozenEnumDozen_1 RegisterCtrlFieldDozenEnumType = true

	RegisterCtrlFieldDozenShift = 31
	RegisterCtrlFieldDozenMask  = 0x80000000
)

// GetDozen Doze Enable
func (r *RegisterCtrlType) GetDozen() RegisterCtrlFieldDozenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDozenMask) != 0
}

// SetDozen Doze Enable
func (r *RegisterCtrlType) SetDozen(value RegisterCtrlFieldDozenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDozenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDozenMask)
	}
}

// RegisterPinType Pin State Register
type RegisterPinType uint32

func (r *RegisterPinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPinFieldPdiShift = 0
	RegisterPinFieldPdiMask  = 0xffff
)

// GetPdi Pin Data Input
func (r *RegisterPinType) GetPdi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldPdiMask) >> RegisterPinFieldPdiShift)
}

// RegisterShiftstatType Shifter Status Register
type RegisterShiftstatType uint32

func (r *RegisterShiftstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterShiftstatType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterShiftstatType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterShiftstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftstatFieldSsfShift = 0
	RegisterShiftstatFieldSsfMask  = 0xf
)

// GetSsf Shifter Status Flag
func (r *RegisterShiftstatType) GetSsf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShiftstatFieldSsfMask) >> RegisterShiftstatFieldSsfShift)
}

// ClearSsf Shifter Status Flag
//
// ClearSsf clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterShiftstatType) ClearSsf(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterShiftstatFieldSsfShift) & RegisterShiftstatFieldSsfMask))
}

// RegisterShifterrType Shifter Error Register
type RegisterShifterrType uint32

func (r *RegisterShifterrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShifterrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterShifterrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterShifterrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterShifterrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShifterrFieldSefShift = 0
	RegisterShifterrFieldSefMask  = 0xf
)

// GetSef Shifter Error Flags
func (r *RegisterShifterrType) GetSef() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShifterrFieldSefMask) >> RegisterShifterrFieldSefShift)
}

// ClearSef Shifter Error Flags
//
// ClearSef clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterShifterrType) ClearSef(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterShifterrFieldSefShift) & RegisterShifterrFieldSefMask))
}

// RegisterTimstatType Timer Status Register
type RegisterTimstatType uint32

func (r *RegisterTimstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTimstatType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTimstatType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterTimstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimstatFieldTsfShift = 0
	RegisterTimstatFieldTsfMask  = 0xf
)

// GetTsf Timer Status Flags
func (r *RegisterTimstatType) GetTsf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimstatFieldTsfMask) >> RegisterTimstatFieldTsfShift)
}

// ClearTsf Timer Status Flags
//
// ClearTsf clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterTimstatType) ClearTsf(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterTimstatFieldTsfShift) & RegisterTimstatFieldTsfMask))
}

// RegisterShiftsienType Shifter Status Interrupt Enable
type RegisterShiftsienType uint32

func (r *RegisterShiftsienType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftsienType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftsienType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftsienType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftsienType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftsienFieldSsieShift = 0
	RegisterShiftsienFieldSsieMask  = 0xf
)

// GetSsie Shifter Status Interrupt Enable
func (r *RegisterShiftsienType) GetSsie() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShiftsienFieldSsieMask) >> RegisterShiftsienFieldSsieShift)
}

// SetSsie Shifter Status Interrupt Enable
func (r *RegisterShiftsienType) SetSsie(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftsienFieldSsieMask)|(uint32(value)<<RegisterShiftsienFieldSsieShift))
}

// RegisterShifteienType Shifter Error Interrupt Enable
type RegisterShifteienType uint32

func (r *RegisterShifteienType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShifteienType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShifteienType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShifteienType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShifteienType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShifteienFieldSeieShift = 0
	RegisterShifteienFieldSeieMask  = 0xf
)

// GetSeie Shifter Error Interrupt Enable
func (r *RegisterShifteienType) GetSeie() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShifteienFieldSeieMask) >> RegisterShifteienFieldSeieShift)
}

// SetSeie Shifter Error Interrupt Enable
func (r *RegisterShifteienType) SetSeie(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShifteienFieldSeieMask)|(uint32(value)<<RegisterShifteienFieldSeieShift))
}

// RegisterTimienType Timer Interrupt Enable Register
type RegisterTimienType uint32

func (r *RegisterTimienType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimienType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimienType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimienType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimienType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimienFieldTeieShift = 0
	RegisterTimienFieldTeieMask  = 0xf
)

// GetTeie Timer Status Interrupt Enable
func (r *RegisterTimienType) GetTeie() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimienFieldTeieMask) >> RegisterTimienFieldTeieShift)
}

// SetTeie Timer Status Interrupt Enable
func (r *RegisterTimienType) SetTeie(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimienFieldTeieMask)|(uint32(value)<<RegisterTimienFieldTeieShift))
}

// RegisterShiftsdenType Shifter Status DMA Enable
type RegisterShiftsdenType uint32

func (r *RegisterShiftsdenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftsdenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftsdenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftsdenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftsdenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftsdenFieldSsdeShift = 0
	RegisterShiftsdenFieldSsdeMask  = 0xf
)

// GetSsde Shifter Status DMA Enable
func (r *RegisterShiftsdenType) GetSsde() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShiftsdenFieldSsdeMask) >> RegisterShiftsdenFieldSsdeShift)
}

// SetSsde Shifter Status DMA Enable
func (r *RegisterShiftsdenType) SetSsde(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftsdenFieldSsdeMask)|(uint32(value)<<RegisterShiftsdenFieldSsdeShift))
}

// RegisterShiftstateType Shifter State Register
type RegisterShiftstateType uint32

func (r *RegisterShiftstateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftstateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftstateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftstateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftstateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftstateFieldStateShift = 0
	RegisterShiftstateFieldStateMask  = 0x7
)

// GetState Current State Pointer
func (r *RegisterShiftstateType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShiftstateFieldStateMask) >> RegisterShiftstateFieldStateShift)
}

// SetState Current State Pointer
func (r *RegisterShiftstateType) SetState(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftstateFieldStateMask)|(uint32(value)<<RegisterShiftstateFieldStateShift))
}

// RegisterShiftctlType Shifter Control N Register
type RegisterShiftctlType uint32

func (r *RegisterShiftctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterShiftctlFieldSmodEnumType uint8

const (
	// RegisterShiftctlFieldSmodEnumSmod_0 Disabled.
	RegisterShiftctlFieldSmodEnumSmod_0 RegisterShiftctlFieldSmodEnumType = 0x0

	// RegisterShiftctlFieldSmodEnumSmod_1 Receive mode. Captures the current Shifter content into the SHIFTBUF on expiration of the Timer.
	RegisterShiftctlFieldSmodEnumSmod_1 RegisterShiftctlFieldSmodEnumType = 0x1

	// RegisterShiftctlFieldSmodEnumSmod_2 Transmit mode. Load SHIFTBUF contents into the Shifter on expiration of the Timer.
	RegisterShiftctlFieldSmodEnumSmod_2 RegisterShiftctlFieldSmodEnumType = 0x2

	// RegisterShiftctlFieldSmodEnumSmod_4 Match Store mode. Shifter data is compared to SHIFTBUF content on expiration of the Timer.
	RegisterShiftctlFieldSmodEnumSmod_4 RegisterShiftctlFieldSmodEnumType = 0x4

	// RegisterShiftctlFieldSmodEnumSmod_5 Match Continuous mode. Shifter data is continuously compared to SHIFTBUF contents.
	RegisterShiftctlFieldSmodEnumSmod_5 RegisterShiftctlFieldSmodEnumType = 0x5

	// RegisterShiftctlFieldSmodEnumSmod_6 State mode. SHIFTBUF contents are used for storing programmable state attributes.
	RegisterShiftctlFieldSmodEnumSmod_6 RegisterShiftctlFieldSmodEnumType = 0x6

	// RegisterShiftctlFieldSmodEnumSmod_7 Logic mode. SHIFTBUF contents are used for implementing programmable logic look up table.
	RegisterShiftctlFieldSmodEnumSmod_7 RegisterShiftctlFieldSmodEnumType = 0x7

	RegisterShiftctlFieldSmodShift = 0
	RegisterShiftctlFieldSmodMask  = 0x7
)

// GetSmod Shifter Mode
func (r *RegisterShiftctlType) GetSmod() RegisterShiftctlFieldSmodEnumType {
	return RegisterShiftctlFieldSmodEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterShiftctlFieldSmodMask) >> RegisterShiftctlFieldSmodShift)
}

// SetSmod Shifter Mode
func (r *RegisterShiftctlType) SetSmod(value RegisterShiftctlFieldSmodEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftctlFieldSmodMask)|(uint32(value)<<RegisterShiftctlFieldSmodShift))
}

type RegisterShiftctlFieldPinpolEnumType bool

const (
	// RegisterShiftctlFieldPinpolEnumPinpol_0 Pin is active high
	RegisterShiftctlFieldPinpolEnumPinpol_0 RegisterShiftctlFieldPinpolEnumType = false

	// RegisterShiftctlFieldPinpolEnumPinpol_1 Pin is active low
	RegisterShiftctlFieldPinpolEnumPinpol_1 RegisterShiftctlFieldPinpolEnumType = true

	RegisterShiftctlFieldPinpolShift = 7
	RegisterShiftctlFieldPinpolMask  = 0x80
)

// GetPinpol Shifter Pin Polarity
func (r *RegisterShiftctlType) GetPinpol() RegisterShiftctlFieldPinpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShiftctlFieldPinpolMask) != 0
}

// SetPinpol Shifter Pin Polarity
func (r *RegisterShiftctlType) SetPinpol(value RegisterShiftctlFieldPinpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShiftctlFieldPinpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShiftctlFieldPinpolMask)
	}
}

const (
	RegisterShiftctlFieldPinselShift = 8
	RegisterShiftctlFieldPinselMask  = 0xf00
)

// GetPinsel Shifter Pin Select
func (r *RegisterShiftctlType) GetPinsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShiftctlFieldPinselMask) >> RegisterShiftctlFieldPinselShift)
}

// SetPinsel Shifter Pin Select
func (r *RegisterShiftctlType) SetPinsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftctlFieldPinselMask)|(uint32(value)<<RegisterShiftctlFieldPinselShift))
}

type RegisterShiftctlFieldPincfgEnumType uint8

const (
	// RegisterShiftctlFieldPincfgEnumPincfg_0 Shifter pin output disabled
	RegisterShiftctlFieldPincfgEnumPincfg_0 RegisterShiftctlFieldPincfgEnumType = 0x0

	// RegisterShiftctlFieldPincfgEnumPincfg_1 Shifter pin open drain or bidirectional output enable
	RegisterShiftctlFieldPincfgEnumPincfg_1 RegisterShiftctlFieldPincfgEnumType = 0x1

	// RegisterShiftctlFieldPincfgEnumPincfg_2 Shifter pin bidirectional output data
	RegisterShiftctlFieldPincfgEnumPincfg_2 RegisterShiftctlFieldPincfgEnumType = 0x2

	// RegisterShiftctlFieldPincfgEnumPincfg_3 Shifter pin output
	RegisterShiftctlFieldPincfgEnumPincfg_3 RegisterShiftctlFieldPincfgEnumType = 0x3

	RegisterShiftctlFieldPincfgShift = 16
	RegisterShiftctlFieldPincfgMask  = 0x30000
)

// GetPincfg Shifter Pin Configuration
func (r *RegisterShiftctlType) GetPincfg() RegisterShiftctlFieldPincfgEnumType {
	return RegisterShiftctlFieldPincfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterShiftctlFieldPincfgMask) >> RegisterShiftctlFieldPincfgShift)
}

// SetPincfg Shifter Pin Configuration
func (r *RegisterShiftctlType) SetPincfg(value RegisterShiftctlFieldPincfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftctlFieldPincfgMask)|(uint32(value)<<RegisterShiftctlFieldPincfgShift))
}

type RegisterShiftctlFieldTimpolEnumType bool

const (
	// RegisterShiftctlFieldTimpolEnumTimpol_0 Shift on posedge of Shift clock
	RegisterShiftctlFieldTimpolEnumTimpol_0 RegisterShiftctlFieldTimpolEnumType = false

	// RegisterShiftctlFieldTimpolEnumTimpol_1 Shift on negedge of Shift clock
	RegisterShiftctlFieldTimpolEnumTimpol_1 RegisterShiftctlFieldTimpolEnumType = true

	RegisterShiftctlFieldTimpolShift = 23
	RegisterShiftctlFieldTimpolMask  = 0x800000
)

// GetTimpol Timer Polarity
func (r *RegisterShiftctlType) GetTimpol() RegisterShiftctlFieldTimpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShiftctlFieldTimpolMask) != 0
}

// SetTimpol Timer Polarity
func (r *RegisterShiftctlType) SetTimpol(value RegisterShiftctlFieldTimpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShiftctlFieldTimpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShiftctlFieldTimpolMask)
	}
}

const (
	RegisterShiftctlFieldTimselShift = 24
	RegisterShiftctlFieldTimselMask  = 0x3000000
)

// GetTimsel Timer Select
func (r *RegisterShiftctlType) GetTimsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShiftctlFieldTimselMask) >> RegisterShiftctlFieldTimselShift)
}

// SetTimsel Timer Select
func (r *RegisterShiftctlType) SetTimsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftctlFieldTimselMask)|(uint32(value)<<RegisterShiftctlFieldTimselShift))
}

// RegisterShiftcfgType Shifter Configuration N Register
type RegisterShiftcfgType uint32

func (r *RegisterShiftcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterShiftcfgFieldSstartEnumType uint8

const (
	// RegisterShiftcfgFieldSstartEnumSstart_0 Start bit disabled for transmitter/receiver/match store, transmitter loads data on enable
	RegisterShiftcfgFieldSstartEnumSstart_0 RegisterShiftcfgFieldSstartEnumType = 0x0

	// RegisterShiftcfgFieldSstartEnumSstart_1 Start bit disabled for transmitter/receiver/match store, transmitter loads data on first shift
	RegisterShiftcfgFieldSstartEnumSstart_1 RegisterShiftcfgFieldSstartEnumType = 0x1

	// RegisterShiftcfgFieldSstartEnumSstart_2 Transmitter outputs start bit value 0 before loading data on first shift, receiver/match store sets error flag if start bit is not 0
	RegisterShiftcfgFieldSstartEnumSstart_2 RegisterShiftcfgFieldSstartEnumType = 0x2

	// RegisterShiftcfgFieldSstartEnumSstart_3 Transmitter outputs start bit value 1 before loading data on first shift, receiver/match store sets error flag if start bit is not 1
	RegisterShiftcfgFieldSstartEnumSstart_3 RegisterShiftcfgFieldSstartEnumType = 0x3

	RegisterShiftcfgFieldSstartShift = 0
	RegisterShiftcfgFieldSstartMask  = 0x3
)

// GetSstart Shifter Start bit
func (r *RegisterShiftcfgType) GetSstart() RegisterShiftcfgFieldSstartEnumType {
	return RegisterShiftcfgFieldSstartEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterShiftcfgFieldSstartMask) >> RegisterShiftcfgFieldSstartShift)
}

// SetSstart Shifter Start bit
func (r *RegisterShiftcfgType) SetSstart(value RegisterShiftcfgFieldSstartEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftcfgFieldSstartMask)|(uint32(value)<<RegisterShiftcfgFieldSstartShift))
}

type RegisterShiftcfgFieldSstopEnumType uint8

const (
	// RegisterShiftcfgFieldSstopEnumSstop_0 Stop bit disabled for transmitter/receiver/match store
	RegisterShiftcfgFieldSstopEnumSstop_0 RegisterShiftcfgFieldSstopEnumType = 0x0

	// RegisterShiftcfgFieldSstopEnumSstop_2 Transmitter outputs stop bit value 0 on store, receiver/match store sets error flag if stop bit is not 0
	RegisterShiftcfgFieldSstopEnumSstop_2 RegisterShiftcfgFieldSstopEnumType = 0x2

	// RegisterShiftcfgFieldSstopEnumSstop_3 Transmitter outputs stop bit value 1 on store, receiver/match store sets error flag if stop bit is not 1
	RegisterShiftcfgFieldSstopEnumSstop_3 RegisterShiftcfgFieldSstopEnumType = 0x3

	RegisterShiftcfgFieldSstopShift = 4
	RegisterShiftcfgFieldSstopMask  = 0x30
)

// GetSstop Shifter Stop bit
func (r *RegisterShiftcfgType) GetSstop() RegisterShiftcfgFieldSstopEnumType {
	return RegisterShiftcfgFieldSstopEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterShiftcfgFieldSstopMask) >> RegisterShiftcfgFieldSstopShift)
}

// SetSstop Shifter Stop bit
func (r *RegisterShiftcfgType) SetSstop(value RegisterShiftcfgFieldSstopEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftcfgFieldSstopMask)|(uint32(value)<<RegisterShiftcfgFieldSstopShift))
}

type RegisterShiftcfgFieldInsrcEnumType bool

const (
	// RegisterShiftcfgFieldInsrcEnumInsrc_0 Pin
	RegisterShiftcfgFieldInsrcEnumInsrc_0 RegisterShiftcfgFieldInsrcEnumType = false

	// RegisterShiftcfgFieldInsrcEnumInsrc_1 Shifter N+1 Output
	RegisterShiftcfgFieldInsrcEnumInsrc_1 RegisterShiftcfgFieldInsrcEnumType = true

	RegisterShiftcfgFieldInsrcShift = 8
	RegisterShiftcfgFieldInsrcMask  = 0x100
)

// GetInsrc Input Source
func (r *RegisterShiftcfgType) GetInsrc() RegisterShiftcfgFieldInsrcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShiftcfgFieldInsrcMask) != 0
}

// SetInsrc Input Source
func (r *RegisterShiftcfgType) SetInsrc(value RegisterShiftcfgFieldInsrcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShiftcfgFieldInsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShiftcfgFieldInsrcMask)
	}
}

const (
	RegisterShiftcfgFieldPwidthShift = 16
	RegisterShiftcfgFieldPwidthMask  = 0xf0000
)

// GetPwidth Parallel Width
func (r *RegisterShiftcfgType) GetPwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShiftcfgFieldPwidthMask) >> RegisterShiftcfgFieldPwidthShift)
}

// SetPwidth Parallel Width
func (r *RegisterShiftcfgType) SetPwidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftcfgFieldPwidthMask)|(uint32(value)<<RegisterShiftcfgFieldPwidthShift))
}

// RegisterShiftbufType Shifter Buffer N Register
type RegisterShiftbufType uint32

func (r *RegisterShiftbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftbufFieldShiftbufShift = 0
	RegisterShiftbufFieldShiftbufMask  = 0xffffffff
)

// GetShiftbuf Shift Buffer
func (r *RegisterShiftbufType) GetShiftbuf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterShiftbufFieldShiftbufMask) >> RegisterShiftbufFieldShiftbufShift)
}

// SetShiftbuf Shift Buffer
func (r *RegisterShiftbufType) SetShiftbuf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftbufFieldShiftbufMask)|(uint32(value)<<RegisterShiftbufFieldShiftbufShift))
}

// RegisterShiftbufbisType Shifter Buffer N Bit Swapped Register
type RegisterShiftbufbisType uint32

func (r *RegisterShiftbufbisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftbufbisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftbufbisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftbufbisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftbufbisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftbufbisFieldShiftbufbisShift = 0
	RegisterShiftbufbisFieldShiftbufbisMask  = 0xffffffff
)

// GetShiftbufbis Shift Buffer
func (r *RegisterShiftbufbisType) GetShiftbufbis() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterShiftbufbisFieldShiftbufbisMask) >> RegisterShiftbufbisFieldShiftbufbisShift)
}

// SetShiftbufbis Shift Buffer
func (r *RegisterShiftbufbisType) SetShiftbufbis(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftbufbisFieldShiftbufbisMask)|(uint32(value)<<RegisterShiftbufbisFieldShiftbufbisShift))
}

// RegisterShiftbufbysType Shifter Buffer N Byte Swapped Register
type RegisterShiftbufbysType uint32

func (r *RegisterShiftbufbysType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftbufbysType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftbufbysType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftbufbysType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftbufbysType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftbufbysFieldShiftbufbysShift = 0
	RegisterShiftbufbysFieldShiftbufbysMask  = 0xffffffff
)

// GetShiftbufbys Shift Buffer
func (r *RegisterShiftbufbysType) GetShiftbufbys() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterShiftbufbysFieldShiftbufbysMask) >> RegisterShiftbufbysFieldShiftbufbysShift)
}

// SetShiftbufbys Shift Buffer
func (r *RegisterShiftbufbysType) SetShiftbufbys(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftbufbysFieldShiftbufbysMask)|(uint32(value)<<RegisterShiftbufbysFieldShiftbufbysShift))
}

// RegisterShiftbufbbsType Shifter Buffer N Bit Byte Swapped Register
type RegisterShiftbufbbsType uint32

func (r *RegisterShiftbufbbsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftbufbbsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftbufbbsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftbufbbsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftbufbbsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftbufbbsFieldShiftbufbbsShift = 0
	RegisterShiftbufbbsFieldShiftbufbbsMask  = 0xffffffff
)

// GetShiftbufbbs Shift Buffer
func (r *RegisterShiftbufbbsType) GetShiftbufbbs() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterShiftbufbbsFieldShiftbufbbsMask) >> RegisterShiftbufbbsFieldShiftbufbbsShift)
}

// SetShiftbufbbs Shift Buffer
func (r *RegisterShiftbufbbsType) SetShiftbufbbs(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftbufbbsFieldShiftbufbbsMask)|(uint32(value)<<RegisterShiftbufbbsFieldShiftbufbbsShift))
}

// RegisterTimctlType Timer Control N Register
type RegisterTimctlType uint32

func (r *RegisterTimctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTimctlFieldTimodEnumType uint8

const (
	// RegisterTimctlFieldTimodEnumTimod_0 Timer Disabled.
	RegisterTimctlFieldTimodEnumTimod_0 RegisterTimctlFieldTimodEnumType = 0x0

	// RegisterTimctlFieldTimodEnumTimod_1 Dual 8-bit counters baud mode.
	RegisterTimctlFieldTimodEnumTimod_1 RegisterTimctlFieldTimodEnumType = 0x1

	// RegisterTimctlFieldTimodEnumTimod_2 Dual 8-bit counters PWM high mode.
	RegisterTimctlFieldTimodEnumTimod_2 RegisterTimctlFieldTimodEnumType = 0x2

	// RegisterTimctlFieldTimodEnumTimod_3 Single 16-bit counter mode.
	RegisterTimctlFieldTimodEnumTimod_3 RegisterTimctlFieldTimodEnumType = 0x3

	RegisterTimctlFieldTimodShift = 0
	RegisterTimctlFieldTimodMask  = 0x3
)

// GetTimod Timer Mode
func (r *RegisterTimctlType) GetTimod() RegisterTimctlFieldTimodEnumType {
	return RegisterTimctlFieldTimodEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTimctlFieldTimodMask) >> RegisterTimctlFieldTimodShift)
}

// SetTimod Timer Mode
func (r *RegisterTimctlType) SetTimod(value RegisterTimctlFieldTimodEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimctlFieldTimodMask)|(uint32(value)<<RegisterTimctlFieldTimodShift))
}

type RegisterTimctlFieldPinpolEnumType bool

const (
	// RegisterTimctlFieldPinpolEnumPinpol_0 Pin is active high
	RegisterTimctlFieldPinpolEnumPinpol_0 RegisterTimctlFieldPinpolEnumType = false

	// RegisterTimctlFieldPinpolEnumPinpol_1 Pin is active low
	RegisterTimctlFieldPinpolEnumPinpol_1 RegisterTimctlFieldPinpolEnumType = true

	RegisterTimctlFieldPinpolShift = 7
	RegisterTimctlFieldPinpolMask  = 0x80
)

// GetPinpol Timer Pin Polarity
func (r *RegisterTimctlType) GetPinpol() RegisterTimctlFieldPinpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimctlFieldPinpolMask) != 0
}

// SetPinpol Timer Pin Polarity
func (r *RegisterTimctlType) SetPinpol(value RegisterTimctlFieldPinpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimctlFieldPinpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimctlFieldPinpolMask)
	}
}

const (
	RegisterTimctlFieldPinselShift = 8
	RegisterTimctlFieldPinselMask  = 0xf00
)

// GetPinsel Timer Pin Select
func (r *RegisterTimctlType) GetPinsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimctlFieldPinselMask) >> RegisterTimctlFieldPinselShift)
}

// SetPinsel Timer Pin Select
func (r *RegisterTimctlType) SetPinsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimctlFieldPinselMask)|(uint32(value)<<RegisterTimctlFieldPinselShift))
}

type RegisterTimctlFieldPincfgEnumType uint8

const (
	// RegisterTimctlFieldPincfgEnumPincfg_0 Timer pin output disabled
	RegisterTimctlFieldPincfgEnumPincfg_0 RegisterTimctlFieldPincfgEnumType = 0x0

	// RegisterTimctlFieldPincfgEnumPincfg_1 Timer pin open drain or bidirectional output enable
	RegisterTimctlFieldPincfgEnumPincfg_1 RegisterTimctlFieldPincfgEnumType = 0x1

	// RegisterTimctlFieldPincfgEnumPincfg_2 Timer pin bidirectional output data
	RegisterTimctlFieldPincfgEnumPincfg_2 RegisterTimctlFieldPincfgEnumType = 0x2

	// RegisterTimctlFieldPincfgEnumPincfg_3 Timer pin output
	RegisterTimctlFieldPincfgEnumPincfg_3 RegisterTimctlFieldPincfgEnumType = 0x3

	RegisterTimctlFieldPincfgShift = 16
	RegisterTimctlFieldPincfgMask  = 0x30000
)

// GetPincfg Timer Pin Configuration
func (r *RegisterTimctlType) GetPincfg() RegisterTimctlFieldPincfgEnumType {
	return RegisterTimctlFieldPincfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTimctlFieldPincfgMask) >> RegisterTimctlFieldPincfgShift)
}

// SetPincfg Timer Pin Configuration
func (r *RegisterTimctlType) SetPincfg(value RegisterTimctlFieldPincfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimctlFieldPincfgMask)|(uint32(value)<<RegisterTimctlFieldPincfgShift))
}

type RegisterTimctlFieldTrgsrcEnumType bool

const (
	// RegisterTimctlFieldTrgsrcEnumTrgsrc_0 External trigger selected
	RegisterTimctlFieldTrgsrcEnumTrgsrc_0 RegisterTimctlFieldTrgsrcEnumType = false

	// RegisterTimctlFieldTrgsrcEnumTrgsrc_1 Internal trigger selected
	RegisterTimctlFieldTrgsrcEnumTrgsrc_1 RegisterTimctlFieldTrgsrcEnumType = true

	RegisterTimctlFieldTrgsrcShift = 22
	RegisterTimctlFieldTrgsrcMask  = 0x400000
)

// GetTrgsrc Trigger Source
func (r *RegisterTimctlType) GetTrgsrc() RegisterTimctlFieldTrgsrcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimctlFieldTrgsrcMask) != 0
}

// SetTrgsrc Trigger Source
func (r *RegisterTimctlType) SetTrgsrc(value RegisterTimctlFieldTrgsrcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimctlFieldTrgsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimctlFieldTrgsrcMask)
	}
}

type RegisterTimctlFieldTrgpolEnumType bool

const (
	// RegisterTimctlFieldTrgpolEnumTrgpol_0 Trigger active high
	RegisterTimctlFieldTrgpolEnumTrgpol_0 RegisterTimctlFieldTrgpolEnumType = false

	// RegisterTimctlFieldTrgpolEnumTrgpol_1 Trigger active low
	RegisterTimctlFieldTrgpolEnumTrgpol_1 RegisterTimctlFieldTrgpolEnumType = true

	RegisterTimctlFieldTrgpolShift = 23
	RegisterTimctlFieldTrgpolMask  = 0x800000
)

// GetTrgpol Trigger Polarity
func (r *RegisterTimctlType) GetTrgpol() RegisterTimctlFieldTrgpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimctlFieldTrgpolMask) != 0
}

// SetTrgpol Trigger Polarity
func (r *RegisterTimctlType) SetTrgpol(value RegisterTimctlFieldTrgpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimctlFieldTrgpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimctlFieldTrgpolMask)
	}
}

const (
	RegisterTimctlFieldTrgselShift = 24
	RegisterTimctlFieldTrgselMask  = 0x1f000000
)

// GetTrgsel Trigger Select
func (r *RegisterTimctlType) GetTrgsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimctlFieldTrgselMask) >> RegisterTimctlFieldTrgselShift)
}

// SetTrgsel Trigger Select
func (r *RegisterTimctlType) SetTrgsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimctlFieldTrgselMask)|(uint32(value)<<RegisterTimctlFieldTrgselShift))
}

// RegisterTimcfgType Timer Configuration N Register
type RegisterTimcfgType uint32

func (r *RegisterTimcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTimcfgFieldTstartEnumType bool

const (
	// RegisterTimcfgFieldTstartEnumTstart_0 Start bit disabled
	RegisterTimcfgFieldTstartEnumTstart_0 RegisterTimcfgFieldTstartEnumType = false

	// RegisterTimcfgFieldTstartEnumTstart_1 Start bit enabled
	RegisterTimcfgFieldTstartEnumTstart_1 RegisterTimcfgFieldTstartEnumType = true

	RegisterTimcfgFieldTstartShift = 1
	RegisterTimcfgFieldTstartMask  = 0x2
)

// GetTstart Timer Start Bit
func (r *RegisterTimcfgType) GetTstart() RegisterTimcfgFieldTstartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcfgFieldTstartMask) != 0
}

// SetTstart Timer Start Bit
func (r *RegisterTimcfgType) SetTstart(value RegisterTimcfgFieldTstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcfgFieldTstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcfgFieldTstartMask)
	}
}

type RegisterTimcfgFieldTstopEnumType uint8

const (
	// RegisterTimcfgFieldTstopEnumTstop_0 Stop bit disabled
	RegisterTimcfgFieldTstopEnumTstop_0 RegisterTimcfgFieldTstopEnumType = 0x0

	// RegisterTimcfgFieldTstopEnumTstop_1 Stop bit is enabled on timer compare
	RegisterTimcfgFieldTstopEnumTstop_1 RegisterTimcfgFieldTstopEnumType = 0x1

	// RegisterTimcfgFieldTstopEnumTstop_2 Stop bit is enabled on timer disable
	RegisterTimcfgFieldTstopEnumTstop_2 RegisterTimcfgFieldTstopEnumType = 0x2

	// RegisterTimcfgFieldTstopEnumTstop_3 Stop bit is enabled on timer compare and timer disable
	RegisterTimcfgFieldTstopEnumTstop_3 RegisterTimcfgFieldTstopEnumType = 0x3

	RegisterTimcfgFieldTstopShift = 4
	RegisterTimcfgFieldTstopMask  = 0x30
)

// GetTstop Timer Stop Bit
func (r *RegisterTimcfgType) GetTstop() RegisterTimcfgFieldTstopEnumType {
	return RegisterTimcfgFieldTstopEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTimcfgFieldTstopMask) >> RegisterTimcfgFieldTstopShift)
}

// SetTstop Timer Stop Bit
func (r *RegisterTimcfgType) SetTstop(value RegisterTimcfgFieldTstopEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimcfgFieldTstopMask)|(uint32(value)<<RegisterTimcfgFieldTstopShift))
}

type RegisterTimcfgFieldTimenaEnumType uint8

const (
	// RegisterTimcfgFieldTimenaEnumTimena_0 Timer always enabled
	RegisterTimcfgFieldTimenaEnumTimena_0 RegisterTimcfgFieldTimenaEnumType = 0x0

	// RegisterTimcfgFieldTimenaEnumTimena_1 Timer enabled on Timer N-1 enable
	RegisterTimcfgFieldTimenaEnumTimena_1 RegisterTimcfgFieldTimenaEnumType = 0x1

	// RegisterTimcfgFieldTimenaEnumTimena_2 Timer enabled on Trigger high
	RegisterTimcfgFieldTimenaEnumTimena_2 RegisterTimcfgFieldTimenaEnumType = 0x2

	// RegisterTimcfgFieldTimenaEnumTimena_3 Timer enabled on Trigger high and Pin high
	RegisterTimcfgFieldTimenaEnumTimena_3 RegisterTimcfgFieldTimenaEnumType = 0x3

	// RegisterTimcfgFieldTimenaEnumTimena_4 Timer enabled on Pin rising edge
	RegisterTimcfgFieldTimenaEnumTimena_4 RegisterTimcfgFieldTimenaEnumType = 0x4

	// RegisterTimcfgFieldTimenaEnumTimena_5 Timer enabled on Pin rising edge and Trigger high
	RegisterTimcfgFieldTimenaEnumTimena_5 RegisterTimcfgFieldTimenaEnumType = 0x5

	// RegisterTimcfgFieldTimenaEnumTimena_6 Timer enabled on Trigger rising edge
	RegisterTimcfgFieldTimenaEnumTimena_6 RegisterTimcfgFieldTimenaEnumType = 0x6

	// RegisterTimcfgFieldTimenaEnumTimena_7 Timer enabled on Trigger rising or falling edge
	RegisterTimcfgFieldTimenaEnumTimena_7 RegisterTimcfgFieldTimenaEnumType = 0x7

	RegisterTimcfgFieldTimenaShift = 8
	RegisterTimcfgFieldTimenaMask  = 0x700
)

// GetTimena Timer Enable
func (r *RegisterTimcfgType) GetTimena() RegisterTimcfgFieldTimenaEnumType {
	return RegisterTimcfgFieldTimenaEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTimcfgFieldTimenaMask) >> RegisterTimcfgFieldTimenaShift)
}

// SetTimena Timer Enable
func (r *RegisterTimcfgType) SetTimena(value RegisterTimcfgFieldTimenaEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimcfgFieldTimenaMask)|(uint32(value)<<RegisterTimcfgFieldTimenaShift))
}

type RegisterTimcfgFieldTimdisEnumType uint8

const (
	// RegisterTimcfgFieldTimdisEnumTimdis_0 Timer never disabled
	RegisterTimcfgFieldTimdisEnumTimdis_0 RegisterTimcfgFieldTimdisEnumType = 0x0

	// RegisterTimcfgFieldTimdisEnumTimdis_1 Timer disabled on Timer N-1 disable
	RegisterTimcfgFieldTimdisEnumTimdis_1 RegisterTimcfgFieldTimdisEnumType = 0x1

	// RegisterTimcfgFieldTimdisEnumTimdis_2 Timer disabled on Timer compare (upper 8-bits match and decrement)
	RegisterTimcfgFieldTimdisEnumTimdis_2 RegisterTimcfgFieldTimdisEnumType = 0x2

	// RegisterTimcfgFieldTimdisEnumTimdis_3 Timer disabled on Timer compare (upper 8-bits match and decrement) and Trigger Low
	RegisterTimcfgFieldTimdisEnumTimdis_3 RegisterTimcfgFieldTimdisEnumType = 0x3

	// RegisterTimcfgFieldTimdisEnumTimdis_4 Timer disabled on Pin rising or falling edge
	RegisterTimcfgFieldTimdisEnumTimdis_4 RegisterTimcfgFieldTimdisEnumType = 0x4

	// RegisterTimcfgFieldTimdisEnumTimdis_5 Timer disabled on Pin rising or falling edge provided Trigger is high
	RegisterTimcfgFieldTimdisEnumTimdis_5 RegisterTimcfgFieldTimdisEnumType = 0x5

	// RegisterTimcfgFieldTimdisEnumTimdis_6 Timer disabled on Trigger falling edge
	RegisterTimcfgFieldTimdisEnumTimdis_6 RegisterTimcfgFieldTimdisEnumType = 0x6

	RegisterTimcfgFieldTimdisShift = 12
	RegisterTimcfgFieldTimdisMask  = 0x7000
)

// GetTimdis Timer Disable
func (r *RegisterTimcfgType) GetTimdis() RegisterTimcfgFieldTimdisEnumType {
	return RegisterTimcfgFieldTimdisEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTimcfgFieldTimdisMask) >> RegisterTimcfgFieldTimdisShift)
}

// SetTimdis Timer Disable
func (r *RegisterTimcfgType) SetTimdis(value RegisterTimcfgFieldTimdisEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimcfgFieldTimdisMask)|(uint32(value)<<RegisterTimcfgFieldTimdisShift))
}

type RegisterTimcfgFieldTimrstEnumType uint8

const (
	// RegisterTimcfgFieldTimrstEnumTimrst_0 Timer never reset
	RegisterTimcfgFieldTimrstEnumTimrst_0 RegisterTimcfgFieldTimrstEnumType = 0x0

	// RegisterTimcfgFieldTimrstEnumTimrst_2 Timer reset on Timer Pin equal to Timer Output
	RegisterTimcfgFieldTimrstEnumTimrst_2 RegisterTimcfgFieldTimrstEnumType = 0x2

	// RegisterTimcfgFieldTimrstEnumTimrst_3 Timer reset on Timer Trigger equal to Timer Output
	RegisterTimcfgFieldTimrstEnumTimrst_3 RegisterTimcfgFieldTimrstEnumType = 0x3

	// RegisterTimcfgFieldTimrstEnumTimrst_4 Timer reset on Timer Pin rising edge
	RegisterTimcfgFieldTimrstEnumTimrst_4 RegisterTimcfgFieldTimrstEnumType = 0x4

	// RegisterTimcfgFieldTimrstEnumTimrst_6 Timer reset on Trigger rising edge
	RegisterTimcfgFieldTimrstEnumTimrst_6 RegisterTimcfgFieldTimrstEnumType = 0x6

	// RegisterTimcfgFieldTimrstEnumTimrst_7 Timer reset on Trigger rising or falling edge
	RegisterTimcfgFieldTimrstEnumTimrst_7 RegisterTimcfgFieldTimrstEnumType = 0x7

	RegisterTimcfgFieldTimrstShift = 16
	RegisterTimcfgFieldTimrstMask  = 0x70000
)

// GetTimrst Timer Reset
func (r *RegisterTimcfgType) GetTimrst() RegisterTimcfgFieldTimrstEnumType {
	return RegisterTimcfgFieldTimrstEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTimcfgFieldTimrstMask) >> RegisterTimcfgFieldTimrstShift)
}

// SetTimrst Timer Reset
func (r *RegisterTimcfgType) SetTimrst(value RegisterTimcfgFieldTimrstEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimcfgFieldTimrstMask)|(uint32(value)<<RegisterTimcfgFieldTimrstShift))
}

type RegisterTimcfgFieldTimdecEnumType uint8

const (
	// RegisterTimcfgFieldTimdecEnumTimdec_0 Decrement counter on FlexIO clock, Shift clock equals Timer output.
	RegisterTimcfgFieldTimdecEnumTimdec_0 RegisterTimcfgFieldTimdecEnumType = 0x0

	// RegisterTimcfgFieldTimdecEnumTimdec_1 Decrement counter on Trigger input (both edges), Shift clock equals Timer output.
	RegisterTimcfgFieldTimdecEnumTimdec_1 RegisterTimcfgFieldTimdecEnumType = 0x1

	// RegisterTimcfgFieldTimdecEnumTimdec_2 Decrement counter on Pin input (both edges), Shift clock equals Pin input.
	RegisterTimcfgFieldTimdecEnumTimdec_2 RegisterTimcfgFieldTimdecEnumType = 0x2

	// RegisterTimcfgFieldTimdecEnumTimdec_3 Decrement counter on Trigger input (both edges), Shift clock equals Trigger input.
	RegisterTimcfgFieldTimdecEnumTimdec_3 RegisterTimcfgFieldTimdecEnumType = 0x3

	RegisterTimcfgFieldTimdecShift = 20
	RegisterTimcfgFieldTimdecMask  = 0x300000
)

// GetTimdec Timer Decrement
func (r *RegisterTimcfgType) GetTimdec() RegisterTimcfgFieldTimdecEnumType {
	return RegisterTimcfgFieldTimdecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTimcfgFieldTimdecMask) >> RegisterTimcfgFieldTimdecShift)
}

// SetTimdec Timer Decrement
func (r *RegisterTimcfgType) SetTimdec(value RegisterTimcfgFieldTimdecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimcfgFieldTimdecMask)|(uint32(value)<<RegisterTimcfgFieldTimdecShift))
}

type RegisterTimcfgFieldTimoutEnumType uint8

const (
	// RegisterTimcfgFieldTimoutEnumTimout_0 Timer output is logic one when enabled and is not affected by timer reset
	RegisterTimcfgFieldTimoutEnumTimout_0 RegisterTimcfgFieldTimoutEnumType = 0x0

	// RegisterTimcfgFieldTimoutEnumTimout_1 Timer output is logic zero when enabled and is not affected by timer reset
	RegisterTimcfgFieldTimoutEnumTimout_1 RegisterTimcfgFieldTimoutEnumType = 0x1

	// RegisterTimcfgFieldTimoutEnumTimout_2 Timer output is logic one when enabled and on timer reset
	RegisterTimcfgFieldTimoutEnumTimout_2 RegisterTimcfgFieldTimoutEnumType = 0x2

	// RegisterTimcfgFieldTimoutEnumTimout_3 Timer output is logic zero when enabled and on timer reset
	RegisterTimcfgFieldTimoutEnumTimout_3 RegisterTimcfgFieldTimoutEnumType = 0x3

	RegisterTimcfgFieldTimoutShift = 24
	RegisterTimcfgFieldTimoutMask  = 0x3000000
)

// GetTimout Timer Output
func (r *RegisterTimcfgType) GetTimout() RegisterTimcfgFieldTimoutEnumType {
	return RegisterTimcfgFieldTimoutEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTimcfgFieldTimoutMask) >> RegisterTimcfgFieldTimoutShift)
}

// SetTimout Timer Output
func (r *RegisterTimcfgType) SetTimout(value RegisterTimcfgFieldTimoutEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimcfgFieldTimoutMask)|(uint32(value)<<RegisterTimcfgFieldTimoutShift))
}

// RegisterTimcmpType Timer Compare N Register
type RegisterTimcmpType uint32

func (r *RegisterTimcmpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimcmpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimcmpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimcmpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimcmpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimcmpFieldCmpShift = 0
	RegisterTimcmpFieldCmpMask  = 0xffff
)

// GetCmp Timer Compare Value
func (r *RegisterTimcmpType) GetCmp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimcmpFieldCmpMask) >> RegisterTimcmpFieldCmpShift)
}

// SetCmp Timer Compare Value
func (r *RegisterTimcmpType) SetCmp(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimcmpFieldCmpMask)|(uint32(value)<<RegisterTimcmpFieldCmpShift))
}

// RegisterShiftbufnbsType Shifter Buffer N Nibble Byte Swapped Register
type RegisterShiftbufnbsType uint32

func (r *RegisterShiftbufnbsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftbufnbsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftbufnbsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftbufnbsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftbufnbsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftbufnbsFieldShiftbufnbsShift = 0
	RegisterShiftbufnbsFieldShiftbufnbsMask  = 0xffffffff
)

// GetShiftbufnbs Shift Buffer
func (r *RegisterShiftbufnbsType) GetShiftbufnbs() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterShiftbufnbsFieldShiftbufnbsMask) >> RegisterShiftbufnbsFieldShiftbufnbsShift)
}

// SetShiftbufnbs Shift Buffer
func (r *RegisterShiftbufnbsType) SetShiftbufnbs(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftbufnbsFieldShiftbufnbsMask)|(uint32(value)<<RegisterShiftbufnbsFieldShiftbufnbsShift))
}

// RegisterShiftbufhwsType Shifter Buffer N Half Word Swapped Register
type RegisterShiftbufhwsType uint32

func (r *RegisterShiftbufhwsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftbufhwsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftbufhwsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftbufhwsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftbufhwsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftbufhwsFieldShiftbufhwsShift = 0
	RegisterShiftbufhwsFieldShiftbufhwsMask  = 0xffffffff
)

// GetShiftbufhws Shift Buffer
func (r *RegisterShiftbufhwsType) GetShiftbufhws() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterShiftbufhwsFieldShiftbufhwsMask) >> RegisterShiftbufhwsFieldShiftbufhwsShift)
}

// SetShiftbufhws Shift Buffer
func (r *RegisterShiftbufhwsType) SetShiftbufhws(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftbufhwsFieldShiftbufhwsMask)|(uint32(value)<<RegisterShiftbufhwsFieldShiftbufhwsShift))
}

// RegisterShiftbufnisType Shifter Buffer N Nibble Swapped Register
type RegisterShiftbufnisType uint32

func (r *RegisterShiftbufnisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShiftbufnisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShiftbufnisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShiftbufnisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShiftbufnisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShiftbufnisFieldShiftbufnisShift = 0
	RegisterShiftbufnisFieldShiftbufnisMask  = 0xffffffff
)

// GetShiftbufnis Shift Buffer
func (r *RegisterShiftbufnisType) GetShiftbufnis() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterShiftbufnisFieldShiftbufnisMask) >> RegisterShiftbufnisFieldShiftbufnisShift)
}

// SetShiftbufnis Shift Buffer
func (r *RegisterShiftbufnisType) SetShiftbufnis(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShiftbufnisFieldShiftbufnisMask)|(uint32(value)<<RegisterShiftbufnisFieldShiftbufnisShift))
}
