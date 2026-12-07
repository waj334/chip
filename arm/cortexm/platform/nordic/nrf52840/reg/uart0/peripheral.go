//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package uart0

import (
	"unsafe"
	"volatile"
)

var (
	Uart0 = (*_uart0)(unsafe.Pointer(uintptr(0x40002000)))
)

type _uart0 struct {
	Tasksstartrx RegisterTasksstartrxType
	Tasksstoprx  RegisterTasksstoprxType
	Tasksstarttx RegisterTasksstarttxType
	Tasksstoptx  RegisterTasksstoptxType
	_            [12]byte
	Taskssuspend RegisterTaskssuspendType
	_            [224]byte
	Eventscts    RegisterEventsctsType
	Eventsncts   RegisterEventsnctsType
	Eventsrxdrdy RegisterEventsrxdrdyType
	_            [16]byte
	Eventstxdrdy RegisterEventstxdrdyType
	_            [4]byte
	Eventserror  RegisterEventserrorType
	_            [28]byte
	Eventsrxto   RegisterEventsrxtoType
	_            [184]byte
	Shorts       RegisterShortsType
	_            [256]byte
	Intenset     RegisterIntensetType
	Intenclr     RegisterIntenclrType
	_            [372]byte
	Errorsrc     RegisterErrorsrcType
	_            [124]byte
	Enable       RegisterEnableType
	_            [4]byte
	Psel         _subPsel
	Rxd          RegisterRxdType
	Txd          RegisterTxdType
	_            [4]byte
	Baudrate     RegisterBaudrateType
	_            [68]byte
	Config       RegisterConfigType
}

type _subPsel struct {
	Rts RegisterRtsType
	Txd RegisterPseltxdType
	Cts RegisterCtsType
	Rxd RegisterPselrxdType
}

// RegisterTasksstartrxType Start UART receiver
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

// SetTasksstartrx Start UART receiver
func (r *RegisterTasksstartrxType) SetTasksstartrx(value RegisterTasksstartrxFieldTasks_startrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartrxFieldTasksstartrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartrxFieldTasksstartrxMask)
	}
}

// RegisterTasksstoprxType Stop UART receiver
type RegisterTasksstoprxType uint32

func (r *RegisterTasksstoprxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstoprxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstoprxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstoprxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstoprxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstoprxFieldTasks_stoprxEnumType bool

const (
	// RegisterTasksstoprxFieldTasksstoprxEnumTrigger Trigger task
	RegisterTasksstoprxFieldTasksstoprxEnumTrigger RegisterTasksstoprxFieldTasks_stoprxEnumType = true

	RegisterTasksstoprxFieldTasksstoprxShift = 0
	RegisterTasksstoprxFieldTasksstoprxMask  = 0x1
)

// SetTasksstoprx Stop UART receiver
func (r *RegisterTasksstoprxType) SetTasksstoprx(value RegisterTasksstoprxFieldTasks_stoprxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstoprxFieldTasksstoprxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstoprxFieldTasksstoprxMask)
	}
}

// RegisterTasksstarttxType Start UART transmitter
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

// SetTasksstarttx Start UART transmitter
func (r *RegisterTasksstarttxType) SetTasksstarttx(value RegisterTasksstarttxFieldTasks_starttxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstarttxFieldTasksstarttxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstarttxFieldTasksstarttxMask)
	}
}

// RegisterTasksstoptxType Stop UART transmitter
type RegisterTasksstoptxType uint32

func (r *RegisterTasksstoptxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstoptxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstoptxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstoptxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstoptxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstoptxFieldTasks_stoptxEnumType bool

const (
	// RegisterTasksstoptxFieldTasksstoptxEnumTrigger Trigger task
	RegisterTasksstoptxFieldTasksstoptxEnumTrigger RegisterTasksstoptxFieldTasks_stoptxEnumType = true

	RegisterTasksstoptxFieldTasksstoptxShift = 0
	RegisterTasksstoptxFieldTasksstoptxMask  = 0x1
)

// SetTasksstoptx Stop UART transmitter
func (r *RegisterTasksstoptxType) SetTasksstoptx(value RegisterTasksstoptxFieldTasks_stoptxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstoptxFieldTasksstoptxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstoptxFieldTasksstoptxMask)
	}
}

// RegisterTaskssuspendType Suspend UART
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

// SetTaskssuspend Suspend UART
func (r *RegisterTaskssuspendType) SetTaskssuspend(value RegisterTaskssuspendFieldTasks_suspendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskssuspendFieldTaskssuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskssuspendFieldTaskssuspendMask)
	}
}

// RegisterEventsctsType CTS is activated (set low). Clear To Send.
type RegisterEventsctsType uint32

func (r *RegisterEventsctsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsctsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsctsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsctsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsctsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsctsFieldEvents_ctsEnumType bool

const (
	// RegisterEventsctsFieldEventsctsEnumNotgenerated Event not generated
	RegisterEventsctsFieldEventsctsEnumNotgenerated RegisterEventsctsFieldEvents_ctsEnumType = false

	// RegisterEventsctsFieldEventsctsEnumGenerated Event generated
	RegisterEventsctsFieldEventsctsEnumGenerated RegisterEventsctsFieldEvents_ctsEnumType = true

	RegisterEventsctsFieldEventsctsShift = 0
	RegisterEventsctsFieldEventsctsMask  = 0x1
)

// GetEventscts CTS is activated (set low). Clear To Send.
func (r *RegisterEventsctsType) GetEventscts() RegisterEventsctsFieldEvents_ctsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsctsFieldEventsctsMask) != 0
}

