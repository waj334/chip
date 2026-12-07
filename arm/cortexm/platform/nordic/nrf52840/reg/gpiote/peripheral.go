//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package gpiote

import (
	"unsafe"
	"volatile"
)

var (
	Gpiote = (*_gpiote)(unsafe.Pointer(uintptr(0x40006000)))
)

type _gpiote struct {
	Tasksout   [8]RegisterTasksoutType
	_          [16]byte
	Tasksset   [8]RegisterTaskssetType
	_          [16]byte
	Tasksclr   [8]RegisterTasksclrType
	_          [128]byte
	Eventsin   [8]RegisterEventsinType
	_          [92]byte
	Eventsport RegisterEventsportType
	_          [388]byte
	Intenset   RegisterIntensetType
	Intenclr   RegisterIntenclrType
	_          [516]byte
	Config     [8]RegisterConfigType
}

// RegisterTasksoutType Description collection: Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is configured in CONFIG[n].POLARITY.
type RegisterTasksoutType uint32

func (r *RegisterTasksoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksoutFieldTasks_outEnumType bool

const (
	// RegisterTasksoutFieldTasksoutEnumTrigger Trigger task
	RegisterTasksoutFieldTasksoutEnumTrigger RegisterTasksoutFieldTasks_outEnumType = true

	RegisterTasksoutFieldTasksoutShift = 0
	RegisterTasksoutFieldTasksoutMask  = 0x1
)

// SetTasksout Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is configured in CONFIG[n].POLARITY.
func (r *RegisterTasksoutType) SetTasksout(value RegisterTasksoutFieldTasks_outEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksoutFieldTasksoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksoutFieldTasksoutMask)
	}
}

// RegisterTaskssetType Description collection: Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is to set it high.
type RegisterTaskssetType uint32

func (r *RegisterTaskssetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskssetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskssetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskssetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskssetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskssetFieldTasks_setEnumType bool

const (
	// RegisterTaskssetFieldTaskssetEnumTrigger Trigger task
	RegisterTaskssetFieldTaskssetEnumTrigger RegisterTaskssetFieldTasks_setEnumType = true

	RegisterTaskssetFieldTaskssetShift = 0
	RegisterTaskssetFieldTaskssetMask  = 0x1
)

// SetTasksset Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is to set it high.
func (r *RegisterTaskssetType) SetTasksset(value RegisterTaskssetFieldTasks_setEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskssetFieldTaskssetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskssetFieldTaskssetMask)
	}
}

// RegisterTasksclrType Description collection: Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is to set it low.
type RegisterTasksclrType uint32

func (r *RegisterTasksclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksclrFieldTasks_clrEnumType bool

const (
	// RegisterTasksclrFieldTasksclrEnumTrigger Trigger task
	RegisterTasksclrFieldTasksclrEnumTrigger RegisterTasksclrFieldTasks_clrEnumType = true

	RegisterTasksclrFieldTasksclrShift = 0
	RegisterTasksclrFieldTasksclrMask  = 0x1
)

// SetTasksclr Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is to set it low.
func (r *RegisterTasksclrType) SetTasksclr(value RegisterTasksclrFieldTasks_clrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksclrFieldTasksclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksclrFieldTasksclrMask)
	}
}

// RegisterEventsinType Description collection: Event generated from pin specified in CONFIG[n].PSEL
type RegisterEventsinType uint32

func (r *RegisterEventsinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsinFieldEvents_inEnumType bool

const (
	// RegisterEventsinFieldEventsinEnumNotgenerated Event not generated
	RegisterEventsinFieldEventsinEnumNotgenerated RegisterEventsinFieldEvents_inEnumType = false

	// RegisterEventsinFieldEventsinEnumGenerated Event generated
	RegisterEventsinFieldEventsinEnumGenerated RegisterEventsinFieldEvents_inEnumType = true

	RegisterEventsinFieldEventsinShift = 0
	RegisterEventsinFieldEventsinMask  = 0x1
)

// GetEventsin Event generated from pin specified in CONFIG[n].PSEL
func (r *RegisterEventsinType) GetEventsin() RegisterEventsinFieldEvents_inEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsinFieldEventsinMask) != 0
}

