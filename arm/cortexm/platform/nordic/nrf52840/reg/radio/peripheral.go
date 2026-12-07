//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package radio

import (
	"unsafe"
	"volatile"
)

var (
	Radio = (*_radio)(unsafe.Pointer(uintptr(0x40001000)))
)

type _radio struct {
	Taskstxen        RegisterTaskstxenType
	Tasksrxen        RegisterTasksrxenType
	Tasksstart       RegisterTasksstartType
	Tasksstop        RegisterTasksstopType
	Tasksdisable     RegisterTasksdisableType
	Tasksrssistart   RegisterTasksrssistartType
	Tasksrssistop    RegisterTasksrssistopType
	Tasksbcstart     RegisterTasksbcstartType
	Tasksbcstop      RegisterTasksbcstopType
	Tasksedstart     RegisterTasksedstartType
	Tasksedstop      RegisterTasksedstopType
	Tasksccastart    RegisterTasksccastartType
	Tasksccastop     RegisterTasksccastopType
	_                [204]byte
	Eventsready      RegisterEventsreadyType
	Eventsaddress    RegisterEventsaddressType
	Eventspayload    RegisterEventspayloadType
	Eventsend        RegisterEventsendType
	Eventsdisabled   RegisterEventsdisabledType
	Eventsdevmatch   RegisterEventsdevmatchType
	Eventsdevmiss    RegisterEventsdevmissType
	Eventsrssiend    RegisterEventsrssiendType
	_                [8]byte
	Eventsbcmatch    RegisterEventsbcmatchType
	_                [4]byte
	Eventscrcok      RegisterEventscrcokType
	Eventscrcerror   RegisterEventscrcerrorType
	Eventsframestart RegisterEventsframestartType
	Eventsedend      RegisterEventsedendType
	Eventsedstopped  RegisterEventsedstoppedType
	Eventsccaidle    RegisterEventsccaidleType
	Eventsccabusy    RegisterEventsccabusyType
	Eventsccastopped RegisterEventsccastoppedType
	Eventsrateboost  RegisterEventsrateboostType
	Eventstxready    RegisterEventstxreadyType
	Eventsrxready    RegisterEventsrxreadyType
	Eventsmhrmatch   RegisterEventsmhrmatchType
	_                [8]byte
	Eventssync       RegisterEventssyncType
	Eventsphyend     RegisterEventsphyendType
	_                [144]byte
	Shorts           RegisterShortsType
	_                [256]byte
	Intenset         RegisterIntensetType
	Intenclr         RegisterIntenclrType
	_                [244]byte
	Crcstatus        RegisterCrcstatusType
	_                [4]byte
	Rxmatch          RegisterRxmatchType
	Rxcrc            RegisterRxcrcType
	Dai              RegisterDaiType
	Pdustat          RegisterPdustatType
	_                [236]byte
	Packetptr        RegisterPacketptrType
	Frequency        RegisterFrequencyType
	Txpower          RegisterTxpowerType
	Mode             RegisterModeType
	Pcnf0            RegisterPcnf0Type
	Pcnf1            RegisterPcnf1Type
	Base0            RegisterBase0Type
	Base1            RegisterBase1Type
	Prefix0          RegisterPrefix0Type
	Prefix1          RegisterPrefix1Type
	Txaddress        RegisterTxaddressType
	Rxaddresses      RegisterRxaddressesType
	Crccnf           RegisterCrccnfType
	Crcpoly          RegisterCrcpolyType
	Crcinit          RegisterCrcinitType
	_                [4]byte
	Tifs             RegisterTifsType
	Rssisample       RegisterRssisampleType
	_                [4]byte
	State            RegisterStateType
	Datawhiteiv      RegisterDatawhiteivType
	_                [8]byte
	Bcc              RegisterBccType
	_                [156]byte
	Dab              [8]RegisterDabType
	Dap              [8]RegisterDapType
	Dacnf            RegisterDacnfType
	Mhrmatchconf     RegisterMhrmatchconfType
	Mhrmatchmas      RegisterMhrmatchmasType
	_                [4]byte
	Modecnf0         RegisterModecnf0Type
	_                [12]byte
	Sfd              RegisterSfdType
	Edcnt            RegisterEdcntType
	Edsample         RegisterEdsampleType
	Ccactrl          RegisterCcactrlType
	_                [2444]byte
	Power            RegisterPowerType
}

// RegisterTaskstxenType Enable RADIO in TX mode
type RegisterTaskstxenType uint32

func (r *RegisterTaskstxenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskstxenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskstxenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskstxenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskstxenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskstxenFieldTasks_txenEnumType bool

const (
	// RegisterTaskstxenFieldTaskstxenEnumTrigger Trigger task
	RegisterTaskstxenFieldTaskstxenEnumTrigger RegisterTaskstxenFieldTasks_txenEnumType = true

	RegisterTaskstxenFieldTaskstxenShift = 0
	RegisterTaskstxenFieldTaskstxenMask  = 0x1
)

// SetTaskstxen Enable RADIO in TX mode
func (r *RegisterTaskstxenType) SetTaskstxen(value RegisterTaskstxenFieldTasks_txenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskstxenFieldTaskstxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskstxenFieldTaskstxenMask)
	}
}

// RegisterTasksrxenType Enable RADIO in RX mode
type RegisterTasksrxenType uint32

func (r *RegisterTasksrxenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksrxenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksrxenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksrxenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksrxenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksrxenFieldTasks_rxenEnumType bool

const (
	// RegisterTasksrxenFieldTasksrxenEnumTrigger Trigger task
	RegisterTasksrxenFieldTasksrxenEnumTrigger RegisterTasksrxenFieldTasks_rxenEnumType = true

	RegisterTasksrxenFieldTasksrxenShift = 0
	RegisterTasksrxenFieldTasksrxenMask  = 0x1
)

// SetTasksrxen Enable RADIO in RX mode
func (r *RegisterTasksrxenType) SetTasksrxen(value RegisterTasksrxenFieldTasks_rxenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksrxenFieldTasksrxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksrxenFieldTasksrxenMask)
	}
}

// RegisterTasksstartType Start RADIO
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

// SetTasksstart Start RADIO
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Stop RADIO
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

// SetTasksstop Stop RADIO
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTasksdisableType Disable RADIO
type RegisterTasksdisableType uint32

func (r *RegisterTasksdisableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksdisableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksdisableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksdisableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksdisableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksdisableFieldTasks_disableEnumType bool

const (
	// RegisterTasksdisableFieldTasksdisableEnumTrigger Trigger task
	RegisterTasksdisableFieldTasksdisableEnumTrigger RegisterTasksdisableFieldTasks_disableEnumType = true

	RegisterTasksdisableFieldTasksdisableShift = 0
	RegisterTasksdisableFieldTasksdisableMask  = 0x1
)

// SetTasksdisable Disable RADIO
func (r *RegisterTasksdisableType) SetTasksdisable(value RegisterTasksdisableFieldTasks_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksdisableFieldTasksdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksdisableFieldTasksdisableMask)
	}
}

// RegisterTasksrssistartType Start the RSSI and take one single sample of the receive signal strength
type RegisterTasksrssistartType uint32

func (r *RegisterTasksrssistartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksrssistartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksrssistartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksrssistartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksrssistartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksrssistartFieldTasks_rssistartEnumType bool

const (
	// RegisterTasksrssistartFieldTasksrssistartEnumTrigger Trigger task
	RegisterTasksrssistartFieldTasksrssistartEnumTrigger RegisterTasksrssistartFieldTasks_rssistartEnumType = true

	RegisterTasksrssistartFieldTasksrssistartShift = 0
	RegisterTasksrssistartFieldTasksrssistartMask  = 0x1
)

// SetTasksrssistart Start the RSSI and take one single sample of the receive signal strength
func (r *RegisterTasksrssistartType) SetTasksrssistart(value RegisterTasksrssistartFieldTasks_rssistartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksrssistartFieldTasksrssistartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksrssistartFieldTasksrssistartMask)
	}
}

// RegisterTasksrssistopType Stop the RSSI measurement
type RegisterTasksrssistopType uint32

func (r *RegisterTasksrssistopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksrssistopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksrssistopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksrssistopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksrssistopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksrssistopFieldTasks_rssistopEnumType bool

const (
	// RegisterTasksrssistopFieldTasksrssistopEnumTrigger Trigger task
	RegisterTasksrssistopFieldTasksrssistopEnumTrigger RegisterTasksrssistopFieldTasks_rssistopEnumType = true

	RegisterTasksrssistopFieldTasksrssistopShift = 0
	RegisterTasksrssistopFieldTasksrssistopMask  = 0x1
)

// SetTasksrssistop Stop the RSSI measurement
func (r *RegisterTasksrssistopType) SetTasksrssistop(value RegisterTasksrssistopFieldTasks_rssistopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksrssistopFieldTasksrssistopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksrssistopFieldTasksrssistopMask)
	}
}

// RegisterTasksbcstartType Start the bit counter
type RegisterTasksbcstartType uint32

func (r *RegisterTasksbcstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksbcstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksbcstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksbcstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksbcstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksbcstartFieldTasks_bcstartEnumType bool

const (
	// RegisterTasksbcstartFieldTasksbcstartEnumTrigger Trigger task
	RegisterTasksbcstartFieldTasksbcstartEnumTrigger RegisterTasksbcstartFieldTasks_bcstartEnumType = true

	RegisterTasksbcstartFieldTasksbcstartShift = 0
	RegisterTasksbcstartFieldTasksbcstartMask  = 0x1
)

// SetTasksbcstart Start the bit counter
func (r *RegisterTasksbcstartType) SetTasksbcstart(value RegisterTasksbcstartFieldTasks_bcstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksbcstartFieldTasksbcstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksbcstartFieldTasksbcstartMask)
	}
}

// RegisterTasksbcstopType Stop the bit counter
type RegisterTasksbcstopType uint32

func (r *RegisterTasksbcstopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksbcstopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksbcstopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksbcstopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksbcstopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksbcstopFieldTasks_bcstopEnumType bool

const (
	// RegisterTasksbcstopFieldTasksbcstopEnumTrigger Trigger task
	RegisterTasksbcstopFieldTasksbcstopEnumTrigger RegisterTasksbcstopFieldTasks_bcstopEnumType = true

	RegisterTasksbcstopFieldTasksbcstopShift = 0
	RegisterTasksbcstopFieldTasksbcstopMask  = 0x1
)

// SetTasksbcstop Stop the bit counter
func (r *RegisterTasksbcstopType) SetTasksbcstop(value RegisterTasksbcstopFieldTasks_bcstopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksbcstopFieldTasksbcstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksbcstopFieldTasksbcstopMask)
	}
}

// RegisterTasksedstartType Start the energy detect measurement used in IEEE 802.15.4 mode
type RegisterTasksedstartType uint32

func (r *RegisterTasksedstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksedstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksedstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksedstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksedstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksedstartFieldTasks_edstartEnumType bool

const (
	// RegisterTasksedstartFieldTasksedstartEnumTrigger Trigger task
	RegisterTasksedstartFieldTasksedstartEnumTrigger RegisterTasksedstartFieldTasks_edstartEnumType = true

	RegisterTasksedstartFieldTasksedstartShift = 0
	RegisterTasksedstartFieldTasksedstartMask  = 0x1
)

// SetTasksedstart Start the energy detect measurement used in IEEE 802.15.4 mode
func (r *RegisterTasksedstartType) SetTasksedstart(value RegisterTasksedstartFieldTasks_edstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksedstartFieldTasksedstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksedstartFieldTasksedstartMask)
	}
}

// RegisterTasksedstopType Stop the energy detect measurement
type RegisterTasksedstopType uint32

func (r *RegisterTasksedstopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksedstopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksedstopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksedstopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksedstopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksedstopFieldTasks_edstopEnumType bool

const (
	// RegisterTasksedstopFieldTasksedstopEnumTrigger Trigger task
	RegisterTasksedstopFieldTasksedstopEnumTrigger RegisterTasksedstopFieldTasks_edstopEnumType = true

	RegisterTasksedstopFieldTasksedstopShift = 0
	RegisterTasksedstopFieldTasksedstopMask  = 0x1
)

// SetTasksedstop Stop the energy detect measurement
func (r *RegisterTasksedstopType) SetTasksedstop(value RegisterTasksedstopFieldTasks_edstopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksedstopFieldTasksedstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksedstopFieldTasksedstopMask)
	}
}

// RegisterTasksccastartType Start the clear channel assessment used in IEEE 802.15.4 mode
type RegisterTasksccastartType uint32

func (r *RegisterTasksccastartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksccastartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksccastartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksccastartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksccastartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksccastartFieldTasks_ccastartEnumType bool

const (
	// RegisterTasksccastartFieldTasksccastartEnumTrigger Trigger task
	RegisterTasksccastartFieldTasksccastartEnumTrigger RegisterTasksccastartFieldTasks_ccastartEnumType = true

	RegisterTasksccastartFieldTasksccastartShift = 0
	RegisterTasksccastartFieldTasksccastartMask  = 0x1
)

// SetTasksccastart Start the clear channel assessment used in IEEE 802.15.4 mode
func (r *RegisterTasksccastartType) SetTasksccastart(value RegisterTasksccastartFieldTasks_ccastartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksccastartFieldTasksccastartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksccastartFieldTasksccastartMask)
	}
}

// RegisterTasksccastopType Stop the clear channel assessment
type RegisterTasksccastopType uint32

func (r *RegisterTasksccastopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksccastopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksccastopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksccastopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksccastopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksccastopFieldTasks_ccastopEnumType bool

const (
	// RegisterTasksccastopFieldTasksccastopEnumTrigger Trigger task
	RegisterTasksccastopFieldTasksccastopEnumTrigger RegisterTasksccastopFieldTasks_ccastopEnumType = true

	RegisterTasksccastopFieldTasksccastopShift = 0
	RegisterTasksccastopFieldTasksccastopMask  = 0x1
)

// SetTasksccastop Stop the clear channel assessment
func (r *RegisterTasksccastopType) SetTasksccastop(value RegisterTasksccastopFieldTasks_ccastopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksccastopFieldTasksccastopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksccastopFieldTasksccastopMask)
	}
}

// RegisterEventsreadyType RADIO has ramped up and is ready to be started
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

// GetEventsready RADIO has ramped up and is ready to be started
func (r *RegisterEventsreadyType) GetEventsready() RegisterEventsreadyFieldEvents_readyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsreadyFieldEventsreadyMask) != 0
}

// SetEventsready RADIO has ramped up and is ready to be started
func (r *RegisterEventsreadyType) SetEventsready(value RegisterEventsreadyFieldEvents_readyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsreadyFieldEventsreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsreadyFieldEventsreadyMask)
	}
}

// RegisterEventsaddressType Address sent or received
type RegisterEventsaddressType uint32

func (r *RegisterEventsaddressType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsaddressType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsaddressType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsaddressType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsaddressType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsaddressFieldEvents_addressEnumType bool

const (
	// RegisterEventsaddressFieldEventsaddressEnumNotgenerated Event not generated
	RegisterEventsaddressFieldEventsaddressEnumNotgenerated RegisterEventsaddressFieldEvents_addressEnumType = false

	// RegisterEventsaddressFieldEventsaddressEnumGenerated Event generated
	RegisterEventsaddressFieldEventsaddressEnumGenerated RegisterEventsaddressFieldEvents_addressEnumType = true

	RegisterEventsaddressFieldEventsaddressShift = 0
	RegisterEventsaddressFieldEventsaddressMask  = 0x1
)

// GetEventsaddress Address sent or received
func (r *RegisterEventsaddressType) GetEventsaddress() RegisterEventsaddressFieldEvents_addressEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsaddressFieldEventsaddressMask) != 0
}

// SetEventsaddress Address sent or received
func (r *RegisterEventsaddressType) SetEventsaddress(value RegisterEventsaddressFieldEvents_addressEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsaddressFieldEventsaddressMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsaddressFieldEventsaddressMask)
	}
}

// RegisterEventspayloadType Packet payload sent or received
type RegisterEventspayloadType uint32

func (r *RegisterEventspayloadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventspayloadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventspayloadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventspayloadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventspayloadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventspayloadFieldEvents_payloadEnumType bool

const (
	// RegisterEventspayloadFieldEventspayloadEnumNotgenerated Event not generated
	RegisterEventspayloadFieldEventspayloadEnumNotgenerated RegisterEventspayloadFieldEvents_payloadEnumType = false

	// RegisterEventspayloadFieldEventspayloadEnumGenerated Event generated
	RegisterEventspayloadFieldEventspayloadEnumGenerated RegisterEventspayloadFieldEvents_payloadEnumType = true

	RegisterEventspayloadFieldEventspayloadShift = 0
	RegisterEventspayloadFieldEventspayloadMask  = 0x1
)

// GetEventspayload Packet payload sent or received
func (r *RegisterEventspayloadType) GetEventspayload() RegisterEventspayloadFieldEvents_payloadEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventspayloadFieldEventspayloadMask) != 0
}

// SetEventspayload Packet payload sent or received
func (r *RegisterEventspayloadType) SetEventspayload(value RegisterEventspayloadFieldEvents_payloadEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventspayloadFieldEventspayloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventspayloadFieldEventspayloadMask)
	}
}

// RegisterEventsendType Packet sent or received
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

// GetEventsend Packet sent or received
func (r *RegisterEventsendType) GetEventsend() RegisterEventsendFieldEvents_endEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendFieldEventsendMask) != 0
}

// SetEventsend Packet sent or received
func (r *RegisterEventsendType) SetEventsend(value RegisterEventsendFieldEvents_endEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendFieldEventsendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendFieldEventsendMask)
	}
}

// RegisterEventsdisabledType RADIO has been disabled
type RegisterEventsdisabledType uint32

func (r *RegisterEventsdisabledType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsdisabledType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsdisabledType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsdisabledType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsdisabledType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsdisabledFieldEvents_disabledEnumType bool

const (
	// RegisterEventsdisabledFieldEventsdisabledEnumNotgenerated Event not generated
	RegisterEventsdisabledFieldEventsdisabledEnumNotgenerated RegisterEventsdisabledFieldEvents_disabledEnumType = false

	// RegisterEventsdisabledFieldEventsdisabledEnumGenerated Event generated
	RegisterEventsdisabledFieldEventsdisabledEnumGenerated RegisterEventsdisabledFieldEvents_disabledEnumType = true

	RegisterEventsdisabledFieldEventsdisabledShift = 0
	RegisterEventsdisabledFieldEventsdisabledMask  = 0x1
)

// GetEventsdisabled RADIO has been disabled
func (r *RegisterEventsdisabledType) GetEventsdisabled() RegisterEventsdisabledFieldEvents_disabledEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsdisabledFieldEventsdisabledMask) != 0
}

// SetEventsdisabled RADIO has been disabled
func (r *RegisterEventsdisabledType) SetEventsdisabled(value RegisterEventsdisabledFieldEvents_disabledEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsdisabledFieldEventsdisabledMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsdisabledFieldEventsdisabledMask)
	}
}

// RegisterEventsdevmatchType A device address match occurred on the last received packet
type RegisterEventsdevmatchType uint32

func (r *RegisterEventsdevmatchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsdevmatchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsdevmatchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsdevmatchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsdevmatchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsdevmatchFieldEvents_devmatchEnumType bool

const (
	// RegisterEventsdevmatchFieldEventsdevmatchEnumNotgenerated Event not generated
	RegisterEventsdevmatchFieldEventsdevmatchEnumNotgenerated RegisterEventsdevmatchFieldEvents_devmatchEnumType = false

	// RegisterEventsdevmatchFieldEventsdevmatchEnumGenerated Event generated
	RegisterEventsdevmatchFieldEventsdevmatchEnumGenerated RegisterEventsdevmatchFieldEvents_devmatchEnumType = true

	RegisterEventsdevmatchFieldEventsdevmatchShift = 0
	RegisterEventsdevmatchFieldEventsdevmatchMask  = 0x1
)

// GetEventsdevmatch A device address match occurred on the last received packet
func (r *RegisterEventsdevmatchType) GetEventsdevmatch() RegisterEventsdevmatchFieldEvents_devmatchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsdevmatchFieldEventsdevmatchMask) != 0
}

// SetEventsdevmatch A device address match occurred on the last received packet
func (r *RegisterEventsdevmatchType) SetEventsdevmatch(value RegisterEventsdevmatchFieldEvents_devmatchEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsdevmatchFieldEventsdevmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsdevmatchFieldEventsdevmatchMask)
	}
}

// RegisterEventsdevmissType No device address match occurred on the last received packet
type RegisterEventsdevmissType uint32

func (r *RegisterEventsdevmissType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsdevmissType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsdevmissType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsdevmissType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsdevmissType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsdevmissFieldEvents_devmissEnumType bool

const (
	// RegisterEventsdevmissFieldEventsdevmissEnumNotgenerated Event not generated
	RegisterEventsdevmissFieldEventsdevmissEnumNotgenerated RegisterEventsdevmissFieldEvents_devmissEnumType = false

	// RegisterEventsdevmissFieldEventsdevmissEnumGenerated Event generated
	RegisterEventsdevmissFieldEventsdevmissEnumGenerated RegisterEventsdevmissFieldEvents_devmissEnumType = true

	RegisterEventsdevmissFieldEventsdevmissShift = 0
	RegisterEventsdevmissFieldEventsdevmissMask  = 0x1
)

// GetEventsdevmiss No device address match occurred on the last received packet
func (r *RegisterEventsdevmissType) GetEventsdevmiss() RegisterEventsdevmissFieldEvents_devmissEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsdevmissFieldEventsdevmissMask) != 0
}

// SetEventsdevmiss No device address match occurred on the last received packet
func (r *RegisterEventsdevmissType) SetEventsdevmiss(value RegisterEventsdevmissFieldEvents_devmissEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsdevmissFieldEventsdevmissMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsdevmissFieldEventsdevmissMask)
	}
}

// RegisterEventsrssiendType Sampling of receive signal strength complete
type RegisterEventsrssiendType uint32

func (r *RegisterEventsrssiendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrssiendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrssiendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrssiendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrssiendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrssiendFieldEvents_rssiendEnumType bool

const (
	// RegisterEventsrssiendFieldEventsrssiendEnumNotgenerated Event not generated
	RegisterEventsrssiendFieldEventsrssiendEnumNotgenerated RegisterEventsrssiendFieldEvents_rssiendEnumType = false

	// RegisterEventsrssiendFieldEventsrssiendEnumGenerated Event generated
	RegisterEventsrssiendFieldEventsrssiendEnumGenerated RegisterEventsrssiendFieldEvents_rssiendEnumType = true

	RegisterEventsrssiendFieldEventsrssiendShift = 0
	RegisterEventsrssiendFieldEventsrssiendMask  = 0x1
)

// GetEventsrssiend Sampling of receive signal strength complete
func (r *RegisterEventsrssiendType) GetEventsrssiend() RegisterEventsrssiendFieldEvents_rssiendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrssiendFieldEventsrssiendMask) != 0
}

