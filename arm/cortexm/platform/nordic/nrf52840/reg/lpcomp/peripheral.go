//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package lpcomp

import (
	"unsafe"
	"volatile"
)

var (
	Lpcomp = (*_lpcomp)(unsafe.Pointer(uintptr(0x40013000)))
)

type _lpcomp struct {
	Tasksstart  RegisterTasksstartType
	Tasksstop   RegisterTasksstopType
	Taskssample RegisterTaskssampleType
	_           [244]byte
	Eventsready RegisterEventsreadyType
	Eventsdown  RegisterEventsdownType
	Eventsup    RegisterEventsupType
	Eventscross RegisterEventscrossType
	_           [240]byte
	Shorts      RegisterShortsType
	_           [256]byte
	Intenset    RegisterIntensetType
	Intenclr    RegisterIntenclrType
	_           [244]byte
	Result      RegisterResultType
	_           [252]byte
	Enable      RegisterEnableType
	Psel        RegisterPselType
	Refsel      RegisterRefselType
	Extrefsel   RegisterExtrefselType
	_           [16]byte
	Anadetect   RegisterAnadetectType
	_           [20]byte
	Hyst        RegisterHystType
}

// RegisterTasksstartType Start comparator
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

// SetTasksstart Start comparator
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Stop comparator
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

// SetTasksstop Stop comparator
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTaskssampleType Sample comparator value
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

// SetTaskssample Sample comparator value
func (r *RegisterTaskssampleType) SetTaskssample(value RegisterTaskssampleFieldTasks_sampleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskssampleFieldTaskssampleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskssampleFieldTaskssampleMask)
	}
}

// RegisterEventsreadyType LPCOMP is ready and output is valid
type RegisterEventsreadyType uint32

func (r *RegisterEventsreadyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsreadyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsreadyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsreadyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsreadyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsreadyFieldEvents_readyEnumType bool

const (
	// RegisterEventsreadyFieldEventsreadyEnumNotgenerated Event not generated
	RegisterEventsreadyFieldEventsreadyEnumNotgenerated RegisterEventsreadyFieldEvents_readyEnumType = false

	// RegisterEventsreadyFieldEventsreadyEnumGenerated Event generated
	RegisterEventsreadyFieldEventsreadyEnumGenerated RegisterEventsreadyFieldEvents_readyEnumType = true

	RegisterEventsreadyFieldEventsreadyShift = 0
	RegisterEventsreadyFieldEventsreadyMask  = 0x1
)

// GetEventsready LPCOMP is ready and output is valid
func (r *RegisterEventsreadyType) GetEventsready() RegisterEventsreadyFieldEvents_readyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsreadyFieldEventsreadyMask) != 0
}

// SetEventsready LPCOMP is ready and output is valid
func (r *RegisterEventsreadyType) SetEventsready(value RegisterEventsreadyFieldEvents_readyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsreadyFieldEventsreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsreadyFieldEventsreadyMask)
	}
}

// RegisterEventsdownType Downward crossing
type RegisterEventsdownType uint32

func (r *RegisterEventsdownType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsdownType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsdownType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsdownType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsdownType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsdownFieldEvents_downEnumType bool

const (
	// RegisterEventsdownFieldEventsdownEnumNotgenerated Event not generated
	RegisterEventsdownFieldEventsdownEnumNotgenerated RegisterEventsdownFieldEvents_downEnumType = false

	// RegisterEventsdownFieldEventsdownEnumGenerated Event generated
	RegisterEventsdownFieldEventsdownEnumGenerated RegisterEventsdownFieldEvents_downEnumType = true

	RegisterEventsdownFieldEventsdownShift = 0
	RegisterEventsdownFieldEventsdownMask  = 0x1
)

// GetEventsdown Downward crossing
func (r *RegisterEventsdownType) GetEventsdown() RegisterEventsdownFieldEvents_downEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsdownFieldEventsdownMask) != 0
}