// SetEventsin Event generated from pin specified in CONFIG[n].PSEL
func (r *RegisterEventsinType) SetEventsin(value RegisterEventsinFieldEvents_inEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsinFieldEventsinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsinFieldEventsinMask)
	}
}

// RegisterEventsportType Event generated from multiple input GPIO pins with SENSE mechanism enabled
type RegisterEventsportType uint32

func (r *RegisterEventsportType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsportType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsportType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsportType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsportType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsportFieldEvents_portEnumType bool

const (
	// RegisterEventsportFieldEventsportEnumNotgenerated Event not generated
	RegisterEventsportFieldEventsportEnumNotgenerated RegisterEventsportFieldEvents_portEnumType = false

	// RegisterEventsportFieldEventsportEnumGenerated Event generated
	RegisterEventsportFieldEventsportEnumGenerated RegisterEventsportFieldEvents_portEnumType = true

	RegisterEventsportFieldEventsportShift = 0
	RegisterEventsportFieldEventsportMask  = 0x1
)

// GetEventsport Event generated from multiple input GPIO pins with SENSE mechanism enabled
func (r *RegisterEventsportType) GetEventsport() RegisterEventsportFieldEvents_portEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsportFieldEventsportMask) != 0
}

// SetEventsport Event generated from multiple input GPIO pins with SENSE mechanism enabled
func (r *RegisterEventsportType) SetEventsport(value RegisterEventsportFieldEvents_portEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsportFieldEventsportMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsportFieldEventsportMask)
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

type RegisterIntensetFieldIn0EnumType bool

const (
	// RegisterIntensetFieldIn0EnumDisabled Read: Disabled
	RegisterIntensetFieldIn0EnumDisabled RegisterIntensetFieldIn0EnumType = false

	// RegisterIntensetFieldIn0EnumEnabled Read: Enabled
	RegisterIntensetFieldIn0EnumEnabled RegisterIntensetFieldIn0EnumType = true

	// RegisterIntensetFieldIn0EnumSet Enable
	RegisterIntensetFieldIn0EnumSet RegisterIntensetFieldIn0EnumType = true

	RegisterIntensetFieldIn0Shift = 0
	RegisterIntensetFieldIn0Mask  = 0x1
)

// GetIn0 Write '1' to enable interrupt for event IN[0]
func (r *RegisterIntensetType) GetIn0() RegisterIntensetFieldIn0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldIn0Mask) != 0
}

// SetIn0 Write '1' to enable interrupt for event IN[0]
func (r *RegisterIntensetType) SetIn0(value RegisterIntensetFieldIn0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldIn0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldIn0Mask)
	}
}

type RegisterIntensetFieldIn1EnumType bool

const (
	// RegisterIntensetFieldIn1EnumDisabled Read: Disabled
	RegisterIntensetFieldIn1EnumDisabled RegisterIntensetFieldIn1EnumType = false

	// RegisterIntensetFieldIn1EnumEnabled Read: Enabled
	RegisterIntensetFieldIn1EnumEnabled RegisterIntensetFieldIn1EnumType = true

	// RegisterIntensetFieldIn1EnumSet Enable
	RegisterIntensetFieldIn1EnumSet RegisterIntensetFieldIn1EnumType = true

	RegisterIntensetFieldIn1Shift = 1
	RegisterIntensetFieldIn1Mask  = 0x2
)

// GetIn1 Write '1' to enable interrupt for event IN[1]
func (r *RegisterIntensetType) GetIn1() RegisterIntensetFieldIn1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldIn1Mask) != 0
}

// SetIn1 Write '1' to enable interrupt for event IN[1]
func (r *RegisterIntensetType) SetIn1(value RegisterIntensetFieldIn1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldIn1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldIn1Mask)
	}
}

