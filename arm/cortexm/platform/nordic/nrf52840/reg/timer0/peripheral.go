//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package timer0

import (
	"unsafe"
	"volatile"
)

var (
	Timer0 = (*_timer0)(unsafe.Pointer(uintptr(0x40008000)))
	Timer1 = (*_timer0)(unsafe.Pointer(uintptr(0x40009000)))
	Timer2 = (*_timer0)(unsafe.Pointer(uintptr(0x4000a000)))
	Timer3 = (*_timer0)(unsafe.Pointer(uintptr(0x4001a000)))
	Timer4 = (*_timer0)(unsafe.Pointer(uintptr(0x4001b000)))

	Instances = [5]*_timer0{
		Timer0,
		Timer1,
		Timer2,
		Timer3,
		Timer4,
	}
)

type _timer0 struct {
	Tasksstart    RegisterTasksstartType
	Tasksstop     RegisterTasksstopType
	Taskscount    RegisterTaskscountType
	Tasksclear    RegisterTasksclearType
	Tasksshutdown RegisterTasksshutdownType
	_             [44]byte
	Taskscapture  [6]RegisterTaskscaptureType
	_             [232]byte
	Eventscompare [6]RegisterEventscompareType
	_             [168]byte
	Shorts        RegisterShortsType
	_             [256]byte
	Intenset      RegisterIntensetType
	Intenclr      RegisterIntenclrType
	_             [504]byte
	Mode          RegisterModeType
	Bitmode       RegisterBitmodeType
	_             [4]byte
	Prescaler     RegisterPrescalerType
	_             [44]byte
	Cc            [6]RegisterCcType
}

// RegisterTasksstartType Start Timer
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

// SetTasksstart Start Timer
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Stop Timer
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

// SetTasksstop Stop Timer
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTaskscountType Increment Timer (Counter mode only)
type RegisterTaskscountType uint32

func (r *RegisterTaskscountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskscountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskscountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskscountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskscountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskscountFieldTasks_countEnumType bool

const (
	// RegisterTaskscountFieldTaskscountEnumTrigger Trigger task
	RegisterTaskscountFieldTaskscountEnumTrigger RegisterTaskscountFieldTasks_countEnumType = true

	RegisterTaskscountFieldTaskscountShift = 0
	RegisterTaskscountFieldTaskscountMask  = 0x1
)

// SetTaskscount Increment Timer (Counter mode only)
func (r *RegisterTaskscountType) SetTaskscount(value RegisterTaskscountFieldTasks_countEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskscountFieldTaskscountMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskscountFieldTaskscountMask)
	}
}

// RegisterTasksclearType Clear time
type RegisterTasksclearType uint32

func (r *RegisterTasksclearType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksclearType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksclearType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksclearType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksclearType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksclearFieldTasks_clearEnumType bool

const (
	// RegisterTasksclearFieldTasksclearEnumTrigger Trigger task
	RegisterTasksclearFieldTasksclearEnumTrigger RegisterTasksclearFieldTasks_clearEnumType = true

	RegisterTasksclearFieldTasksclearShift = 0
	RegisterTasksclearFieldTasksclearMask  = 0x1
)

// SetTasksclear Clear time
func (r *RegisterTasksclearType) SetTasksclear(value RegisterTasksclearFieldTasks_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksclearFieldTasksclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksclearFieldTasksclearMask)
	}
}

// RegisterTasksshutdownType Deprecated register - Shut down timer
type RegisterTasksshutdownType uint32

func (r *RegisterTasksshutdownType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksshutdownType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksshutdownType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksshutdownType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksshutdownType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksshutdownFieldTasks_shutdownEnumType bool

const (
	// RegisterTasksshutdownFieldTasksshutdownEnumTrigger Trigger task
	RegisterTasksshutdownFieldTasksshutdownEnumTrigger RegisterTasksshutdownFieldTasks_shutdownEnumType = true

	RegisterTasksshutdownFieldTasksshutdownShift = 0
	RegisterTasksshutdownFieldTasksshutdownMask  = 0x1
)

// SetTasksshutdown Deprecated field - Shut down timer
func (r *RegisterTasksshutdownType) SetTasksshutdown(value RegisterTasksshutdownFieldTasks_shutdownEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksshutdownFieldTasksshutdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksshutdownFieldTasksshutdownMask)
	}
}

// RegisterTaskscaptureType Description collection: Capture Timer value to CC[n] register
type RegisterTaskscaptureType uint32