// SetEventsdown Downward crossing
func (r *RegisterEventsdownType) SetEventsdown(value RegisterEventsdownFieldEvents_downEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsdownFieldEventsdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsdownFieldEventsdownMask)
	}
}

// RegisterEventsupType Upward crossing
type RegisterEventsupType uint32

func (r *RegisterEventsupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsupFieldEvents_upEnumType bool

const (
	// RegisterEventsupFieldEventsupEnumNotgenerated Event not generated
	RegisterEventsupFieldEventsupEnumNotgenerated RegisterEventsupFieldEvents_upEnumType = false

	// RegisterEventsupFieldEventsupEnumGenerated Event generated
	RegisterEventsupFieldEventsupEnumGenerated RegisterEventsupFieldEvents_upEnumType = true

	RegisterEventsupFieldEventsupShift = 0
	RegisterEventsupFieldEventsupMask  = 0x1
)

// GetEventsup Upward crossing
func (r *RegisterEventsupType) GetEventsup() RegisterEventsupFieldEvents_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsupFieldEventsupMask) != 0
}

// SetEventsup Upward crossing
func (r *RegisterEventsupType) SetEventsup(value RegisterEventsupFieldEvents_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsupFieldEventsupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsupFieldEventsupMask)
	}
}

// RegisterEventscrossType Downward or upward crossing
type RegisterEventscrossType uint32

func (r *RegisterEventscrossType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventscrossType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventscrossType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventscrossType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventscrossType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventscrossFieldEvents_crossEnumType bool

const (
	// RegisterEventscrossFieldEventscrossEnumNotgenerated Event not generated
	RegisterEventscrossFieldEventscrossEnumNotgenerated RegisterEventscrossFieldEvents_crossEnumType = false

	// RegisterEventscrossFieldEventscrossEnumGenerated Event generated
	RegisterEventscrossFieldEventscrossEnumGenerated RegisterEventscrossFieldEvents_crossEnumType = true

	RegisterEventscrossFieldEventscrossShift = 0
	RegisterEventscrossFieldEventscrossMask  = 0x1
)

// GetEventscross Downward or upward crossing
func (r *RegisterEventscrossType) GetEventscross() RegisterEventscrossFieldEvents_crossEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventscrossFieldEventscrossMask) != 0
}

// SetEventscross Downward or upward crossing
func (r *RegisterEventscrossType) SetEventscross(value RegisterEventscrossFieldEvents_crossEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventscrossFieldEventscrossMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventscrossFieldEventscrossMask)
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

type RegisterShortsFieldReady_sampleEnumType bool

const (
	// RegisterShortsFieldReadysampleEnumDisabled Disable shortcut
	RegisterShortsFieldReadysampleEnumDisabled RegisterShortsFieldReady_sampleEnumType = false

	// RegisterShortsFieldReadysampleEnumEnabled Enable shortcut
	RegisterShortsFieldReadysampleEnumEnabled RegisterShortsFieldReady_sampleEnumType = true

	RegisterShortsFieldReadysampleShift = 0
	RegisterShortsFieldReadysampleMask  = 0x1
)

// GetReadysample Shortcut between event READY and task SAMPLE
func (r *RegisterShortsType) GetReadysample() RegisterShortsFieldReady_sampleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldReadysampleMask) != 0
}

// SetReadysample Shortcut between event READY and task SAMPLE
func (r *RegisterShortsType) SetReadysample(value RegisterShortsFieldReady_sampleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldReadysampleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldReadysampleMask)
	}
}

type RegisterShortsFieldReady_stopEnumType bool

const (
	// RegisterShortsFieldReadystopEnumDisabled Disable shortcut
	RegisterShortsFieldReadystopEnumDisabled RegisterShortsFieldReady_stopEnumType = false

	// RegisterShortsFieldReadystopEnumEnabled Enable shortcut
	RegisterShortsFieldReadystopEnumEnabled RegisterShortsFieldReady_stopEnumType = true

	RegisterShortsFieldReadystopShift = 1
	RegisterShortsFieldReadystopMask  = 0x2
)

