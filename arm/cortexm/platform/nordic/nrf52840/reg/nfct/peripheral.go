//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package nfct

import (
	"unsafe"
	"volatile"
)

var (
	Nfct = (*_nfct)(unsafe.Pointer(uintptr(0x40005000)))
)

type _nfct struct {
	Tasksactivate           RegisterTasksactivateType
	Tasksdisable            RegisterTasksdisableType
	Taskssense              RegisterTaskssenseType
	Tasksstarttx            RegisterTasksstarttxType
	_                       [12]byte
	Tasksenablerxdata       RegisterTasksenablerxdataType
	_                       [4]byte
	Tasksgoidle             RegisterTasksgoidleType
	Tasksgosleep            RegisterTasksgosleepType
	_                       [212]byte
	Eventsready             RegisterEventsreadyType
	Eventsfielddetected     RegisterEventsfielddetectedType
	Eventsfieldlost         RegisterEventsfieldlostType
	Eventstxframestart      RegisterEventstxframestartType
	Eventstxframeend        RegisterEventstxframeendType
	Eventsrxframestart      RegisterEventsrxframestartType
	Eventsrxframeend        RegisterEventsrxframeendType
	Eventserror             RegisterEventserrorType
	_                       [8]byte
	Eventsrxerror           RegisterEventsrxerrorType
	Eventsendrx             RegisterEventsendrxType
	Eventsendtx             RegisterEventsendtxType
	_                       [4]byte
	Eventsautocolresstarted RegisterEventsautocolresstartedType
	_                       [12]byte
	Eventscollision         RegisterEventscollisionType
	Eventsselected          RegisterEventsselectedType
	Eventsstarted           RegisterEventsstartedType
	_                       [172]byte
	Shorts                  RegisterShortsType
	_                       [252]byte
	Inten                   RegisterIntenType
	Intenset                RegisterIntensetType
	Intenclr                RegisterIntenclrType
	_                       [248]byte
	Errorstatus             RegisterErrorstatusType
	_                       [4]byte
	Framestatus             _subFramestatus
	Nfctagstate             RegisterNfctagstateType
	_                       [12]byte
	Sleepstate              RegisterSleepstateType
	_                       [24]byte
	Fieldpresent            RegisterFieldpresentType
	_                       [196]byte
	Framedelaymin           RegisterFramedelayminType
	Framedelaymax           RegisterFramedelaymaxType
	Framedelaymode          RegisterFramedelaymodeType
	Packetptr               RegisterPacketptrType
	Maxlen                  RegisterMaxlenType
	Txd                     _subTxd
	Rxd                     _subRxd
	_                       [104]byte
	Nfcid1last              RegisterNfcid1lastType
	Nfcid12ndlast           RegisterNfcid12ndlastType
	Nfcid13rdlast           RegisterNfcid13rdlastType
	Autocolresconfig        RegisterAutocolresconfigType
	Sensres                 RegisterSensresType
	Selres                  RegisterSelresType
}

type _subFramestatus struct {
	Rx RegisterRxType
}

type _subTxd struct {
	Frameconfig RegisterTxdframeconfigType
	Amount      RegisterTxdamountType
}

type _subRxd struct {
	Frameconfig RegisterRxdframeconfigType
	Amount      RegisterRxdamountType
}

// RegisterTasksactivateType Activate NFCT peripheral for incoming and outgoing frames, change state to activated
type RegisterTasksactivateType uint32

func (r *RegisterTasksactivateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksactivateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksactivateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksactivateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksactivateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksactivateFieldTasks_activateEnumType bool

const (
	// RegisterTasksactivateFieldTasksactivateEnumTrigger Trigger task
	RegisterTasksactivateFieldTasksactivateEnumTrigger RegisterTasksactivateFieldTasks_activateEnumType = true

	RegisterTasksactivateFieldTasksactivateShift = 0
	RegisterTasksactivateFieldTasksactivateMask  = 0x1
)

// SetTasksactivate Activate NFCT peripheral for incoming and outgoing frames, change state to activated
func (r *RegisterTasksactivateType) SetTasksactivate(value RegisterTasksactivateFieldTasks_activateEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksactivateFieldTasksactivateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksactivateFieldTasksactivateMask)
	}
}

// RegisterTasksdisableType Disable NFCT peripheral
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

// SetTasksdisable Disable NFCT peripheral
func (r *RegisterTasksdisableType) SetTasksdisable(value RegisterTasksdisableFieldTasks_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksdisableFieldTasksdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksdisableFieldTasksdisableMask)
	}
}

// RegisterTaskssenseType Enable NFC sense field mode, change state to sense mode
type RegisterTaskssenseType uint32

func (r *RegisterTaskssenseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskssenseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskssenseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskssenseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskssenseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskssenseFieldTasks_senseEnumType bool

const (
	// RegisterTaskssenseFieldTaskssenseEnumTrigger Trigger task
	RegisterTaskssenseFieldTaskssenseEnumTrigger RegisterTaskssenseFieldTasks_senseEnumType = true

	RegisterTaskssenseFieldTaskssenseShift = 0
	RegisterTaskssenseFieldTaskssenseMask  = 0x1
)

// SetTaskssense Enable NFC sense field mode, change state to sense mode
func (r *RegisterTaskssenseType) SetTaskssense(value RegisterTaskssenseFieldTasks_senseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskssenseFieldTaskssenseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskssenseFieldTaskssenseMask)
	}
}

// RegisterTasksstarttxType Start transmission of an outgoing frame, change state to transmit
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

// SetTasksstarttx Start transmission of an outgoing frame, change state to transmit
func (r *RegisterTasksstarttxType) SetTasksstarttx(value RegisterTasksstarttxFieldTasks_starttxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstarttxFieldTasksstarttxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstarttxFieldTasksstarttxMask)
	}
}

// RegisterTasksenablerxdataType Initializes the EasyDMA for receive.
type RegisterTasksenablerxdataType uint32

func (r *RegisterTasksenablerxdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksenablerxdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksenablerxdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksenablerxdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksenablerxdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksenablerxdataFieldTasks_enablerxdataEnumType bool

const (
	// RegisterTasksenablerxdataFieldTasksenablerxdataEnumTrigger Trigger task
	RegisterTasksenablerxdataFieldTasksenablerxdataEnumTrigger RegisterTasksenablerxdataFieldTasks_enablerxdataEnumType = true

	RegisterTasksenablerxdataFieldTasksenablerxdataShift = 0
	RegisterTasksenablerxdataFieldTasksenablerxdataMask  = 0x1
)

// SetTasksenablerxdata Initializes the EasyDMA for receive.
func (r *RegisterTasksenablerxdataType) SetTasksenablerxdata(value RegisterTasksenablerxdataFieldTasks_enablerxdataEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksenablerxdataFieldTasksenablerxdataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksenablerxdataFieldTasksenablerxdataMask)
	}
}

// RegisterTasksgoidleType Force state machine to IDLE state
type RegisterTasksgoidleType uint32

func (r *RegisterTasksgoidleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksgoidleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksgoidleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksgoidleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksgoidleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksgoidleFieldTasks_goidleEnumType bool

const (
	// RegisterTasksgoidleFieldTasksgoidleEnumTrigger Trigger task
	RegisterTasksgoidleFieldTasksgoidleEnumTrigger RegisterTasksgoidleFieldTasks_goidleEnumType = true

	RegisterTasksgoidleFieldTasksgoidleShift = 0
	RegisterTasksgoidleFieldTasksgoidleMask  = 0x1
)

// SetTasksgoidle Force state machine to IDLE state
func (r *RegisterTasksgoidleType) SetTasksgoidle(value RegisterTasksgoidleFieldTasks_goidleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksgoidleFieldTasksgoidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksgoidleFieldTasksgoidleMask)
	}
}

// RegisterTasksgosleepType Force state machine to SLEEP_A state
type RegisterTasksgosleepType uint32

func (r *RegisterTasksgosleepType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksgosleepType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksgosleepType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksgosleepType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksgosleepType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksgosleepFieldTasks_gosleepEnumType bool

const (
	// RegisterTasksgosleepFieldTasksgosleepEnumTrigger Trigger task
	RegisterTasksgosleepFieldTasksgosleepEnumTrigger RegisterTasksgosleepFieldTasks_gosleepEnumType = true

	RegisterTasksgosleepFieldTasksgosleepShift = 0
	RegisterTasksgosleepFieldTasksgosleepMask  = 0x1
)

// SetTasksgosleep Force state machine to SLEEP_A state
func (r *RegisterTasksgosleepType) SetTasksgosleep(value RegisterTasksgosleepFieldTasks_gosleepEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksgosleepFieldTasksgosleepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksgosleepFieldTasksgosleepMask)
	}
}

// RegisterEventsreadyType The NFCT peripheral is ready to receive and send frames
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

// GetEventsready The NFCT peripheral is ready to receive and send frames
func (r *RegisterEventsreadyType) GetEventsready() RegisterEventsreadyFieldEvents_readyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsreadyFieldEventsreadyMask) != 0
}

// SetEventsready The NFCT peripheral is ready to receive and send frames
func (r *RegisterEventsreadyType) SetEventsready(value RegisterEventsreadyFieldEvents_readyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsreadyFieldEventsreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsreadyFieldEventsreadyMask)
	}
}

// RegisterEventsfielddetectedType Remote NFC field detected
type RegisterEventsfielddetectedType uint32

func (r *RegisterEventsfielddetectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsfielddetectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsfielddetectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsfielddetectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsfielddetectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsfielddetectedFieldEvents_fielddetectedEnumType bool

const (
	// RegisterEventsfielddetectedFieldEventsfielddetectedEnumNotgenerated Event not generated
	RegisterEventsfielddetectedFieldEventsfielddetectedEnumNotgenerated RegisterEventsfielddetectedFieldEvents_fielddetectedEnumType = false

	// RegisterEventsfielddetectedFieldEventsfielddetectedEnumGenerated Event generated
	RegisterEventsfielddetectedFieldEventsfielddetectedEnumGenerated RegisterEventsfielddetectedFieldEvents_fielddetectedEnumType = true

	RegisterEventsfielddetectedFieldEventsfielddetectedShift = 0
	RegisterEventsfielddetectedFieldEventsfielddetectedMask  = 0x1
)

// GetEventsfielddetected Remote NFC field detected
func (r *RegisterEventsfielddetectedType) GetEventsfielddetected() RegisterEventsfielddetectedFieldEvents_fielddetectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsfielddetectedFieldEventsfielddetectedMask) != 0
}

// SetEventsfielddetected Remote NFC field detected
func (r *RegisterEventsfielddetectedType) SetEventsfielddetected(value RegisterEventsfielddetectedFieldEvents_fielddetectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsfielddetectedFieldEventsfielddetectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsfielddetectedFieldEventsfielddetectedMask)
	}
}

// RegisterEventsfieldlostType Remote NFC field lost
type RegisterEventsfieldlostType uint32

func (r *RegisterEventsfieldlostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsfieldlostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsfieldlostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsfieldlostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsfieldlostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsfieldlostFieldEvents_fieldlostEnumType bool

const (
	// RegisterEventsfieldlostFieldEventsfieldlostEnumNotgenerated Event not generated
	RegisterEventsfieldlostFieldEventsfieldlostEnumNotgenerated RegisterEventsfieldlostFieldEvents_fieldlostEnumType = false

	// RegisterEventsfieldlostFieldEventsfieldlostEnumGenerated Event generated
	RegisterEventsfieldlostFieldEventsfieldlostEnumGenerated RegisterEventsfieldlostFieldEvents_fieldlostEnumType = true

	RegisterEventsfieldlostFieldEventsfieldlostShift = 0
	RegisterEventsfieldlostFieldEventsfieldlostMask  = 0x1
)

// GetEventsfieldlost Remote NFC field lost
func (r *RegisterEventsfieldlostType) GetEventsfieldlost() RegisterEventsfieldlostFieldEvents_fieldlostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsfieldlostFieldEventsfieldlostMask) != 0
}

// SetEventsfieldlost Remote NFC field lost
func (r *RegisterEventsfieldlostType) SetEventsfieldlost(value RegisterEventsfieldlostFieldEvents_fieldlostEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsfieldlostFieldEventsfieldlostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsfieldlostFieldEventsfieldlostMask)
	}
}

// RegisterEventstxframestartType Marks the start of the first symbol of a transmitted frame
type RegisterEventstxframestartType uint32

func (r *RegisterEventstxframestartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstxframestartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstxframestartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstxframestartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstxframestartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstxframestartFieldEvents_txframestartEnumType bool

const (
	// RegisterEventstxframestartFieldEventstxframestartEnumNotgenerated Event not generated
	RegisterEventstxframestartFieldEventstxframestartEnumNotgenerated RegisterEventstxframestartFieldEvents_txframestartEnumType = false

	// RegisterEventstxframestartFieldEventstxframestartEnumGenerated Event generated
	RegisterEventstxframestartFieldEventstxframestartEnumGenerated RegisterEventstxframestartFieldEvents_txframestartEnumType = true

	RegisterEventstxframestartFieldEventstxframestartShift = 0
	RegisterEventstxframestartFieldEventstxframestartMask  = 0x1
)

// GetEventstxframestart Marks the start of the first symbol of a transmitted frame
func (r *RegisterEventstxframestartType) GetEventstxframestart() RegisterEventstxframestartFieldEvents_txframestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstxframestartFieldEventstxframestartMask) != 0
}

// SetEventstxframestart Marks the start of the first symbol of a transmitted frame
func (r *RegisterEventstxframestartType) SetEventstxframestart(value RegisterEventstxframestartFieldEvents_txframestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstxframestartFieldEventstxframestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstxframestartFieldEventstxframestartMask)
	}
}

// RegisterEventstxframeendType Marks the end of the last transmitted on-air symbol of a frame
type RegisterEventstxframeendType uint32

