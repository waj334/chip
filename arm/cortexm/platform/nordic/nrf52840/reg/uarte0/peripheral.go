//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package uarte0

import (
	"unsafe"
	"volatile"
)

var (
	Uarte0 = (*_uarte0)(unsafe.Pointer(uintptr(0x40002000)))
	Uarte1 = (*_uarte0)(unsafe.Pointer(uintptr(0x40028000)))

	Instances = [2]*_uarte0{
		Uarte0,
		Uarte1,
	}
)

type _uarte0 struct {
	Tasksstartrx    RegisterTasksstartrxType
	Tasksstoprx     RegisterTasksstoprxType
	Tasksstarttx    RegisterTasksstarttxType
	Tasksstoptx     RegisterTasksstoptxType
	_               [28]byte
	Tasksflushrx    RegisterTasksflushrxType
	_               [208]byte
	Eventscts       RegisterEventsctsType
	Eventsncts      RegisterEventsnctsType
	Eventsrxdrdy    RegisterEventsrxdrdyType
	_               [4]byte
	Eventsendrx     RegisterEventsendrxType
	_               [8]byte
	Eventstxdrdy    RegisterEventstxdrdyType
	Eventsendtx     RegisterEventsendtxType
	Eventserror     RegisterEventserrorType
	_               [28]byte
	Eventsrxto      RegisterEventsrxtoType
	_               [4]byte
	Eventsrxstarted RegisterEventsrxstartedType
	Eventstxstarted RegisterEventstxstartedType
	_               [4]byte
	Eventstxstopped RegisterEventstxstoppedType
	_               [164]byte
	Shorts          RegisterShortsType
	_               [252]byte
	Inten           RegisterIntenType
	Intenset        RegisterIntensetType
	Intenclr        RegisterIntenclrType
	_               [372]byte
	Errorsrc        RegisterErrorsrcType
	_               [124]byte
	Enable          RegisterEnableType
	_               [4]byte
	Psel            _subPsel
	_               [12]byte
	Baudrate        RegisterBaudrateType
	_               [12]byte
	Rxd             _subRxd
	_               [4]byte
	Txd             _subTxd
	_               [28]byte
	Config          RegisterConfigType
}

type _subPsel struct {
	Rts RegisterRtsType
	Txd RegisterTxdType
	Cts RegisterCtsType
	Rxd RegisterRxdType
}

type _subRxd struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterMaxcntType
	Amount RegisterAmountType
}

type _subTxd struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterMaxcntType
	Amount RegisterAmountType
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

// RegisterTasksflushrxType Flush RX FIFO into RX buffer
type RegisterTasksflushrxType uint32

func (r *RegisterTasksflushrxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksflushrxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksflushrxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksflushrxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksflushrxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksflushrxFieldTasks_flushrxEnumType bool

const (
	// RegisterTasksflushrxFieldTasksflushrxEnumTrigger Trigger task
	RegisterTasksflushrxFieldTasksflushrxEnumTrigger RegisterTasksflushrxFieldTasks_flushrxEnumType = true

	RegisterTasksflushrxFieldTasksflushrxShift = 0
	RegisterTasksflushrxFieldTasksflushrxMask  = 0x1
)

// SetTasksflushrx Flush RX FIFO into RX buffer
func (r *RegisterTasksflushrxType) SetTasksflushrx(value RegisterTasksflushrxFieldTasks_flushrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksflushrxFieldTasksflushrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksflushrxFieldTasksflushrxMask)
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

// RegisterEventsrxdrdyType Data received in RXD (but potentially not yet transferred to Data RAM)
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

// GetEventsrxdrdy Data received in RXD (but potentially not yet transferred to Data RAM)
func (r *RegisterEventsrxdrdyType) GetEventsrxdrdy() RegisterEventsrxdrdyFieldEvents_rxdrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxdrdyFieldEventsrxdrdyMask) != 0
}

// SetEventsrxdrdy Data received in RXD (but potentially not yet transferred to Data RAM)
func (r *RegisterEventsrxdrdyType) SetEventsrxdrdy(value RegisterEventsrxdrdyFieldEvents_rxdrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxdrdyFieldEventsrxdrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxdrdyFieldEventsrxdrdyMask)
	}
}

// RegisterEventsendrxType Receive buffer is filled up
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

