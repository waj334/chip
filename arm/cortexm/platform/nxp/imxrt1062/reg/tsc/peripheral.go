//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package tsc

import (
	"unsafe"
	"volatile"
)

var (
	Tsc = (*_tsc)(unsafe.Pointer(uintptr(0x400e0000)))
)

type _tsc struct {
	Basicsetting  RegisterBasicsettingType
	_             [12]byte
	Prechargetime RegisterPrechargetimeType
	_             [12]byte
	Flowcontrol   RegisterFlowcontrolType
	_             [12]byte
	Measeurevalue RegisterMeaseurevalueType
	_             [12]byte
	Inten         RegisterIntenType
	_             [12]byte
	Intsigen      RegisterIntsigenType
	_             [12]byte
	Intstatus     RegisterIntstatusType
	_             [12]byte
	Debugmode     RegisterDebugmodeType
	_             [12]byte
	Debugmode2    RegisterDebugmode2Type
}

// RegisterBasicsettingType no description available
type RegisterBasicsettingType uint32

func (r *RegisterBasicsettingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBasicsettingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBasicsettingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBasicsettingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBasicsettingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterBasicsettingFieldAuto_measureEnumType bool

const (
	// RegisterBasicsettingFieldAutomeasureEnumAuto_measure_0 Disable Auto Measure
	RegisterBasicsettingFieldAutomeasureEnumAuto_measure_0 RegisterBasicsettingFieldAuto_measureEnumType = false

	// RegisterBasicsettingFieldAutomeasureEnumAuto_measure_1 Auto Measure
	RegisterBasicsettingFieldAutomeasureEnumAuto_measure_1 RegisterBasicsettingFieldAuto_measureEnumType = true

	RegisterBasicsettingFieldAutomeasureShift = 0
	RegisterBasicsettingFieldAutomeasureMask  = 0x1
)

// GetAutomeasure Auto Measure
func (r *RegisterBasicsettingType) GetAutomeasure() RegisterBasicsettingFieldAuto_measureEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBasicsettingFieldAutomeasureMask) != 0
}

// SetAutomeasure Auto Measure
func (r *RegisterBasicsettingType) SetAutomeasure(value RegisterBasicsettingFieldAuto_measureEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBasicsettingFieldAutomeasureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBasicsettingFieldAutomeasureMask)
	}
}

type RegisterBasicsettingField_4_5_wireEnumType bool

const (
	// RegisterBasicsettingField45wireEnum4_5_wire_0 4-Wire Detection Mode
	RegisterBasicsettingField45wireEnum4_5_wire_0 RegisterBasicsettingField_4_5_wireEnumType = false

	// RegisterBasicsettingField45wireEnum4_5_wire_1 5-Wire Detection Mode
	RegisterBasicsettingField45wireEnum4_5_wire_1 RegisterBasicsettingField_4_5_wireEnumType = true

	RegisterBasicsettingField45wireShift = 4
	RegisterBasicsettingField45wireMask  = 0x10
)

// GetN45wire 4/5 Wire detection
func (r *RegisterBasicsettingType) GetN45wire() RegisterBasicsettingField_4_5_wireEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBasicsettingField45wireMask) != 0
}

// SetN45wire 4/5 Wire detection
func (r *RegisterBasicsettingType) SetN45wire(value RegisterBasicsettingField_4_5_wireEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBasicsettingField45wireMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBasicsettingField45wireMask)
	}
}

const (
	RegisterBasicsettingFieldMeasuredelaytimeShift = 8
	RegisterBasicsettingFieldMeasuredelaytimeMask  = 0xffffff00
)

// GetMeasuredelaytime Measure Delay Time
func (r *RegisterBasicsettingType) GetMeasuredelaytime() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBasicsettingFieldMeasuredelaytimeMask) >> RegisterBasicsettingFieldMeasuredelaytimeShift)
}

// SetMeasuredelaytime Measure Delay Time
func (r *RegisterBasicsettingType) SetMeasuredelaytime(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBasicsettingFieldMeasuredelaytimeMask)|(uint32(value)<<RegisterBasicsettingFieldMeasuredelaytimeShift))
}

// RegisterPrechargetimeType no description available
type RegisterPrechargetimeType uint32

func (r *RegisterPrechargetimeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrechargetimeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrechargetimeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrechargetimeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrechargetimeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrechargetimeFieldPrechargetimeShift = 0
	RegisterPrechargetimeFieldPrechargetimeMask  = 0xffffffff
)

// GetPrechargetime Before detection, the top screen needs some time before being pulled up to a high voltage.
func (r *RegisterPrechargetimeType) GetPrechargetime() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPrechargetimeFieldPrechargetimeMask) >> RegisterPrechargetimeFieldPrechargetimeShift)
}

// SetPrechargetime Before detection, the top screen needs some time before being pulled up to a high voltage.
func (r *RegisterPrechargetimeType) SetPrechargetime(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrechargetimeFieldPrechargetimeMask)|(uint32(value)<<RegisterPrechargetimeFieldPrechargetimeShift))
}

// RegisterFlowcontrolType Flow Control
type RegisterFlowcontrolType uint32

func (r *RegisterFlowcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlowcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlowcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlowcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlowcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlowcontrolFieldSwrstShift = 0
	RegisterFlowcontrolFieldSwrstMask  = 0x1
)

// GetSwrst Soft Reset
func (r *RegisterFlowcontrolType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowcontrolFieldSwrstMask) != 0
}

// SetSwrst Soft Reset
func (r *RegisterFlowcontrolType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowcontrolFieldSwrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowcontrolFieldSwrstMask)
	}
}

type RegisterFlowcontrolFieldStart_measureEnumType bool

const (
	// RegisterFlowcontrolFieldStartmeasureEnumStart_measure_0 Do not start measure for now
	RegisterFlowcontrolFieldStartmeasureEnumStart_measure_0 RegisterFlowcontrolFieldStart_measureEnumType = false

	// RegisterFlowcontrolFieldStartmeasureEnumStart_measure_1 Start measure the X/Y coordinate value
	RegisterFlowcontrolFieldStartmeasureEnumStart_measure_1 RegisterFlowcontrolFieldStart_measureEnumType = true

	RegisterFlowcontrolFieldStartmeasureShift = 4
	RegisterFlowcontrolFieldStartmeasureMask  = 0x10
)

// GetStartmeasure Start Measure
func (r *RegisterFlowcontrolType) GetStartmeasure() RegisterFlowcontrolFieldStart_measureEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowcontrolFieldStartmeasureMask) != 0
}

// SetStartmeasure Start Measure
func (r *RegisterFlowcontrolType) SetStartmeasure(value RegisterFlowcontrolFieldStart_measureEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowcontrolFieldStartmeasureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowcontrolFieldStartmeasureMask)
	}
}

type RegisterFlowcontrolFieldDrop_measureEnumType bool

