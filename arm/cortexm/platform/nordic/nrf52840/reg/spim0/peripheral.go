//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package spim0

import (
	"unsafe"
	"volatile"
)

var (
	Spim0 = (*_spim0)(unsafe.Pointer(uintptr(0x40003000)))
	Spim1 = (*_spim0)(unsafe.Pointer(uintptr(0x40004000)))
	Spim2 = (*_spim0)(unsafe.Pointer(uintptr(0x40023000)))
	Spim3 = (*_spim0)(unsafe.Pointer(uintptr(0x4002f000)))

	Instances = [4]*_spim0{
		Spim0,
		Spim1,
		Spim2,
		Spim3,
	}
)

type _spim0 struct {
	_             [16]byte
	Tasksstart    RegisterTasksstartType
	Tasksstop     RegisterTasksstopType
	_             [4]byte
	Taskssuspend  RegisterTaskssuspendType
	Tasksresume   RegisterTasksresumeType
	_             [224]byte
	Eventsstopped RegisterEventsstoppedType
	_             [8]byte
	Eventsendrx   RegisterEventsendrxType
	_             [4]byte
	Eventsend     RegisterEventsendType
	_             [4]byte
	Eventsendtx   RegisterEventsendtxType
	_             [40]byte
	Eventsstarted RegisterEventsstartedType
	_             [176]byte
	Shorts        RegisterShortsType
	_             [256]byte
	Intenset      RegisterIntensetType
	Intenclr      RegisterIntenclrType
	_             [244]byte
	Stallstat     RegisterStallstatType
	_             [252]byte
	Enable        RegisterEnableType
	_             [4]byte
	Psel          _subPsel
	_             [12]byte
	Frequency     RegisterFrequencyType
	_             [12]byte
	Rxd           _subRxd
	Txd           _subTxd
	Config        RegisterConfigType
	_             [8]byte
	Iftiming      _subIftiming
	Csnpol        RegisterCsnpolType
	Pseldcx       RegisterPseldcxType
	Dcxcnt        RegisterDcxcntType
	_             [76]byte
	Orc           RegisterOrcType
}

type _subPsel struct {
	Sck  RegisterSckType
	Mosi RegisterMosiType
	Miso RegisterMisoType
	Csn  RegisterCsnType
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

type _subIftiming struct {
	Rxdelay RegisterRxdelayType
	Csndur  RegisterCsndurType
}

// RegisterTasksstartType Start SPI transaction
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

// SetTasksstart Start SPI transaction
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Stop SPI transaction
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

// SetTasksstop Stop SPI transaction
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTaskssuspendType Suspend SPI transaction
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

// SetTaskssuspend Suspend SPI transaction
func (r *RegisterTaskssuspendType) SetTaskssuspend(value RegisterTaskssuspendFieldTasks_suspendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskssuspendFieldTaskssuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskssuspendFieldTaskssuspendMask)
	}
}

// RegisterTasksresumeType Resume SPI transaction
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

// SetTasksresume Resume SPI transaction
func (r *RegisterTasksresumeType) SetTasksresume(value RegisterTasksresumeFieldTasks_resumeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksresumeFieldTasksresumeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksresumeFieldTasksresumeMask)
	}
}

// RegisterEventsstoppedType SPI transaction has stopped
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

// GetEventsstopped SPI transaction has stopped
func (r *RegisterEventsstoppedType) GetEventsstopped() RegisterEventsstoppedFieldEvents_stoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstoppedFieldEventsstoppedMask) != 0
}

// SetEventsstopped SPI transaction has stopped
func (r *RegisterEventsstoppedType) SetEventsstopped(value RegisterEventsstoppedFieldEvents_stoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstoppedFieldEventsstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstoppedFieldEventsstoppedMask)
	}
}

// RegisterEventsendrxType End of RXD buffer reached
type RegisterEventsendrxType uint32