func (r *RegisterEventstxframeendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstxframeendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstxframeendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstxframeendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstxframeendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstxframeendFieldEvents_txframeendEnumType bool

const (
	// RegisterEventstxframeendFieldEventstxframeendEnumNotgenerated Event not generated
	RegisterEventstxframeendFieldEventstxframeendEnumNotgenerated RegisterEventstxframeendFieldEvents_txframeendEnumType = false

	// RegisterEventstxframeendFieldEventstxframeendEnumGenerated Event generated
	RegisterEventstxframeendFieldEventstxframeendEnumGenerated RegisterEventstxframeendFieldEvents_txframeendEnumType = true

	RegisterEventstxframeendFieldEventstxframeendShift = 0
	RegisterEventstxframeendFieldEventstxframeendMask  = 0x1
)

// GetEventstxframeend Marks the end of the last transmitted on-air symbol of a frame
func (r *RegisterEventstxframeendType) GetEventstxframeend() RegisterEventstxframeendFieldEvents_txframeendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstxframeendFieldEventstxframeendMask) != 0
}

// SetEventstxframeend Marks the end of the last transmitted on-air symbol of a frame
func (r *RegisterEventstxframeendType) SetEventstxframeend(value RegisterEventstxframeendFieldEvents_txframeendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstxframeendFieldEventstxframeendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstxframeendFieldEventstxframeendMask)
	}
}

// RegisterEventsrxframestartType Marks the end of the first symbol of a received frame
type RegisterEventsrxframestartType uint32

func (r *RegisterEventsrxframestartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrxframestartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrxframestartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrxframestartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrxframestartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrxframestartFieldEvents_rxframestartEnumType bool

const (
	// RegisterEventsrxframestartFieldEventsrxframestartEnumNotgenerated Event not generated
	RegisterEventsrxframestartFieldEventsrxframestartEnumNotgenerated RegisterEventsrxframestartFieldEvents_rxframestartEnumType = false

	// RegisterEventsrxframestartFieldEventsrxframestartEnumGenerated Event generated
	RegisterEventsrxframestartFieldEventsrxframestartEnumGenerated RegisterEventsrxframestartFieldEvents_rxframestartEnumType = true

	RegisterEventsrxframestartFieldEventsrxframestartShift = 0
	RegisterEventsrxframestartFieldEventsrxframestartMask  = 0x1
)

// GetEventsrxframestart Marks the end of the first symbol of a received frame
func (r *RegisterEventsrxframestartType) GetEventsrxframestart() RegisterEventsrxframestartFieldEvents_rxframestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxframestartFieldEventsrxframestartMask) != 0
}

// SetEventsrxframestart Marks the end of the first symbol of a received frame
func (r *RegisterEventsrxframestartType) SetEventsrxframestart(value RegisterEventsrxframestartFieldEvents_rxframestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxframestartFieldEventsrxframestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxframestartFieldEventsrxframestartMask)
	}
}

// RegisterEventsrxframeendType Received data has been checked (CRC, parity) and transferred to RAM, and EasyDMA has ended accessing the RX buffer
type RegisterEventsrxframeendType uint32

func (r *RegisterEventsrxframeendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrxframeendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrxframeendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrxframeendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrxframeendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrxframeendFieldEvents_rxframeendEnumType bool

const (
	// RegisterEventsrxframeendFieldEventsrxframeendEnumNotgenerated Event not generated
	RegisterEventsrxframeendFieldEventsrxframeendEnumNotgenerated RegisterEventsrxframeendFieldEvents_rxframeendEnumType = false

	// RegisterEventsrxframeendFieldEventsrxframeendEnumGenerated Event generated
	RegisterEventsrxframeendFieldEventsrxframeendEnumGenerated RegisterEventsrxframeendFieldEvents_rxframeendEnumType = true

	RegisterEventsrxframeendFieldEventsrxframeendShift = 0
	RegisterEventsrxframeendFieldEventsrxframeendMask  = 0x1
)

// GetEventsrxframeend Received data has been checked (CRC, parity) and transferred to RAM, and EasyDMA has ended accessing the RX buffer
func (r *RegisterEventsrxframeendType) GetEventsrxframeend() RegisterEventsrxframeendFieldEvents_rxframeendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxframeendFieldEventsrxframeendMask) != 0
}

// SetEventsrxframeend Received data has been checked (CRC, parity) and transferred to RAM, and EasyDMA has ended accessing the RX buffer
func (r *RegisterEventsrxframeendType) SetEventsrxframeend(value RegisterEventsrxframeendFieldEvents_rxframeendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxframeendFieldEventsrxframeendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxframeendFieldEventsrxframeendMask)
	}
}

// RegisterEventserrorType NFC error reported. The ERRORSTATUS register contains details on the source of the error.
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

// GetEventserror NFC error reported. The ERRORSTATUS register contains details on the source of the error.
func (r *RegisterEventserrorType) GetEventserror() RegisterEventserrorFieldEvents_errorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventserrorFieldEventserrorMask) != 0
}

// SetEventserror NFC error reported. The ERRORSTATUS register contains details on the source of the error.
func (r *RegisterEventserrorType) SetEventserror(value RegisterEventserrorFieldEvents_errorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventserrorFieldEventserrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventserrorFieldEventserrorMask)
	}
}

// RegisterEventsrxerrorType NFC RX frame error reported. The FRAMESTATUS.RX register contains details on the source of the error.
type RegisterEventsrxerrorType uint32

func (r *RegisterEventsrxerrorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrxerrorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrxerrorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrxerrorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrxerrorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrxerrorFieldEvents_rxerrorEnumType bool

const (
	// RegisterEventsrxerrorFieldEventsrxerrorEnumNotgenerated Event not generated
	RegisterEventsrxerrorFieldEventsrxerrorEnumNotgenerated RegisterEventsrxerrorFieldEvents_rxerrorEnumType = false

	// RegisterEventsrxerrorFieldEventsrxerrorEnumGenerated Event generated
	RegisterEventsrxerrorFieldEventsrxerrorEnumGenerated RegisterEventsrxerrorFieldEvents_rxerrorEnumType = true

	RegisterEventsrxerrorFieldEventsrxerrorShift = 0
	RegisterEventsrxerrorFieldEventsrxerrorMask  = 0x1
)

// GetEventsrxerror NFC RX frame error reported. The FRAMESTATUS.RX register contains details on the source of the error.
func (r *RegisterEventsrxerrorType) GetEventsrxerror() RegisterEventsrxerrorFieldEvents_rxerrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxerrorFieldEventsrxerrorMask) != 0
}

// SetEventsrxerror NFC RX frame error reported. The FRAMESTATUS.RX register contains details on the source of the error.
func (r *RegisterEventsrxerrorType) SetEventsrxerror(value RegisterEventsrxerrorFieldEvents_rxerrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxerrorFieldEventsrxerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxerrorFieldEventsrxerrorMask)
	}
}

// RegisterEventsendrxType RX buffer (as defined by PACKETPTR and MAXLEN) in Data RAM full.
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

// GetEventsendrx RX buffer (as defined by PACKETPTR and MAXLEN) in Data RAM full.
func (r *RegisterEventsendrxType) GetEventsendrx() RegisterEventsendrxFieldEvents_endrxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendrxFieldEventsendrxMask) != 0
}

// SetEventsendrx RX buffer (as defined by PACKETPTR and MAXLEN) in Data RAM full.
func (r *RegisterEventsendrxType) SetEventsendrx(value RegisterEventsendrxFieldEvents_endrxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendrxFieldEventsendrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendrxFieldEventsendrxMask)
	}
}

// RegisterEventsendtxType Transmission of data in RAM has ended, and EasyDMA has ended accessing the TX buffer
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

// GetEventsendtx Transmission of data in RAM has ended, and EasyDMA has ended accessing the TX buffer
func (r *RegisterEventsendtxType) GetEventsendtx() RegisterEventsendtxFieldEvents_endtxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendtxFieldEventsendtxMask) != 0
}

// SetEventsendtx Transmission of data in RAM has ended, and EasyDMA has ended accessing the TX buffer
func (r *RegisterEventsendtxType) SetEventsendtx(value RegisterEventsendtxFieldEvents_endtxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendtxFieldEventsendtxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendtxFieldEventsendtxMask)
	}
}

// RegisterEventsautocolresstartedType Auto collision resolution process has started
type RegisterEventsautocolresstartedType uint32

func (r *RegisterEventsautocolresstartedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsautocolresstartedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsautocolresstartedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsautocolresstartedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsautocolresstartedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsautocolresstartedFieldEvents_autocolresstartedEnumType bool

const (
	// RegisterEventsautocolresstartedFieldEventsautocolresstartedEnumNotgenerated Event not generated
	RegisterEventsautocolresstartedFieldEventsautocolresstartedEnumNotgenerated RegisterEventsautocolresstartedFieldEvents_autocolresstartedEnumType = false

	// RegisterEventsautocolresstartedFieldEventsautocolresstartedEnumGenerated Event generated
	RegisterEventsautocolresstartedFieldEventsautocolresstartedEnumGenerated RegisterEventsautocolresstartedFieldEvents_autocolresstartedEnumType = true

	RegisterEventsautocolresstartedFieldEventsautocolresstartedShift = 0
	RegisterEventsautocolresstartedFieldEventsautocolresstartedMask  = 0x1
)

// GetEventsautocolresstarted Auto collision resolution process has started
func (r *RegisterEventsautocolresstartedType) GetEventsautocolresstarted() RegisterEventsautocolresstartedFieldEvents_autocolresstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsautocolresstartedFieldEventsautocolresstartedMask) != 0
}

// SetEventsautocolresstarted Auto collision resolution process has started
func (r *RegisterEventsautocolresstartedType) SetEventsautocolresstarted(value RegisterEventsautocolresstartedFieldEvents_autocolresstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsautocolresstartedFieldEventsautocolresstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsautocolresstartedFieldEventsautocolresstartedMask)
	}
}

// RegisterEventscollisionType NFC auto collision resolution error reported.
type RegisterEventscollisionType uint32

func (r *RegisterEventscollisionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventscollisionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventscollisionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventscollisionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventscollisionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventscollisionFieldEvents_collisionEnumType bool

const (
	// RegisterEventscollisionFieldEventscollisionEnumNotgenerated Event not generated
	RegisterEventscollisionFieldEventscollisionEnumNotgenerated RegisterEventscollisionFieldEvents_collisionEnumType = false

	// RegisterEventscollisionFieldEventscollisionEnumGenerated Event generated
	RegisterEventscollisionFieldEventscollisionEnumGenerated RegisterEventscollisionFieldEvents_collisionEnumType = true

	RegisterEventscollisionFieldEventscollisionShift = 0
	RegisterEventscollisionFieldEventscollisionMask  = 0x1
)

// GetEventscollision NFC auto collision resolution error reported.
func (r *RegisterEventscollisionType) GetEventscollision() RegisterEventscollisionFieldEvents_collisionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventscollisionFieldEventscollisionMask) != 0
}

// SetEventscollision NFC auto collision resolution error reported.
func (r *RegisterEventscollisionType) SetEventscollision(value RegisterEventscollisionFieldEvents_collisionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventscollisionFieldEventscollisionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventscollisionFieldEventscollisionMask)
	}
}

// RegisterEventsselectedType NFC auto collision resolution successfully completed
type RegisterEventsselectedType uint32

func (r *RegisterEventsselectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsselectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsselectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsselectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsselectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsselectedFieldEvents_selectedEnumType bool

const (
	// RegisterEventsselectedFieldEventsselectedEnumNotgenerated Event not generated
	RegisterEventsselectedFieldEventsselectedEnumNotgenerated RegisterEventsselectedFieldEvents_selectedEnumType = false

	// RegisterEventsselectedFieldEventsselectedEnumGenerated Event generated
	RegisterEventsselectedFieldEventsselectedEnumGenerated RegisterEventsselectedFieldEvents_selectedEnumType = true

	RegisterEventsselectedFieldEventsselectedShift = 0
	RegisterEventsselectedFieldEventsselectedMask  = 0x1
)

// GetEventsselected NFC auto collision resolution successfully completed
func (r *RegisterEventsselectedType) GetEventsselected() RegisterEventsselectedFieldEvents_selectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsselectedFieldEventsselectedMask) != 0
}

// SetEventsselected NFC auto collision resolution successfully completed
func (r *RegisterEventsselectedType) SetEventsselected(value RegisterEventsselectedFieldEvents_selectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsselectedFieldEventsselectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsselectedFieldEventsselectedMask)
	}
}

// RegisterEventsstartedType EasyDMA is ready to receive or send frames.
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

// GetEventsstarted EasyDMA is ready to receive or send frames.
func (r *RegisterEventsstartedType) GetEventsstarted() RegisterEventsstartedFieldEvents_startedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstartedFieldEventsstartedMask) != 0
}

// SetEventsstarted EasyDMA is ready to receive or send frames.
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

type RegisterShortsFieldFielddetected_activateEnumType bool

const (
	// RegisterShortsFieldFielddetectedactivateEnumDisabled Disable shortcut
	RegisterShortsFieldFielddetectedactivateEnumDisabled RegisterShortsFieldFielddetected_activateEnumType = false

	// RegisterShortsFieldFielddetectedactivateEnumEnabled Enable shortcut
	RegisterShortsFieldFielddetectedactivateEnumEnabled RegisterShortsFieldFielddetected_activateEnumType = true

	RegisterShortsFieldFielddetectedactivateShift = 0
	RegisterShortsFieldFielddetectedactivateMask  = 0x1
)

// GetFielddetectedactivate Shortcut between event FIELDDETECTED and task ACTIVATE
func (r *RegisterShortsType) GetFielddetectedactivate() RegisterShortsFieldFielddetected_activateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldFielddetectedactivateMask) != 0
}

// SetFielddetectedactivate Shortcut between event FIELDDETECTED and task ACTIVATE
func (r *RegisterShortsType) SetFielddetectedactivate(value RegisterShortsFieldFielddetected_activateEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldFielddetectedactivateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldFielddetectedactivateMask)
	}
}

type RegisterShortsFieldFieldlost_senseEnumType bool