// SetEventsrssiend Sampling of receive signal strength complete
func (r *RegisterEventsrssiendType) SetEventsrssiend(value RegisterEventsrssiendFieldEvents_rssiendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrssiendFieldEventsrssiendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrssiendFieldEventsrssiendMask)
	}
}

// RegisterEventsbcmatchType Bit counter reached bit count value
type RegisterEventsbcmatchType uint32

func (r *RegisterEventsbcmatchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsbcmatchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsbcmatchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsbcmatchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsbcmatchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsbcmatchFieldEvents_bcmatchEnumType bool

const (
	// RegisterEventsbcmatchFieldEventsbcmatchEnumNotgenerated Event not generated
	RegisterEventsbcmatchFieldEventsbcmatchEnumNotgenerated RegisterEventsbcmatchFieldEvents_bcmatchEnumType = false

	// RegisterEventsbcmatchFieldEventsbcmatchEnumGenerated Event generated
	RegisterEventsbcmatchFieldEventsbcmatchEnumGenerated RegisterEventsbcmatchFieldEvents_bcmatchEnumType = true

	RegisterEventsbcmatchFieldEventsbcmatchShift = 0
	RegisterEventsbcmatchFieldEventsbcmatchMask  = 0x1
)

// GetEventsbcmatch Bit counter reached bit count value
func (r *RegisterEventsbcmatchType) GetEventsbcmatch() RegisterEventsbcmatchFieldEvents_bcmatchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsbcmatchFieldEventsbcmatchMask) != 0
}

// SetEventsbcmatch Bit counter reached bit count value
func (r *RegisterEventsbcmatchType) SetEventsbcmatch(value RegisterEventsbcmatchFieldEvents_bcmatchEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsbcmatchFieldEventsbcmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsbcmatchFieldEventsbcmatchMask)
	}
}

// RegisterEventscrcokType Packet received with CRC ok
type RegisterEventscrcokType uint32

func (r *RegisterEventscrcokType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventscrcokType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventscrcokType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventscrcokType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventscrcokType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventscrcokFieldEvents_crcokEnumType bool

const (
	// RegisterEventscrcokFieldEventscrcokEnumNotgenerated Event not generated
	RegisterEventscrcokFieldEventscrcokEnumNotgenerated RegisterEventscrcokFieldEvents_crcokEnumType = false

	// RegisterEventscrcokFieldEventscrcokEnumGenerated Event generated
	RegisterEventscrcokFieldEventscrcokEnumGenerated RegisterEventscrcokFieldEvents_crcokEnumType = true

	RegisterEventscrcokFieldEventscrcokShift = 0
	RegisterEventscrcokFieldEventscrcokMask  = 0x1
)

// GetEventscrcok Packet received with CRC ok
func (r *RegisterEventscrcokType) GetEventscrcok() RegisterEventscrcokFieldEvents_crcokEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventscrcokFieldEventscrcokMask) != 0
}

// SetEventscrcok Packet received with CRC ok
func (r *RegisterEventscrcokType) SetEventscrcok(value RegisterEventscrcokFieldEvents_crcokEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventscrcokFieldEventscrcokMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventscrcokFieldEventscrcokMask)
	}
}

// RegisterEventscrcerrorType Packet received with CRC error
type RegisterEventscrcerrorType uint32

func (r *RegisterEventscrcerrorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventscrcerrorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventscrcerrorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventscrcerrorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventscrcerrorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventscrcerrorFieldEvents_crcerrorEnumType bool

const (
	// RegisterEventscrcerrorFieldEventscrcerrorEnumNotgenerated Event not generated
	RegisterEventscrcerrorFieldEventscrcerrorEnumNotgenerated RegisterEventscrcerrorFieldEvents_crcerrorEnumType = false

	// RegisterEventscrcerrorFieldEventscrcerrorEnumGenerated Event generated
	RegisterEventscrcerrorFieldEventscrcerrorEnumGenerated RegisterEventscrcerrorFieldEvents_crcerrorEnumType = true

	RegisterEventscrcerrorFieldEventscrcerrorShift = 0
	RegisterEventscrcerrorFieldEventscrcerrorMask  = 0x1
)

// GetEventscrcerror Packet received with CRC error
func (r *RegisterEventscrcerrorType) GetEventscrcerror() RegisterEventscrcerrorFieldEvents_crcerrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventscrcerrorFieldEventscrcerrorMask) != 0
}

// SetEventscrcerror Packet received with CRC error
func (r *RegisterEventscrcerrorType) SetEventscrcerror(value RegisterEventscrcerrorFieldEvents_crcerrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventscrcerrorFieldEventscrcerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventscrcerrorFieldEventscrcerrorMask)
	}
}

// RegisterEventsframestartType IEEE 802.15.4 length field received
type RegisterEventsframestartType uint32

func (r *RegisterEventsframestartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsframestartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsframestartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsframestartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsframestartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsframestartFieldEvents_framestartEnumType bool

const (
	// RegisterEventsframestartFieldEventsframestartEnumNotgenerated Event not generated
	RegisterEventsframestartFieldEventsframestartEnumNotgenerated RegisterEventsframestartFieldEvents_framestartEnumType = false

	// RegisterEventsframestartFieldEventsframestartEnumGenerated Event generated
	RegisterEventsframestartFieldEventsframestartEnumGenerated RegisterEventsframestartFieldEvents_framestartEnumType = true

	RegisterEventsframestartFieldEventsframestartShift = 0
	RegisterEventsframestartFieldEventsframestartMask  = 0x1
)

// GetEventsframestart IEEE 802.15.4 length field received
func (r *RegisterEventsframestartType) GetEventsframestart() RegisterEventsframestartFieldEvents_framestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsframestartFieldEventsframestartMask) != 0
}

// SetEventsframestart IEEE 802.15.4 length field received
func (r *RegisterEventsframestartType) SetEventsframestart(value RegisterEventsframestartFieldEvents_framestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsframestartFieldEventsframestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsframestartFieldEventsframestartMask)
	}
}

// RegisterEventsedendType Sampling of energy detection complete. A new ED sample is ready for readout from the RADIO.EDSAMPLE register.
type RegisterEventsedendType uint32

func (r *RegisterEventsedendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsedendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsedendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsedendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsedendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsedendFieldEvents_edendEnumType bool

const (
	// RegisterEventsedendFieldEventsedendEnumNotgenerated Event not generated
	RegisterEventsedendFieldEventsedendEnumNotgenerated RegisterEventsedendFieldEvents_edendEnumType = false

	// RegisterEventsedendFieldEventsedendEnumGenerated Event generated
	RegisterEventsedendFieldEventsedendEnumGenerated RegisterEventsedendFieldEvents_edendEnumType = true

	RegisterEventsedendFieldEventsedendShift = 0
	RegisterEventsedendFieldEventsedendMask  = 0x1
)

// GetEventsedend Sampling of energy detection complete. A new ED sample is ready for readout from the RADIO.EDSAMPLE register.
func (r *RegisterEventsedendType) GetEventsedend() RegisterEventsedendFieldEvents_edendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsedendFieldEventsedendMask) != 0
}

// SetEventsedend Sampling of energy detection complete. A new ED sample is ready for readout from the RADIO.EDSAMPLE register.
func (r *RegisterEventsedendType) SetEventsedend(value RegisterEventsedendFieldEvents_edendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsedendFieldEventsedendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsedendFieldEventsedendMask)
	}
}

// RegisterEventsedstoppedType The sampling of energy detection has stopped
type RegisterEventsedstoppedType uint32

func (r *RegisterEventsedstoppedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsedstoppedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsedstoppedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsedstoppedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsedstoppedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsedstoppedFieldEvents_edstoppedEnumType bool

const (
	// RegisterEventsedstoppedFieldEventsedstoppedEnumNotgenerated Event not generated
	RegisterEventsedstoppedFieldEventsedstoppedEnumNotgenerated RegisterEventsedstoppedFieldEvents_edstoppedEnumType = false

	// RegisterEventsedstoppedFieldEventsedstoppedEnumGenerated Event generated
	RegisterEventsedstoppedFieldEventsedstoppedEnumGenerated RegisterEventsedstoppedFieldEvents_edstoppedEnumType = true

	RegisterEventsedstoppedFieldEventsedstoppedShift = 0
	RegisterEventsedstoppedFieldEventsedstoppedMask  = 0x1
)

// GetEventsedstopped The sampling of energy detection has stopped
func (r *RegisterEventsedstoppedType) GetEventsedstopped() RegisterEventsedstoppedFieldEvents_edstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsedstoppedFieldEventsedstoppedMask) != 0
}

// SetEventsedstopped The sampling of energy detection has stopped
func (r *RegisterEventsedstoppedType) SetEventsedstopped(value RegisterEventsedstoppedFieldEvents_edstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsedstoppedFieldEventsedstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsedstoppedFieldEventsedstoppedMask)
	}
}

// RegisterEventsccaidleType Wireless medium in idle - clear to send
type RegisterEventsccaidleType uint32

func (r *RegisterEventsccaidleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsccaidleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsccaidleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsccaidleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsccaidleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsccaidleFieldEvents_ccaidleEnumType bool

const (
	// RegisterEventsccaidleFieldEventsccaidleEnumNotgenerated Event not generated
	RegisterEventsccaidleFieldEventsccaidleEnumNotgenerated RegisterEventsccaidleFieldEvents_ccaidleEnumType = false

	// RegisterEventsccaidleFieldEventsccaidleEnumGenerated Event generated
	RegisterEventsccaidleFieldEventsccaidleEnumGenerated RegisterEventsccaidleFieldEvents_ccaidleEnumType = true

	RegisterEventsccaidleFieldEventsccaidleShift = 0
	RegisterEventsccaidleFieldEventsccaidleMask  = 0x1
)

// GetEventsccaidle Wireless medium in idle - clear to send
func (r *RegisterEventsccaidleType) GetEventsccaidle() RegisterEventsccaidleFieldEvents_ccaidleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsccaidleFieldEventsccaidleMask) != 0
}

// SetEventsccaidle Wireless medium in idle - clear to send
func (r *RegisterEventsccaidleType) SetEventsccaidle(value RegisterEventsccaidleFieldEvents_ccaidleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsccaidleFieldEventsccaidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsccaidleFieldEventsccaidleMask)
	}
}

// RegisterEventsccabusyType Wireless medium busy - do not send
type RegisterEventsccabusyType uint32

func (r *RegisterEventsccabusyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsccabusyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsccabusyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsccabusyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsccabusyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsccabusyFieldEvents_ccabusyEnumType bool

const (
	// RegisterEventsccabusyFieldEventsccabusyEnumNotgenerated Event not generated
	RegisterEventsccabusyFieldEventsccabusyEnumNotgenerated RegisterEventsccabusyFieldEvents_ccabusyEnumType = false

	// RegisterEventsccabusyFieldEventsccabusyEnumGenerated Event generated
	RegisterEventsccabusyFieldEventsccabusyEnumGenerated RegisterEventsccabusyFieldEvents_ccabusyEnumType = true

	RegisterEventsccabusyFieldEventsccabusyShift = 0
	RegisterEventsccabusyFieldEventsccabusyMask  = 0x1
)

// GetEventsccabusy Wireless medium busy - do not send
func (r *RegisterEventsccabusyType) GetEventsccabusy() RegisterEventsccabusyFieldEvents_ccabusyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsccabusyFieldEventsccabusyMask) != 0
}

// SetEventsccabusy Wireless medium busy - do not send
func (r *RegisterEventsccabusyType) SetEventsccabusy(value RegisterEventsccabusyFieldEvents_ccabusyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsccabusyFieldEventsccabusyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsccabusyFieldEventsccabusyMask)
	}
}

// RegisterEventsccastoppedType The CCA has stopped
type RegisterEventsccastoppedType uint32

func (r *RegisterEventsccastoppedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsccastoppedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsccastoppedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsccastoppedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsccastoppedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsccastoppedFieldEvents_ccastoppedEnumType bool

const (
	// RegisterEventsccastoppedFieldEventsccastoppedEnumNotgenerated Event not generated
	RegisterEventsccastoppedFieldEventsccastoppedEnumNotgenerated RegisterEventsccastoppedFieldEvents_ccastoppedEnumType = false

	// RegisterEventsccastoppedFieldEventsccastoppedEnumGenerated Event generated
	RegisterEventsccastoppedFieldEventsccastoppedEnumGenerated RegisterEventsccastoppedFieldEvents_ccastoppedEnumType = true

	RegisterEventsccastoppedFieldEventsccastoppedShift = 0
	RegisterEventsccastoppedFieldEventsccastoppedMask  = 0x1
)

// GetEventsccastopped The CCA has stopped
func (r *RegisterEventsccastoppedType) GetEventsccastopped() RegisterEventsccastoppedFieldEvents_ccastoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsccastoppedFieldEventsccastoppedMask) != 0
}

// SetEventsccastopped The CCA has stopped
func (r *RegisterEventsccastoppedType) SetEventsccastopped(value RegisterEventsccastoppedFieldEvents_ccastoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsccastoppedFieldEventsccastoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsccastoppedFieldEventsccastoppedMask)
	}
}

// RegisterEventsrateboostType Ble_LR CI field received, receive mode is changed from Ble_LR125Kbit to Ble_LR500Kbit.
type RegisterEventsrateboostType uint32

func (r *RegisterEventsrateboostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrateboostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrateboostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrateboostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrateboostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrateboostFieldEvents_rateboostEnumType bool

const (
	// RegisterEventsrateboostFieldEventsrateboostEnumNotgenerated Event not generated
	RegisterEventsrateboostFieldEventsrateboostEnumNotgenerated RegisterEventsrateboostFieldEvents_rateboostEnumType = false

	// RegisterEventsrateboostFieldEventsrateboostEnumGenerated Event generated
	RegisterEventsrateboostFieldEventsrateboostEnumGenerated RegisterEventsrateboostFieldEvents_rateboostEnumType = true

	RegisterEventsrateboostFieldEventsrateboostShift = 0
	RegisterEventsrateboostFieldEventsrateboostMask  = 0x1
)

// GetEventsrateboost Ble_LR CI field received, receive mode is changed from Ble_LR125Kbit to Ble_LR500Kbit.
func (r *RegisterEventsrateboostType) GetEventsrateboost() RegisterEventsrateboostFieldEvents_rateboostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrateboostFieldEventsrateboostMask) != 0
}

// SetEventsrateboost Ble_LR CI field received, receive mode is changed from Ble_LR125Kbit to Ble_LR500Kbit.
func (r *RegisterEventsrateboostType) SetEventsrateboost(value RegisterEventsrateboostFieldEvents_rateboostEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrateboostFieldEventsrateboostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrateboostFieldEventsrateboostMask)
	}
}

// RegisterEventstxreadyType RADIO has ramped up and is ready to be started TX path
type RegisterEventstxreadyType uint32

func (r *RegisterEventstxreadyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstxreadyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstxreadyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstxreadyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstxreadyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstxreadyFieldEvents_txreadyEnumType bool

const (
	// RegisterEventstxreadyFieldEventstxreadyEnumNotgenerated Event not generated
	RegisterEventstxreadyFieldEventstxreadyEnumNotgenerated RegisterEventstxreadyFieldEvents_txreadyEnumType = false

	// RegisterEventstxreadyFieldEventstxreadyEnumGenerated Event generated
	RegisterEventstxreadyFieldEventstxreadyEnumGenerated RegisterEventstxreadyFieldEvents_txreadyEnumType = true

	RegisterEventstxreadyFieldEventstxreadyShift = 0
	RegisterEventstxreadyFieldEventstxreadyMask  = 0x1
)

// GetEventstxready RADIO has ramped up and is ready to be started TX path
func (r *RegisterEventstxreadyType) GetEventstxready() RegisterEventstxreadyFieldEvents_txreadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstxreadyFieldEventstxreadyMask) != 0
}

// SetEventstxready RADIO has ramped up and is ready to be started TX path
func (r *RegisterEventstxreadyType) SetEventstxready(value RegisterEventstxreadyFieldEvents_txreadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstxreadyFieldEventstxreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstxreadyFieldEventstxreadyMask)
	}
}

// RegisterEventsrxreadyType RADIO has ramped up and is ready to be started RX path
type RegisterEventsrxreadyType uint32

func (r *RegisterEventsrxreadyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrxreadyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrxreadyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrxreadyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrxreadyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrxreadyFieldEvents_rxreadyEnumType bool

const (
	// RegisterEventsrxreadyFieldEventsrxreadyEnumNotgenerated Event not generated
	RegisterEventsrxreadyFieldEventsrxreadyEnumNotgenerated RegisterEventsrxreadyFieldEvents_rxreadyEnumType = false

	// RegisterEventsrxreadyFieldEventsrxreadyEnumGenerated Event generated
	RegisterEventsrxreadyFieldEventsrxreadyEnumGenerated RegisterEventsrxreadyFieldEvents_rxreadyEnumType = true

	RegisterEventsrxreadyFieldEventsrxreadyShift = 0
	RegisterEventsrxreadyFieldEventsrxreadyMask  = 0x1
)

// GetEventsrxready RADIO has ramped up and is ready to be started RX path
func (r *RegisterEventsrxreadyType) GetEventsrxready() RegisterEventsrxreadyFieldEvents_rxreadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxreadyFieldEventsrxreadyMask) != 0
}

// SetEventsrxready RADIO has ramped up and is ready to be started RX path
func (r *RegisterEventsrxreadyType) SetEventsrxready(value RegisterEventsrxreadyFieldEvents_rxreadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxreadyFieldEventsrxreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxreadyFieldEventsrxreadyMask)
	}
}

// RegisterEventsmhrmatchType MAC header match found
type RegisterEventsmhrmatchType uint32

func (r *RegisterEventsmhrmatchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsmhrmatchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsmhrmatchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsmhrmatchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsmhrmatchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsmhrmatchFieldEvents_mhrmatchEnumType bool

const (
	// RegisterEventsmhrmatchFieldEventsmhrmatchEnumNotgenerated Event not generated
	RegisterEventsmhrmatchFieldEventsmhrmatchEnumNotgenerated RegisterEventsmhrmatchFieldEvents_mhrmatchEnumType = false

	// RegisterEventsmhrmatchFieldEventsmhrmatchEnumGenerated Event generated
	RegisterEventsmhrmatchFieldEventsmhrmatchEnumGenerated RegisterEventsmhrmatchFieldEvents_mhrmatchEnumType = true

	RegisterEventsmhrmatchFieldEventsmhrmatchShift = 0
	RegisterEventsmhrmatchFieldEventsmhrmatchMask  = 0x1
)

// GetEventsmhrmatch MAC header match found
func (r *RegisterEventsmhrmatchType) GetEventsmhrmatch() RegisterEventsmhrmatchFieldEvents_mhrmatchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsmhrmatchFieldEventsmhrmatchMask) != 0
}

// SetEventsmhrmatch MAC header match found
func (r *RegisterEventsmhrmatchType) SetEventsmhrmatch(value RegisterEventsmhrmatchFieldEvents_mhrmatchEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsmhrmatchFieldEventsmhrmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsmhrmatchFieldEventsmhrmatchMask)
	}
}

// RegisterEventssyncType Preamble indicator.
type RegisterEventssyncType uint32

func (r *RegisterEventssyncType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventssyncType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventssyncType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventssyncType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventssyncType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventssyncFieldEvents_syncEnumType bool

const (
	// RegisterEventssyncFieldEventssyncEnumNotgenerated Event not generated
	RegisterEventssyncFieldEventssyncEnumNotgenerated RegisterEventssyncFieldEvents_syncEnumType = false

	// RegisterEventssyncFieldEventssyncEnumGenerated Event generated
	RegisterEventssyncFieldEventssyncEnumGenerated RegisterEventssyncFieldEvents_syncEnumType = true

	RegisterEventssyncFieldEventssyncShift = 0
	RegisterEventssyncFieldEventssyncMask  = 0x1
)

// GetEventssync Preamble indicator.
func (r *RegisterEventssyncType) GetEventssync() RegisterEventssyncFieldEvents_syncEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventssyncFieldEventssyncMask) != 0
}

// SetEventssync Preamble indicator.
func (r *RegisterEventssyncType) SetEventssync(value RegisterEventssyncFieldEvents_syncEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventssyncFieldEventssyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventssyncFieldEventssyncMask)
	}
}

// RegisterEventsphyendType Generated in Ble_LR125Kbit, Ble_LR500Kbit and Ieee802154_250Kbit modes when last bit is sent on air.
type RegisterEventsphyendType uint32

func (r *RegisterEventsphyendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsphyendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsphyendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsphyendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsphyendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsphyendFieldEvents_phyendEnumType bool

const (
	// RegisterEventsphyendFieldEventsphyendEnumNotgenerated Event not generated
	RegisterEventsphyendFieldEventsphyendEnumNotgenerated RegisterEventsphyendFieldEvents_phyendEnumType = false

	// RegisterEventsphyendFieldEventsphyendEnumGenerated Event generated
	RegisterEventsphyendFieldEventsphyendEnumGenerated RegisterEventsphyendFieldEvents_phyendEnumType = true

	RegisterEventsphyendFieldEventsphyendShift = 0
	RegisterEventsphyendFieldEventsphyendMask  = 0x1
)

// GetEventsphyend Generated in Ble_LR125Kbit, Ble_LR500Kbit and Ieee802154_250Kbit modes when last bit is sent on air.
func (r *RegisterEventsphyendType) GetEventsphyend() RegisterEventsphyendFieldEvents_phyendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsphyendFieldEventsphyendMask) != 0
}

// SetEventsphyend Generated in Ble_LR125Kbit, Ble_LR500Kbit and Ieee802154_250Kbit modes when last bit is sent on air.
func (r *RegisterEventsphyendType) SetEventsphyend(value RegisterEventsphyendFieldEvents_phyendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsphyendFieldEventsphyendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsphyendFieldEventsphyendMask)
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

type RegisterShortsFieldReady_startEnumType bool

const (
	// RegisterShortsFieldReadystartEnumDisabled Disable shortcut
	RegisterShortsFieldReadystartEnumDisabled RegisterShortsFieldReady_startEnumType = false

	// RegisterShortsFieldReadystartEnumEnabled Enable shortcut
	RegisterShortsFieldReadystartEnumEnabled RegisterShortsFieldReady_startEnumType = true

	RegisterShortsFieldReadystartShift = 0
	RegisterShortsFieldReadystartMask  = 0x1
)

// GetReadystart Shortcut between event READY and task START
func (r *RegisterShortsType) GetReadystart() RegisterShortsFieldReady_startEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldReadystartMask) != 0
}

// SetReadystart Shortcut between event READY and task START
func (r *RegisterShortsType) SetReadystart(value RegisterShortsFieldReady_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldReadystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldReadystartMask)
	}
}

type RegisterShortsFieldEnd_disableEnumType bool

const (
	// RegisterShortsFieldEnddisableEnumDisabled Disable shortcut
	RegisterShortsFieldEnddisableEnumDisabled RegisterShortsFieldEnd_disableEnumType = false

	// RegisterShortsFieldEnddisableEnumEnabled Enable shortcut
	RegisterShortsFieldEnddisableEnumEnabled RegisterShortsFieldEnd_disableEnumType = true

	RegisterShortsFieldEnddisableShift = 1
	RegisterShortsFieldEnddisableMask  = 0x2
)

