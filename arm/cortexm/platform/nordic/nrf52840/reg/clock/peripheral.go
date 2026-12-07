//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package clock

import (
	"unsafe"
	"volatile"
)

var (
	Clock = (*_clock)(unsafe.Pointer(uintptr(0x40000000)))
)

type _clock struct {
	Taskshfclkstart    RegisterTaskshfclkstartType
	Taskshfclkstop     RegisterTaskshfclkstopType
	Taskslfclkstart    RegisterTaskslfclkstartType
	Taskslfclkstop     RegisterTaskslfclkstopType
	Taskscal           RegisterTaskscalType
	Tasksctstart       RegisterTasksctstartType
	Tasksctstop        RegisterTasksctstopType
	_                  [228]byte
	Eventshfclkstarted RegisterEventshfclkstartedType
	Eventslfclkstarted RegisterEventslfclkstartedType
	_                  [4]byte
	Eventsdone         RegisterEventsdoneType
	Eventsctto         RegisterEventscttoType
	_                  [20]byte
	Eventsctstarted    RegisterEventsctstartedType
	Eventsctstopped    RegisterEventsctstoppedType
	_                  [468]byte
	Intenset           RegisterIntensetType
	Intenclr           RegisterIntenclrType
	_                  [252]byte
	Hfclkrun           RegisterHfclkrunType
	Hfclkstat          RegisterHfclkstatType
	_                  [4]byte
	Lfclkrun           RegisterLfclkrunType
	Lfclkstat          RegisterLfclkstatType
	Lfclksrccopy       RegisterLfclksrccopyType
	_                  [248]byte
	Lfclksrc           RegisterLfclksrcType
	_                  [12]byte
	Hfxodebounce       RegisterHfxodebounceType
	_                  [12]byte
	Ctiv               RegisterCtivType
	_                  [32]byte
	Traceconfig        RegisterTraceconfigType
	_                  [84]byte
	Lfrcmode           RegisterLfrcmodeType
}

// RegisterTaskshfclkstartType Start HFXO crystal oscillator
type RegisterTaskshfclkstartType uint32

func (r *RegisterTaskshfclkstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskshfclkstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskshfclkstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskshfclkstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskshfclkstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskshfclkstartFieldTasks_hfclkstartEnumType bool

const (
	// RegisterTaskshfclkstartFieldTaskshfclkstartEnumTrigger Trigger task
	RegisterTaskshfclkstartFieldTaskshfclkstartEnumTrigger RegisterTaskshfclkstartFieldTasks_hfclkstartEnumType = true

	RegisterTaskshfclkstartFieldTaskshfclkstartShift = 0
	RegisterTaskshfclkstartFieldTaskshfclkstartMask  = 0x1
)

// SetTaskshfclkstart Start HFXO crystal oscillator
func (r *RegisterTaskshfclkstartType) SetTaskshfclkstart(value RegisterTaskshfclkstartFieldTasks_hfclkstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskshfclkstartFieldTaskshfclkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskshfclkstartFieldTaskshfclkstartMask)
	}
}

// RegisterTaskshfclkstopType Stop HFXO crystal oscillator
type RegisterTaskshfclkstopType uint32

func (r *RegisterTaskshfclkstopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskshfclkstopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskshfclkstopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskshfclkstopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskshfclkstopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskshfclkstopFieldTasks_hfclkstopEnumType bool

const (
	// RegisterTaskshfclkstopFieldTaskshfclkstopEnumTrigger Trigger task
	RegisterTaskshfclkstopFieldTaskshfclkstopEnumTrigger RegisterTaskshfclkstopFieldTasks_hfclkstopEnumType = true

	RegisterTaskshfclkstopFieldTaskshfclkstopShift = 0
	RegisterTaskshfclkstopFieldTaskshfclkstopMask  = 0x1
)

// SetTaskshfclkstop Stop HFXO crystal oscillator
func (r *RegisterTaskshfclkstopType) SetTaskshfclkstop(value RegisterTaskshfclkstopFieldTasks_hfclkstopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskshfclkstopFieldTaskshfclkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskshfclkstopFieldTaskshfclkstopMask)
	}
}

// RegisterTaskslfclkstartType Start LFCLK
type RegisterTaskslfclkstartType uint32

func (r *RegisterTaskslfclkstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskslfclkstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskslfclkstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskslfclkstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskslfclkstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskslfclkstartFieldTasks_lfclkstartEnumType bool

const (
	// RegisterTaskslfclkstartFieldTaskslfclkstartEnumTrigger Trigger task
	RegisterTaskslfclkstartFieldTaskslfclkstartEnumTrigger RegisterTaskslfclkstartFieldTasks_lfclkstartEnumType = true

	RegisterTaskslfclkstartFieldTaskslfclkstartShift = 0
	RegisterTaskslfclkstartFieldTaskslfclkstartMask  = 0x1
)

// SetTaskslfclkstart Start LFCLK
func (r *RegisterTaskslfclkstartType) SetTaskslfclkstart(value RegisterTaskslfclkstartFieldTasks_lfclkstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskslfclkstartFieldTaskslfclkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskslfclkstartFieldTaskslfclkstartMask)
	}
}

// RegisterTaskslfclkstopType Stop LFCLK
type RegisterTaskslfclkstopType uint32

func (r *RegisterTaskslfclkstopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskslfclkstopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskslfclkstopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskslfclkstopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskslfclkstopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskslfclkstopFieldTasks_lfclkstopEnumType bool

const (
	// RegisterTaskslfclkstopFieldTaskslfclkstopEnumTrigger Trigger task
	RegisterTaskslfclkstopFieldTaskslfclkstopEnumTrigger RegisterTaskslfclkstopFieldTasks_lfclkstopEnumType = true

	RegisterTaskslfclkstopFieldTaskslfclkstopShift = 0
	RegisterTaskslfclkstopFieldTaskslfclkstopMask  = 0x1
)

// SetTaskslfclkstop Stop LFCLK
func (r *RegisterTaskslfclkstopType) SetTaskslfclkstop(value RegisterTaskslfclkstopFieldTasks_lfclkstopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskslfclkstopFieldTaskslfclkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskslfclkstopFieldTaskslfclkstopMask)
	}
}

// RegisterTaskscalType Start calibration of LFRC
type RegisterTaskscalType uint32

