//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package qdec

import (
	"unsafe"
	"volatile"
)

var (
	Qdec = (*_qdec)(unsafe.Pointer(uintptr(0x40012000)))
)

type _qdec struct {
	Tasksstart      RegisterTasksstartType
	Tasksstop       RegisterTasksstopType
	Tasksreadclracc RegisterTasksreadclraccType
	Tasksrdclracc   RegisterTasksrdclraccType
	Tasksrdclrdbl   RegisterTasksrdclrdblType
	_               [236]byte
	Eventssamplerdy RegisterEventssamplerdyType
	Eventsreportrdy RegisterEventsreportrdyType
	Eventsaccof     RegisterEventsaccofType
	Eventsdblrdy    RegisterEventsdblrdyType
	Eventsstopped   RegisterEventsstoppedType
	_               [236]byte
	Shorts          RegisterShortsType
	_               [256]byte
	Intenset        RegisterIntensetType
	Intenclr        RegisterIntenclrType
	_               [500]byte
	Enable          RegisterEnableType
	Ledpol          RegisterLedpolType
	Sampleper       RegisterSampleperType
	Sample          RegisterSampleType
	Reportper       RegisterReportperType
	Acc             RegisterAccType
	Accread         RegisterAccreadType
	Psel            _subPsel
	Dbfen           RegisterDbfenType
	_               [20]byte
	Ledpre          RegisterLedpreType
	Accdbl          RegisterAccdblType
	Accdblread      RegisterAccdblreadType
}

type _subPsel struct {
	Led RegisterLedType
	A   RegisterAType
	B   RegisterBType
}

// RegisterTasksstartType Task starting the quadrature decoder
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

// SetTasksstart Task starting the quadrature decoder
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Task stopping the quadrature decoder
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

// SetTasksstop Task stopping the quadrature decoder
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTasksreadclraccType Read and clear ACC and ACCDBL
type RegisterTasksreadclraccType uint32

func (r *RegisterTasksreadclraccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksreadclraccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksreadclraccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksreadclraccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksreadclraccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksreadclraccFieldTasks_readclraccEnumType bool

const (
	// RegisterTasksreadclraccFieldTasksreadclraccEnumTrigger Trigger task
	RegisterTasksreadclraccFieldTasksreadclraccEnumTrigger RegisterTasksreadclraccFieldTasks_readclraccEnumType = true

	RegisterTasksreadclraccFieldTasksreadclraccShift = 0
	RegisterTasksreadclraccFieldTasksreadclraccMask  = 0x1
)

// SetTasksreadclracc Read and clear ACC and ACCDBL
func (r *RegisterTasksreadclraccType) SetTasksreadclracc(value RegisterTasksreadclraccFieldTasks_readclraccEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksreadclraccFieldTasksreadclraccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksreadclraccFieldTasksreadclraccMask)
	}
}

// RegisterTasksrdclraccType Read and clear ACC
type RegisterTasksrdclraccType uint32

func (r *RegisterTasksrdclraccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksrdclraccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksrdclraccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksrdclraccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksrdclraccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksrdclraccFieldTasks_rdclraccEnumType bool

const (
	// RegisterTasksrdclraccFieldTasksrdclraccEnumTrigger Trigger task
	RegisterTasksrdclraccFieldTasksrdclraccEnumTrigger RegisterTasksrdclraccFieldTasks_rdclraccEnumType = true

	RegisterTasksrdclraccFieldTasksrdclraccShift = 0
	RegisterTasksrdclraccFieldTasksrdclraccMask  = 0x1
)

// SetTasksrdclracc Read and clear ACC
func (r *RegisterTasksrdclraccType) SetTasksrdclracc(value RegisterTasksrdclraccFieldTasks_rdclraccEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksrdclraccFieldTasksrdclraccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksrdclraccFieldTasksrdclraccMask)
	}
}

// RegisterTasksrdclrdblType Read and clear ACCDBL
type RegisterTasksrdclrdblType uint32

func (r *RegisterTasksrdclrdblType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksrdclrdblType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksrdclrdblType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksrdclrdblType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksrdclrdblType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksrdclrdblFieldTasks_rdclrdblEnumType bool

const (
	// RegisterTasksrdclrdblFieldTasksrdclrdblEnumTrigger Trigger task
	RegisterTasksrdclrdblFieldTasksrdclrdblEnumTrigger RegisterTasksrdclrdblFieldTasks_rdclrdblEnumType = true

	RegisterTasksrdclrdblFieldTasksrdclrdblShift = 0
	RegisterTasksrdclrdblFieldTasksrdclrdblMask  = 0x1
)

// SetTasksrdclrdbl Read and clear ACCDBL
func (r *RegisterTasksrdclrdblType) SetTasksrdclrdbl(value RegisterTasksrdclrdblFieldTasks_rdclrdblEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksrdclrdblFieldTasksrdclrdblMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksrdclrdblFieldTasksrdclrdblMask)
	}
}

// RegisterEventssamplerdyType Event being generated for every new sample value written to the SAMPLE register
type RegisterEventssamplerdyType uint32

func (r *RegisterEventssamplerdyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventssamplerdyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventssamplerdyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventssamplerdyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventssamplerdyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventssamplerdyFieldEvents_samplerdyEnumType bool

const (
	// RegisterEventssamplerdyFieldEventssamplerdyEnumNotgenerated Event not generated
	RegisterEventssamplerdyFieldEventssamplerdyEnumNotgenerated RegisterEventssamplerdyFieldEvents_samplerdyEnumType = false

	// RegisterEventssamplerdyFieldEventssamplerdyEnumGenerated Event generated
	RegisterEventssamplerdyFieldEventssamplerdyEnumGenerated RegisterEventssamplerdyFieldEvents_samplerdyEnumType = true

	RegisterEventssamplerdyFieldEventssamplerdyShift = 0
	RegisterEventssamplerdyFieldEventssamplerdyMask  = 0x1
)

// GetEventssamplerdy Event being generated for every new sample value written to the SAMPLE register
func (r *RegisterEventssamplerdyType) GetEventssamplerdy() RegisterEventssamplerdyFieldEvents_samplerdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventssamplerdyFieldEventssamplerdyMask) != 0
}