// GetEventsendrx Receive buffer is filled up
func (r *RegisterEventsendrxType) GetEventsendrx() RegisterEventsendrxFieldEvents_endrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendrxFieldEventsendrxMask) != 0
}

// SetEventsendrx Receive buffer is filled up
func (r *RegisterEventsendrxType) SetEventsendrx(value RegisterEventsendrxFieldEvents_endrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendrxFieldEventsendrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendrxFieldEventsendrxMask)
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

// RegisterEventsendtxType Last TX byte transmitted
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

// GetEventsendtx Last TX byte transmitted
func (r *RegisterEventsendtxType) GetEventsendtx() RegisterEventsendtxFieldEvents_endtxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendtxFieldEventsendtxMask) != 0
}

// SetEventsendtx Last TX byte transmitted
func (r *RegisterEventsendtxType) SetEventsendtx(value RegisterEventsendtxFieldEvents_endtxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendtxFieldEventsendtxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendtxFieldEventsendtxMask)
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

// RegisterEventsrxstartedType UART receiver has started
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

// GetEventsrxstarted UART receiver has started
func (r *RegisterEventsrxstartedType) GetEventsrxstarted() RegisterEventsrxstartedFieldEvents_rxstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxstartedFieldEventsrxstartedMask) != 0
}

// SetEventsrxstarted UART receiver has started
func (r *RegisterEventsrxstartedType) SetEventsrxstarted(value RegisterEventsrxstartedFieldEvents_rxstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxstartedFieldEventsrxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxstartedFieldEventsrxstartedMask)
	}
}

// RegisterEventstxstartedType UART transmitter has started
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

// GetEventstxstarted UART transmitter has started
func (r *RegisterEventstxstartedType) GetEventstxstarted() RegisterEventstxstartedFieldEvents_txstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstxstartedFieldEventstxstartedMask) != 0
}

// SetEventstxstarted UART transmitter has started
func (r *RegisterEventstxstartedType) SetEventstxstarted(value RegisterEventstxstartedFieldEvents_txstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstxstartedFieldEventstxstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstxstartedFieldEventstxstartedMask)
	}
}

// RegisterEventstxstoppedType Transmitter stopped
type RegisterEventstxstoppedType uint32

func (r *RegisterEventstxstoppedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstxstoppedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstxstoppedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstxstoppedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstxstoppedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstxstoppedFieldEvents_txstoppedEnumType bool

const (
	// RegisterEventstxstoppedFieldEventstxstoppedEnumNotgenerated Event not generated
	RegisterEventstxstoppedFieldEventstxstoppedEnumNotgenerated RegisterEventstxstoppedFieldEvents_txstoppedEnumType = false

	// RegisterEventstxstoppedFieldEventstxstoppedEnumGenerated Event generated
	RegisterEventstxstoppedFieldEventstxstoppedEnumGenerated RegisterEventstxstoppedFieldEvents_txstoppedEnumType = true

	RegisterEventstxstoppedFieldEventstxstoppedShift = 0
	RegisterEventstxstoppedFieldEventstxstoppedMask  = 0x1
)

// GetEventstxstopped Transmitter stopped
func (r *RegisterEventstxstoppedType) GetEventstxstopped() RegisterEventstxstoppedFieldEvents_txstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstxstoppedFieldEventstxstoppedMask) != 0
}

// SetEventstxstopped Transmitter stopped
func (r *RegisterEventstxstoppedType) SetEventstxstopped(value RegisterEventstxstoppedFieldEvents_txstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstxstoppedFieldEventstxstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstxstoppedFieldEventstxstoppedMask)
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

type RegisterShortsFieldEndrx_startrxEnumType bool

const (
	// RegisterShortsFieldEndrxstartrxEnumDisabled Disable shortcut
	RegisterShortsFieldEndrxstartrxEnumDisabled RegisterShortsFieldEndrx_startrxEnumType = false

	// RegisterShortsFieldEndrxstartrxEnumEnabled Enable shortcut
	RegisterShortsFieldEndrxstartrxEnumEnabled RegisterShortsFieldEndrx_startrxEnumType = true

	RegisterShortsFieldEndrxstartrxShift = 5
	RegisterShortsFieldEndrxstartrxMask  = 0x20
)

// GetEndrxstartrx Shortcut between event ENDRX and task STARTRX
func (r *RegisterShortsType) GetEndrxstartrx() RegisterShortsFieldEndrx_startrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEndrxstartrxMask) != 0
}

