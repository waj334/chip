//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package spis0

import (
	"unsafe"
	"volatile"
)

var (
	Spis0 = (*_spis0)(unsafe.Pointer(uintptr(0x40003000)))
	Spis1 = (*_spis0)(unsafe.Pointer(uintptr(0x40004000)))
	Spis2 = (*_spis0)(unsafe.Pointer(uintptr(0x40023000)))

	Instances = [3]*_spis0{
		Spis0,
		Spis1,
		Spis2,
	}
)

type _spis0 struct {
	_              [36]byte
	Tasksacquire   RegisterTasksacquireType
	Tasksrelease   RegisterTasksreleaseType
	_              [216]byte
	Eventsend      RegisterEventsendType
	_              [8]byte
	Eventsendrx    RegisterEventsendrxType
	_              [20]byte
	Eventsacquired RegisterEventsacquiredType
	_              [212]byte
	Shorts         RegisterShortsType
	_              [256]byte
	Intenset       RegisterIntensetType
	Intenclr       RegisterIntenclrType
	_              [244]byte
	Semstat        RegisterSemstatType
	_              [60]byte
	Status         RegisterStatusType
	_              [188]byte
	Enable         RegisterEnableType
	_              [4]byte
	Psel           _subPsel
	_              [28]byte
	Rxd            _subRxd
	Txd            _subTxd
	Config         RegisterConfigType
	_              [4]byte
	Def            RegisterDefType
	_              [96]byte
	Orc            RegisterOrcType
}

type _subPsel struct {
	Sck  RegisterSckType
	Miso RegisterMisoType
	Mosi RegisterMosiType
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

// RegisterTasksacquireType Acquire SPI semaphore
type RegisterTasksacquireType uint32

func (r *RegisterTasksacquireType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksacquireType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksacquireType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksacquireType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksacquireType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksacquireFieldTasks_acquireEnumType bool

const (
	// RegisterTasksacquireFieldTasksacquireEnumTrigger Trigger task
	RegisterTasksacquireFieldTasksacquireEnumTrigger RegisterTasksacquireFieldTasks_acquireEnumType = true

	RegisterTasksacquireFieldTasksacquireShift = 0
	RegisterTasksacquireFieldTasksacquireMask  = 0x1
)

// SetTasksacquire Acquire SPI semaphore
func (r *RegisterTasksacquireType) SetTasksacquire(value RegisterTasksacquireFieldTasks_acquireEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksacquireFieldTasksacquireMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksacquireFieldTasksacquireMask)
	}
}

// RegisterTasksreleaseType Release SPI semaphore, enabling the SPI slave to acquire it
type RegisterTasksreleaseType uint32

func (r *RegisterTasksreleaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksreleaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksreleaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksreleaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksreleaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksreleaseFieldTasks_releaseEnumType bool

const (
	// RegisterTasksreleaseFieldTasksreleaseEnumTrigger Trigger task
	RegisterTasksreleaseFieldTasksreleaseEnumTrigger RegisterTasksreleaseFieldTasks_releaseEnumType = true

	RegisterTasksreleaseFieldTasksreleaseShift = 0
	RegisterTasksreleaseFieldTasksreleaseMask  = 0x1
)

// SetTasksrelease Release SPI semaphore, enabling the SPI slave to acquire it
func (r *RegisterTasksreleaseType) SetTasksrelease(value RegisterTasksreleaseFieldTasks_releaseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksreleaseFieldTasksreleaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksreleaseFieldTasksreleaseMask)
	}
}

// RegisterEventsendType Granted transaction completed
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

// GetEventsend Granted transaction completed
func (r *RegisterEventsendType) GetEventsend() RegisterEventsendFieldEvents_endEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendFieldEventsendMask) != 0
}

// SetEventsend Granted transaction completed
func (r *RegisterEventsendType) SetEventsend(value RegisterEventsendFieldEvents_endEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendFieldEventsendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendFieldEventsendMask)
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

// RegisterEventsacquiredType Semaphore acquired
type RegisterEventsacquiredType uint32