func (r *RegisterTaskscaptureType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskscaptureType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskscaptureType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskscaptureType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskscaptureType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskscaptureFieldTasks_captureEnumType bool

const (
	// RegisterTaskscaptureFieldTaskscaptureEnumTrigger Trigger task
	RegisterTaskscaptureFieldTaskscaptureEnumTrigger RegisterTaskscaptureFieldTasks_captureEnumType = true

	RegisterTaskscaptureFieldTaskscaptureShift = 0
	RegisterTaskscaptureFieldTaskscaptureMask  = 0x1
)

// SetTaskscapture Capture Timer value to CC[n] register
func (r *RegisterTaskscaptureType) SetTaskscapture(value RegisterTaskscaptureFieldTasks_captureEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskscaptureFieldTaskscaptureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskscaptureFieldTaskscaptureMask)
	}
}

// RegisterEventscompareType Description collection: Compare event on CC[n] match
type RegisterEventscompareType uint32

func (r *RegisterEventscompareType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventscompareType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventscompareType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventscompareType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventscompareType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventscompareFieldEvents_compareEnumType bool

const (
	// RegisterEventscompareFieldEventscompareEnumNotgenerated Event not generated
	RegisterEventscompareFieldEventscompareEnumNotgenerated RegisterEventscompareFieldEvents_compareEnumType = false

	// RegisterEventscompareFieldEventscompareEnumGenerated Event generated
	RegisterEventscompareFieldEventscompareEnumGenerated RegisterEventscompareFieldEvents_compareEnumType = true

	RegisterEventscompareFieldEventscompareShift = 0
	RegisterEventscompareFieldEventscompareMask  = 0x1
)

// GetEventscompare Compare event on CC[n] match
func (r *RegisterEventscompareType) GetEventscompare() RegisterEventscompareFieldEvents_compareEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventscompareFieldEventscompareMask) != 0
}

// SetEventscompare Compare event on CC[n] match
func (r *RegisterEventscompareType) SetEventscompare(value RegisterEventscompareFieldEvents_compareEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventscompareFieldEventscompareMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventscompareFieldEventscompareMask)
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

type RegisterShortsFieldCompare0_clearEnumType bool

const (
	// RegisterShortsFieldCompare0clearEnumDisabled Disable shortcut
	RegisterShortsFieldCompare0clearEnumDisabled RegisterShortsFieldCompare0_clearEnumType = false

	// RegisterShortsFieldCompare0clearEnumEnabled Enable shortcut
	RegisterShortsFieldCompare0clearEnumEnabled RegisterShortsFieldCompare0_clearEnumType = true

	RegisterShortsFieldCompare0clearShift = 0
	RegisterShortsFieldCompare0clearMask  = 0x1
)

// GetCompare0clear Shortcut between event COMPARE[0] and task CLEAR
func (r *RegisterShortsType) GetCompare0clear() RegisterShortsFieldCompare0_clearEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare0clearMask) != 0
}

// SetCompare0clear Shortcut between event COMPARE[0] and task CLEAR
func (r *RegisterShortsType) SetCompare0clear(value RegisterShortsFieldCompare0_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare0clearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare0clearMask)
	}
}

type RegisterShortsFieldCompare1_clearEnumType bool

const (
	// RegisterShortsFieldCompare1clearEnumDisabled Disable shortcut
	RegisterShortsFieldCompare1clearEnumDisabled RegisterShortsFieldCompare1_clearEnumType = false

	// RegisterShortsFieldCompare1clearEnumEnabled Enable shortcut
	RegisterShortsFieldCompare1clearEnumEnabled RegisterShortsFieldCompare1_clearEnumType = true

	RegisterShortsFieldCompare1clearShift = 1
	RegisterShortsFieldCompare1clearMask  = 0x2
)

// GetCompare1clear Shortcut between event COMPARE[1] and task CLEAR
func (r *RegisterShortsType) GetCompare1clear() RegisterShortsFieldCompare1_clearEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare1clearMask) != 0
}

// SetCompare1clear Shortcut between event COMPARE[1] and task CLEAR
func (r *RegisterShortsType) SetCompare1clear(value RegisterShortsFieldCompare1_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare1clearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare1clearMask)
	}
}

type RegisterShortsFieldCompare2_clearEnumType bool

const (
	// RegisterShortsFieldCompare2clearEnumDisabled Disable shortcut
	RegisterShortsFieldCompare2clearEnumDisabled RegisterShortsFieldCompare2_clearEnumType = false

	// RegisterShortsFieldCompare2clearEnumEnabled Enable shortcut
	RegisterShortsFieldCompare2clearEnumEnabled RegisterShortsFieldCompare2_clearEnumType = true

	RegisterShortsFieldCompare2clearShift = 2
	RegisterShortsFieldCompare2clearMask  = 0x4
)

