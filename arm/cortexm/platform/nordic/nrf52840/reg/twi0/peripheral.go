//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package twi0

import (
	"unsafe"
	"volatile"
)

var (
	Twi0 = (*_twi0)(unsafe.Pointer(uintptr(0x40003000)))
	Twi1 = (*_twi0)(unsafe.Pointer(uintptr(0x40004000)))

	Instances = [2]*_twi0{
		Twi0,
		Twi1,
	}
)

type _twi0 struct {
	Tasksstartrx    RegisterTasksstartrxType
	_               [4]byte
	Tasksstarttx    RegisterTasksstarttxType
	_               [8]byte
	Tasksstop       RegisterTasksstopType
	_               [4]byte
	Taskssuspend    RegisterTaskssuspendType
	Tasksresume     RegisterTasksresumeType
	_               [224]byte
	Eventsstopped   RegisterEventsstoppedType
	Eventsrxdready  RegisterEventsrxdreadyType
	_               [16]byte
	Eventstxdsent   RegisterEventstxdsentType
	_               [4]byte
	Eventserror     RegisterEventserrorType
	_               [16]byte
	Eventsbb        RegisterEventsbbType
	_               [12]byte
	Eventssuspended RegisterEventssuspendedType
	_               [180]byte
	Shorts          RegisterShortsType
	_               [256]byte
	Intenset        RegisterIntensetType
	Intenclr        RegisterIntenclrType
	_               [440]byte
	Errorsrc        RegisterErrorsrcType
	_               [56]byte
	Enable          RegisterEnableType
	_               [4]byte
	Psel            _subPsel
	_               [8]byte
	Rxd             RegisterRxdType
	Txd             RegisterTxdType
	_               [4]byte
	Frequency       RegisterFrequencyType
	_               [96]byte
	Address         RegisterAddressType
}

type _subPsel struct {
	Scl RegisterSclType
	Sda RegisterSdaType
}

// RegisterTasksstartrxType Start TWI receive sequence
type RegisterTasksstartrxType uint32

func (r *RegisterTasksstartrxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstartrxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstartrxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstartrxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstartrxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstartrxFieldTasks_startrxEnumType bool

const (
	// RegisterTasksstartrxFieldTasksstartrxEnumTrigger Trigger task
	RegisterTasksstartrxFieldTasksstartrxEnumTrigger RegisterTasksstartrxFieldTasks_startrxEnumType = true

	RegisterTasksstartrxFieldTasksstartrxShift = 0
	RegisterTasksstartrxFieldTasksstartrxMask  = 0x1
)

// SetTasksstartrx Start TWI receive sequence
func (r *RegisterTasksstartrxType) SetTasksstartrx(value RegisterTasksstartrxFieldTasks_startrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartrxFieldTasksstartrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartrxFieldTasksstartrxMask)
	}
}

// RegisterTasksstarttxType Start TWI transmit sequence
type RegisterTasksstarttxType uint32

func (r *RegisterTasksstarttxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstarttxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstarttxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstarttxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstarttxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstarttxFieldTasks_starttxEnumType bool

const (
	// RegisterTasksstarttxFieldTasksstarttxEnumTrigger Trigger task
	RegisterTasksstarttxFieldTasksstarttxEnumTrigger RegisterTasksstarttxFieldTasks_starttxEnumType = true

	RegisterTasksstarttxFieldTasksstarttxShift = 0
	RegisterTasksstarttxFieldTasksstarttxMask  = 0x1
)

// SetTasksstarttx Start TWI transmit sequence
func (r *RegisterTasksstarttxType) SetTasksstarttx(value RegisterTasksstarttxFieldTasks_starttxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstarttxFieldTasksstarttxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstarttxFieldTasksstarttxMask)
	}
}

// RegisterTasksstopType Stop TWI transaction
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

// SetTasksstop Stop TWI transaction
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTaskssuspendType Suspend TWI transaction
type RegisterTaskssuspendType uint32

func (r *RegisterTaskssuspendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskssuspendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskssuspendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskssuspendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskssuspendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskssuspendFieldTasks_suspendEnumType bool

const (
	// RegisterTaskssuspendFieldTaskssuspendEnumTrigger Trigger task
	RegisterTaskssuspendFieldTaskssuspendEnumTrigger RegisterTaskssuspendFieldTasks_suspendEnumType = true

	RegisterTaskssuspendFieldTaskssuspendShift = 0
	RegisterTaskssuspendFieldTaskssuspendMask  = 0x1
)

// SetTaskssuspend Suspend TWI transaction
func (r *RegisterTaskssuspendType) SetTaskssuspend(value RegisterTaskssuspendFieldTasks_suspendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskssuspendFieldTaskssuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskssuspendFieldTaskssuspendMask)
	}
}

