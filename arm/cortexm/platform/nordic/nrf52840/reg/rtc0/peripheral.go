//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package rtc0

import (
	"unsafe"
	"volatile"
)

var (
	Rtc0 = (*_rtc0)(unsafe.Pointer(uintptr(0x4000b000)))
	Rtc1 = (*_rtc0)(unsafe.Pointer(uintptr(0x40011000)))
	Rtc2 = (*_rtc0)(unsafe.Pointer(uintptr(0x40024000)))

	Instances = [3]*_rtc0{
		Rtc0,
		Rtc1,
		Rtc2,
	}
)

type _rtc0 struct {
	Tasksstart      RegisterTasksstartType
	Tasksstop       RegisterTasksstopType
	Tasksclear      RegisterTasksclearType
	Taskstrigovrflw RegisterTaskstrigovrflwType
	_               [240]byte
	Eventstick      RegisterEventstickType
	Eventsovrflw    RegisterEventsovrflwType
	_               [56]byte
	Eventscompare   [4]RegisterEventscompareType
	_               [436]byte
	Intenset        RegisterIntensetType
	Intenclr        RegisterIntenclrType
	_               [52]byte
	Evten           RegisterEvtenType
	Evtenset        RegisterEvtensetType
	Evtenclr        RegisterEvtenclrType
	_               [440]byte
	Counter         RegisterCounterType
	Prescaler       RegisterPrescalerType
	_               [52]byte
	Cc              [4]RegisterCcType
}

// RegisterTasksstartType Start RTC COUNTER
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

// SetTasksstart Start RTC COUNTER
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Stop RTC COUNTER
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

// SetTasksstop Stop RTC COUNTER
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTasksclearType Clear RTC COUNTER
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

// SetTasksclear Clear RTC COUNTER
func (r *RegisterTasksclearType) SetTasksclear(value RegisterTasksclearFieldTasks_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksclearFieldTasksclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksclearFieldTasksclearMask)
	}
}

// RegisterTaskstrigovrflwType Set COUNTER to 0xFFFFF0
type RegisterTaskstrigovrflwType uint32

func (r *RegisterTaskstrigovrflwType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskstrigovrflwType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskstrigovrflwType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskstrigovrflwType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskstrigovrflwType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskstrigovrflwFieldTasks_trigovrflwEnumType bool

const (
	// RegisterTaskstrigovrflwFieldTaskstrigovrflwEnumTrigger Trigger task
	RegisterTaskstrigovrflwFieldTaskstrigovrflwEnumTrigger RegisterTaskstrigovrflwFieldTasks_trigovrflwEnumType = true

	RegisterTaskstrigovrflwFieldTaskstrigovrflwShift = 0
	RegisterTaskstrigovrflwFieldTaskstrigovrflwMask  = 0x1
)

// SetTaskstrigovrflw Set COUNTER to 0xFFFFF0
func (r *RegisterTaskstrigovrflwType) SetTaskstrigovrflw(value RegisterTaskstrigovrflwFieldTasks_trigovrflwEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskstrigovrflwFieldTaskstrigovrflwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskstrigovrflwFieldTaskstrigovrflwMask)
	}
}

// RegisterEventstickType Event on COUNTER increment
type RegisterEventstickType uint32

func (r *RegisterEventstickType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstickType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstickType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstickType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstickType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstickFieldEvents_tickEnumType bool

const (
	// RegisterEventstickFieldEventstickEnumNotgenerated Event not generated
	RegisterEventstickFieldEventstickEnumNotgenerated RegisterEventstickFieldEvents_tickEnumType = false

	// RegisterEventstickFieldEventstickEnumGenerated Event generated
	RegisterEventstickFieldEventstickEnumGenerated RegisterEventstickFieldEvents_tickEnumType = true

	RegisterEventstickFieldEventstickShift = 0
	RegisterEventstickFieldEventstickMask  = 0x1
)

// GetEventstick Event on COUNTER increment
func (r *RegisterEventstickType) GetEventstick() RegisterEventstickFieldEvents_tickEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstickFieldEventstickMask) != 0
}