// GetCompare2clear Shortcut between event COMPARE[2] and task CLEAR
func (r *RegisterShortsType) GetCompare2clear() RegisterShortsFieldCompare2_clearEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare2clearMask) != 0
}

// SetCompare2clear Shortcut between event COMPARE[2] and task CLEAR
func (r *RegisterShortsType) SetCompare2clear(value RegisterShortsFieldCompare2_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare2clearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare2clearMask)
	}
}

type RegisterShortsFieldCompare3_clearEnumType bool

const (
	// RegisterShortsFieldCompare3clearEnumDisabled Disable shortcut
	RegisterShortsFieldCompare3clearEnumDisabled RegisterShortsFieldCompare3_clearEnumType = false

	// RegisterShortsFieldCompare3clearEnumEnabled Enable shortcut
	RegisterShortsFieldCompare3clearEnumEnabled RegisterShortsFieldCompare3_clearEnumType = true

	RegisterShortsFieldCompare3clearShift = 3
	RegisterShortsFieldCompare3clearMask  = 0x8
)

// GetCompare3clear Shortcut between event COMPARE[3] and task CLEAR
func (r *RegisterShortsType) GetCompare3clear() RegisterShortsFieldCompare3_clearEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare3clearMask) != 0
}

// SetCompare3clear Shortcut between event COMPARE[3] and task CLEAR
func (r *RegisterShortsType) SetCompare3clear(value RegisterShortsFieldCompare3_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare3clearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare3clearMask)
	}
}

type RegisterShortsFieldCompare4_clearEnumType bool

const (
	// RegisterShortsFieldCompare4clearEnumDisabled Disable shortcut
	RegisterShortsFieldCompare4clearEnumDisabled RegisterShortsFieldCompare4_clearEnumType = false

	// RegisterShortsFieldCompare4clearEnumEnabled Enable shortcut
	RegisterShortsFieldCompare4clearEnumEnabled RegisterShortsFieldCompare4_clearEnumType = true

	RegisterShortsFieldCompare4clearShift = 4
	RegisterShortsFieldCompare4clearMask  = 0x10
)

// GetCompare4clear Shortcut between event COMPARE[4] and task CLEAR
func (r *RegisterShortsType) GetCompare4clear() RegisterShortsFieldCompare4_clearEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare4clearMask) != 0
}

// SetCompare4clear Shortcut between event COMPARE[4] and task CLEAR
func (r *RegisterShortsType) SetCompare4clear(value RegisterShortsFieldCompare4_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare4clearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare4clearMask)
	}
}

type RegisterShortsFieldCompare5_clearEnumType bool

const (
	// RegisterShortsFieldCompare5clearEnumDisabled Disable shortcut
	RegisterShortsFieldCompare5clearEnumDisabled RegisterShortsFieldCompare5_clearEnumType = false

	// RegisterShortsFieldCompare5clearEnumEnabled Enable shortcut
	RegisterShortsFieldCompare5clearEnumEnabled RegisterShortsFieldCompare5_clearEnumType = true

	RegisterShortsFieldCompare5clearShift = 5
	RegisterShortsFieldCompare5clearMask  = 0x20
)

// GetCompare5clear Shortcut between event COMPARE[5] and task CLEAR
func (r *RegisterShortsType) GetCompare5clear() RegisterShortsFieldCompare5_clearEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare5clearMask) != 0
}

// SetCompare5clear Shortcut between event COMPARE[5] and task CLEAR
func (r *RegisterShortsType) SetCompare5clear(value RegisterShortsFieldCompare5_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare5clearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare5clearMask)
	}
}

type RegisterShortsFieldCompare0_stopEnumType bool

const (
	// RegisterShortsFieldCompare0stopEnumDisabled Disable shortcut
	RegisterShortsFieldCompare0stopEnumDisabled RegisterShortsFieldCompare0_stopEnumType = false

	// RegisterShortsFieldCompare0stopEnumEnabled Enable shortcut
	RegisterShortsFieldCompare0stopEnumEnabled RegisterShortsFieldCompare0_stopEnumType = true

	RegisterShortsFieldCompare0stopShift = 8
	RegisterShortsFieldCompare0stopMask  = 0x100
)

// GetCompare0stop Shortcut between event COMPARE[0] and task STOP
func (r *RegisterShortsType) GetCompare0stop() RegisterShortsFieldCompare0_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare0stopMask) != 0
}

// SetCompare0stop Shortcut between event COMPARE[0] and task STOP
func (r *RegisterShortsType) SetCompare0stop(value RegisterShortsFieldCompare0_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare0stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare0stopMask)
	}
}

type RegisterShortsFieldCompare1_stopEnumType bool