const (
	// RegisterFlowcontrolFieldDropmeasureEnumDrop_measure_0 Do not drop measure for now
	RegisterFlowcontrolFieldDropmeasureEnumDrop_measure_0 RegisterFlowcontrolFieldDrop_measureEnumType = false

	// RegisterFlowcontrolFieldDropmeasureEnumDrop_measure_1 Drop the measure and controller return to idle status
	RegisterFlowcontrolFieldDropmeasureEnumDrop_measure_1 RegisterFlowcontrolFieldDrop_measureEnumType = true

	RegisterFlowcontrolFieldDropmeasureShift = 8
	RegisterFlowcontrolFieldDropmeasureMask  = 0x100
)

// GetDropmeasure Drop Measure
func (r *RegisterFlowcontrolType) GetDropmeasure() RegisterFlowcontrolFieldDrop_measureEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowcontrolFieldDropmeasureMask) != 0
}

// SetDropmeasure Drop Measure
func (r *RegisterFlowcontrolType) SetDropmeasure(value RegisterFlowcontrolFieldDrop_measureEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowcontrolFieldDropmeasureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowcontrolFieldDropmeasureMask)
	}
}

type RegisterFlowcontrolFieldStart_senseEnumType bool

const (
	// RegisterFlowcontrolFieldStartsenseEnumStart_sense_0 Stay at idle status
	RegisterFlowcontrolFieldStartsenseEnumStart_sense_0 RegisterFlowcontrolFieldStart_senseEnumType = false

	// RegisterFlowcontrolFieldStartsenseEnumStart_sense_1 Start sense detection and (if auto_measure set to 1) measure after detect a touch
	RegisterFlowcontrolFieldStartsenseEnumStart_sense_1 RegisterFlowcontrolFieldStart_senseEnumType = true

	RegisterFlowcontrolFieldStartsenseShift = 12
	RegisterFlowcontrolFieldStartsenseMask  = 0x1000
)

// GetStartsense Start Sense
func (r *RegisterFlowcontrolType) GetStartsense() RegisterFlowcontrolFieldStart_senseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowcontrolFieldStartsenseMask) != 0
}

// SetStartsense Start Sense
func (r *RegisterFlowcontrolType) SetStartsense(value RegisterFlowcontrolFieldStart_senseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowcontrolFieldStartsenseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowcontrolFieldStartsenseMask)
	}
}

type RegisterFlowcontrolFieldDisableEnumType bool

const (
	// RegisterFlowcontrolFieldDisableEnumDisable_0 Leave HW state machine control
	RegisterFlowcontrolFieldDisableEnumDisable_0 RegisterFlowcontrolFieldDisableEnumType = false

	// RegisterFlowcontrolFieldDisableEnumDisable_1 SW set to idle status
	RegisterFlowcontrolFieldDisableEnumDisable_1 RegisterFlowcontrolFieldDisableEnumType = true

	RegisterFlowcontrolFieldDisableShift = 16
	RegisterFlowcontrolFieldDisableMask  = 0x10000
)

// GetDisable This bit is for SW disable registers
func (r *RegisterFlowcontrolType) GetDisable() RegisterFlowcontrolFieldDisableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowcontrolFieldDisableMask) != 0
}

// SetDisable This bit is for SW disable registers
func (r *RegisterFlowcontrolType) SetDisable(value RegisterFlowcontrolFieldDisableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowcontrolFieldDisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowcontrolFieldDisableMask)
	}
}

// RegisterMeaseurevalueType Measure Value
type RegisterMeaseurevalueType uint32

func (r *RegisterMeaseurevalueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMeaseurevalueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMeaseurevalueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMeaseurevalueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMeaseurevalueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMeaseurevalueFieldYvalueShift = 0
	RegisterMeaseurevalueFieldYvalueMask  = 0xfff
)

// GetYvalue Y Value
func (r *RegisterMeaseurevalueType) GetYvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMeaseurevalueFieldYvalueMask) >> RegisterMeaseurevalueFieldYvalueShift)
}

const (
	RegisterMeaseurevalueFieldXvalueShift = 16
	RegisterMeaseurevalueFieldXvalueMask  = 0xfff0000
)

// GetXvalue X Value
func (r *RegisterMeaseurevalueType) GetXvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMeaseurevalueFieldXvalueMask) >> RegisterMeaseurevalueFieldXvalueShift)
}

// RegisterIntenType Interrupt Enable
type RegisterIntenType uint32

func (r *RegisterIntenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenFieldMeasure_int_enEnumType bool

const (
	// RegisterIntenFieldMeasureintenEnumMeasure_int_en_0 Disable measure interrupt
	RegisterIntenFieldMeasureintenEnumMeasure_int_en_0 RegisterIntenFieldMeasure_int_enEnumType = false

	// RegisterIntenFieldMeasureintenEnumMeasure_int_en_1 Enable measure interrupt
	RegisterIntenFieldMeasureintenEnumMeasure_int_en_1 RegisterIntenFieldMeasure_int_enEnumType = true

	RegisterIntenFieldMeasureintenShift = 0
	RegisterIntenFieldMeasureintenMask  = 0x1
)

// GetMeasureinten Measure Interrupt Enable
func (r *RegisterIntenType) GetMeasureinten() RegisterIntenFieldMeasure_int_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldMeasureintenMask) != 0
}

// SetMeasureinten Measure Interrupt Enable
func (r *RegisterIntenType) SetMeasureinten(value RegisterIntenFieldMeasure_int_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldMeasureintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldMeasureintenMask)
	}
}

type RegisterIntenFieldDetect_int_enEnumType bool

const (
	// RegisterIntenFieldDetectintenEnumDetect_int_en_0 Disable detect interrupt
	RegisterIntenFieldDetectintenEnumDetect_int_en_0 RegisterIntenFieldDetect_int_enEnumType = false

	// RegisterIntenFieldDetectintenEnumDetect_int_en_1 Enable detect interrupt
	RegisterIntenFieldDetectintenEnumDetect_int_en_1 RegisterIntenFieldDetect_int_enEnumType = true

	RegisterIntenFieldDetectintenShift = 4
	RegisterIntenFieldDetectintenMask  = 0x10
)

// GetDetectinten Detect Interrupt Enable
func (r *RegisterIntenType) GetDetectinten() RegisterIntenFieldDetect_int_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldDetectintenMask) != 0
}

// SetDetectinten Detect Interrupt Enable
func (r *RegisterIntenType) SetDetectinten(value RegisterIntenFieldDetect_int_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldDetectintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldDetectintenMask)
	}
}

type RegisterIntenFieldIdle_sw_int_enEnumType bool

const (
	// RegisterIntenFieldIdleswintenEnumIdle_sw_int_en_0 Disable idle software interrupt
	RegisterIntenFieldIdleswintenEnumIdle_sw_int_en_0 RegisterIntenFieldIdle_sw_int_enEnumType = false

	// RegisterIntenFieldIdleswintenEnumIdle_sw_int_en_1 Enable idle software interrupt
	RegisterIntenFieldIdleswintenEnumIdle_sw_int_en_1 RegisterIntenFieldIdle_sw_int_enEnumType = true

	RegisterIntenFieldIdleswintenShift = 12
	RegisterIntenFieldIdleswintenMask  = 0x1000
)