// GetEnddisable Shortcut between event END and task DISABLE
func (r *RegisterShortsType) GetEnddisable() RegisterShortsFieldEnd_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEnddisableMask) != 0
}

// SetEnddisable Shortcut between event END and task DISABLE
func (r *RegisterShortsType) SetEnddisable(value RegisterShortsFieldEnd_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEnddisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEnddisableMask)
	}
}

type RegisterShortsFieldDisabled_txenEnumType bool

const (
	// RegisterShortsFieldDisabledtxenEnumDisabled Disable shortcut
	RegisterShortsFieldDisabledtxenEnumDisabled RegisterShortsFieldDisabled_txenEnumType = false

	// RegisterShortsFieldDisabledtxenEnumEnabled Enable shortcut
	RegisterShortsFieldDisabledtxenEnumEnabled RegisterShortsFieldDisabled_txenEnumType = true

	RegisterShortsFieldDisabledtxenShift = 2
	RegisterShortsFieldDisabledtxenMask  = 0x4
)

// GetDisabledtxen Shortcut between event DISABLED and task TXEN
func (r *RegisterShortsType) GetDisabledtxen() RegisterShortsFieldDisabled_txenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldDisabledtxenMask) != 0
}

// SetDisabledtxen Shortcut between event DISABLED and task TXEN
func (r *RegisterShortsType) SetDisabledtxen(value RegisterShortsFieldDisabled_txenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldDisabledtxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldDisabledtxenMask)
	}
}

type RegisterShortsFieldDisabled_rxenEnumType bool

const (
	// RegisterShortsFieldDisabledrxenEnumDisabled Disable shortcut
	RegisterShortsFieldDisabledrxenEnumDisabled RegisterShortsFieldDisabled_rxenEnumType = false

	// RegisterShortsFieldDisabledrxenEnumEnabled Enable shortcut
	RegisterShortsFieldDisabledrxenEnumEnabled RegisterShortsFieldDisabled_rxenEnumType = true

	RegisterShortsFieldDisabledrxenShift = 3
	RegisterShortsFieldDisabledrxenMask  = 0x8
)

// GetDisabledrxen Shortcut between event DISABLED and task RXEN
func (r *RegisterShortsType) GetDisabledrxen() RegisterShortsFieldDisabled_rxenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldDisabledrxenMask) != 0
}

// SetDisabledrxen Shortcut between event DISABLED and task RXEN
func (r *RegisterShortsType) SetDisabledrxen(value RegisterShortsFieldDisabled_rxenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldDisabledrxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldDisabledrxenMask)
	}
}

type RegisterShortsFieldAddress_rssistartEnumType bool

const (
	// RegisterShortsFieldAddressrssistartEnumDisabled Disable shortcut
	RegisterShortsFieldAddressrssistartEnumDisabled RegisterShortsFieldAddress_rssistartEnumType = false

	// RegisterShortsFieldAddressrssistartEnumEnabled Enable shortcut
	RegisterShortsFieldAddressrssistartEnumEnabled RegisterShortsFieldAddress_rssistartEnumType = true

	RegisterShortsFieldAddressrssistartShift = 4
	RegisterShortsFieldAddressrssistartMask  = 0x10
)

// GetAddressrssistart Shortcut between event ADDRESS and task RSSISTART
func (r *RegisterShortsType) GetAddressrssistart() RegisterShortsFieldAddress_rssistartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldAddressrssistartMask) != 0
}

// SetAddressrssistart Shortcut between event ADDRESS and task RSSISTART
func (r *RegisterShortsType) SetAddressrssistart(value RegisterShortsFieldAddress_rssistartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldAddressrssistartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldAddressrssistartMask)
	}
}

type RegisterShortsFieldEnd_startEnumType bool

const (
	// RegisterShortsFieldEndstartEnumDisabled Disable shortcut
	RegisterShortsFieldEndstartEnumDisabled RegisterShortsFieldEnd_startEnumType = false

	// RegisterShortsFieldEndstartEnumEnabled Enable shortcut
	RegisterShortsFieldEndstartEnumEnabled RegisterShortsFieldEnd_startEnumType = true

	RegisterShortsFieldEndstartShift = 5
	RegisterShortsFieldEndstartMask  = 0x20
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

type RegisterShortsFieldAddress_bcstartEnumType bool

const (
	// RegisterShortsFieldAddressbcstartEnumDisabled Disable shortcut
	RegisterShortsFieldAddressbcstartEnumDisabled RegisterShortsFieldAddress_bcstartEnumType = false

	// RegisterShortsFieldAddressbcstartEnumEnabled Enable shortcut
	RegisterShortsFieldAddressbcstartEnumEnabled RegisterShortsFieldAddress_bcstartEnumType = true

	RegisterShortsFieldAddressbcstartShift = 6
	RegisterShortsFieldAddressbcstartMask  = 0x40
)

// GetAddressbcstart Shortcut between event ADDRESS and task BCSTART
func (r *RegisterShortsType) GetAddressbcstart() RegisterShortsFieldAddress_bcstartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldAddressbcstartMask) != 0
}

// SetAddressbcstart Shortcut between event ADDRESS and task BCSTART
func (r *RegisterShortsType) SetAddressbcstart(value RegisterShortsFieldAddress_bcstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldAddressbcstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldAddressbcstartMask)
	}
}

type RegisterShortsFieldDisabled_rssistopEnumType bool

const (
	// RegisterShortsFieldDisabledrssistopEnumDisabled Disable shortcut
	RegisterShortsFieldDisabledrssistopEnumDisabled RegisterShortsFieldDisabled_rssistopEnumType = false

	// RegisterShortsFieldDisabledrssistopEnumEnabled Enable shortcut
	RegisterShortsFieldDisabledrssistopEnumEnabled RegisterShortsFieldDisabled_rssistopEnumType = true

	RegisterShortsFieldDisabledrssistopShift = 8
	RegisterShortsFieldDisabledrssistopMask  = 0x100
)

// GetDisabledrssistop Shortcut between event DISABLED and task RSSISTOP
func (r *RegisterShortsType) GetDisabledrssistop() RegisterShortsFieldDisabled_rssistopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldDisabledrssistopMask) != 0
}

// SetDisabledrssistop Shortcut between event DISABLED and task RSSISTOP
func (r *RegisterShortsType) SetDisabledrssistop(value RegisterShortsFieldDisabled_rssistopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldDisabledrssistopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldDisabledrssistopMask)
	}
}

type RegisterShortsFieldRxready_ccastartEnumType bool

const (
	// RegisterShortsFieldRxreadyccastartEnumDisabled Disable shortcut
	RegisterShortsFieldRxreadyccastartEnumDisabled RegisterShortsFieldRxready_ccastartEnumType = false

	// RegisterShortsFieldRxreadyccastartEnumEnabled Enable shortcut
	RegisterShortsFieldRxreadyccastartEnumEnabled RegisterShortsFieldRxready_ccastartEnumType = true

	RegisterShortsFieldRxreadyccastartShift = 11
	RegisterShortsFieldRxreadyccastartMask  = 0x800
)

// GetRxreadyccastart Shortcut between event RXREADY and task CCASTART
func (r *RegisterShortsType) GetRxreadyccastart() RegisterShortsFieldRxready_ccastartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldRxreadyccastartMask) != 0
}

// SetRxreadyccastart Shortcut between event RXREADY and task CCASTART
func (r *RegisterShortsType) SetRxreadyccastart(value RegisterShortsFieldRxready_ccastartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldRxreadyccastartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldRxreadyccastartMask)
	}
}

type RegisterShortsFieldCcaidle_txenEnumType bool

const (
	// RegisterShortsFieldCcaidletxenEnumDisabled Disable shortcut
	RegisterShortsFieldCcaidletxenEnumDisabled RegisterShortsFieldCcaidle_txenEnumType = false

	// RegisterShortsFieldCcaidletxenEnumEnabled Enable shortcut
	RegisterShortsFieldCcaidletxenEnumEnabled RegisterShortsFieldCcaidle_txenEnumType = true

	RegisterShortsFieldCcaidletxenShift = 12
	RegisterShortsFieldCcaidletxenMask  = 0x1000
)

// GetCcaidletxen Shortcut between event CCAIDLE and task TXEN
func (r *RegisterShortsType) GetCcaidletxen() RegisterShortsFieldCcaidle_txenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCcaidletxenMask) != 0
}

// SetCcaidletxen Shortcut between event CCAIDLE and task TXEN
func (r *RegisterShortsType) SetCcaidletxen(value RegisterShortsFieldCcaidle_txenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCcaidletxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCcaidletxenMask)
	}
}

type RegisterShortsFieldCcabusy_disableEnumType bool

const (
	// RegisterShortsFieldCcabusydisableEnumDisabled Disable shortcut
	RegisterShortsFieldCcabusydisableEnumDisabled RegisterShortsFieldCcabusy_disableEnumType = false

	// RegisterShortsFieldCcabusydisableEnumEnabled Enable shortcut
	RegisterShortsFieldCcabusydisableEnumEnabled RegisterShortsFieldCcabusy_disableEnumType = true

	RegisterShortsFieldCcabusydisableShift = 13
	RegisterShortsFieldCcabusydisableMask  = 0x2000
)

// GetCcabusydisable Shortcut between event CCABUSY and task DISABLE
func (r *RegisterShortsType) GetCcabusydisable() RegisterShortsFieldCcabusy_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCcabusydisableMask) != 0
}

// SetCcabusydisable Shortcut between event CCABUSY and task DISABLE
func (r *RegisterShortsType) SetCcabusydisable(value RegisterShortsFieldCcabusy_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCcabusydisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCcabusydisableMask)
	}
}

type RegisterShortsFieldFramestart_bcstartEnumType bool

const (
	// RegisterShortsFieldFramestartbcstartEnumDisabled Disable shortcut
	RegisterShortsFieldFramestartbcstartEnumDisabled RegisterShortsFieldFramestart_bcstartEnumType = false

	// RegisterShortsFieldFramestartbcstartEnumEnabled Enable shortcut
	RegisterShortsFieldFramestartbcstartEnumEnabled RegisterShortsFieldFramestart_bcstartEnumType = true

	RegisterShortsFieldFramestartbcstartShift = 14
	RegisterShortsFieldFramestartbcstartMask  = 0x4000
)

// GetFramestartbcstart Shortcut between event FRAMESTART and task BCSTART
func (r *RegisterShortsType) GetFramestartbcstart() RegisterShortsFieldFramestart_bcstartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldFramestartbcstartMask) != 0
}

// SetFramestartbcstart Shortcut between event FRAMESTART and task BCSTART
func (r *RegisterShortsType) SetFramestartbcstart(value RegisterShortsFieldFramestart_bcstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldFramestartbcstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldFramestartbcstartMask)
	}
}

type RegisterShortsFieldReady_edstartEnumType bool

const (
	// RegisterShortsFieldReadyedstartEnumDisabled Disable shortcut
	RegisterShortsFieldReadyedstartEnumDisabled RegisterShortsFieldReady_edstartEnumType = false

	// RegisterShortsFieldReadyedstartEnumEnabled Enable shortcut
	RegisterShortsFieldReadyedstartEnumEnabled RegisterShortsFieldReady_edstartEnumType = true

	RegisterShortsFieldReadyedstartShift = 15
	RegisterShortsFieldReadyedstartMask  = 0x8000
)

// GetReadyedstart Shortcut between event READY and task EDSTART
func (r *RegisterShortsType) GetReadyedstart() RegisterShortsFieldReady_edstartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldReadyedstartMask) != 0
}

// SetReadyedstart Shortcut between event READY and task EDSTART
func (r *RegisterShortsType) SetReadyedstart(value RegisterShortsFieldReady_edstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldReadyedstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldReadyedstartMask)
	}
}

type RegisterShortsFieldEdend_disableEnumType bool

const (
	// RegisterShortsFieldEdenddisableEnumDisabled Disable shortcut
	RegisterShortsFieldEdenddisableEnumDisabled RegisterShortsFieldEdend_disableEnumType = false

	// RegisterShortsFieldEdenddisableEnumEnabled Enable shortcut
	RegisterShortsFieldEdenddisableEnumEnabled RegisterShortsFieldEdend_disableEnumType = true

	RegisterShortsFieldEdenddisableShift = 16
	RegisterShortsFieldEdenddisableMask  = 0x10000
)

// GetEdenddisable Shortcut between event EDEND and task DISABLE
func (r *RegisterShortsType) GetEdenddisable() RegisterShortsFieldEdend_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEdenddisableMask) != 0
}

// SetEdenddisable Shortcut between event EDEND and task DISABLE
func (r *RegisterShortsType) SetEdenddisable(value RegisterShortsFieldEdend_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEdenddisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEdenddisableMask)
	}
}

type RegisterShortsFieldCcaidle_stopEnumType bool

const (
	// RegisterShortsFieldCcaidlestopEnumDisabled Disable shortcut
	RegisterShortsFieldCcaidlestopEnumDisabled RegisterShortsFieldCcaidle_stopEnumType = false

	// RegisterShortsFieldCcaidlestopEnumEnabled Enable shortcut
	RegisterShortsFieldCcaidlestopEnumEnabled RegisterShortsFieldCcaidle_stopEnumType = true

	RegisterShortsFieldCcaidlestopShift = 17
	RegisterShortsFieldCcaidlestopMask  = 0x20000
)

// GetCcaidlestop Shortcut between event CCAIDLE and task STOP
func (r *RegisterShortsType) GetCcaidlestop() RegisterShortsFieldCcaidle_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldCcaidlestopMask) != 0
}

// SetCcaidlestop Shortcut between event CCAIDLE and task STOP
func (r *RegisterShortsType) SetCcaidlestop(value RegisterShortsFieldCcaidle_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldCcaidlestopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldCcaidlestopMask)
	}
}

type RegisterShortsFieldTxready_startEnumType bool

const (
	// RegisterShortsFieldTxreadystartEnumDisabled Disable shortcut
	RegisterShortsFieldTxreadystartEnumDisabled RegisterShortsFieldTxready_startEnumType = false

	// RegisterShortsFieldTxreadystartEnumEnabled Enable shortcut
	RegisterShortsFieldTxreadystartEnumEnabled RegisterShortsFieldTxready_startEnumType = true

	RegisterShortsFieldTxreadystartShift = 18
	RegisterShortsFieldTxreadystartMask  = 0x40000
)

// GetTxreadystart Shortcut between event TXREADY and task START
func (r *RegisterShortsType) GetTxreadystart() RegisterShortsFieldTxready_startEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldTxreadystartMask) != 0
}

// SetTxreadystart Shortcut between event TXREADY and task START
func (r *RegisterShortsType) SetTxreadystart(value RegisterShortsFieldTxready_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldTxreadystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldTxreadystartMask)
	}
}

type RegisterShortsFieldRxready_startEnumType bool

const (
	// RegisterShortsFieldRxreadystartEnumDisabled Disable shortcut
	RegisterShortsFieldRxreadystartEnumDisabled RegisterShortsFieldRxready_startEnumType = false

	// RegisterShortsFieldRxreadystartEnumEnabled Enable shortcut
	RegisterShortsFieldRxreadystartEnumEnabled RegisterShortsFieldRxready_startEnumType = true

	RegisterShortsFieldRxreadystartShift = 19
	RegisterShortsFieldRxreadystartMask  = 0x80000
)

// GetRxreadystart Shortcut between event RXREADY and task START
func (r *RegisterShortsType) GetRxreadystart() RegisterShortsFieldRxready_startEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldRxreadystartMask) != 0
}

// SetRxreadystart Shortcut between event RXREADY and task START
func (r *RegisterShortsType) SetRxreadystart(value RegisterShortsFieldRxready_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldRxreadystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldRxreadystartMask)
	}
}

type RegisterShortsFieldPhyend_disableEnumType bool

const (
	// RegisterShortsFieldPhyenddisableEnumDisabled Disable shortcut
	RegisterShortsFieldPhyenddisableEnumDisabled RegisterShortsFieldPhyend_disableEnumType = false

	// RegisterShortsFieldPhyenddisableEnumEnabled Enable shortcut
	RegisterShortsFieldPhyenddisableEnumEnabled RegisterShortsFieldPhyend_disableEnumType = true

	RegisterShortsFieldPhyenddisableShift = 20
	RegisterShortsFieldPhyenddisableMask  = 0x100000
)

// GetPhyenddisable Shortcut between event PHYEND and task DISABLE
func (r *RegisterShortsType) GetPhyenddisable() RegisterShortsFieldPhyend_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldPhyenddisableMask) != 0
}

// SetPhyenddisable Shortcut between event PHYEND and task DISABLE
func (r *RegisterShortsType) SetPhyenddisable(value RegisterShortsFieldPhyend_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldPhyenddisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldPhyenddisableMask)
	}
}

type RegisterShortsFieldPhyend_startEnumType bool

const (
	// RegisterShortsFieldPhyendstartEnumDisabled Disable shortcut
	RegisterShortsFieldPhyendstartEnumDisabled RegisterShortsFieldPhyend_startEnumType = false

	// RegisterShortsFieldPhyendstartEnumEnabled Enable shortcut
	RegisterShortsFieldPhyendstartEnumEnabled RegisterShortsFieldPhyend_startEnumType = true

	RegisterShortsFieldPhyendstartShift = 21
	RegisterShortsFieldPhyendstartMask  = 0x200000
)

// GetPhyendstart Shortcut between event PHYEND and task START
func (r *RegisterShortsType) GetPhyendstart() RegisterShortsFieldPhyend_startEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldPhyendstartMask) != 0
}

// SetPhyendstart Shortcut between event PHYEND and task START
func (r *RegisterShortsType) SetPhyendstart(value RegisterShortsFieldPhyend_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldPhyendstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldPhyendstartMask)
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

type RegisterIntensetFieldAddressEnumType bool

const (
	// RegisterIntensetFieldAddressEnumDisabled Read: Disabled
	RegisterIntensetFieldAddressEnumDisabled RegisterIntensetFieldAddressEnumType = false

	// RegisterIntensetFieldAddressEnumEnabled Read: Enabled
	RegisterIntensetFieldAddressEnumEnabled RegisterIntensetFieldAddressEnumType = true

	// RegisterIntensetFieldAddressEnumSet Enable
	RegisterIntensetFieldAddressEnumSet RegisterIntensetFieldAddressEnumType = true

	RegisterIntensetFieldAddressShift = 1
	RegisterIntensetFieldAddressMask  = 0x2
)

// GetAddress Write '1' to enable interrupt for event ADDRESS
func (r *RegisterIntensetType) GetAddress() RegisterIntensetFieldAddressEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldAddressMask) != 0
}

// SetAddress Write '1' to enable interrupt for event ADDRESS
func (r *RegisterIntensetType) SetAddress(value RegisterIntensetFieldAddressEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldAddressMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldAddressMask)
	}
}

type RegisterIntensetFieldPayloadEnumType bool

const (
	// RegisterIntensetFieldPayloadEnumDisabled Read: Disabled
	RegisterIntensetFieldPayloadEnumDisabled RegisterIntensetFieldPayloadEnumType = false

	// RegisterIntensetFieldPayloadEnumEnabled Read: Enabled
	RegisterIntensetFieldPayloadEnumEnabled RegisterIntensetFieldPayloadEnumType = true

	// RegisterIntensetFieldPayloadEnumSet Enable
	RegisterIntensetFieldPayloadEnumSet RegisterIntensetFieldPayloadEnumType = true

	RegisterIntensetFieldPayloadShift = 2
	RegisterIntensetFieldPayloadMask  = 0x4
)

// GetPayload Write '1' to enable interrupt for event PAYLOAD
func (r *RegisterIntensetType) GetPayload() RegisterIntensetFieldPayloadEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldPayloadMask) != 0
}

// SetPayload Write '1' to enable interrupt for event PAYLOAD
func (r *RegisterIntensetType) SetPayload(value RegisterIntensetFieldPayloadEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldPayloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldPayloadMask)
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

	RegisterIntensetFieldEndShift = 3
	RegisterIntensetFieldEndMask  = 0x8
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

type RegisterIntensetFieldDisabledEnumType bool

const (
	// RegisterIntensetFieldDisabledEnumDisabled Read: Disabled
	RegisterIntensetFieldDisabledEnumDisabled RegisterIntensetFieldDisabledEnumType = false

	// RegisterIntensetFieldDisabledEnumEnabled Read: Enabled
	RegisterIntensetFieldDisabledEnumEnabled RegisterIntensetFieldDisabledEnumType = true

	// RegisterIntensetFieldDisabledEnumSet Enable
	RegisterIntensetFieldDisabledEnumSet RegisterIntensetFieldDisabledEnumType = true

	RegisterIntensetFieldDisabledShift = 4
	RegisterIntensetFieldDisabledMask  = 0x10
)

// GetDisabled Write '1' to enable interrupt for event DISABLED
func (r *RegisterIntensetType) GetDisabled() RegisterIntensetFieldDisabledEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDisabledMask) != 0
}

// SetDisabled Write '1' to enable interrupt for event DISABLED
func (r *RegisterIntensetType) SetDisabled(value RegisterIntensetFieldDisabledEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDisabledMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDisabledMask)
	}
}

type RegisterIntensetFieldDevmatchEnumType bool

const (
	// RegisterIntensetFieldDevmatchEnumDisabled Read: Disabled
	RegisterIntensetFieldDevmatchEnumDisabled RegisterIntensetFieldDevmatchEnumType = false

	// RegisterIntensetFieldDevmatchEnumEnabled Read: Enabled
	RegisterIntensetFieldDevmatchEnumEnabled RegisterIntensetFieldDevmatchEnumType = true

	// RegisterIntensetFieldDevmatchEnumSet Enable
	RegisterIntensetFieldDevmatchEnumSet RegisterIntensetFieldDevmatchEnumType = true

	RegisterIntensetFieldDevmatchShift = 5
	RegisterIntensetFieldDevmatchMask  = 0x20
)

// GetDevmatch Write '1' to enable interrupt for event DEVMATCH
func (r *RegisterIntensetType) GetDevmatch() RegisterIntensetFieldDevmatchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDevmatchMask) != 0
}

// SetDevmatch Write '1' to enable interrupt for event DEVMATCH
func (r *RegisterIntensetType) SetDevmatch(value RegisterIntensetFieldDevmatchEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDevmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDevmatchMask)
	}
}

type RegisterIntensetFieldDevmissEnumType bool

const (
	// RegisterIntensetFieldDevmissEnumDisabled Read: Disabled
	RegisterIntensetFieldDevmissEnumDisabled RegisterIntensetFieldDevmissEnumType = false

	// RegisterIntensetFieldDevmissEnumEnabled Read: Enabled
	RegisterIntensetFieldDevmissEnumEnabled RegisterIntensetFieldDevmissEnumType = true

	// RegisterIntensetFieldDevmissEnumSet Enable
	RegisterIntensetFieldDevmissEnumSet RegisterIntensetFieldDevmissEnumType = true

	RegisterIntensetFieldDevmissShift = 6
	RegisterIntensetFieldDevmissMask  = 0x40
)

