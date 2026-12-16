//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package tempmon

import (
	"unsafe"
	"volatile"
)

var (
	Tempmon = (*_tempmon)(unsafe.Pointer(uintptr(0x400d8000)))
)

type _tempmon struct {
	_             [384]byte
	Tempsense0    RegisterTempsense0Type
	Tempsense0set RegisterTempsense0setType
	Tempsense0clr RegisterTempsense0clrType
	Tempsense0tog RegisterTempsense0togType
	Tempsense1    RegisterTempsense1Type
	Tempsense1set RegisterTempsense1setType
	Tempsense1clr RegisterTempsense1clrType
	Tempsense1tog RegisterTempsense1togType
	_             [240]byte
	Tempsense2    RegisterTempsense2Type
	Tempsense2set RegisterTempsense2setType
	Tempsense2clr RegisterTempsense2clrType
	Tempsense2tog RegisterTempsense2togType
}

// RegisterTempsense0Type Tempsensor Control Register 0
type RegisterTempsense0Type uint32

func (r *RegisterTempsense0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTempsense0FieldPower_downEnumType bool

const (
	// RegisterTempsense0FieldPowerdownEnumPower_up Enable power to the temperature sensor.
	RegisterTempsense0FieldPowerdownEnumPower_up RegisterTempsense0FieldPower_downEnumType = false

	// RegisterTempsense0FieldPowerdownEnumPower_down Power down the temperature sensor.
	RegisterTempsense0FieldPowerdownEnumPower_down RegisterTempsense0FieldPower_downEnumType = true

	RegisterTempsense0FieldPowerdownShift = 0
	RegisterTempsense0FieldPowerdownMask  = 0x1
)

// GetPowerdown This bit powers down the temperature sensor.
func (r *RegisterTempsense0Type) GetPowerdown() RegisterTempsense0FieldPower_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0FieldPowerdownMask) != 0
}

// SetPowerdown This bit powers down the temperature sensor.
func (r *RegisterTempsense0Type) SetPowerdown(value RegisterTempsense0FieldPower_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTempsense0FieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0FieldPowerdownMask)
	}
}

type RegisterTempsense0FieldMeasure_tempEnumType bool

const (
	// RegisterTempsense0FieldMeasuretempEnumStop Do not start the measurement process.
	RegisterTempsense0FieldMeasuretempEnumStop RegisterTempsense0FieldMeasure_tempEnumType = false

	// RegisterTempsense0FieldMeasuretempEnumStart Start the measurement process.
	RegisterTempsense0FieldMeasuretempEnumStart RegisterTempsense0FieldMeasure_tempEnumType = true

	RegisterTempsense0FieldMeasuretempShift = 1
	RegisterTempsense0FieldMeasuretempMask  = 0x2
)

// GetMeasuretemp Starts the measurement process
func (r *RegisterTempsense0Type) GetMeasuretemp() RegisterTempsense0FieldMeasure_tempEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0FieldMeasuretempMask) != 0
}

// SetMeasuretemp Starts the measurement process
func (r *RegisterTempsense0Type) SetMeasuretemp(value RegisterTempsense0FieldMeasure_tempEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTempsense0FieldMeasuretempMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0FieldMeasuretempMask)
	}
}

type RegisterTempsense0FieldFinishedEnumType bool

const (
	// RegisterTempsense0FieldFinishedEnumInvalid Last measurement is not ready yet.
	RegisterTempsense0FieldFinishedEnumInvalid RegisterTempsense0FieldFinishedEnumType = false

	// RegisterTempsense0FieldFinishedEnumValid Last measurement is valid.
	RegisterTempsense0FieldFinishedEnumValid RegisterTempsense0FieldFinishedEnumType = true

	RegisterTempsense0FieldFinishedShift = 2
	RegisterTempsense0FieldFinishedMask  = 0x4
)

// GetFinished Indicates that the latest temp is valid
func (r *RegisterTempsense0Type) GetFinished() RegisterTempsense0FieldFinishedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0FieldFinishedMask) != 0
}

const (
	RegisterTempsense0FieldTempcntShift = 8
	RegisterTempsense0FieldTempcntMask  = 0xfff00
)

// GetTempcnt This bit field contains the last measured temperature count.
func (r *RegisterTempsense0Type) GetTempcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0FieldTempcntMask) >> RegisterTempsense0FieldTempcntShift)
}

