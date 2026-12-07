//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package twim0

import (
	"unsafe"
	"volatile"
)

var (
	Twim0 = (*_twim0)(unsafe.Pointer(uintptr(0x40003000)))
	Twim1 = (*_twim0)(unsafe.Pointer(uintptr(0x40004000)))

	Instances = [2]*_twim0{
		Twim0,
		Twim1,
	}
)

type _twim0 struct {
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
	_               [28]byte
	Eventserror     RegisterEventserrorType
	_               [32]byte
	Eventssuspended RegisterEventssuspendedType
	Eventsrxstarted RegisterEventsrxstartedType
	Eventstxstarted RegisterEventstxstartedType
	_               [8]byte
	Eventslastrx    RegisterEventslastrxType
	Eventslasttx    RegisterEventslasttxType
	_               [156]byte
	Shorts          RegisterShortsType
	_               [252]byte
	Inten           RegisterIntenType
	Intenset        RegisterIntensetType
	Intenclr        RegisterIntenclrType
	_               [440]byte
	Errorsrc        RegisterErrorsrcType
	_               [56]byte
	Enable          RegisterEnableType
	_               [4]byte
	Psel            _subPsel
	_               [20]byte
	Frequency       RegisterFrequencyType
	_               [12]byte
	Rxd             _subRxd
	Txd             _subTxd
	_               [52]byte
	Address         RegisterAddressType
}

type _subPsel struct {
	Scl RegisterSclType
	Sda RegisterSdaType
}

type _subRxd struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterMaxcntType
	Amount RegisterAmountType
	List   RegisterListType
}

type _subTxd struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterMaxcntType
	Amount RegisterAmountType
	List   RegisterListType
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

// RegisterTasksstopType Stop TWI transaction. Must be issued while the TWI master is not suspended.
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

// SetTasksstop Stop TWI transaction. Must be issued while the TWI master is not suspended.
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

// RegisterEventssuspendedType SUSPEND task has been issued, TWI traffic is now suspended.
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

// GetEventssuspended SUSPEND task has been issued, TWI traffic is now suspended.
func (r *RegisterEventssuspendedType) GetEventssuspended() RegisterEventssuspendedFieldEvents_suspendedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventssuspendedFieldEventssuspendedMask) != 0
}

// SetEventssuspended SUSPEND task has been issued, TWI traffic is now suspended.
func (r *RegisterEventssuspendedType) SetEventssuspended(value RegisterEventssuspendedFieldEvents_suspendedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventssuspendedFieldEventssuspendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventssuspendedFieldEventssuspendedMask)
	}
}

// RegisterEventsrxstartedType Receive sequence started
type RegisterEventsrxstartedType uint32

func (r *RegisterEventsrxstartedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrxstartedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrxstartedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrxstartedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrxstartedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrxstartedFieldEvents_rxstartedEnumType bool

const (
	// RegisterEventsrxstartedFieldEventsrxstartedEnumNotgenerated Event not generated
	RegisterEventsrxstartedFieldEventsrxstartedEnumNotgenerated RegisterEventsrxstartedFieldEvents_rxstartedEnumType = false

	// RegisterEventsrxstartedFieldEventsrxstartedEnumGenerated Event generated
	RegisterEventsrxstartedFieldEventsrxstartedEnumGenerated RegisterEventsrxstartedFieldEvents_rxstartedEnumType = true

	RegisterEventsrxstartedFieldEventsrxstartedShift = 0
	RegisterEventsrxstartedFieldEventsrxstartedMask  = 0x1
)

// GetEventsrxstarted Receive sequence started
func (r *RegisterEventsrxstartedType) GetEventsrxstarted() RegisterEventsrxstartedFieldEvents_rxstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxstartedFieldEventsrxstartedMask) != 0
}

// SetEventsrxstarted Receive sequence started
func (r *RegisterEventsrxstartedType) SetEventsrxstarted(value RegisterEventsrxstartedFieldEvents_rxstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxstartedFieldEventsrxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxstartedFieldEventsrxstartedMask)
	}
}

// RegisterEventstxstartedType Transmit sequence started
type RegisterEventstxstartedType uint32