func (r *RegisterTaskscalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskscalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskscalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskscalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskscalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskscalFieldTasks_calEnumType bool

const (
	// RegisterTaskscalFieldTaskscalEnumTrigger Trigger task
	RegisterTaskscalFieldTaskscalEnumTrigger RegisterTaskscalFieldTasks_calEnumType = true

	RegisterTaskscalFieldTaskscalShift = 0
	RegisterTaskscalFieldTaskscalMask  = 0x1
)

// SetTaskscal Start calibration of LFRC
func (r *RegisterTaskscalType) SetTaskscal(value RegisterTaskscalFieldTasks_calEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskscalFieldTaskscalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskscalFieldTaskscalMask)
	}
}

// RegisterTasksctstartType Start calibration timer
type RegisterTasksctstartType uint32

func (r *RegisterTasksctstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksctstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksctstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksctstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksctstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksctstartFieldTasks_ctstartEnumType bool

const (
	// RegisterTasksctstartFieldTasksctstartEnumTrigger Trigger task
	RegisterTasksctstartFieldTasksctstartEnumTrigger RegisterTasksctstartFieldTasks_ctstartEnumType = true

	RegisterTasksctstartFieldTasksctstartShift = 0
	RegisterTasksctstartFieldTasksctstartMask  = 0x1
)

// SetTasksctstart Start calibration timer
func (r *RegisterTasksctstartType) SetTasksctstart(value RegisterTasksctstartFieldTasks_ctstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksctstartFieldTasksctstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksctstartFieldTasksctstartMask)
	}
}

// RegisterTasksctstopType Stop calibration timer
type RegisterTasksctstopType uint32

func (r *RegisterTasksctstopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksctstopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksctstopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksctstopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksctstopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksctstopFieldTasks_ctstopEnumType bool

const (
	// RegisterTasksctstopFieldTasksctstopEnumTrigger Trigger task
	RegisterTasksctstopFieldTasksctstopEnumTrigger RegisterTasksctstopFieldTasks_ctstopEnumType = true

	RegisterTasksctstopFieldTasksctstopShift = 0
	RegisterTasksctstopFieldTasksctstopMask  = 0x1
)

// SetTasksctstop Stop calibration timer
func (r *RegisterTasksctstopType) SetTasksctstop(value RegisterTasksctstopFieldTasks_ctstopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksctstopFieldTasksctstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksctstopFieldTasksctstopMask)
	}
}

// RegisterEventshfclkstartedType HFXO crystal oscillator started
type RegisterEventshfclkstartedType uint32

func (r *RegisterEventshfclkstartedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventshfclkstartedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventshfclkstartedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventshfclkstartedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventshfclkstartedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventshfclkstartedFieldEvents_hfclkstartedEnumType bool

const (
	// RegisterEventshfclkstartedFieldEventshfclkstartedEnumNotgenerated Event not generated
	RegisterEventshfclkstartedFieldEventshfclkstartedEnumNotgenerated RegisterEventshfclkstartedFieldEvents_hfclkstartedEnumType = false

	// RegisterEventshfclkstartedFieldEventshfclkstartedEnumGenerated Event generated
	RegisterEventshfclkstartedFieldEventshfclkstartedEnumGenerated RegisterEventshfclkstartedFieldEvents_hfclkstartedEnumType = true

	RegisterEventshfclkstartedFieldEventshfclkstartedShift = 0
	RegisterEventshfclkstartedFieldEventshfclkstartedMask  = 0x1
)

// GetEventshfclkstarted HFXO crystal oscillator started
func (r *RegisterEventshfclkstartedType) GetEventshfclkstarted() RegisterEventshfclkstartedFieldEvents_hfclkstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventshfclkstartedFieldEventshfclkstartedMask) != 0
}

// SetEventshfclkstarted HFXO crystal oscillator started
func (r *RegisterEventshfclkstartedType) SetEventshfclkstarted(value RegisterEventshfclkstartedFieldEvents_hfclkstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventshfclkstartedFieldEventshfclkstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventshfclkstartedFieldEventshfclkstartedMask)
	}
}

// RegisterEventslfclkstartedType LFCLK started
type RegisterEventslfclkstartedType uint32

func (r *RegisterEventslfclkstartedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventslfclkstartedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventslfclkstartedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventslfclkstartedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventslfclkstartedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventslfclkstartedFieldEvents_lfclkstartedEnumType bool

const (
	// RegisterEventslfclkstartedFieldEventslfclkstartedEnumNotgenerated Event not generated
	RegisterEventslfclkstartedFieldEventslfclkstartedEnumNotgenerated RegisterEventslfclkstartedFieldEvents_lfclkstartedEnumType = false

	// RegisterEventslfclkstartedFieldEventslfclkstartedEnumGenerated Event generated
	RegisterEventslfclkstartedFieldEventslfclkstartedEnumGenerated RegisterEventslfclkstartedFieldEvents_lfclkstartedEnumType = true

	RegisterEventslfclkstartedFieldEventslfclkstartedShift = 0
	RegisterEventslfclkstartedFieldEventslfclkstartedMask  = 0x1
)

// GetEventslfclkstarted LFCLK started
func (r *RegisterEventslfclkstartedType) GetEventslfclkstarted() RegisterEventslfclkstartedFieldEvents_lfclkstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventslfclkstartedFieldEventslfclkstartedMask) != 0
}

// SetEventslfclkstarted LFCLK started
func (r *RegisterEventslfclkstartedType) SetEventslfclkstarted(value RegisterEventslfclkstartedFieldEvents_lfclkstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventslfclkstartedFieldEventslfclkstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventslfclkstartedFieldEventslfclkstartedMask)
	}
}

// RegisterEventsdoneType Calibration of LFRC completed
type RegisterEventsdoneType uint32

func (r *RegisterEventsdoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsdoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsdoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsdoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsdoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsdoneFieldEvents_doneEnumType bool

const (
	// RegisterEventsdoneFieldEventsdoneEnumNotgenerated Event not generated
	RegisterEventsdoneFieldEventsdoneEnumNotgenerated RegisterEventsdoneFieldEvents_doneEnumType = false

	// RegisterEventsdoneFieldEventsdoneEnumGenerated Event generated
	RegisterEventsdoneFieldEventsdoneEnumGenerated RegisterEventsdoneFieldEvents_doneEnumType = true

	RegisterEventsdoneFieldEventsdoneShift = 0
	RegisterEventsdoneFieldEventsdoneMask  = 0x1
)

// GetEventsdone Calibration of LFRC completed
func (r *RegisterEventsdoneType) GetEventsdone() RegisterEventsdoneFieldEvents_doneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsdoneFieldEventsdoneMask) != 0
}