// GetReadystop Shortcut between event READY and task STOP
func (r *RegisterShortsType) GetReadystop() RegisterShortsFieldReady_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldReadystopMask) != 0
}

// SetReadystop Shortcut between event READY and task STOP
func (r *RegisterShortsType) SetReadystop(value RegisterShortsFieldReady_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldReadystopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldReadystopMask)
	}
}

type RegisterShortsFieldDown_stopEnumType bool

const (
	// RegisterShortsFieldDownstopEnumDisabled Disable shortcut
	RegisterShortsFieldDownstopEnumDisabled RegisterShortsFieldDown_stopEnumType = false

	// RegisterShortsFieldDownstopEnumEnabled Enable shortcut
	RegisterShortsFieldDownstopEnumEnabled RegisterShortsFieldDown_stopEnumType = true

	RegisterShortsFieldDownstopShift = 2
	RegisterShortsFieldDownstopMask  = 0x4
)

// GetDownstop Shortcut between event DOWN and task STOP
func (r *RegisterShortsType) GetDownstop() RegisterShortsFieldDown_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldDownstopMask) != 0
}

// SetDownstop Shortcut between event DOWN and task STOP
func (r *RegisterShortsType) SetDownstop(value RegisterShortsFieldDown_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldDownstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldDownstopMask)
	}
}

type RegisterShortsFieldUp_stopEnumType bool

const (
	// RegisterShortsFieldUpstopEnumDisabled Disable shortcut
	RegisterShortsFieldUpstopEnumDisabled RegisterShortsFieldUp_stopEnumType = false

	// RegisterShortsFieldUpstopEnumEnabled Enable shortcut
	RegisterShortsFieldUpstopEnumEnabled RegisterShortsFieldUp_stopEnumType = true

	RegisterShortsFieldUpstopShift = 3
	RegisterShortsFieldUpstopMask  = 0x8
)

// GetUpstop Shortcut between event UP and task STOP
func (r *RegisterShortsType) GetUpstop() RegisterShortsFieldUp_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldUpstopMask) != 0
}

// SetUpstop Shortcut between event UP and task STOP
func (r *RegisterShortsType) SetUpstop(value RegisterShortsFieldUp_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldUpstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldUpstopMask)
	}
}

type RegisterShortsFieldCross_stopEnumType bool

const (
	// RegisterShortsFieldCrossstopEnumDisabled Disable shortcut
	RegisterShortsFieldCrossstopEnumDisabled RegisterShortsFieldCross_stopEnumType = false

	// RegisterShortsFieldCrossstopEnumEnabled Enable shortcut
	RegisterShortsFieldCrossstopEnumEnabled RegisterShortsFieldCross_stopEnumType = true

	RegisterShortsFieldCrossstopShift = 4
	RegisterShortsFieldCrossstopMask  = 0x10
)

// GetCrossstop Shortcut between event CROSS and task STOP
func (r *RegisterShortsType) GetCrossstop() RegisterShortsFieldCross_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCrossstopMask) != 0
}

// SetCrossstop Shortcut between event CROSS and task STOP
func (r *RegisterShortsType) SetCrossstop(value RegisterShortsFieldCross_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCrossstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCrossstopMask)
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

type RegisterIntensetFieldReadyEnumType bool

const (
	// RegisterIntensetFieldReadyEnumDisabled Read: Disabled
	RegisterIntensetFieldReadyEnumDisabled RegisterIntensetFieldReadyEnumType = false

	// RegisterIntensetFieldReadyEnumEnabled Read: Enabled
	RegisterIntensetFieldReadyEnumEnabled RegisterIntensetFieldReadyEnumType = true

	// RegisterIntensetFieldReadyEnumSet Enable
	RegisterIntensetFieldReadyEnumSet RegisterIntensetFieldReadyEnumType = true

	RegisterIntensetFieldReadyShift = 0
	RegisterIntensetFieldReadyMask  = 0x1
)