// SetEventscts CTS is activated (set low). Clear To Send.
func (r *RegisterEventsctsType) SetEventscts(value RegisterEventsctsFieldEvents_ctsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsctsFieldEventsctsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsctsFieldEventsctsMask)
	}
}

// RegisterEventsnctsType CTS is deactivated (set high). Not Clear To Send.
type RegisterEventsnctsType uint32

func (r *RegisterEventsnctsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsnctsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsnctsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsnctsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsnctsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsnctsFieldEvents_nctsEnumType bool

const (
	// RegisterEventsnctsFieldEventsnctsEnumNotgenerated Event not generated
	RegisterEventsnctsFieldEventsnctsEnumNotgenerated RegisterEventsnctsFieldEvents_nctsEnumType = false

	// RegisterEventsnctsFieldEventsnctsEnumGenerated Event generated
	RegisterEventsnctsFieldEventsnctsEnumGenerated RegisterEventsnctsFieldEvents_nctsEnumType = true

	RegisterEventsnctsFieldEventsnctsShift = 0
	RegisterEventsnctsFieldEventsnctsMask  = 0x1
)

// GetEventsncts CTS is deactivated (set high). Not Clear To Send.
func (r *RegisterEventsnctsType) GetEventsncts() RegisterEventsnctsFieldEvents_nctsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsnctsFieldEventsnctsMask) != 0
}

// SetEventsncts CTS is deactivated (set high). Not Clear To Send.
func (r *RegisterEventsnctsType) SetEventsncts(value RegisterEventsnctsFieldEvents_nctsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsnctsFieldEventsnctsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsnctsFieldEventsnctsMask)
	}
}

// RegisterEventsrxdrdyType Data received in RXD
type RegisterEventsrxdrdyType uint32

func (r *RegisterEventsrxdrdyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrxdrdyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrxdrdyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrxdrdyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrxdrdyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrxdrdyFieldEvents_rxdrdyEnumType bool

const (
	// RegisterEventsrxdrdyFieldEventsrxdrdyEnumNotgenerated Event not generated
	RegisterEventsrxdrdyFieldEventsrxdrdyEnumNotgenerated RegisterEventsrxdrdyFieldEvents_rxdrdyEnumType = false

	// RegisterEventsrxdrdyFieldEventsrxdrdyEnumGenerated Event generated
	RegisterEventsrxdrdyFieldEventsrxdrdyEnumGenerated RegisterEventsrxdrdyFieldEvents_rxdrdyEnumType = true

	RegisterEventsrxdrdyFieldEventsrxdrdyShift = 0
	RegisterEventsrxdrdyFieldEventsrxdrdyMask  = 0x1
)

// GetEventsrxdrdy Data received in RXD
func (r *RegisterEventsrxdrdyType) GetEventsrxdrdy() RegisterEventsrxdrdyFieldEvents_rxdrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxdrdyFieldEventsrxdrdyMask) != 0
}

// SetEventsrxdrdy Data received in RXD
func (r *RegisterEventsrxdrdyType) SetEventsrxdrdy(value RegisterEventsrxdrdyFieldEvents_rxdrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxdrdyFieldEventsrxdrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxdrdyFieldEventsrxdrdyMask)
	}
}

// RegisterEventstxdrdyType Data sent from TXD
type RegisterEventstxdrdyType uint32

func (r *RegisterEventstxdrdyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstxdrdyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstxdrdyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstxdrdyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstxdrdyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstxdrdyFieldEvents_txdrdyEnumType bool

const (
	// RegisterEventstxdrdyFieldEventstxdrdyEnumNotgenerated Event not generated
	RegisterEventstxdrdyFieldEventstxdrdyEnumNotgenerated RegisterEventstxdrdyFieldEvents_txdrdyEnumType = false

	// RegisterEventstxdrdyFieldEventstxdrdyEnumGenerated Event generated
	RegisterEventstxdrdyFieldEventstxdrdyEnumGenerated RegisterEventstxdrdyFieldEvents_txdrdyEnumType = true

	RegisterEventstxdrdyFieldEventstxdrdyShift = 0
	RegisterEventstxdrdyFieldEventstxdrdyMask  = 0x1
)

// GetEventstxdrdy Data sent from TXD
func (r *RegisterEventstxdrdyType) GetEventstxdrdy() RegisterEventstxdrdyFieldEvents_txdrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstxdrdyFieldEventstxdrdyMask) != 0
}

// SetEventstxdrdy Data sent from TXD
func (r *RegisterEventstxdrdyType) SetEventstxdrdy(value RegisterEventstxdrdyFieldEvents_txdrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstxdrdyFieldEventstxdrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstxdrdyFieldEventstxdrdyMask)
	}
}

// RegisterEventserrorType Error detected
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

// GetEventserror Error detected
func (r *RegisterEventserrorType) GetEventserror() RegisterEventserrorFieldEvents_errorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventserrorFieldEventserrorMask) != 0
}

// SetEventserror Error detected
func (r *RegisterEventserrorType) SetEventserror(value RegisterEventserrorFieldEvents_errorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventserrorFieldEventserrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventserrorFieldEventserrorMask)
	}
}

// RegisterEventsrxtoType Receiver timeout
type RegisterEventsrxtoType uint32

