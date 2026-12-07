//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package saadc

import (
	"unsafe"
	"volatile"
)

var (
	Saadc = (*_saadc)(unsafe.Pointer(uintptr(0x40007000)))
)

type _saadc struct {
	Tasksstart           RegisterTasksstartType
	Taskssample          RegisterTaskssampleType
	Tasksstop            RegisterTasksstopType
	Taskscalibrateoffset RegisterTaskscalibrateoffsetType
	_                    [240]byte
	Eventsstarted        RegisterEventsstartedType
	Eventsend            RegisterEventsendType
	Eventsdone           RegisterEventsdoneType
	Eventsresultdone     RegisterEventsresultdoneType
	Eventscalibratedone  RegisterEventscalibratedoneType
	Eventsstopped        RegisterEventsstoppedType
	EventsCh             [8]_subEventsCh
	_                    [424]byte
	Inten                RegisterIntenType
	Intenset             RegisterIntensetType
	Intenclr             RegisterIntenclrType
	_                    [244]byte
	Status               RegisterStatusType
	_                    [252]byte
	Enable               RegisterEnableType
	_                    [12]byte
	Ch                   [8]_subCh
	_                    [96]byte
	Resolution           RegisterResolutionType
	Oversample           RegisterOversampleType
	Samplerate           RegisterSamplerateType
	_                    [48]byte
	Result               _subResult
}

type _subEventsCh struct {
	Limith RegisterLimithType
	Limitl RegisterLimitlType
}

type _subCh struct {
	Pselp  RegisterPselpType
	Pseln  RegisterPselnType
	Config RegisterConfigType
	Limit  RegisterLimitType
}

type _subResult struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterMaxcntType
	Amount RegisterAmountType
}

// RegisterTasksstartType Starts the SAADC and prepares the result buffer in RAM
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

// SetTasksstart Starts the SAADC and prepares the result buffer in RAM
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTaskssampleType Takes one SAADC sample
type RegisterTaskssampleType uint32

func (r *RegisterTaskssampleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskssampleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskssampleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskssampleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskssampleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskssampleFieldTasks_sampleEnumType bool

const (
	// RegisterTaskssampleFieldTaskssampleEnumTrigger Trigger task
	RegisterTaskssampleFieldTaskssampleEnumTrigger RegisterTaskssampleFieldTasks_sampleEnumType = true

	RegisterTaskssampleFieldTaskssampleShift = 0
	RegisterTaskssampleFieldTaskssampleMask  = 0x1
)

// SetTaskssample Takes one SAADC sample
func (r *RegisterTaskssampleType) SetTaskssample(value RegisterTaskssampleFieldTasks_sampleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskssampleFieldTaskssampleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskssampleFieldTaskssampleMask)
	}
}

// RegisterTasksstopType Stops the SAADC and terminates all on-going conversions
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

// SetTasksstop Stops the SAADC and terminates all on-going conversions
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTaskscalibrateoffsetType Starts offset auto-calibration
type RegisterTaskscalibrateoffsetType uint32

func (r *RegisterTaskscalibrateoffsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskscalibrateoffsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskscalibrateoffsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskscalibrateoffsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskscalibrateoffsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskscalibrateoffsetFieldTasks_calibrateoffsetEnumType bool

const (
	// RegisterTaskscalibrateoffsetFieldTaskscalibrateoffsetEnumTrigger Trigger task
	RegisterTaskscalibrateoffsetFieldTaskscalibrateoffsetEnumTrigger RegisterTaskscalibrateoffsetFieldTasks_calibrateoffsetEnumType = true

	RegisterTaskscalibrateoffsetFieldTaskscalibrateoffsetShift = 0
	RegisterTaskscalibrateoffsetFieldTaskscalibrateoffsetMask  = 0x1
)

// SetTaskscalibrateoffset Starts offset auto-calibration
func (r *RegisterTaskscalibrateoffsetType) SetTaskscalibrateoffset(value RegisterTaskscalibrateoffsetFieldTasks_calibrateoffsetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskscalibrateoffsetFieldTaskscalibrateoffsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskscalibrateoffsetFieldTaskscalibrateoffsetMask)
	}
}

// RegisterEventsstartedType The SAADC has started
type RegisterEventsstartedType uint32

func (r *RegisterEventsstartedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsstartedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsstartedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsstartedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsstartedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsstartedFieldEvents_startedEnumType bool

const (
	// RegisterEventsstartedFieldEventsstartedEnumNotgenerated Event not generated
	RegisterEventsstartedFieldEventsstartedEnumNotgenerated RegisterEventsstartedFieldEvents_startedEnumType = false

	// RegisterEventsstartedFieldEventsstartedEnumGenerated Event generated
	RegisterEventsstartedFieldEventsstartedEnumGenerated RegisterEventsstartedFieldEvents_startedEnumType = true

	RegisterEventsstartedFieldEventsstartedShift = 0
	RegisterEventsstartedFieldEventsstartedMask  = 0x1
)

// GetEventsstarted The SAADC has started
func (r *RegisterEventsstartedType) GetEventsstarted() RegisterEventsstartedFieldEvents_startedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstartedFieldEventsstartedMask) != 0
}

// SetEventsstarted The SAADC has started
func (r *RegisterEventsstartedType) SetEventsstarted(value RegisterEventsstartedFieldEvents_startedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstartedFieldEventsstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstartedFieldEventsstartedMask)
	}
}

// RegisterEventsendType The SAADC has filled up the result buffer
type RegisterEventsendType uint32

func (r *RegisterEventsendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendFieldEvents_endEnumType bool

const (
	// RegisterEventsendFieldEventsendEnumNotgenerated Event not generated
	RegisterEventsendFieldEventsendEnumNotgenerated RegisterEventsendFieldEvents_endEnumType = false

	// RegisterEventsendFieldEventsendEnumGenerated Event generated
	RegisterEventsendFieldEventsendEnumGenerated RegisterEventsendFieldEvents_endEnumType = true

	RegisterEventsendFieldEventsendShift = 0
	RegisterEventsendFieldEventsendMask  = 0x1
)

// GetEventsend The SAADC has filled up the result buffer
func (r *RegisterEventsendType) GetEventsend() RegisterEventsendFieldEvents_endEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendFieldEventsendMask) != 0
}

// SetEventsend The SAADC has filled up the result buffer
func (r *RegisterEventsendType) SetEventsend(value RegisterEventsendFieldEvents_endEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendFieldEventsendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendFieldEventsendMask)
	}
}

// RegisterEventsdoneType A conversion task has been completed. Depending on the configuration, multiple conversions might be needed for a result to be transferred to RAM.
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

// GetEventsdone A conversion task has been completed. Depending on the configuration, multiple conversions might be needed for a result to be transferred to RAM.
func (r *RegisterEventsdoneType) GetEventsdone() RegisterEventsdoneFieldEvents_doneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsdoneFieldEventsdoneMask) != 0
}

// SetEventsdone A conversion task has been completed. Depending on the configuration, multiple conversions might be needed for a result to be transferred to RAM.
func (r *RegisterEventsdoneType) SetEventsdone(value RegisterEventsdoneFieldEvents_doneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsdoneFieldEventsdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsdoneFieldEventsdoneMask)
	}
}

// RegisterEventsresultdoneType Result ready for transfer to RAM
type RegisterEventsresultdoneType uint32

func (r *RegisterEventsresultdoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsresultdoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsresultdoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsresultdoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsresultdoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsresultdoneFieldEvents_resultdoneEnumType bool

const (
	// RegisterEventsresultdoneFieldEventsresultdoneEnumNotgenerated Event not generated
	RegisterEventsresultdoneFieldEventsresultdoneEnumNotgenerated RegisterEventsresultdoneFieldEvents_resultdoneEnumType = false

	// RegisterEventsresultdoneFieldEventsresultdoneEnumGenerated Event generated
	RegisterEventsresultdoneFieldEventsresultdoneEnumGenerated RegisterEventsresultdoneFieldEvents_resultdoneEnumType = true

	RegisterEventsresultdoneFieldEventsresultdoneShift = 0
	RegisterEventsresultdoneFieldEventsresultdoneMask  = 0x1
)

// GetEventsresultdone Result ready for transfer to RAM
func (r *RegisterEventsresultdoneType) GetEventsresultdone() RegisterEventsresultdoneFieldEvents_resultdoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsresultdoneFieldEventsresultdoneMask) != 0
}

// SetEventsresultdone Result ready for transfer to RAM
func (r *RegisterEventsresultdoneType) SetEventsresultdone(value RegisterEventsresultdoneFieldEvents_resultdoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsresultdoneFieldEventsresultdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsresultdoneFieldEventsresultdoneMask)
	}
}

// RegisterEventscalibratedoneType Calibration is complete
type RegisterEventscalibratedoneType uint32

func (r *RegisterEventscalibratedoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventscalibratedoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventscalibratedoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventscalibratedoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventscalibratedoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventscalibratedoneFieldEvents_calibratedoneEnumType bool

const (
	// RegisterEventscalibratedoneFieldEventscalibratedoneEnumNotgenerated Event not generated
	RegisterEventscalibratedoneFieldEventscalibratedoneEnumNotgenerated RegisterEventscalibratedoneFieldEvents_calibratedoneEnumType = false

	// RegisterEventscalibratedoneFieldEventscalibratedoneEnumGenerated Event generated
	RegisterEventscalibratedoneFieldEventscalibratedoneEnumGenerated RegisterEventscalibratedoneFieldEvents_calibratedoneEnumType = true

	RegisterEventscalibratedoneFieldEventscalibratedoneShift = 0
	RegisterEventscalibratedoneFieldEventscalibratedoneMask  = 0x1
)

// GetEventscalibratedone Calibration is complete
func (r *RegisterEventscalibratedoneType) GetEventscalibratedone() RegisterEventscalibratedoneFieldEvents_calibratedoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventscalibratedoneFieldEventscalibratedoneMask) != 0
}

// SetEventscalibratedone Calibration is complete
func (r *RegisterEventscalibratedoneType) SetEventscalibratedone(value RegisterEventscalibratedoneFieldEvents_calibratedoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventscalibratedoneFieldEventscalibratedoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventscalibratedoneFieldEventscalibratedoneMask)
	}
}

// RegisterEventsstoppedType The SAADC has stopped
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

// GetEventsstopped The SAADC has stopped
func (r *RegisterEventsstoppedType) GetEventsstopped() RegisterEventsstoppedFieldEvents_stoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstoppedFieldEventsstoppedMask) != 0
}

// SetEventsstopped The SAADC has stopped
func (r *RegisterEventsstoppedType) SetEventsstopped(value RegisterEventsstoppedFieldEvents_stoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstoppedFieldEventsstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstoppedFieldEventsstoppedMask)
	}
}

// RegisterIntenType Enable or disable interrupt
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

type RegisterIntenFieldStartedEnumType bool

const (
	// RegisterIntenFieldStartedEnumDisabled Disable
	RegisterIntenFieldStartedEnumDisabled RegisterIntenFieldStartedEnumType = false

	// RegisterIntenFieldStartedEnumEnabled Enable
	RegisterIntenFieldStartedEnumEnabled RegisterIntenFieldStartedEnumType = true

	RegisterIntenFieldStartedShift = 0
	RegisterIntenFieldStartedMask  = 0x1
)

// GetStarted Enable or disable interrupt for event STARTED
func (r *RegisterIntenType) GetStarted() RegisterIntenFieldStartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldStartedMask) != 0
}

// SetStarted Enable or disable interrupt for event STARTED
func (r *RegisterIntenType) SetStarted(value RegisterIntenFieldStartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldStartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldStartedMask)
	}
}

type RegisterIntenFieldEndEnumType bool

const (
	// RegisterIntenFieldEndEnumDisabled Disable
	RegisterIntenFieldEndEnumDisabled RegisterIntenFieldEndEnumType = false

	// RegisterIntenFieldEndEnumEnabled Enable
	RegisterIntenFieldEndEnumEnabled RegisterIntenFieldEndEnumType = true

	RegisterIntenFieldEndShift = 1
	RegisterIntenFieldEndMask  = 0x2
)

// GetEnd Enable or disable interrupt for event END
func (r *RegisterIntenType) GetEnd() RegisterIntenFieldEndEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndMask) != 0
}

// SetEnd Enable or disable interrupt for event END
func (r *RegisterIntenType) SetEnd(value RegisterIntenFieldEndEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndMask)
	}
}

type RegisterIntenFieldDoneEnumType bool

const (
	// RegisterIntenFieldDoneEnumDisabled Disable
	RegisterIntenFieldDoneEnumDisabled RegisterIntenFieldDoneEnumType = false

	// RegisterIntenFieldDoneEnumEnabled Enable
	RegisterIntenFieldDoneEnumEnabled RegisterIntenFieldDoneEnumType = true

	RegisterIntenFieldDoneShift = 2
	RegisterIntenFieldDoneMask  = 0x4
)

// GetDone Enable or disable interrupt for event DONE
func (r *RegisterIntenType) GetDone() RegisterIntenFieldDoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldDoneMask) != 0
}

// SetDone Enable or disable interrupt for event DONE
func (r *RegisterIntenType) SetDone(value RegisterIntenFieldDoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldDoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldDoneMask)
	}
}

