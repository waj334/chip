//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package pdm

import (
	"unsafe"
	"volatile"
)

var (
	Pdm = (*_pdm)(unsafe.Pointer(uintptr(0x4001d000)))
)

type _pdm struct {
	Tasksstart    RegisterTasksstartType
	Tasksstop     RegisterTasksstopType
	_             [248]byte
	Eventsstarted RegisterEventsstartedType
	Eventsstopped RegisterEventsstoppedType
	Eventsend     RegisterEventsendType
	_             [500]byte
	Inten         RegisterIntenType
	Intenset      RegisterIntensetType
	Intenclr      RegisterIntenclrType
	_             [500]byte
	Enable        RegisterEnableType
	Pdmclkctrl    RegisterPdmclkctrlType
	Mode          RegisterModeType
	_             [12]byte
	Gainl         RegisterGainlType
	Gainr         RegisterGainrType
	Ratio         RegisterRatioType
	_             [28]byte
	Psel          _subPsel
	_             [24]byte
	Sample        _subSample
}

type _subPsel struct {
	Clk RegisterClkType
	Din RegisterDinType
}

type _subSample struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterMaxcntType
}

// RegisterTasksstartType Starts continuous PDM transfer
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

// SetTasksstart Starts continuous PDM transfer
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Stops PDM transfer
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

// SetTasksstop Stops PDM transfer
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterEventsstartedType PDM transfer has started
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

// GetEventsstarted PDM transfer has started
func (r *RegisterEventsstartedType) GetEventsstarted() RegisterEventsstartedFieldEvents_startedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstartedFieldEventsstartedMask) != 0
}

// SetEventsstarted PDM transfer has started
func (r *RegisterEventsstartedType) SetEventsstarted(value RegisterEventsstartedFieldEvents_startedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstartedFieldEventsstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstartedFieldEventsstartedMask)
	}
}

// RegisterEventsstoppedType PDM transfer has finished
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

// GetEventsstopped PDM transfer has finished
func (r *RegisterEventsstoppedType) GetEventsstopped() RegisterEventsstoppedFieldEvents_stoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstoppedFieldEventsstoppedMask) != 0
}

// SetEventsstopped PDM transfer has finished
func (r *RegisterEventsstoppedType) SetEventsstopped(value RegisterEventsstoppedFieldEvents_stoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstoppedFieldEventsstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstoppedFieldEventsstoppedMask)
	}
}

// RegisterEventsendType The PDM has written the last sample specified by SAMPLE.MAXCNT (or the last sample after a STOP task has been received) to Data RAM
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

// GetEventsend The PDM has written the last sample specified by SAMPLE.MAXCNT (or the last sample after a STOP task has been received) to Data RAM
func (r *RegisterEventsendType) GetEventsend() RegisterEventsendFieldEvents_endEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendFieldEventsendMask) != 0
}

// SetEventsend The PDM has written the last sample specified by SAMPLE.MAXCNT (or the last sample after a STOP task has been received) to Data RAM
func (r *RegisterEventsendType) SetEventsend(value RegisterEventsendFieldEvents_endEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendFieldEventsendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendFieldEventsendMask)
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

type RegisterIntenFieldStoppedEnumType bool