const (
	// RegisterShortsFieldCompare1stopEnumDisabled Disable shortcut
	RegisterShortsFieldCompare1stopEnumDisabled RegisterShortsFieldCompare1_stopEnumType = false

	// RegisterShortsFieldCompare1stopEnumEnabled Enable shortcut
	RegisterShortsFieldCompare1stopEnumEnabled RegisterShortsFieldCompare1_stopEnumType = true

	RegisterShortsFieldCompare1stopShift = 9
	RegisterShortsFieldCompare1stopMask  = 0x200
)

// GetCompare1stop Shortcut between event COMPARE[1] and task STOP
func (r *RegisterShortsType) GetCompare1stop() RegisterShortsFieldCompare1_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare1stopMask) != 0
}

// SetCompare1stop Shortcut between event COMPARE[1] and task STOP
func (r *RegisterShortsType) SetCompare1stop(value RegisterShortsFieldCompare1_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare1stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare1stopMask)
	}
}

type RegisterShortsFieldCompare2_stopEnumType bool

const (
	// RegisterShortsFieldCompare2stopEnumDisabled Disable shortcut
	RegisterShortsFieldCompare2stopEnumDisabled RegisterShortsFieldCompare2_stopEnumType = false

	// RegisterShortsFieldCompare2stopEnumEnabled Enable shortcut
	RegisterShortsFieldCompare2stopEnumEnabled RegisterShortsFieldCompare2_stopEnumType = true

	RegisterShortsFieldCompare2stopShift = 10
	RegisterShortsFieldCompare2stopMask  = 0x400
)

// GetCompare2stop Shortcut between event COMPARE[2] and task STOP
func (r *RegisterShortsType) GetCompare2stop() RegisterShortsFieldCompare2_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare2stopMask) != 0
}

// SetCompare2stop Shortcut between event COMPARE[2] and task STOP
func (r *RegisterShortsType) SetCompare2stop(value RegisterShortsFieldCompare2_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare2stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare2stopMask)
	}
}

type RegisterShortsFieldCompare3_stopEnumType bool

const (
	// RegisterShortsFieldCompare3stopEnumDisabled Disable shortcut
	RegisterShortsFieldCompare3stopEnumDisabled RegisterShortsFieldCompare3_stopEnumType = false

	// RegisterShortsFieldCompare3stopEnumEnabled Enable shortcut
	RegisterShortsFieldCompare3stopEnumEnabled RegisterShortsFieldCompare3_stopEnumType = true

	RegisterShortsFieldCompare3stopShift = 11
	RegisterShortsFieldCompare3stopMask  = 0x800
)

// GetCompare3stop Shortcut between event COMPARE[3] and task STOP
func (r *RegisterShortsType) GetCompare3stop() RegisterShortsFieldCompare3_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare3stopMask) != 0
}

// SetCompare3stop Shortcut between event COMPARE[3] and task STOP
func (r *RegisterShortsType) SetCompare3stop(value RegisterShortsFieldCompare3_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare3stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare3stopMask)
	}
}

type RegisterShortsFieldCompare4_stopEnumType bool

const (
	// RegisterShortsFieldCompare4stopEnumDisabled Disable shortcut
	RegisterShortsFieldCompare4stopEnumDisabled RegisterShortsFieldCompare4_stopEnumType = false

	// RegisterShortsFieldCompare4stopEnumEnabled Enable shortcut
	RegisterShortsFieldCompare4stopEnumEnabled RegisterShortsFieldCompare4_stopEnumType = true

	RegisterShortsFieldCompare4stopShift = 12
	RegisterShortsFieldCompare4stopMask  = 0x1000
)

// GetCompare4stop Shortcut between event COMPARE[4] and task STOP
func (r *RegisterShortsType) GetCompare4stop() RegisterShortsFieldCompare4_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare4stopMask) != 0
}

// SetCompare4stop Shortcut between event COMPARE[4] and task STOP
func (r *RegisterShortsType) SetCompare4stop(value RegisterShortsFieldCompare4_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare4stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare4stopMask)
	}
}

type RegisterShortsFieldCompare5_stopEnumType bool

const (
	// RegisterShortsFieldCompare5stopEnumDisabled Disable shortcut
	RegisterShortsFieldCompare5stopEnumDisabled RegisterShortsFieldCompare5_stopEnumType = false

	// RegisterShortsFieldCompare5stopEnumEnabled Enable shortcut
	RegisterShortsFieldCompare5stopEnumEnabled RegisterShortsFieldCompare5_stopEnumType = true

	RegisterShortsFieldCompare5stopShift = 13
	RegisterShortsFieldCompare5stopMask  = 0x2000
)

// GetCompare5stop Shortcut between event COMPARE[5] and task STOP
func (r *RegisterShortsType) GetCompare5stop() RegisterShortsFieldCompare5_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCompare5stopMask) != 0
}