// GetIdleswinten Idle Software Interrupt Enable
func (r *RegisterIntenType) GetIdleswinten() RegisterIntenFieldIdle_sw_int_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldIdleswintenMask) != 0
}

// SetIdleswinten Idle Software Interrupt Enable
func (r *RegisterIntenType) SetIdleswinten(value RegisterIntenFieldIdle_sw_int_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldIdleswintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldIdleswintenMask)
	}
}

// RegisterIntsigenType Interrupt Signal Enable
type RegisterIntsigenType uint32

func (r *RegisterIntsigenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsigenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsigenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsigenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsigenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntsigenFieldMeasuresigenShift = 0
	RegisterIntsigenFieldMeasuresigenMask  = 0x1
)

// GetMeasuresigen Measure Signal Enable
func (r *RegisterIntsigenType) GetMeasuresigen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsigenFieldMeasuresigenMask) != 0
}

// SetMeasuresigen Measure Signal Enable
func (r *RegisterIntsigenType) SetMeasuresigen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsigenFieldMeasuresigenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsigenFieldMeasuresigenMask)
	}
}

type RegisterIntsigenFieldDetect_sig_enEnumType bool

const (
	// RegisterIntsigenFieldDetectsigenEnumDetect_sig_en_0 Disable detect signal
	RegisterIntsigenFieldDetectsigenEnumDetect_sig_en_0 RegisterIntsigenFieldDetect_sig_enEnumType = false

	// RegisterIntsigenFieldDetectsigenEnumDetect_sig_en_1 Enable detect signal
	RegisterIntsigenFieldDetectsigenEnumDetect_sig_en_1 RegisterIntsigenFieldDetect_sig_enEnumType = true

	RegisterIntsigenFieldDetectsigenShift = 4
	RegisterIntsigenFieldDetectsigenMask  = 0x10
)

// GetDetectsigen Detect Signal Enable
func (r *RegisterIntsigenType) GetDetectsigen() RegisterIntsigenFieldDetect_sig_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsigenFieldDetectsigenMask) != 0
}

// SetDetectsigen Detect Signal Enable
func (r *RegisterIntsigenType) SetDetectsigen(value RegisterIntsigenFieldDetect_sig_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsigenFieldDetectsigenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsigenFieldDetectsigenMask)
	}
}

type RegisterIntsigenFieldValid_sig_enEnumType bool

const (
	// RegisterIntsigenFieldValidsigenEnumValid_sig_en_0 Disable valid signal
	RegisterIntsigenFieldValidsigenEnumValid_sig_en_0 RegisterIntsigenFieldValid_sig_enEnumType = false

	// RegisterIntsigenFieldValidsigenEnumValid_sig_en_1 Enable valid signal
	RegisterIntsigenFieldValidsigenEnumValid_sig_en_1 RegisterIntsigenFieldValid_sig_enEnumType = true

	RegisterIntsigenFieldValidsigenShift = 8
	RegisterIntsigenFieldValidsigenMask  = 0x100
)

// GetValidsigen Valid Signal Enable
func (r *RegisterIntsigenType) GetValidsigen() RegisterIntsigenFieldValid_sig_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsigenFieldValidsigenMask) != 0
}

// SetValidsigen Valid Signal Enable
func (r *RegisterIntsigenType) SetValidsigen(value RegisterIntsigenFieldValid_sig_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsigenFieldValidsigenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsigenFieldValidsigenMask)
	}
}

type RegisterIntsigenFieldIdle_sw_sig_enEnumType bool

const (
	// RegisterIntsigenFieldIdleswsigenEnumIdle_sw_sig_en_0 Disable idle software signal
	RegisterIntsigenFieldIdleswsigenEnumIdle_sw_sig_en_0 RegisterIntsigenFieldIdle_sw_sig_enEnumType = false

	// RegisterIntsigenFieldIdleswsigenEnumIdle_sw_sig_en_1 Enable idle software signal
	RegisterIntsigenFieldIdleswsigenEnumIdle_sw_sig_en_1 RegisterIntsigenFieldIdle_sw_sig_enEnumType = true

	RegisterIntsigenFieldIdleswsigenShift = 12
	RegisterIntsigenFieldIdleswsigenMask  = 0x1000
)

// GetIdleswsigen Idle Software Signal Enable
func (r *RegisterIntsigenType) GetIdleswsigen() RegisterIntsigenFieldIdle_sw_sig_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsigenFieldIdleswsigenMask) != 0
}

// SetIdleswsigen Idle Software Signal Enable
func (r *RegisterIntsigenType) SetIdleswsigen(value RegisterIntsigenFieldIdle_sw_sig_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsigenFieldIdleswsigenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsigenFieldIdleswsigenMask)
	}
}

// RegisterIntstatusType Intterrupt Status
type RegisterIntstatusType uint32

func (r *RegisterIntstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntstatusFieldMeasureEnumType bool

const (
	// RegisterIntstatusFieldMeasureEnumMeasure_0 Does not exist a measure signal
	RegisterIntstatusFieldMeasureEnumMeasure_0 RegisterIntstatusFieldMeasureEnumType = false

	// RegisterIntstatusFieldMeasureEnumMeasure_1 Exist a measure signal
	RegisterIntstatusFieldMeasureEnumMeasure_1 RegisterIntstatusFieldMeasureEnumType = true

	RegisterIntstatusFieldMeasureShift = 0
	RegisterIntstatusFieldMeasureMask  = 0x1
)

// GetMeasure Measure Signal
func (r *RegisterIntstatusType) GetMeasure() RegisterIntstatusFieldMeasureEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldMeasureMask) != 0
}

// SetMeasure Measure Signal
func (r *RegisterIntstatusType) SetMeasure(value RegisterIntstatusFieldMeasureEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusFieldMeasureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusFieldMeasureMask)
	}
}

type RegisterIntstatusFieldDetectEnumType bool

const (
	// RegisterIntstatusFieldDetectEnumDetect_0 Does not exist a detect signal
	RegisterIntstatusFieldDetectEnumDetect_0 RegisterIntstatusFieldDetectEnumType = false

	// RegisterIntstatusFieldDetectEnumDetect_1 Exist detect signal
	RegisterIntstatusFieldDetectEnumDetect_1 RegisterIntstatusFieldDetectEnumType = true

	RegisterIntstatusFieldDetectShift = 4
	RegisterIntstatusFieldDetectMask  = 0x10
)

// GetDetect Detect Signal
func (r *RegisterIntstatusType) GetDetect() RegisterIntstatusFieldDetectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldDetectMask) != 0
}

// SetDetect Detect Signal
func (r *RegisterIntstatusType) SetDetect(value RegisterIntstatusFieldDetectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusFieldDetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusFieldDetectMask)
	}
}

type RegisterIntstatusFieldValidEnumType bool

const (
	// RegisterIntstatusFieldValidEnumValid_0 There is no touch detected after measurement, indicates that the measured value is not valid
	RegisterIntstatusFieldValidEnumValid_0 RegisterIntstatusFieldValidEnumType = false

	// RegisterIntstatusFieldValidEnumValid_1 There is touch detection after measurement, indicates that the measure is valid
	RegisterIntstatusFieldValidEnumValid_1 RegisterIntstatusFieldValidEnumType = true

	RegisterIntstatusFieldValidShift = 8
	RegisterIntstatusFieldValidMask  = 0x100
)