type RegisterIntensetFieldIn2EnumType bool

const (
	// RegisterIntensetFieldIn2EnumDisabled Read: Disabled
	RegisterIntensetFieldIn2EnumDisabled RegisterIntensetFieldIn2EnumType = false

	// RegisterIntensetFieldIn2EnumEnabled Read: Enabled
	RegisterIntensetFieldIn2EnumEnabled RegisterIntensetFieldIn2EnumType = true

	// RegisterIntensetFieldIn2EnumSet Enable
	RegisterIntensetFieldIn2EnumSet RegisterIntensetFieldIn2EnumType = true

	RegisterIntensetFieldIn2Shift = 2
	RegisterIntensetFieldIn2Mask  = 0x4
)

// GetIn2 Write '1' to enable interrupt for event IN[2]
func (r *RegisterIntensetType) GetIn2() RegisterIntensetFieldIn2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldIn2Mask) != 0
}

// SetIn2 Write '1' to enable interrupt for event IN[2]
func (r *RegisterIntensetType) SetIn2(value RegisterIntensetFieldIn2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldIn2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldIn2Mask)
	}
}

type RegisterIntensetFieldIn3EnumType bool

const (
	// RegisterIntensetFieldIn3EnumDisabled Read: Disabled
	RegisterIntensetFieldIn3EnumDisabled RegisterIntensetFieldIn3EnumType = false

	// RegisterIntensetFieldIn3EnumEnabled Read: Enabled
	RegisterIntensetFieldIn3EnumEnabled RegisterIntensetFieldIn3EnumType = true

	// RegisterIntensetFieldIn3EnumSet Enable
	RegisterIntensetFieldIn3EnumSet RegisterIntensetFieldIn3EnumType = true

	RegisterIntensetFieldIn3Shift = 3
	RegisterIntensetFieldIn3Mask  = 0x8
)

// GetIn3 Write '1' to enable interrupt for event IN[3]
func (r *RegisterIntensetType) GetIn3() RegisterIntensetFieldIn3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldIn3Mask) != 0
}

// SetIn3 Write '1' to enable interrupt for event IN[3]
func (r *RegisterIntensetType) SetIn3(value RegisterIntensetFieldIn3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldIn3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldIn3Mask)
	}
}

type RegisterIntensetFieldIn4EnumType bool

const (
	// RegisterIntensetFieldIn4EnumDisabled Read: Disabled
	RegisterIntensetFieldIn4EnumDisabled RegisterIntensetFieldIn4EnumType = false

	// RegisterIntensetFieldIn4EnumEnabled Read: Enabled
	RegisterIntensetFieldIn4EnumEnabled RegisterIntensetFieldIn4EnumType = true

	// RegisterIntensetFieldIn4EnumSet Enable
	RegisterIntensetFieldIn4EnumSet RegisterIntensetFieldIn4EnumType = true

	RegisterIntensetFieldIn4Shift = 4
	RegisterIntensetFieldIn4Mask  = 0x10
)

// GetIn4 Write '1' to enable interrupt for event IN[4]
func (r *RegisterIntensetType) GetIn4() RegisterIntensetFieldIn4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldIn4Mask) != 0
}

// SetIn4 Write '1' to enable interrupt for event IN[4]
func (r *RegisterIntensetType) SetIn4(value RegisterIntensetFieldIn4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldIn4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldIn4Mask)
	}
}

type RegisterIntensetFieldIn5EnumType bool

const (
	// RegisterIntensetFieldIn5EnumDisabled Read: Disabled
	RegisterIntensetFieldIn5EnumDisabled RegisterIntensetFieldIn5EnumType = false

	// RegisterIntensetFieldIn5EnumEnabled Read: Enabled
	RegisterIntensetFieldIn5EnumEnabled RegisterIntensetFieldIn5EnumType = true

	// RegisterIntensetFieldIn5EnumSet Enable
	RegisterIntensetFieldIn5EnumSet RegisterIntensetFieldIn5EnumType = true

	RegisterIntensetFieldIn5Shift = 5
	RegisterIntensetFieldIn5Mask  = 0x20
)