func (r *RegisterEventsendrxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendrxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendrxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendrxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendrxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendrxFieldEvents_endrxEnumType bool

const (
	// RegisterEventsendrxFieldEventsendrxEnumNotgenerated Event not generated
	RegisterEventsendrxFieldEventsendrxEnumNotgenerated RegisterEventsendrxFieldEvents_endrxEnumType = false

	// RegisterEventsendrxFieldEventsendrxEnumGenerated Event generated
	RegisterEventsendrxFieldEventsendrxEnumGenerated RegisterEventsendrxFieldEvents_endrxEnumType = true

	RegisterEventsendrxFieldEventsendrxShift = 0
	RegisterEventsendrxFieldEventsendrxMask  = 0x1
)

// GetEventsendrx End of RXD buffer reached
func (r *RegisterEventsendrxType) GetEventsendrx() RegisterEventsendrxFieldEvents_endrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendrxFieldEventsendrxMask) != 0
}

// SetEventsendrx End of RXD buffer reached
func (r *RegisterEventsendrxType) SetEventsendrx(value RegisterEventsendrxFieldEvents_endrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendrxFieldEventsendrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendrxFieldEventsendrxMask)
	}
}

// RegisterEventsendType End of RXD buffer and TXD buffer reached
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

// GetEventsend End of RXD buffer and TXD buffer reached
func (r *RegisterEventsendType) GetEventsend() RegisterEventsendFieldEvents_endEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendFieldEventsendMask) != 0
}

// SetEventsend End of RXD buffer and TXD buffer reached
func (r *RegisterEventsendType) SetEventsend(value RegisterEventsendFieldEvents_endEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendFieldEventsendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendFieldEventsendMask)
	}
}

// RegisterEventsendtxType End of TXD buffer reached
type RegisterEventsendtxType uint32

func (r *RegisterEventsendtxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendtxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendtxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendtxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendtxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendtxFieldEvents_endtxEnumType bool

const (
	// RegisterEventsendtxFieldEventsendtxEnumNotgenerated Event not generated
	RegisterEventsendtxFieldEventsendtxEnumNotgenerated RegisterEventsendtxFieldEvents_endtxEnumType = false

	// RegisterEventsendtxFieldEventsendtxEnumGenerated Event generated
	RegisterEventsendtxFieldEventsendtxEnumGenerated RegisterEventsendtxFieldEvents_endtxEnumType = true

	RegisterEventsendtxFieldEventsendtxShift = 0
	RegisterEventsendtxFieldEventsendtxMask  = 0x1
)

// GetEventsendtx End of TXD buffer reached
func (r *RegisterEventsendtxType) GetEventsendtx() RegisterEventsendtxFieldEvents_endtxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendtxFieldEventsendtxMask) != 0
}

// SetEventsendtx End of TXD buffer reached
func (r *RegisterEventsendtxType) SetEventsendtx(value RegisterEventsendtxFieldEvents_endtxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendtxFieldEventsendtxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendtxFieldEventsendtxMask)
	}
}

// RegisterEventsstartedType Transaction started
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

// GetEventsstarted Transaction started
func (r *RegisterEventsstartedType) GetEventsstarted() RegisterEventsstartedFieldEvents_startedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstartedFieldEventsstartedMask) != 0
}

// SetEventsstarted Transaction started
func (r *RegisterEventsstartedType) SetEventsstarted(value RegisterEventsstartedFieldEvents_startedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstartedFieldEventsstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstartedFieldEventsstartedMask)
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

type RegisterShortsFieldEnd_startEnumType bool

const (
	// RegisterShortsFieldEndstartEnumDisabled Disable shortcut
	RegisterShortsFieldEndstartEnumDisabled RegisterShortsFieldEnd_startEnumType = false

	// RegisterShortsFieldEndstartEnumEnabled Enable shortcut
	RegisterShortsFieldEndstartEnumEnabled RegisterShortsFieldEnd_startEnumType = true

	RegisterShortsFieldEndstartShift = 17
	RegisterShortsFieldEndstartMask  = 0x20000
)

// GetEndstart Shortcut between event END and task START
func (r *RegisterShortsType) GetEndstart() RegisterShortsFieldEnd_startEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEndstartMask) != 0
}

// SetEndstart Shortcut between event END and task START
func (r *RegisterShortsType) SetEndstart(value RegisterShortsFieldEnd_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEndstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEndstartMask)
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

type RegisterIntensetFieldEndrxEnumType bool