// GetDevmiss Write '1' to enable interrupt for event DEVMISS
func (r *RegisterIntensetType) GetDevmiss() RegisterIntensetFieldDevmissEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDevmissMask) != 0
}

// SetDevmiss Write '1' to enable interrupt for event DEVMISS
func (r *RegisterIntensetType) SetDevmiss(value RegisterIntensetFieldDevmissEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDevmissMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDevmissMask)
	}
}

type RegisterIntensetFieldRssiendEnumType bool

const (
	// RegisterIntensetFieldRssiendEnumDisabled Read: Disabled
	RegisterIntensetFieldRssiendEnumDisabled RegisterIntensetFieldRssiendEnumType = false

	// RegisterIntensetFieldRssiendEnumEnabled Read: Enabled
	RegisterIntensetFieldRssiendEnumEnabled RegisterIntensetFieldRssiendEnumType = true

	// RegisterIntensetFieldRssiendEnumSet Enable
	RegisterIntensetFieldRssiendEnumSet RegisterIntensetFieldRssiendEnumType = true

	RegisterIntensetFieldRssiendShift = 7
	RegisterIntensetFieldRssiendMask  = 0x80
)

// GetRssiend Write '1' to enable interrupt for event RSSIEND
func (r *RegisterIntensetType) GetRssiend() RegisterIntensetFieldRssiendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRssiendMask) != 0
}

// SetRssiend Write '1' to enable interrupt for event RSSIEND
func (r *RegisterIntensetType) SetRssiend(value RegisterIntensetFieldRssiendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRssiendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRssiendMask)
	}
}

type RegisterIntensetFieldBcmatchEnumType bool

const (
	// RegisterIntensetFieldBcmatchEnumDisabled Read: Disabled
	RegisterIntensetFieldBcmatchEnumDisabled RegisterIntensetFieldBcmatchEnumType = false

	// RegisterIntensetFieldBcmatchEnumEnabled Read: Enabled
	RegisterIntensetFieldBcmatchEnumEnabled RegisterIntensetFieldBcmatchEnumType = true

	// RegisterIntensetFieldBcmatchEnumSet Enable
	RegisterIntensetFieldBcmatchEnumSet RegisterIntensetFieldBcmatchEnumType = true

	RegisterIntensetFieldBcmatchShift = 10
	RegisterIntensetFieldBcmatchMask  = 0x400
)

// GetBcmatch Write '1' to enable interrupt for event BCMATCH
func (r *RegisterIntensetType) GetBcmatch() RegisterIntensetFieldBcmatchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldBcmatchMask) != 0
}

// SetBcmatch Write '1' to enable interrupt for event BCMATCH
func (r *RegisterIntensetType) SetBcmatch(value RegisterIntensetFieldBcmatchEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldBcmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldBcmatchMask)
	}
}

type RegisterIntensetFieldCrcokEnumType bool

const (
	// RegisterIntensetFieldCrcokEnumDisabled Read: Disabled
	RegisterIntensetFieldCrcokEnumDisabled RegisterIntensetFieldCrcokEnumType = false

	// RegisterIntensetFieldCrcokEnumEnabled Read: Enabled
	RegisterIntensetFieldCrcokEnumEnabled RegisterIntensetFieldCrcokEnumType = true

	// RegisterIntensetFieldCrcokEnumSet Enable
	RegisterIntensetFieldCrcokEnumSet RegisterIntensetFieldCrcokEnumType = true

	RegisterIntensetFieldCrcokShift = 12
	RegisterIntensetFieldCrcokMask  = 0x1000
)

// GetCrcok Write '1' to enable interrupt for event CRCOK
func (r *RegisterIntensetType) GetCrcok() RegisterIntensetFieldCrcokEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCrcokMask) != 0
}

// SetCrcok Write '1' to enable interrupt for event CRCOK
func (r *RegisterIntensetType) SetCrcok(value RegisterIntensetFieldCrcokEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCrcokMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCrcokMask)
	}
}

type RegisterIntensetFieldCrcerrorEnumType bool

const (
	// RegisterIntensetFieldCrcerrorEnumDisabled Read: Disabled
	RegisterIntensetFieldCrcerrorEnumDisabled RegisterIntensetFieldCrcerrorEnumType = false

	// RegisterIntensetFieldCrcerrorEnumEnabled Read: Enabled
	RegisterIntensetFieldCrcerrorEnumEnabled RegisterIntensetFieldCrcerrorEnumType = true

	// RegisterIntensetFieldCrcerrorEnumSet Enable
	RegisterIntensetFieldCrcerrorEnumSet RegisterIntensetFieldCrcerrorEnumType = true

	RegisterIntensetFieldCrcerrorShift = 13
	RegisterIntensetFieldCrcerrorMask  = 0x2000
)

// GetCrcerror Write '1' to enable interrupt for event CRCERROR
func (r *RegisterIntensetType) GetCrcerror() RegisterIntensetFieldCrcerrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCrcerrorMask) != 0
}

// SetCrcerror Write '1' to enable interrupt for event CRCERROR
func (r *RegisterIntensetType) SetCrcerror(value RegisterIntensetFieldCrcerrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCrcerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCrcerrorMask)
	}
}

type RegisterIntensetFieldFramestartEnumType bool

const (
	// RegisterIntensetFieldFramestartEnumDisabled Read: Disabled
	RegisterIntensetFieldFramestartEnumDisabled RegisterIntensetFieldFramestartEnumType = false

	// RegisterIntensetFieldFramestartEnumEnabled Read: Enabled
	RegisterIntensetFieldFramestartEnumEnabled RegisterIntensetFieldFramestartEnumType = true

	// RegisterIntensetFieldFramestartEnumSet Enable
	RegisterIntensetFieldFramestartEnumSet RegisterIntensetFieldFramestartEnumType = true

	RegisterIntensetFieldFramestartShift = 14
	RegisterIntensetFieldFramestartMask  = 0x4000
)

// GetFramestart Write '1' to enable interrupt for event FRAMESTART
func (r *RegisterIntensetType) GetFramestart() RegisterIntensetFieldFramestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldFramestartMask) != 0
}

// SetFramestart Write '1' to enable interrupt for event FRAMESTART
func (r *RegisterIntensetType) SetFramestart(value RegisterIntensetFieldFramestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldFramestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldFramestartMask)
	}
}

type RegisterIntensetFieldEdendEnumType bool

const (
	// RegisterIntensetFieldEdendEnumDisabled Read: Disabled
	RegisterIntensetFieldEdendEnumDisabled RegisterIntensetFieldEdendEnumType = false

	// RegisterIntensetFieldEdendEnumEnabled Read: Enabled
	RegisterIntensetFieldEdendEnumEnabled RegisterIntensetFieldEdendEnumType = true

	// RegisterIntensetFieldEdendEnumSet Enable
	RegisterIntensetFieldEdendEnumSet RegisterIntensetFieldEdendEnumType = true

	RegisterIntensetFieldEdendShift = 15
	RegisterIntensetFieldEdendMask  = 0x8000
)

// GetEdend Write '1' to enable interrupt for event EDEND
func (r *RegisterIntensetType) GetEdend() RegisterIntensetFieldEdendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEdendMask) != 0
}

// SetEdend Write '1' to enable interrupt for event EDEND
func (r *RegisterIntensetType) SetEdend(value RegisterIntensetFieldEdendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEdendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEdendMask)
	}
}

type RegisterIntensetFieldEdstoppedEnumType bool

const (
	// RegisterIntensetFieldEdstoppedEnumDisabled Read: Disabled
	RegisterIntensetFieldEdstoppedEnumDisabled RegisterIntensetFieldEdstoppedEnumType = false

	// RegisterIntensetFieldEdstoppedEnumEnabled Read: Enabled
	RegisterIntensetFieldEdstoppedEnumEnabled RegisterIntensetFieldEdstoppedEnumType = true

	// RegisterIntensetFieldEdstoppedEnumSet Enable
	RegisterIntensetFieldEdstoppedEnumSet RegisterIntensetFieldEdstoppedEnumType = true

	RegisterIntensetFieldEdstoppedShift = 16
	RegisterIntensetFieldEdstoppedMask  = 0x10000
)

// GetEdstopped Write '1' to enable interrupt for event EDSTOPPED
func (r *RegisterIntensetType) GetEdstopped() RegisterIntensetFieldEdstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEdstoppedMask) != 0
}

// SetEdstopped Write '1' to enable interrupt for event EDSTOPPED
func (r *RegisterIntensetType) SetEdstopped(value RegisterIntensetFieldEdstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEdstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEdstoppedMask)
	}
}

type RegisterIntensetFieldCcaidleEnumType bool

const (
	// RegisterIntensetFieldCcaidleEnumDisabled Read: Disabled
	RegisterIntensetFieldCcaidleEnumDisabled RegisterIntensetFieldCcaidleEnumType = false

	// RegisterIntensetFieldCcaidleEnumEnabled Read: Enabled
	RegisterIntensetFieldCcaidleEnumEnabled RegisterIntensetFieldCcaidleEnumType = true

	// RegisterIntensetFieldCcaidleEnumSet Enable
	RegisterIntensetFieldCcaidleEnumSet RegisterIntensetFieldCcaidleEnumType = true

	RegisterIntensetFieldCcaidleShift = 17
	RegisterIntensetFieldCcaidleMask  = 0x20000
)

// GetCcaidle Write '1' to enable interrupt for event CCAIDLE
func (r *RegisterIntensetType) GetCcaidle() RegisterIntensetFieldCcaidleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCcaidleMask) != 0
}

// SetCcaidle Write '1' to enable interrupt for event CCAIDLE
func (r *RegisterIntensetType) SetCcaidle(value RegisterIntensetFieldCcaidleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCcaidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCcaidleMask)
	}
}

type RegisterIntensetFieldCcabusyEnumType bool

const (
	// RegisterIntensetFieldCcabusyEnumDisabled Read: Disabled
	RegisterIntensetFieldCcabusyEnumDisabled RegisterIntensetFieldCcabusyEnumType = false

	// RegisterIntensetFieldCcabusyEnumEnabled Read: Enabled
	RegisterIntensetFieldCcabusyEnumEnabled RegisterIntensetFieldCcabusyEnumType = true

	// RegisterIntensetFieldCcabusyEnumSet Enable
	RegisterIntensetFieldCcabusyEnumSet RegisterIntensetFieldCcabusyEnumType = true

	RegisterIntensetFieldCcabusyShift = 18
	RegisterIntensetFieldCcabusyMask  = 0x40000
)

// GetCcabusy Write '1' to enable interrupt for event CCABUSY
func (r *RegisterIntensetType) GetCcabusy() RegisterIntensetFieldCcabusyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCcabusyMask) != 0
}

// SetCcabusy Write '1' to enable interrupt for event CCABUSY
func (r *RegisterIntensetType) SetCcabusy(value RegisterIntensetFieldCcabusyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCcabusyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCcabusyMask)
	}
}

type RegisterIntensetFieldCcastoppedEnumType bool

const (
	// RegisterIntensetFieldCcastoppedEnumDisabled Read: Disabled
	RegisterIntensetFieldCcastoppedEnumDisabled RegisterIntensetFieldCcastoppedEnumType = false

	// RegisterIntensetFieldCcastoppedEnumEnabled Read: Enabled
	RegisterIntensetFieldCcastoppedEnumEnabled RegisterIntensetFieldCcastoppedEnumType = true

	// RegisterIntensetFieldCcastoppedEnumSet Enable
	RegisterIntensetFieldCcastoppedEnumSet RegisterIntensetFieldCcastoppedEnumType = true

	RegisterIntensetFieldCcastoppedShift = 19
	RegisterIntensetFieldCcastoppedMask  = 0x80000
)

// GetCcastopped Write '1' to enable interrupt for event CCASTOPPED
func (r *RegisterIntensetType) GetCcastopped() RegisterIntensetFieldCcastoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCcastoppedMask) != 0
}

// SetCcastopped Write '1' to enable interrupt for event CCASTOPPED
func (r *RegisterIntensetType) SetCcastopped(value RegisterIntensetFieldCcastoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCcastoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCcastoppedMask)
	}
}

type RegisterIntensetFieldRateboostEnumType bool

const (
	// RegisterIntensetFieldRateboostEnumDisabled Read: Disabled
	RegisterIntensetFieldRateboostEnumDisabled RegisterIntensetFieldRateboostEnumType = false

	// RegisterIntensetFieldRateboostEnumEnabled Read: Enabled
	RegisterIntensetFieldRateboostEnumEnabled RegisterIntensetFieldRateboostEnumType = true

	// RegisterIntensetFieldRateboostEnumSet Enable
	RegisterIntensetFieldRateboostEnumSet RegisterIntensetFieldRateboostEnumType = true

	RegisterIntensetFieldRateboostShift = 20
	RegisterIntensetFieldRateboostMask  = 0x100000
)

// GetRateboost Write '1' to enable interrupt for event RATEBOOST
func (r *RegisterIntensetType) GetRateboost() RegisterIntensetFieldRateboostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRateboostMask) != 0
}

// SetRateboost Write '1' to enable interrupt for event RATEBOOST
func (r *RegisterIntensetType) SetRateboost(value RegisterIntensetFieldRateboostEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRateboostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRateboostMask)
	}
}

type RegisterIntensetFieldTxreadyEnumType bool

const (
	// RegisterIntensetFieldTxreadyEnumDisabled Read: Disabled
	RegisterIntensetFieldTxreadyEnumDisabled RegisterIntensetFieldTxreadyEnumType = false

	// RegisterIntensetFieldTxreadyEnumEnabled Read: Enabled
	RegisterIntensetFieldTxreadyEnumEnabled RegisterIntensetFieldTxreadyEnumType = true

	// RegisterIntensetFieldTxreadyEnumSet Enable
	RegisterIntensetFieldTxreadyEnumSet RegisterIntensetFieldTxreadyEnumType = true

	RegisterIntensetFieldTxreadyShift = 21
	RegisterIntensetFieldTxreadyMask  = 0x200000
)

// GetTxready Write '1' to enable interrupt for event TXREADY
func (r *RegisterIntensetType) GetTxready() RegisterIntensetFieldTxreadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTxreadyMask) != 0
}

// SetTxready Write '1' to enable interrupt for event TXREADY
func (r *RegisterIntensetType) SetTxready(value RegisterIntensetFieldTxreadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTxreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTxreadyMask)
	}
}

type RegisterIntensetFieldRxreadyEnumType bool

const (
	// RegisterIntensetFieldRxreadyEnumDisabled Read: Disabled
	RegisterIntensetFieldRxreadyEnumDisabled RegisterIntensetFieldRxreadyEnumType = false

	// RegisterIntensetFieldRxreadyEnumEnabled Read: Enabled
	RegisterIntensetFieldRxreadyEnumEnabled RegisterIntensetFieldRxreadyEnumType = true

	// RegisterIntensetFieldRxreadyEnumSet Enable
	RegisterIntensetFieldRxreadyEnumSet RegisterIntensetFieldRxreadyEnumType = true

	RegisterIntensetFieldRxreadyShift = 22
	RegisterIntensetFieldRxreadyMask  = 0x400000
)

// GetRxready Write '1' to enable interrupt for event RXREADY
func (r *RegisterIntensetType) GetRxready() RegisterIntensetFieldRxreadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxreadyMask) != 0
}

// SetRxready Write '1' to enable interrupt for event RXREADY
func (r *RegisterIntensetType) SetRxready(value RegisterIntensetFieldRxreadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxreadyMask)
	}
}

type RegisterIntensetFieldMhrmatchEnumType bool

const (
	// RegisterIntensetFieldMhrmatchEnumDisabled Read: Disabled
	RegisterIntensetFieldMhrmatchEnumDisabled RegisterIntensetFieldMhrmatchEnumType = false

	// RegisterIntensetFieldMhrmatchEnumEnabled Read: Enabled
	RegisterIntensetFieldMhrmatchEnumEnabled RegisterIntensetFieldMhrmatchEnumType = true

	// RegisterIntensetFieldMhrmatchEnumSet Enable
	RegisterIntensetFieldMhrmatchEnumSet RegisterIntensetFieldMhrmatchEnumType = true

	RegisterIntensetFieldMhrmatchShift = 23
	RegisterIntensetFieldMhrmatchMask  = 0x800000
)

// GetMhrmatch Write '1' to enable interrupt for event MHRMATCH
func (r *RegisterIntensetType) GetMhrmatch() RegisterIntensetFieldMhrmatchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldMhrmatchMask) != 0
}

// SetMhrmatch Write '1' to enable interrupt for event MHRMATCH
func (r *RegisterIntensetType) SetMhrmatch(value RegisterIntensetFieldMhrmatchEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldMhrmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldMhrmatchMask)
	}
}

type RegisterIntensetFieldSyncEnumType bool

const (
	// RegisterIntensetFieldSyncEnumDisabled Read: Disabled
	RegisterIntensetFieldSyncEnumDisabled RegisterIntensetFieldSyncEnumType = false

	// RegisterIntensetFieldSyncEnumEnabled Read: Enabled
	RegisterIntensetFieldSyncEnumEnabled RegisterIntensetFieldSyncEnumType = true

	// RegisterIntensetFieldSyncEnumSet Enable
	RegisterIntensetFieldSyncEnumSet RegisterIntensetFieldSyncEnumType = true

	RegisterIntensetFieldSyncShift = 26
	RegisterIntensetFieldSyncMask  = 0x4000000
)

// GetSync Write '1' to enable interrupt for event SYNC
func (r *RegisterIntensetType) GetSync() RegisterIntensetFieldSyncEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSyncMask) != 0
}

// SetSync Write '1' to enable interrupt for event SYNC
func (r *RegisterIntensetType) SetSync(value RegisterIntensetFieldSyncEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSyncMask)
	}
}

type RegisterIntensetFieldPhyendEnumType bool

const (
	// RegisterIntensetFieldPhyendEnumDisabled Read: Disabled
	RegisterIntensetFieldPhyendEnumDisabled RegisterIntensetFieldPhyendEnumType = false

	// RegisterIntensetFieldPhyendEnumEnabled Read: Enabled
	RegisterIntensetFieldPhyendEnumEnabled RegisterIntensetFieldPhyendEnumType = true

	// RegisterIntensetFieldPhyendEnumSet Enable
	RegisterIntensetFieldPhyendEnumSet RegisterIntensetFieldPhyendEnumType = true

	RegisterIntensetFieldPhyendShift = 27
	RegisterIntensetFieldPhyendMask  = 0x8000000
)

// GetPhyend Write '1' to enable interrupt for event PHYEND
func (r *RegisterIntensetType) GetPhyend() RegisterIntensetFieldPhyendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldPhyendMask) != 0
}

// SetPhyend Write '1' to enable interrupt for event PHYEND
func (r *RegisterIntensetType) SetPhyend(value RegisterIntensetFieldPhyendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldPhyendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldPhyendMask)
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

type RegisterIntenclrFieldAddressEnumType bool

const (
	// RegisterIntenclrFieldAddressEnumDisabled Read: Disabled
	RegisterIntenclrFieldAddressEnumDisabled RegisterIntenclrFieldAddressEnumType = false

	// RegisterIntenclrFieldAddressEnumEnabled Read: Enabled
	RegisterIntenclrFieldAddressEnumEnabled RegisterIntenclrFieldAddressEnumType = true

	// RegisterIntenclrFieldAddressEnumClear Disable
	RegisterIntenclrFieldAddressEnumClear RegisterIntenclrFieldAddressEnumType = true

	RegisterIntenclrFieldAddressShift = 1
	RegisterIntenclrFieldAddressMask  = 0x2
)

// GetAddress Write '1' to disable interrupt for event ADDRESS
func (r *RegisterIntenclrType) GetAddress() RegisterIntenclrFieldAddressEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldAddressMask) != 0
}

// SetAddress Write '1' to disable interrupt for event ADDRESS
func (r *RegisterIntenclrType) SetAddress(value RegisterIntenclrFieldAddressEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldAddressMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldAddressMask)
	}
}

type RegisterIntenclrFieldPayloadEnumType bool

const (
	// RegisterIntenclrFieldPayloadEnumDisabled Read: Disabled
	RegisterIntenclrFieldPayloadEnumDisabled RegisterIntenclrFieldPayloadEnumType = false

	// RegisterIntenclrFieldPayloadEnumEnabled Read: Enabled
	RegisterIntenclrFieldPayloadEnumEnabled RegisterIntenclrFieldPayloadEnumType = true

	// RegisterIntenclrFieldPayloadEnumClear Disable
	RegisterIntenclrFieldPayloadEnumClear RegisterIntenclrFieldPayloadEnumType = true

	RegisterIntenclrFieldPayloadShift = 2
	RegisterIntenclrFieldPayloadMask  = 0x4
)

// GetPayload Write '1' to disable interrupt for event PAYLOAD
func (r *RegisterIntenclrType) GetPayload() RegisterIntenclrFieldPayloadEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldPayloadMask) != 0
}

// SetPayload Write '1' to disable interrupt for event PAYLOAD
func (r *RegisterIntenclrType) SetPayload(value RegisterIntenclrFieldPayloadEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldPayloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldPayloadMask)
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

	RegisterIntenclrFieldEndShift = 3
	RegisterIntenclrFieldEndMask  = 0x8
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

type RegisterIntenclrFieldDisabledEnumType bool

const (
	// RegisterIntenclrFieldDisabledEnumDisabled Read: Disabled
	RegisterIntenclrFieldDisabledEnumDisabled RegisterIntenclrFieldDisabledEnumType = false

	// RegisterIntenclrFieldDisabledEnumEnabled Read: Enabled
	RegisterIntenclrFieldDisabledEnumEnabled RegisterIntenclrFieldDisabledEnumType = true

	// RegisterIntenclrFieldDisabledEnumClear Disable
	RegisterIntenclrFieldDisabledEnumClear RegisterIntenclrFieldDisabledEnumType = true

	RegisterIntenclrFieldDisabledShift = 4
	RegisterIntenclrFieldDisabledMask  = 0x10
)

// GetDisabled Write '1' to disable interrupt for event DISABLED
func (r *RegisterIntenclrType) GetDisabled() RegisterIntenclrFieldDisabledEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDisabledMask) != 0
}

// SetDisabled Write '1' to disable interrupt for event DISABLED
func (r *RegisterIntenclrType) SetDisabled(value RegisterIntenclrFieldDisabledEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDisabledMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDisabledMask)
	}
}

type RegisterIntenclrFieldDevmatchEnumType bool

const (
	// RegisterIntenclrFieldDevmatchEnumDisabled Read: Disabled
	RegisterIntenclrFieldDevmatchEnumDisabled RegisterIntenclrFieldDevmatchEnumType = false

	// RegisterIntenclrFieldDevmatchEnumEnabled Read: Enabled
	RegisterIntenclrFieldDevmatchEnumEnabled RegisterIntenclrFieldDevmatchEnumType = true

	// RegisterIntenclrFieldDevmatchEnumClear Disable
	RegisterIntenclrFieldDevmatchEnumClear RegisterIntenclrFieldDevmatchEnumType = true

	RegisterIntenclrFieldDevmatchShift = 5
	RegisterIntenclrFieldDevmatchMask  = 0x20
)

