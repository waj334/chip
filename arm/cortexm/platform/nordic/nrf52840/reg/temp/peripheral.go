//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package temp

import (
	"unsafe"
	"volatile"
)

var (
	Temp = (*_temp)(unsafe.Pointer(uintptr(0x4000c000)))
)

type _temp struct {
	Tasksstart    RegisterTasksstartType
	Tasksstop     RegisterTasksstopType
	_             [248]byte
	Eventsdatardy RegisterEventsdatardyType
	_             [512]byte
	Intenset      RegisterIntensetType
	Intenclr      RegisterIntenclrType
	_             [508]byte
	Temp          RegisterTempType
	_             [20]byte
	A0            RegisterA0Type
	A1            RegisterA1Type
	A2            RegisterA2Type
	A3            RegisterA3Type
	A4            RegisterA4Type
	A5            RegisterA5Type
	_             [8]byte
	B0            RegisterB0Type
	B1            RegisterB1Type
	B2            RegisterB2Type
	B3            RegisterB3Type
	B4            RegisterB4Type
	B5            RegisterB5Type
	_             [8]byte
	T0            RegisterT0Type
	T1            RegisterT1Type
	T2            RegisterT2Type
	T3            RegisterT3Type
	T4            RegisterT4Type
}

// RegisterTasksstartType Start temperature measurement
type RegisterTasksstartType uint32

func (r *RegisterTasksstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstartFieldTasks_startEnumType bool

const (
	// RegisterTasksstartFieldTasksstartEnumTrigger Trigger task
	RegisterTasksstartFieldTasksstartEnumTrigger RegisterTasksstartFieldTasks_startEnumType = true

	RegisterTasksstartFieldTasksstartShift = 0
	RegisterTasksstartFieldTasksstartMask  = 0x1
)

// SetTasksstart Start temperature measurement
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Stop temperature measurement
type RegisterTasksstopType uint32

func (r *RegisterTasksstopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstopFieldTasks_stopEnumType bool

const (
	// RegisterTasksstopFieldTasksstopEnumTrigger Trigger task
	RegisterTasksstopFieldTasksstopEnumTrigger RegisterTasksstopFieldTasks_stopEnumType = true

	RegisterTasksstopFieldTasksstopShift = 0
	RegisterTasksstopFieldTasksstopMask  = 0x1
)

// SetTasksstop Stop temperature measurement
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterEventsdatardyType Temperature measurement complete, data ready
type RegisterEventsdatardyType uint32

func (r *RegisterEventsdatardyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsdatardyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsdatardyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsdatardyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsdatardyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsdatardyFieldEvents_datardyEnumType bool

const (
	// RegisterEventsdatardyFieldEventsdatardyEnumNotgenerated Event not generated
	RegisterEventsdatardyFieldEventsdatardyEnumNotgenerated RegisterEventsdatardyFieldEvents_datardyEnumType = false

	// RegisterEventsdatardyFieldEventsdatardyEnumGenerated Event generated
	RegisterEventsdatardyFieldEventsdatardyEnumGenerated RegisterEventsdatardyFieldEvents_datardyEnumType = true

	RegisterEventsdatardyFieldEventsdatardyShift = 0
	RegisterEventsdatardyFieldEventsdatardyMask  = 0x1
)

// GetEventsdatardy Temperature measurement complete, data ready
func (r *RegisterEventsdatardyType) GetEventsdatardy() RegisterEventsdatardyFieldEvents_datardyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsdatardyFieldEventsdatardyMask) != 0
}

// SetEventsdatardy Temperature measurement complete, data ready
func (r *RegisterEventsdatardyType) SetEventsdatardy(value RegisterEventsdatardyFieldEvents_datardyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsdatardyFieldEventsdatardyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsdatardyFieldEventsdatardyMask)
	}
}

// RegisterIntensetType Enable interrupt
type RegisterIntensetType uint32