// SetEventsdone Calibration of LFRC completed
func (r *RegisterEventsdoneType) SetEventsdone(value RegisterEventsdoneFieldEvents_doneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsdoneFieldEventsdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsdoneFieldEventsdoneMask)
	}
}

// RegisterEventscttoType Calibration timer timeout
type RegisterEventscttoType uint32

func (r *RegisterEventscttoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventscttoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventscttoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventscttoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventscttoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventscttoFieldEvents_cttoEnumType bool

const (
	// RegisterEventscttoFieldEventscttoEnumNotgenerated Event not generated
	RegisterEventscttoFieldEventscttoEnumNotgenerated RegisterEventscttoFieldEvents_cttoEnumType = false

	// RegisterEventscttoFieldEventscttoEnumGenerated Event generated
	RegisterEventscttoFieldEventscttoEnumGenerated RegisterEventscttoFieldEvents_cttoEnumType = true

	RegisterEventscttoFieldEventscttoShift = 0
	RegisterEventscttoFieldEventscttoMask  = 0x1
)

// GetEventsctto Calibration timer timeout
func (r *RegisterEventscttoType) GetEventsctto() RegisterEventscttoFieldEvents_cttoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventscttoFieldEventscttoMask) != 0
}

// SetEventsctto Calibration timer timeout
func (r *RegisterEventscttoType) SetEventsctto(value RegisterEventscttoFieldEvents_cttoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventscttoFieldEventscttoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventscttoFieldEventscttoMask)
	}
}

// RegisterEventsctstartedType Calibration timer has been started and is ready to process new tasks
type RegisterEventsctstartedType uint32

func (r *RegisterEventsctstartedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsctstartedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsctstartedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsctstartedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsctstartedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsctstartedFieldEvents_ctstartedEnumType bool

const (
	// RegisterEventsctstartedFieldEventsctstartedEnumNotgenerated Event not generated
	RegisterEventsctstartedFieldEventsctstartedEnumNotgenerated RegisterEventsctstartedFieldEvents_ctstartedEnumType = false

	// RegisterEventsctstartedFieldEventsctstartedEnumGenerated Event generated
	RegisterEventsctstartedFieldEventsctstartedEnumGenerated RegisterEventsctstartedFieldEvents_ctstartedEnumType = true

	RegisterEventsctstartedFieldEventsctstartedShift = 0
	RegisterEventsctstartedFieldEventsctstartedMask  = 0x1
)

// GetEventsctstarted Calibration timer has been started and is ready to process new tasks
func (r *RegisterEventsctstartedType) GetEventsctstarted() RegisterEventsctstartedFieldEvents_ctstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsctstartedFieldEventsctstartedMask) != 0
}

// SetEventsctstarted Calibration timer has been started and is ready to process new tasks
func (r *RegisterEventsctstartedType) SetEventsctstarted(value RegisterEventsctstartedFieldEvents_ctstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsctstartedFieldEventsctstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsctstartedFieldEventsctstartedMask)
	}
}

// RegisterEventsctstoppedType Calibration timer has been stopped and is ready to process new tasks
type RegisterEventsctstoppedType uint32

func (r *RegisterEventsctstoppedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsctstoppedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsctstoppedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsctstoppedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsctstoppedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsctstoppedFieldEvents_ctstoppedEnumType bool

const (
	// RegisterEventsctstoppedFieldEventsctstoppedEnumNotgenerated Event not generated
	RegisterEventsctstoppedFieldEventsctstoppedEnumNotgenerated RegisterEventsctstoppedFieldEvents_ctstoppedEnumType = false

	// RegisterEventsctstoppedFieldEventsctstoppedEnumGenerated Event generated
	RegisterEventsctstoppedFieldEventsctstoppedEnumGenerated RegisterEventsctstoppedFieldEvents_ctstoppedEnumType = true

	RegisterEventsctstoppedFieldEventsctstoppedShift = 0
	RegisterEventsctstoppedFieldEventsctstoppedMask  = 0x1
)

// GetEventsctstopped Calibration timer has been stopped and is ready to process new tasks
func (r *RegisterEventsctstoppedType) GetEventsctstopped() RegisterEventsctstoppedFieldEvents_ctstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsctstoppedFieldEventsctstoppedMask) != 0
}

// SetEventsctstopped Calibration timer has been stopped and is ready to process new tasks
func (r *RegisterEventsctstoppedType) SetEventsctstopped(value RegisterEventsctstoppedFieldEvents_ctstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsctstoppedFieldEventsctstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsctstoppedFieldEventsctstoppedMask)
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

func (r *RegisterIntensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntensetFieldHfclkstartedEnumType bool

const (
	// RegisterIntensetFieldHfclkstartedEnumDisabled Read: Disabled
	RegisterIntensetFieldHfclkstartedEnumDisabled RegisterIntensetFieldHfclkstartedEnumType = false

	// RegisterIntensetFieldHfclkstartedEnumEnabled Read: Enabled
	RegisterIntensetFieldHfclkstartedEnumEnabled RegisterIntensetFieldHfclkstartedEnumType = true

	// RegisterIntensetFieldHfclkstartedEnumSet Enable
	RegisterIntensetFieldHfclkstartedEnumSet RegisterIntensetFieldHfclkstartedEnumType = true

	RegisterIntensetFieldHfclkstartedShift = 0
	RegisterIntensetFieldHfclkstartedMask  = 0x1
)

// GetHfclkstarted Write '1' to enable interrupt for event HFCLKSTARTED
func (r *RegisterIntensetType) GetHfclkstarted() RegisterIntensetFieldHfclkstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldHfclkstartedMask) != 0
}

// SetHfclkstarted Write '1' to enable interrupt for event HFCLKSTARTED
func (r *RegisterIntensetType) SetHfclkstarted(value RegisterIntensetFieldHfclkstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldHfclkstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldHfclkstartedMask)
	}
}

type RegisterIntensetFieldLfclkstartedEnumType bool

const (
	// RegisterIntensetFieldLfclkstartedEnumDisabled Read: Disabled
	RegisterIntensetFieldLfclkstartedEnumDisabled RegisterIntensetFieldLfclkstartedEnumType = false

	// RegisterIntensetFieldLfclkstartedEnumEnabled Read: Enabled
	RegisterIntensetFieldLfclkstartedEnumEnabled RegisterIntensetFieldLfclkstartedEnumType = true

	// RegisterIntensetFieldLfclkstartedEnumSet Enable
	RegisterIntensetFieldLfclkstartedEnumSet RegisterIntensetFieldLfclkstartedEnumType = true

	RegisterIntensetFieldLfclkstartedShift = 1
	RegisterIntensetFieldLfclkstartedMask  = 0x2
)

