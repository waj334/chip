//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package twis0

import (
	"unsafe"
	"volatile"
)

var (
	Twis0 = (*_twis0)(unsafe.Pointer(uintptr(0x40003000)))
	Twis1 = (*_twis0)(unsafe.Pointer(uintptr(0x40004000)))

	Instances = [2]*_twis0{
		Twis0,
		Twis1,
	}
)

type _twis0 struct {
	_               [20]byte
	Tasksstop       RegisterTasksstopType
	_               [4]byte
	Taskssuspend    RegisterTaskssuspendType
	Tasksresume     RegisterTasksresumeType
	_               [12]byte
	Taskspreparerx  RegisterTaskspreparerxType
	Taskspreparetx  RegisterTaskspreparetxType
	_               [204]byte
	Eventsstopped   RegisterEventsstoppedType
	_               [28]byte
	Eventserror     RegisterEventserrorType
	_               [36]byte
	Eventsrxstarted RegisterEventsrxstartedType
	Eventstxstarted RegisterEventstxstartedType
	_               [16]byte
	Eventswrite     RegisterEventswriteType
	Eventsread      RegisterEventsreadType
	_               [148]byte
	Shorts          RegisterShortsType
	_               [252]byte
	Inten           RegisterIntenType
	Intenset        RegisterIntensetType
	Intenclr        RegisterIntenclrType
	_               [452]byte
	Errorsrc        RegisterErrorsrcType
	Match           RegisterMatchType
	_               [40]byte
	Enable          RegisterEnableType
	_               [4]byte
	Psel            _subPsel
	_               [36]byte
	Rxd             _subRxd
	Txd             _subTxd
	_               [52]byte
	Address         [2]RegisterAddressType
	_               [4]byte
	Config          RegisterConfigType
	_               [40]byte
	Orc             RegisterOrcType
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

// RegisterTaskspreparerxType Prepare the TWI slave to respond to a write command
type RegisterTaskspreparerxType uint32

func (r *RegisterTaskspreparerxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskspreparerxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskspreparerxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskspreparerxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskspreparerxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskspreparerxFieldTasks_preparerxEnumType bool

const (
	// RegisterTaskspreparerxFieldTaskspreparerxEnumTrigger Trigger task
	RegisterTaskspreparerxFieldTaskspreparerxEnumTrigger RegisterTaskspreparerxFieldTasks_preparerxEnumType = true

	RegisterTaskspreparerxFieldTaskspreparerxShift = 0
	RegisterTaskspreparerxFieldTaskspreparerxMask  = 0x1
)

// SetTaskspreparerx Prepare the TWI slave to respond to a write command
func (r *RegisterTaskspreparerxType) SetTaskspreparerx(value RegisterTaskspreparerxFieldTasks_preparerxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskspreparerxFieldTaskspreparerxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskspreparerxFieldTaskspreparerxMask)
	}
}

// RegisterTaskspreparetxType Prepare the TWI slave to respond to a read command
type RegisterTaskspreparetxType uint32

func (r *RegisterTaskspreparetxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskspreparetxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskspreparetxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskspreparetxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskspreparetxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskspreparetxFieldTasks_preparetxEnumType bool

const (
	// RegisterTaskspreparetxFieldTaskspreparetxEnumTrigger Trigger task
	RegisterTaskspreparetxFieldTaskspreparetxEnumTrigger RegisterTaskspreparetxFieldTasks_preparetxEnumType = true

	RegisterTaskspreparetxFieldTaskspreparetxShift = 0
	RegisterTaskspreparetxFieldTaskspreparetxMask  = 0x1
)

// SetTaskspreparetx Prepare the TWI slave to respond to a read command
func (r *RegisterTaskspreparetxType) SetTaskspreparetx(value RegisterTaskspreparetxFieldTasks_preparetxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskspreparetxFieldTaskspreparetxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskspreparetxFieldTaskspreparetxMask)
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

// RegisterEventswriteType Write command received
type RegisterEventswriteType uint32

func (r *RegisterEventswriteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventswriteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventswriteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventswriteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventswriteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventswriteFieldEvents_writeEnumType bool

const (
	// RegisterEventswriteFieldEventswriteEnumNotgenerated Event not generated
	RegisterEventswriteFieldEventswriteEnumNotgenerated RegisterEventswriteFieldEvents_writeEnumType = false

	// RegisterEventswriteFieldEventswriteEnumGenerated Event generated
	RegisterEventswriteFieldEventswriteEnumGenerated RegisterEventswriteFieldEvents_writeEnumType = true

	RegisterEventswriteFieldEventswriteShift = 0
	RegisterEventswriteFieldEventswriteMask  = 0x1
)

// GetEventswrite Write command received
func (r *RegisterEventswriteType) GetEventswrite() RegisterEventswriteFieldEvents_writeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventswriteFieldEventswriteMask) != 0
}