// SetEventstick Event on COUNTER increment
func (r *RegisterEventstickType) SetEventstick(value RegisterEventstickFieldEvents_tickEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstickFieldEventstickMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstickFieldEventstickMask)
	}
}

// RegisterEventsovrflwType Event on COUNTER overflow
type RegisterEventsovrflwType uint32

func (r *RegisterEventsovrflwType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsovrflwType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsovrflwType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsovrflwType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsovrflwType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsovrflwFieldEvents_ovrflwEnumType bool

const (
	// RegisterEventsovrflwFieldEventsovrflwEnumNotgenerated Event not generated
	RegisterEventsovrflwFieldEventsovrflwEnumNotgenerated RegisterEventsovrflwFieldEvents_ovrflwEnumType = false

	// RegisterEventsovrflwFieldEventsovrflwEnumGenerated Event generated
	RegisterEventsovrflwFieldEventsovrflwEnumGenerated RegisterEventsovrflwFieldEvents_ovrflwEnumType = true

	RegisterEventsovrflwFieldEventsovrflwShift = 0
	RegisterEventsovrflwFieldEventsovrflwMask  = 0x1
)

// GetEventsovrflw Event on COUNTER overflow
func (r *RegisterEventsovrflwType) GetEventsovrflw() RegisterEventsovrflwFieldEvents_ovrflwEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsovrflwFieldEventsovrflwMask) != 0
}

// SetEventsovrflw Event on COUNTER overflow
func (r *RegisterEventsovrflwType) SetEventsovrflw(value RegisterEventsovrflwFieldEvents_ovrflwEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsovrflwFieldEventsovrflwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsovrflwFieldEventsovrflwMask)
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

type RegisterIntensetFieldTickEnumType bool

const (
	// RegisterIntensetFieldTickEnumDisabled Read: Disabled
	RegisterIntensetFieldTickEnumDisabled RegisterIntensetFieldTickEnumType = false

	// RegisterIntensetFieldTickEnumEnabled Read: Enabled
	RegisterIntensetFieldTickEnumEnabled RegisterIntensetFieldTickEnumType = true

	// RegisterIntensetFieldTickEnumSet Enable
	RegisterIntensetFieldTickEnumSet RegisterIntensetFieldTickEnumType = true

	RegisterIntensetFieldTickShift = 0
	RegisterIntensetFieldTickMask  = 0x1
)

// GetTick Write '1' to enable interrupt for event TICK
func (r *RegisterIntensetType) GetTick() RegisterIntensetFieldTickEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTickMask) != 0
}

// SetTick Write '1' to enable interrupt for event TICK
func (r *RegisterIntensetType) SetTick(value RegisterIntensetFieldTickEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTickMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTickMask)
	}
}

type RegisterIntensetFieldOvrflwEnumType bool

const (
	// RegisterIntensetFieldOvrflwEnumDisabled Read: Disabled
	RegisterIntensetFieldOvrflwEnumDisabled RegisterIntensetFieldOvrflwEnumType = false

	// RegisterIntensetFieldOvrflwEnumEnabled Read: Enabled
	RegisterIntensetFieldOvrflwEnumEnabled RegisterIntensetFieldOvrflwEnumType = true

	// RegisterIntensetFieldOvrflwEnumSet Enable
	RegisterIntensetFieldOvrflwEnumSet RegisterIntensetFieldOvrflwEnumType = true

	RegisterIntensetFieldOvrflwShift = 1
	RegisterIntensetFieldOvrflwMask  = 0x2
)

// GetOvrflw Write '1' to enable interrupt for event OVRFLW
func (r *RegisterIntensetType) GetOvrflw() RegisterIntensetFieldOvrflwEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOvrflwMask) != 0
}

// SetOvrflw Write '1' to enable interrupt for event OVRFLW
func (r *RegisterIntensetType) SetOvrflw(value RegisterIntensetFieldOvrflwEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOvrflwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOvrflwMask)
	}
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

type RegisterIntenclrFieldTickEnumType bool