const (
	RegisterTempsense0FieldAlarmvalueShift = 20
	RegisterTempsense0FieldAlarmvalueMask  = 0xfff00000
)

// GetAlarmvalue This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field
func (r *RegisterTempsense0Type) GetAlarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0FieldAlarmvalueMask) >> RegisterTempsense0FieldAlarmvalueShift)
}

// SetAlarmvalue This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field
func (r *RegisterTempsense0Type) SetAlarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0FieldAlarmvalueMask)|(uint32(value)<<RegisterTempsense0FieldAlarmvalueShift))
}

// RegisterTempsense0setType Tempsensor Control Register 0
type RegisterTempsense0setType uint32

func (r *RegisterTempsense0setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense0setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense0setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense0setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense0setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTempsense0setFieldPower_downEnumType bool

const (
	// RegisterTempsense0setFieldPowerdownEnumPower_up Enable power to the temperature sensor.
	RegisterTempsense0setFieldPowerdownEnumPower_up RegisterTempsense0setFieldPower_downEnumType = false

	// RegisterTempsense0setFieldPowerdownEnumPower_down Power down the temperature sensor.
	RegisterTempsense0setFieldPowerdownEnumPower_down RegisterTempsense0setFieldPower_downEnumType = true

	RegisterTempsense0setFieldPowerdownShift = 0
	RegisterTempsense0setFieldPowerdownMask  = 0x1
)

// GetPowerdown This bit powers down the temperature sensor.
func (r *RegisterTempsense0setType) GetPowerdown() RegisterTempsense0setFieldPower_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0setFieldPowerdownMask) != 0
}

// SetPowerdown This bit powers down the temperature sensor.
func (r *RegisterTempsense0setType) SetPowerdown(value RegisterTempsense0setFieldPower_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTempsense0setFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0setFieldPowerdownMask)
	}
}

type RegisterTempsense0setFieldMeasure_tempEnumType bool

const (
	// RegisterTempsense0setFieldMeasuretempEnumStop Do not start the measurement process.
	RegisterTempsense0setFieldMeasuretempEnumStop RegisterTempsense0setFieldMeasure_tempEnumType = false

	// RegisterTempsense0setFieldMeasuretempEnumStart Start the measurement process.
	RegisterTempsense0setFieldMeasuretempEnumStart RegisterTempsense0setFieldMeasure_tempEnumType = true

	RegisterTempsense0setFieldMeasuretempShift = 1
	RegisterTempsense0setFieldMeasuretempMask  = 0x2
)

// GetMeasuretemp Starts the measurement process
func (r *RegisterTempsense0setType) GetMeasuretemp() RegisterTempsense0setFieldMeasure_tempEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0setFieldMeasuretempMask) != 0
}

// SetMeasuretemp Starts the measurement process
func (r *RegisterTempsense0setType) SetMeasuretemp(value RegisterTempsense0setFieldMeasure_tempEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTempsense0setFieldMeasuretempMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0setFieldMeasuretempMask)
	}
}

type RegisterTempsense0setFieldFinishedEnumType bool

const (
	// RegisterTempsense0setFieldFinishedEnumInvalid Last measurement is not ready yet.
	RegisterTempsense0setFieldFinishedEnumInvalid RegisterTempsense0setFieldFinishedEnumType = false

	// RegisterTempsense0setFieldFinishedEnumValid Last measurement is valid.
	RegisterTempsense0setFieldFinishedEnumValid RegisterTempsense0setFieldFinishedEnumType = true

	RegisterTempsense0setFieldFinishedShift = 2
	RegisterTempsense0setFieldFinishedMask  = 0x4
)

// GetFinished Indicates that the latest temp is valid
func (r *RegisterTempsense0setType) GetFinished() RegisterTempsense0setFieldFinishedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0setFieldFinishedMask) != 0
}

const (
	RegisterTempsense0setFieldTempcntShift = 8
	RegisterTempsense0setFieldTempcntMask  = 0xfff00
)

// GetTempcnt This bit field contains the last measured temperature count.
func (r *RegisterTempsense0setType) GetTempcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0setFieldTempcntMask) >> RegisterTempsense0setFieldTempcntShift)
}

const (
	RegisterTempsense0setFieldAlarmvalueShift = 20
	RegisterTempsense0setFieldAlarmvalueMask  = 0xfff00000
)

// GetAlarmvalue This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field
func (r *RegisterTempsense0setType) GetAlarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0setFieldAlarmvalueMask) >> RegisterTempsense0setFieldAlarmvalueShift)
}