// GetValid Valid Signal
func (r *RegisterIntstatusType) GetValid() RegisterIntstatusFieldValidEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldValidMask) != 0
}

// SetValid Valid Signal
func (r *RegisterIntstatusType) SetValid(value RegisterIntstatusFieldValidEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusFieldValidMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusFieldValidMask)
	}
}

type RegisterIntstatusFieldIdle_swEnumType bool

const (
	// RegisterIntstatusFieldIdleswEnumIdle_sw_0 Haven't return to idle status
	RegisterIntstatusFieldIdleswEnumIdle_sw_0 RegisterIntstatusFieldIdle_swEnumType = false

	// RegisterIntstatusFieldIdleswEnumIdle_sw_1 Already return to idle status
	RegisterIntstatusFieldIdleswEnumIdle_sw_1 RegisterIntstatusFieldIdle_swEnumType = true

	RegisterIntstatusFieldIdleswShift = 12
	RegisterIntstatusFieldIdleswMask  = 0x1000
)

// GetIdlesw Idle Software
func (r *RegisterIntstatusType) GetIdlesw() RegisterIntstatusFieldIdle_swEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldIdleswMask) != 0
}

// SetIdlesw Idle Software
func (r *RegisterIntstatusType) SetIdlesw(value RegisterIntstatusFieldIdle_swEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusFieldIdleswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusFieldIdleswMask)
	}
}

// RegisterDebugmodeType no description available
type RegisterDebugmodeType uint32

func (r *RegisterDebugmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebugmodeFieldAdcconvvalueShift = 0
	RegisterDebugmodeFieldAdcconvvalueMask  = 0xfff
)

// GetAdcconvvalue ADC Conversion Value
func (r *RegisterDebugmodeType) GetAdcconvvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDebugmodeFieldAdcconvvalueMask) >> RegisterDebugmodeFieldAdcconvvalueShift)
}

const (
	RegisterDebugmodeFieldAdccocoShift = 12
	RegisterDebugmodeFieldAdccocoMask  = 0x1000
)

// GetAdccoco ADC COCO Signal
func (r *RegisterDebugmodeType) GetAdccoco() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmodeFieldAdccocoMask) != 0
}

const (
	RegisterDebugmodeFieldExthwtsShift = 16
	RegisterDebugmodeFieldExthwtsMask  = 0x1f0000
)

// GetExthwts Hardware Trigger Select Signal
func (r *RegisterDebugmodeType) GetExthwts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugmodeFieldExthwtsMask) >> RegisterDebugmodeFieldExthwtsShift)
}

// SetExthwts Hardware Trigger Select Signal
func (r *RegisterDebugmodeType) SetExthwts(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugmodeFieldExthwtsMask)|(uint32(value)<<RegisterDebugmodeFieldExthwtsShift))
}

type RegisterDebugmodeFieldTriggerEnumType bool

const (
	// RegisterDebugmodeFieldTriggerEnumTrigger_0 No hardware trigger signal
	RegisterDebugmodeFieldTriggerEnumTrigger_0 RegisterDebugmodeFieldTriggerEnumType = false

	// RegisterDebugmodeFieldTriggerEnumTrigger_1 Hardware trigger signal, the signal must last at least 1 ips clock period
	RegisterDebugmodeFieldTriggerEnumTrigger_1 RegisterDebugmodeFieldTriggerEnumType = true

	RegisterDebugmodeFieldTriggerShift = 24
	RegisterDebugmodeFieldTriggerMask  = 0x1000000
)

// GetTrigger Trigger
func (r *RegisterDebugmodeType) GetTrigger() RegisterDebugmodeFieldTriggerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmodeFieldTriggerMask) != 0
}

// SetTrigger Trigger
func (r *RegisterDebugmodeType) SetTrigger(value RegisterDebugmodeFieldTriggerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmodeFieldTriggerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmodeFieldTriggerMask)
	}
}

type RegisterDebugmodeFieldAdc_coco_clearEnumType bool

const (
	// RegisterDebugmodeFieldAdccococlearEnumAdc_coco_clear_0 No ADC COCO clear
	RegisterDebugmodeFieldAdccococlearEnumAdc_coco_clear_0 RegisterDebugmodeFieldAdc_coco_clearEnumType = false

	// RegisterDebugmodeFieldAdccococlearEnumAdc_coco_clear_1 Set ADC COCO clear
	RegisterDebugmodeFieldAdccococlearEnumAdc_coco_clear_1 RegisterDebugmodeFieldAdc_coco_clearEnumType = true

	RegisterDebugmodeFieldAdccococlearShift = 25
	RegisterDebugmodeFieldAdccococlearMask  = 0x2000000
)

// GetAdccococlear ADC Coco Clear
func (r *RegisterDebugmodeType) GetAdccococlear() RegisterDebugmodeFieldAdc_coco_clearEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmodeFieldAdccococlearMask) != 0
}

// SetAdccococlear ADC Coco Clear
func (r *RegisterDebugmodeType) SetAdccococlear(value RegisterDebugmodeFieldAdc_coco_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmodeFieldAdccococlearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmodeFieldAdccococlearMask)
	}
}

type RegisterDebugmodeFieldAdc_coco_clear_disableEnumType bool

const (
	// RegisterDebugmodeFieldAdccococleardisableEnumAdc_coco_clear_disable_0 Allow TSC hardware generates ADC COCO clear
	RegisterDebugmodeFieldAdccococleardisableEnumAdc_coco_clear_disable_0 RegisterDebugmodeFieldAdc_coco_clear_disableEnumType = false

	// RegisterDebugmodeFieldAdccococleardisableEnumAdc_coco_clear_disable_1 Prevent TSC from generate ADC COCO clear signal
	RegisterDebugmodeFieldAdccococleardisableEnumAdc_coco_clear_disable_1 RegisterDebugmodeFieldAdc_coco_clear_disableEnumType = true

	RegisterDebugmodeFieldAdccococleardisableShift = 26
	RegisterDebugmodeFieldAdccococleardisableMask  = 0x4000000
)

// GetAdccococleardisable ADC COCO Clear Disable
func (r *RegisterDebugmodeType) GetAdccococleardisable() RegisterDebugmodeFieldAdc_coco_clear_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmodeFieldAdccococleardisableMask) != 0
}

// SetAdccococleardisable ADC COCO Clear Disable
func (r *RegisterDebugmodeType) SetAdccococleardisable(value RegisterDebugmodeFieldAdc_coco_clear_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmodeFieldAdccococleardisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmodeFieldAdccococleardisableMask)
	}
}

type RegisterDebugmodeFieldDebug_enEnumType bool