// GetIn5 Write '1' to enable interrupt for event IN[5]
func (r *RegisterIntensetType) GetIn5() RegisterIntensetFieldIn5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldIn5Mask) != 0
}

// SetIn5 Write '1' to enable interrupt for event IN[5]
func (r *RegisterIntensetType) SetIn5(value RegisterIntensetFieldIn5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldIn5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldIn5Mask)
	}
}

type RegisterIntensetFieldIn6EnumType bool

const (
	// RegisterIntensetFieldIn6EnumDisabled Read: Disabled
	RegisterIntensetFieldIn6EnumDisabled RegisterIntensetFieldIn6EnumType = false

	// RegisterIntensetFieldIn6EnumEnabled Read: Enabled
	RegisterIntensetFieldIn6EnumEnabled RegisterIntensetFieldIn6EnumType = true

	// RegisterIntensetFieldIn6EnumSet Enable
	RegisterIntensetFieldIn6EnumSet RegisterIntensetFieldIn6EnumType = true

	RegisterIntensetFieldIn6Shift = 6
	RegisterIntensetFieldIn6Mask  = 0x40
)

// GetIn6 Write '1' to enable interrupt for event IN[6]
func (r *RegisterIntensetType) GetIn6() RegisterIntensetFieldIn6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldIn6Mask) != 0
}

// SetIn6 Write '1' to enable interrupt for event IN[6]
func (r *RegisterIntensetType) SetIn6(value RegisterIntensetFieldIn6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldIn6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldIn6Mask)
	}
}

type RegisterIntensetFieldIn7EnumType bool

const (
	// RegisterIntensetFieldIn7EnumDisabled Read: Disabled
	RegisterIntensetFieldIn7EnumDisabled RegisterIntensetFieldIn7EnumType = false

	// RegisterIntensetFieldIn7EnumEnabled Read: Enabled
	RegisterIntensetFieldIn7EnumEnabled RegisterIntensetFieldIn7EnumType = true

	// RegisterIntensetFieldIn7EnumSet Enable
	RegisterIntensetFieldIn7EnumSet RegisterIntensetFieldIn7EnumType = true

	RegisterIntensetFieldIn7Shift = 7
	RegisterIntensetFieldIn7Mask  = 0x80
)

// GetIn7 Write '1' to enable interrupt for event IN[7]
func (r *RegisterIntensetType) GetIn7() RegisterIntensetFieldIn7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldIn7Mask) != 0
}

// SetIn7 Write '1' to enable interrupt for event IN[7]
func (r *RegisterIntensetType) SetIn7(value RegisterIntensetFieldIn7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldIn7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldIn7Mask)
	}
}

type RegisterIntensetFieldPortEnumType bool

const (
	// RegisterIntensetFieldPortEnumDisabled Read: Disabled
	RegisterIntensetFieldPortEnumDisabled RegisterIntensetFieldPortEnumType = false

	// RegisterIntensetFieldPortEnumEnabled Read: Enabled
	RegisterIntensetFieldPortEnumEnabled RegisterIntensetFieldPortEnumType = true

	// RegisterIntensetFieldPortEnumSet Enable
	RegisterIntensetFieldPortEnumSet RegisterIntensetFieldPortEnumType = true

	RegisterIntensetFieldPortShift = 31
	RegisterIntensetFieldPortMask  = 0x80000000
)

// GetPort Write '1' to enable interrupt for event PORT
func (r *RegisterIntensetType) GetPort() RegisterIntensetFieldPortEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldPortMask) != 0
}

// SetPort Write '1' to enable interrupt for event PORT
func (r *RegisterIntensetType) SetPort(value RegisterIntensetFieldPortEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldPortMask)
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