// SetEventswrite Write command received
func (r *RegisterEventswriteType) SetEventswrite(value RegisterEventswriteFieldEvents_writeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventswriteFieldEventswriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventswriteFieldEventswriteMask)
	}
}

// RegisterEventsreadType Read command received
type RegisterEventsreadType uint32

func (r *RegisterEventsreadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsreadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsreadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsreadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsreadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsreadFieldEvents_readEnumType bool

const (
	// RegisterEventsreadFieldEventsreadEnumNotgenerated Event not generated
	RegisterEventsreadFieldEventsreadEnumNotgenerated RegisterEventsreadFieldEvents_readEnumType = false

	// RegisterEventsreadFieldEventsreadEnumGenerated Event generated
	RegisterEventsreadFieldEventsreadEnumGenerated RegisterEventsreadFieldEvents_readEnumType = true

	RegisterEventsreadFieldEventsreadShift = 0
	RegisterEventsreadFieldEventsreadMask  = 0x1
)

// GetEventsread Read command received
func (r *RegisterEventsreadType) GetEventsread() RegisterEventsreadFieldEvents_readEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsreadFieldEventsreadMask) != 0
}

// SetEventsread Read command received
func (r *RegisterEventsreadType) SetEventsread(value RegisterEventsreadFieldEvents_readEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsreadFieldEventsreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsreadFieldEventsreadMask)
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

type RegisterShortsFieldWrite_suspendEnumType bool

const (
	// RegisterShortsFieldWritesuspendEnumDisabled Disable shortcut
	RegisterShortsFieldWritesuspendEnumDisabled RegisterShortsFieldWrite_suspendEnumType = false

	// RegisterShortsFieldWritesuspendEnumEnabled Enable shortcut
	RegisterShortsFieldWritesuspendEnumEnabled RegisterShortsFieldWrite_suspendEnumType = true

	RegisterShortsFieldWritesuspendShift = 13
	RegisterShortsFieldWritesuspendMask  = 0x2000
)

// GetWritesuspend Shortcut between event WRITE and task SUSPEND
func (r *RegisterShortsType) GetWritesuspend() RegisterShortsFieldWrite_suspendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldWritesuspendMask) != 0
}

// SetWritesuspend Shortcut between event WRITE and task SUSPEND
func (r *RegisterShortsType) SetWritesuspend(value RegisterShortsFieldWrite_suspendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldWritesuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldWritesuspendMask)
	}
}

type RegisterShortsFieldRead_suspendEnumType bool

const (
	// RegisterShortsFieldReadsuspendEnumDisabled Disable shortcut
	RegisterShortsFieldReadsuspendEnumDisabled RegisterShortsFieldRead_suspendEnumType = false

	// RegisterShortsFieldReadsuspendEnumEnabled Enable shortcut
	RegisterShortsFieldReadsuspendEnumEnabled RegisterShortsFieldRead_suspendEnumType = true

	RegisterShortsFieldReadsuspendShift = 14
	RegisterShortsFieldReadsuspendMask  = 0x4000
)

// GetReadsuspend Shortcut between event READ and task SUSPEND
func (r *RegisterShortsType) GetReadsuspend() RegisterShortsFieldRead_suspendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldReadsuspendMask) != 0
}

// SetReadsuspend Shortcut between event READ and task SUSPEND
func (r *RegisterShortsType) SetReadsuspend(value RegisterShortsFieldRead_suspendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldReadsuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldReadsuspendMask)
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

type RegisterIntenFieldWriteEnumType bool

const (
	// RegisterIntenFieldWriteEnumDisabled Disable
	RegisterIntenFieldWriteEnumDisabled RegisterIntenFieldWriteEnumType = false

	// RegisterIntenFieldWriteEnumEnabled Enable
	RegisterIntenFieldWriteEnumEnabled RegisterIntenFieldWriteEnumType = true

	RegisterIntenFieldWriteShift = 25
	RegisterIntenFieldWriteMask  = 0x2000000
)