// SetEventssamplerdy Event being generated for every new sample value written to the SAMPLE register
func (r *RegisterEventssamplerdyType) SetEventssamplerdy(value RegisterEventssamplerdyFieldEvents_samplerdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventssamplerdyFieldEventssamplerdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventssamplerdyFieldEventssamplerdyMask)
	}
}

// RegisterEventsreportrdyType Non-null report ready
type RegisterEventsreportrdyType uint32

func (r *RegisterEventsreportrdyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsreportrdyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsreportrdyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsreportrdyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsreportrdyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsreportrdyFieldEvents_reportrdyEnumType bool

const (
	// RegisterEventsreportrdyFieldEventsreportrdyEnumNotgenerated Event not generated
	RegisterEventsreportrdyFieldEventsreportrdyEnumNotgenerated RegisterEventsreportrdyFieldEvents_reportrdyEnumType = false

	// RegisterEventsreportrdyFieldEventsreportrdyEnumGenerated Event generated
	RegisterEventsreportrdyFieldEventsreportrdyEnumGenerated RegisterEventsreportrdyFieldEvents_reportrdyEnumType = true

	RegisterEventsreportrdyFieldEventsreportrdyShift = 0
	RegisterEventsreportrdyFieldEventsreportrdyMask  = 0x1
)

// GetEventsreportrdy Non-null report ready
func (r *RegisterEventsreportrdyType) GetEventsreportrdy() RegisterEventsreportrdyFieldEvents_reportrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsreportrdyFieldEventsreportrdyMask) != 0
}

// SetEventsreportrdy Non-null report ready
func (r *RegisterEventsreportrdyType) SetEventsreportrdy(value RegisterEventsreportrdyFieldEvents_reportrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsreportrdyFieldEventsreportrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsreportrdyFieldEventsreportrdyMask)
	}
}

// RegisterEventsaccofType ACC or ACCDBL register overflow
type RegisterEventsaccofType uint32

func (r *RegisterEventsaccofType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsaccofType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsaccofType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsaccofType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsaccofType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsaccofFieldEvents_accofEnumType bool

const (
	// RegisterEventsaccofFieldEventsaccofEnumNotgenerated Event not generated
	RegisterEventsaccofFieldEventsaccofEnumNotgenerated RegisterEventsaccofFieldEvents_accofEnumType = false

	// RegisterEventsaccofFieldEventsaccofEnumGenerated Event generated
	RegisterEventsaccofFieldEventsaccofEnumGenerated RegisterEventsaccofFieldEvents_accofEnumType = true

	RegisterEventsaccofFieldEventsaccofShift = 0
	RegisterEventsaccofFieldEventsaccofMask  = 0x1
)

// GetEventsaccof ACC or ACCDBL register overflow
func (r *RegisterEventsaccofType) GetEventsaccof() RegisterEventsaccofFieldEvents_accofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsaccofFieldEventsaccofMask) != 0
}

// SetEventsaccof ACC or ACCDBL register overflow
func (r *RegisterEventsaccofType) SetEventsaccof(value RegisterEventsaccofFieldEvents_accofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsaccofFieldEventsaccofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsaccofFieldEventsaccofMask)
	}
}

// RegisterEventsdblrdyType Double displacement(s) detected
type RegisterEventsdblrdyType uint32

func (r *RegisterEventsdblrdyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsdblrdyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsdblrdyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsdblrdyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsdblrdyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsdblrdyFieldEvents_dblrdyEnumType bool

const (
	// RegisterEventsdblrdyFieldEventsdblrdyEnumNotgenerated Event not generated
	RegisterEventsdblrdyFieldEventsdblrdyEnumNotgenerated RegisterEventsdblrdyFieldEvents_dblrdyEnumType = false

	// RegisterEventsdblrdyFieldEventsdblrdyEnumGenerated Event generated
	RegisterEventsdblrdyFieldEventsdblrdyEnumGenerated RegisterEventsdblrdyFieldEvents_dblrdyEnumType = true

	RegisterEventsdblrdyFieldEventsdblrdyShift = 0
	RegisterEventsdblrdyFieldEventsdblrdyMask  = 0x1
)

// GetEventsdblrdy Double displacement(s) detected
func (r *RegisterEventsdblrdyType) GetEventsdblrdy() RegisterEventsdblrdyFieldEvents_dblrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsdblrdyFieldEventsdblrdyMask) != 0
}

// SetEventsdblrdy Double displacement(s) detected
func (r *RegisterEventsdblrdyType) SetEventsdblrdy(value RegisterEventsdblrdyFieldEvents_dblrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsdblrdyFieldEventsdblrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsdblrdyFieldEventsdblrdyMask)
	}
}

// RegisterEventsstoppedType QDEC has been stopped
type RegisterEventsstoppedType uint32

func (r *RegisterEventsstoppedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsstoppedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsstoppedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsstoppedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsstoppedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsstoppedFieldEvents_stoppedEnumType bool

const (
	// RegisterEventsstoppedFieldEventsstoppedEnumNotgenerated Event not generated
	RegisterEventsstoppedFieldEventsstoppedEnumNotgenerated RegisterEventsstoppedFieldEvents_stoppedEnumType = false

	// RegisterEventsstoppedFieldEventsstoppedEnumGenerated Event generated
	RegisterEventsstoppedFieldEventsstoppedEnumGenerated RegisterEventsstoppedFieldEvents_stoppedEnumType = true

	RegisterEventsstoppedFieldEventsstoppedShift = 0
	RegisterEventsstoppedFieldEventsstoppedMask  = 0x1
)

// GetEventsstopped QDEC has been stopped
func (r *RegisterEventsstoppedType) GetEventsstopped() RegisterEventsstoppedFieldEvents_stoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstoppedFieldEventsstoppedMask) != 0
}