func (r *RegisterEventsacquiredType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsacquiredType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsacquiredType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsacquiredType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsacquiredType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsacquiredFieldEvents_acquiredEnumType bool

const (
	// RegisterEventsacquiredFieldEventsacquiredEnumNotgenerated Event not generated
	RegisterEventsacquiredFieldEventsacquiredEnumNotgenerated RegisterEventsacquiredFieldEvents_acquiredEnumType = false

	// RegisterEventsacquiredFieldEventsacquiredEnumGenerated Event generated
	RegisterEventsacquiredFieldEventsacquiredEnumGenerated RegisterEventsacquiredFieldEvents_acquiredEnumType = true

	RegisterEventsacquiredFieldEventsacquiredShift = 0
	RegisterEventsacquiredFieldEventsacquiredMask  = 0x1
)

// GetEventsacquired Semaphore acquired
func (r *RegisterEventsacquiredType) GetEventsacquired() RegisterEventsacquiredFieldEvents_acquiredEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsacquiredFieldEventsacquiredMask) != 0
}

// SetEventsacquired Semaphore acquired
func (r *RegisterEventsacquiredType) SetEventsacquired(value RegisterEventsacquiredFieldEvents_acquiredEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsacquiredFieldEventsacquiredMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsacquiredFieldEventsacquiredMask)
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

type RegisterShortsFieldEnd_acquireEnumType bool

const (
	// RegisterShortsFieldEndacquireEnumDisabled Disable shortcut
	RegisterShortsFieldEndacquireEnumDisabled RegisterShortsFieldEnd_acquireEnumType = false

	// RegisterShortsFieldEndacquireEnumEnabled Enable shortcut
	RegisterShortsFieldEndacquireEnumEnabled RegisterShortsFieldEnd_acquireEnumType = true

	RegisterShortsFieldEndacquireShift = 2
	RegisterShortsFieldEndacquireMask  = 0x4
)

// GetEndacquire Shortcut between event END and task ACQUIRE
func (r *RegisterShortsType) GetEndacquire() RegisterShortsFieldEnd_acquireEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEndacquireMask) != 0
}

// SetEndacquire Shortcut between event END and task ACQUIRE
func (r *RegisterShortsType) SetEndacquire(value RegisterShortsFieldEnd_acquireEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEndacquireMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEndacquireMask)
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

type RegisterIntensetFieldEndEnumType bool

const (
	// RegisterIntensetFieldEndEnumDisabled Read: Disabled
	RegisterIntensetFieldEndEnumDisabled RegisterIntensetFieldEndEnumType = false

	// RegisterIntensetFieldEndEnumEnabled Read: Enabled
	RegisterIntensetFieldEndEnumEnabled RegisterIntensetFieldEndEnumType = true

	// RegisterIntensetFieldEndEnumSet Enable
	RegisterIntensetFieldEndEnumSet RegisterIntensetFieldEndEnumType = true

	RegisterIntensetFieldEndShift = 1
	RegisterIntensetFieldEndMask  = 0x2
)

// GetEnd Write '1' to enable interrupt for event END
func (r *RegisterIntensetType) GetEnd() RegisterIntensetFieldEndEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndMask) != 0
}

// SetEnd Write '1' to enable interrupt for event END
//
// SetEnd sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEnd() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldEndMask)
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
//
// SetEndrx sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEndrx() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldEndrxMask)
}

type RegisterIntensetFieldAcquiredEnumType bool

const (
	// RegisterIntensetFieldAcquiredEnumDisabled Read: Disabled
	RegisterIntensetFieldAcquiredEnumDisabled RegisterIntensetFieldAcquiredEnumType = false

	// RegisterIntensetFieldAcquiredEnumEnabled Read: Enabled
	RegisterIntensetFieldAcquiredEnumEnabled RegisterIntensetFieldAcquiredEnumType = true

	// RegisterIntensetFieldAcquiredEnumSet Enable
	RegisterIntensetFieldAcquiredEnumSet RegisterIntensetFieldAcquiredEnumType = true

	RegisterIntensetFieldAcquiredShift = 10
	RegisterIntensetFieldAcquiredMask  = 0x400
)