// RegisterTasksresumeType Resume TWI transaction
type RegisterTasksresumeType uint32

func (r *RegisterTasksresumeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksresumeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksresumeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksresumeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksresumeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksresumeFieldTasks_resumeEnumType bool

const (
	// RegisterTasksresumeFieldTasksresumeEnumTrigger Trigger task
	RegisterTasksresumeFieldTasksresumeEnumTrigger RegisterTasksresumeFieldTasks_resumeEnumType = true

	RegisterTasksresumeFieldTasksresumeShift = 0
	RegisterTasksresumeFieldTasksresumeMask  = 0x1
)

// SetTasksresume Resume TWI transaction
func (r *RegisterTasksresumeType) SetTasksresume(value RegisterTasksresumeFieldTasks_resumeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksresumeFieldTasksresumeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksresumeFieldTasksresumeMask)
	}
}

// RegisterEventsstoppedType TWI stopped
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

// GetEventsstopped TWI stopped
func (r *RegisterEventsstoppedType) GetEventsstopped() RegisterEventsstoppedFieldEvents_stoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstoppedFieldEventsstoppedMask) != 0
}

// SetEventsstopped TWI stopped
func (r *RegisterEventsstoppedType) SetEventsstopped(value RegisterEventsstoppedFieldEvents_stoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstoppedFieldEventsstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstoppedFieldEventsstoppedMask)
	}
}

// RegisterEventsrxdreadyType TWI RXD byte received
type RegisterEventsrxdreadyType uint32

func (r *RegisterEventsrxdreadyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrxdreadyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrxdreadyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrxdreadyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrxdreadyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrxdreadyFieldEvents_rxdreadyEnumType bool

const (
	// RegisterEventsrxdreadyFieldEventsrxdreadyEnumNotgenerated Event not generated
	RegisterEventsrxdreadyFieldEventsrxdreadyEnumNotgenerated RegisterEventsrxdreadyFieldEvents_rxdreadyEnumType = false

	// RegisterEventsrxdreadyFieldEventsrxdreadyEnumGenerated Event generated
	RegisterEventsrxdreadyFieldEventsrxdreadyEnumGenerated RegisterEventsrxdreadyFieldEvents_rxdreadyEnumType = true

	RegisterEventsrxdreadyFieldEventsrxdreadyShift = 0
	RegisterEventsrxdreadyFieldEventsrxdreadyMask  = 0x1
)

// GetEventsrxdready TWI RXD byte received
func (r *RegisterEventsrxdreadyType) GetEventsrxdready() RegisterEventsrxdreadyFieldEvents_rxdreadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxdreadyFieldEventsrxdreadyMask) != 0
}

// SetEventsrxdready TWI RXD byte received
func (r *RegisterEventsrxdreadyType) SetEventsrxdready(value RegisterEventsrxdreadyFieldEvents_rxdreadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxdreadyFieldEventsrxdreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxdreadyFieldEventsrxdreadyMask)
	}
}

// RegisterEventstxdsentType TWI TXD byte sent
type RegisterEventstxdsentType uint32

func (r *RegisterEventstxdsentType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstxdsentType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstxdsentType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstxdsentType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstxdsentType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstxdsentFieldEvents_txdsentEnumType bool

const (
	// RegisterEventstxdsentFieldEventstxdsentEnumNotgenerated Event not generated
	RegisterEventstxdsentFieldEventstxdsentEnumNotgenerated RegisterEventstxdsentFieldEvents_txdsentEnumType = false

	// RegisterEventstxdsentFieldEventstxdsentEnumGenerated Event generated
	RegisterEventstxdsentFieldEventstxdsentEnumGenerated RegisterEventstxdsentFieldEvents_txdsentEnumType = true

	RegisterEventstxdsentFieldEventstxdsentShift = 0
	RegisterEventstxdsentFieldEventstxdsentMask  = 0x1
)

// GetEventstxdsent TWI TXD byte sent
func (r *RegisterEventstxdsentType) GetEventstxdsent() RegisterEventstxdsentFieldEvents_txdsentEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstxdsentFieldEventstxdsentMask) != 0
}