// SetCompare5stop Shortcut between event COMPARE[5] and task STOP
func (r *RegisterShortsType) SetCompare5stop(value RegisterShortsFieldCompare5_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCompare5stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCompare5stopMask)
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

type RegisterIntensetFieldCompare0EnumType bool

const (
	// RegisterIntensetFieldCompare0EnumDisabled Read: Disabled
	RegisterIntensetFieldCompare0EnumDisabled RegisterIntensetFieldCompare0EnumType = false

	// RegisterIntensetFieldCompare0EnumEnabled Read: Enabled
	RegisterIntensetFieldCompare0EnumEnabled RegisterIntensetFieldCompare0EnumType = true

	// RegisterIntensetFieldCompare0EnumSet Enable
	RegisterIntensetFieldCompare0EnumSet RegisterIntensetFieldCompare0EnumType = true

	RegisterIntensetFieldCompare0Shift = 16
	RegisterIntensetFieldCompare0Mask  = 0x10000
)

// GetCompare0 Write '1' to enable interrupt for event COMPARE[0]
func (r *RegisterIntensetType) GetCompare0() RegisterIntensetFieldCompare0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCompare0Mask) != 0
}

// SetCompare0 Write '1' to enable interrupt for event COMPARE[0]
func (r *RegisterIntensetType) SetCompare0(value RegisterIntensetFieldCompare0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCompare0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCompare0Mask)
	}
}

type RegisterIntensetFieldCompare1EnumType bool

const (
	// RegisterIntensetFieldCompare1EnumDisabled Read: Disabled
	RegisterIntensetFieldCompare1EnumDisabled RegisterIntensetFieldCompare1EnumType = false

	// RegisterIntensetFieldCompare1EnumEnabled Read: Enabled
	RegisterIntensetFieldCompare1EnumEnabled RegisterIntensetFieldCompare1EnumType = true

	// RegisterIntensetFieldCompare1EnumSet Enable
	RegisterIntensetFieldCompare1EnumSet RegisterIntensetFieldCompare1EnumType = true

	RegisterIntensetFieldCompare1Shift = 17
	RegisterIntensetFieldCompare1Mask  = 0x20000
)

// GetCompare1 Write '1' to enable interrupt for event COMPARE[1]
func (r *RegisterIntensetType) GetCompare1() RegisterIntensetFieldCompare1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCompare1Mask) != 0
}

// SetCompare1 Write '1' to enable interrupt for event COMPARE[1]
func (r *RegisterIntensetType) SetCompare1(value RegisterIntensetFieldCompare1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCompare1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCompare1Mask)
	}
}

type RegisterIntensetFieldCompare2EnumType bool

const (
	// RegisterIntensetFieldCompare2EnumDisabled Read: Disabled
	RegisterIntensetFieldCompare2EnumDisabled RegisterIntensetFieldCompare2EnumType = false

	// RegisterIntensetFieldCompare2EnumEnabled Read: Enabled
	RegisterIntensetFieldCompare2EnumEnabled RegisterIntensetFieldCompare2EnumType = true

	// RegisterIntensetFieldCompare2EnumSet Enable
	RegisterIntensetFieldCompare2EnumSet RegisterIntensetFieldCompare2EnumType = true

	RegisterIntensetFieldCompare2Shift = 18
	RegisterIntensetFieldCompare2Mask  = 0x40000
)

// GetCompare2 Write '1' to enable interrupt for event COMPARE[2]
func (r *RegisterIntensetType) GetCompare2() RegisterIntensetFieldCompare2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCompare2Mask) != 0
}

// SetCompare2 Write '1' to enable interrupt for event COMPARE[2]
func (r *RegisterIntensetType) SetCompare2(value RegisterIntensetFieldCompare2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCompare2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCompare2Mask)
	}
}

type RegisterIntensetFieldCompare3EnumType bool

const (
	// RegisterIntensetFieldCompare3EnumDisabled Read: Disabled
	RegisterIntensetFieldCompare3EnumDisabled RegisterIntensetFieldCompare3EnumType = false

	// RegisterIntensetFieldCompare3EnumEnabled Read: Enabled
	RegisterIntensetFieldCompare3EnumEnabled RegisterIntensetFieldCompare3EnumType = true

	// RegisterIntensetFieldCompare3EnumSet Enable
	RegisterIntensetFieldCompare3EnumSet RegisterIntensetFieldCompare3EnumType = true

	RegisterIntensetFieldCompare3Shift = 19
	RegisterIntensetFieldCompare3Mask  = 0x80000
)