// GetLfclkstarted Write '1' to enable interrupt for event LFCLKSTARTED
func (r *RegisterIntensetType) GetLfclkstarted() RegisterIntensetFieldLfclkstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldLfclkstartedMask) != 0
}

// SetLfclkstarted Write '1' to enable interrupt for event LFCLKSTARTED
func (r *RegisterIntensetType) SetLfclkstarted(value RegisterIntensetFieldLfclkstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldLfclkstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldLfclkstartedMask)
	}
}

type RegisterIntensetFieldDoneEnumType bool

const (
	// RegisterIntensetFieldDoneEnumDisabled Read: Disabled
	RegisterIntensetFieldDoneEnumDisabled RegisterIntensetFieldDoneEnumType = false

	// RegisterIntensetFieldDoneEnumEnabled Read: Enabled
	RegisterIntensetFieldDoneEnumEnabled RegisterIntensetFieldDoneEnumType = true

	// RegisterIntensetFieldDoneEnumSet Enable
	RegisterIntensetFieldDoneEnumSet RegisterIntensetFieldDoneEnumType = true

	RegisterIntensetFieldDoneShift = 3
	RegisterIntensetFieldDoneMask  = 0x8
)

// GetDone Write '1' to enable interrupt for event DONE
func (r *RegisterIntensetType) GetDone() RegisterIntensetFieldDoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDoneMask) != 0
}

// SetDone Write '1' to enable interrupt for event DONE
func (r *RegisterIntensetType) SetDone(value RegisterIntensetFieldDoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDoneMask)
	}
}

type RegisterIntensetFieldCttoEnumType bool

const (
	// RegisterIntensetFieldCttoEnumDisabled Read: Disabled
	RegisterIntensetFieldCttoEnumDisabled RegisterIntensetFieldCttoEnumType = false

	// RegisterIntensetFieldCttoEnumEnabled Read: Enabled
	RegisterIntensetFieldCttoEnumEnabled RegisterIntensetFieldCttoEnumType = true

	// RegisterIntensetFieldCttoEnumSet Enable
	RegisterIntensetFieldCttoEnumSet RegisterIntensetFieldCttoEnumType = true

	RegisterIntensetFieldCttoShift = 4
	RegisterIntensetFieldCttoMask  = 0x10
)

// GetCtto Write '1' to enable interrupt for event CTTO
func (r *RegisterIntensetType) GetCtto() RegisterIntensetFieldCttoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCttoMask) != 0
}

// SetCtto Write '1' to enable interrupt for event CTTO
func (r *RegisterIntensetType) SetCtto(value RegisterIntensetFieldCttoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCttoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCttoMask)
	}
}

type RegisterIntensetFieldCtstartedEnumType bool

const (
	// RegisterIntensetFieldCtstartedEnumDisabled Read: Disabled
	RegisterIntensetFieldCtstartedEnumDisabled RegisterIntensetFieldCtstartedEnumType = false

	// RegisterIntensetFieldCtstartedEnumEnabled Read: Enabled
	RegisterIntensetFieldCtstartedEnumEnabled RegisterIntensetFieldCtstartedEnumType = true

	// RegisterIntensetFieldCtstartedEnumSet Enable
	RegisterIntensetFieldCtstartedEnumSet RegisterIntensetFieldCtstartedEnumType = true

	RegisterIntensetFieldCtstartedShift = 10
	RegisterIntensetFieldCtstartedMask  = 0x400
)

// GetCtstarted Write '1' to enable interrupt for event CTSTARTED
func (r *RegisterIntensetType) GetCtstarted() RegisterIntensetFieldCtstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCtstartedMask) != 0
}

// SetCtstarted Write '1' to enable interrupt for event CTSTARTED
func (r *RegisterIntensetType) SetCtstarted(value RegisterIntensetFieldCtstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCtstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCtstartedMask)
	}
}

type RegisterIntensetFieldCtstoppedEnumType bool

const (
	// RegisterIntensetFieldCtstoppedEnumDisabled Read: Disabled
	RegisterIntensetFieldCtstoppedEnumDisabled RegisterIntensetFieldCtstoppedEnumType = false

	// RegisterIntensetFieldCtstoppedEnumEnabled Read: Enabled
	RegisterIntensetFieldCtstoppedEnumEnabled RegisterIntensetFieldCtstoppedEnumType = true

	// RegisterIntensetFieldCtstoppedEnumSet Enable
	RegisterIntensetFieldCtstoppedEnumSet RegisterIntensetFieldCtstoppedEnumType = true

	RegisterIntensetFieldCtstoppedShift = 11
	RegisterIntensetFieldCtstoppedMask  = 0x800
)

// GetCtstopped Write '1' to enable interrupt for event CTSTOPPED
func (r *RegisterIntensetType) GetCtstopped() RegisterIntensetFieldCtstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCtstoppedMask) != 0
}

// SetCtstopped Write '1' to enable interrupt for event CTSTOPPED
func (r *RegisterIntensetType) SetCtstopped(value RegisterIntensetFieldCtstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCtstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCtstoppedMask)
	}
}

// RegisterIntenclrType Disable interrupt
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenclrFieldHfclkstartedEnumType bool

const (
	// RegisterIntenclrFieldHfclkstartedEnumDisabled Read: Disabled
	RegisterIntenclrFieldHfclkstartedEnumDisabled RegisterIntenclrFieldHfclkstartedEnumType = false

	// RegisterIntenclrFieldHfclkstartedEnumEnabled Read: Enabled
	RegisterIntenclrFieldHfclkstartedEnumEnabled RegisterIntenclrFieldHfclkstartedEnumType = true

	// RegisterIntenclrFieldHfclkstartedEnumClear Disable
	RegisterIntenclrFieldHfclkstartedEnumClear RegisterIntenclrFieldHfclkstartedEnumType = true

	RegisterIntenclrFieldHfclkstartedShift = 0
	RegisterIntenclrFieldHfclkstartedMask  = 0x1
)

// GetHfclkstarted Write '1' to disable interrupt for event HFCLKSTARTED
func (r *RegisterIntenclrType) GetHfclkstarted() RegisterIntenclrFieldHfclkstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldHfclkstartedMask) != 0
}

// SetHfclkstarted Write '1' to disable interrupt for event HFCLKSTARTED
func (r *RegisterIntenclrType) SetHfclkstarted(value RegisterIntenclrFieldHfclkstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldHfclkstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldHfclkstartedMask)
	}
}

type RegisterIntenclrFieldLfclkstartedEnumType bool