func (r *RegisterEventsrxtoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrxtoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrxtoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrxtoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrxtoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrxtoFieldEvents_rxtoEnumType bool

const (
	// RegisterEventsrxtoFieldEventsrxtoEnumNotgenerated Event not generated
	RegisterEventsrxtoFieldEventsrxtoEnumNotgenerated RegisterEventsrxtoFieldEvents_rxtoEnumType = false

	// RegisterEventsrxtoFieldEventsrxtoEnumGenerated Event generated
	RegisterEventsrxtoFieldEventsrxtoEnumGenerated RegisterEventsrxtoFieldEvents_rxtoEnumType = true

	RegisterEventsrxtoFieldEventsrxtoShift = 0
	RegisterEventsrxtoFieldEventsrxtoMask  = 0x1
)

// GetEventsrxto Receiver timeout
func (r *RegisterEventsrxtoType) GetEventsrxto() RegisterEventsrxtoFieldEvents_rxtoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxtoFieldEventsrxtoMask) != 0
}

// SetEventsrxto Receiver timeout
func (r *RegisterEventsrxtoType) SetEventsrxto(value RegisterEventsrxtoFieldEvents_rxtoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxtoFieldEventsrxtoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxtoFieldEventsrxtoMask)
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

type RegisterShortsFieldCts_startrxEnumType bool

const (
	// RegisterShortsFieldCtsstartrxEnumDisabled Disable shortcut
	RegisterShortsFieldCtsstartrxEnumDisabled RegisterShortsFieldCts_startrxEnumType = false

	// RegisterShortsFieldCtsstartrxEnumEnabled Enable shortcut
	RegisterShortsFieldCtsstartrxEnumEnabled RegisterShortsFieldCts_startrxEnumType = true

	RegisterShortsFieldCtsstartrxShift = 3
	RegisterShortsFieldCtsstartrxMask  = 0x8
)

// GetCtsstartrx Shortcut between event CTS and task STARTRX
func (r *RegisterShortsType) GetCtsstartrx() RegisterShortsFieldCts_startrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCtsstartrxMask) != 0
}

// SetCtsstartrx Shortcut between event CTS and task STARTRX
func (r *RegisterShortsType) SetCtsstartrx(value RegisterShortsFieldCts_startrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCtsstartrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCtsstartrxMask)
	}
}

type RegisterShortsFieldNcts_stoprxEnumType bool

const (
	// RegisterShortsFieldNctsstoprxEnumDisabled Disable shortcut
	RegisterShortsFieldNctsstoprxEnumDisabled RegisterShortsFieldNcts_stoprxEnumType = false

	// RegisterShortsFieldNctsstoprxEnumEnabled Enable shortcut
	RegisterShortsFieldNctsstoprxEnumEnabled RegisterShortsFieldNcts_stoprxEnumType = true

	RegisterShortsFieldNctsstoprxShift = 4
	RegisterShortsFieldNctsstoprxMask  = 0x10
)

// GetNctsstoprx Shortcut between event NCTS and task STOPRX
func (r *RegisterShortsType) GetNctsstoprx() RegisterShortsFieldNcts_stoprxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldNctsstoprxMask) != 0
}

// SetNctsstoprx Shortcut between event NCTS and task STOPRX
func (r *RegisterShortsType) SetNctsstoprx(value RegisterShortsFieldNcts_stoprxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldNctsstoprxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldNctsstoprxMask)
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

type RegisterIntensetFieldCtsEnumType bool

const (
	// RegisterIntensetFieldCtsEnumDisabled Read: Disabled
	RegisterIntensetFieldCtsEnumDisabled RegisterIntensetFieldCtsEnumType = false

	// RegisterIntensetFieldCtsEnumEnabled Read: Enabled
	RegisterIntensetFieldCtsEnumEnabled RegisterIntensetFieldCtsEnumType = true

	// RegisterIntensetFieldCtsEnumSet Enable
	RegisterIntensetFieldCtsEnumSet RegisterIntensetFieldCtsEnumType = true

	RegisterIntensetFieldCtsShift = 0
	RegisterIntensetFieldCtsMask  = 0x1
)

// GetCts Write '1' to enable interrupt for event CTS
func (r *RegisterIntensetType) GetCts() RegisterIntensetFieldCtsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCtsMask) != 0
}

// SetCts Write '1' to enable interrupt for event CTS
func (r *RegisterIntensetType) SetCts(value RegisterIntensetFieldCtsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCtsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCtsMask)
	}
}

type RegisterIntensetFieldNctsEnumType bool

const (
	// RegisterIntensetFieldNctsEnumDisabled Read: Disabled
	RegisterIntensetFieldNctsEnumDisabled RegisterIntensetFieldNctsEnumType = false

	// RegisterIntensetFieldNctsEnumEnabled Read: Enabled
	RegisterIntensetFieldNctsEnumEnabled RegisterIntensetFieldNctsEnumType = true

	// RegisterIntensetFieldNctsEnumSet Enable
	RegisterIntensetFieldNctsEnumSet RegisterIntensetFieldNctsEnumType = true

	RegisterIntensetFieldNctsShift = 1
	RegisterIntensetFieldNctsMask  = 0x2
)

// GetNcts Write '1' to enable interrupt for event NCTS
func (r *RegisterIntensetType) GetNcts() RegisterIntensetFieldNctsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldNctsMask) != 0
}