type RegisterIntenclrFieldIn0EnumType bool

const (
	// RegisterIntenclrFieldIn0EnumDisabled Read: Disabled
	RegisterIntenclrFieldIn0EnumDisabled RegisterIntenclrFieldIn0EnumType = false

	// RegisterIntenclrFieldIn0EnumEnabled Read: Enabled
	RegisterIntenclrFieldIn0EnumEnabled RegisterIntenclrFieldIn0EnumType = true

	// RegisterIntenclrFieldIn0EnumClear Disable
	RegisterIntenclrFieldIn0EnumClear RegisterIntenclrFieldIn0EnumType = true

	RegisterIntenclrFieldIn0Shift = 0
	RegisterIntenclrFieldIn0Mask  = 0x1
)

// GetIn0 Write '1' to disable interrupt for event IN[0]
func (r *RegisterIntenclrType) GetIn0() RegisterIntenclrFieldIn0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldIn0Mask) != 0
}

// SetIn0 Write '1' to disable interrupt for event IN[0]
func (r *RegisterIntenclrType) SetIn0(value RegisterIntenclrFieldIn0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldIn0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldIn0Mask)
	}
}

type RegisterIntenclrFieldIn1EnumType bool

const (
	// RegisterIntenclrFieldIn1EnumDisabled Read: Disabled
	RegisterIntenclrFieldIn1EnumDisabled RegisterIntenclrFieldIn1EnumType = false

	// RegisterIntenclrFieldIn1EnumEnabled Read: Enabled
	RegisterIntenclrFieldIn1EnumEnabled RegisterIntenclrFieldIn1EnumType = true

	// RegisterIntenclrFieldIn1EnumClear Disable
	RegisterIntenclrFieldIn1EnumClear RegisterIntenclrFieldIn1EnumType = true

	RegisterIntenclrFieldIn1Shift = 1
	RegisterIntenclrFieldIn1Mask  = 0x2
)

// GetIn1 Write '1' to disable interrupt for event IN[1]
func (r *RegisterIntenclrType) GetIn1() RegisterIntenclrFieldIn1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldIn1Mask) != 0
}

// SetIn1 Write '1' to disable interrupt for event IN[1]
func (r *RegisterIntenclrType) SetIn1(value RegisterIntenclrFieldIn1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldIn1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldIn1Mask)
	}
}

type RegisterIntenclrFieldIn2EnumType bool

const (
	// RegisterIntenclrFieldIn2EnumDisabled Read: Disabled
	RegisterIntenclrFieldIn2EnumDisabled RegisterIntenclrFieldIn2EnumType = false

	// RegisterIntenclrFieldIn2EnumEnabled Read: Enabled
	RegisterIntenclrFieldIn2EnumEnabled RegisterIntenclrFieldIn2EnumType = true

	// RegisterIntenclrFieldIn2EnumClear Disable
	RegisterIntenclrFieldIn2EnumClear RegisterIntenclrFieldIn2EnumType = true

	RegisterIntenclrFieldIn2Shift = 2
	RegisterIntenclrFieldIn2Mask  = 0x4
)

// GetIn2 Write '1' to disable interrupt for event IN[2]
func (r *RegisterIntenclrType) GetIn2() RegisterIntenclrFieldIn2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldIn2Mask) != 0
}

// SetIn2 Write '1' to disable interrupt for event IN[2]
func (r *RegisterIntenclrType) SetIn2(value RegisterIntenclrFieldIn2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldIn2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldIn2Mask)
	}
}

type RegisterIntenclrFieldIn3EnumType bool