const (
	// RegisterIntenFieldStoppedEnumDisabled Disable
	RegisterIntenFieldStoppedEnumDisabled RegisterIntenFieldStoppedEnumType = false

	// RegisterIntenFieldStoppedEnumEnabled Enable
	RegisterIntenFieldStoppedEnumEnabled RegisterIntenFieldStoppedEnumType = true

	RegisterIntenFieldStoppedShift = 1
	RegisterIntenFieldStoppedMask  = 0x2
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

type RegisterIntenFieldEndEnumType bool

const (
	// RegisterIntenFieldEndEnumDisabled Disable
	RegisterIntenFieldEndEnumDisabled RegisterIntenFieldEndEnumType = false

	// RegisterIntenFieldEndEnumEnabled Enable
	RegisterIntenFieldEndEnumEnabled RegisterIntenFieldEndEnumType = true

	RegisterIntenFieldEndShift = 2
	RegisterIntenFieldEndMask  = 0x4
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

type RegisterIntensetFieldStoppedEnumType bool

const (
	// RegisterIntensetFieldStoppedEnumDisabled Read: Disabled
	RegisterIntensetFieldStoppedEnumDisabled RegisterIntensetFieldStoppedEnumType = false

	// RegisterIntensetFieldStoppedEnumEnabled Read: Enabled
	RegisterIntensetFieldStoppedEnumEnabled RegisterIntensetFieldStoppedEnumType = true

	// RegisterIntensetFieldStoppedEnumSet Enable
	RegisterIntensetFieldStoppedEnumSet RegisterIntensetFieldStoppedEnumType = true

	RegisterIntensetFieldStoppedShift = 1
	RegisterIntensetFieldStoppedMask  = 0x2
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

type RegisterIntensetFieldEndEnumType bool

const (
	// RegisterIntensetFieldEndEnumDisabled Read: Disabled
	RegisterIntensetFieldEndEnumDisabled RegisterIntensetFieldEndEnumType = false

	// RegisterIntensetFieldEndEnumEnabled Read: Enabled
	RegisterIntensetFieldEndEnumEnabled RegisterIntensetFieldEndEnumType = true

	// RegisterIntensetFieldEndEnumSet Enable
	RegisterIntensetFieldEndEnumSet RegisterIntensetFieldEndEnumType = true

	RegisterIntensetFieldEndShift = 2
	RegisterIntensetFieldEndMask  = 0x4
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

type RegisterIntenclrFieldStoppedEnumType bool

const (
	// RegisterIntenclrFieldStoppedEnumDisabled Read: Disabled
	RegisterIntenclrFieldStoppedEnumDisabled RegisterIntenclrFieldStoppedEnumType = false

	// RegisterIntenclrFieldStoppedEnumEnabled Read: Enabled
	RegisterIntenclrFieldStoppedEnumEnabled RegisterIntenclrFieldStoppedEnumType = true

	// RegisterIntenclrFieldStoppedEnumClear Disable
	RegisterIntenclrFieldStoppedEnumClear RegisterIntenclrFieldStoppedEnumType = true

	RegisterIntenclrFieldStoppedShift = 1
	RegisterIntenclrFieldStoppedMask  = 0x2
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

type RegisterIntenclrFieldEndEnumType bool

const (
	// RegisterIntenclrFieldEndEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndEnumDisabled RegisterIntenclrFieldEndEnumType = false

	// RegisterIntenclrFieldEndEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndEnumEnabled RegisterIntenclrFieldEndEnumType = true

	// RegisterIntenclrFieldEndEnumClear Disable
	RegisterIntenclrFieldEndEnumClear RegisterIntenclrFieldEndEnumType = true

	RegisterIntenclrFieldEndShift = 2
	RegisterIntenclrFieldEndMask  = 0x4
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

// RegisterEnableType PDM module enable register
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

// GetEnable Enable or disable PDM module
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) != 0
}

// SetEnable Enable or disable PDM module
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnableFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)
	}
}

// RegisterPdmclkctrlType PDM clock generator control
type RegisterPdmclkctrlType uint32

func (r *RegisterPdmclkctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPdmclkctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPdmclkctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPdmclkctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPdmclkctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPdmclkctrlFieldFreqEnumType uint32

const (
	// RegisterPdmclkctrlFieldFreqEnum1000k PDM_CLK = 32 MHz / 32 = 1.000 MHz
	RegisterPdmclkctrlFieldFreqEnum1000k RegisterPdmclkctrlFieldFreqEnumType = 0x8000000

	// RegisterPdmclkctrlFieldFreqEnumDefault PDM_CLK = 32 MHz / 31 = 1.032 MHz. Nominal clock for RATIO=Ratio64.
	RegisterPdmclkctrlFieldFreqEnumDefault RegisterPdmclkctrlFieldFreqEnumType = 0x8400000

	// RegisterPdmclkctrlFieldFreqEnum1067k PDM_CLK = 32 MHz / 30 = 1.067 MHz
	RegisterPdmclkctrlFieldFreqEnum1067k RegisterPdmclkctrlFieldFreqEnumType = 0x8800000

	// RegisterPdmclkctrlFieldFreqEnum1231k PDM_CLK = 32 MHz / 26 = 1.231 MHz
	RegisterPdmclkctrlFieldFreqEnum1231k RegisterPdmclkctrlFieldFreqEnumType = 0x9800000

	// RegisterPdmclkctrlFieldFreqEnum1280k PDM_CLK = 32 MHz / 25 = 1.280 MHz. Nominal clock for RATIO=Ratio80.
	RegisterPdmclkctrlFieldFreqEnum1280k RegisterPdmclkctrlFieldFreqEnumType = 0xa000000

	// RegisterPdmclkctrlFieldFreqEnum1333k PDM_CLK = 32 MHz / 24 = 1.333 MHz
	RegisterPdmclkctrlFieldFreqEnum1333k RegisterPdmclkctrlFieldFreqEnumType = 0xa800000

	RegisterPdmclkctrlFieldFreqShift = 0
	RegisterPdmclkctrlFieldFreqMask  = 0xffffffff
)

// GetFreq PDM_CLK frequency configuration
func (r *RegisterPdmclkctrlType) GetFreq() RegisterPdmclkctrlFieldFreqEnumType {
	return RegisterPdmclkctrlFieldFreqEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPdmclkctrlFieldFreqMask) >> RegisterPdmclkctrlFieldFreqShift)
}