const (
	// RegisterIntensetFieldEndrxEnumDisabled Read: Disabled
	RegisterIntensetFieldEndrxEnumDisabled RegisterIntensetFieldEndrxEnumType = false

	// RegisterIntensetFieldEndrxEnumEnabled Read: Enabled
	RegisterIntensetFieldEndrxEnumEnabled RegisterIntensetFieldEndrxEnumType = true

	// RegisterIntensetFieldEndrxEnumSet Enable
	RegisterIntensetFieldEndrxEnumSet RegisterIntensetFieldEndrxEnumType = true

	RegisterIntensetFieldEndrxShift = 4
	RegisterIntensetFieldEndrxMask  = 0x10
)

// GetEndrx Write '1' to enable interrupt for event ENDRX
func (r *RegisterIntensetType) GetEndrx() RegisterIntensetFieldEndrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndrxMask) != 0
}

// SetEndrx Write '1' to enable interrupt for event ENDRX
func (r *RegisterIntensetType) SetEndrx(value RegisterIntensetFieldEndrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndrxMask)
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

	RegisterIntensetFieldEndShift = 6
	RegisterIntensetFieldEndMask  = 0x40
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

type RegisterIntensetFieldEndtxEnumType bool

const (
	// RegisterIntensetFieldEndtxEnumDisabled Read: Disabled
	RegisterIntensetFieldEndtxEnumDisabled RegisterIntensetFieldEndtxEnumType = false

	// RegisterIntensetFieldEndtxEnumEnabled Read: Enabled
	RegisterIntensetFieldEndtxEnumEnabled RegisterIntensetFieldEndtxEnumType = true

	// RegisterIntensetFieldEndtxEnumSet Enable
	RegisterIntensetFieldEndtxEnumSet RegisterIntensetFieldEndtxEnumType = true

	RegisterIntensetFieldEndtxShift = 8
	RegisterIntensetFieldEndtxMask  = 0x100
)

// GetEndtx Write '1' to enable interrupt for event ENDTX
func (r *RegisterIntensetType) GetEndtx() RegisterIntensetFieldEndtxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndtxMask) != 0
}

// SetEndtx Write '1' to enable interrupt for event ENDTX
func (r *RegisterIntensetType) SetEndtx(value RegisterIntensetFieldEndtxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndtxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndtxMask)
	}
}

type RegisterIntensetFieldStartedEnumType bool

const (
	// RegisterIntensetFieldStartedEnumDisabled Read: Disabled
	RegisterIntensetFieldStartedEnumDisabled RegisterIntensetFieldStartedEnumType = false

	// RegisterIntensetFieldStartedEnumEnabled Read: Enabled
	RegisterIntensetFieldStartedEnumEnabled RegisterIntensetFieldStartedEnumType = true

	// RegisterIntensetFieldStartedEnumSet Enable
	RegisterIntensetFieldStartedEnumSet RegisterIntensetFieldStartedEnumType = true

	RegisterIntensetFieldStartedShift = 19
	RegisterIntensetFieldStartedMask  = 0x80000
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

type RegisterIntenclrFieldEndrxEnumType bool

const (
	// RegisterIntenclrFieldEndrxEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndrxEnumDisabled RegisterIntenclrFieldEndrxEnumType = false

	// RegisterIntenclrFieldEndrxEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndrxEnumEnabled RegisterIntenclrFieldEndrxEnumType = true

	// RegisterIntenclrFieldEndrxEnumClear Disable
	RegisterIntenclrFieldEndrxEnumClear RegisterIntenclrFieldEndrxEnumType = true

	RegisterIntenclrFieldEndrxShift = 4
	RegisterIntenclrFieldEndrxMask  = 0x10
)

// GetEndrx Write '1' to disable interrupt for event ENDRX
func (r *RegisterIntenclrType) GetEndrx() RegisterIntenclrFieldEndrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndrxMask) != 0
}

// SetEndrx Write '1' to disable interrupt for event ENDRX
func (r *RegisterIntenclrType) SetEndrx(value RegisterIntenclrFieldEndrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndrxMask)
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

	RegisterIntenclrFieldEndShift = 6
	RegisterIntenclrFieldEndMask  = 0x40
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

type RegisterIntenclrFieldEndtxEnumType bool