// SetEventsstopped QDEC has been stopped
func (r *RegisterEventsstoppedType) SetEventsstopped(value RegisterEventsstoppedFieldEvents_stoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstoppedFieldEventsstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstoppedFieldEventsstoppedMask)
	}
}

// RegisterShortsType Shortcuts between local events and tasks
type RegisterShortsType uint32

func (r *RegisterShortsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShortsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShortsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShortsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShortsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterShortsFieldReportrdy_readclraccEnumType bool

const (
	// RegisterShortsFieldReportrdyreadclraccEnumDisabled Disable shortcut
	RegisterShortsFieldReportrdyreadclraccEnumDisabled RegisterShortsFieldReportrdy_readclraccEnumType = false

	// RegisterShortsFieldReportrdyreadclraccEnumEnabled Enable shortcut
	RegisterShortsFieldReportrdyreadclraccEnumEnabled RegisterShortsFieldReportrdy_readclraccEnumType = true

	RegisterShortsFieldReportrdyreadclraccShift = 0
	RegisterShortsFieldReportrdyreadclraccMask  = 0x1
)

// GetReportrdyreadclracc Shortcut between event REPORTRDY and task READCLRACC
func (r *RegisterShortsType) GetReportrdyreadclracc() RegisterShortsFieldReportrdy_readclraccEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldReportrdyreadclraccMask) != 0
}

// SetReportrdyreadclracc Shortcut between event REPORTRDY and task READCLRACC
func (r *RegisterShortsType) SetReportrdyreadclracc(value RegisterShortsFieldReportrdy_readclraccEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldReportrdyreadclraccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldReportrdyreadclraccMask)
	}
}

type RegisterShortsFieldSamplerdy_stopEnumType bool

const (
	// RegisterShortsFieldSamplerdystopEnumDisabled Disable shortcut
	RegisterShortsFieldSamplerdystopEnumDisabled RegisterShortsFieldSamplerdy_stopEnumType = false

	// RegisterShortsFieldSamplerdystopEnumEnabled Enable shortcut
	RegisterShortsFieldSamplerdystopEnumEnabled RegisterShortsFieldSamplerdy_stopEnumType = true

	RegisterShortsFieldSamplerdystopShift = 1
	RegisterShortsFieldSamplerdystopMask  = 0x2
)

// GetSamplerdystop Shortcut between event SAMPLERDY and task STOP
func (r *RegisterShortsType) GetSamplerdystop() RegisterShortsFieldSamplerdy_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldSamplerdystopMask) != 0
}

// SetSamplerdystop Shortcut between event SAMPLERDY and task STOP
func (r *RegisterShortsType) SetSamplerdystop(value RegisterShortsFieldSamplerdy_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldSamplerdystopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldSamplerdystopMask)
	}
}

type RegisterShortsFieldReportrdy_rdclraccEnumType bool

const (
	// RegisterShortsFieldReportrdyrdclraccEnumDisabled Disable shortcut
	RegisterShortsFieldReportrdyrdclraccEnumDisabled RegisterShortsFieldReportrdy_rdclraccEnumType = false

	// RegisterShortsFieldReportrdyrdclraccEnumEnabled Enable shortcut
	RegisterShortsFieldReportrdyrdclraccEnumEnabled RegisterShortsFieldReportrdy_rdclraccEnumType = true

	RegisterShortsFieldReportrdyrdclraccShift = 2
	RegisterShortsFieldReportrdyrdclraccMask  = 0x4
)

// GetReportrdyrdclracc Shortcut between event REPORTRDY and task RDCLRACC
func (r *RegisterShortsType) GetReportrdyrdclracc() RegisterShortsFieldReportrdy_rdclraccEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldReportrdyrdclraccMask) != 0
}

// SetReportrdyrdclracc Shortcut between event REPORTRDY and task RDCLRACC
func (r *RegisterShortsType) SetReportrdyrdclracc(value RegisterShortsFieldReportrdy_rdclraccEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldReportrdyrdclraccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldReportrdyrdclraccMask)
	}
}

type RegisterShortsFieldReportrdy_stopEnumType bool

const (
	// RegisterShortsFieldReportrdystopEnumDisabled Disable shortcut
	RegisterShortsFieldReportrdystopEnumDisabled RegisterShortsFieldReportrdy_stopEnumType = false

	// RegisterShortsFieldReportrdystopEnumEnabled Enable shortcut
	RegisterShortsFieldReportrdystopEnumEnabled RegisterShortsFieldReportrdy_stopEnumType = true

	RegisterShortsFieldReportrdystopShift = 3
	RegisterShortsFieldReportrdystopMask  = 0x8
)

// GetReportrdystop Shortcut between event REPORTRDY and task STOP
func (r *RegisterShortsType) GetReportrdystop() RegisterShortsFieldReportrdy_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldReportrdystopMask) != 0
}

// SetReportrdystop Shortcut between event REPORTRDY and task STOP
func (r *RegisterShortsType) SetReportrdystop(value RegisterShortsFieldReportrdy_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldReportrdystopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldReportrdystopMask)
	}
}

type RegisterShortsFieldDblrdy_rdclrdblEnumType bool

const (
	// RegisterShortsFieldDblrdyrdclrdblEnumDisabled Disable shortcut
	RegisterShortsFieldDblrdyrdclrdblEnumDisabled RegisterShortsFieldDblrdy_rdclrdblEnumType = false

	// RegisterShortsFieldDblrdyrdclrdblEnumEnabled Enable shortcut
	RegisterShortsFieldDblrdyrdclrdblEnumEnabled RegisterShortsFieldDblrdy_rdclrdblEnumType = true

	RegisterShortsFieldDblrdyrdclrdblShift = 4
	RegisterShortsFieldDblrdyrdclrdblMask  = 0x10
)