func (r *RegisterEventstxstartedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstxstartedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstxstartedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstxstartedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstxstartedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstxstartedFieldEvents_txstartedEnumType bool

const (
	// RegisterEventstxstartedFieldEventstxstartedEnumNotgenerated Event not generated
	RegisterEventstxstartedFieldEventstxstartedEnumNotgenerated RegisterEventstxstartedFieldEvents_txstartedEnumType = false

	// RegisterEventstxstartedFieldEventstxstartedEnumGenerated Event generated
	RegisterEventstxstartedFieldEventstxstartedEnumGenerated RegisterEventstxstartedFieldEvents_txstartedEnumType = true

	RegisterEventstxstartedFieldEventstxstartedShift = 0
	RegisterEventstxstartedFieldEventstxstartedMask  = 0x1
)

// GetEventstxstarted Transmit sequence started
func (r *RegisterEventstxstartedType) GetEventstxstarted() RegisterEventstxstartedFieldEvents_txstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstxstartedFieldEventstxstartedMask) != 0
}

// SetEventstxstarted Transmit sequence started
func (r *RegisterEventstxstartedType) SetEventstxstarted(value RegisterEventstxstartedFieldEvents_txstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstxstartedFieldEventstxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstxstartedFieldEventstxstartedMask)
	}
}

// RegisterEventslastrxType Byte boundary, starting to receive the last byte
type RegisterEventslastrxType uint32

func (r *RegisterEventslastrxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventslastrxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventslastrxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventslastrxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventslastrxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventslastrxFieldEvents_lastrxEnumType bool

const (
	// RegisterEventslastrxFieldEventslastrxEnumNotgenerated Event not generated
	RegisterEventslastrxFieldEventslastrxEnumNotgenerated RegisterEventslastrxFieldEvents_lastrxEnumType = false

	// RegisterEventslastrxFieldEventslastrxEnumGenerated Event generated
	RegisterEventslastrxFieldEventslastrxEnumGenerated RegisterEventslastrxFieldEvents_lastrxEnumType = true

	RegisterEventslastrxFieldEventslastrxShift = 0
	RegisterEventslastrxFieldEventslastrxMask  = 0x1
)

// GetEventslastrx Byte boundary, starting to receive the last byte
func (r *RegisterEventslastrxType) GetEventslastrx() RegisterEventslastrxFieldEvents_lastrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventslastrxFieldEventslastrxMask) != 0
}

// SetEventslastrx Byte boundary, starting to receive the last byte
func (r *RegisterEventslastrxType) SetEventslastrx(value RegisterEventslastrxFieldEvents_lastrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventslastrxFieldEventslastrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventslastrxFieldEventslastrxMask)
	}
}

// RegisterEventslasttxType Byte boundary, starting to transmit the last byte
type RegisterEventslasttxType uint32

func (r *RegisterEventslasttxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventslasttxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventslasttxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventslasttxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventslasttxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventslasttxFieldEvents_lasttxEnumType bool

const (
	// RegisterEventslasttxFieldEventslasttxEnumNotgenerated Event not generated
	RegisterEventslasttxFieldEventslasttxEnumNotgenerated RegisterEventslasttxFieldEvents_lasttxEnumType = false

	// RegisterEventslasttxFieldEventslasttxEnumGenerated Event generated
	RegisterEventslasttxFieldEventslasttxEnumGenerated RegisterEventslasttxFieldEvents_lasttxEnumType = true

	RegisterEventslasttxFieldEventslasttxShift = 0
	RegisterEventslasttxFieldEventslasttxMask  = 0x1
)

// GetEventslasttx Byte boundary, starting to transmit the last byte
func (r *RegisterEventslasttxType) GetEventslasttx() RegisterEventslasttxFieldEvents_lasttxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventslasttxFieldEventslasttxMask) != 0
}

// SetEventslasttx Byte boundary, starting to transmit the last byte
func (r *RegisterEventslasttxType) SetEventslasttx(value RegisterEventslasttxFieldEvents_lasttxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventslasttxFieldEventslasttxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventslasttxFieldEventslasttxMask)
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

type RegisterShortsFieldLasttx_startrxEnumType bool