type RegisterIntenFieldResultdoneEnumType bool

const (
	// RegisterIntenFieldResultdoneEnumDisabled Disable
	RegisterIntenFieldResultdoneEnumDisabled RegisterIntenFieldResultdoneEnumType = false

	// RegisterIntenFieldResultdoneEnumEnabled Enable
	RegisterIntenFieldResultdoneEnumEnabled RegisterIntenFieldResultdoneEnumType = true

	RegisterIntenFieldResultdoneShift = 3
	RegisterIntenFieldResultdoneMask  = 0x8
)

// GetResultdone Enable or disable interrupt for event RESULTDONE
func (r *RegisterIntenType) GetResultdone() RegisterIntenFieldResultdoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldResultdoneMask) != 0
}

// SetResultdone Enable or disable interrupt for event RESULTDONE
func (r *RegisterIntenType) SetResultdone(value RegisterIntenFieldResultdoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldResultdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldResultdoneMask)
	}
}

type RegisterIntenFieldCalibratedoneEnumType bool

const (
	// RegisterIntenFieldCalibratedoneEnumDisabled Disable
	RegisterIntenFieldCalibratedoneEnumDisabled RegisterIntenFieldCalibratedoneEnumType = false

	// RegisterIntenFieldCalibratedoneEnumEnabled Enable
	RegisterIntenFieldCalibratedoneEnumEnabled RegisterIntenFieldCalibratedoneEnumType = true

	RegisterIntenFieldCalibratedoneShift = 4
	RegisterIntenFieldCalibratedoneMask  = 0x10
)

// GetCalibratedone Enable or disable interrupt for event CALIBRATEDONE
func (r *RegisterIntenType) GetCalibratedone() RegisterIntenFieldCalibratedoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCalibratedoneMask) != 0
}

// SetCalibratedone Enable or disable interrupt for event CALIBRATEDONE
func (r *RegisterIntenType) SetCalibratedone(value RegisterIntenFieldCalibratedoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCalibratedoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCalibratedoneMask)
	}
}

type RegisterIntenFieldStoppedEnumType bool

const (
	// RegisterIntenFieldStoppedEnumDisabled Disable
	RegisterIntenFieldStoppedEnumDisabled RegisterIntenFieldStoppedEnumType = false

	// RegisterIntenFieldStoppedEnumEnabled Enable
	RegisterIntenFieldStoppedEnumEnabled RegisterIntenFieldStoppedEnumType = true

	RegisterIntenFieldStoppedShift = 5
	RegisterIntenFieldStoppedMask  = 0x20
)

// GetStopped Enable or disable interrupt for event STOPPED
func (r *RegisterIntenType) GetStopped() RegisterIntenFieldStoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldStoppedMask) != 0
}

// SetStopped Enable or disable interrupt for event STOPPED
func (r *RegisterIntenType) SetStopped(value RegisterIntenFieldStoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldStoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldStoppedMask)
	}
}

type RegisterIntenFieldCh0limithEnumType bool

const (
	// RegisterIntenFieldCh0limithEnumDisabled Disable
	RegisterIntenFieldCh0limithEnumDisabled RegisterIntenFieldCh0limithEnumType = false

	// RegisterIntenFieldCh0limithEnumEnabled Enable
	RegisterIntenFieldCh0limithEnumEnabled RegisterIntenFieldCh0limithEnumType = true

	RegisterIntenFieldCh0limithShift = 6
	RegisterIntenFieldCh0limithMask  = 0x40
)

// GetCh0limith Enable or disable interrupt for event CH0LIMITH
func (r *RegisterIntenType) GetCh0limith() RegisterIntenFieldCh0limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh0limithMask) != 0
}

// SetCh0limith Enable or disable interrupt for event CH0LIMITH
func (r *RegisterIntenType) SetCh0limith(value RegisterIntenFieldCh0limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh0limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh0limithMask)
	}
}

type RegisterIntenFieldCh0limitlEnumType bool

const (
	// RegisterIntenFieldCh0limitlEnumDisabled Disable
	RegisterIntenFieldCh0limitlEnumDisabled RegisterIntenFieldCh0limitlEnumType = false

	// RegisterIntenFieldCh0limitlEnumEnabled Enable
	RegisterIntenFieldCh0limitlEnumEnabled RegisterIntenFieldCh0limitlEnumType = true

	RegisterIntenFieldCh0limitlShift = 7
	RegisterIntenFieldCh0limitlMask  = 0x80
)

// GetCh0limitl Enable or disable interrupt for event CH0LIMITL
func (r *RegisterIntenType) GetCh0limitl() RegisterIntenFieldCh0limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh0limitlMask) != 0
}

// SetCh0limitl Enable or disable interrupt for event CH0LIMITL
func (r *RegisterIntenType) SetCh0limitl(value RegisterIntenFieldCh0limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh0limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh0limitlMask)
	}
}

type RegisterIntenFieldCh1limithEnumType bool

const (
	// RegisterIntenFieldCh1limithEnumDisabled Disable
	RegisterIntenFieldCh1limithEnumDisabled RegisterIntenFieldCh1limithEnumType = false

	// RegisterIntenFieldCh1limithEnumEnabled Enable
	RegisterIntenFieldCh1limithEnumEnabled RegisterIntenFieldCh1limithEnumType = true

	RegisterIntenFieldCh1limithShift = 8
	RegisterIntenFieldCh1limithMask  = 0x100
)

// GetCh1limith Enable or disable interrupt for event CH1LIMITH
func (r *RegisterIntenType) GetCh1limith() RegisterIntenFieldCh1limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh1limithMask) != 0
}

// SetCh1limith Enable or disable interrupt for event CH1LIMITH
func (r *RegisterIntenType) SetCh1limith(value RegisterIntenFieldCh1limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh1limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh1limithMask)
	}
}

type RegisterIntenFieldCh1limitlEnumType bool

const (
	// RegisterIntenFieldCh1limitlEnumDisabled Disable
	RegisterIntenFieldCh1limitlEnumDisabled RegisterIntenFieldCh1limitlEnumType = false

	// RegisterIntenFieldCh1limitlEnumEnabled Enable
	RegisterIntenFieldCh1limitlEnumEnabled RegisterIntenFieldCh1limitlEnumType = true

	RegisterIntenFieldCh1limitlShift = 9
	RegisterIntenFieldCh1limitlMask  = 0x200
)

// GetCh1limitl Enable or disable interrupt for event CH1LIMITL
func (r *RegisterIntenType) GetCh1limitl() RegisterIntenFieldCh1limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh1limitlMask) != 0
}

// SetCh1limitl Enable or disable interrupt for event CH1LIMITL
func (r *RegisterIntenType) SetCh1limitl(value RegisterIntenFieldCh1limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh1limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh1limitlMask)
	}
}

type RegisterIntenFieldCh2limithEnumType bool

const (
	// RegisterIntenFieldCh2limithEnumDisabled Disable
	RegisterIntenFieldCh2limithEnumDisabled RegisterIntenFieldCh2limithEnumType = false

	// RegisterIntenFieldCh2limithEnumEnabled Enable
	RegisterIntenFieldCh2limithEnumEnabled RegisterIntenFieldCh2limithEnumType = true

	RegisterIntenFieldCh2limithShift = 10
	RegisterIntenFieldCh2limithMask  = 0x400
)

// GetCh2limith Enable or disable interrupt for event CH2LIMITH
func (r *RegisterIntenType) GetCh2limith() RegisterIntenFieldCh2limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh2limithMask) != 0
}

// SetCh2limith Enable or disable interrupt for event CH2LIMITH
func (r *RegisterIntenType) SetCh2limith(value RegisterIntenFieldCh2limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh2limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh2limithMask)
	}
}

type RegisterIntenFieldCh2limitlEnumType bool

const (
	// RegisterIntenFieldCh2limitlEnumDisabled Disable
	RegisterIntenFieldCh2limitlEnumDisabled RegisterIntenFieldCh2limitlEnumType = false

	// RegisterIntenFieldCh2limitlEnumEnabled Enable
	RegisterIntenFieldCh2limitlEnumEnabled RegisterIntenFieldCh2limitlEnumType = true

	RegisterIntenFieldCh2limitlShift = 11
	RegisterIntenFieldCh2limitlMask  = 0x800
)

// GetCh2limitl Enable or disable interrupt for event CH2LIMITL
func (r *RegisterIntenType) GetCh2limitl() RegisterIntenFieldCh2limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh2limitlMask) != 0
}

// SetCh2limitl Enable or disable interrupt for event CH2LIMITL
func (r *RegisterIntenType) SetCh2limitl(value RegisterIntenFieldCh2limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh2limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh2limitlMask)
	}
}

type RegisterIntenFieldCh3limithEnumType bool

const (
	// RegisterIntenFieldCh3limithEnumDisabled Disable
	RegisterIntenFieldCh3limithEnumDisabled RegisterIntenFieldCh3limithEnumType = false

	// RegisterIntenFieldCh3limithEnumEnabled Enable
	RegisterIntenFieldCh3limithEnumEnabled RegisterIntenFieldCh3limithEnumType = true

	RegisterIntenFieldCh3limithShift = 12
	RegisterIntenFieldCh3limithMask  = 0x1000
)

// GetCh3limith Enable or disable interrupt for event CH3LIMITH
func (r *RegisterIntenType) GetCh3limith() RegisterIntenFieldCh3limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh3limithMask) != 0
}

// SetCh3limith Enable or disable interrupt for event CH3LIMITH
func (r *RegisterIntenType) SetCh3limith(value RegisterIntenFieldCh3limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh3limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh3limithMask)
	}
}

type RegisterIntenFieldCh3limitlEnumType bool

const (
	// RegisterIntenFieldCh3limitlEnumDisabled Disable
	RegisterIntenFieldCh3limitlEnumDisabled RegisterIntenFieldCh3limitlEnumType = false

	// RegisterIntenFieldCh3limitlEnumEnabled Enable
	RegisterIntenFieldCh3limitlEnumEnabled RegisterIntenFieldCh3limitlEnumType = true

	RegisterIntenFieldCh3limitlShift = 13
	RegisterIntenFieldCh3limitlMask  = 0x2000
)

// GetCh3limitl Enable or disable interrupt for event CH3LIMITL
func (r *RegisterIntenType) GetCh3limitl() RegisterIntenFieldCh3limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh3limitlMask) != 0
}

// SetCh3limitl Enable or disable interrupt for event CH3LIMITL
func (r *RegisterIntenType) SetCh3limitl(value RegisterIntenFieldCh3limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh3limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh3limitlMask)
	}
}

type RegisterIntenFieldCh4limithEnumType bool

const (
	// RegisterIntenFieldCh4limithEnumDisabled Disable
	RegisterIntenFieldCh4limithEnumDisabled RegisterIntenFieldCh4limithEnumType = false

	// RegisterIntenFieldCh4limithEnumEnabled Enable
	RegisterIntenFieldCh4limithEnumEnabled RegisterIntenFieldCh4limithEnumType = true

	RegisterIntenFieldCh4limithShift = 14
	RegisterIntenFieldCh4limithMask  = 0x4000
)

// GetCh4limith Enable or disable interrupt for event CH4LIMITH
func (r *RegisterIntenType) GetCh4limith() RegisterIntenFieldCh4limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh4limithMask) != 0
}

// SetCh4limith Enable or disable interrupt for event CH4LIMITH
func (r *RegisterIntenType) SetCh4limith(value RegisterIntenFieldCh4limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh4limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh4limithMask)
	}
}

type RegisterIntenFieldCh4limitlEnumType bool

const (
	// RegisterIntenFieldCh4limitlEnumDisabled Disable
	RegisterIntenFieldCh4limitlEnumDisabled RegisterIntenFieldCh4limitlEnumType = false

	// RegisterIntenFieldCh4limitlEnumEnabled Enable
	RegisterIntenFieldCh4limitlEnumEnabled RegisterIntenFieldCh4limitlEnumType = true

	RegisterIntenFieldCh4limitlShift = 15
	RegisterIntenFieldCh4limitlMask  = 0x8000
)

// GetCh4limitl Enable or disable interrupt for event CH4LIMITL
func (r *RegisterIntenType) GetCh4limitl() RegisterIntenFieldCh4limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh4limitlMask) != 0
}

// SetCh4limitl Enable or disable interrupt for event CH4LIMITL
func (r *RegisterIntenType) SetCh4limitl(value RegisterIntenFieldCh4limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh4limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh4limitlMask)
	}
}

type RegisterIntenFieldCh5limithEnumType bool

const (
	// RegisterIntenFieldCh5limithEnumDisabled Disable
	RegisterIntenFieldCh5limithEnumDisabled RegisterIntenFieldCh5limithEnumType = false

	// RegisterIntenFieldCh5limithEnumEnabled Enable
	RegisterIntenFieldCh5limithEnumEnabled RegisterIntenFieldCh5limithEnumType = true

	RegisterIntenFieldCh5limithShift = 16
	RegisterIntenFieldCh5limithMask  = 0x10000
)