const (
	// RegisterIntenclrFieldEndtxEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndtxEnumDisabled RegisterIntenclrFieldEndtxEnumType = false

	// RegisterIntenclrFieldEndtxEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndtxEnumEnabled RegisterIntenclrFieldEndtxEnumType = true

	// RegisterIntenclrFieldEndtxEnumClear Disable
	RegisterIntenclrFieldEndtxEnumClear RegisterIntenclrFieldEndtxEnumType = true

	RegisterIntenclrFieldEndtxShift = 8
	RegisterIntenclrFieldEndtxMask  = 0x100
)

// GetEndtx Write '1' to disable interrupt for event ENDTX
func (r *RegisterIntenclrType) GetEndtx() RegisterIntenclrFieldEndtxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndtxMask) != 0
}

// SetEndtx Write '1' to disable interrupt for event ENDTX
func (r *RegisterIntenclrType) SetEndtx(value RegisterIntenclrFieldEndtxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndtxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndtxMask)
	}
}

type RegisterIntenclrFieldStartedEnumType bool

const (
	// RegisterIntenclrFieldStartedEnumDisabled Read: Disabled
	RegisterIntenclrFieldStartedEnumDisabled RegisterIntenclrFieldStartedEnumType = false

	// RegisterIntenclrFieldStartedEnumEnabled Read: Enabled
	RegisterIntenclrFieldStartedEnumEnabled RegisterIntenclrFieldStartedEnumType = true

	// RegisterIntenclrFieldStartedEnumClear Disable
	RegisterIntenclrFieldStartedEnumClear RegisterIntenclrFieldStartedEnumType = true

	RegisterIntenclrFieldStartedShift = 19
	RegisterIntenclrFieldStartedMask  = 0x80000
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

// RegisterStallstatType Stall status for EasyDMA RAM accesses. The fields in this register are set to STALL by hardware whenever a stall occurs and can be cleared (set to NOSTALL) by the CPU.
type RegisterStallstatType uint32

func (r *RegisterStallstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStallstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStallstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStallstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStallstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterStallstatFieldTxEnumType bool

const (
	// RegisterStallstatFieldTxEnumNostall No stall
	RegisterStallstatFieldTxEnumNostall RegisterStallstatFieldTxEnumType = false

	// RegisterStallstatFieldTxEnumStall A stall has occurred
	RegisterStallstatFieldTxEnumStall RegisterStallstatFieldTxEnumType = true

	RegisterStallstatFieldTxShift = 0
	RegisterStallstatFieldTxMask  = 0x1
)

// GetTx Stall status for EasyDMA RAM reads
func (r *RegisterStallstatType) GetTx() RegisterStallstatFieldTxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStallstatFieldTxMask) != 0
}

// SetTx Stall status for EasyDMA RAM reads
func (r *RegisterStallstatType) SetTx(value RegisterStallstatFieldTxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStallstatFieldTxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStallstatFieldTxMask)
	}
}

type RegisterStallstatFieldRxEnumType bool

const (
	// RegisterStallstatFieldRxEnumNostall No stall
	RegisterStallstatFieldRxEnumNostall RegisterStallstatFieldRxEnumType = false

	// RegisterStallstatFieldRxEnumStall A stall has occurred
	RegisterStallstatFieldRxEnumStall RegisterStallstatFieldRxEnumType = true

	RegisterStallstatFieldRxShift = 1
	RegisterStallstatFieldRxMask  = 0x2
)

// GetRx Stall status for EasyDMA RAM writes
func (r *RegisterStallstatType) GetRx() RegisterStallstatFieldRxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStallstatFieldRxMask) != 0
}

// SetRx Stall status for EasyDMA RAM writes
func (r *RegisterStallstatType) SetRx(value RegisterStallstatFieldRxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStallstatFieldRxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStallstatFieldRxMask)
	}
}

// RegisterEnableType Enable SPIM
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
	// RegisterEnableFieldEnableEnumDisabled Disable SPIM
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable SPIM
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x7

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0xf
)

// GetEnable Enable or disable SPIM
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable SPIM
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
}