const (
	// RegisterShortsFieldLasttxstartrxEnumDisabled Disable shortcut
	RegisterShortsFieldLasttxstartrxEnumDisabled RegisterShortsFieldLasttx_startrxEnumType = false

	// RegisterShortsFieldLasttxstartrxEnumEnabled Enable shortcut
	RegisterShortsFieldLasttxstartrxEnumEnabled RegisterShortsFieldLasttx_startrxEnumType = true

	RegisterShortsFieldLasttxstartrxShift = 7
	RegisterShortsFieldLasttxstartrxMask  = 0x80
)

// GetLasttxstartrx Shortcut between event LASTTX and task STARTRX
func (r *RegisterShortsType) GetLasttxstartrx() RegisterShortsFieldLasttx_startrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldLasttxstartrxMask) != 0
}

// SetLasttxstartrx Shortcut between event LASTTX and task STARTRX
func (r *RegisterShortsType) SetLasttxstartrx(value RegisterShortsFieldLasttx_startrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldLasttxstartrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldLasttxstartrxMask)
	}
}

type RegisterShortsFieldLasttx_suspendEnumType bool

const (
	// RegisterShortsFieldLasttxsuspendEnumDisabled Disable shortcut
	RegisterShortsFieldLasttxsuspendEnumDisabled RegisterShortsFieldLasttx_suspendEnumType = false

	// RegisterShortsFieldLasttxsuspendEnumEnabled Enable shortcut
	RegisterShortsFieldLasttxsuspendEnumEnabled RegisterShortsFieldLasttx_suspendEnumType = true

	RegisterShortsFieldLasttxsuspendShift = 8
	RegisterShortsFieldLasttxsuspendMask  = 0x100
)

// GetLasttxsuspend Shortcut between event LASTTX and task SUSPEND
func (r *RegisterShortsType) GetLasttxsuspend() RegisterShortsFieldLasttx_suspendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldLasttxsuspendMask) != 0
}

// SetLasttxsuspend Shortcut between event LASTTX and task SUSPEND
func (r *RegisterShortsType) SetLasttxsuspend(value RegisterShortsFieldLasttx_suspendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldLasttxsuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldLasttxsuspendMask)
	}
}

type RegisterShortsFieldLasttx_stopEnumType bool

const (
	// RegisterShortsFieldLasttxstopEnumDisabled Disable shortcut
	RegisterShortsFieldLasttxstopEnumDisabled RegisterShortsFieldLasttx_stopEnumType = false

	// RegisterShortsFieldLasttxstopEnumEnabled Enable shortcut
	RegisterShortsFieldLasttxstopEnumEnabled RegisterShortsFieldLasttx_stopEnumType = true

	RegisterShortsFieldLasttxstopShift = 9
	RegisterShortsFieldLasttxstopMask  = 0x200
)

// GetLasttxstop Shortcut between event LASTTX and task STOP
func (r *RegisterShortsType) GetLasttxstop() RegisterShortsFieldLasttx_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldLasttxstopMask) != 0
}

// SetLasttxstop Shortcut between event LASTTX and task STOP
func (r *RegisterShortsType) SetLasttxstop(value RegisterShortsFieldLasttx_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldLasttxstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldLasttxstopMask)
	}
}

type RegisterShortsFieldLastrx_starttxEnumType bool

const (
	// RegisterShortsFieldLastrxstarttxEnumDisabled Disable shortcut
	RegisterShortsFieldLastrxstarttxEnumDisabled RegisterShortsFieldLastrx_starttxEnumType = false

	// RegisterShortsFieldLastrxstarttxEnumEnabled Enable shortcut
	RegisterShortsFieldLastrxstarttxEnumEnabled RegisterShortsFieldLastrx_starttxEnumType = true

	RegisterShortsFieldLastrxstarttxShift = 10
	RegisterShortsFieldLastrxstarttxMask  = 0x400
)

// GetLastrxstarttx Shortcut between event LASTRX and task STARTTX
func (r *RegisterShortsType) GetLastrxstarttx() RegisterShortsFieldLastrx_starttxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldLastrxstarttxMask) != 0
}

// SetLastrxstarttx Shortcut between event LASTRX and task STARTTX
func (r *RegisterShortsType) SetLastrxstarttx(value RegisterShortsFieldLastrx_starttxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldLastrxstarttxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldLastrxstarttxMask)
	}
}