// GetCh5limith Enable or disable interrupt for event CH5LIMITH
func (r *RegisterIntenType) GetCh5limith() RegisterIntenFieldCh5limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh5limithMask) != 0
}

// SetCh5limith Enable or disable interrupt for event CH5LIMITH
func (r *RegisterIntenType) SetCh5limith(value RegisterIntenFieldCh5limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh5limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh5limithMask)
	}
}

type RegisterIntenFieldCh5limitlEnumType bool

const (
	// RegisterIntenFieldCh5limitlEnumDisabled Disable
	RegisterIntenFieldCh5limitlEnumDisabled RegisterIntenFieldCh5limitlEnumType = false

	// RegisterIntenFieldCh5limitlEnumEnabled Enable
	RegisterIntenFieldCh5limitlEnumEnabled RegisterIntenFieldCh5limitlEnumType = true

	RegisterIntenFieldCh5limitlShift = 17
	RegisterIntenFieldCh5limitlMask  = 0x20000
)

// GetCh5limitl Enable or disable interrupt for event CH5LIMITL
func (r *RegisterIntenType) GetCh5limitl() RegisterIntenFieldCh5limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh5limitlMask) != 0
}

// SetCh5limitl Enable or disable interrupt for event CH5LIMITL
func (r *RegisterIntenType) SetCh5limitl(value RegisterIntenFieldCh5limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh5limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh5limitlMask)
	}
}

type RegisterIntenFieldCh6limithEnumType bool

const (
	// RegisterIntenFieldCh6limithEnumDisabled Disable
	RegisterIntenFieldCh6limithEnumDisabled RegisterIntenFieldCh6limithEnumType = false

	// RegisterIntenFieldCh6limithEnumEnabled Enable
	RegisterIntenFieldCh6limithEnumEnabled RegisterIntenFieldCh6limithEnumType = true

	RegisterIntenFieldCh6limithShift = 18
	RegisterIntenFieldCh6limithMask  = 0x40000
)

// GetCh6limith Enable or disable interrupt for event CH6LIMITH
func (r *RegisterIntenType) GetCh6limith() RegisterIntenFieldCh6limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh6limithMask) != 0
}

// SetCh6limith Enable or disable interrupt for event CH6LIMITH
func (r *RegisterIntenType) SetCh6limith(value RegisterIntenFieldCh6limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh6limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh6limithMask)
	}
}

type RegisterIntenFieldCh6limitlEnumType bool

const (
	// RegisterIntenFieldCh6limitlEnumDisabled Disable
	RegisterIntenFieldCh6limitlEnumDisabled RegisterIntenFieldCh6limitlEnumType = false

	// RegisterIntenFieldCh6limitlEnumEnabled Enable
	RegisterIntenFieldCh6limitlEnumEnabled RegisterIntenFieldCh6limitlEnumType = true

	RegisterIntenFieldCh6limitlShift = 19
	RegisterIntenFieldCh6limitlMask  = 0x80000
)

// GetCh6limitl Enable or disable interrupt for event CH6LIMITL
func (r *RegisterIntenType) GetCh6limitl() RegisterIntenFieldCh6limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh6limitlMask) != 0
}

// SetCh6limitl Enable or disable interrupt for event CH6LIMITL
func (r *RegisterIntenType) SetCh6limitl(value RegisterIntenFieldCh6limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh6limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh6limitlMask)
	}
}

type RegisterIntenFieldCh7limithEnumType bool

const (
	// RegisterIntenFieldCh7limithEnumDisabled Disable
	RegisterIntenFieldCh7limithEnumDisabled RegisterIntenFieldCh7limithEnumType = false

	// RegisterIntenFieldCh7limithEnumEnabled Enable
	RegisterIntenFieldCh7limithEnumEnabled RegisterIntenFieldCh7limithEnumType = true

	RegisterIntenFieldCh7limithShift = 20
	RegisterIntenFieldCh7limithMask  = 0x100000
)

// GetCh7limith Enable or disable interrupt for event CH7LIMITH
func (r *RegisterIntenType) GetCh7limith() RegisterIntenFieldCh7limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh7limithMask) != 0
}

// SetCh7limith Enable or disable interrupt for event CH7LIMITH
func (r *RegisterIntenType) SetCh7limith(value RegisterIntenFieldCh7limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh7limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh7limithMask)
	}
}

type RegisterIntenFieldCh7limitlEnumType bool

const (
	// RegisterIntenFieldCh7limitlEnumDisabled Disable
	RegisterIntenFieldCh7limitlEnumDisabled RegisterIntenFieldCh7limitlEnumType = false

	// RegisterIntenFieldCh7limitlEnumEnabled Enable
	RegisterIntenFieldCh7limitlEnumEnabled RegisterIntenFieldCh7limitlEnumType = true

	RegisterIntenFieldCh7limitlShift = 21
	RegisterIntenFieldCh7limitlMask  = 0x200000
)

// GetCh7limitl Enable or disable interrupt for event CH7LIMITL
func (r *RegisterIntenType) GetCh7limitl() RegisterIntenFieldCh7limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCh7limitlMask) != 0
}

// SetCh7limitl Enable or disable interrupt for event CH7LIMITL
func (r *RegisterIntenType) SetCh7limitl(value RegisterIntenFieldCh7limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCh7limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCh7limitlMask)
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

type RegisterIntensetFieldStartedEnumType bool

const (
	// RegisterIntensetFieldStartedEnumDisabled Read: Disabled
	RegisterIntensetFieldStartedEnumDisabled RegisterIntensetFieldStartedEnumType = false

	// RegisterIntensetFieldStartedEnumEnabled Read: Enabled
	RegisterIntensetFieldStartedEnumEnabled RegisterIntensetFieldStartedEnumType = true

	// RegisterIntensetFieldStartedEnumSet Enable
	RegisterIntensetFieldStartedEnumSet RegisterIntensetFieldStartedEnumType = true

	RegisterIntensetFieldStartedShift = 0
	RegisterIntensetFieldStartedMask  = 0x1
)

// GetStarted Write '1' to enable interrupt for event STARTED
func (r *RegisterIntensetType) GetStarted() RegisterIntensetFieldStartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldStartedMask) != 0
}

// SetStarted Write '1' to enable interrupt for event STARTED
func (r *RegisterIntensetType) SetStarted(value RegisterIntensetFieldStartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldStartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldStartedMask)
	}
}

type RegisterIntensetFieldEndEnumType bool

const (
	// RegisterIntensetFieldEndEnumDisabled Read: Disabled
	RegisterIntensetFieldEndEnumDisabled RegisterIntensetFieldEndEnumType = false

	// RegisterIntensetFieldEndEnumEnabled Read: Enabled
	RegisterIntensetFieldEndEnumEnabled RegisterIntensetFieldEndEnumType = true

	// RegisterIntensetFieldEndEnumSet Enable
	RegisterIntensetFieldEndEnumSet RegisterIntensetFieldEndEnumType = true

	RegisterIntensetFieldEndShift = 1
	RegisterIntensetFieldEndMask  = 0x2
)

// GetEnd Write '1' to enable interrupt for event END
func (r *RegisterIntensetType) GetEnd() RegisterIntensetFieldEndEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndMask) != 0
}

// SetEnd Write '1' to enable interrupt for event END
func (r *RegisterIntensetType) SetEnd(value RegisterIntensetFieldEndEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndMask)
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

	RegisterIntensetFieldDoneShift = 2
	RegisterIntensetFieldDoneMask  = 0x4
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

type RegisterIntensetFieldResultdoneEnumType bool

const (
	// RegisterIntensetFieldResultdoneEnumDisabled Read: Disabled
	RegisterIntensetFieldResultdoneEnumDisabled RegisterIntensetFieldResultdoneEnumType = false

	// RegisterIntensetFieldResultdoneEnumEnabled Read: Enabled
	RegisterIntensetFieldResultdoneEnumEnabled RegisterIntensetFieldResultdoneEnumType = true

	// RegisterIntensetFieldResultdoneEnumSet Enable
	RegisterIntensetFieldResultdoneEnumSet RegisterIntensetFieldResultdoneEnumType = true

	RegisterIntensetFieldResultdoneShift = 3
	RegisterIntensetFieldResultdoneMask  = 0x8
)

// GetResultdone Write '1' to enable interrupt for event RESULTDONE
func (r *RegisterIntensetType) GetResultdone() RegisterIntensetFieldResultdoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldResultdoneMask) != 0
}

// SetResultdone Write '1' to enable interrupt for event RESULTDONE
func (r *RegisterIntensetType) SetResultdone(value RegisterIntensetFieldResultdoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldResultdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldResultdoneMask)
	}
}

type RegisterIntensetFieldCalibratedoneEnumType bool

const (
	// RegisterIntensetFieldCalibratedoneEnumDisabled Read: Disabled
	RegisterIntensetFieldCalibratedoneEnumDisabled RegisterIntensetFieldCalibratedoneEnumType = false

	// RegisterIntensetFieldCalibratedoneEnumEnabled Read: Enabled
	RegisterIntensetFieldCalibratedoneEnumEnabled RegisterIntensetFieldCalibratedoneEnumType = true

	// RegisterIntensetFieldCalibratedoneEnumSet Enable
	RegisterIntensetFieldCalibratedoneEnumSet RegisterIntensetFieldCalibratedoneEnumType = true

	RegisterIntensetFieldCalibratedoneShift = 4
	RegisterIntensetFieldCalibratedoneMask  = 0x10
)

// GetCalibratedone Write '1' to enable interrupt for event CALIBRATEDONE
func (r *RegisterIntensetType) GetCalibratedone() RegisterIntensetFieldCalibratedoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCalibratedoneMask) != 0
}

// SetCalibratedone Write '1' to enable interrupt for event CALIBRATEDONE
func (r *RegisterIntensetType) SetCalibratedone(value RegisterIntensetFieldCalibratedoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCalibratedoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCalibratedoneMask)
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

	RegisterIntensetFieldStoppedShift = 5
	RegisterIntensetFieldStoppedMask  = 0x20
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

type RegisterIntensetFieldCh0limithEnumType bool

const (
	// RegisterIntensetFieldCh0limithEnumDisabled Read: Disabled
	RegisterIntensetFieldCh0limithEnumDisabled RegisterIntensetFieldCh0limithEnumType = false

	// RegisterIntensetFieldCh0limithEnumEnabled Read: Enabled
	RegisterIntensetFieldCh0limithEnumEnabled RegisterIntensetFieldCh0limithEnumType = true

	// RegisterIntensetFieldCh0limithEnumSet Enable
	RegisterIntensetFieldCh0limithEnumSet RegisterIntensetFieldCh0limithEnumType = true

	RegisterIntensetFieldCh0limithShift = 6
	RegisterIntensetFieldCh0limithMask  = 0x40
)

// GetCh0limith Write '1' to enable interrupt for event CH0LIMITH
func (r *RegisterIntensetType) GetCh0limith() RegisterIntensetFieldCh0limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh0limithMask) != 0
}

// SetCh0limith Write '1' to enable interrupt for event CH0LIMITH
func (r *RegisterIntensetType) SetCh0limith(value RegisterIntensetFieldCh0limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh0limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh0limithMask)
	}
}

type RegisterIntensetFieldCh0limitlEnumType bool

const (
	// RegisterIntensetFieldCh0limitlEnumDisabled Read: Disabled
	RegisterIntensetFieldCh0limitlEnumDisabled RegisterIntensetFieldCh0limitlEnumType = false

	// RegisterIntensetFieldCh0limitlEnumEnabled Read: Enabled
	RegisterIntensetFieldCh0limitlEnumEnabled RegisterIntensetFieldCh0limitlEnumType = true

	// RegisterIntensetFieldCh0limitlEnumSet Enable
	RegisterIntensetFieldCh0limitlEnumSet RegisterIntensetFieldCh0limitlEnumType = true

	RegisterIntensetFieldCh0limitlShift = 7
	RegisterIntensetFieldCh0limitlMask  = 0x80
)

// GetCh0limitl Write '1' to enable interrupt for event CH0LIMITL
func (r *RegisterIntensetType) GetCh0limitl() RegisterIntensetFieldCh0limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh0limitlMask) != 0
}

// SetCh0limitl Write '1' to enable interrupt for event CH0LIMITL
func (r *RegisterIntensetType) SetCh0limitl(value RegisterIntensetFieldCh0limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh0limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh0limitlMask)
	}
}

type RegisterIntensetFieldCh1limithEnumType bool

const (
	// RegisterIntensetFieldCh1limithEnumDisabled Read: Disabled
	RegisterIntensetFieldCh1limithEnumDisabled RegisterIntensetFieldCh1limithEnumType = false

	// RegisterIntensetFieldCh1limithEnumEnabled Read: Enabled
	RegisterIntensetFieldCh1limithEnumEnabled RegisterIntensetFieldCh1limithEnumType = true

	// RegisterIntensetFieldCh1limithEnumSet Enable
	RegisterIntensetFieldCh1limithEnumSet RegisterIntensetFieldCh1limithEnumType = true

	RegisterIntensetFieldCh1limithShift = 8
	RegisterIntensetFieldCh1limithMask  = 0x100
)