// GetDblrdyrdclrdbl Shortcut between event DBLRDY and task RDCLRDBL
func (r *RegisterShortsType) GetDblrdyrdclrdbl() RegisterShortsFieldDblrdy_rdclrdblEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldDblrdyrdclrdblMask) != 0
}

// SetDblrdyrdclrdbl Shortcut between event DBLRDY and task RDCLRDBL
func (r *RegisterShortsType) SetDblrdyrdclrdbl(value RegisterShortsFieldDblrdy_rdclrdblEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldDblrdyrdclrdblMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldDblrdyrdclrdblMask)
	}
}

type RegisterShortsFieldDblrdy_stopEnumType bool

const (
	// RegisterShortsFieldDblrdystopEnumDisabled Disable shortcut
	RegisterShortsFieldDblrdystopEnumDisabled RegisterShortsFieldDblrdy_stopEnumType = false

	// RegisterShortsFieldDblrdystopEnumEnabled Enable shortcut
	RegisterShortsFieldDblrdystopEnumEnabled RegisterShortsFieldDblrdy_stopEnumType = true

	RegisterShortsFieldDblrdystopShift = 5
	RegisterShortsFieldDblrdystopMask  = 0x20
)

// GetDblrdystop Shortcut between event DBLRDY and task STOP
func (r *RegisterShortsType) GetDblrdystop() RegisterShortsFieldDblrdy_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldDblrdystopMask) != 0
}

// SetDblrdystop Shortcut between event DBLRDY and task STOP
func (r *RegisterShortsType) SetDblrdystop(value RegisterShortsFieldDblrdy_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldDblrdystopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldDblrdystopMask)
	}
}

type RegisterShortsFieldSamplerdy_readclraccEnumType bool

const (
	// RegisterShortsFieldSamplerdyreadclraccEnumDisabled Disable shortcut
	RegisterShortsFieldSamplerdyreadclraccEnumDisabled RegisterShortsFieldSamplerdy_readclraccEnumType = false

	// RegisterShortsFieldSamplerdyreadclraccEnumEnabled Enable shortcut
	RegisterShortsFieldSamplerdyreadclraccEnumEnabled RegisterShortsFieldSamplerdy_readclraccEnumType = true

	RegisterShortsFieldSamplerdyreadclraccShift = 6
	RegisterShortsFieldSamplerdyreadclraccMask  = 0x40
)

// GetSamplerdyreadclracc Shortcut between event SAMPLERDY and task READCLRACC
func (r *RegisterShortsType) GetSamplerdyreadclracc() RegisterShortsFieldSamplerdy_readclraccEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldSamplerdyreadclraccMask) != 0
}

// SetSamplerdyreadclracc Shortcut between event SAMPLERDY and task READCLRACC
func (r *RegisterShortsType) SetSamplerdyreadclracc(value RegisterShortsFieldSamplerdy_readclraccEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldSamplerdyreadclraccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldSamplerdyreadclraccMask)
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

type RegisterIntensetFieldSamplerdyEnumType bool

const (
	// RegisterIntensetFieldSamplerdyEnumDisabled Read: Disabled
	RegisterIntensetFieldSamplerdyEnumDisabled RegisterIntensetFieldSamplerdyEnumType = false

	// RegisterIntensetFieldSamplerdyEnumEnabled Read: Enabled
	RegisterIntensetFieldSamplerdyEnumEnabled RegisterIntensetFieldSamplerdyEnumType = true

	// RegisterIntensetFieldSamplerdyEnumSet Enable
	RegisterIntensetFieldSamplerdyEnumSet RegisterIntensetFieldSamplerdyEnumType = true

	RegisterIntensetFieldSamplerdyShift = 0
	RegisterIntensetFieldSamplerdyMask  = 0x1
)

// GetSamplerdy Write '1' to enable interrupt for event SAMPLERDY
func (r *RegisterIntensetType) GetSamplerdy() RegisterIntensetFieldSamplerdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSamplerdyMask) != 0
}

// SetSamplerdy Write '1' to enable interrupt for event SAMPLERDY
func (r *RegisterIntensetType) SetSamplerdy(value RegisterIntensetFieldSamplerdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSamplerdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSamplerdyMask)
	}
}

type RegisterIntensetFieldReportrdyEnumType bool

const (
	// RegisterIntensetFieldReportrdyEnumDisabled Read: Disabled
	RegisterIntensetFieldReportrdyEnumDisabled RegisterIntensetFieldReportrdyEnumType = false

	// RegisterIntensetFieldReportrdyEnumEnabled Read: Enabled
	RegisterIntensetFieldReportrdyEnumEnabled RegisterIntensetFieldReportrdyEnumType = true

	// RegisterIntensetFieldReportrdyEnumSet Enable
	RegisterIntensetFieldReportrdyEnumSet RegisterIntensetFieldReportrdyEnumType = true

	RegisterIntensetFieldReportrdyShift = 1
	RegisterIntensetFieldReportrdyMask  = 0x2
)

// GetReportrdy Write '1' to enable interrupt for event REPORTRDY
func (r *RegisterIntensetType) GetReportrdy() RegisterIntensetFieldReportrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldReportrdyMask) != 0
}

// SetReportrdy Write '1' to enable interrupt for event REPORTRDY
func (r *RegisterIntensetType) SetReportrdy(value RegisterIntensetFieldReportrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldReportrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldReportrdyMask)
	}
}

type RegisterIntensetFieldAccofEnumType bool

const (
	// RegisterIntensetFieldAccofEnumDisabled Read: Disabled
	RegisterIntensetFieldAccofEnumDisabled RegisterIntensetFieldAccofEnumType = false

	// RegisterIntensetFieldAccofEnumEnabled Read: Enabled
	RegisterIntensetFieldAccofEnumEnabled RegisterIntensetFieldAccofEnumType = true

	// RegisterIntensetFieldAccofEnumSet Enable
	RegisterIntensetFieldAccofEnumSet RegisterIntensetFieldAccofEnumType = true

	RegisterIntensetFieldAccofShift = 2
	RegisterIntensetFieldAccofMask  = 0x4
)