// SetAlarmvalue This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field
func (r *RegisterTempsense0setType) SetAlarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0setFieldAlarmvalueMask)|(uint32(value)<<RegisterTempsense0setFieldAlarmvalueShift))
}

// RegisterTempsense0clrType Tempsensor Control Register 0
type RegisterTempsense0clrType uint32

func (r *RegisterTempsense0clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense0clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense0clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense0clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense0clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTempsense0clrFieldPower_downEnumType bool

const (
	// RegisterTempsense0clrFieldPowerdownEnumPower_up Enable power to the temperature sensor.
	RegisterTempsense0clrFieldPowerdownEnumPower_up RegisterTempsense0clrFieldPower_downEnumType = false

	// RegisterTempsense0clrFieldPowerdownEnumPower_down Power down the temperature sensor.
	RegisterTempsense0clrFieldPowerdownEnumPower_down RegisterTempsense0clrFieldPower_downEnumType = true

	RegisterTempsense0clrFieldPowerdownShift = 0
	RegisterTempsense0clrFieldPowerdownMask  = 0x1
)

// GetPowerdown This bit powers down the temperature sensor.
func (r *RegisterTempsense0clrType) GetPowerdown() RegisterTempsense0clrFieldPower_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0clrFieldPowerdownMask) != 0
}

// SetPowerdown This bit powers down the temperature sensor.
func (r *RegisterTempsense0clrType) SetPowerdown(value RegisterTempsense0clrFieldPower_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTempsense0clrFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0clrFieldPowerdownMask)
	}
}

type RegisterTempsense0clrFieldMeasure_tempEnumType bool

const (
	// RegisterTempsense0clrFieldMeasuretempEnumStop Do not start the measurement process.
	RegisterTempsense0clrFieldMeasuretempEnumStop RegisterTempsense0clrFieldMeasure_tempEnumType = false

	// RegisterTempsense0clrFieldMeasuretempEnumStart Start the measurement process.
	RegisterTempsense0clrFieldMeasuretempEnumStart RegisterTempsense0clrFieldMeasure_tempEnumType = true

	RegisterTempsense0clrFieldMeasuretempShift = 1
	RegisterTempsense0clrFieldMeasuretempMask  = 0x2
)

// GetMeasuretemp Starts the measurement process
func (r *RegisterTempsense0clrType) GetMeasuretemp() RegisterTempsense0clrFieldMeasure_tempEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0clrFieldMeasuretempMask) != 0
}

// SetMeasuretemp Starts the measurement process
func (r *RegisterTempsense0clrType) SetMeasuretemp(value RegisterTempsense0clrFieldMeasure_tempEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTempsense0clrFieldMeasuretempMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0clrFieldMeasuretempMask)
	}
}

type RegisterTempsense0clrFieldFinishedEnumType bool

const (
	// RegisterTempsense0clrFieldFinishedEnumInvalid Last measurement is not ready yet.
	RegisterTempsense0clrFieldFinishedEnumInvalid RegisterTempsense0clrFieldFinishedEnumType = false

	// RegisterTempsense0clrFieldFinishedEnumValid Last measurement is valid.
	RegisterTempsense0clrFieldFinishedEnumValid RegisterTempsense0clrFieldFinishedEnumType = true

	RegisterTempsense0clrFieldFinishedShift = 2
	RegisterTempsense0clrFieldFinishedMask  = 0x4
)

// GetFinished Indicates that the latest temp is valid
func (r *RegisterTempsense0clrType) GetFinished() RegisterTempsense0clrFieldFinishedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0clrFieldFinishedMask) != 0
}

const (
	RegisterTempsense0clrFieldTempcntShift = 8
	RegisterTempsense0clrFieldTempcntMask  = 0xfff00
)

// GetTempcnt This bit field contains the last measured temperature count.
func (r *RegisterTempsense0clrType) GetTempcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0clrFieldTempcntMask) >> RegisterTempsense0clrFieldTempcntShift)
}

const (
	RegisterTempsense0clrFieldAlarmvalueShift = 20
	RegisterTempsense0clrFieldAlarmvalueMask  = 0xfff00000
)

// GetAlarmvalue This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field
func (r *RegisterTempsense0clrType) GetAlarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0clrFieldAlarmvalueMask) >> RegisterTempsense0clrFieldAlarmvalueShift)
}