// GetCh1limith Write '1' to enable interrupt for event CH1LIMITH
func (r *RegisterIntensetType) GetCh1limith() RegisterIntensetFieldCh1limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh1limithMask) != 0
}

// SetCh1limith Write '1' to enable interrupt for event CH1LIMITH
func (r *RegisterIntensetType) SetCh1limith(value RegisterIntensetFieldCh1limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh1limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh1limithMask)
	}
}

type RegisterIntensetFieldCh1limitlEnumType bool

const (
	// RegisterIntensetFieldCh1limitlEnumDisabled Read: Disabled
	RegisterIntensetFieldCh1limitlEnumDisabled RegisterIntensetFieldCh1limitlEnumType = false

	// RegisterIntensetFieldCh1limitlEnumEnabled Read: Enabled
	RegisterIntensetFieldCh1limitlEnumEnabled RegisterIntensetFieldCh1limitlEnumType = true

	// RegisterIntensetFieldCh1limitlEnumSet Enable
	RegisterIntensetFieldCh1limitlEnumSet RegisterIntensetFieldCh1limitlEnumType = true

	RegisterIntensetFieldCh1limitlShift = 9
	RegisterIntensetFieldCh1limitlMask  = 0x200
)

// GetCh1limitl Write '1' to enable interrupt for event CH1LIMITL
func (r *RegisterIntensetType) GetCh1limitl() RegisterIntensetFieldCh1limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh1limitlMask) != 0
}

// SetCh1limitl Write '1' to enable interrupt for event CH1LIMITL
func (r *RegisterIntensetType) SetCh1limitl(value RegisterIntensetFieldCh1limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh1limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh1limitlMask)
	}
}

type RegisterIntensetFieldCh2limithEnumType bool

const (
	// RegisterIntensetFieldCh2limithEnumDisabled Read: Disabled
	RegisterIntensetFieldCh2limithEnumDisabled RegisterIntensetFieldCh2limithEnumType = false

	// RegisterIntensetFieldCh2limithEnumEnabled Read: Enabled
	RegisterIntensetFieldCh2limithEnumEnabled RegisterIntensetFieldCh2limithEnumType = true

	// RegisterIntensetFieldCh2limithEnumSet Enable
	RegisterIntensetFieldCh2limithEnumSet RegisterIntensetFieldCh2limithEnumType = true

	RegisterIntensetFieldCh2limithShift = 10
	RegisterIntensetFieldCh2limithMask  = 0x400
)

// GetCh2limith Write '1' to enable interrupt for event CH2LIMITH
func (r *RegisterIntensetType) GetCh2limith() RegisterIntensetFieldCh2limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh2limithMask) != 0
}

// SetCh2limith Write '1' to enable interrupt for event CH2LIMITH
func (r *RegisterIntensetType) SetCh2limith(value RegisterIntensetFieldCh2limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh2limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh2limithMask)
	}
}

type RegisterIntensetFieldCh2limitlEnumType bool

const (
	// RegisterIntensetFieldCh2limitlEnumDisabled Read: Disabled
	RegisterIntensetFieldCh2limitlEnumDisabled RegisterIntensetFieldCh2limitlEnumType = false

	// RegisterIntensetFieldCh2limitlEnumEnabled Read: Enabled
	RegisterIntensetFieldCh2limitlEnumEnabled RegisterIntensetFieldCh2limitlEnumType = true

	// RegisterIntensetFieldCh2limitlEnumSet Enable
	RegisterIntensetFieldCh2limitlEnumSet RegisterIntensetFieldCh2limitlEnumType = true

	RegisterIntensetFieldCh2limitlShift = 11
	RegisterIntensetFieldCh2limitlMask  = 0x800
)

// GetCh2limitl Write '1' to enable interrupt for event CH2LIMITL
func (r *RegisterIntensetType) GetCh2limitl() RegisterIntensetFieldCh2limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh2limitlMask) != 0
}

// SetCh2limitl Write '1' to enable interrupt for event CH2LIMITL
func (r *RegisterIntensetType) SetCh2limitl(value RegisterIntensetFieldCh2limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh2limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh2limitlMask)
	}
}

type RegisterIntensetFieldCh3limithEnumType bool

const (
	// RegisterIntensetFieldCh3limithEnumDisabled Read: Disabled
	RegisterIntensetFieldCh3limithEnumDisabled RegisterIntensetFieldCh3limithEnumType = false

	// RegisterIntensetFieldCh3limithEnumEnabled Read: Enabled
	RegisterIntensetFieldCh3limithEnumEnabled RegisterIntensetFieldCh3limithEnumType = true

	// RegisterIntensetFieldCh3limithEnumSet Enable
	RegisterIntensetFieldCh3limithEnumSet RegisterIntensetFieldCh3limithEnumType = true

	RegisterIntensetFieldCh3limithShift = 12
	RegisterIntensetFieldCh3limithMask  = 0x1000
)

// GetCh3limith Write '1' to enable interrupt for event CH3LIMITH
func (r *RegisterIntensetType) GetCh3limith() RegisterIntensetFieldCh3limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh3limithMask) != 0
}

// SetCh3limith Write '1' to enable interrupt for event CH3LIMITH
func (r *RegisterIntensetType) SetCh3limith(value RegisterIntensetFieldCh3limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh3limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh3limithMask)
	}
}

type RegisterIntensetFieldCh3limitlEnumType bool

const (
	// RegisterIntensetFieldCh3limitlEnumDisabled Read: Disabled
	RegisterIntensetFieldCh3limitlEnumDisabled RegisterIntensetFieldCh3limitlEnumType = false

	// RegisterIntensetFieldCh3limitlEnumEnabled Read: Enabled
	RegisterIntensetFieldCh3limitlEnumEnabled RegisterIntensetFieldCh3limitlEnumType = true

	// RegisterIntensetFieldCh3limitlEnumSet Enable
	RegisterIntensetFieldCh3limitlEnumSet RegisterIntensetFieldCh3limitlEnumType = true

	RegisterIntensetFieldCh3limitlShift = 13
	RegisterIntensetFieldCh3limitlMask  = 0x2000
)

// GetCh3limitl Write '1' to enable interrupt for event CH3LIMITL
func (r *RegisterIntensetType) GetCh3limitl() RegisterIntensetFieldCh3limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh3limitlMask) != 0
}

// SetCh3limitl Write '1' to enable interrupt for event CH3LIMITL
func (r *RegisterIntensetType) SetCh3limitl(value RegisterIntensetFieldCh3limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh3limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh3limitlMask)
	}
}

type RegisterIntensetFieldCh4limithEnumType bool

const (
	// RegisterIntensetFieldCh4limithEnumDisabled Read: Disabled
	RegisterIntensetFieldCh4limithEnumDisabled RegisterIntensetFieldCh4limithEnumType = false

	// RegisterIntensetFieldCh4limithEnumEnabled Read: Enabled
	RegisterIntensetFieldCh4limithEnumEnabled RegisterIntensetFieldCh4limithEnumType = true

	// RegisterIntensetFieldCh4limithEnumSet Enable
	RegisterIntensetFieldCh4limithEnumSet RegisterIntensetFieldCh4limithEnumType = true

	RegisterIntensetFieldCh4limithShift = 14
	RegisterIntensetFieldCh4limithMask  = 0x4000
)

// GetCh4limith Write '1' to enable interrupt for event CH4LIMITH
func (r *RegisterIntensetType) GetCh4limith() RegisterIntensetFieldCh4limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh4limithMask) != 0
}

// SetCh4limith Write '1' to enable interrupt for event CH4LIMITH
func (r *RegisterIntensetType) SetCh4limith(value RegisterIntensetFieldCh4limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh4limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh4limithMask)
	}
}

type RegisterIntensetFieldCh4limitlEnumType bool

const (
	// RegisterIntensetFieldCh4limitlEnumDisabled Read: Disabled
	RegisterIntensetFieldCh4limitlEnumDisabled RegisterIntensetFieldCh4limitlEnumType = false

	// RegisterIntensetFieldCh4limitlEnumEnabled Read: Enabled
	RegisterIntensetFieldCh4limitlEnumEnabled RegisterIntensetFieldCh4limitlEnumType = true

	// RegisterIntensetFieldCh4limitlEnumSet Enable
	RegisterIntensetFieldCh4limitlEnumSet RegisterIntensetFieldCh4limitlEnumType = true

	RegisterIntensetFieldCh4limitlShift = 15
	RegisterIntensetFieldCh4limitlMask  = 0x8000
)

// GetCh4limitl Write '1' to enable interrupt for event CH4LIMITL
func (r *RegisterIntensetType) GetCh4limitl() RegisterIntensetFieldCh4limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh4limitlMask) != 0
}

// SetCh4limitl Write '1' to enable interrupt for event CH4LIMITL
func (r *RegisterIntensetType) SetCh4limitl(value RegisterIntensetFieldCh4limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh4limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh4limitlMask)
	}
}

type RegisterIntensetFieldCh5limithEnumType bool

const (
	// RegisterIntensetFieldCh5limithEnumDisabled Read: Disabled
	RegisterIntensetFieldCh5limithEnumDisabled RegisterIntensetFieldCh5limithEnumType = false

	// RegisterIntensetFieldCh5limithEnumEnabled Read: Enabled
	RegisterIntensetFieldCh5limithEnumEnabled RegisterIntensetFieldCh5limithEnumType = true

	// RegisterIntensetFieldCh5limithEnumSet Enable
	RegisterIntensetFieldCh5limithEnumSet RegisterIntensetFieldCh5limithEnumType = true

	RegisterIntensetFieldCh5limithShift = 16
	RegisterIntensetFieldCh5limithMask  = 0x10000
)

// GetCh5limith Write '1' to enable interrupt for event CH5LIMITH
func (r *RegisterIntensetType) GetCh5limith() RegisterIntensetFieldCh5limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh5limithMask) != 0
}

// SetCh5limith Write '1' to enable interrupt for event CH5LIMITH
func (r *RegisterIntensetType) SetCh5limith(value RegisterIntensetFieldCh5limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh5limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh5limithMask)
	}
}

type RegisterIntensetFieldCh5limitlEnumType bool

const (
	// RegisterIntensetFieldCh5limitlEnumDisabled Read: Disabled
	RegisterIntensetFieldCh5limitlEnumDisabled RegisterIntensetFieldCh5limitlEnumType = false

	// RegisterIntensetFieldCh5limitlEnumEnabled Read: Enabled
	RegisterIntensetFieldCh5limitlEnumEnabled RegisterIntensetFieldCh5limitlEnumType = true

	// RegisterIntensetFieldCh5limitlEnumSet Enable
	RegisterIntensetFieldCh5limitlEnumSet RegisterIntensetFieldCh5limitlEnumType = true

	RegisterIntensetFieldCh5limitlShift = 17
	RegisterIntensetFieldCh5limitlMask  = 0x20000
)

// GetCh5limitl Write '1' to enable interrupt for event CH5LIMITL
func (r *RegisterIntensetType) GetCh5limitl() RegisterIntensetFieldCh5limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh5limitlMask) != 0
}

// SetCh5limitl Write '1' to enable interrupt for event CH5LIMITL
func (r *RegisterIntensetType) SetCh5limitl(value RegisterIntensetFieldCh5limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh5limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh5limitlMask)
	}
}

type RegisterIntensetFieldCh6limithEnumType bool

const (
	// RegisterIntensetFieldCh6limithEnumDisabled Read: Disabled
	RegisterIntensetFieldCh6limithEnumDisabled RegisterIntensetFieldCh6limithEnumType = false

	// RegisterIntensetFieldCh6limithEnumEnabled Read: Enabled
	RegisterIntensetFieldCh6limithEnumEnabled RegisterIntensetFieldCh6limithEnumType = true

	// RegisterIntensetFieldCh6limithEnumSet Enable
	RegisterIntensetFieldCh6limithEnumSet RegisterIntensetFieldCh6limithEnumType = true

	RegisterIntensetFieldCh6limithShift = 18
	RegisterIntensetFieldCh6limithMask  = 0x40000
)

// GetCh6limith Write '1' to enable interrupt for event CH6LIMITH
func (r *RegisterIntensetType) GetCh6limith() RegisterIntensetFieldCh6limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh6limithMask) != 0
}

// SetCh6limith Write '1' to enable interrupt for event CH6LIMITH
func (r *RegisterIntensetType) SetCh6limith(value RegisterIntensetFieldCh6limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh6limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh6limithMask)
	}
}

type RegisterIntensetFieldCh6limitlEnumType bool

const (
	// RegisterIntensetFieldCh6limitlEnumDisabled Read: Disabled
	RegisterIntensetFieldCh6limitlEnumDisabled RegisterIntensetFieldCh6limitlEnumType = false

	// RegisterIntensetFieldCh6limitlEnumEnabled Read: Enabled
	RegisterIntensetFieldCh6limitlEnumEnabled RegisterIntensetFieldCh6limitlEnumType = true

	// RegisterIntensetFieldCh6limitlEnumSet Enable
	RegisterIntensetFieldCh6limitlEnumSet RegisterIntensetFieldCh6limitlEnumType = true

	RegisterIntensetFieldCh6limitlShift = 19
	RegisterIntensetFieldCh6limitlMask  = 0x80000
)