const (
	// RegisterShortsFieldFieldlostsenseEnumDisabled Disable shortcut
	RegisterShortsFieldFieldlostsenseEnumDisabled RegisterShortsFieldFieldlost_senseEnumType = false

	// RegisterShortsFieldFieldlostsenseEnumEnabled Enable shortcut
	RegisterShortsFieldFieldlostsenseEnumEnabled RegisterShortsFieldFieldlost_senseEnumType = true

	RegisterShortsFieldFieldlostsenseShift = 1
	RegisterShortsFieldFieldlostsenseMask  = 0x2
)

// GetFieldlostsense Shortcut between event FIELDLOST and task SENSE
func (r *RegisterShortsType) GetFieldlostsense() RegisterShortsFieldFieldlost_senseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldFieldlostsenseMask) != 0
}

// SetFieldlostsense Shortcut between event FIELDLOST and task SENSE
func (r *RegisterShortsType) SetFieldlostsense(value RegisterShortsFieldFieldlost_senseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldFieldlostsenseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldFieldlostsenseMask)
	}
}

type RegisterShortsFieldTxframeend_enablerxdataEnumType bool

const (
	// RegisterShortsFieldTxframeendenablerxdataEnumDisabled Disable shortcut
	RegisterShortsFieldTxframeendenablerxdataEnumDisabled RegisterShortsFieldTxframeend_enablerxdataEnumType = false

	// RegisterShortsFieldTxframeendenablerxdataEnumEnabled Enable shortcut
	RegisterShortsFieldTxframeendenablerxdataEnumEnabled RegisterShortsFieldTxframeend_enablerxdataEnumType = true

	RegisterShortsFieldTxframeendenablerxdataShift = 5
	RegisterShortsFieldTxframeendenablerxdataMask  = 0x20
)

// GetTxframeendenablerxdata Shortcut between event TXFRAMEEND and task ENABLERXDATA
func (r *RegisterShortsType) GetTxframeendenablerxdata() RegisterShortsFieldTxframeend_enablerxdataEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldTxframeendenablerxdataMask) != 0
}

// SetTxframeendenablerxdata Shortcut between event TXFRAMEEND and task ENABLERXDATA
func (r *RegisterShortsType) SetTxframeendenablerxdata(value RegisterShortsFieldTxframeend_enablerxdataEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldTxframeendenablerxdataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldTxframeendenablerxdataMask)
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

type RegisterIntenFieldReadyEnumType bool

const (
	// RegisterIntenFieldReadyEnumDisabled Disable
	RegisterIntenFieldReadyEnumDisabled RegisterIntenFieldReadyEnumType = false

	// RegisterIntenFieldReadyEnumEnabled Enable
	RegisterIntenFieldReadyEnumEnabled RegisterIntenFieldReadyEnumType = true

	RegisterIntenFieldReadyShift = 0
	RegisterIntenFieldReadyMask  = 0x1
)

// GetReady Enable or disable interrupt for event READY
func (r *RegisterIntenType) GetReady() RegisterIntenFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldReadyMask) != 0
}

// SetReady Enable or disable interrupt for event READY
func (r *RegisterIntenType) SetReady(value RegisterIntenFieldReadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldReadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldReadyMask)
	}
}

type RegisterIntenFieldFielddetectedEnumType bool

const (
	// RegisterIntenFieldFielddetectedEnumDisabled Disable
	RegisterIntenFieldFielddetectedEnumDisabled RegisterIntenFieldFielddetectedEnumType = false

	// RegisterIntenFieldFielddetectedEnumEnabled Enable
	RegisterIntenFieldFielddetectedEnumEnabled RegisterIntenFieldFielddetectedEnumType = true

	RegisterIntenFieldFielddetectedShift = 1
	RegisterIntenFieldFielddetectedMask  = 0x2
)

// GetFielddetected Enable or disable interrupt for event FIELDDETECTED
func (r *RegisterIntenType) GetFielddetected() RegisterIntenFieldFielddetectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldFielddetectedMask) != 0
}

// SetFielddetected Enable or disable interrupt for event FIELDDETECTED
func (r *RegisterIntenType) SetFielddetected(value RegisterIntenFieldFielddetectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldFielddetectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldFielddetectedMask)
	}
}

type RegisterIntenFieldFieldlostEnumType bool

const (
	// RegisterIntenFieldFieldlostEnumDisabled Disable
	RegisterIntenFieldFieldlostEnumDisabled RegisterIntenFieldFieldlostEnumType = false

	// RegisterIntenFieldFieldlostEnumEnabled Enable
	RegisterIntenFieldFieldlostEnumEnabled RegisterIntenFieldFieldlostEnumType = true

	RegisterIntenFieldFieldlostShift = 2
	RegisterIntenFieldFieldlostMask  = 0x4
)

// GetFieldlost Enable or disable interrupt for event FIELDLOST
func (r *RegisterIntenType) GetFieldlost() RegisterIntenFieldFieldlostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldFieldlostMask) != 0
}

// SetFieldlost Enable or disable interrupt for event FIELDLOST
func (r *RegisterIntenType) SetFieldlost(value RegisterIntenFieldFieldlostEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldFieldlostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldFieldlostMask)
	}
}

type RegisterIntenFieldTxframestartEnumType bool

const (
	// RegisterIntenFieldTxframestartEnumDisabled Disable
	RegisterIntenFieldTxframestartEnumDisabled RegisterIntenFieldTxframestartEnumType = false

	// RegisterIntenFieldTxframestartEnumEnabled Enable
	RegisterIntenFieldTxframestartEnumEnabled RegisterIntenFieldTxframestartEnumType = true

	RegisterIntenFieldTxframestartShift = 3
	RegisterIntenFieldTxframestartMask  = 0x8
)

// GetTxframestart Enable or disable interrupt for event TXFRAMESTART
func (r *RegisterIntenType) GetTxframestart() RegisterIntenFieldTxframestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldTxframestartMask) != 0
}

// SetTxframestart Enable or disable interrupt for event TXFRAMESTART
func (r *RegisterIntenType) SetTxframestart(value RegisterIntenFieldTxframestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldTxframestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldTxframestartMask)
	}
}

type RegisterIntenFieldTxframeendEnumType bool

const (
	// RegisterIntenFieldTxframeendEnumDisabled Disable
	RegisterIntenFieldTxframeendEnumDisabled RegisterIntenFieldTxframeendEnumType = false

	// RegisterIntenFieldTxframeendEnumEnabled Enable
	RegisterIntenFieldTxframeendEnumEnabled RegisterIntenFieldTxframeendEnumType = true

	RegisterIntenFieldTxframeendShift = 4
	RegisterIntenFieldTxframeendMask  = 0x10
)

// GetTxframeend Enable or disable interrupt for event TXFRAMEEND
func (r *RegisterIntenType) GetTxframeend() RegisterIntenFieldTxframeendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldTxframeendMask) != 0
}

// SetTxframeend Enable or disable interrupt for event TXFRAMEEND
func (r *RegisterIntenType) SetTxframeend(value RegisterIntenFieldTxframeendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldTxframeendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldTxframeendMask)
	}
}

type RegisterIntenFieldRxframestartEnumType bool

const (
	// RegisterIntenFieldRxframestartEnumDisabled Disable
	RegisterIntenFieldRxframestartEnumDisabled RegisterIntenFieldRxframestartEnumType = false

	// RegisterIntenFieldRxframestartEnumEnabled Enable
	RegisterIntenFieldRxframestartEnumEnabled RegisterIntenFieldRxframestartEnumType = true

	RegisterIntenFieldRxframestartShift = 5
	RegisterIntenFieldRxframestartMask  = 0x20
)

// GetRxframestart Enable or disable interrupt for event RXFRAMESTART
func (r *RegisterIntenType) GetRxframestart() RegisterIntenFieldRxframestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRxframestartMask) != 0
}

// SetRxframestart Enable or disable interrupt for event RXFRAMESTART
func (r *RegisterIntenType) SetRxframestart(value RegisterIntenFieldRxframestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRxframestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRxframestartMask)
	}
}

type RegisterIntenFieldRxframeendEnumType bool

const (
	// RegisterIntenFieldRxframeendEnumDisabled Disable
	RegisterIntenFieldRxframeendEnumDisabled RegisterIntenFieldRxframeendEnumType = false

	// RegisterIntenFieldRxframeendEnumEnabled Enable
	RegisterIntenFieldRxframeendEnumEnabled RegisterIntenFieldRxframeendEnumType = true

	RegisterIntenFieldRxframeendShift = 6
	RegisterIntenFieldRxframeendMask  = 0x40
)

// GetRxframeend Enable or disable interrupt for event RXFRAMEEND
func (r *RegisterIntenType) GetRxframeend() RegisterIntenFieldRxframeendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRxframeendMask) != 0
}

// SetRxframeend Enable or disable interrupt for event RXFRAMEEND
func (r *RegisterIntenType) SetRxframeend(value RegisterIntenFieldRxframeendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRxframeendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRxframeendMask)
	}
}

type RegisterIntenFieldErrorEnumType bool

const (
	// RegisterIntenFieldErrorEnumDisabled Disable
	RegisterIntenFieldErrorEnumDisabled RegisterIntenFieldErrorEnumType = false

	// RegisterIntenFieldErrorEnumEnabled Enable
	RegisterIntenFieldErrorEnumEnabled RegisterIntenFieldErrorEnumType = true

	RegisterIntenFieldErrorShift = 7
	RegisterIntenFieldErrorMask  = 0x80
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

type RegisterIntenFieldRxerrorEnumType bool

const (
	// RegisterIntenFieldRxerrorEnumDisabled Disable
	RegisterIntenFieldRxerrorEnumDisabled RegisterIntenFieldRxerrorEnumType = false

	// RegisterIntenFieldRxerrorEnumEnabled Enable
	RegisterIntenFieldRxerrorEnumEnabled RegisterIntenFieldRxerrorEnumType = true

	RegisterIntenFieldRxerrorShift = 10
	RegisterIntenFieldRxerrorMask  = 0x400
)

// GetRxerror Enable or disable interrupt for event RXERROR
func (r *RegisterIntenType) GetRxerror() RegisterIntenFieldRxerrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRxerrorMask) != 0
}

// SetRxerror Enable or disable interrupt for event RXERROR
func (r *RegisterIntenType) SetRxerror(value RegisterIntenFieldRxerrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRxerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRxerrorMask)
	}
}

type RegisterIntenFieldEndrxEnumType bool

const (
	// RegisterIntenFieldEndrxEnumDisabled Disable
	RegisterIntenFieldEndrxEnumDisabled RegisterIntenFieldEndrxEnumType = false

	// RegisterIntenFieldEndrxEnumEnabled Enable
	RegisterIntenFieldEndrxEnumEnabled RegisterIntenFieldEndrxEnumType = true

	RegisterIntenFieldEndrxShift = 11
	RegisterIntenFieldEndrxMask  = 0x800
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

type RegisterIntenFieldEndtxEnumType bool

const (
	// RegisterIntenFieldEndtxEnumDisabled Disable
	RegisterIntenFieldEndtxEnumDisabled RegisterIntenFieldEndtxEnumType = false

	// RegisterIntenFieldEndtxEnumEnabled Enable
	RegisterIntenFieldEndtxEnumEnabled RegisterIntenFieldEndtxEnumType = true

	RegisterIntenFieldEndtxShift = 12
	RegisterIntenFieldEndtxMask  = 0x1000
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

type RegisterIntenFieldAutocolresstartedEnumType bool

const (
	// RegisterIntenFieldAutocolresstartedEnumDisabled Disable
	RegisterIntenFieldAutocolresstartedEnumDisabled RegisterIntenFieldAutocolresstartedEnumType = false

	// RegisterIntenFieldAutocolresstartedEnumEnabled Enable
	RegisterIntenFieldAutocolresstartedEnumEnabled RegisterIntenFieldAutocolresstartedEnumType = true

	RegisterIntenFieldAutocolresstartedShift = 14
	RegisterIntenFieldAutocolresstartedMask  = 0x4000
)

// GetAutocolresstarted Enable or disable interrupt for event AUTOCOLRESSTARTED
func (r *RegisterIntenType) GetAutocolresstarted() RegisterIntenFieldAutocolresstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldAutocolresstartedMask) != 0
}

// SetAutocolresstarted Enable or disable interrupt for event AUTOCOLRESSTARTED
func (r *RegisterIntenType) SetAutocolresstarted(value RegisterIntenFieldAutocolresstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldAutocolresstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldAutocolresstartedMask)
	}
}

type RegisterIntenFieldCollisionEnumType bool

const (
	// RegisterIntenFieldCollisionEnumDisabled Disable
	RegisterIntenFieldCollisionEnumDisabled RegisterIntenFieldCollisionEnumType = false

	// RegisterIntenFieldCollisionEnumEnabled Enable
	RegisterIntenFieldCollisionEnumEnabled RegisterIntenFieldCollisionEnumType = true

	RegisterIntenFieldCollisionShift = 18
	RegisterIntenFieldCollisionMask  = 0x40000
)

// GetCollision Enable or disable interrupt for event COLLISION
func (r *RegisterIntenType) GetCollision() RegisterIntenFieldCollisionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldCollisionMask) != 0
}

// SetCollision Enable or disable interrupt for event COLLISION
func (r *RegisterIntenType) SetCollision(value RegisterIntenFieldCollisionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldCollisionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldCollisionMask)
	}
}

type RegisterIntenFieldSelectedEnumType bool

const (
	// RegisterIntenFieldSelectedEnumDisabled Disable
	RegisterIntenFieldSelectedEnumDisabled RegisterIntenFieldSelectedEnumType = false

	// RegisterIntenFieldSelectedEnumEnabled Enable
	RegisterIntenFieldSelectedEnumEnabled RegisterIntenFieldSelectedEnumType = true

	RegisterIntenFieldSelectedShift = 19
	RegisterIntenFieldSelectedMask  = 0x80000
)

// GetSelected Enable or disable interrupt for event SELECTED
func (r *RegisterIntenType) GetSelected() RegisterIntenFieldSelectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldSelectedMask) != 0
}

// SetSelected Enable or disable interrupt for event SELECTED
func (r *RegisterIntenType) SetSelected(value RegisterIntenFieldSelectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldSelectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldSelectedMask)
	}
}

type RegisterIntenFieldStartedEnumType bool