// SetNcts Write '1' to enable interrupt for event NCTS
func (r *RegisterIntensetType) SetNcts(value RegisterIntensetFieldNctsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldNctsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldNctsMask)
	}
}

type RegisterIntensetFieldRxdrdyEnumType bool

const (
	// RegisterIntensetFieldRxdrdyEnumDisabled Read: Disabled
	RegisterIntensetFieldRxdrdyEnumDisabled RegisterIntensetFieldRxdrdyEnumType = false

	// RegisterIntensetFieldRxdrdyEnumEnabled Read: Enabled
	RegisterIntensetFieldRxdrdyEnumEnabled RegisterIntensetFieldRxdrdyEnumType = true

	// RegisterIntensetFieldRxdrdyEnumSet Enable
	RegisterIntensetFieldRxdrdyEnumSet RegisterIntensetFieldRxdrdyEnumType = true

	RegisterIntensetFieldRxdrdyShift = 2
	RegisterIntensetFieldRxdrdyMask  = 0x4
)

// GetRxdrdy Write '1' to enable interrupt for event RXDRDY
func (r *RegisterIntensetType) GetRxdrdy() RegisterIntensetFieldRxdrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxdrdyMask) != 0
}

// SetRxdrdy Write '1' to enable interrupt for event RXDRDY
func (r *RegisterIntensetType) SetRxdrdy(value RegisterIntensetFieldRxdrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxdrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxdrdyMask)
	}
}

type RegisterIntensetFieldTxdrdyEnumType bool

const (
	// RegisterIntensetFieldTxdrdyEnumDisabled Read: Disabled
	RegisterIntensetFieldTxdrdyEnumDisabled RegisterIntensetFieldTxdrdyEnumType = false

	// RegisterIntensetFieldTxdrdyEnumEnabled Read: Enabled
	RegisterIntensetFieldTxdrdyEnumEnabled RegisterIntensetFieldTxdrdyEnumType = true

	// RegisterIntensetFieldTxdrdyEnumSet Enable
	RegisterIntensetFieldTxdrdyEnumSet RegisterIntensetFieldTxdrdyEnumType = true

	RegisterIntensetFieldTxdrdyShift = 7
	RegisterIntensetFieldTxdrdyMask  = 0x80
)

// GetTxdrdy Write '1' to enable interrupt for event TXDRDY
func (r *RegisterIntensetType) GetTxdrdy() RegisterIntensetFieldTxdrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTxdrdyMask) != 0
}

// SetTxdrdy Write '1' to enable interrupt for event TXDRDY
func (r *RegisterIntensetType) SetTxdrdy(value RegisterIntensetFieldTxdrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTxdrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTxdrdyMask)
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

type RegisterIntensetFieldRxtoEnumType bool

const (
	// RegisterIntensetFieldRxtoEnumDisabled Read: Disabled
	RegisterIntensetFieldRxtoEnumDisabled RegisterIntensetFieldRxtoEnumType = false

	// RegisterIntensetFieldRxtoEnumEnabled Read: Enabled
	RegisterIntensetFieldRxtoEnumEnabled RegisterIntensetFieldRxtoEnumType = true

	// RegisterIntensetFieldRxtoEnumSet Enable
	RegisterIntensetFieldRxtoEnumSet RegisterIntensetFieldRxtoEnumType = true

	RegisterIntensetFieldRxtoShift = 17
	RegisterIntensetFieldRxtoMask  = 0x20000
)

// GetRxto Write '1' to enable interrupt for event RXTO
func (r *RegisterIntensetType) GetRxto() RegisterIntensetFieldRxtoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxtoMask) != 0
}

// SetRxto Write '1' to enable interrupt for event RXTO
func (r *RegisterIntensetType) SetRxto(value RegisterIntensetFieldRxtoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxtoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxtoMask)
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

type RegisterIntenclrFieldCtsEnumType bool

const (
	// RegisterIntenclrFieldCtsEnumDisabled Read: Disabled
	RegisterIntenclrFieldCtsEnumDisabled RegisterIntenclrFieldCtsEnumType = false

	// RegisterIntenclrFieldCtsEnumEnabled Read: Enabled
	RegisterIntenclrFieldCtsEnumEnabled RegisterIntenclrFieldCtsEnumType = true

	// RegisterIntenclrFieldCtsEnumClear Disable
	RegisterIntenclrFieldCtsEnumClear RegisterIntenclrFieldCtsEnumType = true

	RegisterIntenclrFieldCtsShift = 0
	RegisterIntenclrFieldCtsMask  = 0x1
)

// GetCts Write '1' to disable interrupt for event CTS
func (r *RegisterIntenclrType) GetCts() RegisterIntenclrFieldCtsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCtsMask) != 0
}

// SetCts Write '1' to disable interrupt for event CTS
func (r *RegisterIntenclrType) SetCts(value RegisterIntenclrFieldCtsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCtsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCtsMask)
	}
}

type RegisterIntenclrFieldNctsEnumType bool

const (
	// RegisterIntenclrFieldNctsEnumDisabled Read: Disabled
	RegisterIntenclrFieldNctsEnumDisabled RegisterIntenclrFieldNctsEnumType = false

	// RegisterIntenclrFieldNctsEnumEnabled Read: Enabled
	RegisterIntenclrFieldNctsEnumEnabled RegisterIntenclrFieldNctsEnumType = true

	// RegisterIntenclrFieldNctsEnumClear Disable
	RegisterIntenclrFieldNctsEnumClear RegisterIntenclrFieldNctsEnumType = true

	RegisterIntenclrFieldNctsShift = 1
	RegisterIntenclrFieldNctsMask  = 0x2
)