// GetDevmatch Write '1' to disable interrupt for event DEVMATCH
func (r *RegisterIntenclrType) GetDevmatch() RegisterIntenclrFieldDevmatchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDevmatchMask) != 0
}

// SetDevmatch Write '1' to disable interrupt for event DEVMATCH
func (r *RegisterIntenclrType) SetDevmatch(value RegisterIntenclrFieldDevmatchEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDevmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDevmatchMask)
	}
}

type RegisterIntenclrFieldDevmissEnumType bool

const (
	// RegisterIntenclrFieldDevmissEnumDisabled Read: Disabled
	RegisterIntenclrFieldDevmissEnumDisabled RegisterIntenclrFieldDevmissEnumType = false

	// RegisterIntenclrFieldDevmissEnumEnabled Read: Enabled
	RegisterIntenclrFieldDevmissEnumEnabled RegisterIntenclrFieldDevmissEnumType = true

	// RegisterIntenclrFieldDevmissEnumClear Disable
	RegisterIntenclrFieldDevmissEnumClear RegisterIntenclrFieldDevmissEnumType = true

	RegisterIntenclrFieldDevmissShift = 6
	RegisterIntenclrFieldDevmissMask  = 0x40
)

// GetDevmiss Write '1' to disable interrupt for event DEVMISS
func (r *RegisterIntenclrType) GetDevmiss() RegisterIntenclrFieldDevmissEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDevmissMask) != 0
}

// SetDevmiss Write '1' to disable interrupt for event DEVMISS
func (r *RegisterIntenclrType) SetDevmiss(value RegisterIntenclrFieldDevmissEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDevmissMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDevmissMask)
	}
}

type RegisterIntenclrFieldRssiendEnumType bool

const (
	// RegisterIntenclrFieldRssiendEnumDisabled Read: Disabled
	RegisterIntenclrFieldRssiendEnumDisabled RegisterIntenclrFieldRssiendEnumType = false

	// RegisterIntenclrFieldRssiendEnumEnabled Read: Enabled
	RegisterIntenclrFieldRssiendEnumEnabled RegisterIntenclrFieldRssiendEnumType = true

	// RegisterIntenclrFieldRssiendEnumClear Disable
	RegisterIntenclrFieldRssiendEnumClear RegisterIntenclrFieldRssiendEnumType = true

	RegisterIntenclrFieldRssiendShift = 7
	RegisterIntenclrFieldRssiendMask  = 0x80
)

// GetRssiend Write '1' to disable interrupt for event RSSIEND
func (r *RegisterIntenclrType) GetRssiend() RegisterIntenclrFieldRssiendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRssiendMask) != 0
}

// SetRssiend Write '1' to disable interrupt for event RSSIEND
func (r *RegisterIntenclrType) SetRssiend(value RegisterIntenclrFieldRssiendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRssiendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRssiendMask)
	}
}

type RegisterIntenclrFieldBcmatchEnumType bool

const (
	// RegisterIntenclrFieldBcmatchEnumDisabled Read: Disabled
	RegisterIntenclrFieldBcmatchEnumDisabled RegisterIntenclrFieldBcmatchEnumType = false

	// RegisterIntenclrFieldBcmatchEnumEnabled Read: Enabled
	RegisterIntenclrFieldBcmatchEnumEnabled RegisterIntenclrFieldBcmatchEnumType = true

	// RegisterIntenclrFieldBcmatchEnumClear Disable
	RegisterIntenclrFieldBcmatchEnumClear RegisterIntenclrFieldBcmatchEnumType = true

	RegisterIntenclrFieldBcmatchShift = 10
	RegisterIntenclrFieldBcmatchMask  = 0x400
)

// GetBcmatch Write '1' to disable interrupt for event BCMATCH
func (r *RegisterIntenclrType) GetBcmatch() RegisterIntenclrFieldBcmatchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldBcmatchMask) != 0
}

// SetBcmatch Write '1' to disable interrupt for event BCMATCH
func (r *RegisterIntenclrType) SetBcmatch(value RegisterIntenclrFieldBcmatchEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldBcmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldBcmatchMask)
	}
}

type RegisterIntenclrFieldCrcokEnumType bool

const (
	// RegisterIntenclrFieldCrcokEnumDisabled Read: Disabled
	RegisterIntenclrFieldCrcokEnumDisabled RegisterIntenclrFieldCrcokEnumType = false

	// RegisterIntenclrFieldCrcokEnumEnabled Read: Enabled
	RegisterIntenclrFieldCrcokEnumEnabled RegisterIntenclrFieldCrcokEnumType = true

	// RegisterIntenclrFieldCrcokEnumClear Disable
	RegisterIntenclrFieldCrcokEnumClear RegisterIntenclrFieldCrcokEnumType = true

	RegisterIntenclrFieldCrcokShift = 12
	RegisterIntenclrFieldCrcokMask  = 0x1000
)

// GetCrcok Write '1' to disable interrupt for event CRCOK
func (r *RegisterIntenclrType) GetCrcok() RegisterIntenclrFieldCrcokEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCrcokMask) != 0
}

// SetCrcok Write '1' to disable interrupt for event CRCOK
func (r *RegisterIntenclrType) SetCrcok(value RegisterIntenclrFieldCrcokEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCrcokMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCrcokMask)
	}
}

type RegisterIntenclrFieldCrcerrorEnumType bool

const (
	// RegisterIntenclrFieldCrcerrorEnumDisabled Read: Disabled
	RegisterIntenclrFieldCrcerrorEnumDisabled RegisterIntenclrFieldCrcerrorEnumType = false

	// RegisterIntenclrFieldCrcerrorEnumEnabled Read: Enabled
	RegisterIntenclrFieldCrcerrorEnumEnabled RegisterIntenclrFieldCrcerrorEnumType = true

	// RegisterIntenclrFieldCrcerrorEnumClear Disable
	RegisterIntenclrFieldCrcerrorEnumClear RegisterIntenclrFieldCrcerrorEnumType = true

	RegisterIntenclrFieldCrcerrorShift = 13
	RegisterIntenclrFieldCrcerrorMask  = 0x2000
)

// GetCrcerror Write '1' to disable interrupt for event CRCERROR
func (r *RegisterIntenclrType) GetCrcerror() RegisterIntenclrFieldCrcerrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCrcerrorMask) != 0
}

// SetCrcerror Write '1' to disable interrupt for event CRCERROR
func (r *RegisterIntenclrType) SetCrcerror(value RegisterIntenclrFieldCrcerrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCrcerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCrcerrorMask)
	}
}

type RegisterIntenclrFieldFramestartEnumType bool

const (
	// RegisterIntenclrFieldFramestartEnumDisabled Read: Disabled
	RegisterIntenclrFieldFramestartEnumDisabled RegisterIntenclrFieldFramestartEnumType = false

	// RegisterIntenclrFieldFramestartEnumEnabled Read: Enabled
	RegisterIntenclrFieldFramestartEnumEnabled RegisterIntenclrFieldFramestartEnumType = true

	// RegisterIntenclrFieldFramestartEnumClear Disable
	RegisterIntenclrFieldFramestartEnumClear RegisterIntenclrFieldFramestartEnumType = true

	RegisterIntenclrFieldFramestartShift = 14
	RegisterIntenclrFieldFramestartMask  = 0x4000
)

// GetFramestart Write '1' to disable interrupt for event FRAMESTART
func (r *RegisterIntenclrType) GetFramestart() RegisterIntenclrFieldFramestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldFramestartMask) != 0
}

// SetFramestart Write '1' to disable interrupt for event FRAMESTART
func (r *RegisterIntenclrType) SetFramestart(value RegisterIntenclrFieldFramestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldFramestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldFramestartMask)
	}
}

type RegisterIntenclrFieldEdendEnumType bool

const (
	// RegisterIntenclrFieldEdendEnumDisabled Read: Disabled
	RegisterIntenclrFieldEdendEnumDisabled RegisterIntenclrFieldEdendEnumType = false

	// RegisterIntenclrFieldEdendEnumEnabled Read: Enabled
	RegisterIntenclrFieldEdendEnumEnabled RegisterIntenclrFieldEdendEnumType = true

	// RegisterIntenclrFieldEdendEnumClear Disable
	RegisterIntenclrFieldEdendEnumClear RegisterIntenclrFieldEdendEnumType = true

	RegisterIntenclrFieldEdendShift = 15
	RegisterIntenclrFieldEdendMask  = 0x8000
)

// GetEdend Write '1' to disable interrupt for event EDEND
func (r *RegisterIntenclrType) GetEdend() RegisterIntenclrFieldEdendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEdendMask) != 0
}

// SetEdend Write '1' to disable interrupt for event EDEND
func (r *RegisterIntenclrType) SetEdend(value RegisterIntenclrFieldEdendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEdendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEdendMask)
	}
}

type RegisterIntenclrFieldEdstoppedEnumType bool

const (
	// RegisterIntenclrFieldEdstoppedEnumDisabled Read: Disabled
	RegisterIntenclrFieldEdstoppedEnumDisabled RegisterIntenclrFieldEdstoppedEnumType = false

	// RegisterIntenclrFieldEdstoppedEnumEnabled Read: Enabled
	RegisterIntenclrFieldEdstoppedEnumEnabled RegisterIntenclrFieldEdstoppedEnumType = true

	// RegisterIntenclrFieldEdstoppedEnumClear Disable
	RegisterIntenclrFieldEdstoppedEnumClear RegisterIntenclrFieldEdstoppedEnumType = true

	RegisterIntenclrFieldEdstoppedShift = 16
	RegisterIntenclrFieldEdstoppedMask  = 0x10000
)

// GetEdstopped Write '1' to disable interrupt for event EDSTOPPED
func (r *RegisterIntenclrType) GetEdstopped() RegisterIntenclrFieldEdstoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEdstoppedMask) != 0
}

// SetEdstopped Write '1' to disable interrupt for event EDSTOPPED
func (r *RegisterIntenclrType) SetEdstopped(value RegisterIntenclrFieldEdstoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEdstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEdstoppedMask)
	}
}

type RegisterIntenclrFieldCcaidleEnumType bool

const (
	// RegisterIntenclrFieldCcaidleEnumDisabled Read: Disabled
	RegisterIntenclrFieldCcaidleEnumDisabled RegisterIntenclrFieldCcaidleEnumType = false

	// RegisterIntenclrFieldCcaidleEnumEnabled Read: Enabled
	RegisterIntenclrFieldCcaidleEnumEnabled RegisterIntenclrFieldCcaidleEnumType = true

	// RegisterIntenclrFieldCcaidleEnumClear Disable
	RegisterIntenclrFieldCcaidleEnumClear RegisterIntenclrFieldCcaidleEnumType = true

	RegisterIntenclrFieldCcaidleShift = 17
	RegisterIntenclrFieldCcaidleMask  = 0x20000
)

// GetCcaidle Write '1' to disable interrupt for event CCAIDLE
func (r *RegisterIntenclrType) GetCcaidle() RegisterIntenclrFieldCcaidleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCcaidleMask) != 0
}

// SetCcaidle Write '1' to disable interrupt for event CCAIDLE
func (r *RegisterIntenclrType) SetCcaidle(value RegisterIntenclrFieldCcaidleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCcaidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCcaidleMask)
	}
}

type RegisterIntenclrFieldCcabusyEnumType bool

const (
	// RegisterIntenclrFieldCcabusyEnumDisabled Read: Disabled
	RegisterIntenclrFieldCcabusyEnumDisabled RegisterIntenclrFieldCcabusyEnumType = false

	// RegisterIntenclrFieldCcabusyEnumEnabled Read: Enabled
	RegisterIntenclrFieldCcabusyEnumEnabled RegisterIntenclrFieldCcabusyEnumType = true

	// RegisterIntenclrFieldCcabusyEnumClear Disable
	RegisterIntenclrFieldCcabusyEnumClear RegisterIntenclrFieldCcabusyEnumType = true

	RegisterIntenclrFieldCcabusyShift = 18
	RegisterIntenclrFieldCcabusyMask  = 0x40000
)

// GetCcabusy Write '1' to disable interrupt for event CCABUSY
func (r *RegisterIntenclrType) GetCcabusy() RegisterIntenclrFieldCcabusyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCcabusyMask) != 0
}

// SetCcabusy Write '1' to disable interrupt for event CCABUSY
func (r *RegisterIntenclrType) SetCcabusy(value RegisterIntenclrFieldCcabusyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCcabusyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCcabusyMask)
	}
}

type RegisterIntenclrFieldCcastoppedEnumType bool

const (
	// RegisterIntenclrFieldCcastoppedEnumDisabled Read: Disabled
	RegisterIntenclrFieldCcastoppedEnumDisabled RegisterIntenclrFieldCcastoppedEnumType = false

	// RegisterIntenclrFieldCcastoppedEnumEnabled Read: Enabled
	RegisterIntenclrFieldCcastoppedEnumEnabled RegisterIntenclrFieldCcastoppedEnumType = true

	// RegisterIntenclrFieldCcastoppedEnumClear Disable
	RegisterIntenclrFieldCcastoppedEnumClear RegisterIntenclrFieldCcastoppedEnumType = true

	RegisterIntenclrFieldCcastoppedShift = 19
	RegisterIntenclrFieldCcastoppedMask  = 0x80000
)

// GetCcastopped Write '1' to disable interrupt for event CCASTOPPED
func (r *RegisterIntenclrType) GetCcastopped() RegisterIntenclrFieldCcastoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCcastoppedMask) != 0
}

// SetCcastopped Write '1' to disable interrupt for event CCASTOPPED
func (r *RegisterIntenclrType) SetCcastopped(value RegisterIntenclrFieldCcastoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCcastoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCcastoppedMask)
	}
}

type RegisterIntenclrFieldRateboostEnumType bool

const (
	// RegisterIntenclrFieldRateboostEnumDisabled Read: Disabled
	RegisterIntenclrFieldRateboostEnumDisabled RegisterIntenclrFieldRateboostEnumType = false

	// RegisterIntenclrFieldRateboostEnumEnabled Read: Enabled
	RegisterIntenclrFieldRateboostEnumEnabled RegisterIntenclrFieldRateboostEnumType = true

	// RegisterIntenclrFieldRateboostEnumClear Disable
	RegisterIntenclrFieldRateboostEnumClear RegisterIntenclrFieldRateboostEnumType = true

	RegisterIntenclrFieldRateboostShift = 20
	RegisterIntenclrFieldRateboostMask  = 0x100000
)

// GetRateboost Write '1' to disable interrupt for event RATEBOOST
func (r *RegisterIntenclrType) GetRateboost() RegisterIntenclrFieldRateboostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRateboostMask) != 0
}

// SetRateboost Write '1' to disable interrupt for event RATEBOOST
func (r *RegisterIntenclrType) SetRateboost(value RegisterIntenclrFieldRateboostEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRateboostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRateboostMask)
	}
}

type RegisterIntenclrFieldTxreadyEnumType bool

const (
	// RegisterIntenclrFieldTxreadyEnumDisabled Read: Disabled
	RegisterIntenclrFieldTxreadyEnumDisabled RegisterIntenclrFieldTxreadyEnumType = false

	// RegisterIntenclrFieldTxreadyEnumEnabled Read: Enabled
	RegisterIntenclrFieldTxreadyEnumEnabled RegisterIntenclrFieldTxreadyEnumType = true

	// RegisterIntenclrFieldTxreadyEnumClear Disable
	RegisterIntenclrFieldTxreadyEnumClear RegisterIntenclrFieldTxreadyEnumType = true

	RegisterIntenclrFieldTxreadyShift = 21
	RegisterIntenclrFieldTxreadyMask  = 0x200000
)

// GetTxready Write '1' to disable interrupt for event TXREADY
func (r *RegisterIntenclrType) GetTxready() RegisterIntenclrFieldTxreadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTxreadyMask) != 0
}

// SetTxready Write '1' to disable interrupt for event TXREADY
func (r *RegisterIntenclrType) SetTxready(value RegisterIntenclrFieldTxreadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTxreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTxreadyMask)
	}
}

type RegisterIntenclrFieldRxreadyEnumType bool

const (
	// RegisterIntenclrFieldRxreadyEnumDisabled Read: Disabled
	RegisterIntenclrFieldRxreadyEnumDisabled RegisterIntenclrFieldRxreadyEnumType = false

	// RegisterIntenclrFieldRxreadyEnumEnabled Read: Enabled
	RegisterIntenclrFieldRxreadyEnumEnabled RegisterIntenclrFieldRxreadyEnumType = true

	// RegisterIntenclrFieldRxreadyEnumClear Disable
	RegisterIntenclrFieldRxreadyEnumClear RegisterIntenclrFieldRxreadyEnumType = true

	RegisterIntenclrFieldRxreadyShift = 22
	RegisterIntenclrFieldRxreadyMask  = 0x400000
)

// GetRxready Write '1' to disable interrupt for event RXREADY
func (r *RegisterIntenclrType) GetRxready() RegisterIntenclrFieldRxreadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxreadyMask) != 0
}

// SetRxready Write '1' to disable interrupt for event RXREADY
func (r *RegisterIntenclrType) SetRxready(value RegisterIntenclrFieldRxreadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxreadyMask)
	}
}

type RegisterIntenclrFieldMhrmatchEnumType bool

const (
	// RegisterIntenclrFieldMhrmatchEnumDisabled Read: Disabled
	RegisterIntenclrFieldMhrmatchEnumDisabled RegisterIntenclrFieldMhrmatchEnumType = false

	// RegisterIntenclrFieldMhrmatchEnumEnabled Read: Enabled
	RegisterIntenclrFieldMhrmatchEnumEnabled RegisterIntenclrFieldMhrmatchEnumType = true

	// RegisterIntenclrFieldMhrmatchEnumClear Disable
	RegisterIntenclrFieldMhrmatchEnumClear RegisterIntenclrFieldMhrmatchEnumType = true

	RegisterIntenclrFieldMhrmatchShift = 23
	RegisterIntenclrFieldMhrmatchMask  = 0x800000
)

// GetMhrmatch Write '1' to disable interrupt for event MHRMATCH
func (r *RegisterIntenclrType) GetMhrmatch() RegisterIntenclrFieldMhrmatchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldMhrmatchMask) != 0
}

// SetMhrmatch Write '1' to disable interrupt for event MHRMATCH
func (r *RegisterIntenclrType) SetMhrmatch(value RegisterIntenclrFieldMhrmatchEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldMhrmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldMhrmatchMask)
	}
}

type RegisterIntenclrFieldSyncEnumType bool

const (
	// RegisterIntenclrFieldSyncEnumDisabled Read: Disabled
	RegisterIntenclrFieldSyncEnumDisabled RegisterIntenclrFieldSyncEnumType = false

	// RegisterIntenclrFieldSyncEnumEnabled Read: Enabled
	RegisterIntenclrFieldSyncEnumEnabled RegisterIntenclrFieldSyncEnumType = true

	// RegisterIntenclrFieldSyncEnumClear Disable
	RegisterIntenclrFieldSyncEnumClear RegisterIntenclrFieldSyncEnumType = true

	RegisterIntenclrFieldSyncShift = 26
	RegisterIntenclrFieldSyncMask  = 0x4000000
)

// GetSync Write '1' to disable interrupt for event SYNC
func (r *RegisterIntenclrType) GetSync() RegisterIntenclrFieldSyncEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSyncMask) != 0
}

// SetSync Write '1' to disable interrupt for event SYNC
func (r *RegisterIntenclrType) SetSync(value RegisterIntenclrFieldSyncEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSyncMask)
	}
}

type RegisterIntenclrFieldPhyendEnumType bool

const (
	// RegisterIntenclrFieldPhyendEnumDisabled Read: Disabled
	RegisterIntenclrFieldPhyendEnumDisabled RegisterIntenclrFieldPhyendEnumType = false

	// RegisterIntenclrFieldPhyendEnumEnabled Read: Enabled
	RegisterIntenclrFieldPhyendEnumEnabled RegisterIntenclrFieldPhyendEnumType = true

	// RegisterIntenclrFieldPhyendEnumClear Disable
	RegisterIntenclrFieldPhyendEnumClear RegisterIntenclrFieldPhyendEnumType = true

	RegisterIntenclrFieldPhyendShift = 27
	RegisterIntenclrFieldPhyendMask  = 0x8000000
)

// GetPhyend Write '1' to disable interrupt for event PHYEND
func (r *RegisterIntenclrType) GetPhyend() RegisterIntenclrFieldPhyendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldPhyendMask) != 0
}

// SetPhyend Write '1' to disable interrupt for event PHYEND
func (r *RegisterIntenclrType) SetPhyend(value RegisterIntenclrFieldPhyendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldPhyendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldPhyendMask)
	}
}

// RegisterCrcstatusType CRC status
type RegisterCrcstatusType uint32

func (r *RegisterCrcstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrcstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrcstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrcstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrcstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCrcstatusFieldCrcstatusEnumType bool

const (
	// RegisterCrcstatusFieldCrcstatusEnumCrcerror Packet received with CRC error
	RegisterCrcstatusFieldCrcstatusEnumCrcerror RegisterCrcstatusFieldCrcstatusEnumType = false

	// RegisterCrcstatusFieldCrcstatusEnumCrcok Packet received with CRC ok
	RegisterCrcstatusFieldCrcstatusEnumCrcok RegisterCrcstatusFieldCrcstatusEnumType = true

	RegisterCrcstatusFieldCrcstatusShift = 0
	RegisterCrcstatusFieldCrcstatusMask  = 0x1
)

// GetCrcstatus CRC status of packet received
func (r *RegisterCrcstatusType) GetCrcstatus() RegisterCrcstatusFieldCrcstatusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrcstatusFieldCrcstatusMask) != 0
}

// RegisterRxmatchType Received address
type RegisterRxmatchType uint32

func (r *RegisterRxmatchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxmatchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxmatchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxmatchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxmatchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxmatchFieldRxmatchShift = 0
	RegisterRxmatchFieldRxmatchMask  = 0x7
)

// GetRxmatch Received address
func (r *RegisterRxmatchType) GetRxmatch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxmatchFieldRxmatchMask) >> RegisterRxmatchFieldRxmatchShift)
}

// RegisterRxcrcType CRC field of previously received packet
type RegisterRxcrcType uint32

func (r *RegisterRxcrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxcrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxcrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxcrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxcrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxcrcFieldRxcrcShift = 0
	RegisterRxcrcFieldRxcrcMask  = 0xffffff
)

// GetRxcrc CRC field of previously received packet
func (r *RegisterRxcrcType) GetRxcrc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxcrcFieldRxcrcMask) >> RegisterRxcrcFieldRxcrcShift)
}

// RegisterDaiType Device address match index
type RegisterDaiType uint32

func (r *RegisterDaiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDaiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDaiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDaiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDaiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDaiFieldDaiShift = 0
	RegisterDaiFieldDaiMask  = 0x7
)