func (r *RegisterIntensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntensetFieldDatardyEnumType bool

const (
	// RegisterIntensetFieldDatardyEnumDisabled Read: Disabled
	RegisterIntensetFieldDatardyEnumDisabled RegisterIntensetFieldDatardyEnumType = false

	// RegisterIntensetFieldDatardyEnumEnabled Read: Enabled
	RegisterIntensetFieldDatardyEnumEnabled RegisterIntensetFieldDatardyEnumType = true

	// RegisterIntensetFieldDatardyEnumSet Enable
	RegisterIntensetFieldDatardyEnumSet RegisterIntensetFieldDatardyEnumType = true

	RegisterIntensetFieldDatardyShift = 0
	RegisterIntensetFieldDatardyMask  = 0x1
)

// GetDatardy Write '1' to enable interrupt for event DATARDY
func (r *RegisterIntensetType) GetDatardy() RegisterIntensetFieldDatardyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDatardyMask) != 0
}

// SetDatardy Write '1' to enable interrupt for event DATARDY
//
// SetDatardy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDatardy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDatardyMask)
}

// RegisterIntenclrType Disable interrupt
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenclrFieldDatardyEnumType bool

const (
	// RegisterIntenclrFieldDatardyEnumDisabled Read: Disabled
	RegisterIntenclrFieldDatardyEnumDisabled RegisterIntenclrFieldDatardyEnumType = false

	// RegisterIntenclrFieldDatardyEnumEnabled Read: Enabled
	RegisterIntenclrFieldDatardyEnumEnabled RegisterIntenclrFieldDatardyEnumType = true

	// RegisterIntenclrFieldDatardyEnumClear Disable
	RegisterIntenclrFieldDatardyEnumClear RegisterIntenclrFieldDatardyEnumType = true

	RegisterIntenclrFieldDatardyShift = 0
	RegisterIntenclrFieldDatardyMask  = 0x1
)

// GetDatardy Write '1' to disable interrupt for event DATARDY
func (r *RegisterIntenclrType) GetDatardy() RegisterIntenclrFieldDatardyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDatardyMask) != 0
}

// ClearDatardy Write '1' to disable interrupt for event DATARDY
//
// ClearDatardy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDatardy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDatardyMask)
}

// RegisterTempType Temperature in degC (0.25deg steps)
type RegisterTempType uint32

func (r *RegisterTempType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTempType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTempType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTempType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTempType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTempFieldTempShift = 0
	RegisterTempFieldTempMask  = 0xffffffff
)

// GetTemp Temperature in degC (0.25deg steps)
func (r *RegisterTempType) GetTemp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTempFieldTempMask) >> RegisterTempFieldTempShift)
}

// RegisterA0Type Slope of first piecewise linear function
type RegisterA0Type uint32

func (r *RegisterA0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA0FieldA0Shift = 0
	RegisterA0FieldA0Mask  = 0xfff
)

// GetA0 Slope of first piecewise linear function
func (r *RegisterA0Type) GetA0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA0FieldA0Mask) >> RegisterA0FieldA0Shift)
}

// SetA0 Slope of first piecewise linear function
func (r *RegisterA0Type) SetA0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterA0FieldA0Mask)|(uint32(value)<<RegisterA0FieldA0Shift))
}

// RegisterA1Type Slope of second piecewise linear function
type RegisterA1Type uint32

func (r *RegisterA1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA1FieldA1Shift = 0
	RegisterA1FieldA1Mask  = 0xfff
)

// GetA1 Slope of second piecewise linear function
func (r *RegisterA1Type) GetA1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA1FieldA1Mask) >> RegisterA1FieldA1Shift)
}

// SetA1 Slope of second piecewise linear function
func (r *RegisterA1Type) SetA1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterA1FieldA1Mask)|(uint32(value)<<RegisterA1FieldA1Shift))
}

// RegisterA2Type Slope of third piecewise linear function
type RegisterA2Type uint32

func (r *RegisterA2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA2FieldA2Shift = 0
	RegisterA2FieldA2Mask  = 0xfff
)

// GetA2 Slope of third piecewise linear function
func (r *RegisterA2Type) GetA2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA2FieldA2Mask) >> RegisterA2FieldA2Shift)
}

// SetA2 Slope of third piecewise linear function
func (r *RegisterA2Type) SetA2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterA2FieldA2Mask)|(uint32(value)<<RegisterA2FieldA2Shift))
}