const (
	// RegisterIntenFieldStartedEnumDisabled Disable
	RegisterIntenFieldStartedEnumDisabled RegisterIntenFieldStartedEnumType = false

	// RegisterIntenFieldStartedEnumEnabled Enable
	RegisterIntenFieldStartedEnumEnabled RegisterIntenFieldStartedEnumType = true

	RegisterIntenFieldStartedShift = 20
	RegisterIntenFieldStartedMask  = 0x100000
)

// GetStarted Enable or disable interrupt for event STARTED
func (r *RegisterIntenType) GetStarted() RegisterIntenFieldStartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldStartedMask) != 0
}

// SetStarted Enable or disable interrupt for event STARTED
func (r *RegisterIntenType) SetStarted(value RegisterIntenFieldStartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldStartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldStartedMask)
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

type RegisterIntensetFieldFielddetectedEnumType bool

const (
	// RegisterIntensetFieldFielddetectedEnumDisabled Read: Disabled
	RegisterIntensetFieldFielddetectedEnumDisabled RegisterIntensetFieldFielddetectedEnumType = false

	// RegisterIntensetFieldFielddetectedEnumEnabled Read: Enabled
	RegisterIntensetFieldFielddetectedEnumEnabled RegisterIntensetFieldFielddetectedEnumType = true

	// RegisterIntensetFieldFielddetectedEnumSet Enable
	RegisterIntensetFieldFielddetectedEnumSet RegisterIntensetFieldFielddetectedEnumType = true

	RegisterIntensetFieldFielddetectedShift = 1
	RegisterIntensetFieldFielddetectedMask  = 0x2
)

// GetFielddetected Write '1' to enable interrupt for event FIELDDETECTED
func (r *RegisterIntensetType) GetFielddetected() RegisterIntensetFieldFielddetectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldFielddetectedMask) != 0
}

// SetFielddetected Write '1' to enable interrupt for event FIELDDETECTED
func (r *RegisterIntensetType) SetFielddetected(value RegisterIntensetFieldFielddetectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldFielddetectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldFielddetectedMask)
	}
}

type RegisterIntensetFieldFieldlostEnumType bool

const (
	// RegisterIntensetFieldFieldlostEnumDisabled Read: Disabled
	RegisterIntensetFieldFieldlostEnumDisabled RegisterIntensetFieldFieldlostEnumType = false

	// RegisterIntensetFieldFieldlostEnumEnabled Read: Enabled
	RegisterIntensetFieldFieldlostEnumEnabled RegisterIntensetFieldFieldlostEnumType = true

	// RegisterIntensetFieldFieldlostEnumSet Enable
	RegisterIntensetFieldFieldlostEnumSet RegisterIntensetFieldFieldlostEnumType = true

	RegisterIntensetFieldFieldlostShift = 2
	RegisterIntensetFieldFieldlostMask  = 0x4
)

// GetFieldlost Write '1' to enable interrupt for event FIELDLOST
func (r *RegisterIntensetType) GetFieldlost() RegisterIntensetFieldFieldlostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldFieldlostMask) != 0
}

// SetFieldlost Write '1' to enable interrupt for event FIELDLOST
func (r *RegisterIntensetType) SetFieldlost(value RegisterIntensetFieldFieldlostEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldFieldlostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldFieldlostMask)
	}
}

type RegisterIntensetFieldTxframestartEnumType bool

const (
	// RegisterIntensetFieldTxframestartEnumDisabled Read: Disabled
	RegisterIntensetFieldTxframestartEnumDisabled RegisterIntensetFieldTxframestartEnumType = false

	// RegisterIntensetFieldTxframestartEnumEnabled Read: Enabled
	RegisterIntensetFieldTxframestartEnumEnabled RegisterIntensetFieldTxframestartEnumType = true

	// RegisterIntensetFieldTxframestartEnumSet Enable
	RegisterIntensetFieldTxframestartEnumSet RegisterIntensetFieldTxframestartEnumType = true

	RegisterIntensetFieldTxframestartShift = 3
	RegisterIntensetFieldTxframestartMask  = 0x8
)

// GetTxframestart Write '1' to enable interrupt for event TXFRAMESTART
func (r *RegisterIntensetType) GetTxframestart() RegisterIntensetFieldTxframestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTxframestartMask) != 0
}

// SetTxframestart Write '1' to enable interrupt for event TXFRAMESTART
func (r *RegisterIntensetType) SetTxframestart(value RegisterIntensetFieldTxframestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTxframestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTxframestartMask)
	}
}

type RegisterIntensetFieldTxframeendEnumType bool

const (
	// RegisterIntensetFieldTxframeendEnumDisabled Read: Disabled
	RegisterIntensetFieldTxframeendEnumDisabled RegisterIntensetFieldTxframeendEnumType = false

	// RegisterIntensetFieldTxframeendEnumEnabled Read: Enabled
	RegisterIntensetFieldTxframeendEnumEnabled RegisterIntensetFieldTxframeendEnumType = true

	// RegisterIntensetFieldTxframeendEnumSet Enable
	RegisterIntensetFieldTxframeendEnumSet RegisterIntensetFieldTxframeendEnumType = true

	RegisterIntensetFieldTxframeendShift = 4
	RegisterIntensetFieldTxframeendMask  = 0x10
)

// GetTxframeend Write '1' to enable interrupt for event TXFRAMEEND
func (r *RegisterIntensetType) GetTxframeend() RegisterIntensetFieldTxframeendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTxframeendMask) != 0
}

// SetTxframeend Write '1' to enable interrupt for event TXFRAMEEND
func (r *RegisterIntensetType) SetTxframeend(value RegisterIntensetFieldTxframeendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTxframeendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTxframeendMask)
	}
}

type RegisterIntensetFieldRxframestartEnumType bool

const (
	// RegisterIntensetFieldRxframestartEnumDisabled Read: Disabled
	RegisterIntensetFieldRxframestartEnumDisabled RegisterIntensetFieldRxframestartEnumType = false

	// RegisterIntensetFieldRxframestartEnumEnabled Read: Enabled
	RegisterIntensetFieldRxframestartEnumEnabled RegisterIntensetFieldRxframestartEnumType = true

	// RegisterIntensetFieldRxframestartEnumSet Enable
	RegisterIntensetFieldRxframestartEnumSet RegisterIntensetFieldRxframestartEnumType = true

	RegisterIntensetFieldRxframestartShift = 5
	RegisterIntensetFieldRxframestartMask  = 0x20
)

// GetRxframestart Write '1' to enable interrupt for event RXFRAMESTART
func (r *RegisterIntensetType) GetRxframestart() RegisterIntensetFieldRxframestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxframestartMask) != 0
}

// SetRxframestart Write '1' to enable interrupt for event RXFRAMESTART
func (r *RegisterIntensetType) SetRxframestart(value RegisterIntensetFieldRxframestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxframestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxframestartMask)
	}
}

type RegisterIntensetFieldRxframeendEnumType bool

const (
	// RegisterIntensetFieldRxframeendEnumDisabled Read: Disabled
	RegisterIntensetFieldRxframeendEnumDisabled RegisterIntensetFieldRxframeendEnumType = false

	// RegisterIntensetFieldRxframeendEnumEnabled Read: Enabled
	RegisterIntensetFieldRxframeendEnumEnabled RegisterIntensetFieldRxframeendEnumType = true

	// RegisterIntensetFieldRxframeendEnumSet Enable
	RegisterIntensetFieldRxframeendEnumSet RegisterIntensetFieldRxframeendEnumType = true

	RegisterIntensetFieldRxframeendShift = 6
	RegisterIntensetFieldRxframeendMask  = 0x40
)

// GetRxframeend Write '1' to enable interrupt for event RXFRAMEEND
func (r *RegisterIntensetType) GetRxframeend() RegisterIntensetFieldRxframeendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxframeendMask) != 0
}

// SetRxframeend Write '1' to enable interrupt for event RXFRAMEEND
func (r *RegisterIntensetType) SetRxframeend(value RegisterIntensetFieldRxframeendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxframeendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxframeendMask)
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

	RegisterIntensetFieldErrorShift = 7
	RegisterIntensetFieldErrorMask  = 0x80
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

type RegisterIntensetFieldRxerrorEnumType bool

const (
	// RegisterIntensetFieldRxerrorEnumDisabled Read: Disabled
	RegisterIntensetFieldRxerrorEnumDisabled RegisterIntensetFieldRxerrorEnumType = false

	// RegisterIntensetFieldRxerrorEnumEnabled Read: Enabled
	RegisterIntensetFieldRxerrorEnumEnabled RegisterIntensetFieldRxerrorEnumType = true

	// RegisterIntensetFieldRxerrorEnumSet Enable
	RegisterIntensetFieldRxerrorEnumSet RegisterIntensetFieldRxerrorEnumType = true

	RegisterIntensetFieldRxerrorShift = 10
	RegisterIntensetFieldRxerrorMask  = 0x400
)

// GetRxerror Write '1' to enable interrupt for event RXERROR
func (r *RegisterIntensetType) GetRxerror() RegisterIntensetFieldRxerrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxerrorMask) != 0
}

// SetRxerror Write '1' to enable interrupt for event RXERROR
func (r *RegisterIntensetType) SetRxerror(value RegisterIntensetFieldRxerrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxerrorMask)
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

	RegisterIntensetFieldEndrxShift = 11
	RegisterIntensetFieldEndrxMask  = 0x800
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

type RegisterIntensetFieldEndtxEnumType bool

const (
	// RegisterIntensetFieldEndtxEnumDisabled Read: Disabled
	RegisterIntensetFieldEndtxEnumDisabled RegisterIntensetFieldEndtxEnumType = false

	// RegisterIntensetFieldEndtxEnumEnabled Read: Enabled
	RegisterIntensetFieldEndtxEnumEnabled RegisterIntensetFieldEndtxEnumType = true

	// RegisterIntensetFieldEndtxEnumSet Enable
	RegisterIntensetFieldEndtxEnumSet RegisterIntensetFieldEndtxEnumType = true

	RegisterIntensetFieldEndtxShift = 12
	RegisterIntensetFieldEndtxMask  = 0x1000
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

type RegisterIntensetFieldAutocolresstartedEnumType bool

const (
	// RegisterIntensetFieldAutocolresstartedEnumDisabled Read: Disabled
	RegisterIntensetFieldAutocolresstartedEnumDisabled RegisterIntensetFieldAutocolresstartedEnumType = false

	// RegisterIntensetFieldAutocolresstartedEnumEnabled Read: Enabled
	RegisterIntensetFieldAutocolresstartedEnumEnabled RegisterIntensetFieldAutocolresstartedEnumType = true

	// RegisterIntensetFieldAutocolresstartedEnumSet Enable
	RegisterIntensetFieldAutocolresstartedEnumSet RegisterIntensetFieldAutocolresstartedEnumType = true

	RegisterIntensetFieldAutocolresstartedShift = 14
	RegisterIntensetFieldAutocolresstartedMask  = 0x4000
)

// GetAutocolresstarted Write '1' to enable interrupt for event AUTOCOLRESSTARTED
func (r *RegisterIntensetType) GetAutocolresstarted() RegisterIntensetFieldAutocolresstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldAutocolresstartedMask) != 0
}

// SetAutocolresstarted Write '1' to enable interrupt for event AUTOCOLRESSTARTED
func (r *RegisterIntensetType) SetAutocolresstarted(value RegisterIntensetFieldAutocolresstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldAutocolresstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldAutocolresstartedMask)
	}
}

type RegisterIntensetFieldCollisionEnumType bool

const (
	// RegisterIntensetFieldCollisionEnumDisabled Read: Disabled
	RegisterIntensetFieldCollisionEnumDisabled RegisterIntensetFieldCollisionEnumType = false

	// RegisterIntensetFieldCollisionEnumEnabled Read: Enabled
	RegisterIntensetFieldCollisionEnumEnabled RegisterIntensetFieldCollisionEnumType = true

	// RegisterIntensetFieldCollisionEnumSet Enable
	RegisterIntensetFieldCollisionEnumSet RegisterIntensetFieldCollisionEnumType = true

	RegisterIntensetFieldCollisionShift = 18
	RegisterIntensetFieldCollisionMask  = 0x40000
)

// GetCollision Write '1' to enable interrupt for event COLLISION
func (r *RegisterIntensetType) GetCollision() RegisterIntensetFieldCollisionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCollisionMask) != 0
}

// SetCollision Write '1' to enable interrupt for event COLLISION
func (r *RegisterIntensetType) SetCollision(value RegisterIntensetFieldCollisionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCollisionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCollisionMask)
	}
}

type RegisterIntensetFieldSelectedEnumType bool

const (
	// RegisterIntensetFieldSelectedEnumDisabled Read: Disabled
	RegisterIntensetFieldSelectedEnumDisabled RegisterIntensetFieldSelectedEnumType = false

	// RegisterIntensetFieldSelectedEnumEnabled Read: Enabled
	RegisterIntensetFieldSelectedEnumEnabled RegisterIntensetFieldSelectedEnumType = true

	// RegisterIntensetFieldSelectedEnumSet Enable
	RegisterIntensetFieldSelectedEnumSet RegisterIntensetFieldSelectedEnumType = true

	RegisterIntensetFieldSelectedShift = 19
	RegisterIntensetFieldSelectedMask  = 0x80000
)

// GetSelected Write '1' to enable interrupt for event SELECTED
func (r *RegisterIntensetType) GetSelected() RegisterIntensetFieldSelectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSelectedMask) != 0
}

// SetSelected Write '1' to enable interrupt for event SELECTED
func (r *RegisterIntensetType) SetSelected(value RegisterIntensetFieldSelectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSelectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSelectedMask)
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

	RegisterIntensetFieldStartedShift = 20
	RegisterIntensetFieldStartedMask  = 0x100000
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

type RegisterIntenclrFieldFielddetectedEnumType bool