const (
	// RegisterIntenclrFieldTickEnumDisabled Read: Disabled
	RegisterIntenclrFieldTickEnumDisabled RegisterIntenclrFieldTickEnumType = false

	// RegisterIntenclrFieldTickEnumEnabled Read: Enabled
	RegisterIntenclrFieldTickEnumEnabled RegisterIntenclrFieldTickEnumType = true

	// RegisterIntenclrFieldTickEnumClear Disable
	RegisterIntenclrFieldTickEnumClear RegisterIntenclrFieldTickEnumType = true

	RegisterIntenclrFieldTickShift = 0
	RegisterIntenclrFieldTickMask  = 0x1
)

// GetTick Write '1' to disable interrupt for event TICK
func (r *RegisterIntenclrType) GetTick() RegisterIntenclrFieldTickEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTickMask) != 0
}

// SetTick Write '1' to disable interrupt for event TICK
func (r *RegisterIntenclrType) SetTick(value RegisterIntenclrFieldTickEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTickMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTickMask)
	}
}

type RegisterIntenclrFieldOvrflwEnumType bool

const (
	// RegisterIntenclrFieldOvrflwEnumDisabled Read: Disabled
	RegisterIntenclrFieldOvrflwEnumDisabled RegisterIntenclrFieldOvrflwEnumType = false

	// RegisterIntenclrFieldOvrflwEnumEnabled Read: Enabled
	RegisterIntenclrFieldOvrflwEnumEnabled RegisterIntenclrFieldOvrflwEnumType = true

	// RegisterIntenclrFieldOvrflwEnumClear Disable
	RegisterIntenclrFieldOvrflwEnumClear RegisterIntenclrFieldOvrflwEnumType = true

	RegisterIntenclrFieldOvrflwShift = 1
	RegisterIntenclrFieldOvrflwMask  = 0x2
)

// GetOvrflw Write '1' to disable interrupt for event OVRFLW
func (r *RegisterIntenclrType) GetOvrflw() RegisterIntenclrFieldOvrflwEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOvrflwMask) != 0
}

// SetOvrflw Write '1' to disable interrupt for event OVRFLW
func (r *RegisterIntenclrType) SetOvrflw(value RegisterIntenclrFieldOvrflwEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOvrflwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOvrflwMask)
	}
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

// RegisterEvtenType Enable or disable event routing
type RegisterEvtenType uint32

func (r *RegisterEvtenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEvtenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEvtenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEvtenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEvtenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEvtenFieldTickEnumType bool

const (
	// RegisterEvtenFieldTickEnumDisabled Disable
	RegisterEvtenFieldTickEnumDisabled RegisterEvtenFieldTickEnumType = false

	// RegisterEvtenFieldTickEnumEnabled Disable
	RegisterEvtenFieldTickEnumEnabled RegisterEvtenFieldTickEnumType = true

	RegisterEvtenFieldTickShift = 0
	RegisterEvtenFieldTickMask  = 0x1
)

// GetTick Enable or disable event routing for event TICK
func (r *RegisterEvtenType) GetTick() RegisterEvtenFieldTickEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenFieldTickMask) != 0
}

// SetTick Enable or disable event routing for event TICK
func (r *RegisterEvtenType) SetTick(value RegisterEvtenFieldTickEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenFieldTickMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenFieldTickMask)
	}
}

type RegisterEvtenFieldOvrflwEnumType bool

const (
	// RegisterEvtenFieldOvrflwEnumDisabled Disable
	RegisterEvtenFieldOvrflwEnumDisabled RegisterEvtenFieldOvrflwEnumType = false

	// RegisterEvtenFieldOvrflwEnumEnabled Disable
	RegisterEvtenFieldOvrflwEnumEnabled RegisterEvtenFieldOvrflwEnumType = true

	RegisterEvtenFieldOvrflwShift = 1
	RegisterEvtenFieldOvrflwMask  = 0x2
)

// GetOvrflw Enable or disable event routing for event OVRFLW
func (r *RegisterEvtenType) GetOvrflw() RegisterEvtenFieldOvrflwEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenFieldOvrflwMask) != 0
}

// SetOvrflw Enable or disable event routing for event OVRFLW
func (r *RegisterEvtenType) SetOvrflw(value RegisterEvtenFieldOvrflwEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenFieldOvrflwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenFieldOvrflwMask)
	}
}

type RegisterEvtenFieldCompare0EnumType bool