// GetReady Write '1' to enable interrupt for event READY
func (r *RegisterIntensetType) GetReady() RegisterIntensetFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldReadyMask) != 0
}

// SetReady Write '1' to enable interrupt for event READY
func (r *RegisterIntensetType) SetReady(value RegisterIntensetFieldReadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldReadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldReadyMask)
	}
}

type RegisterIntensetFieldDownEnumType bool

const (
	// RegisterIntensetFieldDownEnumDisabled Read: Disabled
	RegisterIntensetFieldDownEnumDisabled RegisterIntensetFieldDownEnumType = false

	// RegisterIntensetFieldDownEnumEnabled Read: Enabled
	RegisterIntensetFieldDownEnumEnabled RegisterIntensetFieldDownEnumType = true

	// RegisterIntensetFieldDownEnumSet Enable
	RegisterIntensetFieldDownEnumSet RegisterIntensetFieldDownEnumType = true

	RegisterIntensetFieldDownShift = 1
	RegisterIntensetFieldDownMask  = 0x2
)

// GetDown Write '1' to enable interrupt for event DOWN
func (r *RegisterIntensetType) GetDown() RegisterIntensetFieldDownEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDownMask) != 0
}

// SetDown Write '1' to enable interrupt for event DOWN
func (r *RegisterIntensetType) SetDown(value RegisterIntensetFieldDownEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDownMask)
	}
}

type RegisterIntensetFieldUpEnumType bool

const (
	// RegisterIntensetFieldUpEnumDisabled Read: Disabled
	RegisterIntensetFieldUpEnumDisabled RegisterIntensetFieldUpEnumType = false

	// RegisterIntensetFieldUpEnumEnabled Read: Enabled
	RegisterIntensetFieldUpEnumEnabled RegisterIntensetFieldUpEnumType = true

	// RegisterIntensetFieldUpEnumSet Enable
	RegisterIntensetFieldUpEnumSet RegisterIntensetFieldUpEnumType = true

	RegisterIntensetFieldUpShift = 2
	RegisterIntensetFieldUpMask  = 0x4
)

// GetUp Write '1' to enable interrupt for event UP
func (r *RegisterIntensetType) GetUp() RegisterIntensetFieldUpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldUpMask) != 0
}

// SetUp Write '1' to enable interrupt for event UP
func (r *RegisterIntensetType) SetUp(value RegisterIntensetFieldUpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldUpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldUpMask)
	}
}

type RegisterIntensetFieldCrossEnumType bool

const (
	// RegisterIntensetFieldCrossEnumDisabled Read: Disabled
	RegisterIntensetFieldCrossEnumDisabled RegisterIntensetFieldCrossEnumType = false

	// RegisterIntensetFieldCrossEnumEnabled Read: Enabled
	RegisterIntensetFieldCrossEnumEnabled RegisterIntensetFieldCrossEnumType = true

	// RegisterIntensetFieldCrossEnumSet Enable
	RegisterIntensetFieldCrossEnumSet RegisterIntensetFieldCrossEnumType = true

	RegisterIntensetFieldCrossShift = 3
	RegisterIntensetFieldCrossMask  = 0x8
)

// GetCross Write '1' to enable interrupt for event CROSS
func (r *RegisterIntensetType) GetCross() RegisterIntensetFieldCrossEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCrossMask) != 0
}

// SetCross Write '1' to enable interrupt for event CROSS
func (r *RegisterIntensetType) SetCross(value RegisterIntensetFieldCrossEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCrossMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCrossMask)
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

type RegisterIntenclrFieldReadyEnumType bool