// GetCh6limitl Write '1' to enable interrupt for event CH6LIMITL
func (r *RegisterIntensetType) GetCh6limitl() RegisterIntensetFieldCh6limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh6limitlMask) != 0
}

// SetCh6limitl Write '1' to enable interrupt for event CH6LIMITL
func (r *RegisterIntensetType) SetCh6limitl(value RegisterIntensetFieldCh6limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh6limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh6limitlMask)
	}
}

type RegisterIntensetFieldCh7limithEnumType bool

const (
	// RegisterIntensetFieldCh7limithEnumDisabled Read: Disabled
	RegisterIntensetFieldCh7limithEnumDisabled RegisterIntensetFieldCh7limithEnumType = false

	// RegisterIntensetFieldCh7limithEnumEnabled Read: Enabled
	RegisterIntensetFieldCh7limithEnumEnabled RegisterIntensetFieldCh7limithEnumType = true

	// RegisterIntensetFieldCh7limithEnumSet Enable
	RegisterIntensetFieldCh7limithEnumSet RegisterIntensetFieldCh7limithEnumType = true

	RegisterIntensetFieldCh7limithShift = 20
	RegisterIntensetFieldCh7limithMask  = 0x100000
)

// GetCh7limith Write '1' to enable interrupt for event CH7LIMITH
func (r *RegisterIntensetType) GetCh7limith() RegisterIntensetFieldCh7limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh7limithMask) != 0
}

// SetCh7limith Write '1' to enable interrupt for event CH7LIMITH
func (r *RegisterIntensetType) SetCh7limith(value RegisterIntensetFieldCh7limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh7limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh7limithMask)
	}
}

type RegisterIntensetFieldCh7limitlEnumType bool

const (
	// RegisterIntensetFieldCh7limitlEnumDisabled Read: Disabled
	RegisterIntensetFieldCh7limitlEnumDisabled RegisterIntensetFieldCh7limitlEnumType = false

	// RegisterIntensetFieldCh7limitlEnumEnabled Read: Enabled
	RegisterIntensetFieldCh7limitlEnumEnabled RegisterIntensetFieldCh7limitlEnumType = true

	// RegisterIntensetFieldCh7limitlEnumSet Enable
	RegisterIntensetFieldCh7limitlEnumSet RegisterIntensetFieldCh7limitlEnumType = true

	RegisterIntensetFieldCh7limitlShift = 21
	RegisterIntensetFieldCh7limitlMask  = 0x200000
)

// GetCh7limitl Write '1' to enable interrupt for event CH7LIMITL
func (r *RegisterIntensetType) GetCh7limitl() RegisterIntensetFieldCh7limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCh7limitlMask) != 0
}

// SetCh7limitl Write '1' to enable interrupt for event CH7LIMITL
func (r *RegisterIntensetType) SetCh7limitl(value RegisterIntensetFieldCh7limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCh7limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCh7limitlMask)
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

type RegisterIntenclrFieldStartedEnumType bool

const (
	// RegisterIntenclrFieldStartedEnumDisabled Read: Disabled
	RegisterIntenclrFieldStartedEnumDisabled RegisterIntenclrFieldStartedEnumType = false

	// RegisterIntenclrFieldStartedEnumEnabled Read: Enabled
	RegisterIntenclrFieldStartedEnumEnabled RegisterIntenclrFieldStartedEnumType = true

	// RegisterIntenclrFieldStartedEnumClear Disable
	RegisterIntenclrFieldStartedEnumClear RegisterIntenclrFieldStartedEnumType = true

	RegisterIntenclrFieldStartedShift = 0
	RegisterIntenclrFieldStartedMask  = 0x1
)

// GetStarted Write '1' to disable interrupt for event STARTED
func (r *RegisterIntenclrType) GetStarted() RegisterIntenclrFieldStartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldStartedMask) != 0
}

// SetStarted Write '1' to disable interrupt for event STARTED
func (r *RegisterIntenclrType) SetStarted(value RegisterIntenclrFieldStartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldStartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldStartedMask)
	}
}

type RegisterIntenclrFieldEndEnumType bool

const (
	// RegisterIntenclrFieldEndEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndEnumDisabled RegisterIntenclrFieldEndEnumType = false

	// RegisterIntenclrFieldEndEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndEnumEnabled RegisterIntenclrFieldEndEnumType = true

	// RegisterIntenclrFieldEndEnumClear Disable
	RegisterIntenclrFieldEndEnumClear RegisterIntenclrFieldEndEnumType = true

	RegisterIntenclrFieldEndShift = 1
	RegisterIntenclrFieldEndMask  = 0x2
)

// GetEnd Write '1' to disable interrupt for event END
func (r *RegisterIntenclrType) GetEnd() RegisterIntenclrFieldEndEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndMask) != 0
}

// SetEnd Write '1' to disable interrupt for event END
func (r *RegisterIntenclrType) SetEnd(value RegisterIntenclrFieldEndEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndMask)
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

	RegisterIntenclrFieldDoneShift = 2
	RegisterIntenclrFieldDoneMask  = 0x4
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

type RegisterIntenclrFieldResultdoneEnumType bool

const (
	// RegisterIntenclrFieldResultdoneEnumDisabled Read: Disabled
	RegisterIntenclrFieldResultdoneEnumDisabled RegisterIntenclrFieldResultdoneEnumType = false

	// RegisterIntenclrFieldResultdoneEnumEnabled Read: Enabled
	RegisterIntenclrFieldResultdoneEnumEnabled RegisterIntenclrFieldResultdoneEnumType = true

	// RegisterIntenclrFieldResultdoneEnumClear Disable
	RegisterIntenclrFieldResultdoneEnumClear RegisterIntenclrFieldResultdoneEnumType = true

	RegisterIntenclrFieldResultdoneShift = 3
	RegisterIntenclrFieldResultdoneMask  = 0x8
)

// GetResultdone Write '1' to disable interrupt for event RESULTDONE
func (r *RegisterIntenclrType) GetResultdone() RegisterIntenclrFieldResultdoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldResultdoneMask) != 0
}

// SetResultdone Write '1' to disable interrupt for event RESULTDONE
func (r *RegisterIntenclrType) SetResultdone(value RegisterIntenclrFieldResultdoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldResultdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldResultdoneMask)
	}
}

type RegisterIntenclrFieldCalibratedoneEnumType bool

const (
	// RegisterIntenclrFieldCalibratedoneEnumDisabled Read: Disabled
	RegisterIntenclrFieldCalibratedoneEnumDisabled RegisterIntenclrFieldCalibratedoneEnumType = false

	// RegisterIntenclrFieldCalibratedoneEnumEnabled Read: Enabled
	RegisterIntenclrFieldCalibratedoneEnumEnabled RegisterIntenclrFieldCalibratedoneEnumType = true

	// RegisterIntenclrFieldCalibratedoneEnumClear Disable
	RegisterIntenclrFieldCalibratedoneEnumClear RegisterIntenclrFieldCalibratedoneEnumType = true

	RegisterIntenclrFieldCalibratedoneShift = 4
	RegisterIntenclrFieldCalibratedoneMask  = 0x10
)

// GetCalibratedone Write '1' to disable interrupt for event CALIBRATEDONE
func (r *RegisterIntenclrType) GetCalibratedone() RegisterIntenclrFieldCalibratedoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCalibratedoneMask) != 0
}

// SetCalibratedone Write '1' to disable interrupt for event CALIBRATEDONE
func (r *RegisterIntenclrType) SetCalibratedone(value RegisterIntenclrFieldCalibratedoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCalibratedoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCalibratedoneMask)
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

	RegisterIntenclrFieldStoppedShift = 5
	RegisterIntenclrFieldStoppedMask  = 0x20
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

type RegisterIntenclrFieldCh0limithEnumType bool

const (
	// RegisterIntenclrFieldCh0limithEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh0limithEnumDisabled RegisterIntenclrFieldCh0limithEnumType = false

	// RegisterIntenclrFieldCh0limithEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh0limithEnumEnabled RegisterIntenclrFieldCh0limithEnumType = true

	// RegisterIntenclrFieldCh0limithEnumClear Disable
	RegisterIntenclrFieldCh0limithEnumClear RegisterIntenclrFieldCh0limithEnumType = true

	RegisterIntenclrFieldCh0limithShift = 6
	RegisterIntenclrFieldCh0limithMask  = 0x40
)

// GetCh0limith Write '1' to disable interrupt for event CH0LIMITH
func (r *RegisterIntenclrType) GetCh0limith() RegisterIntenclrFieldCh0limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh0limithMask) != 0
}

// SetCh0limith Write '1' to disable interrupt for event CH0LIMITH
func (r *RegisterIntenclrType) SetCh0limith(value RegisterIntenclrFieldCh0limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh0limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh0limithMask)
	}
}

type RegisterIntenclrFieldCh0limitlEnumType bool

const (
	// RegisterIntenclrFieldCh0limitlEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh0limitlEnumDisabled RegisterIntenclrFieldCh0limitlEnumType = false

	// RegisterIntenclrFieldCh0limitlEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh0limitlEnumEnabled RegisterIntenclrFieldCh0limitlEnumType = true

	// RegisterIntenclrFieldCh0limitlEnumClear Disable
	RegisterIntenclrFieldCh0limitlEnumClear RegisterIntenclrFieldCh0limitlEnumType = true

	RegisterIntenclrFieldCh0limitlShift = 7
	RegisterIntenclrFieldCh0limitlMask  = 0x80
)

// GetCh0limitl Write '1' to disable interrupt for event CH0LIMITL
func (r *RegisterIntenclrType) GetCh0limitl() RegisterIntenclrFieldCh0limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh0limitlMask) != 0
}

// SetCh0limitl Write '1' to disable interrupt for event CH0LIMITL
func (r *RegisterIntenclrType) SetCh0limitl(value RegisterIntenclrFieldCh0limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh0limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh0limitlMask)
	}
}

type RegisterIntenclrFieldCh1limithEnumType bool

const (
	// RegisterIntenclrFieldCh1limithEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh1limithEnumDisabled RegisterIntenclrFieldCh1limithEnumType = false

	// RegisterIntenclrFieldCh1limithEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh1limithEnumEnabled RegisterIntenclrFieldCh1limithEnumType = true

	// RegisterIntenclrFieldCh1limithEnumClear Disable
	RegisterIntenclrFieldCh1limithEnumClear RegisterIntenclrFieldCh1limithEnumType = true

	RegisterIntenclrFieldCh1limithShift = 8
	RegisterIntenclrFieldCh1limithMask  = 0x100
)

// GetCh1limith Write '1' to disable interrupt for event CH1LIMITH
func (r *RegisterIntenclrType) GetCh1limith() RegisterIntenclrFieldCh1limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh1limithMask) != 0
}

// SetCh1limith Write '1' to disable interrupt for event CH1LIMITH
func (r *RegisterIntenclrType) SetCh1limith(value RegisterIntenclrFieldCh1limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh1limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh1limithMask)
	}
}

type RegisterIntenclrFieldCh1limitlEnumType bool

const (
	// RegisterIntenclrFieldCh1limitlEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh1limitlEnumDisabled RegisterIntenclrFieldCh1limitlEnumType = false

	// RegisterIntenclrFieldCh1limitlEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh1limitlEnumEnabled RegisterIntenclrFieldCh1limitlEnumType = true

	// RegisterIntenclrFieldCh1limitlEnumClear Disable
	RegisterIntenclrFieldCh1limitlEnumClear RegisterIntenclrFieldCh1limitlEnumType = true

	RegisterIntenclrFieldCh1limitlShift = 9
	RegisterIntenclrFieldCh1limitlMask  = 0x200
)

// GetCh1limitl Write '1' to disable interrupt for event CH1LIMITL
func (r *RegisterIntenclrType) GetCh1limitl() RegisterIntenclrFieldCh1limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh1limitlMask) != 0
}

// SetCh1limitl Write '1' to disable interrupt for event CH1LIMITL
func (r *RegisterIntenclrType) SetCh1limitl(value RegisterIntenclrFieldCh1limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh1limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh1limitlMask)
	}
}

type RegisterIntenclrFieldCh2limithEnumType bool

const (
	// RegisterIntenclrFieldCh2limithEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh2limithEnumDisabled RegisterIntenclrFieldCh2limithEnumType = false

	// RegisterIntenclrFieldCh2limithEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh2limithEnumEnabled RegisterIntenclrFieldCh2limithEnumType = true

	// RegisterIntenclrFieldCh2limithEnumClear Disable
	RegisterIntenclrFieldCh2limithEnumClear RegisterIntenclrFieldCh2limithEnumType = true

	RegisterIntenclrFieldCh2limithShift = 10
	RegisterIntenclrFieldCh2limithMask  = 0x400
)

// GetCh2limith Write '1' to disable interrupt for event CH2LIMITH
func (r *RegisterIntenclrType) GetCh2limith() RegisterIntenclrFieldCh2limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh2limithMask) != 0
}

// SetCh2limith Write '1' to disable interrupt for event CH2LIMITH
func (r *RegisterIntenclrType) SetCh2limith(value RegisterIntenclrFieldCh2limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh2limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh2limithMask)
	}
}