const (
	// RegisterEvtenFieldCompare0EnumDisabled Disable
	RegisterEvtenFieldCompare0EnumDisabled RegisterEvtenFieldCompare0EnumType = false

	// RegisterEvtenFieldCompare0EnumEnabled Disable
	RegisterEvtenFieldCompare0EnumEnabled RegisterEvtenFieldCompare0EnumType = true

	RegisterEvtenFieldCompare0Shift = 16
	RegisterEvtenFieldCompare0Mask  = 0x10000
)

// GetCompare0 Enable or disable event routing for event COMPARE[0]
func (r *RegisterEvtenType) GetCompare0() RegisterEvtenFieldCompare0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenFieldCompare0Mask) != 0
}

// SetCompare0 Enable or disable event routing for event COMPARE[0]
func (r *RegisterEvtenType) SetCompare0(value RegisterEvtenFieldCompare0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenFieldCompare0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenFieldCompare0Mask)
	}
}

type RegisterEvtenFieldCompare1EnumType bool

const (
	// RegisterEvtenFieldCompare1EnumDisabled Disable
	RegisterEvtenFieldCompare1EnumDisabled RegisterEvtenFieldCompare1EnumType = false

	// RegisterEvtenFieldCompare1EnumEnabled Disable
	RegisterEvtenFieldCompare1EnumEnabled RegisterEvtenFieldCompare1EnumType = true

	RegisterEvtenFieldCompare1Shift = 17
	RegisterEvtenFieldCompare1Mask  = 0x20000
)

// GetCompare1 Enable or disable event routing for event COMPARE[1]
func (r *RegisterEvtenType) GetCompare1() RegisterEvtenFieldCompare1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenFieldCompare1Mask) != 0
}

// SetCompare1 Enable or disable event routing for event COMPARE[1]
func (r *RegisterEvtenType) SetCompare1(value RegisterEvtenFieldCompare1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenFieldCompare1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenFieldCompare1Mask)
	}
}

type RegisterEvtenFieldCompare2EnumType bool

const (
	// RegisterEvtenFieldCompare2EnumDisabled Disable
	RegisterEvtenFieldCompare2EnumDisabled RegisterEvtenFieldCompare2EnumType = false

	// RegisterEvtenFieldCompare2EnumEnabled Disable
	RegisterEvtenFieldCompare2EnumEnabled RegisterEvtenFieldCompare2EnumType = true

	RegisterEvtenFieldCompare2Shift = 18
	RegisterEvtenFieldCompare2Mask  = 0x40000
)

// GetCompare2 Enable or disable event routing for event COMPARE[2]
func (r *RegisterEvtenType) GetCompare2() RegisterEvtenFieldCompare2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenFieldCompare2Mask) != 0
}

// SetCompare2 Enable or disable event routing for event COMPARE[2]
func (r *RegisterEvtenType) SetCompare2(value RegisterEvtenFieldCompare2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenFieldCompare2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenFieldCompare2Mask)
	}
}

type RegisterEvtenFieldCompare3EnumType bool

const (
	// RegisterEvtenFieldCompare3EnumDisabled Disable
	RegisterEvtenFieldCompare3EnumDisabled RegisterEvtenFieldCompare3EnumType = false

	// RegisterEvtenFieldCompare3EnumEnabled Disable
	RegisterEvtenFieldCompare3EnumEnabled RegisterEvtenFieldCompare3EnumType = true

	RegisterEvtenFieldCompare3Shift = 19
	RegisterEvtenFieldCompare3Mask  = 0x80000
)

// GetCompare3 Enable or disable event routing for event COMPARE[3]
func (r *RegisterEvtenType) GetCompare3() RegisterEvtenFieldCompare3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenFieldCompare3Mask) != 0
}

// SetCompare3 Enable or disable event routing for event COMPARE[3]
func (r *RegisterEvtenType) SetCompare3(value RegisterEvtenFieldCompare3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenFieldCompare3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenFieldCompare3Mask)
	}
}

// RegisterEvtensetType Enable event routing
type RegisterEvtensetType uint32