const (
	// RegisterIntenclrFieldIn3EnumDisabled Read: Disabled
	RegisterIntenclrFieldIn3EnumDisabled RegisterIntenclrFieldIn3EnumType = false

	// RegisterIntenclrFieldIn3EnumEnabled Read: Enabled
	RegisterIntenclrFieldIn3EnumEnabled RegisterIntenclrFieldIn3EnumType = true

	// RegisterIntenclrFieldIn3EnumClear Disable
	RegisterIntenclrFieldIn3EnumClear RegisterIntenclrFieldIn3EnumType = true

	RegisterIntenclrFieldIn3Shift = 3
	RegisterIntenclrFieldIn3Mask  = 0x8
)

// GetIn3 Write '1' to disable interrupt for event IN[3]
func (r *RegisterIntenclrType) GetIn3() RegisterIntenclrFieldIn3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldIn3Mask) != 0
}

// SetIn3 Write '1' to disable interrupt for event IN[3]
func (r *RegisterIntenclrType) SetIn3(value RegisterIntenclrFieldIn3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldIn3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldIn3Mask)
	}
}

type RegisterIntenclrFieldIn4EnumType bool

const (
	// RegisterIntenclrFieldIn4EnumDisabled Read: Disabled
	RegisterIntenclrFieldIn4EnumDisabled RegisterIntenclrFieldIn4EnumType = false

	// RegisterIntenclrFieldIn4EnumEnabled Read: Enabled
	RegisterIntenclrFieldIn4EnumEnabled RegisterIntenclrFieldIn4EnumType = true

	// RegisterIntenclrFieldIn4EnumClear Disable
	RegisterIntenclrFieldIn4EnumClear RegisterIntenclrFieldIn4EnumType = true

	RegisterIntenclrFieldIn4Shift = 4
	RegisterIntenclrFieldIn4Mask  = 0x10
)

// GetIn4 Write '1' to disable interrupt for event IN[4]
func (r *RegisterIntenclrType) GetIn4() RegisterIntenclrFieldIn4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldIn4Mask) != 0
}

// SetIn4 Write '1' to disable interrupt for event IN[4]
func (r *RegisterIntenclrType) SetIn4(value RegisterIntenclrFieldIn4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldIn4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldIn4Mask)
	}
}

type RegisterIntenclrFieldIn5EnumType bool

const (
	// RegisterIntenclrFieldIn5EnumDisabled Read: Disabled
	RegisterIntenclrFieldIn5EnumDisabled RegisterIntenclrFieldIn5EnumType = false

	// RegisterIntenclrFieldIn5EnumEnabled Read: Enabled
	RegisterIntenclrFieldIn5EnumEnabled RegisterIntenclrFieldIn5EnumType = true

	// RegisterIntenclrFieldIn5EnumClear Disable
	RegisterIntenclrFieldIn5EnumClear RegisterIntenclrFieldIn5EnumType = true

	RegisterIntenclrFieldIn5Shift = 5
	RegisterIntenclrFieldIn5Mask  = 0x20
)

// GetIn5 Write '1' to disable interrupt for event IN[5]
func (r *RegisterIntenclrType) GetIn5() RegisterIntenclrFieldIn5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldIn5Mask) != 0
}

// SetIn5 Write '1' to disable interrupt for event IN[5]
func (r *RegisterIntenclrType) SetIn5(value RegisterIntenclrFieldIn5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldIn5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldIn5Mask)
	}
}

type RegisterIntenclrFieldIn6EnumType bool

const (
	// RegisterIntenclrFieldIn6EnumDisabled Read: Disabled
	RegisterIntenclrFieldIn6EnumDisabled RegisterIntenclrFieldIn6EnumType = false

	// RegisterIntenclrFieldIn6EnumEnabled Read: Enabled
	RegisterIntenclrFieldIn6EnumEnabled RegisterIntenclrFieldIn6EnumType = true

	// RegisterIntenclrFieldIn6EnumClear Disable
	RegisterIntenclrFieldIn6EnumClear RegisterIntenclrFieldIn6EnumType = true

	RegisterIntenclrFieldIn6Shift = 6
	RegisterIntenclrFieldIn6Mask  = 0x40
)