// GetCompare3 Write '1' to enable interrupt for event COMPARE[3]
func (r *RegisterIntensetType) GetCompare3() RegisterIntensetFieldCompare3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCompare3Mask) != 0
}

// SetCompare3 Write '1' to enable interrupt for event COMPARE[3]
func (r *RegisterIntensetType) SetCompare3(value RegisterIntensetFieldCompare3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCompare3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCompare3Mask)
	}
}

type RegisterIntensetFieldCompare4EnumType bool

const (
	// RegisterIntensetFieldCompare4EnumDisabled Read: Disabled
	RegisterIntensetFieldCompare4EnumDisabled RegisterIntensetFieldCompare4EnumType = false

	// RegisterIntensetFieldCompare4EnumEnabled Read: Enabled
	RegisterIntensetFieldCompare4EnumEnabled RegisterIntensetFieldCompare4EnumType = true

	// RegisterIntensetFieldCompare4EnumSet Enable
	RegisterIntensetFieldCompare4EnumSet RegisterIntensetFieldCompare4EnumType = true

	RegisterIntensetFieldCompare4Shift = 20
	RegisterIntensetFieldCompare4Mask  = 0x100000
)

// GetCompare4 Write '1' to enable interrupt for event COMPARE[4]
func (r *RegisterIntensetType) GetCompare4() RegisterIntensetFieldCompare4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCompare4Mask) != 0
}

// SetCompare4 Write '1' to enable interrupt for event COMPARE[4]
func (r *RegisterIntensetType) SetCompare4(value RegisterIntensetFieldCompare4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCompare4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCompare4Mask)
	}
}

type RegisterIntensetFieldCompare5EnumType bool

const (
	// RegisterIntensetFieldCompare5EnumDisabled Read: Disabled
	RegisterIntensetFieldCompare5EnumDisabled RegisterIntensetFieldCompare5EnumType = false

	// RegisterIntensetFieldCompare5EnumEnabled Read: Enabled
	RegisterIntensetFieldCompare5EnumEnabled RegisterIntensetFieldCompare5EnumType = true

	// RegisterIntensetFieldCompare5EnumSet Enable
	RegisterIntensetFieldCompare5EnumSet RegisterIntensetFieldCompare5EnumType = true

	RegisterIntensetFieldCompare5Shift = 21
	RegisterIntensetFieldCompare5Mask  = 0x200000
)

// GetCompare5 Write '1' to enable interrupt for event COMPARE[5]
func (r *RegisterIntensetType) GetCompare5() RegisterIntensetFieldCompare5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCompare5Mask) != 0
}

// SetCompare5 Write '1' to enable interrupt for event COMPARE[5]
func (r *RegisterIntensetType) SetCompare5(value RegisterIntensetFieldCompare5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCompare5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCompare5Mask)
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

type RegisterIntenclrFieldCompare0EnumType bool

const (
	// RegisterIntenclrFieldCompare0EnumDisabled Read: Disabled
	RegisterIntenclrFieldCompare0EnumDisabled RegisterIntenclrFieldCompare0EnumType = false

	// RegisterIntenclrFieldCompare0EnumEnabled Read: Enabled
	RegisterIntenclrFieldCompare0EnumEnabled RegisterIntenclrFieldCompare0EnumType = true

	// RegisterIntenclrFieldCompare0EnumClear Disable
	RegisterIntenclrFieldCompare0EnumClear RegisterIntenclrFieldCompare0EnumType = true

	RegisterIntenclrFieldCompare0Shift = 16
	RegisterIntenclrFieldCompare0Mask  = 0x10000
)

// GetCompare0 Write '1' to disable interrupt for event COMPARE[0]
func (r *RegisterIntenclrType) GetCompare0() RegisterIntenclrFieldCompare0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCompare0Mask) != 0
}

// SetCompare0 Write '1' to disable interrupt for event COMPARE[0]
func (r *RegisterIntenclrType) SetCompare0(value RegisterIntenclrFieldCompare0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCompare0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCompare0Mask)
	}
}

type RegisterIntenclrFieldCompare1EnumType bool

const (
	// RegisterIntenclrFieldCompare1EnumDisabled Read: Disabled
	RegisterIntenclrFieldCompare1EnumDisabled RegisterIntenclrFieldCompare1EnumType = false

	// RegisterIntenclrFieldCompare1EnumEnabled Read: Enabled
	RegisterIntenclrFieldCompare1EnumEnabled RegisterIntenclrFieldCompare1EnumType = true

	// RegisterIntenclrFieldCompare1EnumClear Disable
	RegisterIntenclrFieldCompare1EnumClear RegisterIntenclrFieldCompare1EnumType = true

	RegisterIntenclrFieldCompare1Shift = 17
	RegisterIntenclrFieldCompare1Mask  = 0x20000
)