const (
	// RegisterDebugmodeFieldDebugenEnumDebug_en_0 Enable debug mode
	RegisterDebugmodeFieldDebugenEnumDebug_en_0 RegisterDebugmodeFieldDebug_enEnumType = false

	// RegisterDebugmodeFieldDebugenEnumDebug_en_1 Disable debug mode
	RegisterDebugmodeFieldDebugenEnumDebug_en_1 RegisterDebugmodeFieldDebug_enEnumType = true

	RegisterDebugmodeFieldDebugenShift = 28
	RegisterDebugmodeFieldDebugenMask  = 0x10000000
)

// GetDebugen Debug Enable
func (r *RegisterDebugmodeType) GetDebugen() RegisterDebugmodeFieldDebug_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmodeFieldDebugenMask) != 0
}

// SetDebugen Debug Enable
func (r *RegisterDebugmodeType) SetDebugen(value RegisterDebugmodeFieldDebug_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmodeFieldDebugenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmodeFieldDebugenMask)
	}
}

// RegisterDebugmode2Type no description available
type RegisterDebugmode2Type uint32

func (r *RegisterDebugmode2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugmode2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugmode2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugmode2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugmode2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDebugmode2FieldXpul_pull_downEnumType bool

const (
	// RegisterDebugmode2FieldXpulpulldownEnumXpul_pull_down_0 Close the switch
	RegisterDebugmode2FieldXpulpulldownEnumXpul_pull_down_0 RegisterDebugmode2FieldXpul_pull_downEnumType = false

	// RegisterDebugmode2FieldXpulpulldownEnumXpul_pull_down_1 Open up the switch
	RegisterDebugmode2FieldXpulpulldownEnumXpul_pull_down_1 RegisterDebugmode2FieldXpul_pull_downEnumType = true

	RegisterDebugmode2FieldXpulpulldownShift = 0
	RegisterDebugmode2FieldXpulpulldownMask  = 0x1
)

// GetXpulpulldown XPUL Wire Pull Down Switch
func (r *RegisterDebugmode2Type) GetXpulpulldown() RegisterDebugmode2FieldXpul_pull_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldXpulpulldownMask) != 0
}

// SetXpulpulldown XPUL Wire Pull Down Switch
func (r *RegisterDebugmode2Type) SetXpulpulldown(value RegisterDebugmode2FieldXpul_pull_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldXpulpulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldXpulpulldownMask)
	}
}

type RegisterDebugmode2FieldXpul_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldXpulpullupEnumXpul_pull_up_0 Close the switch
	RegisterDebugmode2FieldXpulpullupEnumXpul_pull_up_0 RegisterDebugmode2FieldXpul_pull_upEnumType = false

	// RegisterDebugmode2FieldXpulpullupEnumXpul_pull_up_1 Open up the switch
	RegisterDebugmode2FieldXpulpullupEnumXpul_pull_up_1 RegisterDebugmode2FieldXpul_pull_upEnumType = true

	RegisterDebugmode2FieldXpulpullupShift = 1
	RegisterDebugmode2FieldXpulpullupMask  = 0x2
)

// GetXpulpullup XPUL Wire Pull Up Switch
func (r *RegisterDebugmode2Type) GetXpulpullup() RegisterDebugmode2FieldXpul_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldXpulpullupMask) != 0
}

// SetXpulpullup XPUL Wire Pull Up Switch
func (r *RegisterDebugmode2Type) SetXpulpullup(value RegisterDebugmode2FieldXpul_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldXpulpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldXpulpullupMask)
	}
}

type RegisterDebugmode2FieldXpul_200k_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldXpul200kpullupEnumXpul_200k_pull_up_0 Close the switch
	RegisterDebugmode2FieldXpul200kpullupEnumXpul_200k_pull_up_0 RegisterDebugmode2FieldXpul_200k_pull_upEnumType = false

	// RegisterDebugmode2FieldXpul200kpullupEnumXpul_200k_pull_up_1 Open up the switch
	RegisterDebugmode2FieldXpul200kpullupEnumXpul_200k_pull_up_1 RegisterDebugmode2FieldXpul_200k_pull_upEnumType = true

	RegisterDebugmode2FieldXpul200kpullupShift = 2
	RegisterDebugmode2FieldXpul200kpullupMask  = 0x4
)

// GetXpul200kpullup XPUL Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) GetXpul200kpullup() RegisterDebugmode2FieldXpul_200k_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldXpul200kpullupMask) != 0
}

// SetXpul200kpullup XPUL Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) SetXpul200kpullup(value RegisterDebugmode2FieldXpul_200k_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldXpul200kpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldXpul200kpullupMask)
	}
}

type RegisterDebugmode2FieldXnur_pull_downEnumType bool

const (
	// RegisterDebugmode2FieldXnurpulldownEnumXnur_pull_down_0 Close the switch
	RegisterDebugmode2FieldXnurpulldownEnumXnur_pull_down_0 RegisterDebugmode2FieldXnur_pull_downEnumType = false

	// RegisterDebugmode2FieldXnurpulldownEnumXnur_pull_down_1 Open up the switch
	RegisterDebugmode2FieldXnurpulldownEnumXnur_pull_down_1 RegisterDebugmode2FieldXnur_pull_downEnumType = true

	RegisterDebugmode2FieldXnurpulldownShift = 3
	RegisterDebugmode2FieldXnurpulldownMask  = 0x8
)

// GetXnurpulldown XNUR Wire Pull Down Switch
func (r *RegisterDebugmode2Type) GetXnurpulldown() RegisterDebugmode2FieldXnur_pull_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldXnurpulldownMask) != 0
}

// SetXnurpulldown XNUR Wire Pull Down Switch
func (r *RegisterDebugmode2Type) SetXnurpulldown(value RegisterDebugmode2FieldXnur_pull_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldXnurpulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldXnurpulldownMask)
	}
}

type RegisterDebugmode2FieldXnur_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldXnurpullupEnumXnur_pull_up_0 Close the switch
	RegisterDebugmode2FieldXnurpullupEnumXnur_pull_up_0 RegisterDebugmode2FieldXnur_pull_upEnumType = false

	// RegisterDebugmode2FieldXnurpullupEnumXnur_pull_up_1 Open up the switch
	RegisterDebugmode2FieldXnurpullupEnumXnur_pull_up_1 RegisterDebugmode2FieldXnur_pull_upEnumType = true

	RegisterDebugmode2FieldXnurpullupShift = 4
	RegisterDebugmode2FieldXnurpullupMask  = 0x10
)

// GetXnurpullup XNUR Wire Pull Up Switch
func (r *RegisterDebugmode2Type) GetXnurpullup() RegisterDebugmode2FieldXnur_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldXnurpullupMask) != 0
}

// SetXnurpullup XNUR Wire Pull Up Switch
func (r *RegisterDebugmode2Type) SetXnurpullup(value RegisterDebugmode2FieldXnur_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldXnurpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldXnurpullupMask)
	}
}