// SetFreq PDM_CLK frequency configuration
func (r *RegisterPdmclkctrlType) SetFreq(value RegisterPdmclkctrlFieldFreqEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdmclkctrlFieldFreqMask)|(uint32(value)<<RegisterPdmclkctrlFieldFreqShift))
}

// RegisterModeType Defines the routing of the connected PDM microphones' signals
type RegisterModeType uint32

func (r *RegisterModeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterModeFieldOperationEnumType bool

const (
	// RegisterModeFieldOperationEnumStereo Sample and store one pair (left + right) of 16-bit samples per RAM word R=[31:16]; L=[15:0]
	RegisterModeFieldOperationEnumStereo RegisterModeFieldOperationEnumType = false

	// RegisterModeFieldOperationEnumMono Sample and store two successive left samples (16 bits each) per RAM word L1=[31:16]; L0=[15:0]
	RegisterModeFieldOperationEnumMono RegisterModeFieldOperationEnumType = true

	RegisterModeFieldOperationShift = 0
	RegisterModeFieldOperationMask  = 0x1
)

// GetOperation Mono or stereo operation
func (r *RegisterModeType) GetOperation() RegisterModeFieldOperationEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldOperationMask) != 0
}

// SetOperation Mono or stereo operation
func (r *RegisterModeType) SetOperation(value RegisterModeFieldOperationEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldOperationMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldOperationMask)
	}
}

type RegisterModeFieldEdgeEnumType bool

const (
	// RegisterModeFieldEdgeEnumLeftfalling Left (or mono) is sampled on falling edge of PDM_CLK
	RegisterModeFieldEdgeEnumLeftfalling RegisterModeFieldEdgeEnumType = false

	// RegisterModeFieldEdgeEnumLeftrising Left (or mono) is sampled on rising edge of PDM_CLK
	RegisterModeFieldEdgeEnumLeftrising RegisterModeFieldEdgeEnumType = true

	RegisterModeFieldEdgeShift = 1
	RegisterModeFieldEdgeMask  = 0x2
)

// GetEdge Defines on which PDM_CLK edge left (or mono) is sampled
func (r *RegisterModeType) GetEdge() RegisterModeFieldEdgeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldEdgeMask) != 0
}

// SetEdge Defines on which PDM_CLK edge left (or mono) is sampled
func (r *RegisterModeType) SetEdge(value RegisterModeFieldEdgeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldEdgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldEdgeMask)
	}
}

// RegisterGainlType Left output gain adjustment
type RegisterGainlType uint32