// GetIn6 Write '1' to disable interrupt for event IN[6]
func (r *RegisterIntenclrType) GetIn6() RegisterIntenclrFieldIn6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldIn6Mask) != 0
}

// SetIn6 Write '1' to disable interrupt for event IN[6]
func (r *RegisterIntenclrType) SetIn6(value RegisterIntenclrFieldIn6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldIn6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldIn6Mask)
	}
}

type RegisterIntenclrFieldIn7EnumType bool

const (
	// RegisterIntenclrFieldIn7EnumDisabled Read: Disabled
	RegisterIntenclrFieldIn7EnumDisabled RegisterIntenclrFieldIn7EnumType = false

	// RegisterIntenclrFieldIn7EnumEnabled Read: Enabled
	RegisterIntenclrFieldIn7EnumEnabled RegisterIntenclrFieldIn7EnumType = true

	// RegisterIntenclrFieldIn7EnumClear Disable
	RegisterIntenclrFieldIn7EnumClear RegisterIntenclrFieldIn7EnumType = true

	RegisterIntenclrFieldIn7Shift = 7
	RegisterIntenclrFieldIn7Mask  = 0x80
)

// GetIn7 Write '1' to disable interrupt for event IN[7]
func (r *RegisterIntenclrType) GetIn7() RegisterIntenclrFieldIn7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldIn7Mask) != 0
}

// SetIn7 Write '1' to disable interrupt for event IN[7]
func (r *RegisterIntenclrType) SetIn7(value RegisterIntenclrFieldIn7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldIn7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldIn7Mask)
	}
}

type RegisterIntenclrFieldPortEnumType bool

const (
	// RegisterIntenclrFieldPortEnumDisabled Read: Disabled
	RegisterIntenclrFieldPortEnumDisabled RegisterIntenclrFieldPortEnumType = false

	// RegisterIntenclrFieldPortEnumEnabled Read: Enabled
	RegisterIntenclrFieldPortEnumEnabled RegisterIntenclrFieldPortEnumType = true

	// RegisterIntenclrFieldPortEnumClear Disable
	RegisterIntenclrFieldPortEnumClear RegisterIntenclrFieldPortEnumType = true

	RegisterIntenclrFieldPortShift = 31
	RegisterIntenclrFieldPortMask  = 0x80000000
)

// GetPort Write '1' to disable interrupt for event PORT
func (r *RegisterIntenclrType) GetPort() RegisterIntenclrFieldPortEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldPortMask) != 0
}

// SetPort Write '1' to disable interrupt for event PORT
func (r *RegisterIntenclrType) SetPort(value RegisterIntenclrFieldPortEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldPortMask)
	}
}

// RegisterConfigType Description collection: Configuration for OUT[n], SET[n], and CLR[n] tasks and IN[n] event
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

type RegisterConfigFieldModeEnumType uint8

const (
	// RegisterConfigFieldModeEnumDisabled Disabled. Pin specified by PSEL will not be acquired by the GPIOTE module.
	RegisterConfigFieldModeEnumDisabled RegisterConfigFieldModeEnumType = 0x0

	// RegisterConfigFieldModeEnumEvent Event mode
	RegisterConfigFieldModeEnumEvent RegisterConfigFieldModeEnumType = 0x1

	// RegisterConfigFieldModeEnumTask Task mode
	RegisterConfigFieldModeEnumTask RegisterConfigFieldModeEnumType = 0x3

	RegisterConfigFieldModeShift = 0
	RegisterConfigFieldModeMask  = 0x3
)

// GetMode Mode
func (r *RegisterConfigType) GetMode() RegisterConfigFieldModeEnumType {
	return RegisterConfigFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldModeMask) >> RegisterConfigFieldModeShift)
}

// SetMode Mode
func (r *RegisterConfigType) SetMode(value RegisterConfigFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldModeMask)|(uint32(value)<<RegisterConfigFieldModeShift))
}