// GetAcquired Write '1' to enable interrupt for event ACQUIRED
func (r *RegisterIntensetType) GetAcquired() RegisterIntensetFieldAcquiredEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldAcquiredMask) != 0
}

// SetAcquired Write '1' to enable interrupt for event ACQUIRED
//
// SetAcquired sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetAcquired() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldAcquiredMask)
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

type RegisterIntenclrFieldEndEnumType bool

const (
	// RegisterIntenclrFieldEndEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndEnumDisabled RegisterIntenclrFieldEndEnumType = false

	// RegisterIntenclrFieldEndEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndEnumEnabled RegisterIntenclrFieldEndEnumType = true

	// RegisterIntenclrFieldEndEnumClear Disable
	RegisterIntenclrFieldEndEnumClear RegisterIntenclrFieldEndEnumType = true

	RegisterIntenclrFieldEndShift = 1
	RegisterIntenclrFieldEndMask  = 0x2
)

// GetEnd Write '1' to disable interrupt for event END
func (r *RegisterIntenclrType) GetEnd() RegisterIntenclrFieldEndEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndMask) != 0
}

// ClearEnd Write '1' to disable interrupt for event END
//
// ClearEnd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEnd() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldEndMask)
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

// ClearEndrx Write '1' to disable interrupt for event ENDRX
//
// ClearEndrx clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEndrx() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldEndrxMask)
}

type RegisterIntenclrFieldAcquiredEnumType bool

const (
	// RegisterIntenclrFieldAcquiredEnumDisabled Read: Disabled
	RegisterIntenclrFieldAcquiredEnumDisabled RegisterIntenclrFieldAcquiredEnumType = false

	// RegisterIntenclrFieldAcquiredEnumEnabled Read: Enabled
	RegisterIntenclrFieldAcquiredEnumEnabled RegisterIntenclrFieldAcquiredEnumType = true

	// RegisterIntenclrFieldAcquiredEnumClear Disable
	RegisterIntenclrFieldAcquiredEnumClear RegisterIntenclrFieldAcquiredEnumType = true

	RegisterIntenclrFieldAcquiredShift = 10
	RegisterIntenclrFieldAcquiredMask  = 0x400
)

// GetAcquired Write '1' to disable interrupt for event ACQUIRED
func (r *RegisterIntenclrType) GetAcquired() RegisterIntenclrFieldAcquiredEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldAcquiredMask) != 0
}

// ClearAcquired Write '1' to disable interrupt for event ACQUIRED
//
// ClearAcquired clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearAcquired() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldAcquiredMask)
}

// RegisterSemstatType Semaphore status register
type RegisterSemstatType uint32

func (r *RegisterSemstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSemstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSemstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSemstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSemstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSemstatFieldSemstatEnumType uint8

const (
	// RegisterSemstatFieldSemstatEnumFree Semaphore is free
	RegisterSemstatFieldSemstatEnumFree RegisterSemstatFieldSemstatEnumType = 0x0

	// RegisterSemstatFieldSemstatEnumCpu Semaphore is assigned to CPU
	RegisterSemstatFieldSemstatEnumCpu RegisterSemstatFieldSemstatEnumType = 0x1

	// RegisterSemstatFieldSemstatEnumSpis Semaphore is assigned to SPI slave
	RegisterSemstatFieldSemstatEnumSpis RegisterSemstatFieldSemstatEnumType = 0x2

	// RegisterSemstatFieldSemstatEnumCpupending Semaphore is assigned to SPI but a handover to the CPU is pending
	RegisterSemstatFieldSemstatEnumCpupending RegisterSemstatFieldSemstatEnumType = 0x3

	RegisterSemstatFieldSemstatShift = 0
	RegisterSemstatFieldSemstatMask  = 0x3
)

// GetSemstat Semaphore status
func (r *RegisterSemstatType) GetSemstat() RegisterSemstatFieldSemstatEnumType {
	return RegisterSemstatFieldSemstatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSemstatFieldSemstatMask) >> RegisterSemstatFieldSemstatShift)
}