type RegisterIntenclrFieldCh2limitlEnumType bool

const (
	// RegisterIntenclrFieldCh2limitlEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh2limitlEnumDisabled RegisterIntenclrFieldCh2limitlEnumType = false

	// RegisterIntenclrFieldCh2limitlEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh2limitlEnumEnabled RegisterIntenclrFieldCh2limitlEnumType = true

	// RegisterIntenclrFieldCh2limitlEnumClear Disable
	RegisterIntenclrFieldCh2limitlEnumClear RegisterIntenclrFieldCh2limitlEnumType = true

	RegisterIntenclrFieldCh2limitlShift = 11
	RegisterIntenclrFieldCh2limitlMask  = 0x800
)

// GetCh2limitl Write '1' to disable interrupt for event CH2LIMITL
func (r *RegisterIntenclrType) GetCh2limitl() RegisterIntenclrFieldCh2limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh2limitlMask) != 0
}

// SetCh2limitl Write '1' to disable interrupt for event CH2LIMITL
func (r *RegisterIntenclrType) SetCh2limitl(value RegisterIntenclrFieldCh2limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh2limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh2limitlMask)
	}
}

type RegisterIntenclrFieldCh3limithEnumType bool

const (
	// RegisterIntenclrFieldCh3limithEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh3limithEnumDisabled RegisterIntenclrFieldCh3limithEnumType = false

	// RegisterIntenclrFieldCh3limithEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh3limithEnumEnabled RegisterIntenclrFieldCh3limithEnumType = true

	// RegisterIntenclrFieldCh3limithEnumClear Disable
	RegisterIntenclrFieldCh3limithEnumClear RegisterIntenclrFieldCh3limithEnumType = true

	RegisterIntenclrFieldCh3limithShift = 12
	RegisterIntenclrFieldCh3limithMask  = 0x1000
)

// GetCh3limith Write '1' to disable interrupt for event CH3LIMITH
func (r *RegisterIntenclrType) GetCh3limith() RegisterIntenclrFieldCh3limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh3limithMask) != 0
}

// SetCh3limith Write '1' to disable interrupt for event CH3LIMITH
func (r *RegisterIntenclrType) SetCh3limith(value RegisterIntenclrFieldCh3limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh3limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh3limithMask)
	}
}

type RegisterIntenclrFieldCh3limitlEnumType bool

const (
	// RegisterIntenclrFieldCh3limitlEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh3limitlEnumDisabled RegisterIntenclrFieldCh3limitlEnumType = false

	// RegisterIntenclrFieldCh3limitlEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh3limitlEnumEnabled RegisterIntenclrFieldCh3limitlEnumType = true

	// RegisterIntenclrFieldCh3limitlEnumClear Disable
	RegisterIntenclrFieldCh3limitlEnumClear RegisterIntenclrFieldCh3limitlEnumType = true

	RegisterIntenclrFieldCh3limitlShift = 13
	RegisterIntenclrFieldCh3limitlMask  = 0x2000
)

// GetCh3limitl Write '1' to disable interrupt for event CH3LIMITL
func (r *RegisterIntenclrType) GetCh3limitl() RegisterIntenclrFieldCh3limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh3limitlMask) != 0
}

// SetCh3limitl Write '1' to disable interrupt for event CH3LIMITL
func (r *RegisterIntenclrType) SetCh3limitl(value RegisterIntenclrFieldCh3limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh3limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh3limitlMask)
	}
}

type RegisterIntenclrFieldCh4limithEnumType bool

const (
	// RegisterIntenclrFieldCh4limithEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh4limithEnumDisabled RegisterIntenclrFieldCh4limithEnumType = false

	// RegisterIntenclrFieldCh4limithEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh4limithEnumEnabled RegisterIntenclrFieldCh4limithEnumType = true

	// RegisterIntenclrFieldCh4limithEnumClear Disable
	RegisterIntenclrFieldCh4limithEnumClear RegisterIntenclrFieldCh4limithEnumType = true

	RegisterIntenclrFieldCh4limithShift = 14
	RegisterIntenclrFieldCh4limithMask  = 0x4000
)

// GetCh4limith Write '1' to disable interrupt for event CH4LIMITH
func (r *RegisterIntenclrType) GetCh4limith() RegisterIntenclrFieldCh4limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh4limithMask) != 0
}

// SetCh4limith Write '1' to disable interrupt for event CH4LIMITH
func (r *RegisterIntenclrType) SetCh4limith(value RegisterIntenclrFieldCh4limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh4limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh4limithMask)
	}
}

type RegisterIntenclrFieldCh4limitlEnumType bool

const (
	// RegisterIntenclrFieldCh4limitlEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh4limitlEnumDisabled RegisterIntenclrFieldCh4limitlEnumType = false

	// RegisterIntenclrFieldCh4limitlEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh4limitlEnumEnabled RegisterIntenclrFieldCh4limitlEnumType = true

	// RegisterIntenclrFieldCh4limitlEnumClear Disable
	RegisterIntenclrFieldCh4limitlEnumClear RegisterIntenclrFieldCh4limitlEnumType = true

	RegisterIntenclrFieldCh4limitlShift = 15
	RegisterIntenclrFieldCh4limitlMask  = 0x8000
)

// GetCh4limitl Write '1' to disable interrupt for event CH4LIMITL
func (r *RegisterIntenclrType) GetCh4limitl() RegisterIntenclrFieldCh4limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh4limitlMask) != 0
}

// SetCh4limitl Write '1' to disable interrupt for event CH4LIMITL
func (r *RegisterIntenclrType) SetCh4limitl(value RegisterIntenclrFieldCh4limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh4limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh4limitlMask)
	}
}

type RegisterIntenclrFieldCh5limithEnumType bool

const (
	// RegisterIntenclrFieldCh5limithEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh5limithEnumDisabled RegisterIntenclrFieldCh5limithEnumType = false

	// RegisterIntenclrFieldCh5limithEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh5limithEnumEnabled RegisterIntenclrFieldCh5limithEnumType = true

	// RegisterIntenclrFieldCh5limithEnumClear Disable
	RegisterIntenclrFieldCh5limithEnumClear RegisterIntenclrFieldCh5limithEnumType = true

	RegisterIntenclrFieldCh5limithShift = 16
	RegisterIntenclrFieldCh5limithMask  = 0x10000
)

// GetCh5limith Write '1' to disable interrupt for event CH5LIMITH
func (r *RegisterIntenclrType) GetCh5limith() RegisterIntenclrFieldCh5limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh5limithMask) != 0
}

// SetCh5limith Write '1' to disable interrupt for event CH5LIMITH
func (r *RegisterIntenclrType) SetCh5limith(value RegisterIntenclrFieldCh5limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh5limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh5limithMask)
	}
}

type RegisterIntenclrFieldCh5limitlEnumType bool

const (
	// RegisterIntenclrFieldCh5limitlEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh5limitlEnumDisabled RegisterIntenclrFieldCh5limitlEnumType = false

	// RegisterIntenclrFieldCh5limitlEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh5limitlEnumEnabled RegisterIntenclrFieldCh5limitlEnumType = true

	// RegisterIntenclrFieldCh5limitlEnumClear Disable
	RegisterIntenclrFieldCh5limitlEnumClear RegisterIntenclrFieldCh5limitlEnumType = true

	RegisterIntenclrFieldCh5limitlShift = 17
	RegisterIntenclrFieldCh5limitlMask  = 0x20000
)

// GetCh5limitl Write '1' to disable interrupt for event CH5LIMITL
func (r *RegisterIntenclrType) GetCh5limitl() RegisterIntenclrFieldCh5limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh5limitlMask) != 0
}

// SetCh5limitl Write '1' to disable interrupt for event CH5LIMITL
func (r *RegisterIntenclrType) SetCh5limitl(value RegisterIntenclrFieldCh5limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh5limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh5limitlMask)
	}
}

type RegisterIntenclrFieldCh6limithEnumType bool

const (
	// RegisterIntenclrFieldCh6limithEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh6limithEnumDisabled RegisterIntenclrFieldCh6limithEnumType = false

	// RegisterIntenclrFieldCh6limithEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh6limithEnumEnabled RegisterIntenclrFieldCh6limithEnumType = true

	// RegisterIntenclrFieldCh6limithEnumClear Disable
	RegisterIntenclrFieldCh6limithEnumClear RegisterIntenclrFieldCh6limithEnumType = true

	RegisterIntenclrFieldCh6limithShift = 18
	RegisterIntenclrFieldCh6limithMask  = 0x40000
)

// GetCh6limith Write '1' to disable interrupt for event CH6LIMITH
func (r *RegisterIntenclrType) GetCh6limith() RegisterIntenclrFieldCh6limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh6limithMask) != 0
}

// SetCh6limith Write '1' to disable interrupt for event CH6LIMITH
func (r *RegisterIntenclrType) SetCh6limith(value RegisterIntenclrFieldCh6limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh6limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh6limithMask)
	}
}

type RegisterIntenclrFieldCh6limitlEnumType bool

const (
	// RegisterIntenclrFieldCh6limitlEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh6limitlEnumDisabled RegisterIntenclrFieldCh6limitlEnumType = false

	// RegisterIntenclrFieldCh6limitlEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh6limitlEnumEnabled RegisterIntenclrFieldCh6limitlEnumType = true

	// RegisterIntenclrFieldCh6limitlEnumClear Disable
	RegisterIntenclrFieldCh6limitlEnumClear RegisterIntenclrFieldCh6limitlEnumType = true

	RegisterIntenclrFieldCh6limitlShift = 19
	RegisterIntenclrFieldCh6limitlMask  = 0x80000
)

// GetCh6limitl Write '1' to disable interrupt for event CH6LIMITL
func (r *RegisterIntenclrType) GetCh6limitl() RegisterIntenclrFieldCh6limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh6limitlMask) != 0
}

// SetCh6limitl Write '1' to disable interrupt for event CH6LIMITL
func (r *RegisterIntenclrType) SetCh6limitl(value RegisterIntenclrFieldCh6limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh6limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh6limitlMask)
	}
}

type RegisterIntenclrFieldCh7limithEnumType bool

const (
	// RegisterIntenclrFieldCh7limithEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh7limithEnumDisabled RegisterIntenclrFieldCh7limithEnumType = false

	// RegisterIntenclrFieldCh7limithEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh7limithEnumEnabled RegisterIntenclrFieldCh7limithEnumType = true

	// RegisterIntenclrFieldCh7limithEnumClear Disable
	RegisterIntenclrFieldCh7limithEnumClear RegisterIntenclrFieldCh7limithEnumType = true

	RegisterIntenclrFieldCh7limithShift = 20
	RegisterIntenclrFieldCh7limithMask  = 0x100000
)

// GetCh7limith Write '1' to disable interrupt for event CH7LIMITH
func (r *RegisterIntenclrType) GetCh7limith() RegisterIntenclrFieldCh7limithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh7limithMask) != 0
}

// SetCh7limith Write '1' to disable interrupt for event CH7LIMITH
func (r *RegisterIntenclrType) SetCh7limith(value RegisterIntenclrFieldCh7limithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh7limithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh7limithMask)
	}
}

type RegisterIntenclrFieldCh7limitlEnumType bool

const (
	// RegisterIntenclrFieldCh7limitlEnumDisabled Read: Disabled
	RegisterIntenclrFieldCh7limitlEnumDisabled RegisterIntenclrFieldCh7limitlEnumType = false

	// RegisterIntenclrFieldCh7limitlEnumEnabled Read: Enabled
	RegisterIntenclrFieldCh7limitlEnumEnabled RegisterIntenclrFieldCh7limitlEnumType = true

	// RegisterIntenclrFieldCh7limitlEnumClear Disable
	RegisterIntenclrFieldCh7limitlEnumClear RegisterIntenclrFieldCh7limitlEnumType = true

	RegisterIntenclrFieldCh7limitlShift = 21
	RegisterIntenclrFieldCh7limitlMask  = 0x200000
)

// GetCh7limitl Write '1' to disable interrupt for event CH7LIMITL
func (r *RegisterIntenclrType) GetCh7limitl() RegisterIntenclrFieldCh7limitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCh7limitlMask) != 0
}

// SetCh7limitl Write '1' to disable interrupt for event CH7LIMITL
func (r *RegisterIntenclrType) SetCh7limitl(value RegisterIntenclrFieldCh7limitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCh7limitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCh7limitlMask)
	}
}

// RegisterStatusType Status
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterStatusFieldStatusEnumType bool

const (
	// RegisterStatusFieldStatusEnumReady SAADC is ready. No on-going conversions.
	RegisterStatusFieldStatusEnumReady RegisterStatusFieldStatusEnumType = false

	// RegisterStatusFieldStatusEnumBusy SAADC is busy. Conversion in progress.
	RegisterStatusFieldStatusEnumBusy RegisterStatusFieldStatusEnumType = true

	RegisterStatusFieldStatusShift = 0
	RegisterStatusFieldStatusMask  = 0x1
)

// GetStatus Status
func (r *RegisterStatusType) GetStatus() RegisterStatusFieldStatusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldStatusMask) != 0
}