// SetEndrxstartrx Shortcut between event ENDRX and task STARTRX
func (r *RegisterShortsType) SetEndrxstartrx(value RegisterShortsFieldEndrx_startrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEndrxstartrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEndrxstartrxMask)
	}
}

type RegisterShortsFieldEndrx_stoprxEnumType bool

const (
	// RegisterShortsFieldEndrxstoprxEnumDisabled Disable shortcut
	RegisterShortsFieldEndrxstoprxEnumDisabled RegisterShortsFieldEndrx_stoprxEnumType = false

	// RegisterShortsFieldEndrxstoprxEnumEnabled Enable shortcut
	RegisterShortsFieldEndrxstoprxEnumEnabled RegisterShortsFieldEndrx_stoprxEnumType = true

	RegisterShortsFieldEndrxstoprxShift = 6
	RegisterShortsFieldEndrxstoprxMask  = 0x40
)

// GetEndrxstoprx Shortcut between event ENDRX and task STOPRX
func (r *RegisterShortsType) GetEndrxstoprx() RegisterShortsFieldEndrx_stoprxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEndrxstoprxMask) != 0
}

// SetEndrxstoprx Shortcut between event ENDRX and task STOPRX
func (r *RegisterShortsType) SetEndrxstoprx(value RegisterShortsFieldEndrx_stoprxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEndrxstoprxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEndrxstoprxMask)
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

type RegisterIntenFieldCtsEnumType bool

const (
	// RegisterIntenFieldCtsEnumDisabled Disable
	RegisterIntenFieldCtsEnumDisabled RegisterIntenFieldCtsEnumType = false

	// RegisterIntenFieldCtsEnumEnabled Enable
	RegisterIntenFieldCtsEnumEnabled RegisterIntenFieldCtsEnumType = true

	RegisterIntenFieldCtsShift = 0
	RegisterIntenFieldCtsMask  = 0x1
)

// GetCts Enable or disable interrupt for event CTS
func (r *RegisterIntenType) GetCts() RegisterIntenFieldCtsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCtsMask) != 0
}

// SetCts Enable or disable interrupt for event CTS
func (r *RegisterIntenType) SetCts(value RegisterIntenFieldCtsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCtsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCtsMask)
	}
}

type RegisterIntenFieldNctsEnumType bool

const (
	// RegisterIntenFieldNctsEnumDisabled Disable
	RegisterIntenFieldNctsEnumDisabled RegisterIntenFieldNctsEnumType = false

	// RegisterIntenFieldNctsEnumEnabled Enable
	RegisterIntenFieldNctsEnumEnabled RegisterIntenFieldNctsEnumType = true

	RegisterIntenFieldNctsShift = 1
	RegisterIntenFieldNctsMask  = 0x2
)

// GetNcts Enable or disable interrupt for event NCTS
func (r *RegisterIntenType) GetNcts() RegisterIntenFieldNctsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldNctsMask) != 0
}

// SetNcts Enable or disable interrupt for event NCTS
func (r *RegisterIntenType) SetNcts(value RegisterIntenFieldNctsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldNctsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldNctsMask)
	}
}

type RegisterIntenFieldRxdrdyEnumType bool

const (
	// RegisterIntenFieldRxdrdyEnumDisabled Disable
	RegisterIntenFieldRxdrdyEnumDisabled RegisterIntenFieldRxdrdyEnumType = false

	// RegisterIntenFieldRxdrdyEnumEnabled Enable
	RegisterIntenFieldRxdrdyEnumEnabled RegisterIntenFieldRxdrdyEnumType = true

	RegisterIntenFieldRxdrdyShift = 2
	RegisterIntenFieldRxdrdyMask  = 0x4
)

// GetRxdrdy Enable or disable interrupt for event RXDRDY
func (r *RegisterIntenType) GetRxdrdy() RegisterIntenFieldRxdrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRxdrdyMask) != 0
}

// SetRxdrdy Enable or disable interrupt for event RXDRDY
func (r *RegisterIntenType) SetRxdrdy(value RegisterIntenFieldRxdrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRxdrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRxdrdyMask)
	}
}

type RegisterIntenFieldEndrxEnumType bool