// SetEventstxdsent TWI TXD byte sent
func (r *RegisterEventstxdsentType) SetEventstxdsent(value RegisterEventstxdsentFieldEvents_txdsentEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstxdsentFieldEventstxdsentMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstxdsentFieldEventstxdsentMask)
	}
}

// RegisterEventserrorType TWI error
type RegisterEventserrorType uint32

func (r *RegisterEventserrorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventserrorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventserrorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventserrorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventserrorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventserrorFieldEvents_errorEnumType bool

const (
	// RegisterEventserrorFieldEventserrorEnumNotgenerated Event not generated
	RegisterEventserrorFieldEventserrorEnumNotgenerated RegisterEventserrorFieldEvents_errorEnumType = false

	// RegisterEventserrorFieldEventserrorEnumGenerated Event generated
	RegisterEventserrorFieldEventserrorEnumGenerated RegisterEventserrorFieldEvents_errorEnumType = true

	RegisterEventserrorFieldEventserrorShift = 0
	RegisterEventserrorFieldEventserrorMask  = 0x1
)

// GetEventserror TWI error
func (r *RegisterEventserrorType) GetEventserror() RegisterEventserrorFieldEvents_errorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventserrorFieldEventserrorMask) != 0
}

// SetEventserror TWI error
func (r *RegisterEventserrorType) SetEventserror(value RegisterEventserrorFieldEvents_errorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventserrorFieldEventserrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventserrorFieldEventserrorMask)
	}
}

// RegisterEventsbbType TWI byte boundary, generated before each byte that is sent or received
type RegisterEventsbbType uint32

func (r *RegisterEventsbbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsbbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsbbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsbbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsbbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsbbFieldEvents_bbEnumType bool

const (
	// RegisterEventsbbFieldEventsbbEnumNotgenerated Event not generated
	RegisterEventsbbFieldEventsbbEnumNotgenerated RegisterEventsbbFieldEvents_bbEnumType = false

	// RegisterEventsbbFieldEventsbbEnumGenerated Event generated
	RegisterEventsbbFieldEventsbbEnumGenerated RegisterEventsbbFieldEvents_bbEnumType = true

	RegisterEventsbbFieldEventsbbShift = 0
	RegisterEventsbbFieldEventsbbMask  = 0x1
)

// GetEventsbb TWI byte boundary, generated before each byte that is sent or received
func (r *RegisterEventsbbType) GetEventsbb() RegisterEventsbbFieldEvents_bbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsbbFieldEventsbbMask) != 0
}

// SetEventsbb TWI byte boundary, generated before each byte that is sent or received
func (r *RegisterEventsbbType) SetEventsbb(value RegisterEventsbbFieldEvents_bbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsbbFieldEventsbbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsbbFieldEventsbbMask)
	}
}

// RegisterEventssuspendedType TWI entered the suspended state
type RegisterEventssuspendedType uint32

func (r *RegisterEventssuspendedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventssuspendedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventssuspendedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventssuspendedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventssuspendedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventssuspendedFieldEvents_suspendedEnumType bool

const (
	// RegisterEventssuspendedFieldEventssuspendedEnumNotgenerated Event not generated
	RegisterEventssuspendedFieldEventssuspendedEnumNotgenerated RegisterEventssuspendedFieldEvents_suspendedEnumType = false

	// RegisterEventssuspendedFieldEventssuspendedEnumGenerated Event generated
	RegisterEventssuspendedFieldEventssuspendedEnumGenerated RegisterEventssuspendedFieldEvents_suspendedEnumType = true

	RegisterEventssuspendedFieldEventssuspendedShift = 0
	RegisterEventssuspendedFieldEventssuspendedMask  = 0x1
)

// GetEventssuspended TWI entered the suspended state
func (r *RegisterEventssuspendedType) GetEventssuspended() RegisterEventssuspendedFieldEvents_suspendedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventssuspendedFieldEventssuspendedMask) != 0
}

// SetEventssuspended TWI entered the suspended state
func (r *RegisterEventssuspendedType) SetEventssuspended(value RegisterEventssuspendedFieldEvents_suspendedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventssuspendedFieldEventssuspendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventssuspendedFieldEventssuspendedMask)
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

type RegisterShortsFieldBb_suspendEnumType bool

const (
	// RegisterShortsFieldBbsuspendEnumDisabled Disable shortcut
	RegisterShortsFieldBbsuspendEnumDisabled RegisterShortsFieldBb_suspendEnumType = false

	// RegisterShortsFieldBbsuspendEnumEnabled Enable shortcut
	RegisterShortsFieldBbsuspendEnumEnabled RegisterShortsFieldBb_suspendEnumType = true

	RegisterShortsFieldBbsuspendShift = 0
	RegisterShortsFieldBbsuspendMask  = 0x1
)