// GetNcts Write '1' to disable interrupt for event NCTS
func (r *RegisterIntenclrType) GetNcts() RegisterIntenclrFieldNctsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldNctsMask) != 0
}

// SetNcts Write '1' to disable interrupt for event NCTS
func (r *RegisterIntenclrType) SetNcts(value RegisterIntenclrFieldNctsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldNctsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldNctsMask)
	}
}

type RegisterIntenclrFieldRxdrdyEnumType bool

const (
	// RegisterIntenclrFieldRxdrdyEnumDisabled Read: Disabled
	RegisterIntenclrFieldRxdrdyEnumDisabled RegisterIntenclrFieldRxdrdyEnumType = false

	// RegisterIntenclrFieldRxdrdyEnumEnabled Read: Enabled
	RegisterIntenclrFieldRxdrdyEnumEnabled RegisterIntenclrFieldRxdrdyEnumType = true

	// RegisterIntenclrFieldRxdrdyEnumClear Disable
	RegisterIntenclrFieldRxdrdyEnumClear RegisterIntenclrFieldRxdrdyEnumType = true

	RegisterIntenclrFieldRxdrdyShift = 2
	RegisterIntenclrFieldRxdrdyMask  = 0x4
)

// GetRxdrdy Write '1' to disable interrupt for event RXDRDY
func (r *RegisterIntenclrType) GetRxdrdy() RegisterIntenclrFieldRxdrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxdrdyMask) != 0
}

// SetRxdrdy Write '1' to disable interrupt for event RXDRDY
func (r *RegisterIntenclrType) SetRxdrdy(value RegisterIntenclrFieldRxdrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxdrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxdrdyMask)
	}
}

type RegisterIntenclrFieldTxdrdyEnumType bool

const (
	// RegisterIntenclrFieldTxdrdyEnumDisabled Read: Disabled
	RegisterIntenclrFieldTxdrdyEnumDisabled RegisterIntenclrFieldTxdrdyEnumType = false

	// RegisterIntenclrFieldTxdrdyEnumEnabled Read: Enabled
	RegisterIntenclrFieldTxdrdyEnumEnabled RegisterIntenclrFieldTxdrdyEnumType = true

	// RegisterIntenclrFieldTxdrdyEnumClear Disable
	RegisterIntenclrFieldTxdrdyEnumClear RegisterIntenclrFieldTxdrdyEnumType = true

	RegisterIntenclrFieldTxdrdyShift = 7
	RegisterIntenclrFieldTxdrdyMask  = 0x80
)

// GetTxdrdy Write '1' to disable interrupt for event TXDRDY
func (r *RegisterIntenclrType) GetTxdrdy() RegisterIntenclrFieldTxdrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTxdrdyMask) != 0
}

// SetTxdrdy Write '1' to disable interrupt for event TXDRDY
func (r *RegisterIntenclrType) SetTxdrdy(value RegisterIntenclrFieldTxdrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTxdrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTxdrdyMask)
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

type RegisterIntenclrFieldRxtoEnumType bool

const (
	// RegisterIntenclrFieldRxtoEnumDisabled Read: Disabled
	RegisterIntenclrFieldRxtoEnumDisabled RegisterIntenclrFieldRxtoEnumType = false

	// RegisterIntenclrFieldRxtoEnumEnabled Read: Enabled
	RegisterIntenclrFieldRxtoEnumEnabled RegisterIntenclrFieldRxtoEnumType = true

	// RegisterIntenclrFieldRxtoEnumClear Disable
	RegisterIntenclrFieldRxtoEnumClear RegisterIntenclrFieldRxtoEnumType = true

	RegisterIntenclrFieldRxtoShift = 17
	RegisterIntenclrFieldRxtoMask  = 0x20000
)

// GetRxto Write '1' to disable interrupt for event RXTO
func (r *RegisterIntenclrType) GetRxto() RegisterIntenclrFieldRxtoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxtoMask) != 0
}

// SetRxto Write '1' to disable interrupt for event RXTO
func (r *RegisterIntenclrType) SetRxto(value RegisterIntenclrFieldRxtoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxtoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxtoMask)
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
	// RegisterErrorsrcFieldOverrunEnumNotpresent Read: error not present
	RegisterErrorsrcFieldOverrunEnumNotpresent RegisterErrorsrcFieldOverrunEnumType = false

	// RegisterErrorsrcFieldOverrunEnumPresent Read: error present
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

type RegisterErrorsrcFieldParityEnumType bool

const (
	// RegisterErrorsrcFieldParityEnumNotpresent Read: error not present
	RegisterErrorsrcFieldParityEnumNotpresent RegisterErrorsrcFieldParityEnumType = false

	// RegisterErrorsrcFieldParityEnumPresent Read: error present
	RegisterErrorsrcFieldParityEnumPresent RegisterErrorsrcFieldParityEnumType = true

	RegisterErrorsrcFieldParityShift = 1
	RegisterErrorsrcFieldParityMask  = 0x2
)

// GetParity Parity error
func (r *RegisterErrorsrcType) GetParity() RegisterErrorsrcFieldParityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorsrcFieldParityMask) != 0
}