func (r *RegisterEvtensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEvtensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEvtensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEvtensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEvtensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEvtensetFieldTickEnumType bool

const (
	// RegisterEvtensetFieldTickEnumDisabled Read: Disabled
	RegisterEvtensetFieldTickEnumDisabled RegisterEvtensetFieldTickEnumType = false

	// RegisterEvtensetFieldTickEnumEnabled Read: Enabled
	RegisterEvtensetFieldTickEnumEnabled RegisterEvtensetFieldTickEnumType = true

	// RegisterEvtensetFieldTickEnumSet Enable
	RegisterEvtensetFieldTickEnumSet RegisterEvtensetFieldTickEnumType = true

	RegisterEvtensetFieldTickShift = 0
	RegisterEvtensetFieldTickMask  = 0x1
)

// GetTick Write '1' to enable event routing for event TICK
func (r *RegisterEvtensetType) GetTick() RegisterEvtensetFieldTickEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtensetFieldTickMask) != 0
}

// SetTick Write '1' to enable event routing for event TICK
func (r *RegisterEvtensetType) SetTick(value RegisterEvtensetFieldTickEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtensetFieldTickMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtensetFieldTickMask)
	}
}

type RegisterEvtensetFieldOvrflwEnumType bool

const (
	// RegisterEvtensetFieldOvrflwEnumDisabled Read: Disabled
	RegisterEvtensetFieldOvrflwEnumDisabled RegisterEvtensetFieldOvrflwEnumType = false

	// RegisterEvtensetFieldOvrflwEnumEnabled Read: Enabled
	RegisterEvtensetFieldOvrflwEnumEnabled RegisterEvtensetFieldOvrflwEnumType = true

	// RegisterEvtensetFieldOvrflwEnumSet Enable
	RegisterEvtensetFieldOvrflwEnumSet RegisterEvtensetFieldOvrflwEnumType = true

	RegisterEvtensetFieldOvrflwShift = 1
	RegisterEvtensetFieldOvrflwMask  = 0x2
)

// GetOvrflw Write '1' to enable event routing for event OVRFLW
func (r *RegisterEvtensetType) GetOvrflw() RegisterEvtensetFieldOvrflwEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtensetFieldOvrflwMask) != 0
}

// SetOvrflw Write '1' to enable event routing for event OVRFLW
func (r *RegisterEvtensetType) SetOvrflw(value RegisterEvtensetFieldOvrflwEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtensetFieldOvrflwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtensetFieldOvrflwMask)
	}
}

type RegisterEvtensetFieldCompare0EnumType bool

const (
	// RegisterEvtensetFieldCompare0EnumDisabled Read: Disabled
	RegisterEvtensetFieldCompare0EnumDisabled RegisterEvtensetFieldCompare0EnumType = false

	// RegisterEvtensetFieldCompare0EnumEnabled Read: Enabled
	RegisterEvtensetFieldCompare0EnumEnabled RegisterEvtensetFieldCompare0EnumType = true

	// RegisterEvtensetFieldCompare0EnumSet Enable
	RegisterEvtensetFieldCompare0EnumSet RegisterEvtensetFieldCompare0EnumType = true

	RegisterEvtensetFieldCompare0Shift = 16
	RegisterEvtensetFieldCompare0Mask  = 0x10000
)

// GetCompare0 Write '1' to enable event routing for event COMPARE[0]
func (r *RegisterEvtensetType) GetCompare0() RegisterEvtensetFieldCompare0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtensetFieldCompare0Mask) != 0
}

// SetCompare0 Write '1' to enable event routing for event COMPARE[0]
func (r *RegisterEvtensetType) SetCompare0(value RegisterEvtensetFieldCompare0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtensetFieldCompare0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtensetFieldCompare0Mask)
	}
}

type RegisterEvtensetFieldCompare1EnumType bool

const (
	// RegisterEvtensetFieldCompare1EnumDisabled Read: Disabled
	RegisterEvtensetFieldCompare1EnumDisabled RegisterEvtensetFieldCompare1EnumType = false

	// RegisterEvtensetFieldCompare1EnumEnabled Read: Enabled
	RegisterEvtensetFieldCompare1EnumEnabled RegisterEvtensetFieldCompare1EnumType = true

	// RegisterEvtensetFieldCompare1EnumSet Enable
	RegisterEvtensetFieldCompare1EnumSet RegisterEvtensetFieldCompare1EnumType = true

	RegisterEvtensetFieldCompare1Shift = 17
	RegisterEvtensetFieldCompare1Mask  = 0x20000
)

