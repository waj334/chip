//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package rng

import (
	"unsafe"
	"volatile"
)

var (
	Rng = (*_rng)(unsafe.Pointer(uintptr(0x4000d000)))
)

type _rng struct {
	Tasksstart   RegisterTasksstartType
	Tasksstop    RegisterTasksstopType
	_            [248]byte
	Eventsvalrdy RegisterEventsvalrdyType
	_            [252]byte
	Shorts       RegisterShortsType
	_            [256]byte
	Intenset     RegisterIntensetType
	Intenclr     RegisterIntenclrType
	_            [504]byte
	Config       RegisterConfigType
	Value        RegisterValueType
}

// RegisterTasksstartType Task starting the random number generator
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

// SetTasksstart Task starting the random number generator
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Task stopping the random number generator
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

// SetTasksstop Task stopping the random number generator
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterEventsvalrdyType Event being generated for every new random number written to the VALUE register
type RegisterEventsvalrdyType uint32

func (r *RegisterEventsvalrdyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsvalrdyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsvalrdyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsvalrdyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsvalrdyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsvalrdyFieldEvents_valrdyEnumType bool

const (
	// RegisterEventsvalrdyFieldEventsvalrdyEnumNotgenerated Event not generated
	RegisterEventsvalrdyFieldEventsvalrdyEnumNotgenerated RegisterEventsvalrdyFieldEvents_valrdyEnumType = false

	// RegisterEventsvalrdyFieldEventsvalrdyEnumGenerated Event generated
	RegisterEventsvalrdyFieldEventsvalrdyEnumGenerated RegisterEventsvalrdyFieldEvents_valrdyEnumType = true

	RegisterEventsvalrdyFieldEventsvalrdyShift = 0
	RegisterEventsvalrdyFieldEventsvalrdyMask  = 0x1
)

// GetEventsvalrdy Event being generated for every new random number written to the VALUE register
func (r *RegisterEventsvalrdyType) GetEventsvalrdy() RegisterEventsvalrdyFieldEvents_valrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsvalrdyFieldEventsvalrdyMask) != 0
}

// SetEventsvalrdy Event being generated for every new random number written to the VALUE register
func (r *RegisterEventsvalrdyType) SetEventsvalrdy(value RegisterEventsvalrdyFieldEvents_valrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsvalrdyFieldEventsvalrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsvalrdyFieldEventsvalrdyMask)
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

type RegisterShortsFieldValrdy_stopEnumType bool

const (
	// RegisterShortsFieldValrdystopEnumDisabled Disable shortcut
	RegisterShortsFieldValrdystopEnumDisabled RegisterShortsFieldValrdy_stopEnumType = false

	// RegisterShortsFieldValrdystopEnumEnabled Enable shortcut
	RegisterShortsFieldValrdystopEnumEnabled RegisterShortsFieldValrdy_stopEnumType = true

	RegisterShortsFieldValrdystopShift = 0
	RegisterShortsFieldValrdystopMask  = 0x1
)

// GetValrdystop Shortcut between event VALRDY and task STOP
func (r *RegisterShortsType) GetValrdystop() RegisterShortsFieldValrdy_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldValrdystopMask) != 0
}

// SetValrdystop Shortcut between event VALRDY and task STOP
func (r *RegisterShortsType) SetValrdystop(value RegisterShortsFieldValrdy_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldValrdystopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldValrdystopMask)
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

type RegisterIntensetFieldValrdyEnumType bool

const (
	// RegisterIntensetFieldValrdyEnumDisabled Read: Disabled
	RegisterIntensetFieldValrdyEnumDisabled RegisterIntensetFieldValrdyEnumType = false

	// RegisterIntensetFieldValrdyEnumEnabled Read: Enabled
	RegisterIntensetFieldValrdyEnumEnabled RegisterIntensetFieldValrdyEnumType = true

	// RegisterIntensetFieldValrdyEnumSet Enable
	RegisterIntensetFieldValrdyEnumSet RegisterIntensetFieldValrdyEnumType = true

	RegisterIntensetFieldValrdyShift = 0
	RegisterIntensetFieldValrdyMask  = 0x1
)

// GetValrdy Write '1' to enable interrupt for event VALRDY
func (r *RegisterIntensetType) GetValrdy() RegisterIntensetFieldValrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldValrdyMask) != 0
}

// SetValrdy Write '1' to enable interrupt for event VALRDY
//
// SetValrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetValrdy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldValrdyMask)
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

type RegisterIntenclrFieldValrdyEnumType bool

const (
	// RegisterIntenclrFieldValrdyEnumDisabled Read: Disabled
	RegisterIntenclrFieldValrdyEnumDisabled RegisterIntenclrFieldValrdyEnumType = false

	// RegisterIntenclrFieldValrdyEnumEnabled Read: Enabled
	RegisterIntenclrFieldValrdyEnumEnabled RegisterIntenclrFieldValrdyEnumType = true

	// RegisterIntenclrFieldValrdyEnumClear Disable
	RegisterIntenclrFieldValrdyEnumClear RegisterIntenclrFieldValrdyEnumType = true

	RegisterIntenclrFieldValrdyShift = 0
	RegisterIntenclrFieldValrdyMask  = 0x1
)

// GetValrdy Write '1' to disable interrupt for event VALRDY
func (r *RegisterIntenclrType) GetValrdy() RegisterIntenclrFieldValrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldValrdyMask) != 0
}

// ClearValrdy Write '1' to disable interrupt for event VALRDY
//
// ClearValrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearValrdy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldValrdyMask)
}

// RegisterConfigType Configuration register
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

type RegisterConfigFieldDercenEnumType bool

const (
	// RegisterConfigFieldDercenEnumDisabled Disabled
	RegisterConfigFieldDercenEnumDisabled RegisterConfigFieldDercenEnumType = false

	// RegisterConfigFieldDercenEnumEnabled Enabled
	RegisterConfigFieldDercenEnumEnabled RegisterConfigFieldDercenEnumType = true

	RegisterConfigFieldDercenShift = 0
	RegisterConfigFieldDercenMask  = 0x1
)

// GetDercen Bias correction
func (r *RegisterConfigType) GetDercen() RegisterConfigFieldDercenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldDercenMask) != 0
}

// SetDercen Bias correction
func (r *RegisterConfigType) SetDercen(value RegisterConfigFieldDercenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldDercenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldDercenMask)
	}
}

// RegisterValueType Output random number
type RegisterValueType uint32

func (r *RegisterValueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterValueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterValueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterValueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterValueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterValueFieldValueShift = 0
	RegisterValueFieldValueMask  = 0xff
)

// GetValue Generated random number
func (r *RegisterValueType) GetValue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterValueFieldValueMask) >> RegisterValueFieldValueShift)
}