type RegisterDebugmode2FieldXnur_200k_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldXnur200kpullupEnumXnur_200k_pull_up_0 Close the switch
	RegisterDebugmode2FieldXnur200kpullupEnumXnur_200k_pull_up_0 RegisterDebugmode2FieldXnur_200k_pull_upEnumType = false

	// RegisterDebugmode2FieldXnur200kpullupEnumXnur_200k_pull_up_1 Open up the switch
	RegisterDebugmode2FieldXnur200kpullupEnumXnur_200k_pull_up_1 RegisterDebugmode2FieldXnur_200k_pull_upEnumType = true

	RegisterDebugmode2FieldXnur200kpullupShift = 5
	RegisterDebugmode2FieldXnur200kpullupMask  = 0x20
)

// GetXnur200kpullup XNUR Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) GetXnur200kpullup() RegisterDebugmode2FieldXnur_200k_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldXnur200kpullupMask) != 0
}

// SetXnur200kpullup XNUR Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) SetXnur200kpullup(value RegisterDebugmode2FieldXnur_200k_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldXnur200kpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldXnur200kpullupMask)
	}
}

type RegisterDebugmode2FieldYpll_pull_downEnumType bool

const (
	// RegisterDebugmode2FieldYpllpulldownEnumYpll_pull_down_0 Close the switch
	RegisterDebugmode2FieldYpllpulldownEnumYpll_pull_down_0 RegisterDebugmode2FieldYpll_pull_downEnumType = false

	// RegisterDebugmode2FieldYpllpulldownEnumYpll_pull_down_1 Open up the switch
	RegisterDebugmode2FieldYpllpulldownEnumYpll_pull_down_1 RegisterDebugmode2FieldYpll_pull_downEnumType = true

	RegisterDebugmode2FieldYpllpulldownShift = 6
	RegisterDebugmode2FieldYpllpulldownMask  = 0x40
)

// GetYpllpulldown YPLL Wire Pull Down Switch
func (r *RegisterDebugmode2Type) GetYpllpulldown() RegisterDebugmode2FieldYpll_pull_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldYpllpulldownMask) != 0
}

// SetYpllpulldown YPLL Wire Pull Down Switch
func (r *RegisterDebugmode2Type) SetYpllpulldown(value RegisterDebugmode2FieldYpll_pull_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldYpllpulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldYpllpulldownMask)
	}
}

type RegisterDebugmode2FieldYpll_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldYpllpullupEnumYpll_pull_up_0 Close the switch
	RegisterDebugmode2FieldYpllpullupEnumYpll_pull_up_0 RegisterDebugmode2FieldYpll_pull_upEnumType = false

	// RegisterDebugmode2FieldYpllpullupEnumYpll_pull_up_1 Open the switch
	RegisterDebugmode2FieldYpllpullupEnumYpll_pull_up_1 RegisterDebugmode2FieldYpll_pull_upEnumType = true

	RegisterDebugmode2FieldYpllpullupShift = 7
	RegisterDebugmode2FieldYpllpullupMask  = 0x80
)

// GetYpllpullup YPLL Wire Pull Up Switch
func (r *RegisterDebugmode2Type) GetYpllpullup() RegisterDebugmode2FieldYpll_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldYpllpullupMask) != 0
}

// SetYpllpullup YPLL Wire Pull Up Switch
func (r *RegisterDebugmode2Type) SetYpllpullup(value RegisterDebugmode2FieldYpll_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldYpllpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldYpllpullupMask)
	}
}

type RegisterDebugmode2FieldYpll_200k_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldYpll200kpullupEnumYpll_200k_pull_up_0 Close the switch
	RegisterDebugmode2FieldYpll200kpullupEnumYpll_200k_pull_up_0 RegisterDebugmode2FieldYpll_200k_pull_upEnumType = false

	// RegisterDebugmode2FieldYpll200kpullupEnumYpll_200k_pull_up_1 Open up the switch
	RegisterDebugmode2FieldYpll200kpullupEnumYpll_200k_pull_up_1 RegisterDebugmode2FieldYpll_200k_pull_upEnumType = true

	RegisterDebugmode2FieldYpll200kpullupShift = 8
	RegisterDebugmode2FieldYpll200kpullupMask  = 0x100
)

// GetYpll200kpullup YPLL Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) GetYpll200kpullup() RegisterDebugmode2FieldYpll_200k_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldYpll200kpullupMask) != 0
}

// SetYpll200kpullup YPLL Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) SetYpll200kpullup(value RegisterDebugmode2FieldYpll_200k_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldYpll200kpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldYpll200kpullupMask)
	}
}

type RegisterDebugmode2FieldYnlr_pull_downEnumType bool

const (
	// RegisterDebugmode2FieldYnlrpulldownEnumYnlr_pull_down_0 Close the switch
	RegisterDebugmode2FieldYnlrpulldownEnumYnlr_pull_down_0 RegisterDebugmode2FieldYnlr_pull_downEnumType = false

	// RegisterDebugmode2FieldYnlrpulldownEnumYnlr_pull_down_1 Open up the switch
	RegisterDebugmode2FieldYnlrpulldownEnumYnlr_pull_down_1 RegisterDebugmode2FieldYnlr_pull_downEnumType = true

	RegisterDebugmode2FieldYnlrpulldownShift = 9
	RegisterDebugmode2FieldYnlrpulldownMask  = 0x200
)

// GetYnlrpulldown YNLR Wire Pull Down Switch
func (r *RegisterDebugmode2Type) GetYnlrpulldown() RegisterDebugmode2FieldYnlr_pull_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldYnlrpulldownMask) != 0
}

// SetYnlrpulldown YNLR Wire Pull Down Switch
func (r *RegisterDebugmode2Type) SetYnlrpulldown(value RegisterDebugmode2FieldYnlr_pull_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldYnlrpulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldYnlrpulldownMask)
	}
}

type RegisterDebugmode2FieldYnlr_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldYnlrpullupEnumYnlr_pull_up_0 Close the switch
	RegisterDebugmode2FieldYnlrpullupEnumYnlr_pull_up_0 RegisterDebugmode2FieldYnlr_pull_upEnumType = false

	// RegisterDebugmode2FieldYnlrpullupEnumYnlr_pull_up_1 Open up the switch
	RegisterDebugmode2FieldYnlrpullupEnumYnlr_pull_up_1 RegisterDebugmode2FieldYnlr_pull_upEnumType = true

	RegisterDebugmode2FieldYnlrpullupShift = 10
	RegisterDebugmode2FieldYnlrpullupMask  = 0x400
)

// GetYnlrpullup YNLR Wire Pull Up Switch
func (r *RegisterDebugmode2Type) GetYnlrpullup() RegisterDebugmode2FieldYnlr_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldYnlrpullupMask) != 0
}

// SetYnlrpullup YNLR Wire Pull Up Switch
func (r *RegisterDebugmode2Type) SetYnlrpullup(value RegisterDebugmode2FieldYnlr_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldYnlrpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldYnlrpullupMask)
	}
}