func (r *RegisterGainlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGainlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGainlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGainlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGainlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGainlFieldGainlEnumType uint8

const (
	// RegisterGainlFieldGainlEnumMingain -20 dB gain adjustment (minimum)
	RegisterGainlFieldGainlEnumMingain RegisterGainlFieldGainlEnumType = 0x0

	// RegisterGainlFieldGainlEnumDefaultgain 0 dB gain adjustment
	RegisterGainlFieldGainlEnumDefaultgain RegisterGainlFieldGainlEnumType = 0x28

	// RegisterGainlFieldGainlEnumMaxgain +20 dB gain adjustment (maximum)
	RegisterGainlFieldGainlEnumMaxgain RegisterGainlFieldGainlEnumType = 0x50

	RegisterGainlFieldGainlShift = 0
	RegisterGainlFieldGainlMask  = 0x7f
)

// GetGainl Left output gain adjustment, in 0.5 dB steps, around the default module gain (see electrical parameters) 0x00 -20 dB gain adjust 0x01 -19.5 dB gain adjust (...) 0x27 -0.5 dB gain adjust 0x28 0 dB gain adjust 0x29 +0.5 dB gain adjust (...) 0x4F +19.5 dB gain adjust 0x50 +20 dB gain adjust
func (r *RegisterGainlType) GetGainl() RegisterGainlFieldGainlEnumType {
	return RegisterGainlFieldGainlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGainlFieldGainlMask) >> RegisterGainlFieldGainlShift)
}

// SetGainl Left output gain adjustment, in 0.5 dB steps, around the default module gain (see electrical parameters) 0x00 -20 dB gain adjust 0x01 -19.5 dB gain adjust (...) 0x27 -0.5 dB gain adjust 0x28 0 dB gain adjust 0x29 +0.5 dB gain adjust (...) 0x4F +19.5 dB gain adjust 0x50 +20 dB gain adjust
func (r *RegisterGainlType) SetGainl(value RegisterGainlFieldGainlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGainlFieldGainlMask)|(uint32(value)<<RegisterGainlFieldGainlShift))
}

// RegisterGainrType Right output gain adjustment
type RegisterGainrType uint32

func (r *RegisterGainrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGainrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGainrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGainrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGainrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGainrFieldGainrEnumType uint8

const (
	// RegisterGainrFieldGainrEnumMingain -20 dB gain adjustment (minimum)
	RegisterGainrFieldGainrEnumMingain RegisterGainrFieldGainrEnumType = 0x0

	// RegisterGainrFieldGainrEnumDefaultgain 0 dB gain adjustment
	RegisterGainrFieldGainrEnumDefaultgain RegisterGainrFieldGainrEnumType = 0x28

	// RegisterGainrFieldGainrEnumMaxgain +20 dB gain adjustment (maximum)
	RegisterGainrFieldGainrEnumMaxgain RegisterGainrFieldGainrEnumType = 0x50

	RegisterGainrFieldGainrShift = 0
	RegisterGainrFieldGainrMask  = 0x7f
)

// GetGainr Right output gain adjustment, in 0.5 dB steps, around the default module gain (see electrical parameters)
func (r *RegisterGainrType) GetGainr() RegisterGainrFieldGainrEnumType {
	return RegisterGainrFieldGainrEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGainrFieldGainrMask) >> RegisterGainrFieldGainrShift)
}

// SetGainr Right output gain adjustment, in 0.5 dB steps, around the default module gain (see electrical parameters)
func (r *RegisterGainrType) SetGainr(value RegisterGainrFieldGainrEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGainrFieldGainrMask)|(uint32(value)<<RegisterGainrFieldGainrShift))
}

// RegisterRatioType Selects the ratio between PDM_CLK and output sample rate. Change PDMCLKCTRL accordingly.
type RegisterRatioType uint32

func (r *RegisterRatioType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRatioType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRatioType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRatioType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRatioType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRatioFieldRatioEnumType bool

const (
	// RegisterRatioFieldRatioEnumRatio64 Ratio of 64
	RegisterRatioFieldRatioEnumRatio64 RegisterRatioFieldRatioEnumType = false

	// RegisterRatioFieldRatioEnumRatio80 Ratio of 80
	RegisterRatioFieldRatioEnumRatio80 RegisterRatioFieldRatioEnumType = true

	RegisterRatioFieldRatioShift = 0
	RegisterRatioFieldRatioMask  = 0x1
)

// GetRatio Selects the ratio between PDM_CLK and output sample rate
func (r *RegisterRatioType) GetRatio() RegisterRatioFieldRatioEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRatioFieldRatioMask) != 0
}