const (
	// RegisterIntenclrFieldLfclkstartedEnumDisabled Read: Disabled
	RegisterIntenclrFieldLfclkstartedEnumDisabled RegisterIntenclrFieldLfclkstartedEnumType = false

	// RegisterIntenclrFieldLfclkstartedEnumEnabled Read: Enabled
	RegisterIntenclrFieldLfclkstartedEnumEnabled RegisterIntenclrFieldLfclkstartedEnumType = true

	// RegisterIntenclrFieldLfclkstartedEnumClear Disable
	RegisterIntenclrFieldLfclkstartedEnumClear RegisterIntenclrFieldLfclkstartedEnumType = true

	RegisterIntenclrFieldLfclkstartedShift = 1
	RegisterIntenclrFieldLfclkstartedMask  = 0x2
)

// GetLfclkstarted Write '1' to disable interrupt for event LFCLKSTARTED
func (r *RegisterIntenclrType) GetLfclkstarted() RegisterIntenclrFieldLfclkstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldLfclkstartedMask) != 0
}

// SetLfclkstarted Write '1' to disable interrupt for event LFCLKSTARTED
func (r *RegisterIntenclrType) SetLfclkstarted(value RegisterIntenclrFieldLfclkstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldLfclkstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldLfclkstartedMask)
	}
}

type RegisterIntenclrFieldDoneEnumType bool

const (
	// RegisterIntenclrFieldDoneEnumDisabled Read: Disabled
	RegisterIntenclrFieldDoneEnumDisabled RegisterIntenclrFieldDoneEnumType = false

	// RegisterIntenclrFieldDoneEnumEnabled Read: Enabled
	RegisterIntenclrFieldDoneEnumEnabled RegisterIntenclrFieldDoneEnumType = true

	// RegisterIntenclrFieldDoneEnumClear Disable
	RegisterIntenclrFieldDoneEnumClear RegisterIntenclrFieldDoneEnumType = true

	RegisterIntenclrFieldDoneShift = 3
	RegisterIntenclrFieldDoneMask  = 0x8
)

// GetDone Write '1' to disable interrupt for event DONE
func (r *RegisterIntenclrType) GetDone() RegisterIntenclrFieldDoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDoneMask) != 0
}

// SetDone Write '1' to disable interrupt for event DONE
func (r *RegisterIntenclrType) SetDone(value RegisterIntenclrFieldDoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDoneMask)
	}
}

type RegisterIntenclrFieldCttoEnumType bool

const (
	// RegisterIntenclrFieldCttoEnumDisabled Read: Disabled
	RegisterIntenclrFieldCttoEnumDisabled RegisterIntenclrFieldCttoEnumType = false

	// RegisterIntenclrFieldCttoEnumEnabled Read: Enabled
	RegisterIntenclrFieldCttoEnumEnabled RegisterIntenclrFieldCttoEnumType = true

	// RegisterIntenclrFieldCttoEnumClear Disable
	RegisterIntenclrFieldCttoEnumClear RegisterIntenclrFieldCttoEnumType = true

	RegisterIntenclrFieldCttoShift = 4
	RegisterIntenclrFieldCttoMask  = 0x10
)

// GetCtto Write '1' to disable interrupt for event CTTO
func (r *RegisterIntenclrType) GetCtto() RegisterIntenclrFieldCttoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCttoMask) != 0
}

// SetCtto Write '1' to disable interrupt for event CTTO
func (r *RegisterIntenclrType) SetCtto(value RegisterIntenclrFieldCttoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCttoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCttoMask)
	}
}

type RegisterIntenclrFieldCtstartedEnumType bool

const (
	// RegisterIntenclrFieldCtstartedEnumDisabled Read: Disabled
	RegisterIntenclrFieldCtstartedEnumDisabled RegisterIntenclrFieldCtstartedEnumType = false

	// RegisterIntenclrFieldCtstartedEnumEnabled Read: Enabled
	RegisterIntenclrFieldCtstartedEnumEnabled RegisterIntenclrFieldCtstartedEnumType = true

	// RegisterIntenclrFieldCtstartedEnumClear Disable
	RegisterIntenclrFieldCtstartedEnumClear RegisterIntenclrFieldCtstartedEnumType = true

	RegisterIntenclrFieldCtstartedShift = 10
	RegisterIntenclrFieldCtstartedMask  = 0x400
)

// GetCtstarted Write '1' to disable interrupt for event CTSTARTED
func (r *RegisterIntenclrType) GetCtstarted() RegisterIntenclrFieldCtstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCtstartedMask) != 0
}

// SetCtstarted Write '1' to disable interrupt for event CTSTARTED
func (r *RegisterIntenclrType) SetCtstarted(value RegisterIntenclrFieldCtstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCtstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCtstartedMask)
	}
}

type RegisterIntenclrFieldCtstoppedEnumType bool

const (
	// RegisterIntenclrFieldCtstoppedEnumDisabled Read: Disabled
	RegisterIntenclrFieldCtstoppedEnumDisabled RegisterIntenclrFieldCtstoppedEnumType = false

	// RegisterIntenclrFieldCtstoppedEnumEnabled Read: Enabled
	RegisterIntenclrFieldCtstoppedEnumEnabled RegisterIntenclrFieldCtstoppedEnumType = true

	// RegisterIntenclrFieldCtstoppedEnumClear Disable
	RegisterIntenclrFieldCtstoppedEnumClear RegisterIntenclrFieldCtstoppedEnumType = true

	RegisterIntenclrFieldCtstoppedShift = 11
	RegisterIntenclrFieldCtstoppedMask  = 0x800
)

// GetCtstopped Write '1' to disable interrupt for event CTSTOPPED
func (r *RegisterIntenclrType) GetCtstopped() RegisterIntenclrFieldCtstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCtstoppedMask) != 0
}

// SetCtstopped Write '1' to disable interrupt for event CTSTOPPED
func (r *RegisterIntenclrType) SetCtstopped(value RegisterIntenclrFieldCtstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCtstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCtstoppedMask)
	}
}

// RegisterHfclkrunType Status indicating that HFCLKSTART task has been triggered
type RegisterHfclkrunType uint32