type RegisterDebugmode2FieldYnlr_200k_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldYnlr200kpullupEnumYnlr_200k_pull_up_0 Close the switch
	RegisterDebugmode2FieldYnlr200kpullupEnumYnlr_200k_pull_up_0 RegisterDebugmode2FieldYnlr_200k_pull_upEnumType = false

	// RegisterDebugmode2FieldYnlr200kpullupEnumYnlr_200k_pull_up_1 Open up the switch
	RegisterDebugmode2FieldYnlr200kpullupEnumYnlr_200k_pull_up_1 RegisterDebugmode2FieldYnlr_200k_pull_upEnumType = true

	RegisterDebugmode2FieldYnlr200kpullupShift = 11
	RegisterDebugmode2FieldYnlr200kpullupMask  = 0x800
)

// GetYnlr200kpullup YNLR Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) GetYnlr200kpullup() RegisterDebugmode2FieldYnlr_200k_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldYnlr200kpullupMask) != 0
}

// SetYnlr200kpullup YNLR Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) SetYnlr200kpullup(value RegisterDebugmode2FieldYnlr_200k_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldYnlr200kpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldYnlr200kpullupMask)
	}
}

type RegisterDebugmode2FieldWiper_pull_downEnumType bool

const (
	// RegisterDebugmode2FieldWiperpulldownEnumWiper_pull_down_0 Close the switch
	RegisterDebugmode2FieldWiperpulldownEnumWiper_pull_down_0 RegisterDebugmode2FieldWiper_pull_downEnumType = false

	// RegisterDebugmode2FieldWiperpulldownEnumWiper_pull_down_1 Open up the switch
	RegisterDebugmode2FieldWiperpulldownEnumWiper_pull_down_1 RegisterDebugmode2FieldWiper_pull_downEnumType = true

	RegisterDebugmode2FieldWiperpulldownShift = 12
	RegisterDebugmode2FieldWiperpulldownMask  = 0x1000
)

// GetWiperpulldown Wiper Wire Pull Down Switch
func (r *RegisterDebugmode2Type) GetWiperpulldown() RegisterDebugmode2FieldWiper_pull_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldWiperpulldownMask) != 0
}

// SetWiperpulldown Wiper Wire Pull Down Switch
func (r *RegisterDebugmode2Type) SetWiperpulldown(value RegisterDebugmode2FieldWiper_pull_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldWiperpulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldWiperpulldownMask)
	}
}

type RegisterDebugmode2FieldWiper_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldWiperpullupEnumWiper_pull_up_0 Close the switch
	RegisterDebugmode2FieldWiperpullupEnumWiper_pull_up_0 RegisterDebugmode2FieldWiper_pull_upEnumType = false

	// RegisterDebugmode2FieldWiperpullupEnumWiper_pull_up_1 Open up the switch
	RegisterDebugmode2FieldWiperpullupEnumWiper_pull_up_1 RegisterDebugmode2FieldWiper_pull_upEnumType = true

	RegisterDebugmode2FieldWiperpullupShift = 13
	RegisterDebugmode2FieldWiperpullupMask  = 0x2000
)

// GetWiperpullup Wiper Wire Pull Up Switch
func (r *RegisterDebugmode2Type) GetWiperpullup() RegisterDebugmode2FieldWiper_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldWiperpullupMask) != 0
}

// SetWiperpullup Wiper Wire Pull Up Switch
func (r *RegisterDebugmode2Type) SetWiperpullup(value RegisterDebugmode2FieldWiper_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldWiperpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldWiperpullupMask)
	}
}

type RegisterDebugmode2FieldWiper_200k_pull_upEnumType bool

const (
	// RegisterDebugmode2FieldWiper200kpullupEnumWiper_200k_pull_up_0 Close the switch
	RegisterDebugmode2FieldWiper200kpullupEnumWiper_200k_pull_up_0 RegisterDebugmode2FieldWiper_200k_pull_upEnumType = false

	// RegisterDebugmode2FieldWiper200kpullupEnumWiper_200k_pull_up_1 Open up the switch
	RegisterDebugmode2FieldWiper200kpullupEnumWiper_200k_pull_up_1 RegisterDebugmode2FieldWiper_200k_pull_upEnumType = true

	RegisterDebugmode2FieldWiper200kpullupShift = 14
	RegisterDebugmode2FieldWiper200kpullupMask  = 0x4000
)

// GetWiper200kpullup Wiper Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) GetWiper200kpullup() RegisterDebugmode2FieldWiper_200k_pull_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldWiper200kpullupMask) != 0
}

// SetWiper200kpullup Wiper Wire 200K Pull Up Switch
func (r *RegisterDebugmode2Type) SetWiper200kpullup(value RegisterDebugmode2FieldWiper_200k_pull_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldWiper200kpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldWiper200kpullupMask)
	}
}

type RegisterDebugmode2FieldDetect_four_wireEnumType bool

const (
	// RegisterDebugmode2FieldDetectfourwireEnumDetect_four_wire_0 No detect signal
	RegisterDebugmode2FieldDetectfourwireEnumDetect_four_wire_0 RegisterDebugmode2FieldDetect_four_wireEnumType = false

	// RegisterDebugmode2FieldDetectfourwireEnumDetect_four_wire_1 Yes, there is a detect on the touch screen.
	RegisterDebugmode2FieldDetectfourwireEnumDetect_four_wire_1 RegisterDebugmode2FieldDetect_four_wireEnumType = true

	RegisterDebugmode2FieldDetectfourwireShift = 16
	RegisterDebugmode2FieldDetectfourwireMask  = 0x10000
)

// GetDetectfourwire Detect Four Wire
func (r *RegisterDebugmode2Type) GetDetectfourwire() RegisterDebugmode2FieldDetect_four_wireEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldDetectfourwireMask) != 0
}

type RegisterDebugmode2FieldDetect_five_wireEnumType bool

const (
	// RegisterDebugmode2FieldDetectfivewireEnumDetect_five_wire_0 No detect signal
	RegisterDebugmode2FieldDetectfivewireEnumDetect_five_wire_0 RegisterDebugmode2FieldDetect_five_wireEnumType = false

	// RegisterDebugmode2FieldDetectfivewireEnumDetect_five_wire_1 Yes, there is a detect on the touch screen.
	RegisterDebugmode2FieldDetectfivewireEnumDetect_five_wire_1 RegisterDebugmode2FieldDetect_five_wireEnumType = true

	RegisterDebugmode2FieldDetectfivewireShift = 17
	RegisterDebugmode2FieldDetectfivewireMask  = 0x20000
)

// GetDetectfivewire Detect Five Wire
func (r *RegisterDebugmode2Type) GetDetectfivewire() RegisterDebugmode2FieldDetect_five_wireEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldDetectfivewireMask) != 0
}

type RegisterDebugmode2FieldState_machineEnumType uint8