// SetAlarmvalue This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field
func (r *RegisterTempsense0clrType) SetAlarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0clrFieldAlarmvalueMask)|(uint32(value)<<RegisterTempsense0clrFieldAlarmvalueShift))
}

// RegisterTempsense0togType Tempsensor Control Register 0
type RegisterTempsense0togType uint32

func (r *RegisterTempsense0togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense0togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense0togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense0togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense0togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTempsense0togFieldPower_downEnumType bool

const (
	// RegisterTempsense0togFieldPowerdownEnumPower_up Enable power to the temperature sensor.
	RegisterTempsense0togFieldPowerdownEnumPower_up RegisterTempsense0togFieldPower_downEnumType = false

	// RegisterTempsense0togFieldPowerdownEnumPower_down Power down the temperature sensor.
	RegisterTempsense0togFieldPowerdownEnumPower_down RegisterTempsense0togFieldPower_downEnumType = true

	RegisterTempsense0togFieldPowerdownShift = 0
	RegisterTempsense0togFieldPowerdownMask  = 0x1
)

// GetPowerdown This bit powers down the temperature sensor.
func (r *RegisterTempsense0togType) GetPowerdown() RegisterTempsense0togFieldPower_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0togFieldPowerdownMask) != 0
}

// SetPowerdown This bit powers down the temperature sensor.
func (r *RegisterTempsense0togType) SetPowerdown(value RegisterTempsense0togFieldPower_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTempsense0togFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0togFieldPowerdownMask)
	}
}

type RegisterTempsense0togFieldMeasure_tempEnumType bool

const (
	// RegisterTempsense0togFieldMeasuretempEnumStop Do not start the measurement process.
	RegisterTempsense0togFieldMeasuretempEnumStop RegisterTempsense0togFieldMeasure_tempEnumType = false

	// RegisterTempsense0togFieldMeasuretempEnumStart Start the measurement process.
	RegisterTempsense0togFieldMeasuretempEnumStart RegisterTempsense0togFieldMeasure_tempEnumType = true

	RegisterTempsense0togFieldMeasuretempShift = 1
	RegisterTempsense0togFieldMeasuretempMask  = 0x2
)

// GetMeasuretemp Starts the measurement process
func (r *RegisterTempsense0togType) GetMeasuretemp() RegisterTempsense0togFieldMeasure_tempEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0togFieldMeasuretempMask) != 0
}

// SetMeasuretemp Starts the measurement process
func (r *RegisterTempsense0togType) SetMeasuretemp(value RegisterTempsense0togFieldMeasure_tempEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTempsense0togFieldMeasuretempMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0togFieldMeasuretempMask)
	}
}

type RegisterTempsense0togFieldFinishedEnumType bool

const (
	// RegisterTempsense0togFieldFinishedEnumInvalid Last measurement is not ready yet.
	RegisterTempsense0togFieldFinishedEnumInvalid RegisterTempsense0togFieldFinishedEnumType = false

	// RegisterTempsense0togFieldFinishedEnumValid Last measurement is valid.
	RegisterTempsense0togFieldFinishedEnumValid RegisterTempsense0togFieldFinishedEnumType = true

	RegisterTempsense0togFieldFinishedShift = 2
	RegisterTempsense0togFieldFinishedMask  = 0x4
)

// GetFinished Indicates that the latest temp is valid
func (r *RegisterTempsense0togType) GetFinished() RegisterTempsense0togFieldFinishedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0togFieldFinishedMask) != 0
}

const (
	RegisterTempsense0togFieldTempcntShift = 8
	RegisterTempsense0togFieldTempcntMask  = 0xfff00
)

// GetTempcnt This bit field contains the last measured temperature count.
func (r *RegisterTempsense0togType) GetTempcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0togFieldTempcntMask) >> RegisterTempsense0togFieldTempcntShift)
}

const (
	RegisterTempsense0togFieldAlarmvalueShift = 20
	RegisterTempsense0togFieldAlarmvalueMask  = 0xfff00000
)

// GetAlarmvalue This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field
func (r *RegisterTempsense0togType) GetAlarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense0togFieldAlarmvalueMask) >> RegisterTempsense0togFieldAlarmvalueShift)
}

// SetAlarmvalue This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field
func (r *RegisterTempsense0togType) SetAlarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense0togFieldAlarmvalueMask)|(uint32(value)<<RegisterTempsense0togFieldAlarmvalueShift))
}