// GetCompare1 Write '1' to enable event routing for event COMPARE[1]
func (r *RegisterEvtensetType) GetCompare1() RegisterEvtensetFieldCompare1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtensetFieldCompare1Mask) != 0
}

// SetCompare1 Write '1' to enable event routing for event COMPARE[1]
func (r *RegisterEvtensetType) SetCompare1(value RegisterEvtensetFieldCompare1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtensetFieldCompare1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtensetFieldCompare1Mask)
	}
}

type RegisterEvtensetFieldCompare2EnumType bool

const (
	// RegisterEvtensetFieldCompare2EnumDisabled Read: Disabled
	RegisterEvtensetFieldCompare2EnumDisabled RegisterEvtensetFieldCompare2EnumType = false

	// RegisterEvtensetFieldCompare2EnumEnabled Read: Enabled
	RegisterEvtensetFieldCompare2EnumEnabled RegisterEvtensetFieldCompare2EnumType = true

	// RegisterEvtensetFieldCompare2EnumSet Enable
	RegisterEvtensetFieldCompare2EnumSet RegisterEvtensetFieldCompare2EnumType = true

	RegisterEvtensetFieldCompare2Shift = 18
	RegisterEvtensetFieldCompare2Mask  = 0x40000
)

// GetCompare2 Write '1' to enable event routing for event COMPARE[2]
func (r *RegisterEvtensetType) GetCompare2() RegisterEvtensetFieldCompare2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtensetFieldCompare2Mask) != 0
}

// SetCompare2 Write '1' to enable event routing for event COMPARE[2]
func (r *RegisterEvtensetType) SetCompare2(value RegisterEvtensetFieldCompare2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtensetFieldCompare2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtensetFieldCompare2Mask)
	}
}

type RegisterEvtensetFieldCompare3EnumType bool

const (
	// RegisterEvtensetFieldCompare3EnumDisabled Read: Disabled
	RegisterEvtensetFieldCompare3EnumDisabled RegisterEvtensetFieldCompare3EnumType = false

	// RegisterEvtensetFieldCompare3EnumEnabled Read: Enabled
	RegisterEvtensetFieldCompare3EnumEnabled RegisterEvtensetFieldCompare3EnumType = true

	// RegisterEvtensetFieldCompare3EnumSet Enable
	RegisterEvtensetFieldCompare3EnumSet RegisterEvtensetFieldCompare3EnumType = true

	RegisterEvtensetFieldCompare3Shift = 19
	RegisterEvtensetFieldCompare3Mask  = 0x80000
)

// GetCompare3 Write '1' to enable event routing for event COMPARE[3]
func (r *RegisterEvtensetType) GetCompare3() RegisterEvtensetFieldCompare3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtensetFieldCompare3Mask) != 0
}

// SetCompare3 Write '1' to enable event routing for event COMPARE[3]
func (r *RegisterEvtensetType) SetCompare3(value RegisterEvtensetFieldCompare3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtensetFieldCompare3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtensetFieldCompare3Mask)
	}
}

// RegisterEvtenclrType Disable event routing
type RegisterEvtenclrType uint32

func (r *RegisterEvtenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEvtenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEvtenclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEvtenclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEvtenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEvtenclrFieldTickEnumType bool

const (
	// RegisterEvtenclrFieldTickEnumDisabled Read: Disabled
	RegisterEvtenclrFieldTickEnumDisabled RegisterEvtenclrFieldTickEnumType = false

	// RegisterEvtenclrFieldTickEnumEnabled Read: Enabled
	RegisterEvtenclrFieldTickEnumEnabled RegisterEvtenclrFieldTickEnumType = true

	// RegisterEvtenclrFieldTickEnumClear Disable
	RegisterEvtenclrFieldTickEnumClear RegisterEvtenclrFieldTickEnumType = true

	RegisterEvtenclrFieldTickShift = 0
	RegisterEvtenclrFieldTickMask  = 0x1
)

// GetTick Write '1' to disable event routing for event TICK
func (r *RegisterEvtenclrType) GetTick() RegisterEvtenclrFieldTickEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenclrFieldTickMask) != 0
}