// GetDai Device address match index
func (r *RegisterDaiType) GetDai() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDaiFieldDaiMask) >> RegisterDaiFieldDaiShift)
}

// RegisterPdustatType Payload status
type RegisterPdustatType uint32

func (r *RegisterPdustatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPdustatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPdustatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPdustatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPdustatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPdustatFieldPdustatEnumType bool

const (
	// RegisterPdustatFieldPdustatEnumLessthan Payload less than PCNF1.MAXLEN
	RegisterPdustatFieldPdustatEnumLessthan RegisterPdustatFieldPdustatEnumType = false

	// RegisterPdustatFieldPdustatEnumGreaterthan Payload greater than PCNF1.MAXLEN
	RegisterPdustatFieldPdustatEnumGreaterthan RegisterPdustatFieldPdustatEnumType = true

	RegisterPdustatFieldPdustatShift = 0
	RegisterPdustatFieldPdustatMask  = 0x1
)

// GetPdustat Status on payload length vs. PCNF1.MAXLEN
func (r *RegisterPdustatType) GetPdustat() RegisterPdustatFieldPdustatEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdustatFieldPdustatMask) != 0
}

type RegisterPdustatFieldCistatEnumType uint8

const (
	// RegisterPdustatFieldCistatEnumLr125kbit Frame is received at 125kbps
	RegisterPdustatFieldCistatEnumLr125kbit RegisterPdustatFieldCistatEnumType = 0x0

	// RegisterPdustatFieldCistatEnumLr500kbit Frame is received at 500kbps
	RegisterPdustatFieldCistatEnumLr500kbit RegisterPdustatFieldCistatEnumType = 0x1

	RegisterPdustatFieldCistatShift = 1
	RegisterPdustatFieldCistatMask  = 0x6
)

// GetCistat Status on what rate packet is received with in Long Range
func (r *RegisterPdustatType) GetCistat() RegisterPdustatFieldCistatEnumType {
	return RegisterPdustatFieldCistatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPdustatFieldCistatMask) >> RegisterPdustatFieldCistatShift)
}

// RegisterPacketptrType Packet pointer
type RegisterPacketptrType uint32

func (r *RegisterPacketptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPacketptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPacketptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPacketptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPacketptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPacketptrFieldPacketptrShift = 0
	RegisterPacketptrFieldPacketptrMask  = 0xffffffff
)

// GetPacketptr Packet pointer
func (r *RegisterPacketptrType) GetPacketptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPacketptrFieldPacketptrMask) >> RegisterPacketptrFieldPacketptrShift)
}

// SetPacketptr Packet pointer
func (r *RegisterPacketptrType) SetPacketptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPacketptrFieldPacketptrMask)|(uint32(value)<<RegisterPacketptrFieldPacketptrShift))
}

// RegisterFrequencyType Frequency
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

const (
	RegisterFrequencyFieldFrequencyShift = 0
	RegisterFrequencyFieldFrequencyMask  = 0x7f
)

// GetFrequency Radio channel frequency
func (r *RegisterFrequencyType) GetFrequency() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFrequencyFieldFrequencyMask) >> RegisterFrequencyFieldFrequencyShift)
}

// SetFrequency Radio channel frequency
func (r *RegisterFrequencyType) SetFrequency(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFrequencyFieldFrequencyMask)|(uint32(value)<<RegisterFrequencyFieldFrequencyShift))
}

type RegisterFrequencyFieldMapEnumType bool

const (
	// RegisterFrequencyFieldMapEnumDefault Channel map between 2400 MHZ .. 2500 MHz
	RegisterFrequencyFieldMapEnumDefault RegisterFrequencyFieldMapEnumType = false

	// RegisterFrequencyFieldMapEnumLow Channel map between 2360 MHZ .. 2460 MHz
	RegisterFrequencyFieldMapEnumLow RegisterFrequencyFieldMapEnumType = true

	RegisterFrequencyFieldMapShift = 8
	RegisterFrequencyFieldMapMask  = 0x100
)

// GetMap Channel map selection.
func (r *RegisterFrequencyType) GetMap() RegisterFrequencyFieldMapEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrequencyFieldMapMask) != 0
}

// SetMap Channel map selection.
func (r *RegisterFrequencyType) SetMap(value RegisterFrequencyFieldMapEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrequencyFieldMapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrequencyFieldMapMask)
	}
}

// RegisterTxpowerType Output power
type RegisterTxpowerType uint32

func (r *RegisterTxpowerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxpowerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxpowerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxpowerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxpowerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTxpowerFieldTxpowerEnumType uint8

const (
	// RegisterTxpowerFieldTxpowerEnumPos8dbm +8 dBm
	RegisterTxpowerFieldTxpowerEnumPos8dbm RegisterTxpowerFieldTxpowerEnumType = 0x8

	// RegisterTxpowerFieldTxpowerEnumPos7dbm +7 dBm
	RegisterTxpowerFieldTxpowerEnumPos7dbm RegisterTxpowerFieldTxpowerEnumType = 0x7

	// RegisterTxpowerFieldTxpowerEnumPos6dbm +6 dBm
	RegisterTxpowerFieldTxpowerEnumPos6dbm RegisterTxpowerFieldTxpowerEnumType = 0x6

	// RegisterTxpowerFieldTxpowerEnumPos5dbm +5 dBm
	RegisterTxpowerFieldTxpowerEnumPos5dbm RegisterTxpowerFieldTxpowerEnumType = 0x5

	// RegisterTxpowerFieldTxpowerEnumPos4dbm +4 dBm
	RegisterTxpowerFieldTxpowerEnumPos4dbm RegisterTxpowerFieldTxpowerEnumType = 0x4

	// RegisterTxpowerFieldTxpowerEnumPos3dbm +3 dBm
	RegisterTxpowerFieldTxpowerEnumPos3dbm RegisterTxpowerFieldTxpowerEnumType = 0x3

	// RegisterTxpowerFieldTxpowerEnumPos2dbm +2 dBm
	RegisterTxpowerFieldTxpowerEnumPos2dbm RegisterTxpowerFieldTxpowerEnumType = 0x2

	// RegisterTxpowerFieldTxpowerEnum0dbm 0 dBm
	RegisterTxpowerFieldTxpowerEnum0dbm RegisterTxpowerFieldTxpowerEnumType = 0x0

	// RegisterTxpowerFieldTxpowerEnumNeg4dbm -4 dBm
	RegisterTxpowerFieldTxpowerEnumNeg4dbm RegisterTxpowerFieldTxpowerEnumType = 0xfc

	// RegisterTxpowerFieldTxpowerEnumNeg8dbm -8 dBm
	RegisterTxpowerFieldTxpowerEnumNeg8dbm RegisterTxpowerFieldTxpowerEnumType = 0xf8

	// RegisterTxpowerFieldTxpowerEnumNeg12dbm -12 dBm
	RegisterTxpowerFieldTxpowerEnumNeg12dbm RegisterTxpowerFieldTxpowerEnumType = 0xf4

	// RegisterTxpowerFieldTxpowerEnumNeg16dbm -16 dBm
	RegisterTxpowerFieldTxpowerEnumNeg16dbm RegisterTxpowerFieldTxpowerEnumType = 0xf0

	// RegisterTxpowerFieldTxpowerEnumNeg20dbm -20 dBm
	RegisterTxpowerFieldTxpowerEnumNeg20dbm RegisterTxpowerFieldTxpowerEnumType = 0xec

	// RegisterTxpowerFieldTxpowerEnumNeg30dbm Deprecated enumerator - -40 dBm
	RegisterTxpowerFieldTxpowerEnumNeg30dbm RegisterTxpowerFieldTxpowerEnumType = 0xe2

	// RegisterTxpowerFieldTxpowerEnumNeg40dbm -40 dBm
	RegisterTxpowerFieldTxpowerEnumNeg40dbm RegisterTxpowerFieldTxpowerEnumType = 0xd8

	RegisterTxpowerFieldTxpowerShift = 0
	RegisterTxpowerFieldTxpowerMask  = 0xff
)

// GetTxpower RADIO output power
func (r *RegisterTxpowerType) GetTxpower() RegisterTxpowerFieldTxpowerEnumType {
	return RegisterTxpowerFieldTxpowerEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTxpowerFieldTxpowerMask) >> RegisterTxpowerFieldTxpowerShift)
}

// SetTxpower RADIO output power
func (r *RegisterTxpowerType) SetTxpower(value RegisterTxpowerFieldTxpowerEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpowerFieldTxpowerMask)|(uint32(value)<<RegisterTxpowerFieldTxpowerShift))
}

// RegisterModeType Data rate and modulation
type RegisterModeType uint32

func (r *RegisterModeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterModeFieldModeEnumType uint8

const (
	// RegisterModeFieldModeEnumNrf_1mbit 1 Mbit/s Nordic proprietary radio mode
	RegisterModeFieldModeEnumNrf_1mbit RegisterModeFieldModeEnumType = 0x0

	// RegisterModeFieldModeEnumNrf_2mbit 2 Mbit/s Nordic proprietary radio mode
	RegisterModeFieldModeEnumNrf_2mbit RegisterModeFieldModeEnumType = 0x1

	// RegisterModeFieldModeEnumBle_1mbit 1 Mbit/s BLE
	RegisterModeFieldModeEnumBle_1mbit RegisterModeFieldModeEnumType = 0x3

	// RegisterModeFieldModeEnumBle_2mbit 2 Mbit/s BLE
	RegisterModeFieldModeEnumBle_2mbit RegisterModeFieldModeEnumType = 0x4

	// RegisterModeFieldModeEnumBle_lr125kbit Long range 125 kbit/s TX, 125 kbit/s and 500 kbit/s RX
	RegisterModeFieldModeEnumBle_lr125kbit RegisterModeFieldModeEnumType = 0x5

	// RegisterModeFieldModeEnumBle_lr500kbit Long range 500 kbit/s TX, 125 kbit/s and 500 kbit/s RX
	RegisterModeFieldModeEnumBle_lr500kbit RegisterModeFieldModeEnumType = 0x6

	// RegisterModeFieldModeEnumIeee802154_250kbit IEEE 802.15.4-2006 250 kbit/s
	RegisterModeFieldModeEnumIeee802154_250kbit RegisterModeFieldModeEnumType = 0xf

	RegisterModeFieldModeShift = 0
	RegisterModeFieldModeMask  = 0xf
)

// GetMode Radio data rate and modulation setting. The radio supports frequency-shift keying (FSK) modulation.
func (r *RegisterModeType) GetMode() RegisterModeFieldModeEnumType {
	return RegisterModeFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode Radio data rate and modulation setting. The radio supports frequency-shift keying (FSK) modulation.
func (r *RegisterModeType) SetMode(value RegisterModeFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

// RegisterPcnf0Type Packet configuration register 0
type RegisterPcnf0Type uint32

func (r *RegisterPcnf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPcnf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPcnf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPcnf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPcnf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPcnf0FieldLflenShift = 0
	RegisterPcnf0FieldLflenMask  = 0xf
)

// GetLflen Length on air of LENGTH field in number of bits.
func (r *RegisterPcnf0Type) GetLflen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcnf0FieldLflenMask) >> RegisterPcnf0FieldLflenShift)
}

// SetLflen Length on air of LENGTH field in number of bits.
func (r *RegisterPcnf0Type) SetLflen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPcnf0FieldLflenMask)|(uint32(value)<<RegisterPcnf0FieldLflenShift))
}

const (
	RegisterPcnf0FieldS0lenShift = 8
	RegisterPcnf0FieldS0lenMask  = 0x100
)

// GetS0len Length on air of S0 field in number of bytes.
func (r *RegisterPcnf0Type) GetS0len() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcnf0FieldS0lenMask) != 0
}

// SetS0len Length on air of S0 field in number of bytes.
func (r *RegisterPcnf0Type) SetS0len(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcnf0FieldS0lenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcnf0FieldS0lenMask)
	}
}

const (
	RegisterPcnf0FieldS1lenShift = 16
	RegisterPcnf0FieldS1lenMask  = 0xf0000
)

// GetS1len Length on air of S1 field in number of bits.
func (r *RegisterPcnf0Type) GetS1len() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcnf0FieldS1lenMask) >> RegisterPcnf0FieldS1lenShift)
}

// SetS1len Length on air of S1 field in number of bits.
func (r *RegisterPcnf0Type) SetS1len(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPcnf0FieldS1lenMask)|(uint32(value)<<RegisterPcnf0FieldS1lenShift))
}

type RegisterPcnf0FieldS1inclEnumType bool

const (
	// RegisterPcnf0FieldS1inclEnumAutomatic Include S1 field in RAM only if S1LEN &gt; 0
	RegisterPcnf0FieldS1inclEnumAutomatic RegisterPcnf0FieldS1inclEnumType = false

	// RegisterPcnf0FieldS1inclEnumInclude Always include S1 field in RAM independent of S1LEN
	RegisterPcnf0FieldS1inclEnumInclude RegisterPcnf0FieldS1inclEnumType = true

	RegisterPcnf0FieldS1inclShift = 20
	RegisterPcnf0FieldS1inclMask  = 0x100000
)

// GetS1incl Include or exclude S1 field in RAM
func (r *RegisterPcnf0Type) GetS1incl() RegisterPcnf0FieldS1inclEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcnf0FieldS1inclMask) != 0
}

// SetS1incl Include or exclude S1 field in RAM
func (r *RegisterPcnf0Type) SetS1incl(value RegisterPcnf0FieldS1inclEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcnf0FieldS1inclMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcnf0FieldS1inclMask)
	}
}

const (
	RegisterPcnf0FieldCilenShift = 22
	RegisterPcnf0FieldCilenMask  = 0xc00000
)

// GetCilen Length of code indicator - long range
func (r *RegisterPcnf0Type) GetCilen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcnf0FieldCilenMask) >> RegisterPcnf0FieldCilenShift)
}

// SetCilen Length of code indicator - long range
func (r *RegisterPcnf0Type) SetCilen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPcnf0FieldCilenMask)|(uint32(value)<<RegisterPcnf0FieldCilenShift))
}

type RegisterPcnf0FieldPlenEnumType uint8

const (
	// RegisterPcnf0FieldPlenEnum8bit 8-bit preamble
	RegisterPcnf0FieldPlenEnum8bit RegisterPcnf0FieldPlenEnumType = 0x0

	// RegisterPcnf0FieldPlenEnum16bit 16-bit preamble
	RegisterPcnf0FieldPlenEnum16bit RegisterPcnf0FieldPlenEnumType = 0x1

	// RegisterPcnf0FieldPlenEnum32bitzero 32-bit zero preamble - used for IEEE 802.15.4
	RegisterPcnf0FieldPlenEnum32bitzero RegisterPcnf0FieldPlenEnumType = 0x2

	// RegisterPcnf0FieldPlenEnumLongrange Preamble - used for BLE long range
	RegisterPcnf0FieldPlenEnumLongrange RegisterPcnf0FieldPlenEnumType = 0x3

	RegisterPcnf0FieldPlenShift = 24
	RegisterPcnf0FieldPlenMask  = 0x3000000
)

// GetPlen Length of preamble on air. Decision point: TASKS_START task
func (r *RegisterPcnf0Type) GetPlen() RegisterPcnf0FieldPlenEnumType {
	return RegisterPcnf0FieldPlenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPcnf0FieldPlenMask) >> RegisterPcnf0FieldPlenShift)
}

// SetPlen Length of preamble on air. Decision point: TASKS_START task
func (r *RegisterPcnf0Type) SetPlen(value RegisterPcnf0FieldPlenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPcnf0FieldPlenMask)|(uint32(value)<<RegisterPcnf0FieldPlenShift))
}

type RegisterPcnf0FieldCrcincEnumType bool

const (
	// RegisterPcnf0FieldCrcincEnumExclude LENGTH does not contain CRC
	RegisterPcnf0FieldCrcincEnumExclude RegisterPcnf0FieldCrcincEnumType = false

	// RegisterPcnf0FieldCrcincEnumInclude LENGTH includes CRC
	RegisterPcnf0FieldCrcincEnumInclude RegisterPcnf0FieldCrcincEnumType = true

	RegisterPcnf0FieldCrcincShift = 26
	RegisterPcnf0FieldCrcincMask  = 0x4000000
)

// GetCrcinc Indicates if LENGTH field contains CRC or not
func (r *RegisterPcnf0Type) GetCrcinc() RegisterPcnf0FieldCrcincEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcnf0FieldCrcincMask) != 0
}

// SetCrcinc Indicates if LENGTH field contains CRC or not
func (r *RegisterPcnf0Type) SetCrcinc(value RegisterPcnf0FieldCrcincEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcnf0FieldCrcincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcnf0FieldCrcincMask)
	}
}

const (
	RegisterPcnf0FieldTermlenShift = 29
	RegisterPcnf0FieldTermlenMask  = 0x60000000
)

// GetTermlen Length of TERM field in Long Range operation
func (r *RegisterPcnf0Type) GetTermlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcnf0FieldTermlenMask) >> RegisterPcnf0FieldTermlenShift)
}

// SetTermlen Length of TERM field in Long Range operation
func (r *RegisterPcnf0Type) SetTermlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPcnf0FieldTermlenMask)|(uint32(value)<<RegisterPcnf0FieldTermlenShift))
}

// RegisterPcnf1Type Packet configuration register 1
type RegisterPcnf1Type uint32

func (r *RegisterPcnf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPcnf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPcnf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPcnf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPcnf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPcnf1FieldMaxlenShift = 0
	RegisterPcnf1FieldMaxlenMask  = 0xff
)

// GetMaxlen Maximum length of packet payload. If the packet payload is larger than MAXLEN, the radio will truncate the payload to MAXLEN.
func (r *RegisterPcnf1Type) GetMaxlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcnf1FieldMaxlenMask) >> RegisterPcnf1FieldMaxlenShift)
}

// SetMaxlen Maximum length of packet payload. If the packet payload is larger than MAXLEN, the radio will truncate the payload to MAXLEN.
func (r *RegisterPcnf1Type) SetMaxlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPcnf1FieldMaxlenMask)|(uint32(value)<<RegisterPcnf1FieldMaxlenShift))
}

const (
	RegisterPcnf1FieldStatlenShift = 8
	RegisterPcnf1FieldStatlenMask  = 0xff00
)

// GetStatlen Static length in number of bytes
func (r *RegisterPcnf1Type) GetStatlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcnf1FieldStatlenMask) >> RegisterPcnf1FieldStatlenShift)
}

// SetStatlen Static length in number of bytes
func (r *RegisterPcnf1Type) SetStatlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPcnf1FieldStatlenMask)|(uint32(value)<<RegisterPcnf1FieldStatlenShift))
}

const (
	RegisterPcnf1FieldBalenShift = 16
	RegisterPcnf1FieldBalenMask  = 0x70000
)

// GetBalen Base address length in number of bytes
func (r *RegisterPcnf1Type) GetBalen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcnf1FieldBalenMask) >> RegisterPcnf1FieldBalenShift)
}

// SetBalen Base address length in number of bytes
func (r *RegisterPcnf1Type) SetBalen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPcnf1FieldBalenMask)|(uint32(value)<<RegisterPcnf1FieldBalenShift))
}

type RegisterPcnf1FieldEndianEnumType bool

const (
	// RegisterPcnf1FieldEndianEnumLittle Least significant bit on air first
	RegisterPcnf1FieldEndianEnumLittle RegisterPcnf1FieldEndianEnumType = false

	// RegisterPcnf1FieldEndianEnumBig Most significant bit on air first
	RegisterPcnf1FieldEndianEnumBig RegisterPcnf1FieldEndianEnumType = true

	RegisterPcnf1FieldEndianShift = 24
	RegisterPcnf1FieldEndianMask  = 0x1000000
)

// GetEndian On air endianness of packet, this applies to the S0, LENGTH, S1 and the PAYLOAD fields.
func (r *RegisterPcnf1Type) GetEndian() RegisterPcnf1FieldEndianEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcnf1FieldEndianMask) != 0
}

// SetEndian On air endianness of packet, this applies to the S0, LENGTH, S1 and the PAYLOAD fields.
func (r *RegisterPcnf1Type) SetEndian(value RegisterPcnf1FieldEndianEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcnf1FieldEndianMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcnf1FieldEndianMask)
	}
}

type RegisterPcnf1FieldWhiteenEnumType bool

const (
	// RegisterPcnf1FieldWhiteenEnumDisabled Disable
	RegisterPcnf1FieldWhiteenEnumDisabled RegisterPcnf1FieldWhiteenEnumType = false

	// RegisterPcnf1FieldWhiteenEnumEnabled Enable
	RegisterPcnf1FieldWhiteenEnumEnabled RegisterPcnf1FieldWhiteenEnumType = true

	RegisterPcnf1FieldWhiteenShift = 25
	RegisterPcnf1FieldWhiteenMask  = 0x2000000
)

// GetWhiteen Enable or disable packet whitening
func (r *RegisterPcnf1Type) GetWhiteen() RegisterPcnf1FieldWhiteenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcnf1FieldWhiteenMask) != 0
}

// SetWhiteen Enable or disable packet whitening
func (r *RegisterPcnf1Type) SetWhiteen(value RegisterPcnf1FieldWhiteenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcnf1FieldWhiteenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcnf1FieldWhiteenMask)
	}
}

// RegisterBase0Type Base address 0
type RegisterBase0Type uint32

func (r *RegisterBase0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBase0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBase0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBase0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBase0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBase0FieldBase0Shift = 0
	RegisterBase0FieldBase0Mask  = 0xffffffff
)

// GetBase0 Base address 0
func (r *RegisterBase0Type) GetBase0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBase0FieldBase0Mask) >> RegisterBase0FieldBase0Shift)
}

// SetBase0 Base address 0
func (r *RegisterBase0Type) SetBase0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBase0FieldBase0Mask)|(uint32(value)<<RegisterBase0FieldBase0Shift))
}

// RegisterBase1Type Base address 1
type RegisterBase1Type uint32

func (r *RegisterBase1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBase1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBase1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBase1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBase1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBase1FieldBase1Shift = 0
	RegisterBase1FieldBase1Mask  = 0xffffffff
)

// GetBase1 Base address 1
func (r *RegisterBase1Type) GetBase1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBase1FieldBase1Mask) >> RegisterBase1FieldBase1Shift)
}

// SetBase1 Base address 1
func (r *RegisterBase1Type) SetBase1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBase1FieldBase1Mask)|(uint32(value)<<RegisterBase1FieldBase1Shift))
}

// RegisterPrefix0Type Prefixes bytes for logical addresses 0-3
type RegisterPrefix0Type uint32

func (r *RegisterPrefix0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrefix0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrefix0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrefix0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrefix0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrefix0FieldAp0Shift = 0
	RegisterPrefix0FieldAp0Mask  = 0xff
)

// GetAp0 Address prefix 0.
func (r *RegisterPrefix0Type) GetAp0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrefix0FieldAp0Mask) >> RegisterPrefix0FieldAp0Shift)
}

// SetAp0 Address prefix 0.
func (r *RegisterPrefix0Type) SetAp0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrefix0FieldAp0Mask)|(uint32(value)<<RegisterPrefix0FieldAp0Shift))
}