const (
	RegisterConfigFieldPselShift = 8
	RegisterConfigFieldPselMask  = 0x1f00
)

// GetPsel GPIO number associated with SET[n], CLR[n], and OUT[n] tasks and IN[n] event
func (r *RegisterConfigType) GetPsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldPselMask) >> RegisterConfigFieldPselShift)
}

// SetPsel GPIO number associated with SET[n], CLR[n], and OUT[n] tasks and IN[n] event
func (r *RegisterConfigType) SetPsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldPselMask)|(uint32(value)<<RegisterConfigFieldPselShift))
}

const (
	RegisterConfigFieldPortShift = 13
	RegisterConfigFieldPortMask  = 0x2000
)

// GetPort Port number
func (r *RegisterConfigType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterConfigType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldPortMask)
	}
}

type RegisterConfigFieldPolarityEnumType uint8

const (
	// RegisterConfigFieldPolarityEnumNone Task mode: No effect on pin from OUT[n] task. Event mode: no IN[n] event generated on pin activity.
	RegisterConfigFieldPolarityEnumNone RegisterConfigFieldPolarityEnumType = 0x0

	// RegisterConfigFieldPolarityEnumLotohi Task mode: Set pin from OUT[n] task. Event mode: Generate IN[n] event when rising edge on pin.
	RegisterConfigFieldPolarityEnumLotohi RegisterConfigFieldPolarityEnumType = 0x1

	// RegisterConfigFieldPolarityEnumHitolo Task mode: Clear pin from OUT[n] task. Event mode: Generate IN[n] event when falling edge on pin.
	RegisterConfigFieldPolarityEnumHitolo RegisterConfigFieldPolarityEnumType = 0x2

	// RegisterConfigFieldPolarityEnumToggle Task mode: Toggle pin from OUT[n]. Event mode: Generate IN[n] when any change on pin.
	RegisterConfigFieldPolarityEnumToggle RegisterConfigFieldPolarityEnumType = 0x3

	RegisterConfigFieldPolarityShift = 16
	RegisterConfigFieldPolarityMask  = 0x30000
)

// GetPolarity When In task mode: Operation to be performed on output when OUT[n] task is triggered. When In event mode: Operation on input that shall trigger IN[n] event.
func (r *RegisterConfigType) GetPolarity() RegisterConfigFieldPolarityEnumType {
	return RegisterConfigFieldPolarityEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldPolarityMask) >> RegisterConfigFieldPolarityShift)
}

// SetPolarity When In task mode: Operation to be performed on output when OUT[n] task is triggered. When In event mode: Operation on input that shall trigger IN[n] event.
func (r *RegisterConfigType) SetPolarity(value RegisterConfigFieldPolarityEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldPolarityMask)|(uint32(value)<<RegisterConfigFieldPolarityShift))
}

type RegisterConfigFieldOutinitEnumType bool

const (
	// RegisterConfigFieldOutinitEnumLow Task mode: Initial value of pin before task triggering is low
	RegisterConfigFieldOutinitEnumLow RegisterConfigFieldOutinitEnumType = false

	// RegisterConfigFieldOutinitEnumHigh Task mode: Initial value of pin before task triggering is high
	RegisterConfigFieldOutinitEnumHigh RegisterConfigFieldOutinitEnumType = true

	RegisterConfigFieldOutinitShift = 20
	RegisterConfigFieldOutinitMask  = 0x100000
)

// GetOutinit When in task mode: Initial value of the output when the GPIOTE channel is configured. When in event mode: No effect.
func (r *RegisterConfigType) GetOutinit() RegisterConfigFieldOutinitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldOutinitMask) != 0
}

// SetOutinit When in task mode: Initial value of the output when the GPIOTE channel is configured. When in event mode: No effect.
func (r *RegisterConfigType) SetOutinit(value RegisterConfigFieldOutinitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldOutinitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldOutinitMask)
	}
}