// SetParity Parity error
func (r *RegisterErrorsrcType) SetParity(value RegisterErrorsrcFieldParityEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorsrcFieldParityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorsrcFieldParityMask)
	}
}

type RegisterErrorsrcFieldFramingEnumType bool

const (
	// RegisterErrorsrcFieldFramingEnumNotpresent Read: error not present
	RegisterErrorsrcFieldFramingEnumNotpresent RegisterErrorsrcFieldFramingEnumType = false

	// RegisterErrorsrcFieldFramingEnumPresent Read: error present
	RegisterErrorsrcFieldFramingEnumPresent RegisterErrorsrcFieldFramingEnumType = true

	RegisterErrorsrcFieldFramingShift = 2
	RegisterErrorsrcFieldFramingMask  = 0x4
)

// GetFraming Framing error occurred
func (r *RegisterErrorsrcType) GetFraming() RegisterErrorsrcFieldFramingEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorsrcFieldFramingMask) != 0
}

// SetFraming Framing error occurred
func (r *RegisterErrorsrcType) SetFraming(value RegisterErrorsrcFieldFramingEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorsrcFieldFramingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorsrcFieldFramingMask)
	}
}

type RegisterErrorsrcFieldBreakEnumType bool

const (
	// RegisterErrorsrcFieldBreakEnumNotpresent Read: error not present
	RegisterErrorsrcFieldBreakEnumNotpresent RegisterErrorsrcFieldBreakEnumType = false

	// RegisterErrorsrcFieldBreakEnumPresent Read: error present
	RegisterErrorsrcFieldBreakEnumPresent RegisterErrorsrcFieldBreakEnumType = true

	RegisterErrorsrcFieldBreakShift = 3
	RegisterErrorsrcFieldBreakMask  = 0x8
)

// GetBreak Break condition
func (r *RegisterErrorsrcType) GetBreak() RegisterErrorsrcFieldBreakEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorsrcFieldBreakMask) != 0
}

// SetBreak Break condition
func (r *RegisterErrorsrcType) SetBreak(value RegisterErrorsrcFieldBreakEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorsrcFieldBreakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorsrcFieldBreakMask)
	}
}

// RegisterEnableType Enable UART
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
	// RegisterEnableFieldEnableEnumDisabled Disable UART
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable UART
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x4

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0xf
)

// GetEnable Enable or disable UART
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable UART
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

// GetRxd RX data received in previous transfers, double buffered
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

// SetTxd TX data to be transferred
func (r *RegisterTxdType) SetTxd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxdFieldTxdMask)|(uint32(value)<<RegisterTxdFieldTxdShift))
}

// RegisterBaudrateType Baud rate. Accuracy depends on the HFCLK source selected.
type RegisterBaudrateType uint32

func (r *RegisterBaudrateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBaudrateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBaudrateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBaudrateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBaudrateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterBaudrateFieldBaudrateEnumType uint32

const (
	// RegisterBaudrateFieldBaudrateEnumBaud1200 1200 baud (actual rate: 1205)
	RegisterBaudrateFieldBaudrateEnumBaud1200 RegisterBaudrateFieldBaudrateEnumType = 0x4f000

	// RegisterBaudrateFieldBaudrateEnumBaud2400 2400 baud (actual rate: 2396)
	RegisterBaudrateFieldBaudrateEnumBaud2400 RegisterBaudrateFieldBaudrateEnumType = 0x9d000

	// RegisterBaudrateFieldBaudrateEnumBaud4800 4800 baud (actual rate: 4808)
	RegisterBaudrateFieldBaudrateEnumBaud4800 RegisterBaudrateFieldBaudrateEnumType = 0x13b000

	// RegisterBaudrateFieldBaudrateEnumBaud9600 9600 baud (actual rate: 9598)
	RegisterBaudrateFieldBaudrateEnumBaud9600 RegisterBaudrateFieldBaudrateEnumType = 0x275000

	// RegisterBaudrateFieldBaudrateEnumBaud14400 14400 baud (actual rate: 14414)
	RegisterBaudrateFieldBaudrateEnumBaud14400 RegisterBaudrateFieldBaudrateEnumType = 0x3b0000

	// RegisterBaudrateFieldBaudrateEnumBaud19200 19200 baud (actual rate: 19208)
	RegisterBaudrateFieldBaudrateEnumBaud19200 RegisterBaudrateFieldBaudrateEnumType = 0x4ea000

	// RegisterBaudrateFieldBaudrateEnumBaud28800 28800 baud (actual rate: 28829)
	RegisterBaudrateFieldBaudrateEnumBaud28800 RegisterBaudrateFieldBaudrateEnumType = 0x75f000

	// RegisterBaudrateFieldBaudrateEnumBaud31250 31250 baud
	RegisterBaudrateFieldBaudrateEnumBaud31250 RegisterBaudrateFieldBaudrateEnumType = 0x800000

	// RegisterBaudrateFieldBaudrateEnumBaud38400 38400 baud (actual rate: 38462)
	RegisterBaudrateFieldBaudrateEnumBaud38400 RegisterBaudrateFieldBaudrateEnumType = 0x9d5000

	// RegisterBaudrateFieldBaudrateEnumBaud56000 56000 baud (actual rate: 55944)
	RegisterBaudrateFieldBaudrateEnumBaud56000 RegisterBaudrateFieldBaudrateEnumType = 0xe50000

	// RegisterBaudrateFieldBaudrateEnumBaud57600 57600 baud (actual rate: 57762)
	RegisterBaudrateFieldBaudrateEnumBaud57600 RegisterBaudrateFieldBaudrateEnumType = 0xebf000

	// RegisterBaudrateFieldBaudrateEnumBaud76800 76800 baud (actual rate: 76923)
	RegisterBaudrateFieldBaudrateEnumBaud76800 RegisterBaudrateFieldBaudrateEnumType = 0x13a9000

	// RegisterBaudrateFieldBaudrateEnumBaud115200 115200 baud (actual rate: 115942)
	RegisterBaudrateFieldBaudrateEnumBaud115200 RegisterBaudrateFieldBaudrateEnumType = 0x1d7e000

	// RegisterBaudrateFieldBaudrateEnumBaud230400 230400 baud (actual rate: 231884)
	RegisterBaudrateFieldBaudrateEnumBaud230400 RegisterBaudrateFieldBaudrateEnumType = 0x3afb000

	// RegisterBaudrateFieldBaudrateEnumBaud250000 250000 baud
	RegisterBaudrateFieldBaudrateEnumBaud250000 RegisterBaudrateFieldBaudrateEnumType = 0x4000000

	// RegisterBaudrateFieldBaudrateEnumBaud460800 460800 baud (actual rate: 470588)
	RegisterBaudrateFieldBaudrateEnumBaud460800 RegisterBaudrateFieldBaudrateEnumType = 0x75f7000

	// RegisterBaudrateFieldBaudrateEnumBaud921600 921600 baud (actual rate: 941176)
	RegisterBaudrateFieldBaudrateEnumBaud921600 RegisterBaudrateFieldBaudrateEnumType = 0xebed000

	// RegisterBaudrateFieldBaudrateEnumBaud1m 1Mega baud
	RegisterBaudrateFieldBaudrateEnumBaud1m RegisterBaudrateFieldBaudrateEnumType = 0x10000000

	RegisterBaudrateFieldBaudrateShift = 0
	RegisterBaudrateFieldBaudrateMask  = 0xffffffff
)

// GetBaudrate Baud rate
func (r *RegisterBaudrateType) GetBaudrate() RegisterBaudrateFieldBaudrateEnumType {
	return RegisterBaudrateFieldBaudrateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBaudrateFieldBaudrateMask) >> RegisterBaudrateFieldBaudrateShift)
}