// SetTick Write '1' to disable event routing for event TICK
func (r *RegisterEvtenclrType) SetTick(value RegisterEvtenclrFieldTickEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenclrFieldTickMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenclrFieldTickMask)
	}
}

type RegisterEvtenclrFieldOvrflwEnumType bool

const (
	// RegisterEvtenclrFieldOvrflwEnumDisabled Read: Disabled
	RegisterEvtenclrFieldOvrflwEnumDisabled RegisterEvtenclrFieldOvrflwEnumType = false

	// RegisterEvtenclrFieldOvrflwEnumEnabled Read: Enabled
	RegisterEvtenclrFieldOvrflwEnumEnabled RegisterEvtenclrFieldOvrflwEnumType = true

	// RegisterEvtenclrFieldOvrflwEnumClear Disable
	RegisterEvtenclrFieldOvrflwEnumClear RegisterEvtenclrFieldOvrflwEnumType = true

	RegisterEvtenclrFieldOvrflwShift = 1
	RegisterEvtenclrFieldOvrflwMask  = 0x2
)

// GetOvrflw Write '1' to disable event routing for event OVRFLW
func (r *RegisterEvtenclrType) GetOvrflw() RegisterEvtenclrFieldOvrflwEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenclrFieldOvrflwMask) != 0
}

// SetOvrflw Write '1' to disable event routing for event OVRFLW
func (r *RegisterEvtenclrType) SetOvrflw(value RegisterEvtenclrFieldOvrflwEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenclrFieldOvrflwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenclrFieldOvrflwMask)
	}
}

type RegisterEvtenclrFieldCompare0EnumType bool

const (
	// RegisterEvtenclrFieldCompare0EnumDisabled Read: Disabled
	RegisterEvtenclrFieldCompare0EnumDisabled RegisterEvtenclrFieldCompare0EnumType = false

	// RegisterEvtenclrFieldCompare0EnumEnabled Read: Enabled
	RegisterEvtenclrFieldCompare0EnumEnabled RegisterEvtenclrFieldCompare0EnumType = true

	// RegisterEvtenclrFieldCompare0EnumClear Disable
	RegisterEvtenclrFieldCompare0EnumClear RegisterEvtenclrFieldCompare0EnumType = true

	RegisterEvtenclrFieldCompare0Shift = 16
	RegisterEvtenclrFieldCompare0Mask  = 0x10000
)

// GetCompare0 Write '1' to disable event routing for event COMPARE[0]
func (r *RegisterEvtenclrType) GetCompare0() RegisterEvtenclrFieldCompare0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenclrFieldCompare0Mask) != 0
}

// SetCompare0 Write '1' to disable event routing for event COMPARE[0]
func (r *RegisterEvtenclrType) SetCompare0(value RegisterEvtenclrFieldCompare0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenclrFieldCompare0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenclrFieldCompare0Mask)
	}
}

type RegisterEvtenclrFieldCompare1EnumType bool

const (
	// RegisterEvtenclrFieldCompare1EnumDisabled Read: Disabled
	RegisterEvtenclrFieldCompare1EnumDisabled RegisterEvtenclrFieldCompare1EnumType = false

	// RegisterEvtenclrFieldCompare1EnumEnabled Read: Enabled
	RegisterEvtenclrFieldCompare1EnumEnabled RegisterEvtenclrFieldCompare1EnumType = true

	// RegisterEvtenclrFieldCompare1EnumClear Disable
	RegisterEvtenclrFieldCompare1EnumClear RegisterEvtenclrFieldCompare1EnumType = true

	RegisterEvtenclrFieldCompare1Shift = 17
	RegisterEvtenclrFieldCompare1Mask  = 0x20000
)

// GetCompare1 Write '1' to disable event routing for event COMPARE[1]
func (r *RegisterEvtenclrType) GetCompare1() RegisterEvtenclrFieldCompare1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenclrFieldCompare1Mask) != 0
}

// SetCompare1 Write '1' to disable event routing for event COMPARE[1]
func (r *RegisterEvtenclrType) SetCompare1(value RegisterEvtenclrFieldCompare1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenclrFieldCompare1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenclrFieldCompare1Mask)
	}
}