const (
	// RegisterIntenclrFieldFielddetectedEnumDisabled Read: Disabled
	RegisterIntenclrFieldFielddetectedEnumDisabled RegisterIntenclrFieldFielddetectedEnumType = false

	// RegisterIntenclrFieldFielddetectedEnumEnabled Read: Enabled
	RegisterIntenclrFieldFielddetectedEnumEnabled RegisterIntenclrFieldFielddetectedEnumType = true

	// RegisterIntenclrFieldFielddetectedEnumClear Disable
	RegisterIntenclrFieldFielddetectedEnumClear RegisterIntenclrFieldFielddetectedEnumType = true

	RegisterIntenclrFieldFielddetectedShift = 1
	RegisterIntenclrFieldFielddetectedMask  = 0x2
)

// GetFielddetected Write '1' to disable interrupt for event FIELDDETECTED
func (r *RegisterIntenclrType) GetFielddetected() RegisterIntenclrFieldFielddetectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldFielddetectedMask) != 0
}

// SetFielddetected Write '1' to disable interrupt for event FIELDDETECTED
func (r *RegisterIntenclrType) SetFielddetected(value RegisterIntenclrFieldFielddetectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldFielddetectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldFielddetectedMask)
	}
}

type RegisterIntenclrFieldFieldlostEnumType bool

const (
	// RegisterIntenclrFieldFieldlostEnumDisabled Read: Disabled
	RegisterIntenclrFieldFieldlostEnumDisabled RegisterIntenclrFieldFieldlostEnumType = false

	// RegisterIntenclrFieldFieldlostEnumEnabled Read: Enabled
	RegisterIntenclrFieldFieldlostEnumEnabled RegisterIntenclrFieldFieldlostEnumType = true

	// RegisterIntenclrFieldFieldlostEnumClear Disable
	RegisterIntenclrFieldFieldlostEnumClear RegisterIntenclrFieldFieldlostEnumType = true

	RegisterIntenclrFieldFieldlostShift = 2
	RegisterIntenclrFieldFieldlostMask  = 0x4
)

// GetFieldlost Write '1' to disable interrupt for event FIELDLOST
func (r *RegisterIntenclrType) GetFieldlost() RegisterIntenclrFieldFieldlostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldFieldlostMask) != 0
}

// SetFieldlost Write '1' to disable interrupt for event FIELDLOST
func (r *RegisterIntenclrType) SetFieldlost(value RegisterIntenclrFieldFieldlostEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldFieldlostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldFieldlostMask)
	}
}

type RegisterIntenclrFieldTxframestartEnumType bool

const (
	// RegisterIntenclrFieldTxframestartEnumDisabled Read: Disabled
	RegisterIntenclrFieldTxframestartEnumDisabled RegisterIntenclrFieldTxframestartEnumType = false

	// RegisterIntenclrFieldTxframestartEnumEnabled Read: Enabled
	RegisterIntenclrFieldTxframestartEnumEnabled RegisterIntenclrFieldTxframestartEnumType = true

	// RegisterIntenclrFieldTxframestartEnumClear Disable
	RegisterIntenclrFieldTxframestartEnumClear RegisterIntenclrFieldTxframestartEnumType = true

	RegisterIntenclrFieldTxframestartShift = 3
	RegisterIntenclrFieldTxframestartMask  = 0x8
)

// GetTxframestart Write '1' to disable interrupt for event TXFRAMESTART
func (r *RegisterIntenclrType) GetTxframestart() RegisterIntenclrFieldTxframestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTxframestartMask) != 0
}

// SetTxframestart Write '1' to disable interrupt for event TXFRAMESTART
func (r *RegisterIntenclrType) SetTxframestart(value RegisterIntenclrFieldTxframestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTxframestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTxframestartMask)
	}
}

type RegisterIntenclrFieldTxframeendEnumType bool

const (
	// RegisterIntenclrFieldTxframeendEnumDisabled Read: Disabled
	RegisterIntenclrFieldTxframeendEnumDisabled RegisterIntenclrFieldTxframeendEnumType = false

	// RegisterIntenclrFieldTxframeendEnumEnabled Read: Enabled
	RegisterIntenclrFieldTxframeendEnumEnabled RegisterIntenclrFieldTxframeendEnumType = true

	// RegisterIntenclrFieldTxframeendEnumClear Disable
	RegisterIntenclrFieldTxframeendEnumClear RegisterIntenclrFieldTxframeendEnumType = true

	RegisterIntenclrFieldTxframeendShift = 4
	RegisterIntenclrFieldTxframeendMask  = 0x10
)

// GetTxframeend Write '1' to disable interrupt for event TXFRAMEEND
func (r *RegisterIntenclrType) GetTxframeend() RegisterIntenclrFieldTxframeendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTxframeendMask) != 0
}

// SetTxframeend Write '1' to disable interrupt for event TXFRAMEEND
func (r *RegisterIntenclrType) SetTxframeend(value RegisterIntenclrFieldTxframeendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTxframeendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTxframeendMask)
	}
}

type RegisterIntenclrFieldRxframestartEnumType bool

const (
	// RegisterIntenclrFieldRxframestartEnumDisabled Read: Disabled
	RegisterIntenclrFieldRxframestartEnumDisabled RegisterIntenclrFieldRxframestartEnumType = false

	// RegisterIntenclrFieldRxframestartEnumEnabled Read: Enabled
	RegisterIntenclrFieldRxframestartEnumEnabled RegisterIntenclrFieldRxframestartEnumType = true

	// RegisterIntenclrFieldRxframestartEnumClear Disable
	RegisterIntenclrFieldRxframestartEnumClear RegisterIntenclrFieldRxframestartEnumType = true

	RegisterIntenclrFieldRxframestartShift = 5
	RegisterIntenclrFieldRxframestartMask  = 0x20
)

// GetRxframestart Write '1' to disable interrupt for event RXFRAMESTART
func (r *RegisterIntenclrType) GetRxframestart() RegisterIntenclrFieldRxframestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxframestartMask) != 0
}

// SetRxframestart Write '1' to disable interrupt for event RXFRAMESTART
func (r *RegisterIntenclrType) SetRxframestart(value RegisterIntenclrFieldRxframestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxframestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxframestartMask)
	}
}

type RegisterIntenclrFieldRxframeendEnumType bool

const (
	// RegisterIntenclrFieldRxframeendEnumDisabled Read: Disabled
	RegisterIntenclrFieldRxframeendEnumDisabled RegisterIntenclrFieldRxframeendEnumType = false

	// RegisterIntenclrFieldRxframeendEnumEnabled Read: Enabled
	RegisterIntenclrFieldRxframeendEnumEnabled RegisterIntenclrFieldRxframeendEnumType = true

	// RegisterIntenclrFieldRxframeendEnumClear Disable
	RegisterIntenclrFieldRxframeendEnumClear RegisterIntenclrFieldRxframeendEnumType = true

	RegisterIntenclrFieldRxframeendShift = 6
	RegisterIntenclrFieldRxframeendMask  = 0x40
)

// GetRxframeend Write '1' to disable interrupt for event RXFRAMEEND
func (r *RegisterIntenclrType) GetRxframeend() RegisterIntenclrFieldRxframeendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxframeendMask) != 0
}

// SetRxframeend Write '1' to disable interrupt for event RXFRAMEEND
func (r *RegisterIntenclrType) SetRxframeend(value RegisterIntenclrFieldRxframeendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxframeendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxframeendMask)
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

	RegisterIntenclrFieldErrorShift = 7
	RegisterIntenclrFieldErrorMask  = 0x80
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

type RegisterIntenclrFieldRxerrorEnumType bool

const (
	// RegisterIntenclrFieldRxerrorEnumDisabled Read: Disabled
	RegisterIntenclrFieldRxerrorEnumDisabled RegisterIntenclrFieldRxerrorEnumType = false

	// RegisterIntenclrFieldRxerrorEnumEnabled Read: Enabled
	RegisterIntenclrFieldRxerrorEnumEnabled RegisterIntenclrFieldRxerrorEnumType = true

	// RegisterIntenclrFieldRxerrorEnumClear Disable
	RegisterIntenclrFieldRxerrorEnumClear RegisterIntenclrFieldRxerrorEnumType = true

	RegisterIntenclrFieldRxerrorShift = 10
	RegisterIntenclrFieldRxerrorMask  = 0x400
)

// GetRxerror Write '1' to disable interrupt for event RXERROR
func (r *RegisterIntenclrType) GetRxerror() RegisterIntenclrFieldRxerrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxerrorMask) != 0
}

// SetRxerror Write '1' to disable interrupt for event RXERROR
func (r *RegisterIntenclrType) SetRxerror(value RegisterIntenclrFieldRxerrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxerrorMask)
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

	RegisterIntenclrFieldEndrxShift = 11
	RegisterIntenclrFieldEndrxMask  = 0x800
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

type RegisterIntenclrFieldEndtxEnumType bool

const (
	// RegisterIntenclrFieldEndtxEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndtxEnumDisabled RegisterIntenclrFieldEndtxEnumType = false

	// RegisterIntenclrFieldEndtxEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndtxEnumEnabled RegisterIntenclrFieldEndtxEnumType = true

	// RegisterIntenclrFieldEndtxEnumClear Disable
	RegisterIntenclrFieldEndtxEnumClear RegisterIntenclrFieldEndtxEnumType = true

	RegisterIntenclrFieldEndtxShift = 12
	RegisterIntenclrFieldEndtxMask  = 0x1000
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

type RegisterIntenclrFieldAutocolresstartedEnumType bool

const (
	// RegisterIntenclrFieldAutocolresstartedEnumDisabled Read: Disabled
	RegisterIntenclrFieldAutocolresstartedEnumDisabled RegisterIntenclrFieldAutocolresstartedEnumType = false

	// RegisterIntenclrFieldAutocolresstartedEnumEnabled Read: Enabled
	RegisterIntenclrFieldAutocolresstartedEnumEnabled RegisterIntenclrFieldAutocolresstartedEnumType = true

	// RegisterIntenclrFieldAutocolresstartedEnumClear Disable
	RegisterIntenclrFieldAutocolresstartedEnumClear RegisterIntenclrFieldAutocolresstartedEnumType = true

	RegisterIntenclrFieldAutocolresstartedShift = 14
	RegisterIntenclrFieldAutocolresstartedMask  = 0x4000
)

// GetAutocolresstarted Write '1' to disable interrupt for event AUTOCOLRESSTARTED
func (r *RegisterIntenclrType) GetAutocolresstarted() RegisterIntenclrFieldAutocolresstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldAutocolresstartedMask) != 0
}

// SetAutocolresstarted Write '1' to disable interrupt for event AUTOCOLRESSTARTED
func (r *RegisterIntenclrType) SetAutocolresstarted(value RegisterIntenclrFieldAutocolresstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldAutocolresstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldAutocolresstartedMask)
	}
}

type RegisterIntenclrFieldCollisionEnumType bool

const (
	// RegisterIntenclrFieldCollisionEnumDisabled Read: Disabled
	RegisterIntenclrFieldCollisionEnumDisabled RegisterIntenclrFieldCollisionEnumType = false

	// RegisterIntenclrFieldCollisionEnumEnabled Read: Enabled
	RegisterIntenclrFieldCollisionEnumEnabled RegisterIntenclrFieldCollisionEnumType = true

	// RegisterIntenclrFieldCollisionEnumClear Disable
	RegisterIntenclrFieldCollisionEnumClear RegisterIntenclrFieldCollisionEnumType = true

	RegisterIntenclrFieldCollisionShift = 18
	RegisterIntenclrFieldCollisionMask  = 0x40000
)

// GetCollision Write '1' to disable interrupt for event COLLISION
func (r *RegisterIntenclrType) GetCollision() RegisterIntenclrFieldCollisionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCollisionMask) != 0
}

// SetCollision Write '1' to disable interrupt for event COLLISION
func (r *RegisterIntenclrType) SetCollision(value RegisterIntenclrFieldCollisionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCollisionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCollisionMask)
	}
}

type RegisterIntenclrFieldSelectedEnumType bool

const (
	// RegisterIntenclrFieldSelectedEnumDisabled Read: Disabled
	RegisterIntenclrFieldSelectedEnumDisabled RegisterIntenclrFieldSelectedEnumType = false

	// RegisterIntenclrFieldSelectedEnumEnabled Read: Enabled
	RegisterIntenclrFieldSelectedEnumEnabled RegisterIntenclrFieldSelectedEnumType = true

	// RegisterIntenclrFieldSelectedEnumClear Disable
	RegisterIntenclrFieldSelectedEnumClear RegisterIntenclrFieldSelectedEnumType = true

	RegisterIntenclrFieldSelectedShift = 19
	RegisterIntenclrFieldSelectedMask  = 0x80000
)

// GetSelected Write '1' to disable interrupt for event SELECTED
func (r *RegisterIntenclrType) GetSelected() RegisterIntenclrFieldSelectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSelectedMask) != 0
}

// SetSelected Write '1' to disable interrupt for event SELECTED
func (r *RegisterIntenclrType) SetSelected(value RegisterIntenclrFieldSelectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSelectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSelectedMask)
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

	RegisterIntenclrFieldStartedShift = 20
	RegisterIntenclrFieldStartedMask  = 0x100000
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

// RegisterErrorstatusType NFC Error Status register
type RegisterErrorstatusType uint32

func (r *RegisterErrorstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErrorstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErrorstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErrorstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErrorstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErrorstatusFieldFramedelaytimeoutShift = 0
	RegisterErrorstatusFieldFramedelaytimeoutMask  = 0x1
)

// GetFramedelaytimeout No STARTTX task triggered before expiration of the time set in FRAMEDELAYMAX
func (r *RegisterErrorstatusType) GetFramedelaytimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrorstatusFieldFramedelaytimeoutMask) != 0
}

// SetFramedelaytimeout No STARTTX task triggered before expiration of the time set in FRAMEDELAYMAX
func (r *RegisterErrorstatusType) SetFramedelaytimeout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterErrorstatusFieldFramedelaytimeoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterErrorstatusFieldFramedelaytimeoutMask)
	}
}

// RegisterNfctagstateType NfcTag state register
type RegisterNfctagstateType uint32