const (
	RegisterPrefix0FieldAp1Shift = 8
	RegisterPrefix0FieldAp1Mask  = 0xff00
)

// GetAp1 Address prefix 1.
func (r *RegisterPrefix0Type) GetAp1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrefix0FieldAp1Mask) >> RegisterPrefix0FieldAp1Shift)
}

// SetAp1 Address prefix 1.
func (r *RegisterPrefix0Type) SetAp1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrefix0FieldAp1Mask)|(uint32(value)<<RegisterPrefix0FieldAp1Shift))
}

const (
	RegisterPrefix0FieldAp2Shift = 16
	RegisterPrefix0FieldAp2Mask  = 0xff0000
)

// GetAp2 Address prefix 2.
func (r *RegisterPrefix0Type) GetAp2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrefix0FieldAp2Mask) >> RegisterPrefix0FieldAp2Shift)
}

// SetAp2 Address prefix 2.
func (r *RegisterPrefix0Type) SetAp2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrefix0FieldAp2Mask)|(uint32(value)<<RegisterPrefix0FieldAp2Shift))
}

const (
	RegisterPrefix0FieldAp3Shift = 24
	RegisterPrefix0FieldAp3Mask  = 0xff000000
)

// GetAp3 Address prefix 3.
func (r *RegisterPrefix0Type) GetAp3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrefix0FieldAp3Mask) >> RegisterPrefix0FieldAp3Shift)
}

// SetAp3 Address prefix 3.
func (r *RegisterPrefix0Type) SetAp3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrefix0FieldAp3Mask)|(uint32(value)<<RegisterPrefix0FieldAp3Shift))
}

// RegisterPrefix1Type Prefixes bytes for logical addresses 4-7
type RegisterPrefix1Type uint32

func (r *RegisterPrefix1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrefix1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrefix1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrefix1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrefix1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrefix1FieldAp4Shift = 0
	RegisterPrefix1FieldAp4Mask  = 0xff
)

// GetAp4 Address prefix 4.
func (r *RegisterPrefix1Type) GetAp4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrefix1FieldAp4Mask) >> RegisterPrefix1FieldAp4Shift)
}

// SetAp4 Address prefix 4.
func (r *RegisterPrefix1Type) SetAp4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrefix1FieldAp4Mask)|(uint32(value)<<RegisterPrefix1FieldAp4Shift))
}

const (
	RegisterPrefix1FieldAp5Shift = 8
	RegisterPrefix1FieldAp5Mask  = 0xff00
)

// GetAp5 Address prefix 5.
func (r *RegisterPrefix1Type) GetAp5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrefix1FieldAp5Mask) >> RegisterPrefix1FieldAp5Shift)
}

// SetAp5 Address prefix 5.
func (r *RegisterPrefix1Type) SetAp5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrefix1FieldAp5Mask)|(uint32(value)<<RegisterPrefix1FieldAp5Shift))
}

const (
	RegisterPrefix1FieldAp6Shift = 16
	RegisterPrefix1FieldAp6Mask  = 0xff0000
)

// GetAp6 Address prefix 6.
func (r *RegisterPrefix1Type) GetAp6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrefix1FieldAp6Mask) >> RegisterPrefix1FieldAp6Shift)
}

// SetAp6 Address prefix 6.
func (r *RegisterPrefix1Type) SetAp6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrefix1FieldAp6Mask)|(uint32(value)<<RegisterPrefix1FieldAp6Shift))
}

const (
	RegisterPrefix1FieldAp7Shift = 24
	RegisterPrefix1FieldAp7Mask  = 0xff000000
)

// GetAp7 Address prefix 7.
func (r *RegisterPrefix1Type) GetAp7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrefix1FieldAp7Mask) >> RegisterPrefix1FieldAp7Shift)
}

// SetAp7 Address prefix 7.
func (r *RegisterPrefix1Type) SetAp7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrefix1FieldAp7Mask)|(uint32(value)<<RegisterPrefix1FieldAp7Shift))
}

// RegisterTxaddressType Transmit address select
type RegisterTxaddressType uint32

func (r *RegisterTxaddressType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxaddressType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxaddressType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxaddressType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxaddressType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxaddressFieldTxaddressShift = 0
	RegisterTxaddressFieldTxaddressMask  = 0x7
)

// GetTxaddress Transmit address select
func (r *RegisterTxaddressType) GetTxaddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxaddressFieldTxaddressMask) >> RegisterTxaddressFieldTxaddressShift)
}

// SetTxaddress Transmit address select
func (r *RegisterTxaddressType) SetTxaddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxaddressFieldTxaddressMask)|(uint32(value)<<RegisterTxaddressFieldTxaddressShift))
}

// RegisterRxaddressesType Receive address select
type RegisterRxaddressesType uint32

func (r *RegisterRxaddressesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxaddressesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxaddressesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxaddressesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxaddressesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRxaddressesFieldAddr0EnumType bool

const (
	// RegisterRxaddressesFieldAddr0EnumDisabled Disable
	RegisterRxaddressesFieldAddr0EnumDisabled RegisterRxaddressesFieldAddr0EnumType = false

	// RegisterRxaddressesFieldAddr0EnumEnabled Enable
	RegisterRxaddressesFieldAddr0EnumEnabled RegisterRxaddressesFieldAddr0EnumType = true

	RegisterRxaddressesFieldAddr0Shift = 0
	RegisterRxaddressesFieldAddr0Mask  = 0x1
)

// GetAddr0 Enable or disable reception on logical address 0.
func (r *RegisterRxaddressesType) GetAddr0() RegisterRxaddressesFieldAddr0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxaddressesFieldAddr0Mask) != 0
}

// SetAddr0 Enable or disable reception on logical address 0.
func (r *RegisterRxaddressesType) SetAddr0(value RegisterRxaddressesFieldAddr0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxaddressesFieldAddr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxaddressesFieldAddr0Mask)
	}
}

type RegisterRxaddressesFieldAddr1EnumType bool

const (
	// RegisterRxaddressesFieldAddr1EnumDisabled Disable
	RegisterRxaddressesFieldAddr1EnumDisabled RegisterRxaddressesFieldAddr1EnumType = false

	// RegisterRxaddressesFieldAddr1EnumEnabled Enable
	RegisterRxaddressesFieldAddr1EnumEnabled RegisterRxaddressesFieldAddr1EnumType = true

	RegisterRxaddressesFieldAddr1Shift = 1
	RegisterRxaddressesFieldAddr1Mask  = 0x2
)

// GetAddr1 Enable or disable reception on logical address 1.
func (r *RegisterRxaddressesType) GetAddr1() RegisterRxaddressesFieldAddr1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxaddressesFieldAddr1Mask) != 0
}

// SetAddr1 Enable or disable reception on logical address 1.
func (r *RegisterRxaddressesType) SetAddr1(value RegisterRxaddressesFieldAddr1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxaddressesFieldAddr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxaddressesFieldAddr1Mask)
	}
}

type RegisterRxaddressesFieldAddr2EnumType bool

const (
	// RegisterRxaddressesFieldAddr2EnumDisabled Disable
	RegisterRxaddressesFieldAddr2EnumDisabled RegisterRxaddressesFieldAddr2EnumType = false

	// RegisterRxaddressesFieldAddr2EnumEnabled Enable
	RegisterRxaddressesFieldAddr2EnumEnabled RegisterRxaddressesFieldAddr2EnumType = true

	RegisterRxaddressesFieldAddr2Shift = 2
	RegisterRxaddressesFieldAddr2Mask  = 0x4
)

// GetAddr2 Enable or disable reception on logical address 2.
func (r *RegisterRxaddressesType) GetAddr2() RegisterRxaddressesFieldAddr2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxaddressesFieldAddr2Mask) != 0
}

// SetAddr2 Enable or disable reception on logical address 2.
func (r *RegisterRxaddressesType) SetAddr2(value RegisterRxaddressesFieldAddr2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxaddressesFieldAddr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxaddressesFieldAddr2Mask)
	}
}

type RegisterRxaddressesFieldAddr3EnumType bool

const (
	// RegisterRxaddressesFieldAddr3EnumDisabled Disable
	RegisterRxaddressesFieldAddr3EnumDisabled RegisterRxaddressesFieldAddr3EnumType = false

	// RegisterRxaddressesFieldAddr3EnumEnabled Enable
	RegisterRxaddressesFieldAddr3EnumEnabled RegisterRxaddressesFieldAddr3EnumType = true

	RegisterRxaddressesFieldAddr3Shift = 3
	RegisterRxaddressesFieldAddr3Mask  = 0x8
)

// GetAddr3 Enable or disable reception on logical address 3.
func (r *RegisterRxaddressesType) GetAddr3() RegisterRxaddressesFieldAddr3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxaddressesFieldAddr3Mask) != 0
}

// SetAddr3 Enable or disable reception on logical address 3.
func (r *RegisterRxaddressesType) SetAddr3(value RegisterRxaddressesFieldAddr3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxaddressesFieldAddr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxaddressesFieldAddr3Mask)
	}
}

type RegisterRxaddressesFieldAddr4EnumType bool

const (
	// RegisterRxaddressesFieldAddr4EnumDisabled Disable
	RegisterRxaddressesFieldAddr4EnumDisabled RegisterRxaddressesFieldAddr4EnumType = false

	// RegisterRxaddressesFieldAddr4EnumEnabled Enable
	RegisterRxaddressesFieldAddr4EnumEnabled RegisterRxaddressesFieldAddr4EnumType = true

	RegisterRxaddressesFieldAddr4Shift = 4
	RegisterRxaddressesFieldAddr4Mask  = 0x10
)

// GetAddr4 Enable or disable reception on logical address 4.
func (r *RegisterRxaddressesType) GetAddr4() RegisterRxaddressesFieldAddr4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxaddressesFieldAddr4Mask) != 0
}

// SetAddr4 Enable or disable reception on logical address 4.
func (r *RegisterRxaddressesType) SetAddr4(value RegisterRxaddressesFieldAddr4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxaddressesFieldAddr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxaddressesFieldAddr4Mask)
	}
}

type RegisterRxaddressesFieldAddr5EnumType bool

const (
	// RegisterRxaddressesFieldAddr5EnumDisabled Disable
	RegisterRxaddressesFieldAddr5EnumDisabled RegisterRxaddressesFieldAddr5EnumType = false

	// RegisterRxaddressesFieldAddr5EnumEnabled Enable
	RegisterRxaddressesFieldAddr5EnumEnabled RegisterRxaddressesFieldAddr5EnumType = true

	RegisterRxaddressesFieldAddr5Shift = 5
	RegisterRxaddressesFieldAddr5Mask  = 0x20
)

// GetAddr5 Enable or disable reception on logical address 5.
func (r *RegisterRxaddressesType) GetAddr5() RegisterRxaddressesFieldAddr5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxaddressesFieldAddr5Mask) != 0
}

// SetAddr5 Enable or disable reception on logical address 5.
func (r *RegisterRxaddressesType) SetAddr5(value RegisterRxaddressesFieldAddr5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxaddressesFieldAddr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxaddressesFieldAddr5Mask)
	}
}

type RegisterRxaddressesFieldAddr6EnumType bool

const (
	// RegisterRxaddressesFieldAddr6EnumDisabled Disable
	RegisterRxaddressesFieldAddr6EnumDisabled RegisterRxaddressesFieldAddr6EnumType = false

	// RegisterRxaddressesFieldAddr6EnumEnabled Enable
	RegisterRxaddressesFieldAddr6EnumEnabled RegisterRxaddressesFieldAddr6EnumType = true

	RegisterRxaddressesFieldAddr6Shift = 6
	RegisterRxaddressesFieldAddr6Mask  = 0x40
)

// GetAddr6 Enable or disable reception on logical address 6.
func (r *RegisterRxaddressesType) GetAddr6() RegisterRxaddressesFieldAddr6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxaddressesFieldAddr6Mask) != 0
}

// SetAddr6 Enable or disable reception on logical address 6.
func (r *RegisterRxaddressesType) SetAddr6(value RegisterRxaddressesFieldAddr6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxaddressesFieldAddr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxaddressesFieldAddr6Mask)
	}
}

type RegisterRxaddressesFieldAddr7EnumType bool

const (
	// RegisterRxaddressesFieldAddr7EnumDisabled Disable
	RegisterRxaddressesFieldAddr7EnumDisabled RegisterRxaddressesFieldAddr7EnumType = false

	// RegisterRxaddressesFieldAddr7EnumEnabled Enable
	RegisterRxaddressesFieldAddr7EnumEnabled RegisterRxaddressesFieldAddr7EnumType = true

	RegisterRxaddressesFieldAddr7Shift = 7
	RegisterRxaddressesFieldAddr7Mask  = 0x80
)

// GetAddr7 Enable or disable reception on logical address 7.
func (r *RegisterRxaddressesType) GetAddr7() RegisterRxaddressesFieldAddr7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxaddressesFieldAddr7Mask) != 0
}

// SetAddr7 Enable or disable reception on logical address 7.
func (r *RegisterRxaddressesType) SetAddr7(value RegisterRxaddressesFieldAddr7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxaddressesFieldAddr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxaddressesFieldAddr7Mask)
	}
}

// RegisterCrccnfType CRC configuration
type RegisterCrccnfType uint32

func (r *RegisterCrccnfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrccnfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrccnfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrccnfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrccnfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCrccnfFieldLenEnumType uint8

const (
	// RegisterCrccnfFieldLenEnumDisabled CRC length is zero and CRC calculation is disabled
	RegisterCrccnfFieldLenEnumDisabled RegisterCrccnfFieldLenEnumType = 0x0

	// RegisterCrccnfFieldLenEnumOne CRC length is one byte and CRC calculation is enabled
	RegisterCrccnfFieldLenEnumOne RegisterCrccnfFieldLenEnumType = 0x1

	// RegisterCrccnfFieldLenEnumTwo CRC length is two bytes and CRC calculation is enabled
	RegisterCrccnfFieldLenEnumTwo RegisterCrccnfFieldLenEnumType = 0x2

	// RegisterCrccnfFieldLenEnumThree CRC length is three bytes and CRC calculation is enabled
	RegisterCrccnfFieldLenEnumThree RegisterCrccnfFieldLenEnumType = 0x3

	RegisterCrccnfFieldLenShift = 0
	RegisterCrccnfFieldLenMask  = 0x3
)

// GetLen CRC length in number of bytes.
func (r *RegisterCrccnfType) GetLen() RegisterCrccnfFieldLenEnumType {
	return RegisterCrccnfFieldLenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCrccnfFieldLenMask) >> RegisterCrccnfFieldLenShift)
}

// SetLen CRC length in number of bytes.
func (r *RegisterCrccnfType) SetLen(value RegisterCrccnfFieldLenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrccnfFieldLenMask)|(uint32(value)<<RegisterCrccnfFieldLenShift))
}

type RegisterCrccnfFieldSkipaddrEnumType uint8

const (
	// RegisterCrccnfFieldSkipaddrEnumInclude CRC calculation includes address field
	RegisterCrccnfFieldSkipaddrEnumInclude RegisterCrccnfFieldSkipaddrEnumType = 0x0

	// RegisterCrccnfFieldSkipaddrEnumSkip CRC calculation does not include address field. The CRC calculation will start at the first byte after the address.
	RegisterCrccnfFieldSkipaddrEnumSkip RegisterCrccnfFieldSkipaddrEnumType = 0x1

	// RegisterCrccnfFieldSkipaddrEnumIeee802154 CRC calculation as per 802.15.4 standard. Starting at first byte after length field.
	RegisterCrccnfFieldSkipaddrEnumIeee802154 RegisterCrccnfFieldSkipaddrEnumType = 0x2

	RegisterCrccnfFieldSkipaddrShift = 8
	RegisterCrccnfFieldSkipaddrMask  = 0x300
)

// GetSkipaddr Include or exclude packet address field out of CRC calculation.
func (r *RegisterCrccnfType) GetSkipaddr() RegisterCrccnfFieldSkipaddrEnumType {
	return RegisterCrccnfFieldSkipaddrEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCrccnfFieldSkipaddrMask) >> RegisterCrccnfFieldSkipaddrShift)
}

// SetSkipaddr Include or exclude packet address field out of CRC calculation.
func (r *RegisterCrccnfType) SetSkipaddr(value RegisterCrccnfFieldSkipaddrEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrccnfFieldSkipaddrMask)|(uint32(value)<<RegisterCrccnfFieldSkipaddrShift))
}

// RegisterCrcpolyType CRC polynomial
type RegisterCrcpolyType uint32

func (r *RegisterCrcpolyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrcpolyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrcpolyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrcpolyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrcpolyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrcpolyFieldCrcpolyShift = 0
	RegisterCrcpolyFieldCrcpolyMask  = 0xffffff
)

// GetCrcpoly CRC polynomial
func (r *RegisterCrcpolyType) GetCrcpoly() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrcpolyFieldCrcpolyMask) >> RegisterCrcpolyFieldCrcpolyShift)
}

// SetCrcpoly CRC polynomial
func (r *RegisterCrcpolyType) SetCrcpoly(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrcpolyFieldCrcpolyMask)|(uint32(value)<<RegisterCrcpolyFieldCrcpolyShift))
}

// RegisterCrcinitType CRC initial value
type RegisterCrcinitType uint32

func (r *RegisterCrcinitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrcinitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrcinitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrcinitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrcinitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrcinitFieldCrcinitShift = 0
	RegisterCrcinitFieldCrcinitMask  = 0xffffff
)

// GetCrcinit CRC initial value
func (r *RegisterCrcinitType) GetCrcinit() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrcinitFieldCrcinitMask) >> RegisterCrcinitFieldCrcinitShift)
}

// SetCrcinit CRC initial value
func (r *RegisterCrcinitType) SetCrcinit(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrcinitFieldCrcinitMask)|(uint32(value)<<RegisterCrcinitFieldCrcinitShift))
}

// RegisterTifsType Interframe spacing in us
type RegisterTifsType uint32

func (r *RegisterTifsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTifsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTifsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTifsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTifsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTifsFieldTifsShift = 0
	RegisterTifsFieldTifsMask  = 0x3ff
)

// GetTifs Interframe spacing in us
func (r *RegisterTifsType) GetTifs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTifsFieldTifsMask) >> RegisterTifsFieldTifsShift)
}

// SetTifs Interframe spacing in us
func (r *RegisterTifsType) SetTifs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTifsFieldTifsMask)|(uint32(value)<<RegisterTifsFieldTifsShift))
}

// RegisterRssisampleType RSSI sample
type RegisterRssisampleType uint32

func (r *RegisterRssisampleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRssisampleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRssisampleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRssisampleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRssisampleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRssisampleFieldRssisampleShift = 0
	RegisterRssisampleFieldRssisampleMask  = 0x7f
)

// GetRssisample RSSI sample
func (r *RegisterRssisampleType) GetRssisample() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRssisampleFieldRssisampleMask) >> RegisterRssisampleFieldRssisampleShift)
}

// RegisterStateType Current radio state
type RegisterStateType uint32

func (r *RegisterStateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterStateFieldStateEnumType uint8

const (
	// RegisterStateFieldStateEnumDisabled RADIO is in the Disabled state
	RegisterStateFieldStateEnumDisabled RegisterStateFieldStateEnumType = 0x0

	// RegisterStateFieldStateEnumRxru RADIO is in the RXRU state
	RegisterStateFieldStateEnumRxru RegisterStateFieldStateEnumType = 0x1

	// RegisterStateFieldStateEnumRxidle RADIO is in the RXIDLE state
	RegisterStateFieldStateEnumRxidle RegisterStateFieldStateEnumType = 0x2

	// RegisterStateFieldStateEnumRx RADIO is in the RX state
	RegisterStateFieldStateEnumRx RegisterStateFieldStateEnumType = 0x3

	// RegisterStateFieldStateEnumRxdisable RADIO is in the RXDISABLED state
	RegisterStateFieldStateEnumRxdisable RegisterStateFieldStateEnumType = 0x4

	// RegisterStateFieldStateEnumTxru RADIO is in the TXRU state
	RegisterStateFieldStateEnumTxru RegisterStateFieldStateEnumType = 0x9

	// RegisterStateFieldStateEnumTxidle RADIO is in the TXIDLE state
	RegisterStateFieldStateEnumTxidle RegisterStateFieldStateEnumType = 0xa

	// RegisterStateFieldStateEnumTx RADIO is in the TX state
	RegisterStateFieldStateEnumTx RegisterStateFieldStateEnumType = 0xb

	// RegisterStateFieldStateEnumTxdisable RADIO is in the TXDISABLED state
	RegisterStateFieldStateEnumTxdisable RegisterStateFieldStateEnumType = 0xc

	RegisterStateFieldStateShift = 0
	RegisterStateFieldStateMask  = 0xf
)

// GetState Current radio state
func (r *RegisterStateType) GetState() RegisterStateFieldStateEnumType {
	return RegisterStateFieldStateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldStateMask) >> RegisterStateFieldStateShift)
}

// RegisterDatawhiteivType Data whitening initial value
type RegisterDatawhiteivType uint32

func (r *RegisterDatawhiteivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDatawhiteivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDatawhiteivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDatawhiteivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDatawhiteivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDatawhiteivFieldDatawhiteivShift = 0
	RegisterDatawhiteivFieldDatawhiteivMask  = 0x7f
)

// GetDatawhiteiv Data whitening initial value. Bit 6 is hard-wired to '1', writing '0' to it has no effect, and it will always be read back and used by the device as '1'.
func (r *RegisterDatawhiteivType) GetDatawhiteiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDatawhiteivFieldDatawhiteivMask) >> RegisterDatawhiteivFieldDatawhiteivShift)
}

// SetDatawhiteiv Data whitening initial value. Bit 6 is hard-wired to '1', writing '0' to it has no effect, and it will always be read back and used by the device as '1'.
func (r *RegisterDatawhiteivType) SetDatawhiteiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDatawhiteivFieldDatawhiteivMask)|(uint32(value)<<RegisterDatawhiteivFieldDatawhiteivShift))
}

// RegisterBccType Bit counter compare
type RegisterBccType uint32

func (r *RegisterBccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBccFieldBccShift = 0
	RegisterBccFieldBccMask  = 0xffffffff
)

// GetBcc Bit counter compare
func (r *RegisterBccType) GetBcc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBccFieldBccMask) >> RegisterBccFieldBccShift)
}

// SetBcc Bit counter compare
func (r *RegisterBccType) SetBcc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBccFieldBccMask)|(uint32(value)<<RegisterBccFieldBccShift))
}

// RegisterDabType Description collection: Device address base segment n
type RegisterDabType uint32

func (r *RegisterDabType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDabType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDabType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDabType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDabType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDabFieldDabShift = 0
	RegisterDabFieldDabMask  = 0xffffffff
)

// GetDab Device address base segment n
func (r *RegisterDabType) GetDab() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDabFieldDabMask) >> RegisterDabFieldDabShift)
}

// SetDab Device address base segment n
func (r *RegisterDabType) SetDab(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDabFieldDabMask)|(uint32(value)<<RegisterDabFieldDabShift))
}

// RegisterDapType Description collection: Device address prefix n
type RegisterDapType uint32

func (r *RegisterDapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDapFieldDapShift = 0
	RegisterDapFieldDapMask  = 0xffff
)