const (
	// RegisterIntenclrFieldReadyEnumDisabled Read: Disabled
	RegisterIntenclrFieldReadyEnumDisabled RegisterIntenclrFieldReadyEnumType = false

	// RegisterIntenclrFieldReadyEnumEnabled Read: Enabled
	RegisterIntenclrFieldReadyEnumEnabled RegisterIntenclrFieldReadyEnumType = true

	// RegisterIntenclrFieldReadyEnumClear Disable
	RegisterIntenclrFieldReadyEnumClear RegisterIntenclrFieldReadyEnumType = true

	RegisterIntenclrFieldReadyShift = 0
	RegisterIntenclrFieldReadyMask  = 0x1
)

// GetReady Write '1' to disable interrupt for event READY
func (r *RegisterIntenclrType) GetReady() RegisterIntenclrFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldReadyMask) != 0
}

// SetReady Write '1' to disable interrupt for event READY
func (r *RegisterIntenclrType) SetReady(value RegisterIntenclrFieldReadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldReadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldReadyMask)
	}
}

type RegisterIntenclrFieldDownEnumType bool

const (
	// RegisterIntenclrFieldDownEnumDisabled Read: Disabled
	RegisterIntenclrFieldDownEnumDisabled RegisterIntenclrFieldDownEnumType = false

	// RegisterIntenclrFieldDownEnumEnabled Read: Enabled
	RegisterIntenclrFieldDownEnumEnabled RegisterIntenclrFieldDownEnumType = true

	// RegisterIntenclrFieldDownEnumClear Disable
	RegisterIntenclrFieldDownEnumClear RegisterIntenclrFieldDownEnumType = true

	RegisterIntenclrFieldDownShift = 1
	RegisterIntenclrFieldDownMask  = 0x2
)

// GetDown Write '1' to disable interrupt for event DOWN
func (r *RegisterIntenclrType) GetDown() RegisterIntenclrFieldDownEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDownMask) != 0
}

// SetDown Write '1' to disable interrupt for event DOWN
func (r *RegisterIntenclrType) SetDown(value RegisterIntenclrFieldDownEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDownMask)
	}
}

type RegisterIntenclrFieldUpEnumType bool

const (
	// RegisterIntenclrFieldUpEnumDisabled Read: Disabled
	RegisterIntenclrFieldUpEnumDisabled RegisterIntenclrFieldUpEnumType = false

	// RegisterIntenclrFieldUpEnumEnabled Read: Enabled
	RegisterIntenclrFieldUpEnumEnabled RegisterIntenclrFieldUpEnumType = true

	// RegisterIntenclrFieldUpEnumClear Disable
	RegisterIntenclrFieldUpEnumClear RegisterIntenclrFieldUpEnumType = true

	RegisterIntenclrFieldUpShift = 2
	RegisterIntenclrFieldUpMask  = 0x4
)

// GetUp Write '1' to disable interrupt for event UP
func (r *RegisterIntenclrType) GetUp() RegisterIntenclrFieldUpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldUpMask) != 0
}

// SetUp Write '1' to disable interrupt for event UP
func (r *RegisterIntenclrType) SetUp(value RegisterIntenclrFieldUpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldUpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldUpMask)
	}
}

type RegisterIntenclrFieldCrossEnumType bool

const (
	// RegisterIntenclrFieldCrossEnumDisabled Read: Disabled
	RegisterIntenclrFieldCrossEnumDisabled RegisterIntenclrFieldCrossEnumType = false

	// RegisterIntenclrFieldCrossEnumEnabled Read: Enabled
	RegisterIntenclrFieldCrossEnumEnabled RegisterIntenclrFieldCrossEnumType = true

	// RegisterIntenclrFieldCrossEnumClear Disable
	RegisterIntenclrFieldCrossEnumClear RegisterIntenclrFieldCrossEnumType = true

	RegisterIntenclrFieldCrossShift = 3
	RegisterIntenclrFieldCrossMask  = 0x8
)

// GetCross Write '1' to disable interrupt for event CROSS
func (r *RegisterIntenclrType) GetCross() RegisterIntenclrFieldCrossEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCrossMask) != 0
}

// SetCross Write '1' to disable interrupt for event CROSS
func (r *RegisterIntenclrType) SetCross(value RegisterIntenclrFieldCrossEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCrossMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCrossMask)
	}
}