// RegisterFrequencyType SPI frequency. Accuracy depends on the HFCLK source selected.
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
	// RegisterFrequencyFieldFrequencyEnumK125 125 kbps
	RegisterFrequencyFieldFrequencyEnumK125 RegisterFrequencyFieldFrequencyEnumType = 0x2000000

	// RegisterFrequencyFieldFrequencyEnumK250 250 kbps
	RegisterFrequencyFieldFrequencyEnumK250 RegisterFrequencyFieldFrequencyEnumType = 0x4000000

	// RegisterFrequencyFieldFrequencyEnumK500 500 kbps
	RegisterFrequencyFieldFrequencyEnumK500 RegisterFrequencyFieldFrequencyEnumType = 0x8000000

	// RegisterFrequencyFieldFrequencyEnumM1 1 Mbps
	RegisterFrequencyFieldFrequencyEnumM1 RegisterFrequencyFieldFrequencyEnumType = 0x10000000

	// RegisterFrequencyFieldFrequencyEnumM2 2 Mbps
	RegisterFrequencyFieldFrequencyEnumM2 RegisterFrequencyFieldFrequencyEnumType = 0x20000000

	// RegisterFrequencyFieldFrequencyEnumM4 4 Mbps
	RegisterFrequencyFieldFrequencyEnumM4 RegisterFrequencyFieldFrequencyEnumType = 0x40000000

	// RegisterFrequencyFieldFrequencyEnumM8 8 Mbps
	RegisterFrequencyFieldFrequencyEnumM8 RegisterFrequencyFieldFrequencyEnumType = 0x80000000

	// RegisterFrequencyFieldFrequencyEnumM16 16 Mbps
	RegisterFrequencyFieldFrequencyEnumM16 RegisterFrequencyFieldFrequencyEnumType = 0xa000000

	// RegisterFrequencyFieldFrequencyEnumM32 32 Mbps
	RegisterFrequencyFieldFrequencyEnumM32 RegisterFrequencyFieldFrequencyEnumType = 0x14000000

	RegisterFrequencyFieldFrequencyShift = 0
	RegisterFrequencyFieldFrequencyMask  = 0xffffffff
)

// GetFrequency SPI master data rate
func (r *RegisterFrequencyType) GetFrequency() RegisterFrequencyFieldFrequencyEnumType {
	return RegisterFrequencyFieldFrequencyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFrequencyFieldFrequencyMask) >> RegisterFrequencyFieldFrequencyShift)
}

// SetFrequency SPI master data rate
func (r *RegisterFrequencyType) SetFrequency(value RegisterFrequencyFieldFrequencyEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFrequencyFieldFrequencyMask)|(uint32(value)<<RegisterFrequencyFieldFrequencyShift))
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

type RegisterConfigFieldOrderEnumType bool

const (
	// RegisterConfigFieldOrderEnumMsbfirst Most significant bit shifted out first
	RegisterConfigFieldOrderEnumMsbfirst RegisterConfigFieldOrderEnumType = false

	// RegisterConfigFieldOrderEnumLsbfirst Least significant bit shifted out first
	RegisterConfigFieldOrderEnumLsbfirst RegisterConfigFieldOrderEnumType = true

	RegisterConfigFieldOrderShift = 0
	RegisterConfigFieldOrderMask  = 0x1
)

// GetOrder Bit order
func (r *RegisterConfigType) GetOrder() RegisterConfigFieldOrderEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldOrderMask) != 0
}

// SetOrder Bit order
func (r *RegisterConfigType) SetOrder(value RegisterConfigFieldOrderEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldOrderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldOrderMask)
	}
}

type RegisterConfigFieldCphaEnumType bool

const (
	// RegisterConfigFieldCphaEnumLeading Sample on leading edge of clock, shift serial data on trailing edge
	RegisterConfigFieldCphaEnumLeading RegisterConfigFieldCphaEnumType = false

	// RegisterConfigFieldCphaEnumTrailing Sample on trailing edge of clock, shift serial data on leading edge
	RegisterConfigFieldCphaEnumTrailing RegisterConfigFieldCphaEnumType = true

	RegisterConfigFieldCphaShift = 1
	RegisterConfigFieldCphaMask  = 0x2
)

// GetCpha Serial clock (SCK) phase
func (r *RegisterConfigType) GetCpha() RegisterConfigFieldCphaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldCphaMask) != 0
}

// SetCpha Serial clock (SCK) phase
func (r *RegisterConfigType) SetCpha(value RegisterConfigFieldCphaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldCphaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldCphaMask)
	}
}

type RegisterConfigFieldCpolEnumType bool