// RegisterEnableType Enable or disable SAADC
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
	// RegisterEnableFieldEnableEnumDisabled Disable SAADC
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = false

	// RegisterEnableFieldEnableEnumEnabled Enable SAADC
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = true

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0x1
)

// GetEnable Enable or disable SAADC
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) != 0
}

// SetEnable Enable or disable SAADC
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnableFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)
	}
}

// RegisterResolutionType Resolution configuration
type RegisterResolutionType uint32

func (r *RegisterResolutionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResolutionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResolutionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResolutionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResolutionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterResolutionFieldValEnumType uint8

const (
	// RegisterResolutionFieldValEnum8bit 8 bits
	RegisterResolutionFieldValEnum8bit RegisterResolutionFieldValEnumType = 0x0

	// RegisterResolutionFieldValEnum10bit 10 bits
	RegisterResolutionFieldValEnum10bit RegisterResolutionFieldValEnumType = 0x1

	// RegisterResolutionFieldValEnum12bit 12 bits
	RegisterResolutionFieldValEnum12bit RegisterResolutionFieldValEnumType = 0x2

	// RegisterResolutionFieldValEnum14bit 14 bits
	RegisterResolutionFieldValEnum14bit RegisterResolutionFieldValEnumType = 0x3

	RegisterResolutionFieldValShift = 0
	RegisterResolutionFieldValMask  = 0x7
)

// GetVal Set the resolution
func (r *RegisterResolutionType) GetVal() RegisterResolutionFieldValEnumType {
	return RegisterResolutionFieldValEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterResolutionFieldValMask) >> RegisterResolutionFieldValShift)
}

// SetVal Set the resolution
func (r *RegisterResolutionType) SetVal(value RegisterResolutionFieldValEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterResolutionFieldValMask)|(uint32(value)<<RegisterResolutionFieldValShift))
}

// RegisterOversampleType Oversampling configuration. The RESOLUTION is applied before averaging, thus for high OVERSAMPLE a higher RESOLUTION should be used.
type RegisterOversampleType uint32

func (r *RegisterOversampleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOversampleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOversampleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOversampleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOversampleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterOversampleFieldOversampleEnumType uint8

const (
	// RegisterOversampleFieldOversampleEnumBypass Bypass oversampling
	RegisterOversampleFieldOversampleEnumBypass RegisterOversampleFieldOversampleEnumType = 0x0

	// RegisterOversampleFieldOversampleEnumOver2x Oversample 2x
	RegisterOversampleFieldOversampleEnumOver2x RegisterOversampleFieldOversampleEnumType = 0x1

	// RegisterOversampleFieldOversampleEnumOver4x Oversample 4x
	RegisterOversampleFieldOversampleEnumOver4x RegisterOversampleFieldOversampleEnumType = 0x2

	// RegisterOversampleFieldOversampleEnumOver8x Oversample 8x
	RegisterOversampleFieldOversampleEnumOver8x RegisterOversampleFieldOversampleEnumType = 0x3

	// RegisterOversampleFieldOversampleEnumOver16x Oversample 16x
	RegisterOversampleFieldOversampleEnumOver16x RegisterOversampleFieldOversampleEnumType = 0x4

	// RegisterOversampleFieldOversampleEnumOver32x Oversample 32x
	RegisterOversampleFieldOversampleEnumOver32x RegisterOversampleFieldOversampleEnumType = 0x5

	// RegisterOversampleFieldOversampleEnumOver64x Oversample 64x
	RegisterOversampleFieldOversampleEnumOver64x RegisterOversampleFieldOversampleEnumType = 0x6

	// RegisterOversampleFieldOversampleEnumOver128x Oversample 128x
	RegisterOversampleFieldOversampleEnumOver128x RegisterOversampleFieldOversampleEnumType = 0x7

	// RegisterOversampleFieldOversampleEnumOver256x Oversample 256x
	RegisterOversampleFieldOversampleEnumOver256x RegisterOversampleFieldOversampleEnumType = 0x8

	RegisterOversampleFieldOversampleShift = 0
	RegisterOversampleFieldOversampleMask  = 0xf
)

// GetOversample Oversample control
func (r *RegisterOversampleType) GetOversample() RegisterOversampleFieldOversampleEnumType {
	return RegisterOversampleFieldOversampleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOversampleFieldOversampleMask) >> RegisterOversampleFieldOversampleShift)
}

// SetOversample Oversample control
func (r *RegisterOversampleType) SetOversample(value RegisterOversampleFieldOversampleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOversampleFieldOversampleMask)|(uint32(value)<<RegisterOversampleFieldOversampleShift))
}

// RegisterSamplerateType Controls normal or continuous sample rate
type RegisterSamplerateType uint32

func (r *RegisterSamplerateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSamplerateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSamplerateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSamplerateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSamplerateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSamplerateFieldCcShift = 0
	RegisterSamplerateFieldCcMask  = 0x7ff
)

// GetCc Capture and compare value. Sample rate is 16 MHz/CC
func (r *RegisterSamplerateType) GetCc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateFieldCcMask) >> RegisterSamplerateFieldCcShift)
}

// SetCc Capture and compare value. Sample rate is 16 MHz/CC
func (r *RegisterSamplerateType) SetCc(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateFieldCcMask)|(uint32(value)<<RegisterSamplerateFieldCcShift))
}

type RegisterSamplerateFieldModeEnumType bool

const (
	// RegisterSamplerateFieldModeEnumTask Rate is controlled from SAMPLE task
	RegisterSamplerateFieldModeEnumTask RegisterSamplerateFieldModeEnumType = false

	// RegisterSamplerateFieldModeEnumTimers Rate is controlled from local timer (use CC to control the rate)
	RegisterSamplerateFieldModeEnumTimers RegisterSamplerateFieldModeEnumType = true

	RegisterSamplerateFieldModeShift = 12
	RegisterSamplerateFieldModeMask  = 0x1000
)

// GetMode Select mode for sample rate control
func (r *RegisterSamplerateType) GetMode() RegisterSamplerateFieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateFieldModeMask) != 0
}

// SetMode Select mode for sample rate control
func (r *RegisterSamplerateType) SetMode(value RegisterSamplerateFieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSamplerateFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateFieldModeMask)
	}
}

// RegisterLimithType Description cluster: Last result is equal or above CH[n].LIMIT.HIGH
type RegisterLimithType uint32

func (r *RegisterLimithType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLimithType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLimithType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLimithType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLimithType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLimithFieldLimithEnumType bool

const (
	// RegisterLimithFieldLimithEnumNotgenerated Event not generated
	RegisterLimithFieldLimithEnumNotgenerated RegisterLimithFieldLimithEnumType = false

	// RegisterLimithFieldLimithEnumGenerated Event generated
	RegisterLimithFieldLimithEnumGenerated RegisterLimithFieldLimithEnumType = true

	RegisterLimithFieldLimithShift = 0
	RegisterLimithFieldLimithMask  = 0x1
)

// GetLimith Last result is equal or above CH[n].LIMIT.HIGH
func (r *RegisterLimithType) GetLimith() RegisterLimithFieldLimithEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLimithFieldLimithMask) != 0
}

// SetLimith Last result is equal or above CH[n].LIMIT.HIGH
func (r *RegisterLimithType) SetLimith(value RegisterLimithFieldLimithEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLimithFieldLimithMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLimithFieldLimithMask)
	}
}

// RegisterLimitlType Description cluster: Last result is equal or below CH[n].LIMIT.LOW
type RegisterLimitlType uint32

func (r *RegisterLimitlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLimitlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLimitlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLimitlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLimitlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLimitlFieldLimitlEnumType bool

const (
	// RegisterLimitlFieldLimitlEnumNotgenerated Event not generated
	RegisterLimitlFieldLimitlEnumNotgenerated RegisterLimitlFieldLimitlEnumType = false

	// RegisterLimitlFieldLimitlEnumGenerated Event generated
	RegisterLimitlFieldLimitlEnumGenerated RegisterLimitlFieldLimitlEnumType = true

	RegisterLimitlFieldLimitlShift = 0
	RegisterLimitlFieldLimitlMask  = 0x1
)

// GetLimitl Last result is equal or below CH[n].LIMIT.LOW
func (r *RegisterLimitlType) GetLimitl() RegisterLimitlFieldLimitlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLimitlFieldLimitlMask) != 0
}

// SetLimitl Last result is equal or below CH[n].LIMIT.LOW
func (r *RegisterLimitlType) SetLimitl(value RegisterLimitlFieldLimitlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLimitlFieldLimitlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLimitlFieldLimitlMask)
	}
}

// RegisterPselpType Description cluster: Input positive pin selection for CH[n]
type RegisterPselpType uint32

func (r *RegisterPselpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPselpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPselpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPselpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPselpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPselpFieldPselpEnumType uint8

const (
	// RegisterPselpFieldPselpEnumNc Not connected
	RegisterPselpFieldPselpEnumNc RegisterPselpFieldPselpEnumType = 0x0

	// RegisterPselpFieldPselpEnumAnaloginput0 AIN0
	RegisterPselpFieldPselpEnumAnaloginput0 RegisterPselpFieldPselpEnumType = 0x1

	// RegisterPselpFieldPselpEnumAnaloginput1 AIN1
	RegisterPselpFieldPselpEnumAnaloginput1 RegisterPselpFieldPselpEnumType = 0x2

	// RegisterPselpFieldPselpEnumAnaloginput2 AIN2
	RegisterPselpFieldPselpEnumAnaloginput2 RegisterPselpFieldPselpEnumType = 0x3

	// RegisterPselpFieldPselpEnumAnaloginput3 AIN3
	RegisterPselpFieldPselpEnumAnaloginput3 RegisterPselpFieldPselpEnumType = 0x4

	// RegisterPselpFieldPselpEnumAnaloginput4 AIN4
	RegisterPselpFieldPselpEnumAnaloginput4 RegisterPselpFieldPselpEnumType = 0x5

	// RegisterPselpFieldPselpEnumAnaloginput5 AIN5
	RegisterPselpFieldPselpEnumAnaloginput5 RegisterPselpFieldPselpEnumType = 0x6

	// RegisterPselpFieldPselpEnumAnaloginput6 AIN6
	RegisterPselpFieldPselpEnumAnaloginput6 RegisterPselpFieldPselpEnumType = 0x7

	// RegisterPselpFieldPselpEnumAnaloginput7 AIN7
	RegisterPselpFieldPselpEnumAnaloginput7 RegisterPselpFieldPselpEnumType = 0x8

	// RegisterPselpFieldPselpEnumVdd VDD
	RegisterPselpFieldPselpEnumVdd RegisterPselpFieldPselpEnumType = 0x9

	// RegisterPselpFieldPselpEnumVddhdiv5 VDDH/5
	RegisterPselpFieldPselpEnumVddhdiv5 RegisterPselpFieldPselpEnumType = 0xd

	RegisterPselpFieldPselpShift = 0
	RegisterPselpFieldPselpMask  = 0x1f
)

// GetPselp Analog positive input channel
func (r *RegisterPselpType) GetPselp() RegisterPselpFieldPselpEnumType {
	return RegisterPselpFieldPselpEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPselpFieldPselpMask) >> RegisterPselpFieldPselpShift)
}

// SetPselp Analog positive input channel
func (r *RegisterPselpType) SetPselp(value RegisterPselpFieldPselpEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPselpFieldPselpMask)|(uint32(value)<<RegisterPselpFieldPselpShift))
}

// RegisterPselnType Description cluster: Input negative pin selection for CH[n]
type RegisterPselnType uint32

func (r *RegisterPselnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPselnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPselnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPselnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPselnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPselnFieldPselnEnumType uint8

const (
	// RegisterPselnFieldPselnEnumNc Not connected
	RegisterPselnFieldPselnEnumNc RegisterPselnFieldPselnEnumType = 0x0

	// RegisterPselnFieldPselnEnumAnaloginput0 AIN0
	RegisterPselnFieldPselnEnumAnaloginput0 RegisterPselnFieldPselnEnumType = 0x1

	// RegisterPselnFieldPselnEnumAnaloginput1 AIN1
	RegisterPselnFieldPselnEnumAnaloginput1 RegisterPselnFieldPselnEnumType = 0x2

	// RegisterPselnFieldPselnEnumAnaloginput2 AIN2
	RegisterPselnFieldPselnEnumAnaloginput2 RegisterPselnFieldPselnEnumType = 0x3

	// RegisterPselnFieldPselnEnumAnaloginput3 AIN3
	RegisterPselnFieldPselnEnumAnaloginput3 RegisterPselnFieldPselnEnumType = 0x4

	// RegisterPselnFieldPselnEnumAnaloginput4 AIN4
	RegisterPselnFieldPselnEnumAnaloginput4 RegisterPselnFieldPselnEnumType = 0x5

	// RegisterPselnFieldPselnEnumAnaloginput5 AIN5
	RegisterPselnFieldPselnEnumAnaloginput5 RegisterPselnFieldPselnEnumType = 0x6

	// RegisterPselnFieldPselnEnumAnaloginput6 AIN6
	RegisterPselnFieldPselnEnumAnaloginput6 RegisterPselnFieldPselnEnumType = 0x7

	// RegisterPselnFieldPselnEnumAnaloginput7 AIN7
	RegisterPselnFieldPselnEnumAnaloginput7 RegisterPselnFieldPselnEnumType = 0x8

	// RegisterPselnFieldPselnEnumVdd VDD
	RegisterPselnFieldPselnEnumVdd RegisterPselnFieldPselnEnumType = 0x9

	// RegisterPselnFieldPselnEnumVddhdiv5 VDDH/5
	RegisterPselnFieldPselnEnumVddhdiv5 RegisterPselnFieldPselnEnumType = 0xd

	RegisterPselnFieldPselnShift = 0
	RegisterPselnFieldPselnMask  = 0x1f
)

// GetPseln Analog negative input, enables differential channel
func (r *RegisterPselnType) GetPseln() RegisterPselnFieldPselnEnumType {
	return RegisterPselnFieldPselnEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPselnFieldPselnMask) >> RegisterPselnFieldPselnShift)
}