// RegisterResultType Compare result
type RegisterResultType uint32

func (r *RegisterResultType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResultType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResultType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResultType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResultType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterResultFieldResultEnumType bool

const (
	// RegisterResultFieldResultEnumBelow Input voltage is below the reference threshold (VIN+ &lt; VIN-)
	RegisterResultFieldResultEnumBelow RegisterResultFieldResultEnumType = false

	// RegisterResultFieldResultEnumAbove Input voltage is above the reference threshold (VIN+ &gt; VIN-)
	RegisterResultFieldResultEnumAbove RegisterResultFieldResultEnumType = true

	RegisterResultFieldResultShift = 0
	RegisterResultFieldResultMask  = 0x1
)

// GetResult Result of last compare. Decision point SAMPLE task.
func (r *RegisterResultType) GetResult() RegisterResultFieldResultEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResultFieldResultMask) != 0
}

// RegisterEnableType Enable LPCOMP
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

type RegisterEnableFieldEnableEnumType uint8

const (
	// RegisterEnableFieldEnableEnumDisabled Disable
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x1

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0x3
)

// GetEnable Enable or disable LPCOMP
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable LPCOMP
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
}

// RegisterPselType Input pin select
type RegisterPselType uint32

func (r *RegisterPselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPselFieldPselEnumType uint8

const (
	// RegisterPselFieldPselEnumAnaloginput0 AIN0 selected as analog input
	RegisterPselFieldPselEnumAnaloginput0 RegisterPselFieldPselEnumType = 0x0

	// RegisterPselFieldPselEnumAnaloginput1 AIN1 selected as analog input
	RegisterPselFieldPselEnumAnaloginput1 RegisterPselFieldPselEnumType = 0x1

	// RegisterPselFieldPselEnumAnaloginput2 AIN2 selected as analog input
	RegisterPselFieldPselEnumAnaloginput2 RegisterPselFieldPselEnumType = 0x2

	// RegisterPselFieldPselEnumAnaloginput3 AIN3 selected as analog input
	RegisterPselFieldPselEnumAnaloginput3 RegisterPselFieldPselEnumType = 0x3

	// RegisterPselFieldPselEnumAnaloginput4 AIN4 selected as analog input
	RegisterPselFieldPselEnumAnaloginput4 RegisterPselFieldPselEnumType = 0x4

	// RegisterPselFieldPselEnumAnaloginput5 AIN5 selected as analog input
	RegisterPselFieldPselEnumAnaloginput5 RegisterPselFieldPselEnumType = 0x5

	// RegisterPselFieldPselEnumAnaloginput6 AIN6 selected as analog input
	RegisterPselFieldPselEnumAnaloginput6 RegisterPselFieldPselEnumType = 0x6

	// RegisterPselFieldPselEnumAnaloginput7 AIN7 selected as analog input
	RegisterPselFieldPselEnumAnaloginput7 RegisterPselFieldPselEnumType = 0x7

	RegisterPselFieldPselShift = 0
	RegisterPselFieldPselMask  = 0x7
)

// GetPsel Analog pin select
func (r *RegisterPselType) GetPsel() RegisterPselFieldPselEnumType {
	return RegisterPselFieldPselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPselFieldPselMask) >> RegisterPselFieldPselShift)
}

// SetPsel Analog pin select
func (r *RegisterPselType) SetPsel(value RegisterPselFieldPselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPselFieldPselMask)|(uint32(value)<<RegisterPselFieldPselShift))
}

// RegisterRefselType Reference select
type RegisterRefselType uint32