func (r *RegisterHfclkrunType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHfclkrunType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHfclkrunType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHfclkrunType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHfclkrunType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHfclkrunFieldStatusEnumType bool

const (
	// RegisterHfclkrunFieldStatusEnumNottriggered Task not triggered
	RegisterHfclkrunFieldStatusEnumNottriggered RegisterHfclkrunFieldStatusEnumType = false

	// RegisterHfclkrunFieldStatusEnumTriggered Task triggered
	RegisterHfclkrunFieldStatusEnumTriggered RegisterHfclkrunFieldStatusEnumType = true

	RegisterHfclkrunFieldStatusShift = 0
	RegisterHfclkrunFieldStatusMask  = 0x1
)

// GetStatus HFCLKSTART task triggered or not
func (r *RegisterHfclkrunType) GetStatus() RegisterHfclkrunFieldStatusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHfclkrunFieldStatusMask) != 0
}

// RegisterHfclkstatType HFCLK status
type RegisterHfclkstatType uint32

func (r *RegisterHfclkstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHfclkstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHfclkstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHfclkstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHfclkstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHfclkstatFieldSrcEnumType bool

const (
	// RegisterHfclkstatFieldSrcEnumRc 64 MHz internal oscillator (HFINT)
	RegisterHfclkstatFieldSrcEnumRc RegisterHfclkstatFieldSrcEnumType = false

	// RegisterHfclkstatFieldSrcEnumXtal 64 MHz crystal oscillator (HFXO)
	RegisterHfclkstatFieldSrcEnumXtal RegisterHfclkstatFieldSrcEnumType = true

	RegisterHfclkstatFieldSrcShift = 0
	RegisterHfclkstatFieldSrcMask  = 0x1
)

// GetSrc Source of HFCLK
func (r *RegisterHfclkstatType) GetSrc() RegisterHfclkstatFieldSrcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHfclkstatFieldSrcMask) != 0
}

type RegisterHfclkstatFieldStateEnumType bool

const (
	// RegisterHfclkstatFieldStateEnumNotrunning HFCLK not running
	RegisterHfclkstatFieldStateEnumNotrunning RegisterHfclkstatFieldStateEnumType = false

	// RegisterHfclkstatFieldStateEnumRunning HFCLK running
	RegisterHfclkstatFieldStateEnumRunning RegisterHfclkstatFieldStateEnumType = true

	RegisterHfclkstatFieldStateShift = 16
	RegisterHfclkstatFieldStateMask  = 0x10000
)

// GetState HFCLK state
func (r *RegisterHfclkstatType) GetState() RegisterHfclkstatFieldStateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHfclkstatFieldStateMask) != 0
}

// RegisterLfclkrunType Status indicating that LFCLKSTART task has been triggered
type RegisterLfclkrunType uint32

func (r *RegisterLfclkrunType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLfclkrunType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLfclkrunType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLfclkrunType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLfclkrunType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLfclkrunFieldStatusEnumType bool

const (
	// RegisterLfclkrunFieldStatusEnumNottriggered Task not triggered
	RegisterLfclkrunFieldStatusEnumNottriggered RegisterLfclkrunFieldStatusEnumType = false

	// RegisterLfclkrunFieldStatusEnumTriggered Task triggered
	RegisterLfclkrunFieldStatusEnumTriggered RegisterLfclkrunFieldStatusEnumType = true

	RegisterLfclkrunFieldStatusShift = 0
	RegisterLfclkrunFieldStatusMask  = 0x1
)

// GetStatus LFCLKSTART task triggered or not
func (r *RegisterLfclkrunType) GetStatus() RegisterLfclkrunFieldStatusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLfclkrunFieldStatusMask) != 0
}

// RegisterLfclkstatType LFCLK status
type RegisterLfclkstatType uint32

func (r *RegisterLfclkstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLfclkstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLfclkstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLfclkstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLfclkstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLfclkstatFieldSrcEnumType uint8

const (
	// RegisterLfclkstatFieldSrcEnumRc 32.768 kHz RC oscillator (LFRC)
	RegisterLfclkstatFieldSrcEnumRc RegisterLfclkstatFieldSrcEnumType = 0x0

	// RegisterLfclkstatFieldSrcEnumXtal 32.768 kHz crystal oscillator (LFXO)
	RegisterLfclkstatFieldSrcEnumXtal RegisterLfclkstatFieldSrcEnumType = 0x1

	// RegisterLfclkstatFieldSrcEnumSynth 32.768 kHz synthesized from HFCLK (LFSYNT)
	RegisterLfclkstatFieldSrcEnumSynth RegisterLfclkstatFieldSrcEnumType = 0x2

	RegisterLfclkstatFieldSrcShift = 0
	RegisterLfclkstatFieldSrcMask  = 0x3
)

// GetSrc Source of LFCLK
func (r *RegisterLfclkstatType) GetSrc() RegisterLfclkstatFieldSrcEnumType {
	return RegisterLfclkstatFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLfclkstatFieldSrcMask) >> RegisterLfclkstatFieldSrcShift)
}

type RegisterLfclkstatFieldStateEnumType bool

const (
	// RegisterLfclkstatFieldStateEnumNotrunning LFCLK not running
	RegisterLfclkstatFieldStateEnumNotrunning RegisterLfclkstatFieldStateEnumType = false

	// RegisterLfclkstatFieldStateEnumRunning LFCLK running
	RegisterLfclkstatFieldStateEnumRunning RegisterLfclkstatFieldStateEnumType = true

	RegisterLfclkstatFieldStateShift = 16
	RegisterLfclkstatFieldStateMask  = 0x10000
)

// GetState LFCLK state
func (r *RegisterLfclkstatType) GetState() RegisterLfclkstatFieldStateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLfclkstatFieldStateMask) != 0
}

// RegisterLfclksrccopyType Copy of LFCLKSRC register, set when LFCLKSTART task was triggered
type RegisterLfclksrccopyType uint32

func (r *RegisterLfclksrccopyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLfclksrccopyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLfclksrccopyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLfclksrccopyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLfclksrccopyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLfclksrccopyFieldSrcEnumType uint8

const (
	// RegisterLfclksrccopyFieldSrcEnumRc 32.768 kHz RC oscillator (LFRC)
	RegisterLfclksrccopyFieldSrcEnumRc RegisterLfclksrccopyFieldSrcEnumType = 0x0

	// RegisterLfclksrccopyFieldSrcEnumXtal 32.768 kHz crystal oscillator (LFXO)
	RegisterLfclksrccopyFieldSrcEnumXtal RegisterLfclksrccopyFieldSrcEnumType = 0x1

	// RegisterLfclksrccopyFieldSrcEnumSynth 32.768 kHz synthesized from HFCLK (LFSYNT)
	RegisterLfclksrccopyFieldSrcEnumSynth RegisterLfclksrccopyFieldSrcEnumType = 0x2

	RegisterLfclksrccopyFieldSrcShift = 0
	RegisterLfclksrccopyFieldSrcMask  = 0x3
)

// GetSrc Clock source
func (r *RegisterLfclksrccopyType) GetSrc() RegisterLfclksrccopyFieldSrcEnumType {
	return RegisterLfclksrccopyFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLfclksrccopyFieldSrcMask) >> RegisterLfclksrccopyFieldSrcShift)
}