// RegisterTempsense1Type Tempsensor Control Register 1
type RegisterTempsense1Type uint32

func (r *RegisterTempsense1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTempsense1FieldMeasurefreqShift = 0
	RegisterTempsense1FieldMeasurefreqMask  = 0xffff
)

// GetMeasurefreq This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement
func (r *RegisterTempsense1Type) GetMeasurefreq() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense1FieldMeasurefreqMask) >> RegisterTempsense1FieldMeasurefreqShift)
}

// SetMeasurefreq This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement
func (r *RegisterTempsense1Type) SetMeasurefreq(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense1FieldMeasurefreqMask)|(uint32(value)<<RegisterTempsense1FieldMeasurefreqShift))
}

// RegisterTempsense1setType Tempsensor Control Register 1
type RegisterTempsense1setType uint32

func (r *RegisterTempsense1setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense1setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense1setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense1setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense1setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTempsense1setFieldMeasurefreqShift = 0
	RegisterTempsense1setFieldMeasurefreqMask  = 0xffff
)

// GetMeasurefreq This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement
func (r *RegisterTempsense1setType) GetMeasurefreq() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense1setFieldMeasurefreqMask) >> RegisterTempsense1setFieldMeasurefreqShift)
}

// SetMeasurefreq This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement
func (r *RegisterTempsense1setType) SetMeasurefreq(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense1setFieldMeasurefreqMask)|(uint32(value)<<RegisterTempsense1setFieldMeasurefreqShift))
}

// RegisterTempsense1clrType Tempsensor Control Register 1
type RegisterTempsense1clrType uint32

func (r *RegisterTempsense1clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense1clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense1clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense1clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense1clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTempsense1clrFieldMeasurefreqShift = 0
	RegisterTempsense1clrFieldMeasurefreqMask  = 0xffff
)

// GetMeasurefreq This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement
func (r *RegisterTempsense1clrType) GetMeasurefreq() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense1clrFieldMeasurefreqMask) >> RegisterTempsense1clrFieldMeasurefreqShift)
}

// SetMeasurefreq This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement
func (r *RegisterTempsense1clrType) SetMeasurefreq(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense1clrFieldMeasurefreqMask)|(uint32(value)<<RegisterTempsense1clrFieldMeasurefreqShift))
}

// RegisterTempsense1togType Tempsensor Control Register 1
type RegisterTempsense1togType uint32

func (r *RegisterTempsense1togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense1togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense1togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense1togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense1togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTempsense1togFieldMeasurefreqShift = 0
	RegisterTempsense1togFieldMeasurefreqMask  = 0xffff
)

// GetMeasurefreq This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement
func (r *RegisterTempsense1togType) GetMeasurefreq() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense1togFieldMeasurefreqMask) >> RegisterTempsense1togFieldMeasurefreqShift)
}

// SetMeasurefreq This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement
func (r *RegisterTempsense1togType) SetMeasurefreq(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense1togFieldMeasurefreqMask)|(uint32(value)<<RegisterTempsense1togFieldMeasurefreqShift))
}

// RegisterTempsense2Type Tempsensor Control Register 2
type RegisterTempsense2Type uint32

func (r *RegisterTempsense2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTempsense2FieldLowalarmvalueShift = 0
	RegisterTempsense2FieldLowalarmvalueMask  = 0xfff
)

// GetLowalarmvalue This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT
func (r *RegisterTempsense2Type) GetLowalarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense2FieldLowalarmvalueMask) >> RegisterTempsense2FieldLowalarmvalueShift)
}

// SetLowalarmvalue This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT
func (r *RegisterTempsense2Type) SetLowalarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense2FieldLowalarmvalueMask)|(uint32(value)<<RegisterTempsense2FieldLowalarmvalueShift))
}

const (
	RegisterTempsense2FieldPanicalarmvalueShift = 16
	RegisterTempsense2FieldPanicalarmvalueMask  = 0xfff0000
)

// GetPanicalarmvalue This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field
func (r *RegisterTempsense2Type) GetPanicalarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense2FieldPanicalarmvalueMask) >> RegisterTempsense2FieldPanicalarmvalueShift)
}

// SetPanicalarmvalue This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field
func (r *RegisterTempsense2Type) SetPanicalarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense2FieldPanicalarmvalueMask)|(uint32(value)<<RegisterTempsense2FieldPanicalarmvalueShift))
}