// GetBbsuspend Shortcut between event BB and task SUSPEND
func (r *RegisterShortsType) GetBbsuspend() RegisterShortsFieldBb_suspendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldBbsuspendMask) != 0
}

// SetBbsuspend Shortcut between event BB and task SUSPEND
func (r *RegisterShortsType) SetBbsuspend(value RegisterShortsFieldBb_suspendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldBbsuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldBbsuspendMask)
	}
}

type RegisterShortsFieldBb_stopEnumType bool

const (
	// RegisterShortsFieldBbstopEnumDisabled Disable shortcut
	RegisterShortsFieldBbstopEnumDisabled RegisterShortsFieldBb_stopEnumType = false

	// RegisterShortsFieldBbstopEnumEnabled Enable shortcut
	RegisterShortsFieldBbstopEnumEnabled RegisterShortsFieldBb_stopEnumType = true

	RegisterShortsFieldBbstopShift = 1
	RegisterShortsFieldBbstopMask  = 0x2
)

// GetBbstop Shortcut between event BB and task STOP
func (r *RegisterShortsType) GetBbstop() RegisterShortsFieldBb_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldBbstopMask) != 0
}

// SetBbstop Shortcut between event BB and task STOP
func (r *RegisterShortsType) SetBbstop(value RegisterShortsFieldBb_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldBbstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldBbstopMask)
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

type RegisterIntensetFieldRxdreadyEnumType bool

const (
	// RegisterIntensetFieldRxdreadyEnumDisabled Read: Disabled
	RegisterIntensetFieldRxdreadyEnumDisabled RegisterIntensetFieldRxdreadyEnumType = false

	// RegisterIntensetFieldRxdreadyEnumEnabled Read: Enabled
	RegisterIntensetFieldRxdreadyEnumEnabled RegisterIntensetFieldRxdreadyEnumType = true

	// RegisterIntensetFieldRxdreadyEnumSet Enable
	RegisterIntensetFieldRxdreadyEnumSet RegisterIntensetFieldRxdreadyEnumType = true

	RegisterIntensetFieldRxdreadyShift = 2
	RegisterIntensetFieldRxdreadyMask  = 0x4
)

// GetRxdready Write '1' to enable interrupt for event RXDREADY
func (r *RegisterIntensetType) GetRxdready() RegisterIntensetFieldRxdreadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxdreadyMask) != 0
}

// SetRxdready Write '1' to enable interrupt for event RXDREADY
func (r *RegisterIntensetType) SetRxdready(value RegisterIntensetFieldRxdreadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxdreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxdreadyMask)
	}
}

type RegisterIntensetFieldTxdsentEnumType bool

const (
	// RegisterIntensetFieldTxdsentEnumDisabled Read: Disabled
	RegisterIntensetFieldTxdsentEnumDisabled RegisterIntensetFieldTxdsentEnumType = false

	// RegisterIntensetFieldTxdsentEnumEnabled Read: Enabled
	RegisterIntensetFieldTxdsentEnumEnabled RegisterIntensetFieldTxdsentEnumType = true

	// RegisterIntensetFieldTxdsentEnumSet Enable
	RegisterIntensetFieldTxdsentEnumSet RegisterIntensetFieldTxdsentEnumType = true

	RegisterIntensetFieldTxdsentShift = 7
	RegisterIntensetFieldTxdsentMask  = 0x80
)

// GetTxdsent Write '1' to enable interrupt for event TXDSENT
func (r *RegisterIntensetType) GetTxdsent() RegisterIntensetFieldTxdsentEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTxdsentMask) != 0
}

// SetTxdsent Write '1' to enable interrupt for event TXDSENT
func (r *RegisterIntensetType) SetTxdsent(value RegisterIntensetFieldTxdsentEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTxdsentMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTxdsentMask)
	}
}

type RegisterIntensetFieldErrorEnumType bool

const (
	// RegisterIntensetFieldErrorEnumDisabled Read: Disabled
	RegisterIntensetFieldErrorEnumDisabled RegisterIntensetFieldErrorEnumType = false

	// RegisterIntensetFieldErrorEnumEnabled Read: Enabled
	RegisterIntensetFieldErrorEnumEnabled RegisterIntensetFieldErrorEnumType = true

	// RegisterIntensetFieldErrorEnumSet Enable
	RegisterIntensetFieldErrorEnumSet RegisterIntensetFieldErrorEnumType = true

	RegisterIntensetFieldErrorShift = 9
	RegisterIntensetFieldErrorMask  = 0x200
)