const (
	// RegisterConfigFieldCpolEnumActivehigh Active high
	RegisterConfigFieldCpolEnumActivehigh RegisterConfigFieldCpolEnumType = false

	// RegisterConfigFieldCpolEnumActivelow Active low
	RegisterConfigFieldCpolEnumActivelow RegisterConfigFieldCpolEnumType = true

	RegisterConfigFieldCpolShift = 2
	RegisterConfigFieldCpolMask  = 0x4
)

// GetCpol Serial clock (SCK) polarity
func (r *RegisterConfigType) GetCpol() RegisterConfigFieldCpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldCpolMask) != 0
}

// SetCpol Serial clock (SCK) polarity
func (r *RegisterConfigType) SetCpol(value RegisterConfigFieldCpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldCpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldCpolMask)
	}
}

// RegisterCsnpolType Polarity of CSN output
type RegisterCsnpolType uint32

func (r *RegisterCsnpolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsnpolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsnpolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsnpolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsnpolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCsnpolFieldCsnpolEnumType bool

const (
	// RegisterCsnpolFieldCsnpolEnumLow Active low (idle state high)
	RegisterCsnpolFieldCsnpolEnumLow RegisterCsnpolFieldCsnpolEnumType = false

	// RegisterCsnpolFieldCsnpolEnumHigh Active high (idle state low)
	RegisterCsnpolFieldCsnpolEnumHigh RegisterCsnpolFieldCsnpolEnumType = true

	RegisterCsnpolFieldCsnpolShift = 0
	RegisterCsnpolFieldCsnpolMask  = 0x1
)

// GetCsnpol Polarity of CSN output
func (r *RegisterCsnpolType) GetCsnpol() RegisterCsnpolFieldCsnpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsnpolFieldCsnpolMask) != 0
}

// SetCsnpol Polarity of CSN output
func (r *RegisterCsnpolType) SetCsnpol(value RegisterCsnpolFieldCsnpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsnpolFieldCsnpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsnpolFieldCsnpolMask)
	}
}

// RegisterPseldcxType Pin select for DCX signal
type RegisterPseldcxType uint32

func (r *RegisterPseldcxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPseldcxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPseldcxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPseldcxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPseldcxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPseldcxFieldPinShift = 0
	RegisterPseldcxFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterPseldcxType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPseldcxFieldPinMask) >> RegisterPseldcxFieldPinShift)
}

// SetPin Pin number
func (r *RegisterPseldcxType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPseldcxFieldPinMask)|(uint32(value)<<RegisterPseldcxFieldPinShift))
}

const (
	RegisterPseldcxFieldPortShift = 5
	RegisterPseldcxFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterPseldcxType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPseldcxFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterPseldcxType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPseldcxFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPseldcxFieldPortMask)
	}
}

type RegisterPseldcxFieldConnectEnumType bool

const (
	// RegisterPseldcxFieldConnectEnumDisconnected Disconnect
	RegisterPseldcxFieldConnectEnumDisconnected RegisterPseldcxFieldConnectEnumType = true

	// RegisterPseldcxFieldConnectEnumConnected Connect
	RegisterPseldcxFieldConnectEnumConnected RegisterPseldcxFieldConnectEnumType = false

	RegisterPseldcxFieldConnectShift = 31
	RegisterPseldcxFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterPseldcxType) GetConnect() RegisterPseldcxFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPseldcxFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterPseldcxType) SetConnect(value RegisterPseldcxFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPseldcxFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPseldcxFieldConnectMask)
	}
}

// RegisterDcxcntType DCX configuration
type RegisterDcxcntType uint32

func (r *RegisterDcxcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcxcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcxcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcxcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcxcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcxcntFieldDcxcntShift = 0
	RegisterDcxcntFieldDcxcntMask  = 0xf
)

// GetDcxcnt This register specifies the number of command bytes preceding the data bytes. The PSEL.DCX line will be low during transmission of command bytes and high during transmission of data bytes. Value 0xF indicates that all bytes are command bytes.
func (r *RegisterDcxcntType) GetDcxcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcxcntFieldDcxcntMask) >> RegisterDcxcntFieldDcxcntShift)
}