// SetBaudrate Baud rate
func (r *RegisterBaudrateType) SetBaudrate(value RegisterBaudrateFieldBaudrateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudrateFieldBaudrateMask)|(uint32(value)<<RegisterBaudrateFieldBaudrateShift))
}

// RegisterConfigType Configuration of parity and hardware flow control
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

type RegisterConfigFieldHwfcEnumType bool

const (
	// RegisterConfigFieldHwfcEnumDisabled Disabled
	RegisterConfigFieldHwfcEnumDisabled RegisterConfigFieldHwfcEnumType = false

	// RegisterConfigFieldHwfcEnumEnabled Enabled
	RegisterConfigFieldHwfcEnumEnabled RegisterConfigFieldHwfcEnumType = true

	RegisterConfigFieldHwfcShift = 0
	RegisterConfigFieldHwfcMask  = 0x1
)

// GetHwfc Hardware flow control
func (r *RegisterConfigType) GetHwfc() RegisterConfigFieldHwfcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldHwfcMask) != 0
}

// SetHwfc Hardware flow control
func (r *RegisterConfigType) SetHwfc(value RegisterConfigFieldHwfcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldHwfcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldHwfcMask)
	}
}

type RegisterConfigFieldParityEnumType uint8

const (
	// RegisterConfigFieldParityEnumExcluded Exclude parity bit
	RegisterConfigFieldParityEnumExcluded RegisterConfigFieldParityEnumType = 0x0

	// RegisterConfigFieldParityEnumIncluded Include parity bit
	RegisterConfigFieldParityEnumIncluded RegisterConfigFieldParityEnumType = 0x7

	RegisterConfigFieldParityShift = 1
	RegisterConfigFieldParityMask  = 0xe
)

// GetParity Parity
func (r *RegisterConfigType) GetParity() RegisterConfigFieldParityEnumType {
	return RegisterConfigFieldParityEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldParityMask) >> RegisterConfigFieldParityShift)
}

// SetParity Parity
func (r *RegisterConfigType) SetParity(value RegisterConfigFieldParityEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldParityMask)|(uint32(value)<<RegisterConfigFieldParityShift))
}

type RegisterConfigFieldStopEnumType bool

const (
	// RegisterConfigFieldStopEnumOne One stop bit
	RegisterConfigFieldStopEnumOne RegisterConfigFieldStopEnumType = false

	// RegisterConfigFieldStopEnumTwo Two stop bits
	RegisterConfigFieldStopEnumTwo RegisterConfigFieldStopEnumType = true

	RegisterConfigFieldStopShift = 4
	RegisterConfigFieldStopMask  = 0x10
)

// GetStop Stop bits
func (r *RegisterConfigType) GetStop() RegisterConfigFieldStopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldStopMask) != 0
}

// SetStop Stop bits
func (r *RegisterConfigType) SetStop(value RegisterConfigFieldStopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldStopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldStopMask)
	}
}

// RegisterRtsType Pin select for RTS
type RegisterRtsType uint32