// RegisterA3Type Slope of fourth piecewise linear function
type RegisterA3Type uint32

func (r *RegisterA3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA3FieldA3Shift = 0
	RegisterA3FieldA3Mask  = 0xfff
)

// GetA3 Slope of fourth piecewise linear function
func (r *RegisterA3Type) GetA3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA3FieldA3Mask) >> RegisterA3FieldA3Shift)
}

// SetA3 Slope of fourth piecewise linear function
func (r *RegisterA3Type) SetA3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterA3FieldA3Mask)|(uint32(value)<<RegisterA3FieldA3Shift))
}

// RegisterA4Type Slope of fifth piecewise linear function
type RegisterA4Type uint32

func (r *RegisterA4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA4FieldA4Shift = 0
	RegisterA4FieldA4Mask  = 0xfff
)

// GetA4 Slope of fifth piecewise linear function
func (r *RegisterA4Type) GetA4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA4FieldA4Mask) >> RegisterA4FieldA4Shift)
}

// SetA4 Slope of fifth piecewise linear function
func (r *RegisterA4Type) SetA4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterA4FieldA4Mask)|(uint32(value)<<RegisterA4FieldA4Shift))
}

// RegisterA5Type Slope of sixth piecewise linear function
type RegisterA5Type uint32

func (r *RegisterA5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA5FieldA5Shift = 0
	RegisterA5FieldA5Mask  = 0xfff
)

// GetA5 Slope of sixth piecewise linear function
func (r *RegisterA5Type) GetA5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA5FieldA5Mask) >> RegisterA5FieldA5Shift)
}

// SetA5 Slope of sixth piecewise linear function
func (r *RegisterA5Type) SetA5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterA5FieldA5Mask)|(uint32(value)<<RegisterA5FieldA5Shift))
}

// RegisterB0Type y-intercept of first piecewise linear function
type RegisterB0Type uint32

func (r *RegisterB0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB0FieldB0Shift = 0
	RegisterB0FieldB0Mask  = 0x3fff
)

// GetB0 y-intercept of first piecewise linear function
func (r *RegisterB0Type) GetB0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB0FieldB0Mask) >> RegisterB0FieldB0Shift)
}

// SetB0 y-intercept of first piecewise linear function
func (r *RegisterB0Type) SetB0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterB0FieldB0Mask)|(uint32(value)<<RegisterB0FieldB0Shift))
}

// RegisterB1Type y-intercept of second piecewise linear function
type RegisterB1Type uint32

func (r *RegisterB1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB1FieldB1Shift = 0
	RegisterB1FieldB1Mask  = 0x3fff
)

// GetB1 y-intercept of second piecewise linear function
func (r *RegisterB1Type) GetB1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB1FieldB1Mask) >> RegisterB1FieldB1Shift)
}

// SetB1 y-intercept of second piecewise linear function
func (r *RegisterB1Type) SetB1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterB1FieldB1Mask)|(uint32(value)<<RegisterB1FieldB1Shift))
}

// RegisterB2Type y-intercept of third piecewise linear function
type RegisterB2Type uint32

func (r *RegisterB2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB2FieldB2Shift = 0
	RegisterB2FieldB2Mask  = 0x3fff
)

// GetB2 y-intercept of third piecewise linear function
func (r *RegisterB2Type) GetB2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB2FieldB2Mask) >> RegisterB2FieldB2Shift)
}

// SetB2 y-intercept of third piecewise linear function
func (r *RegisterB2Type) SetB2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterB2FieldB2Mask)|(uint32(value)<<RegisterB2FieldB2Shift))
}

// RegisterB3Type y-intercept of fourth piecewise linear function
type RegisterB3Type uint32

func (r *RegisterB3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB3FieldB3Shift = 0
	RegisterB3FieldB3Mask  = 0x3fff
)

// GetB3 y-intercept of fourth piecewise linear function
func (r *RegisterB3Type) GetB3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB3FieldB3Mask) >> RegisterB3FieldB3Shift)
}

// SetB3 y-intercept of fourth piecewise linear function
func (r *RegisterB3Type) SetB3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterB3FieldB3Mask)|(uint32(value)<<RegisterB3FieldB3Shift))
}