// GetError Write '1' to enable interrupt for event ERROR
func (r *RegisterIntensetType) GetError() RegisterIntensetFieldErrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldErrorMask) != 0
}

// SetError Write '1' to enable interrupt for event ERROR
func (r *RegisterIntensetType) SetError(value RegisterIntensetFieldErrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldErrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldErrorMask)
	}
}

type RegisterIntensetFieldBbEnumType bool

const (
	// RegisterIntensetFieldBbEnumDisabled Read: Disabled
	RegisterIntensetFieldBbEnumDisabled RegisterIntensetFieldBbEnumType = false

	// RegisterIntensetFieldBbEnumEnabled Read: Enabled
	RegisterIntensetFieldBbEnumEnabled RegisterIntensetFieldBbEnumType = true

	// RegisterIntensetFieldBbEnumSet Enable
	RegisterIntensetFieldBbEnumSet RegisterIntensetFieldBbEnumType = true

	RegisterIntensetFieldBbShift = 14
	RegisterIntensetFieldBbMask  = 0x4000
)

// GetBb Write '1' to enable interrupt for event BB
func (r *RegisterIntensetType) GetBb() RegisterIntensetFieldBbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldBbMask) != 0
}

// SetBb Write '1' to enable interrupt for event BB
func (r *RegisterIntensetType) SetBb(value RegisterIntensetFieldBbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldBbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldBbMask)
	}
}

type RegisterIntensetFieldSuspendedEnumType bool

const (
	// RegisterIntensetFieldSuspendedEnumDisabled Read: Disabled
	RegisterIntensetFieldSuspendedEnumDisabled RegisterIntensetFieldSuspendedEnumType = false

	// RegisterIntensetFieldSuspendedEnumEnabled Read: Enabled
	RegisterIntensetFieldSuspendedEnumEnabled RegisterIntensetFieldSuspendedEnumType = true

	// RegisterIntensetFieldSuspendedEnumSet Enable
	RegisterIntensetFieldSuspendedEnumSet RegisterIntensetFieldSuspendedEnumType = true

	RegisterIntensetFieldSuspendedShift = 18
	RegisterIntensetFieldSuspendedMask  = 0x40000
)

// GetSuspended Write '1' to enable interrupt for event SUSPENDED
func (r *RegisterIntensetType) GetSuspended() RegisterIntensetFieldSuspendedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSuspendedMask) != 0
}

// SetSuspended Write '1' to enable interrupt for event SUSPENDED
func (r *RegisterIntensetType) SetSuspended(value RegisterIntensetFieldSuspendedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSuspendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSuspendedMask)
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

type RegisterIntenclrFieldRxdreadyEnumType bool

const (
	// RegisterIntenclrFieldRxdreadyEnumDisabled Read: Disabled
	RegisterIntenclrFieldRxdreadyEnumDisabled RegisterIntenclrFieldRxdreadyEnumType = false

	// RegisterIntenclrFieldRxdreadyEnumEnabled Read: Enabled
	RegisterIntenclrFieldRxdreadyEnumEnabled RegisterIntenclrFieldRxdreadyEnumType = true

	// RegisterIntenclrFieldRxdreadyEnumClear Disable
	RegisterIntenclrFieldRxdreadyEnumClear RegisterIntenclrFieldRxdreadyEnumType = true

	RegisterIntenclrFieldRxdreadyShift = 2
	RegisterIntenclrFieldRxdreadyMask  = 0x4
)

// GetRxdready Write '1' to disable interrupt for event RXDREADY
func (r *RegisterIntenclrType) GetRxdready() RegisterIntenclrFieldRxdreadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxdreadyMask) != 0
}

// SetRxdready Write '1' to disable interrupt for event RXDREADY
func (r *RegisterIntenclrType) SetRxdready(value RegisterIntenclrFieldRxdreadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxdreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxdreadyMask)
	}
}

type RegisterIntenclrFieldTxdsentEnumType bool