// GetCompare1 Write '1' to disable interrupt for event COMPARE[1]
func (r *RegisterIntenclrType) GetCompare1() RegisterIntenclrFieldCompare1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCompare1Mask) != 0
}

// SetCompare1 Write '1' to disable interrupt for event COMPARE[1]
func (r *RegisterIntenclrType) SetCompare1(value RegisterIntenclrFieldCompare1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCompare1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCompare1Mask)
	}
}

type RegisterIntenclrFieldCompare2EnumType bool

const (
	// RegisterIntenclrFieldCompare2EnumDisabled Read: Disabled
	RegisterIntenclrFieldCompare2EnumDisabled RegisterIntenclrFieldCompare2EnumType = false

	// RegisterIntenclrFieldCompare2EnumEnabled Read: Enabled
	RegisterIntenclrFieldCompare2EnumEnabled RegisterIntenclrFieldCompare2EnumType = true

	// RegisterIntenclrFieldCompare2EnumClear Disable
	RegisterIntenclrFieldCompare2EnumClear RegisterIntenclrFieldCompare2EnumType = true

	RegisterIntenclrFieldCompare2Shift = 18
	RegisterIntenclrFieldCompare2Mask  = 0x40000
)

// GetCompare2 Write '1' to disable interrupt for event COMPARE[2]
func (r *RegisterIntenclrType) GetCompare2() RegisterIntenclrFieldCompare2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCompare2Mask) != 0
}

// SetCompare2 Write '1' to disable interrupt for event COMPARE[2]
func (r *RegisterIntenclrType) SetCompare2(value RegisterIntenclrFieldCompare2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCompare2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCompare2Mask)
	}
}

type RegisterIntenclrFieldCompare3EnumType bool

const (
	// RegisterIntenclrFieldCompare3EnumDisabled Read: Disabled
	RegisterIntenclrFieldCompare3EnumDisabled RegisterIntenclrFieldCompare3EnumType = false

	// RegisterIntenclrFieldCompare3EnumEnabled Read: Enabled
	RegisterIntenclrFieldCompare3EnumEnabled RegisterIntenclrFieldCompare3EnumType = true

	// RegisterIntenclrFieldCompare3EnumClear Disable
	RegisterIntenclrFieldCompare3EnumClear RegisterIntenclrFieldCompare3EnumType = true

	RegisterIntenclrFieldCompare3Shift = 19
	RegisterIntenclrFieldCompare3Mask  = 0x80000
)

// GetCompare3 Write '1' to disable interrupt for event COMPARE[3]
func (r *RegisterIntenclrType) GetCompare3() RegisterIntenclrFieldCompare3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCompare3Mask) != 0
}

// SetCompare3 Write '1' to disable interrupt for event COMPARE[3]
func (r *RegisterIntenclrType) SetCompare3(value RegisterIntenclrFieldCompare3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCompare3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCompare3Mask)
	}
}

type RegisterIntenclrFieldCompare4EnumType bool

const (
	// RegisterIntenclrFieldCompare4EnumDisabled Read: Disabled
	RegisterIntenclrFieldCompare4EnumDisabled RegisterIntenclrFieldCompare4EnumType = false

	// RegisterIntenclrFieldCompare4EnumEnabled Read: Enabled
	RegisterIntenclrFieldCompare4EnumEnabled RegisterIntenclrFieldCompare4EnumType = true

	// RegisterIntenclrFieldCompare4EnumClear Disable
	RegisterIntenclrFieldCompare4EnumClear RegisterIntenclrFieldCompare4EnumType = true

	RegisterIntenclrFieldCompare4Shift = 20
	RegisterIntenclrFieldCompare4Mask  = 0x100000
)

// GetCompare4 Write '1' to disable interrupt for event COMPARE[4]
func (r *RegisterIntenclrType) GetCompare4() RegisterIntenclrFieldCompare4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCompare4Mask) != 0
}

// SetCompare4 Write '1' to disable interrupt for event COMPARE[4]
func (r *RegisterIntenclrType) SetCompare4(value RegisterIntenclrFieldCompare4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCompare4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCompare4Mask)
	}
}

type RegisterIntenclrFieldCompare5EnumType bool

const (
	// RegisterIntenclrFieldCompare5EnumDisabled Read: Disabled
	RegisterIntenclrFieldCompare5EnumDisabled RegisterIntenclrFieldCompare5EnumType = false

	// RegisterIntenclrFieldCompare5EnumEnabled Read: Enabled
	RegisterIntenclrFieldCompare5EnumEnabled RegisterIntenclrFieldCompare5EnumType = true

	// RegisterIntenclrFieldCompare5EnumClear Disable
	RegisterIntenclrFieldCompare5EnumClear RegisterIntenclrFieldCompare5EnumType = true

	RegisterIntenclrFieldCompare5Shift = 21
	RegisterIntenclrFieldCompare5Mask  = 0x200000
)