// RegisterStatusType Status from last transaction
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterStatusType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterStatusType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterStatusFieldOverreadEnumType bool

const (
	// RegisterStatusFieldOverreadEnumNotpresent Read: error not present
	RegisterStatusFieldOverreadEnumNotpresent RegisterStatusFieldOverreadEnumType = false

	// RegisterStatusFieldOverreadEnumPresent Read: error present
	RegisterStatusFieldOverreadEnumPresent RegisterStatusFieldOverreadEnumType = true

	// RegisterStatusFieldOverreadEnumClear Write: clear error on writing '1'
	RegisterStatusFieldOverreadEnumClear RegisterStatusFieldOverreadEnumType = true

	RegisterStatusFieldOverreadShift = 0
	RegisterStatusFieldOverreadMask  = 0x1
)

// GetOverread TX buffer over-read detected, and prevented
func (r *RegisterStatusType) GetOverread() RegisterStatusFieldOverreadEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOverreadMask) != 0
}

// ClearOverread TX buffer over-read detected, and prevented
//
// ClearOverread clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearOverread() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldOverreadMask)
}

type RegisterStatusFieldOverflowEnumType bool

const (
	// RegisterStatusFieldOverflowEnumNotpresent Read: error not present
	RegisterStatusFieldOverflowEnumNotpresent RegisterStatusFieldOverflowEnumType = false

	// RegisterStatusFieldOverflowEnumPresent Read: error present
	RegisterStatusFieldOverflowEnumPresent RegisterStatusFieldOverflowEnumType = true

	// RegisterStatusFieldOverflowEnumClear Write: clear error on writing '1'
	RegisterStatusFieldOverflowEnumClear RegisterStatusFieldOverflowEnumType = true

	RegisterStatusFieldOverflowShift = 1
	RegisterStatusFieldOverflowMask  = 0x2
)

// GetOverflow RX buffer overflow detected, and prevented
func (r *RegisterStatusType) GetOverflow() RegisterStatusFieldOverflowEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOverflowMask) != 0
}

// ClearOverflow RX buffer overflow detected, and prevented
//
// ClearOverflow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearOverflow() {
	volatile.StoreUint32((*uint32)(r), RegisterStatusFieldOverflowMask)
}

// RegisterEnableType Enable SPI slave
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
	// RegisterEnableFieldEnableEnumDisabled Disable SPI slave
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable SPI slave
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x2

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0xf
)

// GetEnable Enable or disable SPI slave
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable SPI slave
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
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

// RegisterDefType Default character. Character clocked out in case of an ignored transaction.
type RegisterDefType uint32

func (r *RegisterDefType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDefType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDefType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDefType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDefType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDefFieldDefShift = 0
	RegisterDefFieldDefMask  = 0xff
)

// GetDef Default character. Character clocked out in case of an ignored transaction.
func (r *RegisterDefType) GetDef() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDefFieldDefMask) >> RegisterDefFieldDefShift)
}

// SetDef Default character. Character clocked out in case of an ignored transaction.
func (r *RegisterDefType) SetDef(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDefFieldDefMask)|(uint32(value)<<RegisterDefFieldDefShift))
}

// RegisterOrcType Over-read character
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

// GetOrc Over-read character. Character clocked out after an over-read of the transmit buffer.
func (r *RegisterOrcType) GetOrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOrcFieldOrcMask) >> RegisterOrcFieldOrcShift)
}

// SetOrc Over-read character. Character clocked out after an over-read of the transmit buffer.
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

// RegisterCsnType Pin select for CSN signal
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

// RegisterPtrType RXD data pointer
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

// GetPtr RXD data pointer
func (r *RegisterPtrType) GetPtr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPtrFieldPtrMask) >> RegisterPtrFieldPtrShift)
}

// SetPtr RXD data pointer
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

// RegisterAmountType Number of bytes received in last granted transaction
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

// GetAmount Number of bytes received in the last granted transaction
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