// SetPseln Analog negative input, enables differential channel
func (r *RegisterPselnType) SetPseln(value RegisterPselnFieldPselnEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPselnFieldPselnMask)|(uint32(value)<<RegisterPselnFieldPselnShift))
}

// RegisterConfigType Description cluster: Input configuration for CH[n]
type RegisterConfigType uint32

func (r *RegisterConfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterConfigFieldRespEnumType uint8

const (
	// RegisterConfigFieldRespEnumBypass Bypass resistor ladder
	RegisterConfigFieldRespEnumBypass RegisterConfigFieldRespEnumType = 0x0

	// RegisterConfigFieldRespEnumPulldown Pull-down to GND
	RegisterConfigFieldRespEnumPulldown RegisterConfigFieldRespEnumType = 0x1

	// RegisterConfigFieldRespEnumPullup Pull-up to VDD
	RegisterConfigFieldRespEnumPullup RegisterConfigFieldRespEnumType = 0x2

	// RegisterConfigFieldRespEnumVdd1_2 Set input at VDD/2
	RegisterConfigFieldRespEnumVdd1_2 RegisterConfigFieldRespEnumType = 0x3

	RegisterConfigFieldRespShift = 0
	RegisterConfigFieldRespMask  = 0x3
)

// GetResp Positive channel resistor control
func (r *RegisterConfigType) GetResp() RegisterConfigFieldRespEnumType {
	return RegisterConfigFieldRespEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldRespMask) >> RegisterConfigFieldRespShift)
}

// SetResp Positive channel resistor control
func (r *RegisterConfigType) SetResp(value RegisterConfigFieldRespEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldRespMask)|(uint32(value)<<RegisterConfigFieldRespShift))
}

type RegisterConfigFieldResnEnumType uint8

const (
	// RegisterConfigFieldResnEnumBypass Bypass resistor ladder
	RegisterConfigFieldResnEnumBypass RegisterConfigFieldResnEnumType = 0x0

	// RegisterConfigFieldResnEnumPulldown Pull-down to GND
	RegisterConfigFieldResnEnumPulldown RegisterConfigFieldResnEnumType = 0x1

	// RegisterConfigFieldResnEnumPullup Pull-up to VDD
	RegisterConfigFieldResnEnumPullup RegisterConfigFieldResnEnumType = 0x2

	// RegisterConfigFieldResnEnumVdd1_2 Set input at VDD/2
	RegisterConfigFieldResnEnumVdd1_2 RegisterConfigFieldResnEnumType = 0x3

	RegisterConfigFieldResnShift = 4
	RegisterConfigFieldResnMask  = 0x30
)

// GetResn Negative channel resistor control
func (r *RegisterConfigType) GetResn() RegisterConfigFieldResnEnumType {
	return RegisterConfigFieldResnEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldResnMask) >> RegisterConfigFieldResnShift)
}

// SetResn Negative channel resistor control
func (r *RegisterConfigType) SetResn(value RegisterConfigFieldResnEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldResnMask)|(uint32(value)<<RegisterConfigFieldResnShift))
}

type RegisterConfigFieldGainEnumType uint8

const (
	// RegisterConfigFieldGainEnumGain1_6 1/6
	RegisterConfigFieldGainEnumGain1_6 RegisterConfigFieldGainEnumType = 0x0

	// RegisterConfigFieldGainEnumGain1_5 1/5
	RegisterConfigFieldGainEnumGain1_5 RegisterConfigFieldGainEnumType = 0x1

	// RegisterConfigFieldGainEnumGain1_4 1/4
	RegisterConfigFieldGainEnumGain1_4 RegisterConfigFieldGainEnumType = 0x2

	// RegisterConfigFieldGainEnumGain1_3 1/3
	RegisterConfigFieldGainEnumGain1_3 RegisterConfigFieldGainEnumType = 0x3

	// RegisterConfigFieldGainEnumGain1_2 1/2
	RegisterConfigFieldGainEnumGain1_2 RegisterConfigFieldGainEnumType = 0x4

	// RegisterConfigFieldGainEnumGain1 1
	RegisterConfigFieldGainEnumGain1 RegisterConfigFieldGainEnumType = 0x5

	// RegisterConfigFieldGainEnumGain2 2
	RegisterConfigFieldGainEnumGain2 RegisterConfigFieldGainEnumType = 0x6

	// RegisterConfigFieldGainEnumGain4 4
	RegisterConfigFieldGainEnumGain4 RegisterConfigFieldGainEnumType = 0x7

	RegisterConfigFieldGainShift = 8
	RegisterConfigFieldGainMask  = 0x700
)

// GetGain Gain control
func (r *RegisterConfigType) GetGain() RegisterConfigFieldGainEnumType {
	return RegisterConfigFieldGainEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldGainMask) >> RegisterConfigFieldGainShift)
}

// SetGain Gain control
func (r *RegisterConfigType) SetGain(value RegisterConfigFieldGainEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldGainMask)|(uint32(value)<<RegisterConfigFieldGainShift))
}

type RegisterConfigFieldRefselEnumType bool

const (
	// RegisterConfigFieldRefselEnumInternal Internal reference (0.6 V)
	RegisterConfigFieldRefselEnumInternal RegisterConfigFieldRefselEnumType = false

	// RegisterConfigFieldRefselEnumVdd1_4 VDD/4 as reference
	RegisterConfigFieldRefselEnumVdd1_4 RegisterConfigFieldRefselEnumType = true

	RegisterConfigFieldRefselShift = 12
	RegisterConfigFieldRefselMask  = 0x1000
)

// GetRefsel Reference control
func (r *RegisterConfigType) GetRefsel() RegisterConfigFieldRefselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldRefselMask) != 0
}

// SetRefsel Reference control
func (r *RegisterConfigType) SetRefsel(value RegisterConfigFieldRefselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldRefselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldRefselMask)
	}
}

type RegisterConfigFieldTacqEnumType uint8

const (
	// RegisterConfigFieldTacqEnum3us 3 us
	RegisterConfigFieldTacqEnum3us RegisterConfigFieldTacqEnumType = 0x0

	// RegisterConfigFieldTacqEnum5us 5 us
	RegisterConfigFieldTacqEnum5us RegisterConfigFieldTacqEnumType = 0x1

	// RegisterConfigFieldTacqEnum10us 10 us
	RegisterConfigFieldTacqEnum10us RegisterConfigFieldTacqEnumType = 0x2

	// RegisterConfigFieldTacqEnum15us 15 us
	RegisterConfigFieldTacqEnum15us RegisterConfigFieldTacqEnumType = 0x3

	// RegisterConfigFieldTacqEnum20us 20 us
	RegisterConfigFieldTacqEnum20us RegisterConfigFieldTacqEnumType = 0x4

	// RegisterConfigFieldTacqEnum40us 40 us
	RegisterConfigFieldTacqEnum40us RegisterConfigFieldTacqEnumType = 0x5

	RegisterConfigFieldTacqShift = 16
	RegisterConfigFieldTacqMask  = 0x70000
)

// GetTacq Acquisition time, the time the SAADC uses to sample the input voltage
func (r *RegisterConfigType) GetTacq() RegisterConfigFieldTacqEnumType {
	return RegisterConfigFieldTacqEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldTacqMask) >> RegisterConfigFieldTacqShift)
}

// SetTacq Acquisition time, the time the SAADC uses to sample the input voltage
func (r *RegisterConfigType) SetTacq(value RegisterConfigFieldTacqEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldTacqMask)|(uint32(value)<<RegisterConfigFieldTacqShift))
}

type RegisterConfigFieldModeEnumType bool

const (
	// RegisterConfigFieldModeEnumSe Single-ended, PSELN will be ignored, negative input to SAADC shorted to GND
	RegisterConfigFieldModeEnumSe RegisterConfigFieldModeEnumType = false

	// RegisterConfigFieldModeEnumDiff Differential
	RegisterConfigFieldModeEnumDiff RegisterConfigFieldModeEnumType = true

	RegisterConfigFieldModeShift = 20
	RegisterConfigFieldModeMask  = 0x100000
)

// GetMode Enable differential mode
func (r *RegisterConfigType) GetMode() RegisterConfigFieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldModeMask) != 0
}

// SetMode Enable differential mode
func (r *RegisterConfigType) SetMode(value RegisterConfigFieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldModeMask)
	}
}

type RegisterConfigFieldBurstEnumType bool

const (
	// RegisterConfigFieldBurstEnumDisabled Burst mode is disabled (normal operation)
	RegisterConfigFieldBurstEnumDisabled RegisterConfigFieldBurstEnumType = false

	// RegisterConfigFieldBurstEnumEnabled Burst mode is enabled. SAADC takes 2^OVERSAMPLE number of samples as fast as it can, and sends the average to Data RAM.
	RegisterConfigFieldBurstEnumEnabled RegisterConfigFieldBurstEnumType = true

	RegisterConfigFieldBurstShift = 24
	RegisterConfigFieldBurstMask  = 0x1000000
)

// GetBurst Enable burst mode
func (r *RegisterConfigType) GetBurst() RegisterConfigFieldBurstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldBurstMask) != 0
}

// SetBurst Enable burst mode
func (r *RegisterConfigType) SetBurst(value RegisterConfigFieldBurstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldBurstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldBurstMask)
	}
}

// RegisterLimitType Description cluster: High/low limits for event monitoring of a channel
type RegisterLimitType uint32

func (r *RegisterLimitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLimitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLimitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLimitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLimitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLimitFieldLowShift = 0
	RegisterLimitFieldLowMask  = 0xffff
)

// GetLow Low level limit
func (r *RegisterLimitType) GetLow() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLimitFieldLowMask) >> RegisterLimitFieldLowShift)
}

// SetLow Low level limit
func (r *RegisterLimitType) SetLow(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLimitFieldLowMask)|(uint32(value)<<RegisterLimitFieldLowShift))
}

const (
	RegisterLimitFieldHighShift = 16
	RegisterLimitFieldHighMask  = 0xffff0000
)

// GetHigh High level limit
func (r *RegisterLimitType) GetHigh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLimitFieldHighMask) >> RegisterLimitFieldHighShift)
}

// SetHigh High level limit
func (r *RegisterLimitType) SetHigh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLimitFieldHighMask)|(uint32(value)<<RegisterLimitFieldHighShift))
}

// RegisterPtrType Data pointer
type RegisterPtrType uint32

func (r *RegisterPtrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPtrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPtrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPtrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPtrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPtrFieldPtrShift = 0
	RegisterPtrFieldPtrMask  = 0xffffffff
)

// GetPtr Data pointer
func (r *RegisterPtrType) GetPtr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPtrFieldPtrMask) >> RegisterPtrFieldPtrShift)
}

// SetPtr Data pointer
func (r *RegisterPtrType) SetPtr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPtrFieldPtrMask)|(uint32(value)<<RegisterPtrFieldPtrShift))
}

// RegisterMaxcntType Maximum number of 16-bit samples to be written to output RAM buffer
type RegisterMaxcntType uint32

func (r *RegisterMaxcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMaxcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMaxcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMaxcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMaxcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMaxcntFieldMaxcntShift = 0
	RegisterMaxcntFieldMaxcntMask  = 0x7fff
)

// GetMaxcnt Maximum number of 16-bit samples to be written to output RAM buffer
func (r *RegisterMaxcntType) GetMaxcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMaxcntFieldMaxcntMask) >> RegisterMaxcntFieldMaxcntShift)
}

// SetMaxcnt Maximum number of 16-bit samples to be written to output RAM buffer
func (r *RegisterMaxcntType) SetMaxcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMaxcntFieldMaxcntMask)|(uint32(value)<<RegisterMaxcntFieldMaxcntShift))
}

// RegisterAmountType Number of 16-bit samples written to output RAM buffer since the previous START task
type RegisterAmountType uint32

func (r *RegisterAmountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAmountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAmountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAmountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAmountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAmountFieldAmountShift = 0
	RegisterAmountFieldAmountMask  = 0x7fff
)

// GetAmount Number of 16-bit samples written to output RAM buffer since the previous START task. This register can be read after an END or STOPPED event.
func (r *RegisterAmountType) GetAmount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAmountFieldAmountMask) >> RegisterAmountFieldAmountShift)
}