// SetDcxcnt This register specifies the number of command bytes preceding the data bytes. The PSEL.DCX line will be low during transmission of command bytes and high during transmission of data bytes. Value 0xF indicates that all bytes are command bytes.
func (r *RegisterDcxcntType) SetDcxcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcxcntFieldDcxcntMask)|(uint32(value)<<RegisterDcxcntFieldDcxcntShift))
}

// RegisterOrcType Byte transmitted after TXD.MAXCNT bytes have been transmitted in the case when RXD.MAXCNT is greater than TXD.MAXCNT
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

// GetOrc Byte transmitted after TXD.MAXCNT bytes have been transmitted in the case when RXD.MAXCNT is greater than TXD.MAXCNT.
func (r *RegisterOrcType) GetOrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOrcFieldOrcMask) >> RegisterOrcFieldOrcShift)
}

// SetOrc Byte transmitted after TXD.MAXCNT bytes have been transmitted in the case when RXD.MAXCNT is greater than TXD.MAXCNT.
func (r *RegisterOrcType) SetOrc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOrcFieldOrcMask)|(uint32(value)<<RegisterOrcFieldOrcShift))
}

// RegisterSckType Pin select for SCK
type RegisterSckType uint32

func (r *RegisterSckType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSckType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSckType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSckType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSckType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSckFieldPinShift = 0
	RegisterSckFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterSckType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSckFieldPinMask) >> RegisterSckFieldPinShift)
}

// SetPin Pin number
func (r *RegisterSckType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSckFieldPinMask)|(uint32(value)<<RegisterSckFieldPinShift))
}

const (
	RegisterSckFieldPortShift = 5
	RegisterSckFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterSckType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSckFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterSckType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSckFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSckFieldPortMask)
	}
}

type RegisterSckFieldConnectEnumType bool

const (
	// RegisterSckFieldConnectEnumDisconnected Disconnect
	RegisterSckFieldConnectEnumDisconnected RegisterSckFieldConnectEnumType = true

	// RegisterSckFieldConnectEnumConnected Connect
	RegisterSckFieldConnectEnumConnected RegisterSckFieldConnectEnumType = false

	RegisterSckFieldConnectShift = 31
	RegisterSckFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterSckType) GetConnect() RegisterSckFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSckFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterSckType) SetConnect(value RegisterSckFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSckFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSckFieldConnectMask)
	}
}

// RegisterMosiType Pin select for MOSI signal
type RegisterMosiType uint32

func (r *RegisterMosiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMosiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMosiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMosiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMosiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMosiFieldPinShift = 0
	RegisterMosiFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterMosiType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMosiFieldPinMask) >> RegisterMosiFieldPinShift)
}

// SetPin Pin number
func (r *RegisterMosiType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMosiFieldPinMask)|(uint32(value)<<RegisterMosiFieldPinShift))
}

const (
	RegisterMosiFieldPortShift = 5
	RegisterMosiFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterMosiType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMosiFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterMosiType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMosiFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMosiFieldPortMask)
	}
}

type RegisterMosiFieldConnectEnumType bool

const (
	// RegisterMosiFieldConnectEnumDisconnected Disconnect
	RegisterMosiFieldConnectEnumDisconnected RegisterMosiFieldConnectEnumType = true

	// RegisterMosiFieldConnectEnumConnected Connect
	RegisterMosiFieldConnectEnumConnected RegisterMosiFieldConnectEnumType = false

	RegisterMosiFieldConnectShift = 31
	RegisterMosiFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterMosiType) GetConnect() RegisterMosiFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMosiFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterMosiType) SetConnect(value RegisterMosiFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMosiFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMosiFieldConnectMask)
	}
}

// RegisterMisoType Pin select for MISO signal
type RegisterMisoType uint32

func (r *RegisterMisoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisoFieldPinShift = 0
	RegisterMisoFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterMisoType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMisoFieldPinMask) >> RegisterMisoFieldPinShift)
}

// SetPin Pin number
func (r *RegisterMisoType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisoFieldPinMask)|(uint32(value)<<RegisterMisoFieldPinShift))
}

const (
	RegisterMisoFieldPortShift = 5
	RegisterMisoFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterMisoType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisoFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterMisoType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisoFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisoFieldPortMask)
	}
}

type RegisterMisoFieldConnectEnumType bool