// GetCompare5 Write '1' to disable interrupt for event COMPARE[5]
func (r *RegisterIntenclrType) GetCompare5() RegisterIntenclrFieldCompare5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCompare5Mask) != 0
}

// SetCompare5 Write '1' to disable interrupt for event COMPARE[5]
func (r *RegisterIntenclrType) SetCompare5(value RegisterIntenclrFieldCompare5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCompare5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCompare5Mask)
	}
}

// RegisterModeType Timer mode selection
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

type RegisterModeFieldModeEnumType uint8

const (
	// RegisterModeFieldModeEnumTimer Select Timer mode
	RegisterModeFieldModeEnumTimer RegisterModeFieldModeEnumType = 0x0

	// RegisterModeFieldModeEnumCounter Deprecated enumerator - Select Counter mode
	RegisterModeFieldModeEnumCounter RegisterModeFieldModeEnumType = 0x1

	// RegisterModeFieldModeEnumLowpowercounter Select Low Power Counter mode
	RegisterModeFieldModeEnumLowpowercounter RegisterModeFieldModeEnumType = 0x2

	RegisterModeFieldModeShift = 0
	RegisterModeFieldModeMask  = 0x3
)

// GetMode Timer mode
func (r *RegisterModeType) GetMode() RegisterModeFieldModeEnumType {
	return RegisterModeFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode Timer mode
func (r *RegisterModeType) SetMode(value RegisterModeFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

// RegisterBitmodeType Configure the number of bits used by the TIMER
type RegisterBitmodeType uint32

func (r *RegisterBitmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBitmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBitmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBitmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBitmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterBitmodeFieldBitmodeEnumType uint8

const (
	// RegisterBitmodeFieldBitmodeEnum16bit 16 bit timer bit width
	RegisterBitmodeFieldBitmodeEnum16bit RegisterBitmodeFieldBitmodeEnumType = 0x0

	// RegisterBitmodeFieldBitmodeEnum08bit 8 bit timer bit width
	RegisterBitmodeFieldBitmodeEnum08bit RegisterBitmodeFieldBitmodeEnumType = 0x1

	// RegisterBitmodeFieldBitmodeEnum24bit 24 bit timer bit width
	RegisterBitmodeFieldBitmodeEnum24bit RegisterBitmodeFieldBitmodeEnumType = 0x2

	// RegisterBitmodeFieldBitmodeEnum32bit 32 bit timer bit width
	RegisterBitmodeFieldBitmodeEnum32bit RegisterBitmodeFieldBitmodeEnumType = 0x3

	RegisterBitmodeFieldBitmodeShift = 0
	RegisterBitmodeFieldBitmodeMask  = 0x3
)

// GetBitmode Timer bit width
func (r *RegisterBitmodeType) GetBitmode() RegisterBitmodeFieldBitmodeEnumType {
	return RegisterBitmodeFieldBitmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBitmodeFieldBitmodeMask) >> RegisterBitmodeFieldBitmodeShift)
}

// SetBitmode Timer bit width
func (r *RegisterBitmodeType) SetBitmode(value RegisterBitmodeFieldBitmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBitmodeFieldBitmodeMask)|(uint32(value)<<RegisterBitmodeFieldBitmodeShift))
}

// RegisterPrescalerType Timer prescaler register
type RegisterPrescalerType uint32

func (r *RegisterPrescalerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrescalerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrescalerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrescalerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrescalerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrescalerFieldPrescalerShift = 0
	RegisterPrescalerFieldPrescalerMask  = 0xf
)

// GetPrescaler Prescaler value
func (r *RegisterPrescalerType) GetPrescaler() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrescalerFieldPrescalerMask) >> RegisterPrescalerFieldPrescalerShift)
}

// SetPrescaler Prescaler value
func (r *RegisterPrescalerType) SetPrescaler(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrescalerFieldPrescalerMask)|(uint32(value)<<RegisterPrescalerFieldPrescalerShift))
}

// RegisterCcType Description collection: Capture/Compare register n
type RegisterCcType uint32

func (r *RegisterCcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcFieldCcShift = 0
	RegisterCcFieldCcMask  = 0xffffffff
)

// GetCc Capture/Compare value
func (r *RegisterCcType) GetCc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldCcMask) >> RegisterCcFieldCcShift)
}

// SetCc Capture/Compare value
func (r *RegisterCcType) SetCc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldCcMask)|(uint32(value)<<RegisterCcFieldCcShift))
}