const (
	// RegisterIntenclrFieldTxdsentEnumDisabled Read: Disabled
	RegisterIntenclrFieldTxdsentEnumDisabled RegisterIntenclrFieldTxdsentEnumType = false

	// RegisterIntenclrFieldTxdsentEnumEnabled Read: Enabled
	RegisterIntenclrFieldTxdsentEnumEnabled RegisterIntenclrFieldTxdsentEnumType = true

	// RegisterIntenclrFieldTxdsentEnumClear Disable
	RegisterIntenclrFieldTxdsentEnumClear RegisterIntenclrFieldTxdsentEnumType = true

	RegisterIntenclrFieldTxdsentShift = 7
	RegisterIntenclrFieldTxdsentMask  = 0x80
)

// GetTxdsent Write '1' to disable interrupt for event TXDSENT
func (r *RegisterIntenclrType) GetTxdsent() RegisterIntenclrFieldTxdsentEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTxdsentMask) != 0
}

// SetTxdsent Write '1' to disable interrupt for event TXDSENT
func (r *RegisterIntenclrType) SetTxdsent(value RegisterIntenclrFieldTxdsentEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTxdsentMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTxdsentMask)
	}
}

type RegisterIntenclrFieldErrorEnumType bool

const (
	// RegisterIntenclrFieldErrorEnumDisabled Read: Disabled
	RegisterIntenclrFieldErrorEnumDisabled RegisterIntenclrFieldErrorEnumType = false

	// RegisterIntenclrFieldErrorEnumEnabled Read: Enabled
	RegisterIntenclrFieldErrorEnumEnabled RegisterIntenclrFieldErrorEnumType = true

	// RegisterIntenclrFieldErrorEnumClear Disable
	RegisterIntenclrFieldErrorEnumClear RegisterIntenclrFieldErrorEnumType = true

	RegisterIntenclrFieldErrorShift = 9
	RegisterIntenclrFieldErrorMask  = 0x200
)

// GetError Write '1' to disable interrupt for event ERROR
func (r *RegisterIntenclrType) GetError() RegisterIntenclrFieldErrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldErrorMask) != 0
}

// SetError Write '1' to disable interrupt for event ERROR
func (r *RegisterIntenclrType) SetError(value RegisterIntenclrFieldErrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldErrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldErrorMask)
	}
}

type RegisterIntenclrFieldBbEnumType bool

const (
	// RegisterIntenclrFieldBbEnumDisabled Read: Disabled
	RegisterIntenclrFieldBbEnumDisabled RegisterIntenclrFieldBbEnumType = false

	// RegisterIntenclrFieldBbEnumEnabled Read: Enabled
	RegisterIntenclrFieldBbEnumEnabled RegisterIntenclrFieldBbEnumType = true

	// RegisterIntenclrFieldBbEnumClear Disable
	RegisterIntenclrFieldBbEnumClear RegisterIntenclrFieldBbEnumType = true

	RegisterIntenclrFieldBbShift = 14
	RegisterIntenclrFieldBbMask  = 0x4000
)

// GetBb Write '1' to disable interrupt for event BB
func (r *RegisterIntenclrType) GetBb() RegisterIntenclrFieldBbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldBbMask) != 0
}

// SetBb Write '1' to disable interrupt for event BB
func (r *RegisterIntenclrType) SetBb(value RegisterIntenclrFieldBbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldBbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldBbMask)
	}
}

type RegisterIntenclrFieldSuspendedEnumType bool

const (
	// RegisterIntenclrFieldSuspendedEnumDisabled Read: Disabled
	RegisterIntenclrFieldSuspendedEnumDisabled RegisterIntenclrFieldSuspendedEnumType = false

	// RegisterIntenclrFieldSuspendedEnumEnabled Read: Enabled
	RegisterIntenclrFieldSuspendedEnumEnabled RegisterIntenclrFieldSuspendedEnumType = true

	// RegisterIntenclrFieldSuspendedEnumClear Disable
	RegisterIntenclrFieldSuspendedEnumClear RegisterIntenclrFieldSuspendedEnumType = true

	RegisterIntenclrFieldSuspendedShift = 18
	RegisterIntenclrFieldSuspendedMask  = 0x40000
)

// GetSuspended Write '1' to disable interrupt for event SUSPENDED
func (r *RegisterIntenclrType) GetSuspended() RegisterIntenclrFieldSuspendedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSuspendedMask) != 0
}

// SetSuspended Write '1' to disable interrupt for event SUSPENDED
func (r *RegisterIntenclrType) SetSuspended(value RegisterIntenclrFieldSuspendedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSuspendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSuspendedMask)
	}
}

// RegisterErrorsrcType Error source
type RegisterErrorsrcType uint32