const (
	// RegisterMisoFieldConnectEnumDisconnected Disconnect
	RegisterMisoFieldConnectEnumDisconnected RegisterMisoFieldConnectEnumType = true

	// RegisterMisoFieldConnectEnumConnected Connect
	RegisterMisoFieldConnectEnumConnected RegisterMisoFieldConnectEnumType = false

	RegisterMisoFieldConnectShift = 31
	RegisterMisoFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterMisoType) GetConnect() RegisterMisoFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisoFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterMisoType) SetConnect(value RegisterMisoFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisoFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisoFieldConnectMask)
	}
}

// RegisterCsnType Pin select for CSN
type RegisterCsnType uint32

func (r *RegisterCsnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsnFieldPinShift = 0
	RegisterCsnFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterCsnType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsnFieldPinMask) >> RegisterCsnFieldPinShift)
}

// SetPin Pin number
func (r *RegisterCsnType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsnFieldPinMask)|(uint32(value)<<RegisterCsnFieldPinShift))
}

const (
	RegisterCsnFieldPortShift = 5
	RegisterCsnFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterCsnType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsnFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterCsnType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsnFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsnFieldPortMask)
	}
}

type RegisterCsnFieldConnectEnumType bool

const (
	// RegisterCsnFieldConnectEnumDisconnected Disconnect
	RegisterCsnFieldConnectEnumDisconnected RegisterCsnFieldConnectEnumType = true

	// RegisterCsnFieldConnectEnumConnected Connect
	RegisterCsnFieldConnectEnumConnected RegisterCsnFieldConnectEnumType = false

	RegisterCsnFieldConnectShift = 31
	RegisterCsnFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterCsnType) GetConnect() RegisterCsnFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsnFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterCsnType) SetConnect(value RegisterCsnFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsnFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsnFieldConnectMask)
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

// GetAmount Number of bytes transferred in the last transaction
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

// RegisterRxdelayType Sample delay for input serial data on MISO
type RegisterRxdelayType uint32

func (r *RegisterRxdelayType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxdelayType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxdelayType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxdelayType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxdelayType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxdelayFieldRxdelayShift = 0
	RegisterRxdelayFieldRxdelayMask  = 0x7
)

// GetRxdelay Sample delay for input serial data on MISO. The value specifies the number of 64 MHz clock cycles (15.625 ns) delay from the the sampling edge of SCK (leading edge for CONFIG.CPHA = 0, trailing edge for CONFIG.CPHA = 1) until the input serial data is sampled. As en example, if RXDELAY = 0 and CONFIG.CPHA = 0, the input serial data is sampled on the rising edge of SCK.
func (r *RegisterRxdelayType) GetRxdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxdelayFieldRxdelayMask) >> RegisterRxdelayFieldRxdelayShift)
}

// SetRxdelay Sample delay for input serial data on MISO. The value specifies the number of 64 MHz clock cycles (15.625 ns) delay from the the sampling edge of SCK (leading edge for CONFIG.CPHA = 0, trailing edge for CONFIG.CPHA = 1) until the input serial data is sampled. As en example, if RXDELAY = 0 and CONFIG.CPHA = 0, the input serial data is sampled on the rising edge of SCK.
func (r *RegisterRxdelayType) SetRxdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxdelayFieldRxdelayMask)|(uint32(value)<<RegisterRxdelayFieldRxdelayShift))
}

// RegisterCsndurType Minimum duration between edge of CSN and edge of SCK and minimum duration CSN must stay high between transactions
type RegisterCsndurType uint32

func (r *RegisterCsndurType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsndurType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsndurType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsndurType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsndurType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsndurFieldCsndurShift = 0
	RegisterCsndurFieldCsndurMask  = 0xff
)

// GetCsndur Minimum duration between edge of CSN and edge of SCK and minimum duration CSN must stay high between transactions. The value is specified in number of 64 MHz clock cycles (15.625 ns).
func (r *RegisterCsndurType) GetCsndur() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsndurFieldCsndurMask) >> RegisterCsndurFieldCsndurShift)
}

// SetCsndur Minimum duration between edge of CSN and edge of SCK and minimum duration CSN must stay high between transactions. The value is specified in number of 64 MHz clock cycles (15.625 ns).
func (r *RegisterCsndurType) SetCsndur(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsndurFieldCsndurMask)|(uint32(value)<<RegisterCsndurFieldCsndurShift))
}