func (r *RegisterRefselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRefselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRefselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRefselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRefselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRefselFieldRefselEnumType uint8

const (
	// RegisterRefselFieldRefselEnumRef1_8vdd VDD * 1/8 selected as reference
	RegisterRefselFieldRefselEnumRef1_8vdd RegisterRefselFieldRefselEnumType = 0x0

	// RegisterRefselFieldRefselEnumRef2_8vdd VDD * 2/8 selected as reference
	RegisterRefselFieldRefselEnumRef2_8vdd RegisterRefselFieldRefselEnumType = 0x1

	// RegisterRefselFieldRefselEnumRef3_8vdd VDD * 3/8 selected as reference
	RegisterRefselFieldRefselEnumRef3_8vdd RegisterRefselFieldRefselEnumType = 0x2

	// RegisterRefselFieldRefselEnumRef4_8vdd VDD * 4/8 selected as reference
	RegisterRefselFieldRefselEnumRef4_8vdd RegisterRefselFieldRefselEnumType = 0x3

	// RegisterRefselFieldRefselEnumRef5_8vdd VDD * 5/8 selected as reference
	RegisterRefselFieldRefselEnumRef5_8vdd RegisterRefselFieldRefselEnumType = 0x4

	// RegisterRefselFieldRefselEnumRef6_8vdd VDD * 6/8 selected as reference
	RegisterRefselFieldRefselEnumRef6_8vdd RegisterRefselFieldRefselEnumType = 0x5

	// RegisterRefselFieldRefselEnumRef7_8vdd VDD * 7/8 selected as reference
	RegisterRefselFieldRefselEnumRef7_8vdd RegisterRefselFieldRefselEnumType = 0x6

	// RegisterRefselFieldRefselEnumAref External analog reference selected
	RegisterRefselFieldRefselEnumAref RegisterRefselFieldRefselEnumType = 0x7

	// RegisterRefselFieldRefselEnumRef1_16vdd VDD * 1/16 selected as reference
	RegisterRefselFieldRefselEnumRef1_16vdd RegisterRefselFieldRefselEnumType = 0x8

	// RegisterRefselFieldRefselEnumRef3_16vdd VDD * 3/16 selected as reference
	RegisterRefselFieldRefselEnumRef3_16vdd RegisterRefselFieldRefselEnumType = 0x9

	// RegisterRefselFieldRefselEnumRef5_16vdd VDD * 5/16 selected as reference
	RegisterRefselFieldRefselEnumRef5_16vdd RegisterRefselFieldRefselEnumType = 0xa

	// RegisterRefselFieldRefselEnumRef7_16vdd VDD * 7/16 selected as reference
	RegisterRefselFieldRefselEnumRef7_16vdd RegisterRefselFieldRefselEnumType = 0xb

	// RegisterRefselFieldRefselEnumRef9_16vdd VDD * 9/16 selected as reference
	RegisterRefselFieldRefselEnumRef9_16vdd RegisterRefselFieldRefselEnumType = 0xc

	// RegisterRefselFieldRefselEnumRef11_16vdd VDD * 11/16 selected as reference
	RegisterRefselFieldRefselEnumRef11_16vdd RegisterRefselFieldRefselEnumType = 0xd

	// RegisterRefselFieldRefselEnumRef13_16vdd VDD * 13/16 selected as reference
	RegisterRefselFieldRefselEnumRef13_16vdd RegisterRefselFieldRefselEnumType = 0xe

	// RegisterRefselFieldRefselEnumRef15_16vdd VDD * 15/16 selected as reference
	RegisterRefselFieldRefselEnumRef15_16vdd RegisterRefselFieldRefselEnumType = 0xf

	RegisterRefselFieldRefselShift = 0
	RegisterRefselFieldRefselMask  = 0xf
)

// GetRefsel Reference select
func (r *RegisterRefselType) GetRefsel() RegisterRefselFieldRefselEnumType {
	return RegisterRefselFieldRefselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRefselFieldRefselMask) >> RegisterRefselFieldRefselShift)
}

// SetRefsel Reference select
func (r *RegisterRefselType) SetRefsel(value RegisterRefselFieldRefselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRefselFieldRefselMask)|(uint32(value)<<RegisterRefselFieldRefselShift))
}