func (r *RegisterNfctagstateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNfctagstateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNfctagstateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNfctagstateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNfctagstateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterNfctagstateFieldNfctagstateEnumType uint8

const (
	// RegisterNfctagstateFieldNfctagstateEnumDisabled Disabled or sense
	RegisterNfctagstateFieldNfctagstateEnumDisabled RegisterNfctagstateFieldNfctagstateEnumType = 0x0

	// RegisterNfctagstateFieldNfctagstateEnumRampup RampUp
	RegisterNfctagstateFieldNfctagstateEnumRampup RegisterNfctagstateFieldNfctagstateEnumType = 0x2

	// RegisterNfctagstateFieldNfctagstateEnumIdle Idle
	RegisterNfctagstateFieldNfctagstateEnumIdle RegisterNfctagstateFieldNfctagstateEnumType = 0x3

	// RegisterNfctagstateFieldNfctagstateEnumReceive Receive
	RegisterNfctagstateFieldNfctagstateEnumReceive RegisterNfctagstateFieldNfctagstateEnumType = 0x4

	// RegisterNfctagstateFieldNfctagstateEnumFramedelay FrameDelay
	RegisterNfctagstateFieldNfctagstateEnumFramedelay RegisterNfctagstateFieldNfctagstateEnumType = 0x5

	// RegisterNfctagstateFieldNfctagstateEnumTransmit Transmit
	RegisterNfctagstateFieldNfctagstateEnumTransmit RegisterNfctagstateFieldNfctagstateEnumType = 0x6

	RegisterNfctagstateFieldNfctagstateShift = 0
	RegisterNfctagstateFieldNfctagstateMask  = 0x7
)

// GetNfctagstate NfcTag state
func (r *RegisterNfctagstateType) GetNfctagstate() RegisterNfctagstateFieldNfctagstateEnumType {
	return RegisterNfctagstateFieldNfctagstateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterNfctagstateFieldNfctagstateMask) >> RegisterNfctagstateFieldNfctagstateShift)
}

// RegisterSleepstateType Sleep state during automatic collision resolution
type RegisterSleepstateType uint32

func (r *RegisterSleepstateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSleepstateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSleepstateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSleepstateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSleepstateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSleepstateFieldSleepstateEnumType bool

const (
	// RegisterSleepstateFieldSleepstateEnumIdle State is IDLE.
	RegisterSleepstateFieldSleepstateEnumIdle RegisterSleepstateFieldSleepstateEnumType = false

	// RegisterSleepstateFieldSleepstateEnumSleepa State is SLEEP_A.
	RegisterSleepstateFieldSleepstateEnumSleepa RegisterSleepstateFieldSleepstateEnumType = true

	RegisterSleepstateFieldSleepstateShift = 0
	RegisterSleepstateFieldSleepstateMask  = 0x1
)

// GetSleepstate Reflects the sleep state during automatic collision resolution. Set to IDLE by a GOIDLE task. Set to SLEEP_A when a valid SLEEP_REQ frame is received or by a GOSLEEP task.
func (r *RegisterSleepstateType) GetSleepstate() RegisterSleepstateFieldSleepstateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepstateFieldSleepstateMask) != 0
}

// RegisterFieldpresentType Indicates the presence or not of a valid field
type RegisterFieldpresentType uint32

func (r *RegisterFieldpresentType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFieldpresentType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFieldpresentType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFieldpresentType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFieldpresentType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFieldpresentFieldFieldpresentEnumType bool

const (
	// RegisterFieldpresentFieldFieldpresentEnumNofield No valid field detected
	RegisterFieldpresentFieldFieldpresentEnumNofield RegisterFieldpresentFieldFieldpresentEnumType = false

	// RegisterFieldpresentFieldFieldpresentEnumFieldpresent Valid field detected
	RegisterFieldpresentFieldFieldpresentEnumFieldpresent RegisterFieldpresentFieldFieldpresentEnumType = true

	RegisterFieldpresentFieldFieldpresentShift = 0
	RegisterFieldpresentFieldFieldpresentMask  = 0x1
)

// GetFieldpresent Indicates if a valid field is present. Available only in the activated state.
func (r *RegisterFieldpresentType) GetFieldpresent() RegisterFieldpresentFieldFieldpresentEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFieldpresentFieldFieldpresentMask) != 0
}

type RegisterFieldpresentFieldLockdetectEnumType bool

const (
	// RegisterFieldpresentFieldLockdetectEnumNotlocked Not locked to field
	RegisterFieldpresentFieldLockdetectEnumNotlocked RegisterFieldpresentFieldLockdetectEnumType = false

	// RegisterFieldpresentFieldLockdetectEnumLocked Locked to field
	RegisterFieldpresentFieldLockdetectEnumLocked RegisterFieldpresentFieldLockdetectEnumType = true

	RegisterFieldpresentFieldLockdetectShift = 1
	RegisterFieldpresentFieldLockdetectMask  = 0x2
)

// GetLockdetect Indicates if the low level has locked to the field
func (r *RegisterFieldpresentType) GetLockdetect() RegisterFieldpresentFieldLockdetectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFieldpresentFieldLockdetectMask) != 0
}

// RegisterFramedelayminType Minimum frame delay
type RegisterFramedelayminType uint32

func (r *RegisterFramedelayminType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFramedelayminType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFramedelayminType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFramedelayminType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFramedelayminType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFramedelayminFieldFramedelayminShift = 0
	RegisterFramedelayminFieldFramedelayminMask  = 0xffff
)

// GetFramedelaymin Minimum frame delay in number of 13.56 MHz clocks
func (r *RegisterFramedelayminType) GetFramedelaymin() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFramedelayminFieldFramedelayminMask) >> RegisterFramedelayminFieldFramedelayminShift)
}

// SetFramedelaymin Minimum frame delay in number of 13.56 MHz clocks
func (r *RegisterFramedelayminType) SetFramedelaymin(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFramedelayminFieldFramedelayminMask)|(uint32(value)<<RegisterFramedelayminFieldFramedelayminShift))
}

// RegisterFramedelaymaxType Maximum frame delay
type RegisterFramedelaymaxType uint32

func (r *RegisterFramedelaymaxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFramedelaymaxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFramedelaymaxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFramedelaymaxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFramedelaymaxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFramedelaymaxFieldFramedelaymaxShift = 0
	RegisterFramedelaymaxFieldFramedelaymaxMask  = 0xfffff
)

// GetFramedelaymax Maximum frame delay in number of 13.56 MHz clocks
func (r *RegisterFramedelaymaxType) GetFramedelaymax() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFramedelaymaxFieldFramedelaymaxMask) >> RegisterFramedelaymaxFieldFramedelaymaxShift)
}

// SetFramedelaymax Maximum frame delay in number of 13.56 MHz clocks
func (r *RegisterFramedelaymaxType) SetFramedelaymax(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFramedelaymaxFieldFramedelaymaxMask)|(uint32(value)<<RegisterFramedelaymaxFieldFramedelaymaxShift))
}

// RegisterFramedelaymodeType Configuration register for the Frame Delay Timer
type RegisterFramedelaymodeType uint32

func (r *RegisterFramedelaymodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFramedelaymodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFramedelaymodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFramedelaymodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFramedelaymodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFramedelaymodeFieldFramedelaymodeEnumType uint8

const (
	// RegisterFramedelaymodeFieldFramedelaymodeEnumFreerun Transmission is independent of frame timer and will start when the STARTTX task is triggered. No timeout.
	RegisterFramedelaymodeFieldFramedelaymodeEnumFreerun RegisterFramedelaymodeFieldFramedelaymodeEnumType = 0x0

	// RegisterFramedelaymodeFieldFramedelaymodeEnumWindow Frame is transmitted between FRAMEDELAYMIN and FRAMEDELAYMAX
	RegisterFramedelaymodeFieldFramedelaymodeEnumWindow RegisterFramedelaymodeFieldFramedelaymodeEnumType = 0x1

	// RegisterFramedelaymodeFieldFramedelaymodeEnumExactval Frame is transmitted exactly at FRAMEDELAYMAX
	RegisterFramedelaymodeFieldFramedelaymodeEnumExactval RegisterFramedelaymodeFieldFramedelaymodeEnumType = 0x2

	// RegisterFramedelaymodeFieldFramedelaymodeEnumWindowgrid Frame is transmitted on a bit grid between FRAMEDELAYMIN and FRAMEDELAYMAX
	RegisterFramedelaymodeFieldFramedelaymodeEnumWindowgrid RegisterFramedelaymodeFieldFramedelaymodeEnumType = 0x3

	RegisterFramedelaymodeFieldFramedelaymodeShift = 0
	RegisterFramedelaymodeFieldFramedelaymodeMask  = 0x3
)

// GetFramedelaymode Configuration register for the Frame Delay Timer
func (r *RegisterFramedelaymodeType) GetFramedelaymode() RegisterFramedelaymodeFieldFramedelaymodeEnumType {
	return RegisterFramedelaymodeFieldFramedelaymodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFramedelaymodeFieldFramedelaymodeMask) >> RegisterFramedelaymodeFieldFramedelaymodeShift)
}

// SetFramedelaymode Configuration register for the Frame Delay Timer
func (r *RegisterFramedelaymodeType) SetFramedelaymode(value RegisterFramedelaymodeFieldFramedelaymodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFramedelaymodeFieldFramedelaymodeMask)|(uint32(value)<<RegisterFramedelaymodeFieldFramedelaymodeShift))
}

// RegisterPacketptrType Packet pointer for TXD and RXD data storage in Data RAM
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
	RegisterPacketptrFieldPtrShift = 0
	RegisterPacketptrFieldPtrMask  = 0xffffffff
)

// GetPtr Packet pointer for TXD and RXD data storage in Data RAM. This address is a byte-aligned RAM address.
func (r *RegisterPacketptrType) GetPtr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPacketptrFieldPtrMask) >> RegisterPacketptrFieldPtrShift)
}

// SetPtr Packet pointer for TXD and RXD data storage in Data RAM. This address is a byte-aligned RAM address.
func (r *RegisterPacketptrType) SetPtr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPacketptrFieldPtrMask)|(uint32(value)<<RegisterPacketptrFieldPtrShift))
}

// RegisterMaxlenType Size of the RAM buffer allocated to TXD and RXD data storage each
type RegisterMaxlenType uint32

func (r *RegisterMaxlenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMaxlenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMaxlenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMaxlenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMaxlenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMaxlenFieldMaxlenShift = 0
	RegisterMaxlenFieldMaxlenMask  = 0x1ff
)

// GetMaxlen Size of the RAM buffer allocated to TXD and RXD data storage each
func (r *RegisterMaxlenType) GetMaxlen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMaxlenFieldMaxlenMask) >> RegisterMaxlenFieldMaxlenShift)
}

// SetMaxlen Size of the RAM buffer allocated to TXD and RXD data storage each
func (r *RegisterMaxlenType) SetMaxlen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMaxlenFieldMaxlenMask)|(uint32(value)<<RegisterMaxlenFieldMaxlenShift))
}

// RegisterNfcid1lastType Last NFCID1 part (4, 7 or 10 bytes ID)
type RegisterNfcid1lastType uint32

func (r *RegisterNfcid1lastType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNfcid1lastType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNfcid1lastType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNfcid1lastType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNfcid1lastType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNfcid1lastFieldNfcid1zShift = 0
	RegisterNfcid1lastFieldNfcid1zMask  = 0xff
)

// GetNfcid1z NFCID1 byte Z (very last byte sent)
func (r *RegisterNfcid1lastType) GetNfcid1z() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid1lastFieldNfcid1zMask) >> RegisterNfcid1lastFieldNfcid1zShift)
}

// SetNfcid1z NFCID1 byte Z (very last byte sent)
func (r *RegisterNfcid1lastType) SetNfcid1z(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid1lastFieldNfcid1zMask)|(uint32(value)<<RegisterNfcid1lastFieldNfcid1zShift))
}

const (
	RegisterNfcid1lastFieldNfcid1yShift = 8
	RegisterNfcid1lastFieldNfcid1yMask  = 0xff00
)

// GetNfcid1y NFCID1 byte Y
func (r *RegisterNfcid1lastType) GetNfcid1y() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid1lastFieldNfcid1yMask) >> RegisterNfcid1lastFieldNfcid1yShift)
}

// SetNfcid1y NFCID1 byte Y
func (r *RegisterNfcid1lastType) SetNfcid1y(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid1lastFieldNfcid1yMask)|(uint32(value)<<RegisterNfcid1lastFieldNfcid1yShift))
}

const (
	RegisterNfcid1lastFieldNfcid1xShift = 16
	RegisterNfcid1lastFieldNfcid1xMask  = 0xff0000
)

// GetNfcid1x NFCID1 byte X
func (r *RegisterNfcid1lastType) GetNfcid1x() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid1lastFieldNfcid1xMask) >> RegisterNfcid1lastFieldNfcid1xShift)
}

// SetNfcid1x NFCID1 byte X
func (r *RegisterNfcid1lastType) SetNfcid1x(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid1lastFieldNfcid1xMask)|(uint32(value)<<RegisterNfcid1lastFieldNfcid1xShift))
}

const (
	RegisterNfcid1lastFieldNfcid1wShift = 24
	RegisterNfcid1lastFieldNfcid1wMask  = 0xff000000
)

// GetNfcid1w NFCID1 byte W
func (r *RegisterNfcid1lastType) GetNfcid1w() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid1lastFieldNfcid1wMask) >> RegisterNfcid1lastFieldNfcid1wShift)
}

// SetNfcid1w NFCID1 byte W
func (r *RegisterNfcid1lastType) SetNfcid1w(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid1lastFieldNfcid1wMask)|(uint32(value)<<RegisterNfcid1lastFieldNfcid1wShift))
}

// RegisterNfcid12ndlastType Second last NFCID1 part (7 or 10 bytes ID)
type RegisterNfcid12ndlastType uint32

func (r *RegisterNfcid12ndlastType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNfcid12ndlastType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNfcid12ndlastType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNfcid12ndlastType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNfcid12ndlastType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNfcid12ndlastFieldNfcid1vShift = 0
	RegisterNfcid12ndlastFieldNfcid1vMask  = 0xff
)