// RegisterTempsense2setType Tempsensor Control Register 2
type RegisterTempsense2setType uint32

func (r *RegisterTempsense2setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense2setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense2setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense2setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense2setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTempsense2setFieldLowalarmvalueShift = 0
	RegisterTempsense2setFieldLowalarmvalueMask  = 0xfff
)

// GetLowalarmvalue This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT
func (r *RegisterTempsense2setType) GetLowalarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense2setFieldLowalarmvalueMask) >> RegisterTempsense2setFieldLowalarmvalueShift)
}

// SetLowalarmvalue This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT
func (r *RegisterTempsense2setType) SetLowalarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense2setFieldLowalarmvalueMask)|(uint32(value)<<RegisterTempsense2setFieldLowalarmvalueShift))
}

const (
	RegisterTempsense2setFieldPanicalarmvalueShift = 16
	RegisterTempsense2setFieldPanicalarmvalueMask  = 0xfff0000
)

// GetPanicalarmvalue This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field
func (r *RegisterTempsense2setType) GetPanicalarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense2setFieldPanicalarmvalueMask) >> RegisterTempsense2setFieldPanicalarmvalueShift)
}

// SetPanicalarmvalue This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field
func (r *RegisterTempsense2setType) SetPanicalarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense2setFieldPanicalarmvalueMask)|(uint32(value)<<RegisterTempsense2setFieldPanicalarmvalueShift))
}

// RegisterTempsense2clrType Tempsensor Control Register 2
type RegisterTempsense2clrType uint32

func (r *RegisterTempsense2clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense2clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense2clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense2clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense2clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTempsense2clrFieldLowalarmvalueShift = 0
	RegisterTempsense2clrFieldLowalarmvalueMask  = 0xfff
)

// GetLowalarmvalue This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT
func (r *RegisterTempsense2clrType) GetLowalarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense2clrFieldLowalarmvalueMask) >> RegisterTempsense2clrFieldLowalarmvalueShift)
}

// SetLowalarmvalue This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT
func (r *RegisterTempsense2clrType) SetLowalarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense2clrFieldLowalarmvalueMask)|(uint32(value)<<RegisterTempsense2clrFieldLowalarmvalueShift))
}

const (
	RegisterTempsense2clrFieldPanicalarmvalueShift = 16
	RegisterTempsense2clrFieldPanicalarmvalueMask  = 0xfff0000
)

// GetPanicalarmvalue This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field
func (r *RegisterTempsense2clrType) GetPanicalarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense2clrFieldPanicalarmvalueMask) >> RegisterTempsense2clrFieldPanicalarmvalueShift)
}

// SetPanicalarmvalue This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field
func (r *RegisterTempsense2clrType) SetPanicalarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense2clrFieldPanicalarmvalueMask)|(uint32(value)<<RegisterTempsense2clrFieldPanicalarmvalueShift))
}

// RegisterTempsense2togType Tempsensor Control Register 2
type RegisterTempsense2togType uint32

func (r *RegisterTempsense2togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempsense2togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempsense2togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempsense2togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempsense2togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTempsense2togFieldLowalarmvalueShift = 0
	RegisterTempsense2togFieldLowalarmvalueMask  = 0xfff
)

// GetLowalarmvalue This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT
func (r *RegisterTempsense2togType) GetLowalarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense2togFieldLowalarmvalueMask) >> RegisterTempsense2togFieldLowalarmvalueShift)
}

// SetLowalarmvalue This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT
func (r *RegisterTempsense2togType) SetLowalarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense2togFieldLowalarmvalueMask)|(uint32(value)<<RegisterTempsense2togFieldLowalarmvalueShift))
}

const (
	RegisterTempsense2togFieldPanicalarmvalueShift = 16
	RegisterTempsense2togFieldPanicalarmvalueMask  = 0xfff0000
)

// GetPanicalarmvalue This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field
func (r *RegisterTempsense2togType) GetPanicalarmvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTempsense2togFieldPanicalarmvalueMask) >> RegisterTempsense2togFieldPanicalarmvalueShift)
}

// SetPanicalarmvalue This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field
func (r *RegisterTempsense2togType) SetPanicalarmvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTempsense2togFieldPanicalarmvalueMask)|(uint32(value)<<RegisterTempsense2togFieldPanicalarmvalueShift))
}