type RegisterShortsFieldLastrx_suspendEnumType bool

const (
	// RegisterShortsFieldLastrxsuspendEnumDisabled Disable shortcut
	RegisterShortsFieldLastrxsuspendEnumDisabled RegisterShortsFieldLastrx_suspendEnumType = false

	// RegisterShortsFieldLastrxsuspendEnumEnabled Enable shortcut
	RegisterShortsFieldLastrxsuspendEnumEnabled RegisterShortsFieldLastrx_suspendEnumType = true

	RegisterShortsFieldLastrxsuspendShift = 11
	RegisterShortsFieldLastrxsuspendMask  = 0x800
)

// GetLastrxsuspend Shortcut between event LASTRX and task SUSPEND
func (r *RegisterShortsType) GetLastrxsuspend() RegisterShortsFieldLastrx_suspendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldLastrxsuspendMask) != 0
}

// SetLastrxsuspend Shortcut between event LASTRX and task SUSPEND
func (r *RegisterShortsType) SetLastrxsuspend(value RegisterShortsFieldLastrx_suspendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldLastrxsuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldLastrxsuspendMask)
	}
}

type RegisterShortsFieldLastrx_stopEnumType bool

const (
	// RegisterShortsFieldLastrxstopEnumDisabled Disable shortcut
	RegisterShortsFieldLastrxstopEnumDisabled RegisterShortsFieldLastrx_stopEnumType = false

	// RegisterShortsFieldLastrxstopEnumEnabled Enable shortcut
	RegisterShortsFieldLastrxstopEnumEnabled RegisterShortsFieldLastrx_stopEnumType = true

	RegisterShortsFieldLastrxstopShift = 12
	RegisterShortsFieldLastrxstopMask  = 0x1000
)

// GetLastrxstop Shortcut between event LASTRX and task STOP
func (r *RegisterShortsType) GetLastrxstop() RegisterShortsFieldLastrx_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldLastrxstopMask) != 0
}

// SetLastrxstop Shortcut between event LASTRX and task STOP
func (r *RegisterShortsType) SetLastrxstop(value RegisterShortsFieldLastrx_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldLastrxstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldLastrxstopMask)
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

type RegisterIntenFieldErrorEnumType bool

const (
	// RegisterIntenFieldErrorEnumDisabled Disable
	RegisterIntenFieldErrorEnumDisabled RegisterIntenFieldErrorEnumType = false

	// RegisterIntenFieldErrorEnumEnabled Enable
	RegisterIntenFieldErrorEnumEnabled RegisterIntenFieldErrorEnumType = true

	RegisterIntenFieldErrorShift = 9
	RegisterIntenFieldErrorMask  = 0x200
)

// GetError Enable or disable interrupt for event ERROR
func (r *RegisterIntenType) GetError() RegisterIntenFieldErrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldErrorMask) != 0
}

// SetError Enable or disable interrupt for event ERROR
func (r *RegisterIntenType) SetError(value RegisterIntenFieldErrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldErrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldErrorMask)
	}
}

type RegisterIntenFieldSuspendedEnumType bool

const (
	// RegisterIntenFieldSuspendedEnumDisabled Disable
	RegisterIntenFieldSuspendedEnumDisabled RegisterIntenFieldSuspendedEnumType = false

	// RegisterIntenFieldSuspendedEnumEnabled Enable
	RegisterIntenFieldSuspendedEnumEnabled RegisterIntenFieldSuspendedEnumType = true

	RegisterIntenFieldSuspendedShift = 18
	RegisterIntenFieldSuspendedMask  = 0x40000
)

// GetSuspended Enable or disable interrupt for event SUSPENDED
func (r *RegisterIntenType) GetSuspended() RegisterIntenFieldSuspendedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldSuspendedMask) != 0
}

// SetSuspended Enable or disable interrupt for event SUSPENDED
func (r *RegisterIntenType) SetSuspended(value RegisterIntenFieldSuspendedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldSuspendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldSuspendedMask)
	}
}

type RegisterIntenFieldRxstartedEnumType bool