const (
	// RegisterIntenFieldEndrxEnumDisabled Disable
	RegisterIntenFieldEndrxEnumDisabled RegisterIntenFieldEndrxEnumType = false

	// RegisterIntenFieldEndrxEnumEnabled Enable
	RegisterIntenFieldEndrxEnumEnabled RegisterIntenFieldEndrxEnumType = true

	RegisterIntenFieldEndrxShift = 4
	RegisterIntenFieldEndrxMask  = 0x10
)

// GetEndrx Enable or disable interrupt for event ENDRX
func (r *RegisterIntenType) GetEndrx() RegisterIntenFieldEndrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndrxMask) != 0
}

// SetEndrx Enable or disable interrupt for event ENDRX
func (r *RegisterIntenType) SetEndrx(value RegisterIntenFieldEndrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndrxMask)
	}
}

type RegisterIntenFieldTxdrdyEnumType bool

const (
	// RegisterIntenFieldTxdrdyEnumDisabled Disable
	RegisterIntenFieldTxdrdyEnumDisabled RegisterIntenFieldTxdrdyEnumType = false

	// RegisterIntenFieldTxdrdyEnumEnabled Enable
	RegisterIntenFieldTxdrdyEnumEnabled RegisterIntenFieldTxdrdyEnumType = true

	RegisterIntenFieldTxdrdyShift = 7
	RegisterIntenFieldTxdrdyMask  = 0x80
)

// GetTxdrdy Enable or disable interrupt for event TXDRDY
func (r *RegisterIntenType) GetTxdrdy() RegisterIntenFieldTxdrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldTxdrdyMask) != 0
}

// SetTxdrdy Enable or disable interrupt for event TXDRDY
func (r *RegisterIntenType) SetTxdrdy(value RegisterIntenFieldTxdrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldTxdrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldTxdrdyMask)
	}
}

type RegisterIntenFieldEndtxEnumType bool

const (
	// RegisterIntenFieldEndtxEnumDisabled Disable
	RegisterIntenFieldEndtxEnumDisabled RegisterIntenFieldEndtxEnumType = false

	// RegisterIntenFieldEndtxEnumEnabled Enable
	RegisterIntenFieldEndtxEnumEnabled RegisterIntenFieldEndtxEnumType = true

	RegisterIntenFieldEndtxShift = 8
	RegisterIntenFieldEndtxMask  = 0x100
)

// GetEndtx Enable or disable interrupt for event ENDTX
func (r *RegisterIntenType) GetEndtx() RegisterIntenFieldEndtxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndtxMask) != 0
}

// SetEndtx Enable or disable interrupt for event ENDTX
func (r *RegisterIntenType) SetEndtx(value RegisterIntenFieldEndtxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndtxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndtxMask)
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

type RegisterIntenFieldRxtoEnumType bool

const (
	// RegisterIntenFieldRxtoEnumDisabled Disable
	RegisterIntenFieldRxtoEnumDisabled RegisterIntenFieldRxtoEnumType = false

	// RegisterIntenFieldRxtoEnumEnabled Enable
	RegisterIntenFieldRxtoEnumEnabled RegisterIntenFieldRxtoEnumType = true

	RegisterIntenFieldRxtoShift = 17
	RegisterIntenFieldRxtoMask  = 0x20000
)

// GetRxto Enable or disable interrupt for event RXTO
func (r *RegisterIntenType) GetRxto() RegisterIntenFieldRxtoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRxtoMask) != 0
}

// SetRxto Enable or disable interrupt for event RXTO
func (r *RegisterIntenType) SetRxto(value RegisterIntenFieldRxtoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRxtoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRxtoMask)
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

type RegisterIntenFieldTxstoppedEnumType bool

const (
	// RegisterIntenFieldTxstoppedEnumDisabled Disable
	RegisterIntenFieldTxstoppedEnumDisabled RegisterIntenFieldTxstoppedEnumType = false

	// RegisterIntenFieldTxstoppedEnumEnabled Enable
	RegisterIntenFieldTxstoppedEnumEnabled RegisterIntenFieldTxstoppedEnumType = true

	RegisterIntenFieldTxstoppedShift = 22
	RegisterIntenFieldTxstoppedMask  = 0x400000
)

// GetTxstopped Enable or disable interrupt for event TXSTOPPED
func (r *RegisterIntenType) GetTxstopped() RegisterIntenFieldTxstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldTxstoppedMask) != 0
}

// SetTxstopped Enable or disable interrupt for event TXSTOPPED
func (r *RegisterIntenType) SetTxstopped(value RegisterIntenFieldTxstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldTxstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldTxstoppedMask)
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