// GetAccof Write '1' to enable interrupt for event ACCOF
func (r *RegisterIntensetType) GetAccof() RegisterIntensetFieldAccofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldAccofMask) != 0
}

// SetAccof Write '1' to enable interrupt for event ACCOF
func (r *RegisterIntensetType) SetAccof(value RegisterIntensetFieldAccofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldAccofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldAccofMask)
	}
}

type RegisterIntensetFieldDblrdyEnumType bool

const (
	// RegisterIntensetFieldDblrdyEnumDisabled Read: Disabled
	RegisterIntensetFieldDblrdyEnumDisabled RegisterIntensetFieldDblrdyEnumType = false

	// RegisterIntensetFieldDblrdyEnumEnabled Read: Enabled
	RegisterIntensetFieldDblrdyEnumEnabled RegisterIntensetFieldDblrdyEnumType = true

	// RegisterIntensetFieldDblrdyEnumSet Enable
	RegisterIntensetFieldDblrdyEnumSet RegisterIntensetFieldDblrdyEnumType = true

	RegisterIntensetFieldDblrdyShift = 3
	RegisterIntensetFieldDblrdyMask  = 0x8
)

// GetDblrdy Write '1' to enable interrupt for event DBLRDY
func (r *RegisterIntensetType) GetDblrdy() RegisterIntensetFieldDblrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDblrdyMask) != 0
}

// SetDblrdy Write '1' to enable interrupt for event DBLRDY
func (r *RegisterIntensetType) SetDblrdy(value RegisterIntensetFieldDblrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDblrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDblrdyMask)
	}
}

type RegisterIntensetFieldStoppedEnumType bool

const (
	// RegisterIntensetFieldStoppedEnumDisabled Read: Disabled
	RegisterIntensetFieldStoppedEnumDisabled RegisterIntensetFieldStoppedEnumType = false

	// RegisterIntensetFieldStoppedEnumEnabled Read: Enabled
	RegisterIntensetFieldStoppedEnumEnabled RegisterIntensetFieldStoppedEnumType = true

	// RegisterIntensetFieldStoppedEnumSet Enable
	RegisterIntensetFieldStoppedEnumSet RegisterIntensetFieldStoppedEnumType = true

	RegisterIntensetFieldStoppedShift = 4
	RegisterIntensetFieldStoppedMask  = 0x10
)

// GetStopped Write '1' to enable interrupt for event STOPPED
func (r *RegisterIntensetType) GetStopped() RegisterIntensetFieldStoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldStoppedMask) != 0
}

// SetStopped Write '1' to enable interrupt for event STOPPED
func (r *RegisterIntensetType) SetStopped(value RegisterIntensetFieldStoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldStoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldStoppedMask)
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

type RegisterIntenclrFieldSamplerdyEnumType bool

const (
	// RegisterIntenclrFieldSamplerdyEnumDisabled Read: Disabled
	RegisterIntenclrFieldSamplerdyEnumDisabled RegisterIntenclrFieldSamplerdyEnumType = false

	// RegisterIntenclrFieldSamplerdyEnumEnabled Read: Enabled
	RegisterIntenclrFieldSamplerdyEnumEnabled RegisterIntenclrFieldSamplerdyEnumType = true

	// RegisterIntenclrFieldSamplerdyEnumClear Disable
	RegisterIntenclrFieldSamplerdyEnumClear RegisterIntenclrFieldSamplerdyEnumType = true

	RegisterIntenclrFieldSamplerdyShift = 0
	RegisterIntenclrFieldSamplerdyMask  = 0x1
)

// GetSamplerdy Write '1' to disable interrupt for event SAMPLERDY
func (r *RegisterIntenclrType) GetSamplerdy() RegisterIntenclrFieldSamplerdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSamplerdyMask) != 0
}

// SetSamplerdy Write '1' to disable interrupt for event SAMPLERDY
func (r *RegisterIntenclrType) SetSamplerdy(value RegisterIntenclrFieldSamplerdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSamplerdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSamplerdyMask)
	}
}

type RegisterIntenclrFieldReportrdyEnumType bool

const (
	// RegisterIntenclrFieldReportrdyEnumDisabled Read: Disabled
	RegisterIntenclrFieldReportrdyEnumDisabled RegisterIntenclrFieldReportrdyEnumType = false

	// RegisterIntenclrFieldReportrdyEnumEnabled Read: Enabled
	RegisterIntenclrFieldReportrdyEnumEnabled RegisterIntenclrFieldReportrdyEnumType = true

	// RegisterIntenclrFieldReportrdyEnumClear Disable
	RegisterIntenclrFieldReportrdyEnumClear RegisterIntenclrFieldReportrdyEnumType = true

	RegisterIntenclrFieldReportrdyShift = 1
	RegisterIntenclrFieldReportrdyMask  = 0x2
)

// GetReportrdy Write '1' to disable interrupt for event REPORTRDY
func (r *RegisterIntenclrType) GetReportrdy() RegisterIntenclrFieldReportrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldReportrdyMask) != 0
}

// SetReportrdy Write '1' to disable interrupt for event REPORTRDY
func (r *RegisterIntenclrType) SetReportrdy(value RegisterIntenclrFieldReportrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldReportrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldReportrdyMask)
	}
}

type RegisterIntenclrFieldAccofEnumType bool

const (
	// RegisterIntenclrFieldAccofEnumDisabled Read: Disabled
	RegisterIntenclrFieldAccofEnumDisabled RegisterIntenclrFieldAccofEnumType = false

	// RegisterIntenclrFieldAccofEnumEnabled Read: Enabled
	RegisterIntenclrFieldAccofEnumEnabled RegisterIntenclrFieldAccofEnumType = true

	// RegisterIntenclrFieldAccofEnumClear Disable
	RegisterIntenclrFieldAccofEnumClear RegisterIntenclrFieldAccofEnumType = true

	RegisterIntenclrFieldAccofShift = 2
	RegisterIntenclrFieldAccofMask  = 0x4
)