const (
	// RegisterIntenFieldRxstartedEnumDisabled Disable
	RegisterIntenFieldRxstartedEnumDisabled RegisterIntenFieldRxstartedEnumType = false

	// RegisterIntenFieldRxstartedEnumEnabled Enable
	RegisterIntenFieldRxstartedEnumEnabled RegisterIntenFieldRxstartedEnumType = true

	RegisterIntenFieldRxstartedShift = 19
	RegisterIntenFieldRxstartedMask  = 0x80000
)

// GetRxstarted Enable or disable interrupt for event RXSTARTED
func (r *RegisterIntenType) GetRxstarted() RegisterIntenFieldRxstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRxstartedMask) != 0
}

// SetRxstarted Enable or disable interrupt for event RXSTARTED
func (r *RegisterIntenType) SetRxstarted(value RegisterIntenFieldRxstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRxstartedMask)
	}
}

type RegisterIntenFieldTxstartedEnumType bool

const (
	// RegisterIntenFieldTxstartedEnumDisabled Disable
	RegisterIntenFieldTxstartedEnumDisabled RegisterIntenFieldTxstartedEnumType = false

	// RegisterIntenFieldTxstartedEnumEnabled Enable
	RegisterIntenFieldTxstartedEnumEnabled RegisterIntenFieldTxstartedEnumType = true

	RegisterIntenFieldTxstartedShift = 20
	RegisterIntenFieldTxstartedMask  = 0x100000
)

// GetTxstarted Enable or disable interrupt for event TXSTARTED
func (r *RegisterIntenType) GetTxstarted() RegisterIntenFieldTxstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldTxstartedMask) != 0
}

// SetTxstarted Enable or disable interrupt for event TXSTARTED
func (r *RegisterIntenType) SetTxstarted(value RegisterIntenFieldTxstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldTxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldTxstartedMask)
	}
}

type RegisterIntenFieldLastrxEnumType bool

const (
	// RegisterIntenFieldLastrxEnumDisabled Disable
	RegisterIntenFieldLastrxEnumDisabled RegisterIntenFieldLastrxEnumType = false

	// RegisterIntenFieldLastrxEnumEnabled Enable
	RegisterIntenFieldLastrxEnumEnabled RegisterIntenFieldLastrxEnumType = true

	RegisterIntenFieldLastrxShift = 23
	RegisterIntenFieldLastrxMask  = 0x800000
)

// GetLastrx Enable or disable interrupt for event LASTRX
func (r *RegisterIntenType) GetLastrx() RegisterIntenFieldLastrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldLastrxMask) != 0
}

// SetLastrx Enable or disable interrupt for event LASTRX
func (r *RegisterIntenType) SetLastrx(value RegisterIntenFieldLastrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldLastrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldLastrxMask)
	}
}

type RegisterIntenFieldLasttxEnumType bool

const (
	// RegisterIntenFieldLasttxEnumDisabled Disable
	RegisterIntenFieldLasttxEnumDisabled RegisterIntenFieldLasttxEnumType = false

	// RegisterIntenFieldLasttxEnumEnabled Enable
	RegisterIntenFieldLasttxEnumEnabled RegisterIntenFieldLasttxEnumType = true

	RegisterIntenFieldLasttxShift = 24
	RegisterIntenFieldLasttxMask  = 0x1000000
)

// GetLasttx Enable or disable interrupt for event LASTTX
func (r *RegisterIntenType) GetLasttx() RegisterIntenFieldLasttxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldLasttxMask) != 0
}

// SetLasttx Enable or disable interrupt for event LASTTX
func (r *RegisterIntenType) SetLasttx(value RegisterIntenFieldLasttxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldLasttxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldLasttxMask)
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

type RegisterIntensetFieldRxstartedEnumType bool

const (
	// RegisterIntensetFieldRxstartedEnumDisabled Read: Disabled
	RegisterIntensetFieldRxstartedEnumDisabled RegisterIntensetFieldRxstartedEnumType = false

	// RegisterIntensetFieldRxstartedEnumEnabled Read: Enabled
	RegisterIntensetFieldRxstartedEnumEnabled RegisterIntensetFieldRxstartedEnumType = true

	// RegisterIntensetFieldRxstartedEnumSet Enable
	RegisterIntensetFieldRxstartedEnumSet RegisterIntensetFieldRxstartedEnumType = true

	RegisterIntensetFieldRxstartedShift = 19
	RegisterIntensetFieldRxstartedMask  = 0x80000
)