// RegisterLfclksrcType Clock source for the LFCLK
type RegisterLfclksrcType uint32

func (r *RegisterLfclksrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLfclksrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLfclksrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLfclksrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLfclksrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLfclksrcFieldSrcEnumType uint8

const (
	// RegisterLfclksrcFieldSrcEnumRc 32.768 kHz RC oscillator (LFRC)
	RegisterLfclksrcFieldSrcEnumRc RegisterLfclksrcFieldSrcEnumType = 0x0

	// RegisterLfclksrcFieldSrcEnumXtal 32.768 kHz crystal oscillator (LFXO)
	RegisterLfclksrcFieldSrcEnumXtal RegisterLfclksrcFieldSrcEnumType = 0x1

	// RegisterLfclksrcFieldSrcEnumSynth 32.768 kHz synthesized from HFCLK (LFSYNT)
	RegisterLfclksrcFieldSrcEnumSynth RegisterLfclksrcFieldSrcEnumType = 0x2

	RegisterLfclksrcFieldSrcShift = 0
	RegisterLfclksrcFieldSrcMask  = 0x3
)

// GetSrc Clock source
func (r *RegisterLfclksrcType) GetSrc() RegisterLfclksrcFieldSrcEnumType {
	return RegisterLfclksrcFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLfclksrcFieldSrcMask) >> RegisterLfclksrcFieldSrcShift)
}

// SetSrc Clock source
func (r *RegisterLfclksrcType) SetSrc(value RegisterLfclksrcFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLfclksrcFieldSrcMask)|(uint32(value)<<RegisterLfclksrcFieldSrcShift))
}

type RegisterLfclksrcFieldBypassEnumType bool

const (
	// RegisterLfclksrcFieldBypassEnumDisabled Disable (use with Xtal or low-swing external source)
	RegisterLfclksrcFieldBypassEnumDisabled RegisterLfclksrcFieldBypassEnumType = false

	// RegisterLfclksrcFieldBypassEnumEnabled Enable (use with rail-to-rail external source)
	RegisterLfclksrcFieldBypassEnumEnabled RegisterLfclksrcFieldBypassEnumType = true

	RegisterLfclksrcFieldBypassShift = 16
	RegisterLfclksrcFieldBypassMask  = 0x10000
)

// GetBypass Enable or disable bypass of LFCLK crystal oscillator with external clock source
func (r *RegisterLfclksrcType) GetBypass() RegisterLfclksrcFieldBypassEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLfclksrcFieldBypassMask) != 0
}

// SetBypass Enable or disable bypass of LFCLK crystal oscillator with external clock source
func (r *RegisterLfclksrcType) SetBypass(value RegisterLfclksrcFieldBypassEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLfclksrcFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLfclksrcFieldBypassMask)
	}
}

type RegisterLfclksrcFieldExternalEnumType bool

const (
	// RegisterLfclksrcFieldExternalEnumDisabled Disable external source (use with Xtal)
	RegisterLfclksrcFieldExternalEnumDisabled RegisterLfclksrcFieldExternalEnumType = false

	// RegisterLfclksrcFieldExternalEnumEnabled Enable use of external source instead of Xtal (SRC needs to be set to Xtal)
	RegisterLfclksrcFieldExternalEnumEnabled RegisterLfclksrcFieldExternalEnumType = true

	RegisterLfclksrcFieldExternalShift = 17
	RegisterLfclksrcFieldExternalMask  = 0x20000
)

// GetExternal Enable or disable external source for LFCLK
func (r *RegisterLfclksrcType) GetExternal() RegisterLfclksrcFieldExternalEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLfclksrcFieldExternalMask) != 0
}

// SetExternal Enable or disable external source for LFCLK
func (r *RegisterLfclksrcType) SetExternal(value RegisterLfclksrcFieldExternalEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLfclksrcFieldExternalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLfclksrcFieldExternalMask)
	}
}

// RegisterHfxodebounceType HFXO debounce time. The HFXO is started by triggering the TASKS_HFCLKSTART task.
type RegisterHfxodebounceType uint32

func (r *RegisterHfxodebounceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHfxodebounceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHfxodebounceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHfxodebounceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHfxodebounceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHfxodebounceFieldHfxodebounceEnumType uint8

const (
	// RegisterHfxodebounceFieldHfxodebounceEnumDb256us 256 us debounce time. Recommended for TSX-3225, FA-20H and FA-128 crystals.
	RegisterHfxodebounceFieldHfxodebounceEnumDb256us RegisterHfxodebounceFieldHfxodebounceEnumType = 0x10

	// RegisterHfxodebounceFieldHfxodebounceEnumDb1024us 1024 us debounce time. Recommended for NX1612AA and NX1210AB crystals.
	RegisterHfxodebounceFieldHfxodebounceEnumDb1024us RegisterHfxodebounceFieldHfxodebounceEnumType = 0x40

	RegisterHfxodebounceFieldHfxodebounceShift = 0
	RegisterHfxodebounceFieldHfxodebounceMask  = 0xff
)

// GetHfxodebounce HFXO debounce time. Debounce time = HFXODEBOUNCE * 16 us.
func (r *RegisterHfxodebounceType) GetHfxodebounce() RegisterHfxodebounceFieldHfxodebounceEnumType {
	return RegisterHfxodebounceFieldHfxodebounceEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHfxodebounceFieldHfxodebounceMask) >> RegisterHfxodebounceFieldHfxodebounceShift)
}

// SetHfxodebounce HFXO debounce time. Debounce time = HFXODEBOUNCE * 16 us.
func (r *RegisterHfxodebounceType) SetHfxodebounce(value RegisterHfxodebounceFieldHfxodebounceEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHfxodebounceFieldHfxodebounceMask)|(uint32(value)<<RegisterHfxodebounceFieldHfxodebounceShift))
}

// RegisterCtivType Calibration timer interval
type RegisterCtivType uint32

func (r *RegisterCtivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtivFieldCtivShift = 0
	RegisterCtivFieldCtivMask  = 0x7f
)

// GetCtiv Calibration timer interval in multiple of 0.25 seconds. Range: 0.25 seconds to 31.75 seconds.
func (r *RegisterCtivType) GetCtiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtivFieldCtivMask) >> RegisterCtivFieldCtivShift)
}