// GetAccof Write '1' to disable interrupt for event ACCOF
func (r *RegisterIntenclrType) GetAccof() RegisterIntenclrFieldAccofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldAccofMask) != 0
}

// SetAccof Write '1' to disable interrupt for event ACCOF
func (r *RegisterIntenclrType) SetAccof(value RegisterIntenclrFieldAccofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldAccofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldAccofMask)
	}
}

type RegisterIntenclrFieldDblrdyEnumType bool

const (
	// RegisterIntenclrFieldDblrdyEnumDisabled Read: Disabled
	RegisterIntenclrFieldDblrdyEnumDisabled RegisterIntenclrFieldDblrdyEnumType = false

	// RegisterIntenclrFieldDblrdyEnumEnabled Read: Enabled
	RegisterIntenclrFieldDblrdyEnumEnabled RegisterIntenclrFieldDblrdyEnumType = true

	// RegisterIntenclrFieldDblrdyEnumClear Disable
	RegisterIntenclrFieldDblrdyEnumClear RegisterIntenclrFieldDblrdyEnumType = true

	RegisterIntenclrFieldDblrdyShift = 3
	RegisterIntenclrFieldDblrdyMask  = 0x8
)

// GetDblrdy Write '1' to disable interrupt for event DBLRDY
func (r *RegisterIntenclrType) GetDblrdy() RegisterIntenclrFieldDblrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDblrdyMask) != 0
}

// SetDblrdy Write '1' to disable interrupt for event DBLRDY
func (r *RegisterIntenclrType) SetDblrdy(value RegisterIntenclrFieldDblrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDblrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDblrdyMask)
	}
}

type RegisterIntenclrFieldStoppedEnumType bool

const (
	// RegisterIntenclrFieldStoppedEnumDisabled Read: Disabled
	RegisterIntenclrFieldStoppedEnumDisabled RegisterIntenclrFieldStoppedEnumType = false

	// RegisterIntenclrFieldStoppedEnumEnabled Read: Enabled
	RegisterIntenclrFieldStoppedEnumEnabled RegisterIntenclrFieldStoppedEnumType = true

	// RegisterIntenclrFieldStoppedEnumClear Disable
	RegisterIntenclrFieldStoppedEnumClear RegisterIntenclrFieldStoppedEnumType = true

	RegisterIntenclrFieldStoppedShift = 4
	RegisterIntenclrFieldStoppedMask  = 0x10
)

// GetStopped Write '1' to disable interrupt for event STOPPED
func (r *RegisterIntenclrType) GetStopped() RegisterIntenclrFieldStoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldStoppedMask) != 0
}

// SetStopped Write '1' to disable interrupt for event STOPPED
func (r *RegisterIntenclrType) SetStopped(value RegisterIntenclrFieldStoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldStoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldStoppedMask)
	}
}

// RegisterEnableType Enable the quadrature decoder
type RegisterEnableType uint32

func (r *RegisterEnableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEnableFieldEnableEnumType bool

const (
	// RegisterEnableFieldEnableEnumDisabled Disable
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = false

	// RegisterEnableFieldEnableEnumEnabled Enable
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = true

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0x1
)

// GetEnable Enable or disable the quadrature decoder
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) != 0
}

// SetEnable Enable or disable the quadrature decoder
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnableFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)
	}
}

// RegisterLedpolType LED output pin polarity
type RegisterLedpolType uint32

func (r *RegisterLedpolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLedpolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLedpolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLedpolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLedpolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLedpolFieldLedpolEnumType bool

const (
	// RegisterLedpolFieldLedpolEnumActivelow Led active on output pin low
	RegisterLedpolFieldLedpolEnumActivelow RegisterLedpolFieldLedpolEnumType = false

	// RegisterLedpolFieldLedpolEnumActivehigh Led active on output pin high
	RegisterLedpolFieldLedpolEnumActivehigh RegisterLedpolFieldLedpolEnumType = true

	RegisterLedpolFieldLedpolShift = 0
	RegisterLedpolFieldLedpolMask  = 0x1
)

// GetLedpol LED output pin polarity
func (r *RegisterLedpolType) GetLedpol() RegisterLedpolFieldLedpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLedpolFieldLedpolMask) != 0
}

// SetLedpol LED output pin polarity
func (r *RegisterLedpolType) SetLedpol(value RegisterLedpolFieldLedpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLedpolFieldLedpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLedpolFieldLedpolMask)
	}
}

// RegisterSampleperType Sample period
type RegisterSampleperType uint32

func (r *RegisterSampleperType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSampleperType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSampleperType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSampleperType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSampleperType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSampleperFieldSampleperEnumType uint8

const (
	// RegisterSampleperFieldSampleperEnum128us 128 us
	RegisterSampleperFieldSampleperEnum128us RegisterSampleperFieldSampleperEnumType = 0x0

	// RegisterSampleperFieldSampleperEnum256us 256 us
	RegisterSampleperFieldSampleperEnum256us RegisterSampleperFieldSampleperEnumType = 0x1

	// RegisterSampleperFieldSampleperEnum512us 512 us
	RegisterSampleperFieldSampleperEnum512us RegisterSampleperFieldSampleperEnumType = 0x2

	// RegisterSampleperFieldSampleperEnum1024us 1024 us
	RegisterSampleperFieldSampleperEnum1024us RegisterSampleperFieldSampleperEnumType = 0x3

	// RegisterSampleperFieldSampleperEnum2048us 2048 us
	RegisterSampleperFieldSampleperEnum2048us RegisterSampleperFieldSampleperEnumType = 0x4

	// RegisterSampleperFieldSampleperEnum4096us 4096 us
	RegisterSampleperFieldSampleperEnum4096us RegisterSampleperFieldSampleperEnumType = 0x5

	// RegisterSampleperFieldSampleperEnum8192us 8192 us
	RegisterSampleperFieldSampleperEnum8192us RegisterSampleperFieldSampleperEnumType = 0x6

	// RegisterSampleperFieldSampleperEnum16384us 16384 us
	RegisterSampleperFieldSampleperEnum16384us RegisterSampleperFieldSampleperEnumType = 0x7

	// RegisterSampleperFieldSampleperEnum32ms 32768 us
	RegisterSampleperFieldSampleperEnum32ms RegisterSampleperFieldSampleperEnumType = 0x8

	// RegisterSampleperFieldSampleperEnum65ms 65536 us
	RegisterSampleperFieldSampleperEnum65ms RegisterSampleperFieldSampleperEnumType = 0x9

	// RegisterSampleperFieldSampleperEnum131ms 131072 us
	RegisterSampleperFieldSampleperEnum131ms RegisterSampleperFieldSampleperEnumType = 0xa

	RegisterSampleperFieldSampleperShift = 0
	RegisterSampleperFieldSampleperMask  = 0xf
)

// GetSampleper Sample period. The SAMPLE register will be updated for every new sample
func (r *RegisterSampleperType) GetSampleper() RegisterSampleperFieldSampleperEnumType {
	return RegisterSampleperFieldSampleperEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSampleperFieldSampleperMask) >> RegisterSampleperFieldSampleperShift)
}