// GetRxstarted Write '1' to enable interrupt for event RXSTARTED
func (r *RegisterIntensetType) GetRxstarted() RegisterIntensetFieldRxstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxstartedMask) != 0
}

// SetRxstarted Write '1' to enable interrupt for event RXSTARTED
func (r *RegisterIntensetType) SetRxstarted(value RegisterIntensetFieldRxstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxstartedMask)
	}
}

type RegisterIntensetFieldTxstartedEnumType bool

const (
	// RegisterIntensetFieldTxstartedEnumDisabled Read: Disabled
	RegisterIntensetFieldTxstartedEnumDisabled RegisterIntensetFieldTxstartedEnumType = false

	// RegisterIntensetFieldTxstartedEnumEnabled Read: Enabled
	RegisterIntensetFieldTxstartedEnumEnabled RegisterIntensetFieldTxstartedEnumType = true

	// RegisterIntensetFieldTxstartedEnumSet Enable
	RegisterIntensetFieldTxstartedEnumSet RegisterIntensetFieldTxstartedEnumType = true

	RegisterIntensetFieldTxstartedShift = 20
	RegisterIntensetFieldTxstartedMask  = 0x100000
)

// GetTxstarted Write '1' to enable interrupt for event TXSTARTED
func (r *RegisterIntensetType) GetTxstarted() RegisterIntensetFieldTxstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTxstartedMask) != 0
}

// SetTxstarted Write '1' to enable interrupt for event TXSTARTED
func (r *RegisterIntensetType) SetTxstarted(value RegisterIntensetFieldTxstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTxstartedMask)
	}
}

type RegisterIntensetFieldLastrxEnumType bool

const (
	// RegisterIntensetFieldLastrxEnumDisabled Read: Disabled
	RegisterIntensetFieldLastrxEnumDisabled RegisterIntensetFieldLastrxEnumType = false

	// RegisterIntensetFieldLastrxEnumEnabled Read: Enabled
	RegisterIntensetFieldLastrxEnumEnabled RegisterIntensetFieldLastrxEnumType = true

	// RegisterIntensetFieldLastrxEnumSet Enable
	RegisterIntensetFieldLastrxEnumSet RegisterIntensetFieldLastrxEnumType = true

	RegisterIntensetFieldLastrxShift = 23
	RegisterIntensetFieldLastrxMask  = 0x800000
)

// GetLastrx Write '1' to enable interrupt for event LASTRX
func (r *RegisterIntensetType) GetLastrx() RegisterIntensetFieldLastrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldLastrxMask) != 0
}

// SetLastrx Write '1' to enable interrupt for event LASTRX
func (r *RegisterIntensetType) SetLastrx(value RegisterIntensetFieldLastrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldLastrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldLastrxMask)
	}
}

type RegisterIntensetFieldLasttxEnumType bool

const (
	// RegisterIntensetFieldLasttxEnumDisabled Read: Disabled
	RegisterIntensetFieldLasttxEnumDisabled RegisterIntensetFieldLasttxEnumType = false

	// RegisterIntensetFieldLasttxEnumEnabled Read: Enabled
	RegisterIntensetFieldLasttxEnumEnabled RegisterIntensetFieldLasttxEnumType = true

	// RegisterIntensetFieldLasttxEnumSet Enable
	RegisterIntensetFieldLasttxEnumSet RegisterIntensetFieldLasttxEnumType = true

	RegisterIntensetFieldLasttxShift = 24
	RegisterIntensetFieldLasttxMask  = 0x1000000
)

// GetLasttx Write '1' to enable interrupt for event LASTTX
func (r *RegisterIntensetType) GetLasttx() RegisterIntensetFieldLasttxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldLasttxMask) != 0
}

// SetLasttx Write '1' to enable interrupt for event LASTTX
func (r *RegisterIntensetType) SetLasttx(value RegisterIntensetFieldLasttxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldLasttxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldLasttxMask)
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

type RegisterIntenclrFieldRxstartedEnumType bool