func (r *RegisterRtsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtsFieldPinShift = 0
	RegisterRtsFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterRtsType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtsFieldPinMask) >> RegisterRtsFieldPinShift)
}

// SetPin Pin number
func (r *RegisterRtsType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtsFieldPinMask)|(uint32(value)<<RegisterRtsFieldPinShift))
}

const (
	RegisterRtsFieldPortShift = 5
	RegisterRtsFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterRtsType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtsFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterRtsType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtsFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtsFieldPortMask)
	}
}

type RegisterRtsFieldConnectEnumType bool

const (
	// RegisterRtsFieldConnectEnumDisconnected Disconnect
	RegisterRtsFieldConnectEnumDisconnected RegisterRtsFieldConnectEnumType = true

	// RegisterRtsFieldConnectEnumConnected Connect
	RegisterRtsFieldConnectEnumConnected RegisterRtsFieldConnectEnumType = false

	RegisterRtsFieldConnectShift = 31
	RegisterRtsFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterRtsType) GetConnect() RegisterRtsFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtsFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterRtsType) SetConnect(value RegisterRtsFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtsFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtsFieldConnectMask)
	}
}

// RegisterPseltxdType Pin select for TXD
type RegisterPseltxdType uint32

func (r *RegisterPseltxdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPseltxdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPseltxdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPseltxdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPseltxdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPseltxdFieldPinShift = 0
	RegisterPseltxdFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterPseltxdType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPseltxdFieldPinMask) >> RegisterPseltxdFieldPinShift)
}

// SetPin Pin number
func (r *RegisterPseltxdType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPseltxdFieldPinMask)|(uint32(value)<<RegisterPseltxdFieldPinShift))
}

const (
	RegisterPseltxdFieldPortShift = 5
	RegisterPseltxdFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterPseltxdType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPseltxdFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterPseltxdType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPseltxdFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPseltxdFieldPortMask)
	}
}

type RegisterPseltxdFieldConnectEnumType bool

const (
	// RegisterPseltxdFieldConnectEnumDisconnected Disconnect
	RegisterPseltxdFieldConnectEnumDisconnected RegisterPseltxdFieldConnectEnumType = true

	// RegisterPseltxdFieldConnectEnumConnected Connect
	RegisterPseltxdFieldConnectEnumConnected RegisterPseltxdFieldConnectEnumType = false

	RegisterPseltxdFieldConnectShift = 31
	RegisterPseltxdFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterPseltxdType) GetConnect() RegisterPseltxdFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPseltxdFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterPseltxdType) SetConnect(value RegisterPseltxdFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPseltxdFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPseltxdFieldConnectMask)
	}
}

// RegisterCtsType Pin select for CTS
type RegisterCtsType uint32

func (r *RegisterCtsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtsFieldPinShift = 0
	RegisterCtsFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterCtsType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtsFieldPinMask) >> RegisterCtsFieldPinShift)
}

// SetPin Pin number
func (r *RegisterCtsType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtsFieldPinMask)|(uint32(value)<<RegisterCtsFieldPinShift))
}

const (
	RegisterCtsFieldPortShift = 5
	RegisterCtsFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterCtsType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtsFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterCtsType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtsFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtsFieldPortMask)
	}
}

type RegisterCtsFieldConnectEnumType bool

const (
	// RegisterCtsFieldConnectEnumDisconnected Disconnect
	RegisterCtsFieldConnectEnumDisconnected RegisterCtsFieldConnectEnumType = true

	// RegisterCtsFieldConnectEnumConnected Connect
	RegisterCtsFieldConnectEnumConnected RegisterCtsFieldConnectEnumType = false

	RegisterCtsFieldConnectShift = 31
	RegisterCtsFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterCtsType) GetConnect() RegisterCtsFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtsFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterCtsType) SetConnect(value RegisterCtsFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtsFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtsFieldConnectMask)
	}
}

// RegisterPselrxdType Pin select for RXD
type RegisterPselrxdType uint32

func (r *RegisterPselrxdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPselrxdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPselrxdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPselrxdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPselrxdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPselrxdFieldPinShift = 0
	RegisterPselrxdFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterPselrxdType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPselrxdFieldPinMask) >> RegisterPselrxdFieldPinShift)
}

// SetPin Pin number
func (r *RegisterPselrxdType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPselrxdFieldPinMask)|(uint32(value)<<RegisterPselrxdFieldPinShift))
}

const (
	RegisterPselrxdFieldPortShift = 5
	RegisterPselrxdFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterPselrxdType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPselrxdFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterPselrxdType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPselrxdFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPselrxdFieldPortMask)
	}
}

type RegisterPselrxdFieldConnectEnumType bool

const (
	// RegisterPselrxdFieldConnectEnumDisconnected Disconnect
	RegisterPselrxdFieldConnectEnumDisconnected RegisterPselrxdFieldConnectEnumType = true

	// RegisterPselrxdFieldConnectEnumConnected Connect
	RegisterPselrxdFieldConnectEnumConnected RegisterPselrxdFieldConnectEnumType = false

	RegisterPselrxdFieldConnectShift = 31
	RegisterPselrxdFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterPselrxdType) GetConnect() RegisterPselrxdFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPselrxdFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterPselrxdType) SetConnect(value RegisterPselrxdFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPselrxdFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPselrxdFieldConnectMask)
	}
}