type RegisterIntensetFieldTxstoppedEnumType bool

const (
	// RegisterIntensetFieldTxstoppedEnumDisabled Read: Disabled
	RegisterIntensetFieldTxstoppedEnumDisabled RegisterIntensetFieldTxstoppedEnumType = false

	// RegisterIntensetFieldTxstoppedEnumEnabled Read: Enabled
	RegisterIntensetFieldTxstoppedEnumEnabled RegisterIntensetFieldTxstoppedEnumType = true

	// RegisterIntensetFieldTxstoppedEnumSet Enable
	RegisterIntensetFieldTxstoppedEnumSet RegisterIntensetFieldTxstoppedEnumType = true

	RegisterIntensetFieldTxstoppedShift = 22
	RegisterIntensetFieldTxstoppedMask  = 0x400000
)

// GetTxstopped Write '1' to enable interrupt for event TXSTOPPED
func (r *RegisterIntensetType) GetTxstopped() RegisterIntensetFieldTxstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTxstoppedMask) != 0
}

// SetTxstopped Write '1' to enable interrupt for event TXSTOPPED
func (r *RegisterIntensetType) SetTxstopped(value RegisterIntensetFieldTxstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTxstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTxstoppedMask)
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

type RegisterIntenclrFieldTxstoppedEnumType bool

const (
	// RegisterIntenclrFieldTxstoppedEnumDisabled Read: Disabled
	RegisterIntenclrFieldTxstoppedEnumDisabled RegisterIntenclrFieldTxstoppedEnumType = false

	// RegisterIntenclrFieldTxstoppedEnumEnabled Read: Enabled
	RegisterIntenclrFieldTxstoppedEnumEnabled RegisterIntenclrFieldTxstoppedEnumType = true

	// RegisterIntenclrFieldTxstoppedEnumClear Disable
	RegisterIntenclrFieldTxstoppedEnumClear RegisterIntenclrFieldTxstoppedEnumType = true

	RegisterIntenclrFieldTxstoppedShift = 22
	RegisterIntenclrFieldTxstoppedMask  = 0x400000
)

// GetTxstopped Write '1' to disable interrupt for event TXSTOPPED
func (r *RegisterIntenclrType) GetTxstopped() RegisterIntenclrFieldTxstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTxstoppedMask) != 0
}

// SetTxstopped Write '1' to disable interrupt for event TXSTOPPED
func (r *RegisterIntenclrType) SetTxstopped(value RegisterIntenclrFieldTxstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTxstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTxstoppedMask)
	}
}

// RegisterErrorsrcType Error source This register is read/write one to clear.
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
	// RegisterEnableFieldEnableEnumDisabled Disable UARTE
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable UARTE
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x8

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0xf
)