// GetNfcid1v NFCID1 byte V
func (r *RegisterNfcid12ndlastType) GetNfcid1v() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid12ndlastFieldNfcid1vMask) >> RegisterNfcid12ndlastFieldNfcid1vShift)
}

// SetNfcid1v NFCID1 byte V
func (r *RegisterNfcid12ndlastType) SetNfcid1v(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid12ndlastFieldNfcid1vMask)|(uint32(value)<<RegisterNfcid12ndlastFieldNfcid1vShift))
}

const (
	RegisterNfcid12ndlastFieldNfcid1uShift = 8
	RegisterNfcid12ndlastFieldNfcid1uMask  = 0xff00
)

// GetNfcid1u NFCID1 byte U
func (r *RegisterNfcid12ndlastType) GetNfcid1u() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid12ndlastFieldNfcid1uMask) >> RegisterNfcid12ndlastFieldNfcid1uShift)
}

// SetNfcid1u NFCID1 byte U
func (r *RegisterNfcid12ndlastType) SetNfcid1u(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid12ndlastFieldNfcid1uMask)|(uint32(value)<<RegisterNfcid12ndlastFieldNfcid1uShift))
}

const (
	RegisterNfcid12ndlastFieldNfcid1tShift = 16
	RegisterNfcid12ndlastFieldNfcid1tMask  = 0xff0000
)

// GetNfcid1t NFCID1 byte T
func (r *RegisterNfcid12ndlastType) GetNfcid1t() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid12ndlastFieldNfcid1tMask) >> RegisterNfcid12ndlastFieldNfcid1tShift)
}

// SetNfcid1t NFCID1 byte T
func (r *RegisterNfcid12ndlastType) SetNfcid1t(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid12ndlastFieldNfcid1tMask)|(uint32(value)<<RegisterNfcid12ndlastFieldNfcid1tShift))
}

// RegisterNfcid13rdlastType Third last NFCID1 part (10 bytes ID)
type RegisterNfcid13rdlastType uint32

func (r *RegisterNfcid13rdlastType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNfcid13rdlastType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNfcid13rdlastType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNfcid13rdlastType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNfcid13rdlastType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNfcid13rdlastFieldNfcid1sShift = 0
	RegisterNfcid13rdlastFieldNfcid1sMask  = 0xff
)

// GetNfcid1s NFCID1 byte S
func (r *RegisterNfcid13rdlastType) GetNfcid1s() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid13rdlastFieldNfcid1sMask) >> RegisterNfcid13rdlastFieldNfcid1sShift)
}

// SetNfcid1s NFCID1 byte S
func (r *RegisterNfcid13rdlastType) SetNfcid1s(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid13rdlastFieldNfcid1sMask)|(uint32(value)<<RegisterNfcid13rdlastFieldNfcid1sShift))
}

const (
	RegisterNfcid13rdlastFieldNfcid1rShift = 8
	RegisterNfcid13rdlastFieldNfcid1rMask  = 0xff00
)

// GetNfcid1r NFCID1 byte R
func (r *RegisterNfcid13rdlastType) GetNfcid1r() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid13rdlastFieldNfcid1rMask) >> RegisterNfcid13rdlastFieldNfcid1rShift)
}

// SetNfcid1r NFCID1 byte R
func (r *RegisterNfcid13rdlastType) SetNfcid1r(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid13rdlastFieldNfcid1rMask)|(uint32(value)<<RegisterNfcid13rdlastFieldNfcid1rShift))
}

const (
	RegisterNfcid13rdlastFieldNfcid1qShift = 16
	RegisterNfcid13rdlastFieldNfcid1qMask  = 0xff0000
)

// GetNfcid1q NFCID1 byte Q
func (r *RegisterNfcid13rdlastType) GetNfcid1q() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNfcid13rdlastFieldNfcid1qMask) >> RegisterNfcid13rdlastFieldNfcid1qShift)
}

// SetNfcid1q NFCID1 byte Q
func (r *RegisterNfcid13rdlastType) SetNfcid1q(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNfcid13rdlastFieldNfcid1qMask)|(uint32(value)<<RegisterNfcid13rdlastFieldNfcid1qShift))
}

// RegisterAutocolresconfigType Controls the auto collision resolution function. This setting must be done before the NFCT peripheral is activated.
type RegisterAutocolresconfigType uint32

func (r *RegisterAutocolresconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAutocolresconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAutocolresconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAutocolresconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAutocolresconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterAutocolresconfigFieldModeEnumType bool

const (
	// RegisterAutocolresconfigFieldModeEnumEnabled Auto collision resolution enabled
	RegisterAutocolresconfigFieldModeEnumEnabled RegisterAutocolresconfigFieldModeEnumType = false

	// RegisterAutocolresconfigFieldModeEnumDisabled Auto collision resolution disabled
	RegisterAutocolresconfigFieldModeEnumDisabled RegisterAutocolresconfigFieldModeEnumType = true

	RegisterAutocolresconfigFieldModeShift = 0
	RegisterAutocolresconfigFieldModeMask  = 0x1
)

// GetMode Enables/disables auto collision resolution
func (r *RegisterAutocolresconfigType) GetMode() RegisterAutocolresconfigFieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutocolresconfigFieldModeMask) != 0
}

// SetMode Enables/disables auto collision resolution
func (r *RegisterAutocolresconfigType) SetMode(value RegisterAutocolresconfigFieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAutocolresconfigFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAutocolresconfigFieldModeMask)
	}
}

// RegisterSensresType NFC-A SENS_RES auto-response settings
type RegisterSensresType uint32

func (r *RegisterSensresType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSensresType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSensresType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSensresType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSensresType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSensresFieldBitframesddEnumType uint8

const (
	// RegisterSensresFieldBitframesddEnumSdd00000 SDD pattern 00000
	RegisterSensresFieldBitframesddEnumSdd00000 RegisterSensresFieldBitframesddEnumType = 0x0

	// RegisterSensresFieldBitframesddEnumSdd00001 SDD pattern 00001
	RegisterSensresFieldBitframesddEnumSdd00001 RegisterSensresFieldBitframesddEnumType = 0x1

	// RegisterSensresFieldBitframesddEnumSdd00010 SDD pattern 00010
	RegisterSensresFieldBitframesddEnumSdd00010 RegisterSensresFieldBitframesddEnumType = 0x2

	// RegisterSensresFieldBitframesddEnumSdd00100 SDD pattern 00100
	RegisterSensresFieldBitframesddEnumSdd00100 RegisterSensresFieldBitframesddEnumType = 0x4

	// RegisterSensresFieldBitframesddEnumSdd01000 SDD pattern 01000
	RegisterSensresFieldBitframesddEnumSdd01000 RegisterSensresFieldBitframesddEnumType = 0x8

	// RegisterSensresFieldBitframesddEnumSdd10000 SDD pattern 10000
	RegisterSensresFieldBitframesddEnumSdd10000 RegisterSensresFieldBitframesddEnumType = 0x10

	RegisterSensresFieldBitframesddShift = 0
	RegisterSensresFieldBitframesddMask  = 0x1f
)

// GetBitframesdd Bit frame SDD as defined by the b5:b1 of byte 1 in SENS_RES response in the NFC Forum, NFC Digital Protocol Technical Specification
func (r *RegisterSensresType) GetBitframesdd() RegisterSensresFieldBitframesddEnumType {
	return RegisterSensresFieldBitframesddEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSensresFieldBitframesddMask) >> RegisterSensresFieldBitframesddShift)
}

// SetBitframesdd Bit frame SDD as defined by the b5:b1 of byte 1 in SENS_RES response in the NFC Forum, NFC Digital Protocol Technical Specification
func (r *RegisterSensresType) SetBitframesdd(value RegisterSensresFieldBitframesddEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensresFieldBitframesddMask)|(uint32(value)<<RegisterSensresFieldBitframesddShift))
}

const (
	RegisterSensresFieldRfu5Shift = 5
	RegisterSensresFieldRfu5Mask  = 0x20
)

// GetRfu5 Reserved for future use. Shall be 0.
func (r *RegisterSensresType) GetRfu5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSensresFieldRfu5Mask) != 0
}

// SetRfu5 Reserved for future use. Shall be 0.
func (r *RegisterSensresType) SetRfu5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSensresFieldRfu5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSensresFieldRfu5Mask)
	}
}

type RegisterSensresFieldNfcidsizeEnumType uint8

const (
	// RegisterSensresFieldNfcidsizeEnumNfcid1single NFCID1 size: single (4 bytes)
	RegisterSensresFieldNfcidsizeEnumNfcid1single RegisterSensresFieldNfcidsizeEnumType = 0x0

	// RegisterSensresFieldNfcidsizeEnumNfcid1double NFCID1 size: double (7 bytes)
	RegisterSensresFieldNfcidsizeEnumNfcid1double RegisterSensresFieldNfcidsizeEnumType = 0x1

	// RegisterSensresFieldNfcidsizeEnumNfcid1triple NFCID1 size: triple (10 bytes)
	RegisterSensresFieldNfcidsizeEnumNfcid1triple RegisterSensresFieldNfcidsizeEnumType = 0x2

	RegisterSensresFieldNfcidsizeShift = 6
	RegisterSensresFieldNfcidsizeMask  = 0xc0
)

// GetNfcidsize NFCID1 size. This value is used by the auto collision resolution engine.
func (r *RegisterSensresType) GetNfcidsize() RegisterSensresFieldNfcidsizeEnumType {
	return RegisterSensresFieldNfcidsizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSensresFieldNfcidsizeMask) >> RegisterSensresFieldNfcidsizeShift)
}

// SetNfcidsize NFCID1 size. This value is used by the auto collision resolution engine.
func (r *RegisterSensresType) SetNfcidsize(value RegisterSensresFieldNfcidsizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensresFieldNfcidsizeMask)|(uint32(value)<<RegisterSensresFieldNfcidsizeShift))
}

const (
	RegisterSensresFieldPlatfconfigShift = 8
	RegisterSensresFieldPlatfconfigMask  = 0xf00
)

// GetPlatfconfig Tag platform configuration as defined by the b4:b1 of byte 2 in SENS_RES response in the NFC Forum, NFC Digital Protocol Technical Specification
func (r *RegisterSensresType) GetPlatfconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensresFieldPlatfconfigMask) >> RegisterSensresFieldPlatfconfigShift)
}

// SetPlatfconfig Tag platform configuration as defined by the b4:b1 of byte 2 in SENS_RES response in the NFC Forum, NFC Digital Protocol Technical Specification
func (r *RegisterSensresType) SetPlatfconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensresFieldPlatfconfigMask)|(uint32(value)<<RegisterSensresFieldPlatfconfigShift))
}

const (
	RegisterSensresFieldRfu74Shift = 12
	RegisterSensresFieldRfu74Mask  = 0xf000
)

// GetRfu74 Reserved for future use. Shall be 0.
func (r *RegisterSensresType) GetRfu74() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensresFieldRfu74Mask) >> RegisterSensresFieldRfu74Shift)
}

// SetRfu74 Reserved for future use. Shall be 0.
func (r *RegisterSensresType) SetRfu74(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensresFieldRfu74Mask)|(uint32(value)<<RegisterSensresFieldRfu74Shift))
}

// RegisterSelresType NFC-A SEL_RES auto-response settings
type RegisterSelresType uint32

func (r *RegisterSelresType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSelresType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSelresType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSelresType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSelresType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSelresFieldRfu10Shift = 0
	RegisterSelresFieldRfu10Mask  = 0x3
)

// GetRfu10 Reserved for future use. Shall be 0.
func (r *RegisterSelresType) GetRfu10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSelresFieldRfu10Mask) >> RegisterSelresFieldRfu10Shift)
}

// SetRfu10 Reserved for future use. Shall be 0.
func (r *RegisterSelresType) SetRfu10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSelresFieldRfu10Mask)|(uint32(value)<<RegisterSelresFieldRfu10Shift))
}

const (
	RegisterSelresFieldCascadeShift = 2
	RegisterSelresFieldCascadeMask  = 0x4
)

// GetCascade Cascade as defined by the b3 of SEL_RES response in the NFC Forum, NFC Digital Protocol Technical Specification (controlled by hardware, shall be 0)
func (r *RegisterSelresType) GetCascade() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSelresFieldCascadeMask) != 0
}

// SetCascade Cascade as defined by the b3 of SEL_RES response in the NFC Forum, NFC Digital Protocol Technical Specification (controlled by hardware, shall be 0)
func (r *RegisterSelresType) SetCascade(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSelresFieldCascadeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSelresFieldCascadeMask)
	}
}

const (
	RegisterSelresFieldRfu43Shift = 3
	RegisterSelresFieldRfu43Mask  = 0x18
)

// GetRfu43 Reserved for future use. Shall be 0.
func (r *RegisterSelresType) GetRfu43() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSelresFieldRfu43Mask) >> RegisterSelresFieldRfu43Shift)
}

// SetRfu43 Reserved for future use. Shall be 0.
func (r *RegisterSelresType) SetRfu43(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSelresFieldRfu43Mask)|(uint32(value)<<RegisterSelresFieldRfu43Shift))
}

const (
	RegisterSelresFieldProtocolShift = 5
	RegisterSelresFieldProtocolMask  = 0x60
)

// GetProtocol Protocol as defined by the b7:b6 of SEL_RES response in the NFC Forum, NFC Digital Protocol Technical Specification
func (r *RegisterSelresType) GetProtocol() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSelresFieldProtocolMask) >> RegisterSelresFieldProtocolShift)
}

// SetProtocol Protocol as defined by the b7:b6 of SEL_RES response in the NFC Forum, NFC Digital Protocol Technical Specification
func (r *RegisterSelresType) SetProtocol(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSelresFieldProtocolMask)|(uint32(value)<<RegisterSelresFieldProtocolShift))
}

const (
	RegisterSelresFieldRfu7Shift = 7
	RegisterSelresFieldRfu7Mask  = 0x80
)

// GetRfu7 Reserved for future use. Shall be 0.
func (r *RegisterSelresType) GetRfu7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSelresFieldRfu7Mask) != 0
}