// SetRatio Selects the ratio between PDM_CLK and output sample rate
func (r *RegisterRatioType) SetRatio(value RegisterRatioFieldRatioEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRatioFieldRatioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRatioFieldRatioMask)
	}
}

// RegisterClkType Pin number configuration for PDM CLK signal
type RegisterClkType uint32

func (r *RegisterClkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkFieldPinShift = 0
	RegisterClkFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterClkType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldPinMask) >> RegisterClkFieldPinShift)
}

// SetPin Pin number
func (r *RegisterClkType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldPinMask)|(uint32(value)<<RegisterClkFieldPinShift))
}

const (
	RegisterClkFieldPortShift = 5
	RegisterClkFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterClkType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterClkType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldPortMask)
	}
}

type RegisterClkFieldConnectEnumType bool

const (
	// RegisterClkFieldConnectEnumDisconnected Disconnect
	RegisterClkFieldConnectEnumDisconnected RegisterClkFieldConnectEnumType = true

	// RegisterClkFieldConnectEnumConnected Connect
	RegisterClkFieldConnectEnumConnected RegisterClkFieldConnectEnumType = false

	RegisterClkFieldConnectShift = 31
	RegisterClkFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterClkType) GetConnect() RegisterClkFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterClkType) SetConnect(value RegisterClkFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldConnectMask)
	}
}

// RegisterDinType Pin number configuration for PDM DIN signal
type RegisterDinType uint32

func (r *RegisterDinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDinFieldPinShift = 0
	RegisterDinFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterDinType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinFieldPinMask) >> RegisterDinFieldPinShift)
}

// SetPin Pin number
func (r *RegisterDinType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinFieldPinMask)|(uint32(value)<<RegisterDinFieldPinShift))
}

const (
	RegisterDinFieldPortShift = 5
	RegisterDinFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterDinType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDinFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterDinType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDinFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDinFieldPortMask)
	}
}

type RegisterDinFieldConnectEnumType bool

const (
	// RegisterDinFieldConnectEnumDisconnected Disconnect
	RegisterDinFieldConnectEnumDisconnected RegisterDinFieldConnectEnumType = true

	// RegisterDinFieldConnectEnumConnected Connect
	RegisterDinFieldConnectEnumConnected RegisterDinFieldConnectEnumType = false

	RegisterDinFieldConnectShift = 31
	RegisterDinFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterDinType) GetConnect() RegisterDinFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDinFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterDinType) SetConnect(value RegisterDinFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDinFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDinFieldConnectMask)
	}
}

// RegisterPtrType RAM address pointer to write samples to with EasyDMA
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
	RegisterPtrFieldSampleptrShift = 0
	RegisterPtrFieldSampleptrMask  = 0xffffffff
)

// GetSampleptr Address to write PDM samples to over DMA
func (r *RegisterPtrType) GetSampleptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPtrFieldSampleptrMask) >> RegisterPtrFieldSampleptrShift)
}

// SetSampleptr Address to write PDM samples to over DMA
func (r *RegisterPtrType) SetSampleptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPtrFieldSampleptrMask)|(uint32(value)<<RegisterPtrFieldSampleptrShift))
}

// RegisterMaxcntType Number of samples to allocate memory for in EasyDMA mode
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
	RegisterMaxcntFieldBuffsizeShift = 0
	RegisterMaxcntFieldBuffsizeMask  = 0x7fff
)

// GetBuffsize Length of DMA RAM allocation in number of samples
func (r *RegisterMaxcntType) GetBuffsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMaxcntFieldBuffsizeMask) >> RegisterMaxcntFieldBuffsizeShift)
}

// SetBuffsize Length of DMA RAM allocation in number of samples
func (r *RegisterMaxcntType) SetBuffsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMaxcntFieldBuffsizeMask)|(uint32(value)<<RegisterMaxcntFieldBuffsizeShift))
}