// RegisterExtrefselType External reference select
type RegisterExtrefselType uint32

func (r *RegisterExtrefselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtrefselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtrefselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtrefselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtrefselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterExtrefselFieldExtrefselEnumType bool

const (
	// RegisterExtrefselFieldExtrefselEnumAnalogreference0 Use AIN0 as external analog reference
	RegisterExtrefselFieldExtrefselEnumAnalogreference0 RegisterExtrefselFieldExtrefselEnumType = false

	// RegisterExtrefselFieldExtrefselEnumAnalogreference1 Use AIN1 as external analog reference
	RegisterExtrefselFieldExtrefselEnumAnalogreference1 RegisterExtrefselFieldExtrefselEnumType = true

	RegisterExtrefselFieldExtrefselShift = 0
	RegisterExtrefselFieldExtrefselMask  = 0x1
)

// GetExtrefsel External analog reference select
func (r *RegisterExtrefselType) GetExtrefsel() RegisterExtrefselFieldExtrefselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtrefselFieldExtrefselMask) != 0
}

// SetExtrefsel External analog reference select
func (r *RegisterExtrefselType) SetExtrefsel(value RegisterExtrefselFieldExtrefselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtrefselFieldExtrefselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtrefselFieldExtrefselMask)
	}
}

// RegisterAnadetectType Analog detect configuration
type RegisterAnadetectType uint32

func (r *RegisterAnadetectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAnadetectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAnadetectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAnadetectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAnadetectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterAnadetectFieldAnadetectEnumType uint8

const (
	// RegisterAnadetectFieldAnadetectEnumCross Generate ANADETECT on crossing, both upward crossing and downward crossing
	RegisterAnadetectFieldAnadetectEnumCross RegisterAnadetectFieldAnadetectEnumType = 0x0

	// RegisterAnadetectFieldAnadetectEnumUp Generate ANADETECT on upward crossing only
	RegisterAnadetectFieldAnadetectEnumUp RegisterAnadetectFieldAnadetectEnumType = 0x1

	// RegisterAnadetectFieldAnadetectEnumDown Generate ANADETECT on downward crossing only
	RegisterAnadetectFieldAnadetectEnumDown RegisterAnadetectFieldAnadetectEnumType = 0x2

	RegisterAnadetectFieldAnadetectShift = 0
	RegisterAnadetectFieldAnadetectMask  = 0x3
)

// GetAnadetect Analog detect configuration
func (r *RegisterAnadetectType) GetAnadetect() RegisterAnadetectFieldAnadetectEnumType {
	return RegisterAnadetectFieldAnadetectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAnadetectFieldAnadetectMask) >> RegisterAnadetectFieldAnadetectShift)
}

// SetAnadetect Analog detect configuration
func (r *RegisterAnadetectType) SetAnadetect(value RegisterAnadetectFieldAnadetectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAnadetectFieldAnadetectMask)|(uint32(value)<<RegisterAnadetectFieldAnadetectShift))
}

// RegisterHystType Comparator hysteresis enable
type RegisterHystType uint32

func (r *RegisterHystType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHystType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHystType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHystType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHystType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHystFieldHystEnumType bool

const (
	// RegisterHystFieldHystEnumDisabled Comparator hysteresis disabled
	RegisterHystFieldHystEnumDisabled RegisterHystFieldHystEnumType = false

	// RegisterHystFieldHystEnumEnabled Comparator hysteresis enabled
	RegisterHystFieldHystEnumEnabled RegisterHystFieldHystEnumType = true

	RegisterHystFieldHystShift = 0
	RegisterHystFieldHystMask  = 0x1
)

// GetHyst Comparator hysteresis enable
func (r *RegisterHystType) GetHyst() RegisterHystFieldHystEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHystFieldHystMask) != 0
}

// SetHyst Comparator hysteresis enable
func (r *RegisterHystType) SetHyst(value RegisterHystFieldHystEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHystFieldHystMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHystFieldHystMask)
	}
}