const (
	// RegisterIntenclrFieldRxstartedEnumDisabled Read: Disabled
	RegisterIntenclrFieldRxstartedEnumDisabled RegisterIntenclrFieldRxstartedEnumType = false

	// RegisterIntenclrFieldRxstartedEnumEnabled Read: Enabled
	RegisterIntenclrFieldRxstartedEnumEnabled RegisterIntenclrFieldRxstartedEnumType = true

	// RegisterIntenclrFieldRxstartedEnumClear Disable
	RegisterIntenclrFieldRxstartedEnumClear RegisterIntenclrFieldRxstartedEnumType = true

	RegisterIntenclrFieldRxstartedShift = 19
	RegisterIntenclrFieldRxstartedMask  = 0x80000
)

// GetRxstarted Write '1' to disable interrupt for event RXSTARTED
func (r *RegisterIntenclrType) GetRxstarted() RegisterIntenclrFieldRxstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxstartedMask) != 0
}

// SetRxstarted Write '1' to disable interrupt for event RXSTARTED
func (r *RegisterIntenclrType) SetRxstarted(value RegisterIntenclrFieldRxstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxstartedMask)
	}
}

type RegisterIntenclrFieldTxstartedEnumType bool

const (
	// RegisterIntenclrFieldTxstartedEnumDisabled Read: Disabled
	RegisterIntenclrFieldTxstartedEnumDisabled RegisterIntenclrFieldTxstartedEnumType = false

	// RegisterIntenclrFieldTxstartedEnumEnabled Read: Enabled
	RegisterIntenclrFieldTxstartedEnumEnabled RegisterIntenclrFieldTxstartedEnumType = true

	// RegisterIntenclrFieldTxstartedEnumClear Disable
	RegisterIntenclrFieldTxstartedEnumClear RegisterIntenclrFieldTxstartedEnumType = true

	RegisterIntenclrFieldTxstartedShift = 20
	RegisterIntenclrFieldTxstartedMask  = 0x100000
)

// GetTxstarted Write '1' to disable interrupt for event TXSTARTED
func (r *RegisterIntenclrType) GetTxstarted() RegisterIntenclrFieldTxstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTxstartedMask) != 0
}

// SetTxstarted Write '1' to disable interrupt for event TXSTARTED
func (r *RegisterIntenclrType) SetTxstarted(value RegisterIntenclrFieldTxstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTxstartedMask)
	}
}

type RegisterIntenclrFieldLastrxEnumType bool

const (
	// RegisterIntenclrFieldLastrxEnumDisabled Read: Disabled
	RegisterIntenclrFieldLastrxEnumDisabled RegisterIntenclrFieldLastrxEnumType = false

	// RegisterIntenclrFieldLastrxEnumEnabled Read: Enabled
	RegisterIntenclrFieldLastrxEnumEnabled RegisterIntenclrFieldLastrxEnumType = true

	// RegisterIntenclrFieldLastrxEnumClear Disable
	RegisterIntenclrFieldLastrxEnumClear RegisterIntenclrFieldLastrxEnumType = true

	RegisterIntenclrFieldLastrxShift = 23
	RegisterIntenclrFieldLastrxMask  = 0x800000
)

// GetLastrx Write '1' to disable interrupt for event LASTRX
func (r *RegisterIntenclrType) GetLastrx() RegisterIntenclrFieldLastrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldLastrxMask) != 0
}

// SetLastrx Write '1' to disable interrupt for event LASTRX
func (r *RegisterIntenclrType) SetLastrx(value RegisterIntenclrFieldLastrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldLastrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldLastrxMask)
	}
}

type RegisterIntenclrFieldLasttxEnumType bool

const (
	// RegisterIntenclrFieldLasttxEnumDisabled Read: Disabled
	RegisterIntenclrFieldLasttxEnumDisabled RegisterIntenclrFieldLasttxEnumType = false

	// RegisterIntenclrFieldLasttxEnumEnabled Read: Enabled
	RegisterIntenclrFieldLasttxEnumEnabled RegisterIntenclrFieldLasttxEnumType = true

	// RegisterIntenclrFieldLasttxEnumClear Disable
	RegisterIntenclrFieldLasttxEnumClear RegisterIntenclrFieldLasttxEnumType = true

	RegisterIntenclrFieldLasttxShift = 24
	RegisterIntenclrFieldLasttxMask  = 0x1000000
)