// GetWrite Enable or disable interrupt for event WRITE
func (r *RegisterIntenType) GetWrite() RegisterIntenFieldWriteEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldWriteMask) != 0
}

// SetWrite Enable or disable interrupt for event WRITE
func (r *RegisterIntenType) SetWrite(value RegisterIntenFieldWriteEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldWriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldWriteMask)
	}
}

type RegisterIntenFieldReadEnumType bool

const (
	// RegisterIntenFieldReadEnumDisabled Disable
	RegisterIntenFieldReadEnumDisabled RegisterIntenFieldReadEnumType = false

	// RegisterIntenFieldReadEnumEnabled Enable
	RegisterIntenFieldReadEnumEnabled RegisterIntenFieldReadEnumType = true

	RegisterIntenFieldReadShift = 26
	RegisterIntenFieldReadMask  = 0x4000000
)

// GetRead Enable or disable interrupt for event READ
func (r *RegisterIntenType) GetRead() RegisterIntenFieldReadEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldReadMask) != 0
}

// SetRead Enable or disable interrupt for event READ
func (r *RegisterIntenType) SetRead(value RegisterIntenFieldReadEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldReadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldReadMask)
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

type RegisterIntensetFieldWriteEnumType bool

const (
	// RegisterIntensetFieldWriteEnumDisabled Read: Disabled
	RegisterIntensetFieldWriteEnumDisabled RegisterIntensetFieldWriteEnumType = false

	// RegisterIntensetFieldWriteEnumEnabled Read: Enabled
	RegisterIntensetFieldWriteEnumEnabled RegisterIntensetFieldWriteEnumType = true

	// RegisterIntensetFieldWriteEnumSet Enable
	RegisterIntensetFieldWriteEnumSet RegisterIntensetFieldWriteEnumType = true

	RegisterIntensetFieldWriteShift = 25
	RegisterIntensetFieldWriteMask  = 0x2000000
)

// GetWrite Write '1' to enable interrupt for event WRITE
func (r *RegisterIntensetType) GetWrite() RegisterIntensetFieldWriteEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldWriteMask) != 0
}

// SetWrite Write '1' to enable interrupt for event WRITE
func (r *RegisterIntensetType) SetWrite(value RegisterIntensetFieldWriteEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldWriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldWriteMask)
	}
}

type RegisterIntensetFieldReadEnumType bool

const (
	// RegisterIntensetFieldReadEnumDisabled Read: Disabled
	RegisterIntensetFieldReadEnumDisabled RegisterIntensetFieldReadEnumType = false

	// RegisterIntensetFieldReadEnumEnabled Read: Enabled
	RegisterIntensetFieldReadEnumEnabled RegisterIntensetFieldReadEnumType = true

	// RegisterIntensetFieldReadEnumSet Enable
	RegisterIntensetFieldReadEnumSet RegisterIntensetFieldReadEnumType = true

	RegisterIntensetFieldReadShift = 26
	RegisterIntensetFieldReadMask  = 0x4000000
)

// GetRead Write '1' to enable interrupt for event READ
func (r *RegisterIntensetType) GetRead() RegisterIntensetFieldReadEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldReadMask) != 0
}

// SetRead Write '1' to enable interrupt for event READ
func (r *RegisterIntensetType) SetRead(value RegisterIntensetFieldReadEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldReadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldReadMask)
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

type RegisterIntenclrFieldWriteEnumType bool

const (
	// RegisterIntenclrFieldWriteEnumDisabled Read: Disabled
	RegisterIntenclrFieldWriteEnumDisabled RegisterIntenclrFieldWriteEnumType = false

	// RegisterIntenclrFieldWriteEnumEnabled Read: Enabled
	RegisterIntenclrFieldWriteEnumEnabled RegisterIntenclrFieldWriteEnumType = true

	// RegisterIntenclrFieldWriteEnumClear Disable
	RegisterIntenclrFieldWriteEnumClear RegisterIntenclrFieldWriteEnumType = true

	RegisterIntenclrFieldWriteShift = 25
	RegisterIntenclrFieldWriteMask  = 0x2000000
)

// GetWrite Write '1' to disable interrupt for event WRITE
func (r *RegisterIntenclrType) GetWrite() RegisterIntenclrFieldWriteEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldWriteMask) != 0
}

// SetWrite Write '1' to disable interrupt for event WRITE
func (r *RegisterIntenclrType) SetWrite(value RegisterIntenclrFieldWriteEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldWriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldWriteMask)
	}
}