const (
	// RegisterDebugmode2FieldStatemachineEnumState_machine_0 Idle
	RegisterDebugmode2FieldStatemachineEnumState_machine_0 RegisterDebugmode2FieldState_machineEnumType = 0x0

	// RegisterDebugmode2FieldStatemachineEnumState_machine_1 Pre-charge
	RegisterDebugmode2FieldStatemachineEnumState_machine_1 RegisterDebugmode2FieldState_machineEnumType = 0x1

	// RegisterDebugmode2FieldStatemachineEnumState_machine_2 Detect
	RegisterDebugmode2FieldStatemachineEnumState_machine_2 RegisterDebugmode2FieldState_machineEnumType = 0x2

	// RegisterDebugmode2FieldStatemachineEnumState_machine_3 X-measure
	RegisterDebugmode2FieldStatemachineEnumState_machine_3 RegisterDebugmode2FieldState_machineEnumType = 0x3

	// RegisterDebugmode2FieldStatemachineEnumState_machine_4 Y-measure
	RegisterDebugmode2FieldStatemachineEnumState_machine_4 RegisterDebugmode2FieldState_machineEnumType = 0x4

	// RegisterDebugmode2FieldStatemachineEnumState_machine_5 Pre-charge
	RegisterDebugmode2FieldStatemachineEnumState_machine_5 RegisterDebugmode2FieldState_machineEnumType = 0x5

	// RegisterDebugmode2FieldStatemachineEnumState_machine_6 Detect
	RegisterDebugmode2FieldStatemachineEnumState_machine_6 RegisterDebugmode2FieldState_machineEnumType = 0x6

	RegisterDebugmode2FieldStatemachineShift = 20
	RegisterDebugmode2FieldStatemachineMask  = 0x700000
)

// GetStatemachine State Machine
func (r *RegisterDebugmode2Type) GetStatemachine() RegisterDebugmode2FieldState_machineEnumType {
	return RegisterDebugmode2FieldState_machineEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldStatemachineMask) >> RegisterDebugmode2FieldStatemachineShift)
}

type RegisterDebugmode2FieldIntermediateEnumType bool

const (
	// RegisterDebugmode2FieldIntermediateEnumIntermediate_0 Not in intermedia
	RegisterDebugmode2FieldIntermediateEnumIntermediate_0 RegisterDebugmode2FieldIntermediateEnumType = false

	// RegisterDebugmode2FieldIntermediateEnumIntermediate_1 Intermedia
	RegisterDebugmode2FieldIntermediateEnumIntermediate_1 RegisterDebugmode2FieldIntermediateEnumType = true

	RegisterDebugmode2FieldIntermediateShift = 23
	RegisterDebugmode2FieldIntermediateMask  = 0x800000
)

// GetIntermediate Intermediate State
func (r *RegisterDebugmode2Type) GetIntermediate() RegisterDebugmode2FieldIntermediateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldIntermediateMask) != 0
}

type RegisterDebugmode2FieldDetect_enable_four_wireEnumType bool

const (
	// RegisterDebugmode2FieldDetectenablefourwireEnumDetect_enable_four_wire_0 Do not read four wire detect value, read default value from analogue
	RegisterDebugmode2FieldDetectenablefourwireEnumDetect_enable_four_wire_0 RegisterDebugmode2FieldDetect_enable_four_wireEnumType = false

	// RegisterDebugmode2FieldDetectenablefourwireEnumDetect_enable_four_wire_1 Read four wire detect status from analogue
	RegisterDebugmode2FieldDetectenablefourwireEnumDetect_enable_four_wire_1 RegisterDebugmode2FieldDetect_enable_four_wireEnumType = true

	RegisterDebugmode2FieldDetectenablefourwireShift = 24
	RegisterDebugmode2FieldDetectenablefourwireMask  = 0x1000000
)

// GetDetectenablefourwire Detect Enable Four Wire
func (r *RegisterDebugmode2Type) GetDetectenablefourwire() RegisterDebugmode2FieldDetect_enable_four_wireEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldDetectenablefourwireMask) != 0
}

// SetDetectenablefourwire Detect Enable Four Wire
func (r *RegisterDebugmode2Type) SetDetectenablefourwire(value RegisterDebugmode2FieldDetect_enable_four_wireEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldDetectenablefourwireMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldDetectenablefourwireMask)
	}
}

type RegisterDebugmode2FieldDetect_enable_five_wireEnumType bool

const (
	// RegisterDebugmode2FieldDetectenablefivewireEnumDetect_enable_five_wire_0 Do not read five wire detect value, read default value from analogue
	RegisterDebugmode2FieldDetectenablefivewireEnumDetect_enable_five_wire_0 RegisterDebugmode2FieldDetect_enable_five_wireEnumType = false

	// RegisterDebugmode2FieldDetectenablefivewireEnumDetect_enable_five_wire_1 Read five wire detect status from analogue
	RegisterDebugmode2FieldDetectenablefivewireEnumDetect_enable_five_wire_1 RegisterDebugmode2FieldDetect_enable_five_wireEnumType = true

	RegisterDebugmode2FieldDetectenablefivewireShift = 28
	RegisterDebugmode2FieldDetectenablefivewireMask  = 0x10000000
)

// GetDetectenablefivewire Detect Enable Five Wire
func (r *RegisterDebugmode2Type) GetDetectenablefivewire() RegisterDebugmode2FieldDetect_enable_five_wireEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldDetectenablefivewireMask) != 0
}

// SetDetectenablefivewire Detect Enable Five Wire
func (r *RegisterDebugmode2Type) SetDetectenablefivewire(value RegisterDebugmode2FieldDetect_enable_five_wireEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugmode2FieldDetectenablefivewireMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugmode2FieldDetectenablefivewireMask)
	}
}

type RegisterDebugmode2FieldDe_glitchEnumType uint8

const (
	// RegisterDebugmode2FieldDeglitchEnumDe_glitch_0 Normal function: 0x1fff ipg clock cycles; Low power mode: 0x9 low power clock cycles
	RegisterDebugmode2FieldDeglitchEnumDe_glitch_0 RegisterDebugmode2FieldDe_glitchEnumType = 0x0

	// RegisterDebugmode2FieldDeglitchEnumDe_glitch_1 Normal function: 0xfff ipg clock cycles; Low power mode: :0x7 low power clock cycles
	RegisterDebugmode2FieldDeglitchEnumDe_glitch_1 RegisterDebugmode2FieldDe_glitchEnumType = 0x1

	// RegisterDebugmode2FieldDeglitchEnumDe_glitch_2 Normal function: 0x7ff ipg clock cycles; Low power mode:0x5 low power clock cycles
	RegisterDebugmode2FieldDeglitchEnumDe_glitch_2 RegisterDebugmode2FieldDe_glitchEnumType = 0x2

	// RegisterDebugmode2FieldDeglitchEnumDe_glitch_3 Normal function: 0x3 ipg clock cycles; Low power mode:0x3 low power clock cycles
	RegisterDebugmode2FieldDeglitchEnumDe_glitch_3 RegisterDebugmode2FieldDe_glitchEnumType = 0x3

	RegisterDebugmode2FieldDeglitchShift = 29
	RegisterDebugmode2FieldDeglitchMask  = 0x60000000
)

// GetDeglitch This field indicates glitch threshold
func (r *RegisterDebugmode2Type) GetDeglitch() RegisterDebugmode2FieldDe_glitchEnumType {
	return RegisterDebugmode2FieldDe_glitchEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDebugmode2FieldDeglitchMask) >> RegisterDebugmode2FieldDeglitchShift)
}