// SetSampleper Sample period. The SAMPLE register will be updated for every new sample
func (r *RegisterSampleperType) SetSampleper(value RegisterSampleperFieldSampleperEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSampleperFieldSampleperMask)|(uint32(value)<<RegisterSampleperFieldSampleperShift))
}

// RegisterSampleType Motion sample value
type RegisterSampleType uint32

func (r *RegisterSampleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSampleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSampleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSampleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSampleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSampleFieldSampleShift = 0
	RegisterSampleFieldSampleMask  = 0xffffffff
)

// GetSample Last motion sample
func (r *RegisterSampleType) GetSample() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSampleFieldSampleMask) >> RegisterSampleFieldSampleShift)
}

// RegisterReportperType Number of samples to be taken before REPORTRDY and DBLRDY events can be generated
type RegisterReportperType uint32

func (r *RegisterReportperType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReportperType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReportperType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReportperType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReportperType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterReportperFieldReportperEnumType uint8

const (
	// RegisterReportperFieldReportperEnum10smpl 10 samples/report
	RegisterReportperFieldReportperEnum10smpl RegisterReportperFieldReportperEnumType = 0x0

	// RegisterReportperFieldReportperEnum40smpl 40 samples/report
	RegisterReportperFieldReportperEnum40smpl RegisterReportperFieldReportperEnumType = 0x1

	// RegisterReportperFieldReportperEnum80smpl 80 samples/report
	RegisterReportperFieldReportperEnum80smpl RegisterReportperFieldReportperEnumType = 0x2

	// RegisterReportperFieldReportperEnum120smpl 120 samples/report
	RegisterReportperFieldReportperEnum120smpl RegisterReportperFieldReportperEnumType = 0x3

	// RegisterReportperFieldReportperEnum160smpl 160 samples/report
	RegisterReportperFieldReportperEnum160smpl RegisterReportperFieldReportperEnumType = 0x4

	// RegisterReportperFieldReportperEnum200smpl 200 samples/report
	RegisterReportperFieldReportperEnum200smpl RegisterReportperFieldReportperEnumType = 0x5

	// RegisterReportperFieldReportperEnum240smpl 240 samples/report
	RegisterReportperFieldReportperEnum240smpl RegisterReportperFieldReportperEnumType = 0x6

	// RegisterReportperFieldReportperEnum280smpl 280 samples/report
	RegisterReportperFieldReportperEnum280smpl RegisterReportperFieldReportperEnumType = 0x7

	// RegisterReportperFieldReportperEnum1smpl 1 sample/report
	RegisterReportperFieldReportperEnum1smpl RegisterReportperFieldReportperEnumType = 0x8

	RegisterReportperFieldReportperShift = 0
	RegisterReportperFieldReportperMask  = 0xf
)

// GetReportper Specifies the number of samples to be accumulated in the ACC register before the REPORTRDY and DBLRDY events can be generated.
func (r *RegisterReportperType) GetReportper() RegisterReportperFieldReportperEnumType {
	return RegisterReportperFieldReportperEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterReportperFieldReportperMask) >> RegisterReportperFieldReportperShift)
}

// SetReportper Specifies the number of samples to be accumulated in the ACC register before the REPORTRDY and DBLRDY events can be generated.
func (r *RegisterReportperType) SetReportper(value RegisterReportperFieldReportperEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReportperFieldReportperMask)|(uint32(value)<<RegisterReportperFieldReportperShift))
}

// RegisterAccType Register accumulating the valid transitions
type RegisterAccType uint32

func (r *RegisterAccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAccFieldAccShift = 0
	RegisterAccFieldAccMask  = 0xffffffff
)

// GetAcc Register accumulating all valid samples (not double transition) read from the SAMPLE register.
func (r *RegisterAccType) GetAcc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAccFieldAccMask) >> RegisterAccFieldAccShift)
}

// RegisterAccreadType Snapshot of the ACC register, updated by the READCLRACC or RDCLRACC task
type RegisterAccreadType uint32

func (r *RegisterAccreadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAccreadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAccreadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAccreadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAccreadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAccreadFieldAccreadShift = 0
	RegisterAccreadFieldAccreadMask  = 0xffffffff
)

// GetAccread Snapshot of the ACC register.
func (r *RegisterAccreadType) GetAccread() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAccreadFieldAccreadMask) >> RegisterAccreadFieldAccreadShift)
}

// RegisterDbfenType Enable input debounce filters
type RegisterDbfenType uint32