type RegisterIntenclrFieldReadEnumType bool

const (
	// RegisterIntenclrFieldReadEnumDisabled Read: Disabled
	RegisterIntenclrFieldReadEnumDisabled RegisterIntenclrFieldReadEnumType = false

	// RegisterIntenclrFieldReadEnumEnabled Read: Enabled
	RegisterIntenclrFieldReadEnumEnabled RegisterIntenclrFieldReadEnumType = true

	// RegisterIntenclrFieldReadEnumClear Disable
	RegisterIntenclrFieldReadEnumClear RegisterIntenclrFieldReadEnumType = true

	RegisterIntenclrFieldReadShift = 26
	RegisterIntenclrFieldReadMask  = 0x4000000
)

// GetRead Write '1' to disable interrupt for event READ
func (r *RegisterIntenclrType) GetRead() RegisterIntenclrFieldReadEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldReadMask) != 0
}

// SetRead Write '1' to disable interrupt for event READ
func (r *RegisterIntenclrType) SetRead(value RegisterIntenclrFieldReadEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldReadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldReadMask)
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

type RegisterErrorsrcFieldOverflowEnumType bool

const (
	// RegisterErrorsrcFieldOverflowEnumNotdetected Error did not occur
	RegisterErrorsrcFieldOverflowEnumNotdetected RegisterErrorsrcFieldOverflowEnumType = false

	// RegisterErrorsrcFieldOverflowEnumDetected Error occurred
	RegisterErrorsrcFieldOverflowEnumDetected RegisterErrorsrcFieldOverflowEnumType = true

	RegisterErrorsrcFieldOverflowShift = 0
	RegisterErrorsrcFieldOverflowMask  = 0x1
)

// GetOverflow RX buffer overflow detected, and prevented
func (r *RegisterErrorsrcType) GetOverflow() RegisterErrorsrcFieldOverflowEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorsrcFieldOverflowMask) != 0
}

// SetOverflow RX buffer overflow detected, and prevented
func (r *RegisterErrorsrcType) SetOverflow(value RegisterErrorsrcFieldOverflowEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorsrcFieldOverflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorsrcFieldOverflowMask)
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

// GetDnack NACK sent after receiving a data byte
func (r *RegisterErrorsrcType) GetDnack() RegisterErrorsrcFieldDnackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorsrcFieldDnackMask) != 0
}

// SetDnack NACK sent after receiving a data byte
func (r *RegisterErrorsrcType) SetDnack(value RegisterErrorsrcFieldDnackEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorsrcFieldDnackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorsrcFieldDnackMask)
	}
}

type RegisterErrorsrcFieldOverreadEnumType bool

const (
	// RegisterErrorsrcFieldOverreadEnumNotdetected Error did not occur
	RegisterErrorsrcFieldOverreadEnumNotdetected RegisterErrorsrcFieldOverreadEnumType = false

	// RegisterErrorsrcFieldOverreadEnumDetected Error occurred
	RegisterErrorsrcFieldOverreadEnumDetected RegisterErrorsrcFieldOverreadEnumType = true

	RegisterErrorsrcFieldOverreadShift = 3
	RegisterErrorsrcFieldOverreadMask  = 0x8
)

// GetOverread TX buffer over-read detected, and prevented
func (r *RegisterErrorsrcType) GetOverread() RegisterErrorsrcFieldOverreadEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorsrcFieldOverreadMask) != 0
}

// SetOverread TX buffer over-read detected, and prevented
func (r *RegisterErrorsrcType) SetOverread(value RegisterErrorsrcFieldOverreadEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorsrcFieldOverreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorsrcFieldOverreadMask)
	}
}

// RegisterMatchType Status register indicating which address had a match
type RegisterMatchType uint32

func (r *RegisterMatchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMatchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMatchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMatchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMatchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMatchFieldMatchShift = 0
	RegisterMatchFieldMatchMask  = 0x1
)

// GetMatch Indication of which address in {ADDRESS} that matched the incoming address
func (r *RegisterMatchType) GetMatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMatchFieldMatchMask) != 0
}

// RegisterEnableType Enable TWIS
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
	// RegisterEnableFieldEnableEnumDisabled Disable TWIS
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable TWIS
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x9

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0xf
)

// GetEnable Enable or disable TWIS
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable TWIS
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
}

// RegisterAddressType Description collection: TWI slave address n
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