// RegisterB4Type y-intercept of fifth piecewise linear function
type RegisterB4Type uint32

func (r *RegisterB4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB4FieldB4Shift = 0
	RegisterB4FieldB4Mask  = 0x3fff
)

// GetB4 y-intercept of fifth piecewise linear function
func (r *RegisterB4Type) GetB4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB4FieldB4Mask) >> RegisterB4FieldB4Shift)
}

// SetB4 y-intercept of fifth piecewise linear function
func (r *RegisterB4Type) SetB4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterB4FieldB4Mask)|(uint32(value)<<RegisterB4FieldB4Shift))
}

// RegisterB5Type y-intercept of sixth piecewise linear function
type RegisterB5Type uint32

func (r *RegisterB5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB5FieldB5Shift = 0
	RegisterB5FieldB5Mask  = 0x3fff
)

// GetB5 y-intercept of sixth piecewise linear function
func (r *RegisterB5Type) GetB5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB5FieldB5Mask) >> RegisterB5FieldB5Shift)
}

// SetB5 y-intercept of sixth piecewise linear function
func (r *RegisterB5Type) SetB5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterB5FieldB5Mask)|(uint32(value)<<RegisterB5FieldB5Shift))
}

// RegisterT0Type End point of first piecewise linear function
type RegisterT0Type uint32

func (r *RegisterT0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0FieldT0Shift = 0
	RegisterT0FieldT0Mask  = 0xff
)

// GetT0 End point of first piecewise linear function
func (r *RegisterT0Type) GetT0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT0FieldT0Mask) >> RegisterT0FieldT0Shift)
}

// SetT0 End point of first piecewise linear function
func (r *RegisterT0Type) SetT0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0FieldT0Mask)|(uint32(value)<<RegisterT0FieldT0Shift))
}

// RegisterT1Type End point of second piecewise linear function
type RegisterT1Type uint32

func (r *RegisterT1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1FieldT1Shift = 0
	RegisterT1FieldT1Mask  = 0xff
)

// GetT1 End point of second piecewise linear function
func (r *RegisterT1Type) GetT1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT1FieldT1Mask) >> RegisterT1FieldT1Shift)
}

// SetT1 End point of second piecewise linear function
func (r *RegisterT1Type) SetT1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT1FieldT1Mask)|(uint32(value)<<RegisterT1FieldT1Shift))
}

// RegisterT2Type End point of third piecewise linear function
type RegisterT2Type uint32

func (r *RegisterT2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT2FieldT2Shift = 0
	RegisterT2FieldT2Mask  = 0xff
)

// GetT2 End point of third piecewise linear function
func (r *RegisterT2Type) GetT2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT2FieldT2Mask) >> RegisterT2FieldT2Shift)
}

// SetT2 End point of third piecewise linear function
func (r *RegisterT2Type) SetT2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT2FieldT2Mask)|(uint32(value)<<RegisterT2FieldT2Shift))
}

// RegisterT3Type End point of fourth piecewise linear function
type RegisterT3Type uint32

func (r *RegisterT3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT3FieldT3Shift = 0
	RegisterT3FieldT3Mask  = 0xff
)

// GetT3 End point of fourth piecewise linear function
func (r *RegisterT3Type) GetT3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT3FieldT3Mask) >> RegisterT3FieldT3Shift)
}

// SetT3 End point of fourth piecewise linear function
func (r *RegisterT3Type) SetT3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT3FieldT3Mask)|(uint32(value)<<RegisterT3FieldT3Shift))
}

// RegisterT4Type End point of fifth piecewise linear function
type RegisterT4Type uint32

func (r *RegisterT4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT4FieldT4Shift = 0
	RegisterT4FieldT4Mask  = 0xff
)

// GetT4 End point of fifth piecewise linear function
func (r *RegisterT4Type) GetT4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT4FieldT4Mask) >> RegisterT4FieldT4Shift)
}

// SetT4 End point of fifth piecewise linear function
func (r *RegisterT4Type) SetT4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT4FieldT4Mask)|(uint32(value)<<RegisterT4FieldT4Shift))
}