type RegisterEvtenclrFieldCompare2EnumType bool

const (
	// RegisterEvtenclrFieldCompare2EnumDisabled Read: Disabled
	RegisterEvtenclrFieldCompare2EnumDisabled RegisterEvtenclrFieldCompare2EnumType = false

	// RegisterEvtenclrFieldCompare2EnumEnabled Read: Enabled
	RegisterEvtenclrFieldCompare2EnumEnabled RegisterEvtenclrFieldCompare2EnumType = true

	// RegisterEvtenclrFieldCompare2EnumClear Disable
	RegisterEvtenclrFieldCompare2EnumClear RegisterEvtenclrFieldCompare2EnumType = true

	RegisterEvtenclrFieldCompare2Shift = 18
	RegisterEvtenclrFieldCompare2Mask  = 0x40000
)

// GetCompare2 Write '1' to disable event routing for event COMPARE[2]
func (r *RegisterEvtenclrType) GetCompare2() RegisterEvtenclrFieldCompare2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenclrFieldCompare2Mask) != 0
}

// SetCompare2 Write '1' to disable event routing for event COMPARE[2]
func (r *RegisterEvtenclrType) SetCompare2(value RegisterEvtenclrFieldCompare2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenclrFieldCompare2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenclrFieldCompare2Mask)
	}
}

type RegisterEvtenclrFieldCompare3EnumType bool

const (
	// RegisterEvtenclrFieldCompare3EnumDisabled Read: Disabled
	RegisterEvtenclrFieldCompare3EnumDisabled RegisterEvtenclrFieldCompare3EnumType = false

	// RegisterEvtenclrFieldCompare3EnumEnabled Read: Enabled
	RegisterEvtenclrFieldCompare3EnumEnabled RegisterEvtenclrFieldCompare3EnumType = true

	// RegisterEvtenclrFieldCompare3EnumClear Disable
	RegisterEvtenclrFieldCompare3EnumClear RegisterEvtenclrFieldCompare3EnumType = true

	RegisterEvtenclrFieldCompare3Shift = 19
	RegisterEvtenclrFieldCompare3Mask  = 0x80000
)

// GetCompare3 Write '1' to disable event routing for event COMPARE[3]
func (r *RegisterEvtenclrType) GetCompare3() RegisterEvtenclrFieldCompare3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvtenclrFieldCompare3Mask) != 0
}

// SetCompare3 Write '1' to disable event routing for event COMPARE[3]
func (r *RegisterEvtenclrType) SetCompare3(value RegisterEvtenclrFieldCompare3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvtenclrFieldCompare3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvtenclrFieldCompare3Mask)
	}
}

// RegisterCounterType Current COUNTER value
type RegisterCounterType uint32

func (r *RegisterCounterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCounterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCounterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCounterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCounterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCounterFieldCounterShift = 0
	RegisterCounterFieldCounterMask  = 0xffffff
)

// GetCounter Counter value
func (r *RegisterCounterType) GetCounter() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCounterFieldCounterMask) >> RegisterCounterFieldCounterShift)
}

// RegisterPrescalerType 12 bit prescaler for COUNTER frequency (32768/(PRESCALER+1)). Must be written when RTC is stopped.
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
	RegisterPrescalerFieldPrescalerMask  = 0xfff
)

// GetPrescaler Prescaler value
func (r *RegisterPrescalerType) GetPrescaler() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPrescalerFieldPrescalerMask) >> RegisterPrescalerFieldPrescalerShift)
}

// SetPrescaler Prescaler value
func (r *RegisterPrescalerType) SetPrescaler(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrescalerFieldPrescalerMask)|(uint32(value)<<RegisterPrescalerFieldPrescalerShift))
}

// RegisterCcType Description collection: Compare register n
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
	RegisterCcFieldCompareShift = 0
	RegisterCcFieldCompareMask  = 0xffffff
)

// GetCompare Compare value
func (r *RegisterCcType) GetCompare() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldCompareMask) >> RegisterCcFieldCompareShift)
}

// SetCompare Compare value
func (r *RegisterCcType) SetCompare(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldCompareMask)|(uint32(value)<<RegisterCcFieldCompareShift))
}