// GetLasttx Write '1' to disable interrupt for event LASTTX
func (r *RegisterIntenclrType) GetLasttx() RegisterIntenclrFieldLasttxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldLasttxMask) != 0
}

// SetLasttx Write '1' to disable interrupt for event LASTTX
func (r *RegisterIntenclrType) SetLasttx(value RegisterIntenclrFieldLasttxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldLasttxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldLasttxMask)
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
	// RegisterErrorsrcFieldOverrunEnumNotreceived Error did not occur
	RegisterErrorsrcFieldOverrunEnumNotreceived RegisterErrorsrcFieldOverrunEnumType = false

	// RegisterErrorsrcFieldOverrunEnumReceived Error occurred
	RegisterErrorsrcFieldOverrunEnumReceived RegisterErrorsrcFieldOverrunEnumType = true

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
	// RegisterErrorsrcFieldAnackEnumNotreceived Error did not occur
	RegisterErrorsrcFieldAnackEnumNotreceived RegisterErrorsrcFieldAnackEnumType = false

	// RegisterErrorsrcFieldAnackEnumReceived Error occurred
	RegisterErrorsrcFieldAnackEnumReceived RegisterErrorsrcFieldAnackEnumType = true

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
	// RegisterErrorsrcFieldDnackEnumNotreceived Error did not occur
	RegisterErrorsrcFieldDnackEnumNotreceived RegisterErrorsrcFieldDnackEnumType = false

	// RegisterErrorsrcFieldDnackEnumReceived Error occurred
	RegisterErrorsrcFieldDnackEnumReceived RegisterErrorsrcFieldDnackEnumType = true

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

// RegisterEnableType Enable TWIM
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
	// RegisterEnableFieldEnableEnumDisabled Disable TWIM
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable TWIM
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x6

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0xf
)

// GetEnable Enable or disable TWIM
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable TWIM
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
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

	// RegisterFrequencyFieldFrequencyEnumK400 400 kbps
	RegisterFrequencyFieldFrequencyEnumK400 RegisterFrequencyFieldFrequencyEnumType = 0x6400000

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

// RegisterSclType Pin select for SCL signal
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

// RegisterSdaType Pin select for SDA signal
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

// RegisterMaxcntType Maximum number of bytes in receive buffer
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
	RegisterMaxcntFieldMaxcntMask  = 0xffff
)

// GetMaxcnt Maximum number of bytes in receive buffer
func (r *RegisterMaxcntType) GetMaxcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMaxcntFieldMaxcntMask) >> RegisterMaxcntFieldMaxcntShift)
}

// SetMaxcnt Maximum number of bytes in receive buffer
func (r *RegisterMaxcntType) SetMaxcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMaxcntFieldMaxcntMask)|(uint32(value)<<RegisterMaxcntFieldMaxcntShift))
}

// RegisterAmountType Number of bytes transferred in the last transaction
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
	RegisterAmountFieldAmountMask  = 0xffff
)

// GetAmount Number of bytes transferred in the last transaction. In case of NACK error, includes the NACK'ed byte.
func (r *RegisterAmountType) GetAmount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAmountFieldAmountMask) >> RegisterAmountFieldAmountShift)
}

// RegisterListType EasyDMA list type
type RegisterListType uint32

func (r *RegisterListType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterListType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterListType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterListType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterListType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterListFieldListEnumType uint8

const (
	// RegisterListFieldListEnumDisabled Disable EasyDMA list
	RegisterListFieldListEnumDisabled RegisterListFieldListEnumType = 0x0

	// RegisterListFieldListEnumArraylist Use array list
	RegisterListFieldListEnumArraylist RegisterListFieldListEnumType = 0x1

	RegisterListFieldListShift = 0
	RegisterListFieldListMask  = 0x7
)

// GetList List type
func (r *RegisterListType) GetList() RegisterListFieldListEnumType {
	return RegisterListFieldListEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterListFieldListMask) >> RegisterListFieldListShift)
}

// SetList List type
func (r *RegisterListType) SetList(value RegisterListFieldListEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterListFieldListMask)|(uint32(value)<<RegisterListFieldListShift))
}