// SetCtiv Calibration timer interval in multiple of 0.25 seconds. Range: 0.25 seconds to 31.75 seconds.
func (r *RegisterCtivType) SetCtiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtivFieldCtivMask)|(uint32(value)<<RegisterCtivFieldCtivShift))
}

// RegisterTraceconfigType Clocking options for the trace port debug interface
type RegisterTraceconfigType uint32

func (r *RegisterTraceconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTraceconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTraceconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTraceconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTraceconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTraceconfigFieldTraceportspeedEnumType uint8

const (
	// RegisterTraceconfigFieldTraceportspeedEnum32mhz 32 MHz trace port clock (TRACECLK = 16 MHz)
	RegisterTraceconfigFieldTraceportspeedEnum32mhz RegisterTraceconfigFieldTraceportspeedEnumType = 0x0

	// RegisterTraceconfigFieldTraceportspeedEnum16mhz 16 MHz trace port clock (TRACECLK = 8 MHz)
	RegisterTraceconfigFieldTraceportspeedEnum16mhz RegisterTraceconfigFieldTraceportspeedEnumType = 0x1

	// RegisterTraceconfigFieldTraceportspeedEnum8mhz 8 MHz trace port clock (TRACECLK = 4 MHz)
	RegisterTraceconfigFieldTraceportspeedEnum8mhz RegisterTraceconfigFieldTraceportspeedEnumType = 0x2

	// RegisterTraceconfigFieldTraceportspeedEnum4mhz 4 MHz trace port clock (TRACECLK = 2 MHz)
	RegisterTraceconfigFieldTraceportspeedEnum4mhz RegisterTraceconfigFieldTraceportspeedEnumType = 0x3

	RegisterTraceconfigFieldTraceportspeedShift = 0
	RegisterTraceconfigFieldTraceportspeedMask  = 0x3
)

// GetTraceportspeed Speed of trace port clock. Note that the TRACECLK pin will output this clock divided by two.
func (r *RegisterTraceconfigType) GetTraceportspeed() RegisterTraceconfigFieldTraceportspeedEnumType {
	return RegisterTraceconfigFieldTraceportspeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTraceconfigFieldTraceportspeedMask) >> RegisterTraceconfigFieldTraceportspeedShift)
}

// SetTraceportspeed Speed of trace port clock. Note that the TRACECLK pin will output this clock divided by two.
func (r *RegisterTraceconfigType) SetTraceportspeed(value RegisterTraceconfigFieldTraceportspeedEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTraceconfigFieldTraceportspeedMask)|(uint32(value)<<RegisterTraceconfigFieldTraceportspeedShift))
}

type RegisterTraceconfigFieldTracemuxEnumType uint8

const (
	// RegisterTraceconfigFieldTracemuxEnumGpio No trace signals routed to pins. All pins can be used as regular GPIOs.
	RegisterTraceconfigFieldTracemuxEnumGpio RegisterTraceconfigFieldTracemuxEnumType = 0x0

	// RegisterTraceconfigFieldTracemuxEnumSerial SWO trace signal routed to pin. Remaining pins can be used as regular GPIOs.
	RegisterTraceconfigFieldTracemuxEnumSerial RegisterTraceconfigFieldTracemuxEnumType = 0x1

	// RegisterTraceconfigFieldTracemuxEnumParallel All trace signals (TRACECLK and TRACEDATA[n]) routed to pins.
	RegisterTraceconfigFieldTracemuxEnumParallel RegisterTraceconfigFieldTracemuxEnumType = 0x2

	RegisterTraceconfigFieldTracemuxShift = 16
	RegisterTraceconfigFieldTracemuxMask  = 0x30000
)

// GetTracemux Pin multiplexing of trace signals. See pin assignment chapter for more details.
func (r *RegisterTraceconfigType) GetTracemux() RegisterTraceconfigFieldTracemuxEnumType {
	return RegisterTraceconfigFieldTracemuxEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTraceconfigFieldTracemuxMask) >> RegisterTraceconfigFieldTracemuxShift)
}

// SetTracemux Pin multiplexing of trace signals. See pin assignment chapter for more details.
func (r *RegisterTraceconfigType) SetTracemux(value RegisterTraceconfigFieldTracemuxEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTraceconfigFieldTracemuxMask)|(uint32(value)<<RegisterTraceconfigFieldTracemuxShift))
}

// RegisterLfrcmodeType LFRC mode configuration
type RegisterLfrcmodeType uint32

func (r *RegisterLfrcmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLfrcmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLfrcmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLfrcmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLfrcmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLfrcmodeFieldModeEnumType bool

const (
	// RegisterLfrcmodeFieldModeEnumNormal Normal mode
	RegisterLfrcmodeFieldModeEnumNormal RegisterLfrcmodeFieldModeEnumType = false

	// RegisterLfrcmodeFieldModeEnumUlp Ultra-low power mode (ULP)
	RegisterLfrcmodeFieldModeEnumUlp RegisterLfrcmodeFieldModeEnumType = true

	RegisterLfrcmodeFieldModeShift = 0
	RegisterLfrcmodeFieldModeMask  = 0x1
)

// GetMode Set LFRC mode
func (r *RegisterLfrcmodeType) GetMode() RegisterLfrcmodeFieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLfrcmodeFieldModeMask) != 0
}

// SetMode Set LFRC mode
func (r *RegisterLfrcmodeType) SetMode(value RegisterLfrcmodeFieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLfrcmodeFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLfrcmodeFieldModeMask)
	}
}

type RegisterLfrcmodeFieldStatusEnumType bool

const (
	// RegisterLfrcmodeFieldStatusEnumNormal Normal mode
	RegisterLfrcmodeFieldStatusEnumNormal RegisterLfrcmodeFieldStatusEnumType = false

	// RegisterLfrcmodeFieldStatusEnumUlp Ultra-low power mode (ULP)
	RegisterLfrcmodeFieldStatusEnumUlp RegisterLfrcmodeFieldStatusEnumType = true

	RegisterLfrcmodeFieldStatusShift = 16
	RegisterLfrcmodeFieldStatusMask  = 0x10000
)

// GetStatus Active LFRC mode. This field is read only.
func (r *RegisterLfrcmodeType) GetStatus() RegisterLfrcmodeFieldStatusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLfrcmodeFieldStatusMask) != 0
}

// SetStatus Active LFRC mode. This field is read only.
func (r *RegisterLfrcmodeType) SetStatus(value RegisterLfrcmodeFieldStatusEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLfrcmodeFieldStatusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLfrcmodeFieldStatusMask)
	}
}