func (r *RegisterErrorsrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErrorsrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErrorsrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErrorsrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErrorsrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterErrorsrcFieldOverrunEnumType bool

const (
	// RegisterErrorsrcFieldOverrunEnumNotpresent Read: no overrun occured
	RegisterErrorsrcFieldOverrunEnumNotpresent RegisterErrorsrcFieldOverrunEnumType = false

	// RegisterErrorsrcFieldOverrunEnumPresent Read: overrun occured
	RegisterErrorsrcFieldOverrunEnumPresent RegisterErrorsrcFieldOverrunEnumType = true

	RegisterErrorsrcFieldOverrunShift = 0
	RegisterErrorsrcFieldOverrunMask  = 0x1
)

// GetOverrun Overrun error
func (r *RegisterErrorsrcType) GetOverrun() RegisterErrorsrcFieldOverrunEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorsrcFieldOverrunMask) != 0
}

// SetOverrun Overrun error
func (r *RegisterErrorsrcType) SetOverrun(value RegisterErrorsrcFieldOverrunEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorsrcFieldOverrunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorsrcFieldOverrunMask)
	}
}

type RegisterErrorsrcFieldAnackEnumType bool

const (
	// RegisterErrorsrcFieldAnackEnumNotpresent Read: error not present
	RegisterErrorsrcFieldAnackEnumNotpresent RegisterErrorsrcFieldAnackEnumType = false

	// RegisterErrorsrcFieldAnackEnumPresent Read: error present
	RegisterErrorsrcFieldAnackEnumPresent RegisterErrorsrcFieldAnackEnumType = true

	RegisterErrorsrcFieldAnackShift = 1
	RegisterErrorsrcFieldAnackMask  = 0x2
)

// GetAnack NACK received after sending the address (write '1' to clear)
func (r *RegisterErrorsrcType) GetAnack() RegisterErrorsrcFieldAnackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorsrcFieldAnackMask) != 0
}

// SetAnack NACK received after sending the address (write '1' to clear)
func (r *RegisterErrorsrcType) SetAnack(value RegisterErrorsrcFieldAnackEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorsrcFieldAnackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorsrcFieldAnackMask)
	}
}

type RegisterErrorsrcFieldDnackEnumType bool

const (
	// RegisterErrorsrcFieldDnackEnumNotpresent Read: error not present
	RegisterErrorsrcFieldDnackEnumNotpresent RegisterErrorsrcFieldDnackEnumType = false

	// RegisterErrorsrcFieldDnackEnumPresent Read: error present
	RegisterErrorsrcFieldDnackEnumPresent RegisterErrorsrcFieldDnackEnumType = true

	RegisterErrorsrcFieldDnackShift = 2
	RegisterErrorsrcFieldDnackMask  = 0x4
)

// GetDnack NACK received after sending a data byte (write '1' to clear)
func (r *RegisterErrorsrcType) GetDnack() RegisterErrorsrcFieldDnackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorsrcFieldDnackMask) != 0
}

// SetDnack NACK received after sending a data byte (write '1' to clear)
func (r *RegisterErrorsrcType) SetDnack(value RegisterErrorsrcFieldDnackEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorsrcFieldDnackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorsrcFieldDnackMask)
	}
}

// RegisterEnableType Enable TWI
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
	// RegisterEnableFieldEnableEnumDisabled Disable TWI
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable TWI
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x5

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0xf
)

// GetEnable Enable or disable TWI
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable TWI
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
}

// RegisterRxdType RXD register
type RegisterRxdType uint32

func (r *RegisterRxdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxdFieldRxdShift = 0
	RegisterRxdFieldRxdMask  = 0xff
)

// GetRxd RXD register
func (r *RegisterRxdType) GetRxd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxdFieldRxdMask) >> RegisterRxdFieldRxdShift)
}

// RegisterTxdType TXD register
type RegisterTxdType uint32

func (r *RegisterTxdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxdFieldTxdShift = 0
	RegisterTxdFieldTxdMask  = 0xff
)

// GetTxd TXD register
func (r *RegisterTxdType) GetTxd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxdFieldTxdMask) >> RegisterTxdFieldTxdShift)
}

// SetTxd TXD register
func (r *RegisterTxdType) SetTxd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxdFieldTxdMask)|(uint32(value)<<RegisterTxdFieldTxdShift))
}

// RegisterFrequencyType TWI frequency. Accuracy depends on the HFCLK source selected.
type RegisterFrequencyType uint32