// SetRfu7 Reserved for future use. Shall be 0.
func (r *RegisterSelresType) SetRfu7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSelresFieldRfu7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSelresFieldRfu7Mask)
	}
}

// RegisterRxType Result of last incoming frame
type RegisterRxType uint32

func (r *RegisterRxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRxFieldCrcerrorEnumType bool

const (
	// RegisterRxFieldCrcerrorEnumCrccorrect Valid CRC detected
	RegisterRxFieldCrcerrorEnumCrccorrect RegisterRxFieldCrcerrorEnumType = false

	// RegisterRxFieldCrcerrorEnumCrcerror CRC received does not match local check
	RegisterRxFieldCrcerrorEnumCrcerror RegisterRxFieldCrcerrorEnumType = true

	RegisterRxFieldCrcerrorShift = 0
	RegisterRxFieldCrcerrorMask  = 0x1
)

// GetCrcerror No valid end of frame (EoF) detected
func (r *RegisterRxType) GetCrcerror() RegisterRxFieldCrcerrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxFieldCrcerrorMask) != 0
}

// SetCrcerror No valid end of frame (EoF) detected
func (r *RegisterRxType) SetCrcerror(value RegisterRxFieldCrcerrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxFieldCrcerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxFieldCrcerrorMask)
	}
}

type RegisterRxFieldParitystatusEnumType bool

const (
	// RegisterRxFieldParitystatusEnumParityok Frame received with parity OK
	RegisterRxFieldParitystatusEnumParityok RegisterRxFieldParitystatusEnumType = false

	// RegisterRxFieldParitystatusEnumParityerror Frame received with parity error
	RegisterRxFieldParitystatusEnumParityerror RegisterRxFieldParitystatusEnumType = true

	RegisterRxFieldParitystatusShift = 2
	RegisterRxFieldParitystatusMask  = 0x4
)

// GetParitystatus Parity status of received frame
func (r *RegisterRxType) GetParitystatus() RegisterRxFieldParitystatusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxFieldParitystatusMask) != 0
}

// SetParitystatus Parity status of received frame
func (r *RegisterRxType) SetParitystatus(value RegisterRxFieldParitystatusEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxFieldParitystatusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxFieldParitystatusMask)
	}
}

type RegisterRxFieldOverrunEnumType bool

const (
	// RegisterRxFieldOverrunEnumNooverrun No overrun detected
	RegisterRxFieldOverrunEnumNooverrun RegisterRxFieldOverrunEnumType = false

	// RegisterRxFieldOverrunEnumOverrun Overrun error
	RegisterRxFieldOverrunEnumOverrun RegisterRxFieldOverrunEnumType = true

	RegisterRxFieldOverrunShift = 3
	RegisterRxFieldOverrunMask  = 0x8
)

// GetOverrun Overrun detected
func (r *RegisterRxType) GetOverrun() RegisterRxFieldOverrunEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxFieldOverrunMask) != 0
}

// SetOverrun Overrun detected
func (r *RegisterRxType) SetOverrun(value RegisterRxFieldOverrunEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxFieldOverrunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxFieldOverrunMask)
	}
}

// RegisterTxdframeconfigType Configuration of outgoing frames
type RegisterTxdframeconfigType uint32

func (r *RegisterTxdframeconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxdframeconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxdframeconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxdframeconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxdframeconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTxdframeconfigFieldParityEnumType bool

const (
	// RegisterTxdframeconfigFieldParityEnumNoparity Parity is not added to TX frames
	RegisterTxdframeconfigFieldParityEnumNoparity RegisterTxdframeconfigFieldParityEnumType = false

	// RegisterTxdframeconfigFieldParityEnumParity Parity is added to TX frames
	RegisterTxdframeconfigFieldParityEnumParity RegisterTxdframeconfigFieldParityEnumType = true

	RegisterTxdframeconfigFieldParityShift = 0
	RegisterTxdframeconfigFieldParityMask  = 0x1
)

// GetParity Indicates if parity is added to the frame
func (r *RegisterTxdframeconfigType) GetParity() RegisterTxdframeconfigFieldParityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxdframeconfigFieldParityMask) != 0
}

// SetParity Indicates if parity is added to the frame
func (r *RegisterTxdframeconfigType) SetParity(value RegisterTxdframeconfigFieldParityEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxdframeconfigFieldParityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxdframeconfigFieldParityMask)
	}
}

type RegisterTxdframeconfigFieldDiscardmodeEnumType bool

const (
	// RegisterTxdframeconfigFieldDiscardmodeEnumDiscardend Unused bits are discarded at end of frame (EoF)
	RegisterTxdframeconfigFieldDiscardmodeEnumDiscardend RegisterTxdframeconfigFieldDiscardmodeEnumType = false

	// RegisterTxdframeconfigFieldDiscardmodeEnumDiscardstart Unused bits are discarded at start of frame (SoF)
	RegisterTxdframeconfigFieldDiscardmodeEnumDiscardstart RegisterTxdframeconfigFieldDiscardmodeEnumType = true

	RegisterTxdframeconfigFieldDiscardmodeShift = 1
	RegisterTxdframeconfigFieldDiscardmodeMask  = 0x2
)

// GetDiscardmode Discarding unused bits at start or end of a frame
func (r *RegisterTxdframeconfigType) GetDiscardmode() RegisterTxdframeconfigFieldDiscardmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxdframeconfigFieldDiscardmodeMask) != 0
}

// SetDiscardmode Discarding unused bits at start or end of a frame
func (r *RegisterTxdframeconfigType) SetDiscardmode(value RegisterTxdframeconfigFieldDiscardmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxdframeconfigFieldDiscardmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxdframeconfigFieldDiscardmodeMask)
	}
}

type RegisterTxdframeconfigFieldSofEnumType bool

const (
	// RegisterTxdframeconfigFieldSofEnumNosof SoF symbol not added
	RegisterTxdframeconfigFieldSofEnumNosof RegisterTxdframeconfigFieldSofEnumType = false

	// RegisterTxdframeconfigFieldSofEnumSof SoF symbol added
	RegisterTxdframeconfigFieldSofEnumSof RegisterTxdframeconfigFieldSofEnumType = true

	RegisterTxdframeconfigFieldSofShift = 2
	RegisterTxdframeconfigFieldSofMask  = 0x4
)

// GetSof Adding SoF or not in TX frames
func (r *RegisterTxdframeconfigType) GetSof() RegisterTxdframeconfigFieldSofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxdframeconfigFieldSofMask) != 0
}

// SetSof Adding SoF or not in TX frames
func (r *RegisterTxdframeconfigType) SetSof(value RegisterTxdframeconfigFieldSofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxdframeconfigFieldSofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxdframeconfigFieldSofMask)
	}
}

type RegisterTxdframeconfigFieldCrcmodetxEnumType bool

const (
	// RegisterTxdframeconfigFieldCrcmodetxEnumNocrctx CRC is not added to the frame
	RegisterTxdframeconfigFieldCrcmodetxEnumNocrctx RegisterTxdframeconfigFieldCrcmodetxEnumType = false

	// RegisterTxdframeconfigFieldCrcmodetxEnumCrc16tx 16 bit CRC added to the frame based on all the data read from RAM that is used in the frame
	RegisterTxdframeconfigFieldCrcmodetxEnumCrc16tx RegisterTxdframeconfigFieldCrcmodetxEnumType = true

	RegisterTxdframeconfigFieldCrcmodetxShift = 4
	RegisterTxdframeconfigFieldCrcmodetxMask  = 0x10
)

// GetCrcmodetx CRC mode for outgoing frames
func (r *RegisterTxdframeconfigType) GetCrcmodetx() RegisterTxdframeconfigFieldCrcmodetxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxdframeconfigFieldCrcmodetxMask) != 0
}

// SetCrcmodetx CRC mode for outgoing frames
func (r *RegisterTxdframeconfigType) SetCrcmodetx(value RegisterTxdframeconfigFieldCrcmodetxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxdframeconfigFieldCrcmodetxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxdframeconfigFieldCrcmodetxMask)
	}
}

// RegisterTxdamountType Size of outgoing frame
type RegisterTxdamountType uint32

func (r *RegisterTxdamountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxdamountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxdamountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxdamountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxdamountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxdamountFieldTxdatabitsShift = 0
	RegisterTxdamountFieldTxdatabitsMask  = 0x7
)

// GetTxdatabits Number of bits in the last or first byte read from RAM that shall be included in the frame (excluding parity bit).
func (r *RegisterTxdamountType) GetTxdatabits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxdamountFieldTxdatabitsMask) >> RegisterTxdamountFieldTxdatabitsShift)
}

// SetTxdatabits Number of bits in the last or first byte read from RAM that shall be included in the frame (excluding parity bit).
func (r *RegisterTxdamountType) SetTxdatabits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxdamountFieldTxdatabitsMask)|(uint32(value)<<RegisterTxdamountFieldTxdatabitsShift))
}

const (
	RegisterTxdamountFieldTxdatabytesShift = 3
	RegisterTxdamountFieldTxdatabytesMask  = 0xff8
)

// GetTxdatabytes Number of complete bytes that shall be included in the frame, excluding CRC, parity and framing
func (r *RegisterTxdamountType) GetTxdatabytes() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxdamountFieldTxdatabytesMask) >> RegisterTxdamountFieldTxdatabytesShift)
}

// SetTxdatabytes Number of complete bytes that shall be included in the frame, excluding CRC, parity and framing
func (r *RegisterTxdamountType) SetTxdatabytes(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxdamountFieldTxdatabytesMask)|(uint32(value)<<RegisterTxdamountFieldTxdatabytesShift))
}

// RegisterRxdframeconfigType Configuration of incoming frames
type RegisterRxdframeconfigType uint32

func (r *RegisterRxdframeconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxdframeconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxdframeconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxdframeconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxdframeconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRxdframeconfigFieldParityEnumType bool

const (
	// RegisterRxdframeconfigFieldParityEnumNoparity Parity is not expected in RX frames
	RegisterRxdframeconfigFieldParityEnumNoparity RegisterRxdframeconfigFieldParityEnumType = false

	// RegisterRxdframeconfigFieldParityEnumParity Parity is expected in RX frames
	RegisterRxdframeconfigFieldParityEnumParity RegisterRxdframeconfigFieldParityEnumType = true

	RegisterRxdframeconfigFieldParityShift = 0
	RegisterRxdframeconfigFieldParityMask  = 0x1
)

// GetParity Indicates if parity expected in RX frame
func (r *RegisterRxdframeconfigType) GetParity() RegisterRxdframeconfigFieldParityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdframeconfigFieldParityMask) != 0
}

// SetParity Indicates if parity expected in RX frame
func (r *RegisterRxdframeconfigType) SetParity(value RegisterRxdframeconfigFieldParityEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdframeconfigFieldParityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdframeconfigFieldParityMask)
	}
}

type RegisterRxdframeconfigFieldSofEnumType bool

const (
	// RegisterRxdframeconfigFieldSofEnumNosof SoF symbol is not expected in RX frames
	RegisterRxdframeconfigFieldSofEnumNosof RegisterRxdframeconfigFieldSofEnumType = false

	// RegisterRxdframeconfigFieldSofEnumSof SoF symbol is expected in RX frames
	RegisterRxdframeconfigFieldSofEnumSof RegisterRxdframeconfigFieldSofEnumType = true

	RegisterRxdframeconfigFieldSofShift = 2
	RegisterRxdframeconfigFieldSofMask  = 0x4
)

// GetSof SoF expected or not in RX frames
func (r *RegisterRxdframeconfigType) GetSof() RegisterRxdframeconfigFieldSofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdframeconfigFieldSofMask) != 0
}

// SetSof SoF expected or not in RX frames
func (r *RegisterRxdframeconfigType) SetSof(value RegisterRxdframeconfigFieldSofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdframeconfigFieldSofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdframeconfigFieldSofMask)
	}
}

type RegisterRxdframeconfigFieldCrcmoderxEnumType bool

const (
	// RegisterRxdframeconfigFieldCrcmoderxEnumNocrcrx CRC is not expected in RX frames
	RegisterRxdframeconfigFieldCrcmoderxEnumNocrcrx RegisterRxdframeconfigFieldCrcmoderxEnumType = false

	// RegisterRxdframeconfigFieldCrcmoderxEnumCrc16rx Last 16 bits in RX frame is CRC, CRC is checked and CRCSTATUS updated
	RegisterRxdframeconfigFieldCrcmoderxEnumCrc16rx RegisterRxdframeconfigFieldCrcmoderxEnumType = true

	RegisterRxdframeconfigFieldCrcmoderxShift = 4
	RegisterRxdframeconfigFieldCrcmoderxMask  = 0x10
)

// GetCrcmoderx CRC mode for incoming frames
func (r *RegisterRxdframeconfigType) GetCrcmoderx() RegisterRxdframeconfigFieldCrcmoderxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdframeconfigFieldCrcmoderxMask) != 0
}

// SetCrcmoderx CRC mode for incoming frames
func (r *RegisterRxdframeconfigType) SetCrcmoderx(value RegisterRxdframeconfigFieldCrcmoderxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdframeconfigFieldCrcmoderxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdframeconfigFieldCrcmoderxMask)
	}
}

// RegisterRxdamountType Size of last incoming frame
type RegisterRxdamountType uint32

func (r *RegisterRxdamountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxdamountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxdamountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxdamountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxdamountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxdamountFieldRxdatabitsShift = 0
	RegisterRxdamountFieldRxdatabitsMask  = 0x7
)

// GetRxdatabits Number of bits in the last byte in the frame, if less than 8 (including CRC, but excluding parity and SoF/EoF framing).
func (r *RegisterRxdamountType) GetRxdatabits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxdamountFieldRxdatabitsMask) >> RegisterRxdamountFieldRxdatabitsShift)
}

const (
	RegisterRxdamountFieldRxdatabytesShift = 3
	RegisterRxdamountFieldRxdatabytesMask  = 0xff8
)

// GetRxdatabytes Number of complete bytes received in the frame (including CRC, but excluding parity and SoF/EoF framing)
func (r *RegisterRxdamountType) GetRxdatabytes() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxdamountFieldRxdatabytesMask) >> RegisterRxdamountFieldRxdatabytesShift)
}