// GetAddress TWI slave address
func (r *RegisterAddressType) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddressFieldAddressMask) >> RegisterAddressFieldAddressShift)
}

// SetAddress TWI slave address
func (r *RegisterAddressType) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddressFieldAddressMask)|(uint32(value)<<RegisterAddressFieldAddressShift))
}

// RegisterConfigType Configuration register for the address match mechanism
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

type RegisterConfigFieldAddress0EnumType bool

const (
	// RegisterConfigFieldAddress0EnumDisabled Disabled
	RegisterConfigFieldAddress0EnumDisabled RegisterConfigFieldAddress0EnumType = false

	// RegisterConfigFieldAddress0EnumEnabled Enabled
	RegisterConfigFieldAddress0EnumEnabled RegisterConfigFieldAddress0EnumType = true

	RegisterConfigFieldAddress0Shift = 0
	RegisterConfigFieldAddress0Mask  = 0x1
)

// GetAddress0 Enable or disable address matching on ADDRESS[0]
func (r *RegisterConfigType) GetAddress0() RegisterConfigFieldAddress0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldAddress0Mask) != 0
}

// SetAddress0 Enable or disable address matching on ADDRESS[0]
func (r *RegisterConfigType) SetAddress0(value RegisterConfigFieldAddress0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldAddress0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldAddress0Mask)
	}
}

type RegisterConfigFieldAddress1EnumType bool

const (
	// RegisterConfigFieldAddress1EnumDisabled Disabled
	RegisterConfigFieldAddress1EnumDisabled RegisterConfigFieldAddress1EnumType = false

	// RegisterConfigFieldAddress1EnumEnabled Enabled
	RegisterConfigFieldAddress1EnumEnabled RegisterConfigFieldAddress1EnumType = true

	RegisterConfigFieldAddress1Shift = 1
	RegisterConfigFieldAddress1Mask  = 0x2
)

// GetAddress1 Enable or disable address matching on ADDRESS[1]
func (r *RegisterConfigType) GetAddress1() RegisterConfigFieldAddress1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldAddress1Mask) != 0
}

// SetAddress1 Enable or disable address matching on ADDRESS[1]
func (r *RegisterConfigType) SetAddress1(value RegisterConfigFieldAddress1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldAddress1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldAddress1Mask)
	}
}

// RegisterOrcType Over-read character. Character sent out in case of an over-read of the transmit buffer.
type RegisterOrcType uint32

func (r *RegisterOrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOrcFieldOrcShift = 0
	RegisterOrcFieldOrcMask  = 0xff
)

// GetOrc Over-read character. Character sent out in case of an over-read of the transmit buffer.
func (r *RegisterOrcType) GetOrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOrcFieldOrcMask) >> RegisterOrcFieldOrcShift)
}

// SetOrc Over-read character. Character sent out in case of an over-read of the transmit buffer.
func (r *RegisterOrcType) SetOrc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOrcFieldOrcMask)|(uint32(value)<<RegisterOrcFieldOrcShift))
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

// RegisterPtrType RXD Data pointer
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

// GetPtr RXD Data pointer
func (r *RegisterPtrType) GetPtr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPtrFieldPtrMask) >> RegisterPtrFieldPtrShift)
}

// SetPtr RXD Data pointer
func (r *RegisterPtrType) SetPtr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPtrFieldPtrMask)|(uint32(value)<<RegisterPtrFieldPtrShift))
}

// RegisterMaxcntType Maximum number of bytes in RXD buffer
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

// GetMaxcnt Maximum number of bytes in RXD buffer
func (r *RegisterMaxcntType) GetMaxcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMaxcntFieldMaxcntMask) >> RegisterMaxcntFieldMaxcntShift)
}

// SetMaxcnt Maximum number of bytes in RXD buffer
func (r *RegisterMaxcntType) SetMaxcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMaxcntFieldMaxcntMask)|(uint32(value)<<RegisterMaxcntFieldMaxcntShift))
}

// RegisterAmountType Number of bytes transferred in the last RXD transaction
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

// GetAmount Number of bytes transferred in the last RXD transaction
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
	RegisterListFieldListMask  = 0x3
)

// GetList List type
func (r *RegisterListType) GetList() RegisterListFieldListEnumType {
	return RegisterListFieldListEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterListFieldListMask) >> RegisterListFieldListShift)
}

// SetList List type
func (r *RegisterListType) SetList(value RegisterListFieldListEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterListFieldListMask)|(uint32(value)<<RegisterListFieldListShift))
}