// GetDap Device address prefix n
func (r *RegisterDapType) GetDap() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDapFieldDapMask) >> RegisterDapFieldDapShift)
}

// SetDap Device address prefix n
func (r *RegisterDapType) SetDap(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDapFieldDapMask)|(uint32(value)<<RegisterDapFieldDapShift))
}

// RegisterDacnfType Device address match configuration
type RegisterDacnfType uint32

func (r *RegisterDacnfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDacnfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDacnfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDacnfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDacnfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDacnfFieldEna0EnumType bool

const (
	// RegisterDacnfFieldEna0EnumDisabled Disabled
	RegisterDacnfFieldEna0EnumDisabled RegisterDacnfFieldEna0EnumType = false

	// RegisterDacnfFieldEna0EnumEnabled Enabled
	RegisterDacnfFieldEna0EnumEnabled RegisterDacnfFieldEna0EnumType = true

	RegisterDacnfFieldEna0Shift = 0
	RegisterDacnfFieldEna0Mask  = 0x1
)

// GetEna0 Enable or disable device address matching using device address 0
func (r *RegisterDacnfType) GetEna0() RegisterDacnfFieldEna0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldEna0Mask) != 0
}

// SetEna0 Enable or disable device address matching using device address 0
func (r *RegisterDacnfType) SetEna0(value RegisterDacnfFieldEna0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldEna0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldEna0Mask)
	}
}

type RegisterDacnfFieldEna1EnumType bool

const (
	// RegisterDacnfFieldEna1EnumDisabled Disabled
	RegisterDacnfFieldEna1EnumDisabled RegisterDacnfFieldEna1EnumType = false

	// RegisterDacnfFieldEna1EnumEnabled Enabled
	RegisterDacnfFieldEna1EnumEnabled RegisterDacnfFieldEna1EnumType = true

	RegisterDacnfFieldEna1Shift = 1
	RegisterDacnfFieldEna1Mask  = 0x2
)

// GetEna1 Enable or disable device address matching using device address 1
func (r *RegisterDacnfType) GetEna1() RegisterDacnfFieldEna1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldEna1Mask) != 0
}

// SetEna1 Enable or disable device address matching using device address 1
func (r *RegisterDacnfType) SetEna1(value RegisterDacnfFieldEna1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldEna1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldEna1Mask)
	}
}

type RegisterDacnfFieldEna2EnumType bool

const (
	// RegisterDacnfFieldEna2EnumDisabled Disabled
	RegisterDacnfFieldEna2EnumDisabled RegisterDacnfFieldEna2EnumType = false

	// RegisterDacnfFieldEna2EnumEnabled Enabled
	RegisterDacnfFieldEna2EnumEnabled RegisterDacnfFieldEna2EnumType = true

	RegisterDacnfFieldEna2Shift = 2
	RegisterDacnfFieldEna2Mask  = 0x4
)

// GetEna2 Enable or disable device address matching using device address 2
func (r *RegisterDacnfType) GetEna2() RegisterDacnfFieldEna2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldEna2Mask) != 0
}

// SetEna2 Enable or disable device address matching using device address 2
func (r *RegisterDacnfType) SetEna2(value RegisterDacnfFieldEna2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldEna2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldEna2Mask)
	}
}

type RegisterDacnfFieldEna3EnumType bool

const (
	// RegisterDacnfFieldEna3EnumDisabled Disabled
	RegisterDacnfFieldEna3EnumDisabled RegisterDacnfFieldEna3EnumType = false

	// RegisterDacnfFieldEna3EnumEnabled Enabled
	RegisterDacnfFieldEna3EnumEnabled RegisterDacnfFieldEna3EnumType = true

	RegisterDacnfFieldEna3Shift = 3
	RegisterDacnfFieldEna3Mask  = 0x8
)

// GetEna3 Enable or disable device address matching using device address 3
func (r *RegisterDacnfType) GetEna3() RegisterDacnfFieldEna3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldEna3Mask) != 0
}

// SetEna3 Enable or disable device address matching using device address 3
func (r *RegisterDacnfType) SetEna3(value RegisterDacnfFieldEna3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldEna3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldEna3Mask)
	}
}

type RegisterDacnfFieldEna4EnumType bool

const (
	// RegisterDacnfFieldEna4EnumDisabled Disabled
	RegisterDacnfFieldEna4EnumDisabled RegisterDacnfFieldEna4EnumType = false

	// RegisterDacnfFieldEna4EnumEnabled Enabled
	RegisterDacnfFieldEna4EnumEnabled RegisterDacnfFieldEna4EnumType = true

	RegisterDacnfFieldEna4Shift = 4
	RegisterDacnfFieldEna4Mask  = 0x10
)

// GetEna4 Enable or disable device address matching using device address 4
func (r *RegisterDacnfType) GetEna4() RegisterDacnfFieldEna4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldEna4Mask) != 0
}

// SetEna4 Enable or disable device address matching using device address 4
func (r *RegisterDacnfType) SetEna4(value RegisterDacnfFieldEna4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldEna4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldEna4Mask)
	}
}

type RegisterDacnfFieldEna5EnumType bool

const (
	// RegisterDacnfFieldEna5EnumDisabled Disabled
	RegisterDacnfFieldEna5EnumDisabled RegisterDacnfFieldEna5EnumType = false

	// RegisterDacnfFieldEna5EnumEnabled Enabled
	RegisterDacnfFieldEna5EnumEnabled RegisterDacnfFieldEna5EnumType = true

	RegisterDacnfFieldEna5Shift = 5
	RegisterDacnfFieldEna5Mask  = 0x20
)

// GetEna5 Enable or disable device address matching using device address 5
func (r *RegisterDacnfType) GetEna5() RegisterDacnfFieldEna5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldEna5Mask) != 0
}

// SetEna5 Enable or disable device address matching using device address 5
func (r *RegisterDacnfType) SetEna5(value RegisterDacnfFieldEna5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldEna5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldEna5Mask)
	}
}

type RegisterDacnfFieldEna6EnumType bool

const (
	// RegisterDacnfFieldEna6EnumDisabled Disabled
	RegisterDacnfFieldEna6EnumDisabled RegisterDacnfFieldEna6EnumType = false

	// RegisterDacnfFieldEna6EnumEnabled Enabled
	RegisterDacnfFieldEna6EnumEnabled RegisterDacnfFieldEna6EnumType = true

	RegisterDacnfFieldEna6Shift = 6
	RegisterDacnfFieldEna6Mask  = 0x40
)

// GetEna6 Enable or disable device address matching using device address 6
func (r *RegisterDacnfType) GetEna6() RegisterDacnfFieldEna6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldEna6Mask) != 0
}

// SetEna6 Enable or disable device address matching using device address 6
func (r *RegisterDacnfType) SetEna6(value RegisterDacnfFieldEna6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldEna6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldEna6Mask)
	}
}

type RegisterDacnfFieldEna7EnumType bool

const (
	// RegisterDacnfFieldEna7EnumDisabled Disabled
	RegisterDacnfFieldEna7EnumDisabled RegisterDacnfFieldEna7EnumType = false

	// RegisterDacnfFieldEna7EnumEnabled Enabled
	RegisterDacnfFieldEna7EnumEnabled RegisterDacnfFieldEna7EnumType = true

	RegisterDacnfFieldEna7Shift = 7
	RegisterDacnfFieldEna7Mask  = 0x80
)

// GetEna7 Enable or disable device address matching using device address 7
func (r *RegisterDacnfType) GetEna7() RegisterDacnfFieldEna7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldEna7Mask) != 0
}

// SetEna7 Enable or disable device address matching using device address 7
func (r *RegisterDacnfType) SetEna7(value RegisterDacnfFieldEna7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldEna7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldEna7Mask)
	}
}

const (
	RegisterDacnfFieldTxadd0Shift = 8
	RegisterDacnfFieldTxadd0Mask  = 0x100
)

// GetTxadd0 TxAdd for device address 0
func (r *RegisterDacnfType) GetTxadd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldTxadd0Mask) != 0
}

// SetTxadd0 TxAdd for device address 0
func (r *RegisterDacnfType) SetTxadd0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldTxadd0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldTxadd0Mask)
	}
}

const (
	RegisterDacnfFieldTxadd1Shift = 9
	RegisterDacnfFieldTxadd1Mask  = 0x200
)

// GetTxadd1 TxAdd for device address 1
func (r *RegisterDacnfType) GetTxadd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldTxadd1Mask) != 0
}

// SetTxadd1 TxAdd for device address 1
func (r *RegisterDacnfType) SetTxadd1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldTxadd1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldTxadd1Mask)
	}
}

const (
	RegisterDacnfFieldTxadd2Shift = 10
	RegisterDacnfFieldTxadd2Mask  = 0x400
)

// GetTxadd2 TxAdd for device address 2
func (r *RegisterDacnfType) GetTxadd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldTxadd2Mask) != 0
}

// SetTxadd2 TxAdd for device address 2
func (r *RegisterDacnfType) SetTxadd2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldTxadd2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldTxadd2Mask)
	}
}

const (
	RegisterDacnfFieldTxadd3Shift = 11
	RegisterDacnfFieldTxadd3Mask  = 0x800
)

// GetTxadd3 TxAdd for device address 3
func (r *RegisterDacnfType) GetTxadd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldTxadd3Mask) != 0
}

// SetTxadd3 TxAdd for device address 3
func (r *RegisterDacnfType) SetTxadd3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldTxadd3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldTxadd3Mask)
	}
}

const (
	RegisterDacnfFieldTxadd4Shift = 12
	RegisterDacnfFieldTxadd4Mask  = 0x1000
)

// GetTxadd4 TxAdd for device address 4
func (r *RegisterDacnfType) GetTxadd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldTxadd4Mask) != 0
}

// SetTxadd4 TxAdd for device address 4
func (r *RegisterDacnfType) SetTxadd4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldTxadd4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldTxadd4Mask)
	}
}

const (
	RegisterDacnfFieldTxadd5Shift = 13
	RegisterDacnfFieldTxadd5Mask  = 0x2000
)

// GetTxadd5 TxAdd for device address 5
func (r *RegisterDacnfType) GetTxadd5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldTxadd5Mask) != 0
}

// SetTxadd5 TxAdd for device address 5
func (r *RegisterDacnfType) SetTxadd5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldTxadd5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldTxadd5Mask)
	}
}

const (
	RegisterDacnfFieldTxadd6Shift = 14
	RegisterDacnfFieldTxadd6Mask  = 0x4000
)

// GetTxadd6 TxAdd for device address 6
func (r *RegisterDacnfType) GetTxadd6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldTxadd6Mask) != 0
}

// SetTxadd6 TxAdd for device address 6
func (r *RegisterDacnfType) SetTxadd6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldTxadd6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldTxadd6Mask)
	}
}

const (
	RegisterDacnfFieldTxadd7Shift = 15
	RegisterDacnfFieldTxadd7Mask  = 0x8000
)

// GetTxadd7 TxAdd for device address 7
func (r *RegisterDacnfType) GetTxadd7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacnfFieldTxadd7Mask) != 0
}

// SetTxadd7 TxAdd for device address 7
func (r *RegisterDacnfType) SetTxadd7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacnfFieldTxadd7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacnfFieldTxadd7Mask)
	}
}

// RegisterMhrmatchconfType Search pattern configuration
type RegisterMhrmatchconfType uint32

func (r *RegisterMhrmatchconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMhrmatchconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMhrmatchconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMhrmatchconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMhrmatchconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMhrmatchconfFieldMhrmatchconfShift = 0
	RegisterMhrmatchconfFieldMhrmatchconfMask  = 0xffffffff
)

// GetMhrmatchconf Search pattern configuration
func (r *RegisterMhrmatchconfType) GetMhrmatchconf() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMhrmatchconfFieldMhrmatchconfMask) >> RegisterMhrmatchconfFieldMhrmatchconfShift)
}

// SetMhrmatchconf Search pattern configuration
func (r *RegisterMhrmatchconfType) SetMhrmatchconf(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMhrmatchconfFieldMhrmatchconfMask)|(uint32(value)<<RegisterMhrmatchconfFieldMhrmatchconfShift))
}

// RegisterMhrmatchmasType Pattern mask
type RegisterMhrmatchmasType uint32

func (r *RegisterMhrmatchmasType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMhrmatchmasType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMhrmatchmasType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMhrmatchmasType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMhrmatchmasType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMhrmatchmasFieldMhrmatchmasShift = 0
	RegisterMhrmatchmasFieldMhrmatchmasMask  = 0xffffffff
)

// GetMhrmatchmas Pattern mask
func (r *RegisterMhrmatchmasType) GetMhrmatchmas() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMhrmatchmasFieldMhrmatchmasMask) >> RegisterMhrmatchmasFieldMhrmatchmasShift)
}

// SetMhrmatchmas Pattern mask
func (r *RegisterMhrmatchmasType) SetMhrmatchmas(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMhrmatchmasFieldMhrmatchmasMask)|(uint32(value)<<RegisterMhrmatchmasFieldMhrmatchmasShift))
}

// RegisterModecnf0Type Radio mode configuration register 0
type RegisterModecnf0Type uint32

func (r *RegisterModecnf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModecnf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModecnf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModecnf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModecnf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterModecnf0FieldRuEnumType bool

const (
	// RegisterModecnf0FieldRuEnumDefault Default ramp-up time (tRXEN and tTXEN), compatible with firmware written for nRF51
	RegisterModecnf0FieldRuEnumDefault RegisterModecnf0FieldRuEnumType = false

	// RegisterModecnf0FieldRuEnumFast Fast ramp-up (tRXEN,FAST and tTXEN,FAST), see electrical specification for more information
	RegisterModecnf0FieldRuEnumFast RegisterModecnf0FieldRuEnumType = true

	RegisterModecnf0FieldRuShift = 0
	RegisterModecnf0FieldRuMask  = 0x1
)

// GetRu Radio ramp-up time
func (r *RegisterModecnf0Type) GetRu() RegisterModecnf0FieldRuEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModecnf0FieldRuMask) != 0
}

// SetRu Radio ramp-up time
func (r *RegisterModecnf0Type) SetRu(value RegisterModecnf0FieldRuEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModecnf0FieldRuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModecnf0FieldRuMask)
	}
}

type RegisterModecnf0FieldDtxEnumType uint8

const (
	// RegisterModecnf0FieldDtxEnumB1 Transmit '1'
	RegisterModecnf0FieldDtxEnumB1 RegisterModecnf0FieldDtxEnumType = 0x0

	// RegisterModecnf0FieldDtxEnumB0 Transmit '0'
	RegisterModecnf0FieldDtxEnumB0 RegisterModecnf0FieldDtxEnumType = 0x1

	// RegisterModecnf0FieldDtxEnumCenter Transmit center frequency
	RegisterModecnf0FieldDtxEnumCenter RegisterModecnf0FieldDtxEnumType = 0x2

	RegisterModecnf0FieldDtxShift = 8
	RegisterModecnf0FieldDtxMask  = 0x300
)

// GetDtx Default TX value
func (r *RegisterModecnf0Type) GetDtx() RegisterModecnf0FieldDtxEnumType {
	return RegisterModecnf0FieldDtxEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterModecnf0FieldDtxMask) >> RegisterModecnf0FieldDtxShift)
}

// SetDtx Default TX value
func (r *RegisterModecnf0Type) SetDtx(value RegisterModecnf0FieldDtxEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModecnf0FieldDtxMask)|(uint32(value)<<RegisterModecnf0FieldDtxShift))
}

// RegisterSfdType IEEE 802.15.4 start of frame delimiter
type RegisterSfdType uint32

func (r *RegisterSfdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSfdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSfdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSfdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSfdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSfdFieldSfdShift = 0
	RegisterSfdFieldSfdMask  = 0xff
)

// GetSfd IEEE 802.15.4 start of frame delimiter
func (r *RegisterSfdType) GetSfd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSfdFieldSfdMask) >> RegisterSfdFieldSfdShift)
}

// SetSfd IEEE 802.15.4 start of frame delimiter
func (r *RegisterSfdType) SetSfd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSfdFieldSfdMask)|(uint32(value)<<RegisterSfdFieldSfdShift))
}

// RegisterEdcntType IEEE 802.15.4 energy detect loop count
type RegisterEdcntType uint32

func (r *RegisterEdcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdcntFieldEdcntShift = 0
	RegisterEdcntFieldEdcntMask  = 0x1fffff
)

// GetEdcnt IEEE 802.15.4 energy detect loop count
func (r *RegisterEdcntType) GetEdcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEdcntFieldEdcntMask) >> RegisterEdcntFieldEdcntShift)
}

// SetEdcnt IEEE 802.15.4 energy detect loop count
func (r *RegisterEdcntType) SetEdcnt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdcntFieldEdcntMask)|(uint32(value)<<RegisterEdcntFieldEdcntShift))
}

// RegisterEdsampleType IEEE 802.15.4 energy detect level
type RegisterEdsampleType uint32

func (r *RegisterEdsampleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdsampleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdsampleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdsampleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdsampleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdsampleFieldEdlvlShift = 0
	RegisterEdsampleFieldEdlvlMask  = 0xff
)

// GetEdlvl IEEE 802.15.4 energy detect level
func (r *RegisterEdsampleType) GetEdlvl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdsampleFieldEdlvlMask) >> RegisterEdsampleFieldEdlvlShift)
}

// SetEdlvl IEEE 802.15.4 energy detect level
func (r *RegisterEdsampleType) SetEdlvl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdsampleFieldEdlvlMask)|(uint32(value)<<RegisterEdsampleFieldEdlvlShift))
}

// RegisterCcactrlType IEEE 802.15.4 clear channel assessment control
type RegisterCcactrlType uint32

func (r *RegisterCcactrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcactrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcactrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcactrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcactrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCcactrlFieldCcamodeEnumType uint8

const (
	// RegisterCcactrlFieldCcamodeEnumEdmode Energy above threshold
	RegisterCcactrlFieldCcamodeEnumEdmode RegisterCcactrlFieldCcamodeEnumType = 0x0

	// RegisterCcactrlFieldCcamodeEnumCarriermode Carrier seen
	RegisterCcactrlFieldCcamodeEnumCarriermode RegisterCcactrlFieldCcamodeEnumType = 0x1

	// RegisterCcactrlFieldCcamodeEnumCarrierandedmode Energy above threshold AND carrier seen
	RegisterCcactrlFieldCcamodeEnumCarrierandedmode RegisterCcactrlFieldCcamodeEnumType = 0x2

	// RegisterCcactrlFieldCcamodeEnumCarrieroredmode Energy above threshold OR carrier seen
	RegisterCcactrlFieldCcamodeEnumCarrieroredmode RegisterCcactrlFieldCcamodeEnumType = 0x3

	// RegisterCcactrlFieldCcamodeEnumEdmodetest1 Energy above threshold test mode that will abort when first ED measurement over threshold is seen. No averaging.
	RegisterCcactrlFieldCcamodeEnumEdmodetest1 RegisterCcactrlFieldCcamodeEnumType = 0x4

	RegisterCcactrlFieldCcamodeShift = 0
	RegisterCcactrlFieldCcamodeMask  = 0x7
)

// GetCcamode CCA mode of operation
func (r *RegisterCcactrlType) GetCcamode() RegisterCcactrlFieldCcamodeEnumType {
	return RegisterCcactrlFieldCcamodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCcactrlFieldCcamodeMask) >> RegisterCcactrlFieldCcamodeShift)
}

// SetCcamode CCA mode of operation
func (r *RegisterCcactrlType) SetCcamode(value RegisterCcactrlFieldCcamodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcactrlFieldCcamodeMask)|(uint32(value)<<RegisterCcactrlFieldCcamodeShift))
}

const (
	RegisterCcactrlFieldCcaedthresShift = 8
	RegisterCcactrlFieldCcaedthresMask  = 0xff00
)

// GetCcaedthres CCA energy busy threshold. Used in all the CCA modes except CarrierMode.
func (r *RegisterCcactrlType) GetCcaedthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcactrlFieldCcaedthresMask) >> RegisterCcactrlFieldCcaedthresShift)
}

// SetCcaedthres CCA energy busy threshold. Used in all the CCA modes except CarrierMode.
func (r *RegisterCcactrlType) SetCcaedthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcactrlFieldCcaedthresMask)|(uint32(value)<<RegisterCcactrlFieldCcaedthresShift))
}

const (
	RegisterCcactrlFieldCcacorrthresShift = 16
	RegisterCcactrlFieldCcacorrthresMask  = 0xff0000
)

// GetCcacorrthres CCA correlator busy threshold. Only relevant to CarrierMode, CarrierAndEdMode and CarrierOrEdMode.
func (r *RegisterCcactrlType) GetCcacorrthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcactrlFieldCcacorrthresMask) >> RegisterCcactrlFieldCcacorrthresShift)
}

// SetCcacorrthres CCA correlator busy threshold. Only relevant to CarrierMode, CarrierAndEdMode and CarrierOrEdMode.
func (r *RegisterCcactrlType) SetCcacorrthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcactrlFieldCcacorrthresMask)|(uint32(value)<<RegisterCcactrlFieldCcacorrthresShift))
}

const (
	RegisterCcactrlFieldCcacorrcntShift = 24
	RegisterCcactrlFieldCcacorrcntMask  = 0xff000000
)

// GetCcacorrcnt Limit for occurances above CCACORRTHRES. When not equal to zero the corrolator based signal detect is enabled.
func (r *RegisterCcactrlType) GetCcacorrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcactrlFieldCcacorrcntMask) >> RegisterCcactrlFieldCcacorrcntShift)
}

// SetCcacorrcnt Limit for occurances above CCACORRTHRES. When not equal to zero the corrolator based signal detect is enabled.
func (r *RegisterCcactrlType) SetCcacorrcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcactrlFieldCcacorrcntMask)|(uint32(value)<<RegisterCcactrlFieldCcacorrcntShift))
}

// RegisterPowerType Peripheral power control
type RegisterPowerType uint32

func (r *RegisterPowerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPowerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPowerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPowerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPowerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPowerFieldPowerEnumType bool

const (
	// RegisterPowerFieldPowerEnumDisabled Peripheral is powered off
	RegisterPowerFieldPowerEnumDisabled RegisterPowerFieldPowerEnumType = false

	// RegisterPowerFieldPowerEnumEnabled Peripheral is powered on
	RegisterPowerFieldPowerEnumEnabled RegisterPowerFieldPowerEnumType = true

	RegisterPowerFieldPowerShift = 0
	RegisterPowerFieldPowerMask  = 0x1
)

// GetPower Peripheral power control. The peripheral and its registers will be reset to its initial state by switching the peripheral off and then back on again.
func (r *RegisterPowerType) GetPower() RegisterPowerFieldPowerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldPowerMask) != 0
}

// SetPower Peripheral power control. The peripheral and its registers will be reset to its initial state by switching the peripheral off and then back on again.
func (r *RegisterPowerType) SetPower(value RegisterPowerFieldPowerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldPowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldPowerMask)
	}
}