func (r *RegisterFrequencyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrequencyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrequencyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrequencyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrequencyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFrequencyFieldFrequencyEnumType uint32

const (
	// RegisterFrequencyFieldFrequencyEnumK100 100 kbps
	RegisterFrequencyFieldFrequencyEnumK100 RegisterFrequencyFieldFrequencyEnumType = 0x1980000

	// RegisterFrequencyFieldFrequencyEnumK250 250 kbps
	RegisterFrequencyFieldFrequencyEnumK250 RegisterFrequencyFieldFrequencyEnumType = 0x4000000

	// RegisterFrequencyFieldFrequencyEnumK400 400 kbps (actual rate 410.256 kbps)
	RegisterFrequencyFieldFrequencyEnumK400 RegisterFrequencyFieldFrequencyEnumType = 0x6680000

	RegisterFrequencyFieldFrequencyShift = 0
	RegisterFrequencyFieldFrequencyMask  = 0xffffffff
)

// GetFrequency TWI master clock frequency
func (r *RegisterFrequencyType) GetFrequency() RegisterFrequencyFieldFrequencyEnumType {
	return RegisterFrequencyFieldFrequencyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFrequencyFieldFrequencyMask) >> RegisterFrequencyFieldFrequencyShift)
}

// SetFrequency TWI master clock frequency
func (r *RegisterFrequencyType) SetFrequency(value RegisterFrequencyFieldFrequencyEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFrequencyFieldFrequencyMask)|(uint32(value)<<RegisterFrequencyFieldFrequencyShift))
}

// RegisterAddressType Address used in the TWI transfer
type RegisterAddressType uint32

func (r *RegisterAddressType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddressType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddressType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddressType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddressType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddressFieldAddressShift = 0
	RegisterAddressFieldAddressMask  = 0x7f
)

// GetAddress Address used in the TWI transfer
func (r *RegisterAddressType) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddressFieldAddressMask) >> RegisterAddressFieldAddressShift)
}

// SetAddress Address used in the TWI transfer
func (r *RegisterAddressType) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddressFieldAddressMask)|(uint32(value)<<RegisterAddressFieldAddressShift))
}

// RegisterSclType Pin select for SCL
type RegisterSclType uint32

func (r *RegisterSclType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclFieldPinShift = 0
	RegisterSclFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterSclType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclFieldPinMask) >> RegisterSclFieldPinShift)
}

// SetPin Pin number
func (r *RegisterSclType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclFieldPinMask)|(uint32(value)<<RegisterSclFieldPinShift))
}

const (
	RegisterSclFieldPortShift = 5
	RegisterSclFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterSclType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterSclType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSclFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSclFieldPortMask)
	}
}

type RegisterSclFieldConnectEnumType bool

const (
	// RegisterSclFieldConnectEnumDisconnected Disconnect
	RegisterSclFieldConnectEnumDisconnected RegisterSclFieldConnectEnumType = true

	// RegisterSclFieldConnectEnumConnected Connect
	RegisterSclFieldConnectEnumConnected RegisterSclFieldConnectEnumType = false

	RegisterSclFieldConnectShift = 31
	RegisterSclFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterSclType) GetConnect() RegisterSclFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterSclType) SetConnect(value RegisterSclFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSclFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSclFieldConnectMask)
	}
}

// RegisterSdaType Pin select for SDA
type RegisterSdaType uint32

func (r *RegisterSdaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdaFieldPinShift = 0
	RegisterSdaFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterSdaType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdaFieldPinMask) >> RegisterSdaFieldPinShift)
}

// SetPin Pin number
func (r *RegisterSdaType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdaFieldPinMask)|(uint32(value)<<RegisterSdaFieldPinShift))
}

const (
	RegisterSdaFieldPortShift = 5
	RegisterSdaFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterSdaType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdaFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterSdaType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdaFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdaFieldPortMask)
	}
}

type RegisterSdaFieldConnectEnumType bool

const (
	// RegisterSdaFieldConnectEnumDisconnected Disconnect
	RegisterSdaFieldConnectEnumDisconnected RegisterSdaFieldConnectEnumType = true

	// RegisterSdaFieldConnectEnumConnected Connect
	RegisterSdaFieldConnectEnumConnected RegisterSdaFieldConnectEnumType = false

	RegisterSdaFieldConnectShift = 31
	RegisterSdaFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterSdaType) GetConnect() RegisterSdaFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdaFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterSdaType) SetConnect(value RegisterSdaFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdaFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdaFieldConnectMask)
	}
}