// GetEnable Enable or disable UARTE
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable UARTE
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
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

	// RegisterBaudrateFieldBaudrateEnumBaud14400 14400 baud (actual rate: 14401)
	RegisterBaudrateFieldBaudrateEnumBaud14400 RegisterBaudrateFieldBaudrateEnumType = 0x3af000

	// RegisterBaudrateFieldBaudrateEnumBaud19200 19200 baud (actual rate: 19208)
	RegisterBaudrateFieldBaudrateEnumBaud19200 RegisterBaudrateFieldBaudrateEnumType = 0x4ea000

	// RegisterBaudrateFieldBaudrateEnumBaud28800 28800 baud (actual rate: 28777)
	RegisterBaudrateFieldBaudrateEnumBaud28800 RegisterBaudrateFieldBaudrateEnumType = 0x75c000

	// RegisterBaudrateFieldBaudrateEnumBaud31250 31250 baud
	RegisterBaudrateFieldBaudrateEnumBaud31250 RegisterBaudrateFieldBaudrateEnumType = 0x800000

	// RegisterBaudrateFieldBaudrateEnumBaud38400 38400 baud (actual rate: 38369)
	RegisterBaudrateFieldBaudrateEnumBaud38400 RegisterBaudrateFieldBaudrateEnumType = 0x9d0000

	// RegisterBaudrateFieldBaudrateEnumBaud56000 56000 baud (actual rate: 55944)
	RegisterBaudrateFieldBaudrateEnumBaud56000 RegisterBaudrateFieldBaudrateEnumType = 0xe50000

	// RegisterBaudrateFieldBaudrateEnumBaud57600 57600 baud (actual rate: 57554)
	RegisterBaudrateFieldBaudrateEnumBaud57600 RegisterBaudrateFieldBaudrateEnumType = 0xeb0000

	// RegisterBaudrateFieldBaudrateEnumBaud76800 76800 baud (actual rate: 76923)
	RegisterBaudrateFieldBaudrateEnumBaud76800 RegisterBaudrateFieldBaudrateEnumType = 0x13a9000

	// RegisterBaudrateFieldBaudrateEnumBaud115200 115200 baud (actual rate: 115108)
	RegisterBaudrateFieldBaudrateEnumBaud115200 RegisterBaudrateFieldBaudrateEnumType = 0x1d60000

	// RegisterBaudrateFieldBaudrateEnumBaud230400 230400 baud (actual rate: 231884)
	RegisterBaudrateFieldBaudrateEnumBaud230400 RegisterBaudrateFieldBaudrateEnumType = 0x3b00000

	// RegisterBaudrateFieldBaudrateEnumBaud250000 250000 baud
	RegisterBaudrateFieldBaudrateEnumBaud250000 RegisterBaudrateFieldBaudrateEnumType = 0x4000000

	// RegisterBaudrateFieldBaudrateEnumBaud460800 460800 baud (actual rate: 457143)
	RegisterBaudrateFieldBaudrateEnumBaud460800 RegisterBaudrateFieldBaudrateEnumType = 0x7400000

	// RegisterBaudrateFieldBaudrateEnumBaud921600 921600 baud (actual rate: 941176)
	RegisterBaudrateFieldBaudrateEnumBaud921600 RegisterBaudrateFieldBaudrateEnumType = 0xf000000

	// RegisterBaudrateFieldBaudrateEnumBaud1m 1 megabaud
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

	// RegisterConfigFieldParityEnumIncluded Include even parity bit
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

// RegisterRtsType Pin select for RTS signal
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

// RegisterTxdType Pin select for TXD signal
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
	RegisterTxdFieldPinShift = 0
	RegisterTxdFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterTxdType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxdFieldPinMask) >> RegisterTxdFieldPinShift)
}

// SetPin Pin number
func (r *RegisterTxdType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxdFieldPinMask)|(uint32(value)<<RegisterTxdFieldPinShift))
}

const (
	RegisterTxdFieldPortShift = 5
	RegisterTxdFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterTxdType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxdFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterTxdType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxdFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxdFieldPortMask)
	}
}

type RegisterTxdFieldConnectEnumType bool

const (
	// RegisterTxdFieldConnectEnumDisconnected Disconnect
	RegisterTxdFieldConnectEnumDisconnected RegisterTxdFieldConnectEnumType = true

	// RegisterTxdFieldConnectEnumConnected Connect
	RegisterTxdFieldConnectEnumConnected RegisterTxdFieldConnectEnumType = false

	RegisterTxdFieldConnectShift = 31
	RegisterTxdFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterTxdType) GetConnect() RegisterTxdFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxdFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterTxdType) SetConnect(value RegisterTxdFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxdFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxdFieldConnectMask)
	}
}

// RegisterCtsType Pin select for CTS signal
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

// RegisterRxdType Pin select for RXD signal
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
	RegisterRxdFieldPinShift = 0
	RegisterRxdFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterRxdType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxdFieldPinMask) >> RegisterRxdFieldPinShift)
}

// SetPin Pin number
func (r *RegisterRxdType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxdFieldPinMask)|(uint32(value)<<RegisterRxdFieldPinShift))
}

const (
	RegisterRxdFieldPortShift = 5
	RegisterRxdFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterRxdType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterRxdType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdFieldPortMask)
	}
}

type RegisterRxdFieldConnectEnumType bool

const (
	// RegisterRxdFieldConnectEnumDisconnected Disconnect
	RegisterRxdFieldConnectEnumDisconnected RegisterRxdFieldConnectEnumType = true

	// RegisterRxdFieldConnectEnumConnected Connect
	RegisterRxdFieldConnectEnumConnected RegisterRxdFieldConnectEnumType = false

	RegisterRxdFieldConnectShift = 31
	RegisterRxdFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterRxdType) GetConnect() RegisterRxdFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterRxdType) SetConnect(value RegisterRxdFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdFieldConnectMask)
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