func (r *RegisterDbfenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbfenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbfenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbfenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbfenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDbfenFieldDbfenEnumType bool

const (
	// RegisterDbfenFieldDbfenEnumDisabled Debounce input filters disabled
	RegisterDbfenFieldDbfenEnumDisabled RegisterDbfenFieldDbfenEnumType = false

	// RegisterDbfenFieldDbfenEnumEnabled Debounce input filters enabled
	RegisterDbfenFieldDbfenEnumEnabled RegisterDbfenFieldDbfenEnumType = true

	RegisterDbfenFieldDbfenShift = 0
	RegisterDbfenFieldDbfenMask  = 0x1
)

// GetDbfen Enable input debounce filters
func (r *RegisterDbfenType) GetDbfen() RegisterDbfenFieldDbfenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbfenFieldDbfenMask) != 0
}

// SetDbfen Enable input debounce filters
func (r *RegisterDbfenType) SetDbfen(value RegisterDbfenFieldDbfenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbfenFieldDbfenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbfenFieldDbfenMask)
	}
}

// RegisterLedpreType Time period the LED is switched ON prior to sampling
type RegisterLedpreType uint32

func (r *RegisterLedpreType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLedpreType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLedpreType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLedpreType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLedpreType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLedpreFieldLedpreShift = 0
	RegisterLedpreFieldLedpreMask  = 0x1ff
)

// GetLedpre Period in us the LED is switched on prior to sampling
func (r *RegisterLedpreType) GetLedpre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLedpreFieldLedpreMask) >> RegisterLedpreFieldLedpreShift)
}

// SetLedpre Period in us the LED is switched on prior to sampling
func (r *RegisterLedpreType) SetLedpre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLedpreFieldLedpreMask)|(uint32(value)<<RegisterLedpreFieldLedpreShift))
}

// RegisterAccdblType Register accumulating the number of detected double transitions
type RegisterAccdblType uint32

func (r *RegisterAccdblType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAccdblType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAccdblType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAccdblType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAccdblType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAccdblFieldAccdblShift = 0
	RegisterAccdblFieldAccdblMask  = 0xf
)

// GetAccdbl Register accumulating the number of detected double or illegal transitions. ( SAMPLE = 2 ).
func (r *RegisterAccdblType) GetAccdbl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAccdblFieldAccdblMask) >> RegisterAccdblFieldAccdblShift)
}

// RegisterAccdblreadType Snapshot of the ACCDBL, updated by the READCLRACC or RDCLRDBL task
type RegisterAccdblreadType uint32

func (r *RegisterAccdblreadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAccdblreadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAccdblreadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAccdblreadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAccdblreadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAccdblreadFieldAccdblreadShift = 0
	RegisterAccdblreadFieldAccdblreadMask  = 0xf
)

// GetAccdblread Snapshot of the ACCDBL register. This field is updated when the READCLRACC or RDCLRDBL task is triggered.
func (r *RegisterAccdblreadType) GetAccdblread() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAccdblreadFieldAccdblreadMask) >> RegisterAccdblreadFieldAccdblreadShift)
}

// RegisterLedType Pin select for LED signal
type RegisterLedType uint32

func (r *RegisterLedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLedFieldPinShift = 0
	RegisterLedFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterLedType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLedFieldPinMask) >> RegisterLedFieldPinShift)
}

// SetPin Pin number
func (r *RegisterLedType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLedFieldPinMask)|(uint32(value)<<RegisterLedFieldPinShift))
}

const (
	RegisterLedFieldPortShift = 5
	RegisterLedFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterLedType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLedFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterLedType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLedFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLedFieldPortMask)
	}
}

type RegisterLedFieldConnectEnumType bool

const (
	// RegisterLedFieldConnectEnumDisconnected Disconnect
	RegisterLedFieldConnectEnumDisconnected RegisterLedFieldConnectEnumType = true

	// RegisterLedFieldConnectEnumConnected Connect
	RegisterLedFieldConnectEnumConnected RegisterLedFieldConnectEnumType = false

	RegisterLedFieldConnectShift = 31
	RegisterLedFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterLedType) GetConnect() RegisterLedFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLedFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterLedType) SetConnect(value RegisterLedFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLedFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLedFieldConnectMask)
	}
}

// RegisterAType Pin select for A signal
type RegisterAType uint32

func (r *RegisterAType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAFieldPinShift = 0
	RegisterAFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterAType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAFieldPinMask) >> RegisterAFieldPinShift)
}

// SetPin Pin number
func (r *RegisterAType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAFieldPinMask)|(uint32(value)<<RegisterAFieldPinShift))
}

const (
	RegisterAFieldPortShift = 5
	RegisterAFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterAType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterAType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAFieldPortMask)
	}
}

type RegisterAFieldConnectEnumType bool

const (
	// RegisterAFieldConnectEnumDisconnected Disconnect
	RegisterAFieldConnectEnumDisconnected RegisterAFieldConnectEnumType = true

	// RegisterAFieldConnectEnumConnected Connect
	RegisterAFieldConnectEnumConnected RegisterAFieldConnectEnumType = false

	RegisterAFieldConnectShift = 31
	RegisterAFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterAType) GetConnect() RegisterAFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterAType) SetConnect(value RegisterAFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAFieldConnectMask)
	}
}

// RegisterBType Pin select for B signal
type RegisterBType uint32

func (r *RegisterBType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBFieldPinShift = 0
	RegisterBFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterBType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBFieldPinMask) >> RegisterBFieldPinShift)
}

// SetPin Pin number
func (r *RegisterBType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBFieldPinMask)|(uint32(value)<<RegisterBFieldPinShift))
}

const (
	RegisterBFieldPortShift = 5
	RegisterBFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterBType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterBType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBFieldPortMask)
	}
}

type RegisterBFieldConnectEnumType bool

const (
	// RegisterBFieldConnectEnumDisconnected Disconnect
	RegisterBFieldConnectEnumDisconnected RegisterBFieldConnectEnumType = true

	// RegisterBFieldConnectEnumConnected Connect
	RegisterBFieldConnectEnumConnected RegisterBFieldConnectEnumType = false

	RegisterBFieldConnectShift = 31
	RegisterBFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterBType) GetConnect() RegisterBFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterBType) SetConnect(value RegisterBFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBFieldConnectMask)
	}
}
